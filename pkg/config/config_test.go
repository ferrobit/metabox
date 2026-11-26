package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoad_UserConfigDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", home)
	result, err := Load()
	require.NoError(t, err)
	require.Equal(t, filepath.Join(home, DirectoryName, DataName), result.DataPath)
	require.FileExists(t, filepath.Join(home, DirectoryName, ConfigName))
	require.DirExists(t, result.DataPath)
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
