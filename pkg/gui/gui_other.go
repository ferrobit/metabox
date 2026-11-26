//go:build !windows && (!linux || !cgo)

package gui

import "errors"

func Run(title, url string, geometry Geometry) (Geometry, error) {
	return geometry, errors.New("gui.Run failed: GUI mode needs Linux and cgo")
}

func InstallDesktop() (bool, error) {
	return false, nil
}

func Restart() error {
	return errors.New("gui.Restart failed: GUI mode needs Linux and cgo")
}
