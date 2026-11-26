package gui

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
)

func Run(title, url string, geometry Geometry) (Geometry, error) {
	if err := internalRun(url); err != nil {
		return geometry, fmt.Errorf("gui.Run failed: %w", err)
	}
	return geometry, nil
}

func InstallDesktop() (bool, error) {
	return false, nil
}

func Restart() error {
	return errors.New("gui.Restart failed: restart is not supported on Windows")
}

func internalRun(url string) error {
	// NOTE: Windows has no embedded WebKitGTK window, so the default browser shows the UI.
	if err := exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start(); err != nil {
		return fmt.Errorf("failed to open browser for '%v': %w", url, err)
	}
	fmt.Fprintf(os.Stderr, "metabox is running at %v, press Ctrl+C to stop\n", url)
	interrupts := make(chan os.Signal, 1)
	signal.Notify(interrupts, os.Interrupt)
	defer signal.Stop(interrupts)
	<-interrupts
	return nil
}
