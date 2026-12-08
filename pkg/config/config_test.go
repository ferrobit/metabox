package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/ferrobit/go-series"
	"github.com/stretchr/testify/require"

	"orion.io/tools/metabox/pkg/defaults"
	"orion.io/tools/metabox/pkg/market/quote"
)

func TestDownloads_UserCacheDir(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	path, err := Downloads()
	require.NoError(t, err)
	require.Equal(t, filepath.Join(cache, "metabox", "downloads"), path)
	if runtime.GOOS == "linux" {
		t.Setenv("XDG_CACHE_HOME", "")
		t.Setenv("HOME", "")
		_, err = Downloads()
		require.ErrorContains(t, err, "config.Downloads failed to find user cache directory")
	}
}

func TestLoad_UserConfigDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", home)
	result, err := Load()
	require.NoError(t, err)
	require.Equal(t, filepath.Join(home, DirectoryName, getDefaults().DataPath), result.DataPath)
	require.FileExists(t, filepath.Join(home, DirectoryName, ConfigName))
	require.DirExists(t, result.DataPath)
}

func TestLoadDatabase_Settings(t *testing.T) {
	{
		directory := t.TempDir()
		result, err := LoadDatabase(directory)
		require.NoError(t, err)
		require.Equal(t, DefaultDatabase(), result)
		require.NoError(t, DefaultDatabase().Validate())
		clone := result.Clone()
		clone.Filters[string(quote.DataTicks)] = -1
		require.Equal(t, DefaultDatabase(), result)
	}
	{
		directory := t.TempDir()
		database := DefaultDatabase()
		database.PageSize, database.CachePages, database.Prefetch = 8<<20, 12, 6
		database.Compression, database.Journal = "zstd", "sync"
		database.Filters[string(quote.DataTicks)] = series.FilterColumns
		database.Filters[string(quote.DataCandles)] = series.FilterKeyColumn
		require.NoError(t, SaveDatabase(directory, database))
		result, err := LoadDatabase(directory)
		require.NoError(t, err)
		require.Equal(t, database, result)
		config, err := LoadFrom(directory)
		require.NoError(t, err)
		require.Equal(t, database, config.Database)
		require.Equal(t, directory, config.Directory)
		create := database.Create(quote.DataTicks, 24)
		require.Equal(t, 8<<20, create.FileSize)
		require.Equal(t, 24, create.RecordSize)
		require.Equal(t, "ticks", create.Type)
		require.Equal(t, series.FilterColumns, create.Filter)
		require.Equal(t, series.FilterKeyColumn, database.Create(quote.DataCandles, 64).Filter)
		require.Equal(t, "zstd", create.Compression)
		require.Equal(t, 12, create.CacheFiles)
		require.Equal(t, 6, create.Prefetch)
		require.Equal(t, time.Duration(DefaultDatabase().CompressionDelay)*time.Millisecond,
			create.CompressionDelay)
		open := database.Open()
		require.Equal(t, 12, open.CacheFiles)
		require.Equal(t, 6, open.Prefetch)
		require.Zero(t, open.FileSize)
	}
	{
		directory := t.TempDir()
		path := filepath.Join(directory, DatabaseName)
		require.NoError(t, os.WriteFile(path, []byte("page_size = "), 0o644))
		_, err := LoadDatabase(directory)
		require.Error(t, err)
		_, err = LoadFrom(directory)
		require.Error(t, err)
		require.NoError(t, os.WriteFile(path, []byte("page_size = 1\n"), 0o644))
		_, err = LoadDatabase(directory)
		require.Error(t, err)
		require.NoError(t, os.WriteFile(path, []byte("page_size = 4194304\n"), 0o644))
		result, err := LoadDatabase(directory)
		require.NoError(t, err)
		require.Equal(t, 4<<20, result.PageSize)
		require.Equal(t, DefaultDatabase().Filters, result.Filters)
		require.NoError(t, os.WriteFile(path, []byte("[filters]\nticks = 1\n"), 0o644))
		result, err = LoadDatabase(directory)
		require.NoError(t, err)
		require.Equal(t, map[string]int{"ticks": series.FilterColumns,
			"candles": DefaultDatabase().Filters["candles"]}, result.Filters)
		data := []byte("compression = \"s2\"\ncompression_level = \"default\"\n")
		require.NoError(t, os.WriteFile(path, data, 0o644))
		result, err = LoadDatabase(directory)
		require.NoError(t, err)
		require.Equal(t, series.LevelFastest, result.CompressionLevel)
		data = []byte("compression = \"zstd\"\ncompression_level = \"default\"\n")
		require.NoError(t, os.WriteFile(path, data, 0o644))
		result, err = LoadDatabase(directory)
		require.NoError(t, err)
		require.Equal(t, series.LevelDefault, result.CompressionLevel)
		data = []byte("compression = \"s2\"\ncompression_level = \"max\"\n")
		require.NoError(t, os.WriteFile(path, data, 0o644))
		_, err = LoadDatabase(directory)
		require.ErrorContains(t, err, "unsupported compression level 'max' of 's2'")
	}
}

func TestLoadDefaults_File(t *testing.T) {
	{
		result, err := LoadDefaults()
		require.NoError(t, err)
		require.Equal(t, DefaultDatabase(), result.Database)
		require.Equal(t, DefaultLevels(), result.Levels)
		require.Equal(t, DefaultBenchmarkSize(), result.BenchmarkSize)
		require.Equal(t, DefaultDatabaseMemory(), result.DatabaseMemory)
		require.Positive(t, result.DatabaseMemory)
		require.Equal(t, DefaultDownloadQueue(), result.DownloadQueue)
		require.Equal(t, DefaultLogFile(), result.LogFile)
		require.Equal(t, getDefaults().DataPath, result.DataPath)
		require.NoError(t, result.Database.Validate())
		require.Equal(t, result.Levels[result.Database.Compression], result.Database.CompressionLevel)
		require.NotEmpty(t, DefaultMetaTrader().Paths)
		result.Database.Filters[string(quote.DataTicks)] = -1
		result.Levels[series.CompressionS2] = "max"
		require.Equal(t, getDefaults().Database, DefaultDatabase())
		require.Equal(t, getDefaults().Levels, DefaultLevels())
	}
	{
		result, err := parseDefaults(editDefaults(t, func(value map[string]any) {
			value["database"].(map[string]any)["compression"] = series.CompressionMisa77
			value["metatrader"].(map[string]any)["paths"] = []string{" /opt/mt5 ", "/opt/mt5"}
		}))
		require.NoError(t, err)
		compression := series.CompressionMisa77
		if series.DefaultCompression() != series.CompressionMisa77EC {
			compression = series.DefaultCompression()
		}
		require.Equal(t, compression, result.Database.Compression)
		require.Equal(t, result.Levels[compression], result.Database.CompressionLevel)
		require.Equal(t, []string{"/opt/mt5"}, result.metaTrader().Paths)
	}
	{
		result, err := parseDefaults(editDefaults(t, func(value map[string]any) {
			value["database"].(map[string]any)["compression"] = series.CompressionNone
		}))
		require.NoError(t, err)
		require.Equal(t, result.Levels[series.CompressionZstd], result.Database.CompressionLevel)
		result, err = parseDefaults(editDefaults(t, func(value map[string]any) {
			value["database"].(map[string]any)["compression"] = series.CompressionZstd
			value["database"].(map[string]any)["compressionLevel"] = series.LevelBest
		}))
		require.NoError(t, err)
		require.Equal(t, series.LevelBest, result.Database.CompressionLevel)
	}
	requireDefaultsError(t, "unknown field", func(value map[string]any) {
		value["database"].(map[string]any)["unknown"] = 1
	})
	requireDefaultsError(t, "no default level of 'zstd'", func(value map[string]any) {
		delete(value["compressionLevels"].(map[string]any), series.CompressionZstd)
	})
	requireDefaultsError(t, "unsupported default level 'default' of 's2'",
		func(value map[string]any) {
			value["compressionLevels"].(map[string]any)[series.CompressionS2] = series.LevelDefault
		})
	requireDefaultsError(t, "default level of unknown codec 'lz4'", func(value map[string]any) {
		value["compressionLevels"].(map[string]any)["lz4"] = series.LevelBest
	})
	requireDefaultsError(t, "empty data path", func(value map[string]any) { value["dataPath"] = "" })
	requireDefaultsError(t, "failed to check database", func(value map[string]any) {
		value["database"].(map[string]any)["pageSize"] = 1
	})
	requireDefaultsError(t, "benchmark size (0) is out of range", func(value map[string]any) {
		value["benchmarkSize"] = 0
	})
	requireDefaultsError(t, "database idle time (0) is out of range", func(value map[string]any) {
		value["databaseIdleSeconds"] = 0
	})
	requireDefaultsError(t, "database memory (0) is out of range", func(value map[string]any) {
		value["databaseMemory"] = 0
	})
	requireDefaultsError(t, "download queue (0) is out of range", func(value map[string]any) {
		value["downloadQueue"] = 0
	})
	requireDefaultsError(t, "failed to check log file", func(value map[string]any) {
		value["logFile"].(map[string]any)["path"] = "log"
	})
	requireDefaultsError(t, "failed to check MetaTrader", func(value map[string]any) {
		value["metatrader"].(map[string]any)["firstPort"] = 80
	})
}

func TestLoadLogFile_Settings(t *testing.T) {
	{
		result, err := LoadLogFile("")
		require.NoError(t, err)
		require.Equal(t, DefaultLogFile(), result)
		require.Equal(t, DefaultLogName, filepath.Base(result.File()))
	}
	directory := t.TempDir()
	{
		result, err := LoadLogFile(directory)
		require.NoError(t, err)
		require.True(t, result.Enabled)
		require.Empty(t, result.Path)
	}
	{
		path := filepath.Join(directory, "logs", "box.log")
		saved, err := SaveLogFile(directory, LogFile{Path: " " + path + " "})
		require.NoError(t, err)
		require.Equal(t, LogFile{Path: path}, saved)
		result, err := LoadLogFile(directory)
		require.NoError(t, err)
		require.Equal(t, saved, result)
		require.Equal(t, path, result.File())
	}
	{
		saved, err := SaveLogFile(directory, LogFile{Enabled: true, Path: DefaultLogPath()})
		require.NoError(t, err)
		require.Equal(t, DefaultLogFile(), saved)
		saved, err = SaveLogFile("", LogFile{Path: "~/box.log"})
		require.NoError(t, err)
		require.True(t, filepath.IsAbs(saved.Path))
	}
	{
		_, err := SaveLogFile(directory, LogFile{Path: "box.log"})
		require.ErrorContains(t, err, "is not absolute")
		_, err = SaveLogFile(directory, LogFile{Path: "/" + string(make([]byte, MaxPathLength))})
		require.ErrorContains(t, err, "longer than")
		require.NoError(t, os.WriteFile(filepath.Join(directory, LogFileName),
			[]byte("path = \"box.log\"\n"), 0o644))
		result, err := LoadLogFile(directory)
		require.ErrorContains(t, err, "failed to check")
		require.Equal(t, DefaultLogFile(), result)
		require.NoError(t, os.WriteFile(filepath.Join(directory, LogFileName), []byte("path = "),
			0o644))
		_, err = LoadLogFile(directory)
		require.ErrorContains(t, err, "failed to read")
	}
}

func TestLoadMetaTrader_Settings(t *testing.T) {
	directory := t.TempDir()
	{
		result, err := LoadMetaTrader(directory)
		require.NoError(t, err)
		require.Equal(t, DefaultMetaTrader(), result)
		require.NotZero(t, result.FirstPort)
		require.NotEmpty(t, result.Paths)
	}
	{
		result, err := LoadMetaTrader("")
		require.NoError(t, err)
		require.Equal(t, DefaultMetaTrader(), result)
	}
	{
		path := filepath.Join(directory, MetaTraderName)
		require.NoError(t, os.WriteFile(path, []byte("first_port = 9100\nlast_port = 9109\n"+
			"paths = [\" /opt/mt5 \", \"\", \"/opt/mt5\"]\nsymbol = \" GBPUSD \"\nwine = \"\"\n"), 0o644))
		result, err := LoadMetaTrader(directory)
		require.NoError(t, err)
		require.Equal(t, MetaTrader{FirstPort: 9100, LastPort: 9109, Paths: []string{"/opt/mt5"},
			Symbol: "GBPUSD", Timer: DefaultMetaTrader().Timer, Wine: "wine",
			Screen: DefaultMetaTrader().Screen}, result)
		require.NoError(t, os.WriteFile(path, []byte("first_port = 80\n"), 0o644))
		_, err = LoadMetaTrader(directory)
		require.ErrorContains(t, err, "first port (80) is out of range")
		require.NoError(t, os.WriteFile(path, []byte("screen = \"tv\"\n"), 0o644))
		_, err = LoadMetaTrader(directory)
		require.ErrorContains(t, err, "invalid screen of MetaEditor 'tv'")
		require.NoError(t, os.WriteFile(path, []byte("first_port = \"x\"\n"), 0o644))
		_, err = LoadMetaTrader(directory)
		require.ErrorContains(t, err, "failed to read")
	}
}

func TestLoadFrom_Config(t *testing.T) {
	{
		directory := t.TempDir()
		first, err := LoadFrom(directory)
		require.NoError(t, err)
		second, err := LoadFrom(directory)
		require.NoError(t, err)
		require.Equal(t, first, second)
		data, err := os.ReadFile(filepath.Join(directory, ConfigName))
		require.NoError(t, err)
		require.Equal(t, "data_path = \"data\"\n", string(data))
	}
	{
		directory, target := t.TempDir(), filepath.Join(t.TempDir(), "quotes")
		path := filepath.Join(directory, ConfigName)
		require.NoError(t, os.WriteFile(path, []byte("data_path = \""+target+"\"\n"), 0o644))
		result, err := LoadFrom(directory)
		require.NoError(t, err)
		require.Equal(t, target, result.DataPath)
		require.DirExists(t, target)
	}
	{
		directory := t.TempDir()
		path := filepath.Join(directory, ConfigName)
		require.NoError(t, os.WriteFile(path, []byte("data_path = "), 0o644))
		_, err := LoadFrom(directory)
		require.Error(t, err)
	}
}

func TestSaveDataPath_Config(t *testing.T) {
	{
		directory, target := t.TempDir(), t.TempDir()
		_, err := LoadFrom(directory)
		require.NoError(t, err)
		require.NoError(t, SaveDataPath(directory, target))
		result, err := LoadFrom(directory)
		require.NoError(t, err)
		require.Equal(t, target, result.DataPath)
	}
	{
		directory := t.TempDir()
		require.Error(t, SaveDataPath(directory, "data"))
		path := filepath.Join(directory, ConfigName)
		require.NoError(t, os.WriteFile(path, []byte("data_path = "), 0o644))
		require.Error(t, SaveDataPath(directory, t.TempDir()))
	}
	{
		directory := filepath.Join(t.TempDir(), "file")
		require.NoError(t, os.WriteFile(directory, nil, 0o644))
		require.Error(t, SaveDataPath(directory, t.TempDir()))
	}
}

func TestSaveDatabase_Validate(t *testing.T) {
	directory := t.TempDir()
	{
		database := DefaultDatabase()
		database.PageSize = 1
		require.Error(t, SaveDatabase(directory, database))
		database = DefaultDatabase()
		database.CachePages = 0
		require.Error(t, database.Validate())
		database = DefaultDatabase()
		database.Prefetch = MaxPrefetch + 1
		require.Error(t, database.Validate())
		database = DefaultDatabase()
		database.Compression = "lz4"
		require.Error(t, database.Validate())
		database = DefaultDatabase()
		database.CompressionLevel = "max"
		require.Error(t, database.Validate())
		database = DefaultDatabase()
		database.Compression, database.CompressionLevel = series.CompressionMisa77EC,
			series.LevelDefault
		require.ErrorContains(t, database.Validate(), "unsupported compression level 'default'")
		database.Compression = series.CompressionZstd
		require.NoError(t, database.Validate())
		database.Compression, database.CompressionLevel = series.CompressionNone, series.LevelBest
		require.NoError(t, database.Validate())
		database.CompressionLevel = "max"
		require.ErrorContains(t, database.Validate(), "unsupported compression level 'max' of")
		for _, compression := range Options().Compressions {
			for _, level := range Options().Levels[compression] {
				database.Compression, database.CompressionLevel = compression, level
				require.NoError(t, database.Validate())
				require.Equal(t, level, database.Create(quote.DataTicks, 24).CompressionLevel)
			}
		}
		database = DefaultDatabase()
		database.CompressionDelay = -1
		require.Error(t, database.Validate())
		database = DefaultDatabase()
		database.Journal = "async"
		require.Error(t, database.Validate())
		database = DefaultDatabase()
		database.JournalSize = 1
		require.Error(t, database.Validate())
		database = DefaultDatabase()
		database.Filters["ticks"] = 9
		require.ErrorContains(t, database.Validate(), "unsupported filter (9) of 'ticks'")
		database = DefaultDatabase()
		database.Filters["bars"] = series.FilterNone
		require.ErrorContains(t, database.Validate(), "unknown data type 'bars'")
		database = DefaultDatabase()
		delete(database.Filters, "candles")
		require.ErrorContains(t, database.Validate(), "no filter for 'candles'")
	}
	{
		path := filepath.Join(t.TempDir(), "file")
		require.NoError(t, os.WriteFile(path, nil, 0o644))
		require.Error(t, SaveDatabase(path, DefaultDatabase()))
		require.Error(t, SaveDatabase(filepath.Join(path, "child"), DefaultDatabase()))
	}
	{
		require.Len(t, Options().Compressions, 5)
		require.Equal(t, map[string][]string{series.CompressionNone: {},
			series.CompressionS2: {series.LevelFastest, series.LevelBetter, series.LevelBest},
			series.CompressionZstd: {series.LevelFastest, series.LevelDefault, series.LevelBetter,
				series.LevelBest},
			series.CompressionMisa77: {series.LevelFastest, series.LevelDefault, series.LevelBetter,
				series.LevelBest},
			series.CompressionMisa77EC: {series.LevelFastest, series.LevelBetter, series.LevelBest}},
			Options().Levels)
		require.Equal(t, DefaultLevels()[DefaultDatabase().Compression],
			DefaultDatabase().CompressionLevel)
		require.Len(t, Options().Journals, 2)
		require.Equal(t, []quote.Data{quote.DataTicks, quote.DataCandles}, Options().Types)
		require.Equal(t, series.Filters(), Options().Filters)
	}
}

func TestSaveMetaTrader_Normalize(t *testing.T) {
	directory := t.TempDir()
	settings := DefaultMetaTrader()
	settings.Paths = []string{"~/.wine", " ~/.wine "}
	require.NoError(t, SaveMetaTrader(directory, settings))
	require.NoError(t, SaveMetaTrader("", settings))
	result, err := LoadMetaTrader(directory)
	require.NoError(t, err)
	require.Equal(t, []string{"~/.wine"}, result.Paths)
	for _, change := range []func(*MetaTrader){
		func(value *MetaTrader) { value.LastPort = value.FirstPort - 1 },
		func(value *MetaTrader) { value.Paths = []string{string(make([]byte, MaxPathLength+1))} },
		func(value *MetaTrader) { value.Symbol = "EUR USD" },
		func(value *MetaTrader) { value.Symbol = "" },
		func(value *MetaTrader) { value.Timer = 5 },
		func(value *MetaTrader) { value.Wine = string(make([]byte, MaxPathLength+1)) },
	} {
		value := DefaultMetaTrader()
		change(&value)
		require.Error(t, SaveMetaTrader(directory, value))
	}
	{
		value := DefaultMetaTrader()
		value.Paths = make([]string, MaxPaths+1)
		for index := range value.Paths {
			value.Paths[index] = "/opt/mt5/" + string(rune('a'+index%26)) + string(rune('a'+index/26))
		}
		require.ErrorContains(t, SaveMetaTrader(directory, value), "too many search paths")
	}
	{
		value := DefaultMetaTrader()
		value.Timer = 0
		require.NoError(t, SaveMetaTrader(directory, value))
	}
}

func editDefaults(t *testing.T, change func(map[string]any)) []byte {
	var value map[string]any
	require.NoError(t, json.Unmarshal(defaults.Data(), &value))
	change(value)
	result, err := json.Marshal(value)
	require.NoError(t, err)
	return result
}

func requireDefaultsError(t *testing.T, text string, change func(map[string]any)) {
	_, err := parseDefaults(editDefaults(t, change))
	require.ErrorContains(t, err, text)
}
