//go:build !linux || !cgo

package gui

import "errors"

func Run(title, url string, geometry Geometry) (Geometry, error) {
	return geometry, errors.New("gui.Run failed: GUI mode needs Linux and cgo")
}
