package gui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
	"orion.io/tools/metabox/pkg/defaults"
)

type Geometry struct {
	X         int  `toml:"x"`
	Y         int  `toml:"y"`
	Width     int  `toml:"width"`
	Height    int  `toml:"height"`
	Maximized bool `toml:"maximized"`
}

const (
	GeometryName = "window.toml"
	MinimumSize  = 320
)

func DefaultGeometry() Geometry {
	size := struct {
		Width  int `json:"width"`
		Height int `json:"height"`
	}{Width: MinimumSize, Height: MinimumSize}
	if err := defaults.Decode(&size, "window"); err != nil {
		size.Width, size.Height = MinimumSize, MinimumSize
	}
	return Geometry{X: -1, Y: -1, Width: size.Width, Height: size.Height}
}

func LoadGeometry(path string) (Geometry, error) {
	result := DefaultGeometry()
	if _, err := toml.DecodeFile(path, &result); errors.Is(err, os.ErrNotExist) {
		return result, nil
	} else if err != nil {
		return DefaultGeometry(), fmt.Errorf("gui.LoadGeometry failed to read '%v': %w", path, err)
	}
	if result.Width < MinimumSize || result.Height < MinimumSize {
		fallback := DefaultGeometry()
		result.Width, result.Height = fallback.Width, fallback.Height
	}
	return result, nil
}

func SaveGeometry(path string, geometry Geometry) error {
	if err := internalSaveGeometry(path, geometry); err != nil {
		return fmt.Errorf("gui.SaveGeometry failed: %w", err)
	}
	return nil
}

func internalSaveGeometry(path string, geometry Geometry) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("failed to create directory '%v': %w", filepath.Dir(path), err)
	}
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create file '%v': %w", path, err)
	}
	defer func() { _ = file.Close() }()
	if err = toml.NewEncoder(file).Encode(geometry); err != nil {
		return fmt.Errorf("failed to encode window geometry: %w", err)
	}
	return file.Close()
}
