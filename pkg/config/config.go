package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

type Config struct {
	DataPath  string   `toml:"data_path"`
	Directory string   `toml:"-"`
	Database  Database `toml:"-"`
}

const (
	ConfigName    = "config.toml"
	DirectoryName = "metabox"
	DownloadsName = "downloads"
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

// NOTE: Archives that are downloaded from the web lie in the cache of the user:
// '~/.cache/metabox/downloads' on Linux.
func Downloads() (string, error) {
	directory, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("config.Downloads failed to find user cache directory: %w", err)
	}
	return filepath.Join(directory, DirectoryName, DownloadsName), nil
}

func LoadFrom(directory string) (Config, error) {
	result, err := internalLoad(directory)
	if err != nil {
		return Config{}, fmt.Errorf("config.LoadFrom failed: %w", err)
	}
	return result, nil
}

func SaveDataPath(directory, dataPath string) error {
	if !filepath.IsAbs(dataPath) {
		return fmt.Errorf("config.SaveDataPath failed: path '%v' is not absolute", dataPath)
	}
	result := Config{DataPath: getDefaults().DataPath}
	path := filepath.Join(directory, ConfigName)
	if _, err := toml.DecodeFile(path, &result); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("config.SaveDataPath failed to read config '%v': %w", path, err)
	}
	result.DataPath = filepath.Clean(dataPath)
	if err := writeToml(directory, ConfigName, result); err != nil {
		return fmt.Errorf("config.SaveDataPath failed: %w", err)
	}
	return nil
}

func internalLoad(directory string) (Config, error) {
	defaults, err := LoadDefaults()
	if err != nil {
		return Config{}, fmt.Errorf("failed to load defaults: %w", err)
	}
	result := Config{DataPath: defaults.DataPath}
	path := filepath.Join(directory, ConfigName)
	if _, err = toml.DecodeFile(path, &result); errors.Is(err, os.ErrNotExist) {
		if err = writeConfig(directory, path, result); err != nil {
			return Config{}, fmt.Errorf("failed to create config '%v': %w", path, err)
		}
	} else if err != nil {
		return Config{}, fmt.Errorf("failed to read config '%v': %w", path, err)
	}
	if !filepath.IsAbs(result.DataPath) {
		result.DataPath = filepath.Join(directory, result.DataPath)
	}
	if err = os.MkdirAll(result.DataPath, 0o755); err != nil {
		return Config{}, fmt.Errorf("failed to create data directory '%v': %w", result.DataPath,
			err)
	}
	database, err := readDatabase(filepath.Join(directory, DatabaseName))
	if err != nil {
		return Config{}, err
	}
	result.Directory, result.Database = directory, database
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
	defer func() { _ = file.Close() }()
	if err = toml.NewEncoder(file).Encode(config); err != nil {
		return fmt.Errorf("failed to encode config: %w", err)
	}
	return file.Close()
}
