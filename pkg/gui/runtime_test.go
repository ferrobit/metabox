package gui

import (
	"archive/zip"
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/require"
)

type zipEntry struct {
	name string
	mode fs.FileMode
	data string
}

const RuntimeName = "runtime/linux-amd64/electron-v1.2.3-linux-x64.zip"

func makeZip(t *testing.T, entries ...zipEntry) []byte {
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for _, entry := range entries {
		header := &zip.FileHeader{Name: entry.name, Method: zip.Deflate}
		header.SetMode(entry.mode)
		file, err := writer.CreateHeader(header)
		require.NoError(t, err)
		_, err = file.Write([]byte(entry.data))
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())
	return buffer.Bytes()
}

func makeRuntime(t *testing.T) fstest.MapFS {
	data := makeZip(t, zipEntry{"locales/", fs.ModeDir | 0o755, ""},
		zipEntry{"locales/en-US.pak", 0o644, "pak"}, zipEntry{electronName(), 0o755, "binary"},
		zipEntry{"version", 0o644, "1.2.3"}, zipEntry{"libfoo.so", fs.ModeSymlink | 0o777, "version"})
	return fstest.MapFS{RuntimeName: {Data: data},
		"runtime/linux-amd64/README.md": {Data: []byte("x")}}
}

func TestUnpackRuntime_Archive(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	parent := filepath.Join(cache, ElectronCache, "electron")
	old := filepath.Join(parent, "electron-v1.0.0-linux-x64")
	require.NoError(t, os.MkdirAll(old, 0o755))
	files := makeRuntime(t)
	result, err := unpackRuntime(files)
	require.NoError(t, err)
	target := filepath.Join(parent, "electron-v1.2.3-linux-x64")
	require.Equal(t, filepath.Join(target, electronName()), result)
	data, err := os.ReadFile(result)
	require.NoError(t, err)
	require.Equal(t, "binary", string(data))
	data, err = os.ReadFile(filepath.Join(target, "locales", "en-US.pak"))
	require.NoError(t, err)
	require.Equal(t, "pak", string(data))
	if runtime.GOOS != "windows" {
		info, err := os.Stat(result)
		require.NoError(t, err)
		require.Equal(t, fs.FileMode(0o755), info.Mode().Perm())
		link, err := os.Readlink(filepath.Join(target, "libfoo.so"))
		require.NoError(t, err)
		require.Equal(t, "version", link)
	}
	require.FileExists(t, filepath.Join(target, UnpackedMarker))
	require.NoDirExists(t, old)
	entries, err := os.ReadDir(parent)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	require.NoError(t, os.WriteFile(result, []byte("changed"), 0o755))
	again, err := unpackRuntime(files)
	require.NoError(t, err)
	require.Equal(t, result, again)
	data, err = os.ReadFile(result)
	require.NoError(t, err)
	require.Equal(t, "changed", string(data))
	require.NoError(t, os.Remove(filepath.Join(target, UnpackedMarker)))
	_, err = unpackRuntime(files)
	require.NoError(t, err)
	data, err = os.ReadFile(result)
	require.NoError(t, err)
	require.Equal(t, "binary", string(data))
}

func TestUnpackRuntime_Errors(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	{
		result, err := unpackRuntime(fstest.MapFS{"runtime/linux-amd64/README.md": {}})
		require.NoError(t, err)
		require.Empty(t, result)
	}
	{
		files := makeRuntime(t)
		files["runtime/windows-amd64/electron-v1.2.3-win32-x64.zip"] = files[RuntimeName]
		_, err := unpackRuntime(files)
		require.ErrorContains(t, err, "unexpected number of embedded archives (2)")
	}
	{
		_, err := unpackRuntime(fstest.MapFS{RuntimeName: {Data: []byte("not a zip")}})
		require.ErrorContains(t, err, "failed to read archive directory")
	}
	{
		data := makeZip(t, zipEntry{"../evil", 0o644, "x"})
		_, err := unpackRuntime(fstest.MapFS{RuntimeName: {Data: data}})
		require.ErrorContains(t, err, "path leaves the archive")
		require.NoDirExists(t, filepath.Join(cache, ElectronCache))
	}
	{
		t.Setenv("XDG_CACHE_HOME", "")
		t.Setenv("HOME", "")
		_, err := unpackRuntime(makeRuntime(t))
		require.ErrorContains(t, err, "failed to find user cache directory")
	}
}
