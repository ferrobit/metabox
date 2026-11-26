package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/BurntSushi/toml"
	"orion.io/tools/metabox/pkg/database/sequence"
)

type Database struct {
	PageSize         int    `toml:"page_size" json:"pageSize"`
	CachePages       int    `toml:"cache_pages" json:"cachePages"`
	Prefetch         int    `toml:"prefetch" json:"prefetch"`
	Compression      string `toml:"compression" json:"compression"`
	CompressionLevel string `toml:"compression_level" json:"compressionLevel"`
	CompressionDelay int    `toml:"compression_delay_ms" json:"compressionDelayMs"`
	Journal          string `toml:"journal" json:"journal"`
	JournalSize      int    `toml:"journal_size" json:"journalSize"`
}

type DatabaseOptions struct {
	Compressions []string `json:"compressions"`
	Levels       []string `json:"levels"`
	Journals     []string `json:"journals"`
}

const (
	DatabaseName   = "database.toml"
	MinPageSize    = 64 << 10
	MaxPageSize    = 1 << 30
	MaxCachePages  = 4096
	MaxPrefetch    = 256
	MaxDelay       = 3600000
	MinJournalSize = 1 << 20
	MaxJournalSize = 1 << 32
)

func Options() DatabaseOptions {
	return DatabaseOptions{
		Compressions: []string{sequence.CompressionNone, sequence.CompressionS2,
			sequence.CompressionZstd},
		Levels: []string{sequence.LevelFastest, sequence.LevelDefault, sequence.LevelBetter,
			sequence.LevelBest},
		Journals: []string{sequence.JournalNone, sequence.JournalSync}}
}

func DefaultDatabase() Database {
	return Database{PageSize: sequence.DefaultFileSize, CachePages: sequence.DefaultCacheFiles,
		Prefetch: sequence.PrefetchAuto, Compression: sequence.CompressionS2,
		CompressionLevel: sequence.LevelFastest,
		CompressionDelay: int(sequence.DefaultCompressionDelay / time.Millisecond),
		Journal:          sequence.JournalNone, JournalSize: sequence.DefaultJournalSize}
}

func LoadDatabase(directory string) (Database, error) {
	result, err := readDatabase(filepath.Join(directory, DatabaseName))
	if err != nil {
		return Database{}, fmt.Errorf("config.LoadDatabase failed: %w", err)
	}
	return result, nil
}

func SaveDatabase(directory string, database Database) error {
	if err := database.Validate(); err != nil {
		return fmt.Errorf("config.SaveDatabase failed: %w", err)
	} else if err = writeToml(directory, DatabaseName, database); err != nil {
		return fmt.Errorf("config.SaveDatabase failed: %w", err)
	}
	return nil
}

func readDatabase(path string) (Database, error) {
	result := DefaultDatabase()
	if _, err := toml.DecodeFile(path, &result); errors.Is(err, os.ErrNotExist) {
		return DefaultDatabase(), nil
	} else if err != nil {
		return Database{}, fmt.Errorf("failed to read database settings '%v': %w", path, err)
	} else if err = result.Validate(); err != nil {
		return Database{}, fmt.Errorf("failed to check database settings '%v': %w", path, err)
	}
	return result, nil
}

func writeToml(directory, name string, value any) error {
	path := filepath.Join(directory, name)
	temp := path + ".tmp"
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return fmt.Errorf("failed to create directory '%v': %w", directory, err)
	}
	file, err := os.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return fmt.Errorf("failed to open file '%v': %w", temp, err)
	}
	defer os.Remove(temp)
	defer file.Close()
	if err = toml.NewEncoder(file).Encode(value); err != nil {
		return fmt.Errorf("failed to encode '%v': %w", name, err)
	} else if err = file.Close(); err != nil {
		return fmt.Errorf("failed to close file '%v': %w", temp, err)
	} else if err = os.Rename(temp, path); err != nil {
		return fmt.Errorf("failed to replace file '%v': %w", path, err)
	}
	return nil
}

func (self Database) Validate() error {
	options := Options()
	switch {
	case self.PageSize < MinPageSize || self.PageSize > MaxPageSize:
		return fmt.Errorf("page size (%v) is out of range", self.PageSize)
	case self.CachePages < 1 || self.CachePages > MaxCachePages:
		return fmt.Errorf("cache size (%v) is out of range", self.CachePages)
	case self.Prefetch < sequence.PrefetchAuto || self.Prefetch > MaxPrefetch:
		return fmt.Errorf("prefetch (%v) is out of range", self.Prefetch)
	case !slices.Contains(options.Compressions, self.Compression):
		return fmt.Errorf("unsupported compression '%v'", self.Compression)
	case !slices.Contains(options.Levels, self.CompressionLevel):
		return fmt.Errorf("unsupported compression level '%v'", self.CompressionLevel)
	case self.CompressionDelay < 0 || self.CompressionDelay > MaxDelay:
		return fmt.Errorf("compression delay (%v) is out of range", self.CompressionDelay)
	case !slices.Contains(options.Journals, self.Journal):
		return fmt.Errorf("unsupported journal mode '%v'", self.Journal)
	case self.JournalSize < MinJournalSize || self.JournalSize > MaxJournalSize:
		return fmt.Errorf("journal size (%v) is out of range", self.JournalSize)
	}
	return nil
}

func (self Database) Create(recordSize int) sequence.Config {
	return sequence.Config{FileSize: self.PageSize, RecordSize: recordSize,
		Compression: self.Compression, CompressionLevel: self.CompressionLevel,
		CompressionDelay: time.Duration(self.CompressionDelay) * time.Millisecond,
		CacheFiles:       self.CachePages, Journal: self.Journal, JournalSize: self.JournalSize,
		Prefetch: self.Prefetch}
}

func (self Database) Open() sequence.Config {
	return sequence.Config{CacheFiles: self.CachePages, Prefetch: self.Prefetch}
}
