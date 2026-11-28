//go:build !windows

package main

import (
	"fmt"

	"orion.io/tools/metabox/pkg/gui"
)

func showNative(url string, geometry gui.Geometry) (gui.Geometry, error) {
	result, err := gui.Run(WindowTitle, url, geometry)
	if err != nil {
		return geometry, fmt.Errorf("failed to show window: %w", err)
	}
	return result, nil
}
