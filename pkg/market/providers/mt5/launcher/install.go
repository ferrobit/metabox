package launcher

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	SourceFolder   = "metabox"
	CompileTimeout = 5 * time.Minute
)

var sourceExtensions = []string{".mq5", ".mqh"}

func copyTree(source, target string) ([]string, bool, error) {
	var programs []string
	changed := false
	err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		extension := strings.ToLower(filepath.Ext(path))
		if err != nil {
			return err
		} else if entry.IsDir() || !slices.Contains(sourceExtensions, extension) {
			return nil
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return fmt.Errorf("failed to get relative path of '%v': %w", path, err)
		}
		destination := filepath.Join(target, relative)
		if written, err := copyFile(path, destination); err != nil {
			return err
		} else if changed = changed || written; extension == ".mq5" {
			programs = append(programs, destination)
		}
		return nil
	})
	if err != nil {
		return nil, false, fmt.Errorf("failed to copy '%v' to '%v': %w", source, target, err)
	}
	return programs, changed, nil
}

func copyFile(source, target string) (bool, error) {
	data, err := os.ReadFile(source)
	if err != nil {
		return false, fmt.Errorf("failed to read '%v': %w", source, err)
	} else if existing, err := os.ReadFile(target); err == nil && bytes.Equal(existing, data) {
		return false, nil
	} else if err = os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return false, fmt.Errorf("failed to create folder of '%v': %w", target, err)
	} else if err = os.WriteFile(target, data, 0o644); err != nil {
		return false, fmt.Errorf("failed to write '%v': %w", target, err)
	}
	return true, nil
}

func checkLog(text, root, program, binary string) ([]string, error) {
	var failures, warnings []string
	result := "no EX5 file"
	for line := range strings.SplitSeq(text, "\n") {
		line = strings.ReplaceAll(strings.TrimSpace(line), root, "")
		if strings.Contains(line, ": error ") {
			failures = append(failures, line)
		} else if strings.Contains(line, ": warning ") {
			warnings = append(warnings, line)
		} else if strings.HasPrefix(line, "Result: ") {
			result = line
		}
	}
	if len(failures) != 0 {
		return warnings, fmt.Errorf("failed to compile '%v': %v", program,
			strings.Join(failures, "; "))
	} else if !isFile(binary) {
		return warnings, fmt.Errorf("failed to compile '%v': %v", program, result)
	}
	return warnings, nil
}

func (self Installation) Install(sources string) ([]string, bool, error) {
	if self.Data == "" {
		return nil, false, fmt.Errorf("no data folder of '%v', start the terminal once",
			self.Folder)
	}
	kinds, err := os.ReadDir(sources)
	if err != nil {
		return nil, false, fmt.Errorf("failed to read MQL5 sources '%v': %w", sources, err)
	}
	var result []string
	changed, root := false, self.MQL5()
	for _, kind := range kinds {
		source := filepath.Join(sources, kind.Name(), SourceFolder)
		if !kind.IsDir() || !isDir(source) {
			continue
		}
		name := strings.ToUpper(kind.Name()[:1]) + kind.Name()[1:]
		target := filepath.Join(folderOf(root, name), SourceFolder)
		if programs, written, err := copyTree(source, target); err != nil {
			return nil, false, fmt.Errorf("failed to install '%v': %w", kind.Name(), err)
		} else {
			result, changed = append(result, programs...), changed || written
		}
	}
	if len(result) == 0 {
		return nil, false, fmt.Errorf("no MQL5 programs in '%v'", sources)
	}
	return result, changed, nil
}

func (self Installation) Compiled(programs []string) bool {
	for _, program := range programs {
		if !isFile(strings.TrimSuffix(program, filepath.Ext(program)) + ".ex5") {
			return false
		}
	}
	return true
}

func (self Installation) Compile(program string) ([]string, error) {
	if self.Editor == "" {
		return nil, fmt.Errorf("no %v in '%v'", EditorName, self.Folder)
	}
	name := strings.TrimSuffix(program, filepath.Ext(program))
	log, binary := name+".log", name+".ex5"
	for _, path := range []string{log, binary} {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("failed to remove '%v': %w", path, err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), CompileTimeout)
	defer cancel()
	root := self.WindowsPath(self.MQL5())
	command := self.command(ctx, self.Screen, self.Editor, "/compile:"+self.WindowsPath(program),
		"/include:"+root, "/log")
	var exitError *exec.ExitError
	// NOTE: MetaEditor exits with the number of compiled files; the log tells the result.
	if output, err := command.CombinedOutput(); ctx.Err() != nil {
		return nil, fmt.Errorf("MetaEditor did not finish in %v", CompileTimeout)
	} else if err != nil && !errors.As(err, &exitError) {
		return nil, fmt.Errorf("failed to run MetaEditor '%v': %w", self.Editor, err)
	} else if data, err := os.ReadFile(log); err != nil {
		return nil, fmt.Errorf("MetaEditor wrote no log (%v): %w",
			strings.TrimSpace(string(output)), err)
	} else {
		return checkLog(decodeText(data), root+`\`, filepath.Base(program), binary)
	}
}

func (self Installation) MQL5() string {
	return folderOf(self.Data, "MQL5")
}

func (self Installation) command(ctx context.Context, screen, program string,
	arguments ...string) *exec.Cmd {
	if self.Wine != "" {
		program, arguments = self.Wine, append([]string{program}, arguments...)
	}
	// NOTE: xvfb-run starts a virtual screen of Xvfb and stops it when the program ends.
	if screen != "" {
		program, arguments = screen, append([]string{"-a", "-s", "-screen 0 " + ScreenSize,
			program}, arguments...)
	}
	result := exec.CommandContext(ctx, program, arguments...)
	if self.Wine != "" {
		result.Env = append(os.Environ(), "WINEPREFIX="+self.Prefix, "WINEDEBUG=-all")
	}
	// NOTE: A timeout stops xvfb-run with Xvfb and Wine, not xvfb-run alone. Xvfb has no GPU, so
	// Mesa draws in software without warnings about DRI2 and DRI3.
	if screen != "" {
		killGroup(result)
		if result.Env == nil {
			result.Env = os.Environ()
		}
		result.Env = append(result.Env, "LIBGL_ALWAYS_SOFTWARE=1", "EGL_LOG_LEVEL=fatal")
	}
	return result
}
