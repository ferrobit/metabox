//go:build !windows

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
	"strconv"
	"strings"
)

type quietWriter struct {
	target *os.File
}

const (
	DefaultEngine    = EngineElectron
	ElectronName     = "electron"
	ElectronVariable = "METABOX_ELECTRON"
	ElectronPlatform = "METABOX_OZONE_PLATFORM"
	ElectronCache    = "metabox"
	GeometryMarker   = "metabox-geometry"
	ElectronLog      = "electron.log"
)

var _ io.Writer = quietWriter{}

//go:embed electron
var electronFiles embed.FS

//go:embed icon.png
var electronIcon []byte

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
	if path, err := exec.LookPath(ElectronName); err == nil {
		return path, nil
	} else if path = findVersioned(filepath.SplitList(os.Getenv("PATH"))); path != "" {
		return path, nil
	}
	return "", errors.New("cannot find an installed Electron")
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
	defer func() { _ = reader.Close() }()
	defer func() { _ = writer.Close() }()
	logFile, err := os.Create(filepath.Join(directory, ElectronLog))
	if err != nil {
		return geometry, fmt.Errorf("failed to create log for '%v': %w", electron, err)
	}
	defer func() { _ = logFile.Close() }()
	var output bytes.Buffer
	arguments := append([]string{filepath.Join(directory, "app"),
		"--metabox-url=" + url, "--metabox-title=" + title, "--metabox-watch=stdin",
		"--metabox-icon=" + filepath.Join(directory, "app", "icon.png"),
		"--metabox-profile=" + filepath.Join(directory, "profile"),
		fmt.Sprintf("--metabox-geometry=%v,%v,%v,%v,%v", geometry.X, geometry.Y, geometry.Width,
			geometry.Height, maximized)}, ozoneSwitch()...)
	command := exec.CommandContext(ctx, electron, arguments...)
	command.Stdin, command.Stdout = reader, &output
	command.Stderr = io.MultiWriter(quietWriter{os.Stderr}, quietWriter{logFile})
	if err = command.Run(); err != nil {
		return geometry, fmt.Errorf("failed to run '%v': %w", electron, err)
	}
	return parseGeometry(output.Bytes(), geometry), nil
}

func ozoneSwitch() []string {
	if platform := os.Getenv(ElectronPlatform); platform != "" {
		return []string{"--ozone-platform=" + platform}
	} else if os.Getenv("DISPLAY") != "" {
		// NOTE: Native Wayland Electron does not bind a dialog to its parent, so KWin lets the
		// parent cover it. Under XWayland the dialog gets WM_TRANSIENT_FOR and stays above.
		return []string{"--ozone-platform=x11"}
	}
	return nil
}

func findVersioned(directories []string) string {
	// NOTE: Some distributions install only versioned binaries such as electron37.
	result, best := "", -1
	for _, directory := range directories {
		entries, err := os.ReadDir(directory)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if digits, found := strings.CutPrefix(entry.Name(), ElectronName); !found {
				continue
			} else if version, err := strconv.Atoi(digits); err != nil || version <= best {
				continue
			} else if path, err := exec.LookPath(filepath.Join(directory,
				entry.Name())); err == nil {
				result, best = path, version
			}
		}
	}
	return result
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
	// NOTE: metabox may run without stderr; Electron must not fail because of it.
	_, _ = self.target.Write(data)
	return len(data), nil
}
