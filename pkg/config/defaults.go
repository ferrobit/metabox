package config

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/ferrobit/go-series"
	"orion.io/tools/metabox/pkg/defaults"
	"orion.io/tools/metabox/pkg/market/providers/mt5/launcher"
)

// NOTE: Defaults are the built-in settings of the server, read from pkg/defaults/defaults.json: a
// NOTE: default is changed there, never in the code. The web page gets them through the settings
// NOTE: API. Levels holds the default level of every codec; the database takes the
// NOTE: one of its codec unless it names its own. Empty paths of MetaTrader are the search paths
// NOTE: of the system.
type Defaults struct {
	DataPath       string            `json:"dataPath"`
	Database       Database          `json:"database"`
	Levels         map[string]string `json:"compressionLevels"`
	BenchmarkSize  int64             `json:"benchmarkSize"`
	DatabaseIdle   int               `json:"databaseIdleSeconds"`
	DatabaseMemory int64             `json:"databaseMemory"`
	DownloadQueue  int               `json:"downloadQueue"`
	LogFile        LogFile           `json:"logFile"`
	MetaTrader     MetaTrader        `json:"metatrader"`
}

var loadDefaults = sync.OnceValues(func() (Defaults, error) {
	return parseDefaults(defaults.Data())
})

func LoadDefaults() (Defaults, error) {
	result, err := loadDefaults()
	if err != nil {
		return Defaults{}, fmt.Errorf("config.LoadDefaults failed: %w", err)
	}
	return result.Clone(), nil
}

func DefaultLevels() map[string]string {
	return maps.Clone(getDefaults().Levels)
}

func DefaultBenchmarkSize() int64 {
	return getDefaults().BenchmarkSize
}

// NOTE: A database read for a chart is closed when nobody has read it for this time.
func DefaultDatabaseIdle() time.Duration {
	return time.Duration(max(getDefaults().DatabaseIdle, 1)) * time.Second
}

// NOTE: The unpacked pages of all open databases together stay within this many bytes, see
// series.SetMemoryLimit.
func DefaultDatabaseMemory() int64 {
	return getDefaults().DatabaseMemory
}

// NOTE: A download from the web keeps at most this many downloaded archives that wait for the
// import.
func DefaultDownloadQueue() int {
	return max(getDefaults().DownloadQueue, 1)
}

// NOTE: A broken defaults.json gives empty defaults here; Load and LoadDefaults tell the error.
func getDefaults() Defaults {
	if result, err := loadDefaults(); err == nil {
		return result
	}
	return Defaults{}
}

func parseDefaults(data []byte) (Defaults, error) {
	var result Defaults
	if err := defaults.DecodeFrom(data, &result.DataPath, "dataPath"); err != nil {
		return Defaults{}, err
	} else if err = defaults.DecodeFrom(data, &result.Database, "database"); err != nil {
		return Defaults{}, err
	} else if err = defaults.DecodeFrom(data, &result.Levels, "compressionLevels"); err != nil {
		return Defaults{}, err
	} else if err = defaults.DecodeFrom(data, &result.BenchmarkSize, "benchmarkSize"); err != nil {
		return Defaults{}, err
	} else if err = defaults.DecodeFrom(data, &result.DatabaseIdle,
		"databaseIdleSeconds"); err != nil {
		return Defaults{}, err
	} else if err = defaults.DecodeFrom(data, &result.DatabaseMemory, "databaseMemory"); err != nil {
	} else if err = defaults.DecodeFrom(data, &result.DownloadQueue, "downloadQueue"); err != nil {
		return Defaults{}, err
	} else if err = defaults.DecodeFrom(data, &result.LogFile, "logFile"); err != nil {
		return Defaults{}, err
	} else if err = defaults.DecodeFrom(data, &result.MetaTrader, "metatrader"); err != nil {
		return Defaults{}, err
	} else if err = result.check(); err != nil {
		return Defaults{}, fmt.Errorf("failed to check '%v': %w", defaults.FileName, err)
	}
	return result, nil
}

func (self Defaults) Clone() Defaults {
	self.Database, self.Levels = self.Database.Clone(), maps.Clone(self.Levels)
	self.MetaTrader.Paths = slices.Clone(self.MetaTrader.Paths)
	return self
}

// NOTE: Without cgo misa77 is not built in: the default codec of go-series takes its place.
func (self *Defaults) check() error {
	var err error
	database := &self.Database
	if strings.HasPrefix(database.Compression, series.CompressionMisa77) &&
		series.DefaultCompression() != series.CompressionMisa77EC {
		database.Compression, database.CompressionLevel = series.DefaultCompression(), ""
	}
	if database.CompressionLevel == "" {
		database.CompressionLevel = self.Levels[database.levelCodec()]
	}
	for _, compression := range series.Compressions() {
		if levels := series.Levels(compression); len(levels) == 0 {
			continue
		} else if level, ok := self.Levels[compression]; !ok {
			return fmt.Errorf("no default level of '%v'", compression)
		} else if !slices.Contains(levels, level) {
			return fmt.Errorf("unsupported default level '%v' of '%v'", level, compression)
		}
	}
	for compression := range self.Levels {
		if len(series.Levels(compression)) == 0 {
			return fmt.Errorf("default level of unknown codec '%v'", compression)
		}
	}
	if self.DataPath == "" {
		return errors.New("empty data path")
	} else if err = database.Validate(); err != nil {
		return fmt.Errorf("failed to check database: %w", err)
	} else if self.BenchmarkSize <= 0 {
		return fmt.Errorf("benchmark size (%v) is out of range", self.BenchmarkSize)
	} else if self.DatabaseIdle <= 0 {
		return fmt.Errorf("database idle time (%v) is out of range", self.DatabaseIdle)
	} else if self.DatabaseMemory <= 0 {
		return fmt.Errorf("database memory (%v) is out of range", self.DatabaseMemory)
	} else if self.DownloadQueue <= 0 {
		return fmt.Errorf("download queue (%v) is out of range", self.DownloadQueue)
	} else if self.LogFile, err = self.LogFile.Normalize(); err != nil {
		return fmt.Errorf("failed to check log file: %w", err)
	} else if self.MetaTrader, err = self.MetaTrader.Normalize(); err != nil {
		return fmt.Errorf("failed to check MetaTrader: %w", err)
	}
	if len(self.MetaTrader.Paths) == 0 {
		self.MetaTrader.Paths = nil
	}
	return nil
}

func (self Defaults) metaTrader() MetaTrader {
	result := self.MetaTrader
	if len(result.Paths) == 0 {
		result.Paths = launcher.DefaultPaths()
	} else {
		result.Paths = slices.Clone(result.Paths)
	}
	return result
}
