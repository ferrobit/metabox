package config

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/ferrobit/go-series"

	"orion.io/tools/metabox/pkg/market/quote"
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
	// NOTE: The filter of every data type; a new database takes the one of its type.
	Filters map[string]int `toml:"filters" json:"filters"`
}

type DatabaseOptions struct {
	Compressions []string            `json:"compressions"`
	Levels       map[string][]string `json:"levels"`
	Journals     []string            `json:"journals"`
	Types        []quote.Data        `json:"types"`
	Filters      []int               `json:"filters"`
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
	compressions := []string{series.CompressionNone, series.CompressionS2, series.CompressionZstd}
	levels := make(map[string][]string, len(compressions))
	for _, compression := range compressions {
		levels[compression] = append([]string{}, series.Levels(compression)...)
	}
	return DatabaseOptions{Compressions: compressions, Levels: levels,
		Journals: []string{series.JournalNone, series.JournalSync},
		Types:    []quote.Data{quote.DataTicks, quote.DataCandles}, Filters: series.Filters()}
}

func DefaultDatabase() Database {
	return Database{PageSize: series.DefaultFileSize, CachePages: series.DefaultCacheFiles,
		Prefetch: series.PrefetchAuto, Compression: series.CompressionS2,
		CompressionLevel: series.LevelFastest,
		CompressionDelay: int(series.DefaultCompressionDelay / time.Millisecond),
		Journal:          series.JournalNone, JournalSize: series.DefaultJournalSize,
		Filters: map[string]int{string(quote.DataTicks): series.FilterColumns,
			string(quote.DataCandles): series.FilterColumns}}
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
	}
	result.normalize()
	if err := result.Validate(); err != nil {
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
	defer func() { _ = os.Remove(temp) }()
	defer func() { _ = file.Close() }()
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
	case self.Prefetch < series.PrefetchAuto || self.Prefetch > MaxPrefetch:
		return fmt.Errorf("prefetch (%v) is out of range", self.Prefetch)
	case !slices.Contains(options.Compressions, self.Compression):
		return fmt.Errorf("unsupported compression '%v'", self.Compression)
	case !slices.Contains(options.Levels[self.levelCodec()], self.CompressionLevel):
		return fmt.Errorf("unsupported compression level '%v' of '%v'", self.CompressionLevel,
			self.Compression)
	case self.CompressionDelay < 0 || self.CompressionDelay > MaxDelay:
		return fmt.Errorf("compression delay (%v) is out of range", self.CompressionDelay)
	case !slices.Contains(options.Journals, self.Journal):
		return fmt.Errorf("unsupported journal mode '%v'", self.Journal)
	case self.JournalSize < MinJournalSize || self.JournalSize > MaxJournalSize:
		return fmt.Errorf("journal size (%v) is out of range", self.JournalSize)
	}
	for data, filter := range self.Filters {
		if !slices.Contains(options.Types, quote.Data(data)) {
			return fmt.Errorf("unknown data type '%v' of filters", data)
		} else if !slices.Contains(options.Filters, filter) {
			return fmt.Errorf("unsupported filter (%v) of '%v'", filter, data)
		}
	}
	for _, data := range options.Types {
		if _, ok := self.Filters[string(data)]; !ok {
			return fmt.Errorf("no filter for '%v'", data)
		}
	}
	return nil
}

// NOTE: Filters is a map: a copy of the settings must not share it.
func (self Database) Clone() Database {
	self.Filters = maps.Clone(self.Filters)
	return self
}

func (self Database) Create(data quote.Data, recordSize int) series.Config {
	return series.Config{FileSize: self.PageSize, RecordSize: recordSize, Type: string(data),
		Filter: self.Filters[string(data)], Compression: self.Compression,
		CompressionLevel: self.CompressionLevel,
		CompressionDelay: time.Duration(self.CompressionDelay) * time.Millisecond,
		CacheFiles:       self.CachePages, Journal: self.Journal, JournalSize: self.JournalSize,
		Prefetch: self.Prefetch}
}

func (self Database) Open() series.Config {
	return series.Config{CacheFiles: self.CachePages, Prefetch: self.Prefetch}
}

// NOTE: The level of no compression is kept for the next codec, any known name will do.
func (self Database) levelCodec() string {
	if self.Compression == series.CompressionNone {
		return series.CompressionZstd
	}
	return self.Compression
}

// NOTE: The default level of S2 is its fastest one, older settings name it so.
func (self *Database) normalize() {
	if self.Compression == series.CompressionS2 && self.CompressionLevel == series.LevelDefault {
		self.CompressionLevel = series.LevelFastest
	}
}
