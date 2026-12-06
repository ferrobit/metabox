package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
	"orion.io/tools/metabox/pkg/market/providers/mt5/launcher"
)

// NOTE: LogFile tells whether metabox writes its log to a file and to which one; an empty path is
// NOTE: the default one, metabox.log next to the program.
type LogFile struct {
	Enabled bool   `toml:"enabled" json:"enabled"`
	Path    string `toml:"path" json:"path"`
}

const (
	LogFileName    = "log.toml"
	DefaultLogName = "metabox.log"
)

func DefaultLogFile() LogFile {
	return LogFile{Enabled: true}
}

// NOTE: DefaultLogPath is metabox.log next to the program, in the cache of the user when the
// NOTE: program is not known.
func DefaultLogPath() string {
	if program, err := os.Executable(); err == nil {
		return filepath.Join(filepath.Dir(program), DefaultLogName)
	} else if directory, err := os.UserCacheDir(); err == nil {
		return filepath.Join(directory, DirectoryName, DefaultLogName)
	}
	return filepath.Join(os.TempDir(), DefaultLogName)
}

func LoadLogFile(directory string) (LogFile, error) {
	if directory == "" {
		return DefaultLogFile(), nil
	}
	path := filepath.Join(directory, LogFileName)
	result := DefaultLogFile()
	if _, err := toml.DecodeFile(path, &result); errors.Is(err, os.ErrNotExist) {
		return DefaultLogFile(), nil
	} else if err != nil {
		return DefaultLogFile(), fmt.Errorf("config.LoadLogFile failed to read '%v': %w", path,
			err)
	} else if result, err = result.Normalize(); err != nil {
		return DefaultLogFile(), fmt.Errorf("config.LoadLogFile failed to check '%v': %w", path,
			err)
	}
	return result, nil
}

func SaveLogFile(directory string, logFile LogFile) (LogFile, error) {
	normalized, err := logFile.Normalize()
	if err != nil {
		return LogFile{}, fmt.Errorf("config.SaveLogFile failed: %w", err)
	} else if directory == "" {
		return normalized, nil
	} else if err = writeToml(directory, LogFileName, normalized); err != nil {
		return LogFile{}, fmt.Errorf("config.SaveLogFile failed: %w", err)
	}
	return normalized, nil
}

// NOTE: Normalize expands ~ and the variables of the path; the default path becomes empty.
func (self LogFile) Normalize() (LogFile, error) {
	result := self
	if result.Path = strings.TrimSpace(self.Path); result.Path == "" {
		return result, nil
	} else if result.Path = launcher.ExpandPath(result.Path); !filepath.IsAbs(result.Path) {
		return LogFile{}, fmt.Errorf("log file path '%v' is not absolute", self.Path)
	} else if len(result.Path) > MaxPathLength {
		return LogFile{}, fmt.Errorf("log file path is longer than %v bytes", MaxPathLength)
	} else if result.Path = filepath.Clean(result.Path); result.Path == DefaultLogPath() {
		result.Path = ""
	}
	return result, nil
}

// NOTE: File is the path the log goes to: the one of the settings or the default one.
func (self LogFile) File() string {
	if self.Path == "" {
		return DefaultLogPath()
	}
	return self.Path
}
