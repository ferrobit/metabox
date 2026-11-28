package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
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
	require.Equal(t, filepath.Join(home, DirectoryName, DataName), result.DataPath)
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
	}
	{
		directory := t.TempDir()
		database := DefaultDatabase()
		database.PageSize, database.CachePages, database.Prefetch = 8<<20, 12, 6
		database.Compression, database.Journal = "zstd", "sync"
		require.NoError(t, SaveDatabase(directory, database))
		result, err := LoadDatabase(directory)
		require.NoError(t, err)
		require.Equal(t, database, result)
		config, err := LoadFrom(directory)
		require.NoError(t, err)
		require.Equal(t, database, config.Database)
		require.Equal(t, directory, config.Directory)
		create := database.Create(24)
		require.Equal(t, 8<<20, create.FileSize)
		require.Equal(t, 24, create.RecordSize)
		require.Equal(t, "zstd", create.Compression)
		require.Equal(t, 12, create.CacheFiles)
		require.Equal(t, 6, create.Prefetch)
		require.Equal(t, 5*time.Second, create.CompressionDelay)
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
		database.CompressionDelay = -1
		require.Error(t, database.Validate())
		database = DefaultDatabase()
		database.Journal = "async"
		require.Error(t, database.Validate())
		database = DefaultDatabase()
		database.JournalSize = 1
		require.Error(t, database.Validate())
	}
	{
		path := filepath.Join(t.TempDir(), "file")
		require.NoError(t, os.WriteFile(path, nil, 0o644))
		require.Error(t, SaveDatabase(path, DefaultDatabase()))
		require.Error(t, SaveDatabase(filepath.Join(path, "child"), DefaultDatabase()))
	}
	{
		require.Len(t, Options().Compressions, 3)
		require.Len(t, Options().Levels, 4)
		require.Len(t, Options().Journals, 2)
	}
}
