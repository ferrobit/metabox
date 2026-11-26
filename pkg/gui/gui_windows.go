package gui

import (
	"errors"
	"fmt"
	"os/exec"
)

func Run(title, url string, geometry Geometry) (Geometry, error) {
	if err := OpenBrowser(url); err != nil {
		return geometry, fmt.Errorf("gui.Run failed: %w", err)
	}
	return geometry, nil
}

func OpenBrowser(url string) error {
	// NOTE: Windows has no embedded WebKitGTK window, so the default browser shows the UI.
	if err := exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start(); err != nil {
		return fmt.Errorf("gui.OpenBrowser failed for '%v': %w", url, err)
	}
	return nil
}

func InstallDesktop() (bool, error) {
	return false, nil
}

func Restart() error {
	return errors.New("gui.Restart failed: restart is not supported on Windows")
}
