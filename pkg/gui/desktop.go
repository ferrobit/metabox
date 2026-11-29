//go:build linux && cgo

package gui

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"orion.io/tools/metabox/pkg/app"
)

const (
	ApplicationName = app.ID
	RestartVariable = "METABOX_DESKTOP_RESTARTED"
)

func InstallDesktop() (bool, error) {
	changed, err := internalInstallDesktop()
	if err != nil {
		return false, fmt.Errorf("gui.InstallDesktop failed: %w", err)
	}
	return changed, nil
}

func Restart() error {
	if os.Getenv(RestartVariable) != "" {
		return errors.New("gui.Restart failed: process was already restarted")
	}
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("gui.Restart failed to find executable: %w", err)
	}
	environment := append(os.Environ(), RestartVariable+"=1")
	if err = syscall.Exec(executable, os.Args, environment); err != nil {
		return fmt.Errorf("gui.Restart failed to execute '%v': %w", executable, err)
	}
	return nil
}

func internalInstallDesktop() (bool, error) {
	executable, err := os.Executable()
	if err != nil {
		return false, fmt.Errorf("failed to find executable: %w", err)
	}
	if executable, err = filepath.EvalSymlinks(executable); err != nil {
		return false, fmt.Errorf("failed to resolve executable '%v': %w", executable, err)
	}
	directory, err := dataDirectory()
	if err != nil {
		return false, fmt.Errorf("failed to find data directory: %w", err)
	}
	applications := filepath.Join(directory, "applications")
	icons := filepath.Join(directory, "icons", "hicolor", "256x256", "apps")
	entry := desktopEntry(executable)
	result := false
	for _, file := range []struct {
		directory string
		name      string
		data      []byte
	}{
		{icons, ApplicationName + ".png", icon},
		{applications, ApplicationName + ".desktop", entry},
	} {
		if written, err := writeChanged(file.directory, file.name, file.data); err != nil {
			return false, fmt.Errorf("failed to install '%v': %w", file.name, err)
		} else if written {
			result = true
		}
	}
	if result {
		refreshDesktop(applications)
	}
	return result, nil
}

func dataDirectory() (string, error) {
	if directory := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(directory) {
		return directory, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to find home directory: %w", err)
	}
	return filepath.Join(home, ".local", "share"), nil
}

func desktopEntry(executable string) []byte {
	return fmt.Appendf(nil, "[Desktop Entry]\nType=Application\nName=%v\n"+
		"Comment=Quotes database viewer\nExec=%v\nPath=%v\nIcon=%v\nTerminal=false\n"+
		"Categories=Office;Finance;\nStartupWMClass=%v\n", app.Name, executable,
		filepath.Dir(executable), ApplicationName, ApplicationName)
}

func writeChanged(directory, name string, data []byte) (bool, error) {
	path := filepath.Join(directory, name)
	if current, err := os.ReadFile(path); err == nil && bytes.Equal(current, data) {
		return false, nil
	} else if err = os.MkdirAll(directory, 0o755); err != nil {
		return false, fmt.Errorf("failed to create directory '%v': %w", directory, err)
	} else if err = os.WriteFile(path, data, 0o644); err != nil {
		return false, fmt.Errorf("failed to write file '%v': %w", path, err)
	}
	return true, nil
}

func refreshDesktop(applications string) {
	for _, command := range [][]string{
		{"update-desktop-database", applications},
		{"kbuildsycoca6"},
		{"kbuildsycoca5"},
	} {
		if path, err := exec.LookPath(command[0]); err == nil {
			_ = exec.Command(path, command[1:]...).Run()
		}
	}
}
