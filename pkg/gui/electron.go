package gui

import (
	"bufio"
	"bytes"
	"context"
	"embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type quietWriter struct {
	target *os.File
}

const (
	EngineElectron   = "electron"
	EngineNative     = "native"
	ElectronVariable = "METABOX_ELECTRON"
	ElectronCache    = "metabox"
	GeometryMarker   = "metabox-geometry"
	ElectronLog      = "electron.log"
)

var _ io.Writer = quietWriter{}

//go:embed electron
var electronFiles embed.FS

//go:embed icon.png
var electronIcon []byte

func ParseEngine(name string) (string, error) {
	switch strings.ToLower(name) {
	case EngineElectron:
		return EngineElectron, nil
	case EngineNative, "webkit", "webview2":
		return EngineNative, nil
	default:
		return "", fmt.Errorf("gui.ParseEngine failed: unknown engine '%v' (electron or native)",
			name)
	}
}

func FindElectron() (string, error) {
	result, err := internalFindElectron()
	if err != nil {
		return "", fmt.Errorf("gui.FindElectron failed: %w", err)
	}
	return result, nil
}

func RunElectron(ctx context.Context, electron, title, url string,
	geometry Geometry) (Geometry, error) {
	result, err := internalRunElectron(ctx, electron, title, url, geometry)
	if err != nil {
		return geometry, fmt.Errorf("gui.RunElectron failed: %w", err)
	}
	return result, nil
}

func internalFindElectron() (string, error) {
	if path := os.Getenv(ElectronVariable); path != "" {
		if info, err := os.Stat(path); err != nil {
			return "", fmt.Errorf("failed to find '%v' from %v: %w", path, ElectronVariable, err)
		} else if info.IsDir() {
			return "", fmt.Errorf("'%v' from %v is a directory", path, ElectronVariable)
		}
		return path, nil
	}
	if path, err := unpackRuntime(electronRuntime); err != nil {
		return "", fmt.Errorf("failed to unpack embedded Electron: %w", err)
	} else if path != "" {
		return path, nil
	}
	executable, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("failed to find executable: %w", err)
	}
	path := filepath.Join(filepath.Dir(executable), "node_modules", "electron", "dist",
		electronName())
	if info, err := os.Stat(path); err == nil && !info.IsDir() {
		return path, nil
	} else if path, err = exec.LookPath("electron"); err == nil {
		return path, nil
	}
	return "", errors.New("Electron is not embedded: run 'make electron' before the build or set " +
		ElectronVariable)
}

func internalRunElectron(ctx context.Context, electron, title, url string,
	geometry Geometry) (Geometry, error) {
	directory, err := installElectron()
	if err != nil {
		return geometry, fmt.Errorf("failed to install Electron application: %w", err)
	}
	maximized := 0
	if geometry.Maximized {
		maximized = 1
	}
	reader, writer, err := os.Pipe()
	if err != nil {
		return geometry, fmt.Errorf("failed to create pipe for '%v': %w", electron, err)
	}
	defer reader.Close()
	defer writer.Close()
	logFile, err := os.Create(filepath.Join(directory, ElectronLog))
	if err != nil {
		return geometry, fmt.Errorf("failed to create log for '%v': %w", electron, err)
	}
	defer logFile.Close()
	watch, input := "--metabox-watch=stdin", io.Reader(reader)
	if runtime.GOOS == "windows" {
		// NOTE: Electron on Windows does not read a pipe as stdin and quits at once, so it
		// watches the process id instead.
		watch, input = fmt.Sprintf("--metabox-watch=pid:%v", os.Getpid()), nil
	}
	var output bytes.Buffer
	command := exec.CommandContext(ctx, electron, filepath.Join(directory, "app"),
		"--metabox-url="+url, "--metabox-title="+title, watch,
		"--metabox-icon="+filepath.Join(directory, "app", "icon.png"),
		"--metabox-profile="+filepath.Join(directory, "profile"),
		fmt.Sprintf("--metabox-geometry=%v,%v,%v,%v,%v", geometry.X, geometry.Y, geometry.Width,
			geometry.Height, maximized))
	command.Stdin, command.Stdout = input, &output
	command.Stderr = io.MultiWriter(quietWriter{os.Stderr}, quietWriter{logFile})
	if err = command.Run(); err != nil {
		return geometry, fmt.Errorf("failed to run '%v': %w", electron, err)
	}
	return parseGeometry(output.Bytes(), geometry), nil
}

func installElectron() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("failed to find user cache directory: %w", err)
	}
	result := filepath.Join(cache, ElectronCache, "electron")
	application := filepath.Join(result, "app")
	if err = updateFile(filepath.Join(application, "icon.png"), electronIcon); err != nil {
		return "", fmt.Errorf("failed to install icon: %w", err)
	}
	return result, fs.WalkDir(electronFiles, "electron", func(path string, entry fs.DirEntry,
		err error) error {
		if err != nil {
			return fmt.Errorf("failed to walk '%v': %w", path, err)
		} else if entry.IsDir() {
			return nil
		}
		data, err := electronFiles.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read '%v': %w", path, err)
		}
		return updateFile(filepath.Join(application, strings.TrimPrefix(path, "electron/")), data)
	})
}

func updateFile(path string, data []byte) error {
	if current, err := os.ReadFile(path); err == nil && bytes.Equal(current, data) {
		return nil
	} else if err = os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("failed to create directory '%v': %w", filepath.Dir(path), err)
	} else if err = os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("failed to write file '%v': %w", path, err)
	}
	return nil
}

func parseGeometry(output []byte, geometry Geometry) Geometry {
	result := geometry
	scanner := bufio.NewScanner(bytes.NewReader(output))
	for scanner.Scan() {
		var next Geometry
		var maximized int
		if line, found := strings.CutPrefix(scanner.Text(), GeometryMarker+" "); !found {
			continue
		} else if count, _ := fmt.Sscanf(line, "%d %d %d %d %d", &next.X, &next.Y, &next.Width,
			&next.Height, &maximized); count != 5 {
			continue
		} else if next.Width >= MinimumSize && next.Height >= MinimumSize {
			next.Maximized = maximized != 0
			result = next
		}
	}
	return result
}

func (self quietWriter) Write(data []byte) (int, error) {
	// NOTE: A Windows GUI program may have no stderr; Electron must not fail because of it.
	_, _ = self.target.Write(data)
	return len(data), nil
}
