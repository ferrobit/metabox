package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

type Config struct {
	DataPath string `toml:"data_path"`
}

const (
	ConfigName    = "config.toml"
	DataName      = "data"
	DirectoryName = "metabox"
)

func Load() (Config, error) {
	directory, err := os.UserConfigDir()
	if err != nil {
		return Config{}, fmt.Errorf("config.Load failed to find user config directory: %w", err)
	}
	result, err := internalLoad(filepath.Join(directory, DirectoryName))
	if err != nil {
		return Config{}, fmt.Errorf("config.Load failed: %w", err)
	}
	return result, nil
}

func LoadFrom(directory string) (Config, error) {
	result, err := internalLoad(directory)
	if err != nil {
		return Config{}, fmt.Errorf("config.LoadFrom failed: %w", err)
	}
	return result, nil
}

func internalLoad(directory string) (Config, error) {
	result := Config{DataPath: DataName}
	path := filepath.Join(directory, ConfigName)
	if _, err := toml.DecodeFile(path, &result); errors.Is(err, os.ErrNotExist) {
		if err = writeConfig(directory, path, result); err != nil {
			return Config{}, fmt.Errorf("failed to create config '%v': %w", path, err)
		}
	} else if err != nil {
		return Config{}, fmt.Errorf("failed to read config '%v': %w", path, err)
	}
	if !filepath.IsAbs(result.DataPath) {
		result.DataPath = filepath.Join(directory, result.DataPath)
	}
	if err := os.MkdirAll(result.DataPath, 0o755); err != nil {
		return Config{}, fmt.Errorf("failed to create data directory '%v': %w", result.DataPath,
			err)
	}
	return result, nil
}

func writeConfig(directory, path string, config Config) error {
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return fmt.Errorf("failed to create directory '%v': %w", directory, err)
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return fmt.Errorf("failed to open file '%v': %w", path, err)
	}
	defer file.Close()
	if err = toml.NewEncoder(file).Encode(config); err != nil {
		return fmt.Errorf("failed to encode config: %w", err)
	}
	return file.Close()
}
