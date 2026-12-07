//go:build !windows

package gui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func writeScript(t *testing.T, body string) string {
	path := filepath.Join(t.TempDir(), "electron")
	require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\n"+body), 0o755))
	return path
}

func TestFindElectron_Variable(t *testing.T) {
	{
		path := writeScript(t, "exit 0\n")
		t.Setenv(ElectronVariable, path)
		result, err := FindElectron()
		require.NoError(t, err)
		require.Equal(t, path, result)
	}
	{
		t.Setenv(ElectronVariable, t.TempDir())
		_, err := FindElectron()
		require.ErrorContains(t, err, "is a directory")
	}
	{
		t.Setenv(ElectronVariable, filepath.Join(t.TempDir(), "missing"))
		_, err := FindElectron()
		require.ErrorContains(t, err, "failed to find")
	}
}

func TestFindElectron_Missing(t *testing.T) {
	t.Setenv(ElectronVariable, "")
	t.Setenv("PATH", t.TempDir())
	_, err := FindElectron()
	require.ErrorContains(t, err, "cannot find an installed Electron")
}

func TestFindElectron_Path(t *testing.T) {
	t.Setenv(ElectronVariable, "")
	{
		path := writeScript(t, "exit 0\n")
		t.Setenv("PATH", filepath.Dir(path))
		result, err := FindElectron()
		require.NoError(t, err)
		require.Equal(t, path, result)
	}
	{
		first, second := t.TempDir(), t.TempDir()
		for _, name := range []string{"electron9", "electron37", "electronx", "electron-x"} {
			require.NoError(t, os.WriteFile(filepath.Join(first, name), []byte("#!/bin/sh\n"),
				0o755))
		}
		require.NoError(t, os.WriteFile(filepath.Join(second, "electron40"), nil, 0o644))
		require.NoError(t, os.Mkdir(filepath.Join(second, "electron41"), 0o755))
		t.Setenv("PATH", filepath.Join(first, "missing")+string(os.PathListSeparator)+first+
			string(os.PathListSeparator)+second)
		result, err := FindElectron()
		require.NoError(t, err)
		require.Equal(t, filepath.Join(first, "electron37"), result)
	}
}

func TestOzoneSwitch_Display(t *testing.T) {
	{
		t.Setenv(ElectronPlatform, "")
		t.Setenv("DISPLAY", "")
		require.Empty(t, ozoneSwitch())
	}
	{
		t.Setenv("DISPLAY", ":0")
		require.Equal(t, []string{"--ozone-platform=x11"}, ozoneSwitch())
	}
	{
		t.Setenv(ElectronPlatform, "wayland")
		require.Equal(t, []string{"--ozone-platform=wayland"}, ozoneSwitch())
	}
}

func TestParseEngine_Names(t *testing.T) {
	for name, engine := range map[string]string{"electron": EngineElectron, "Electron": EngineElectron,
		"native": EngineNative, "webkit": EngineNative, "WebView2": EngineNative} {
		result, err := ParseEngine(name)
		require.NoError(t, err)
		require.Equal(t, engine, result)
	}
	_, err := ParseEngine("chrome")
	require.ErrorContains(t, err, "unknown engine 'chrome'")
}

func TestDefaultGeometry_Size(t *testing.T) {
	geometry := DefaultGeometry()
	require.Equal(t, Geometry{X: -1, Y: -1, Width: 1280, Height: 800}, geometry)
	require.GreaterOrEqual(t, geometry.Width, MinimumSize)
}

func TestParseGeometry_Lines(t *testing.T) {
	geometry := DefaultGeometry()
	{
		output := []byte("noise\nmetabox-geometry 10 20 900 700 1\n")
		require.Equal(t, Geometry{X: 10, Y: 20, Width: 900, Height: 700, Maximized: true},
			parseGeometry(output, geometry))
	}
	{
		output := []byte("metabox-geometry -5 -6 1000 640 0\nmetabox-geometry 1 2 3 4\n")
		require.Equal(t, Geometry{X: -5, Y: -6, Width: 1000, Height: 640},
			parseGeometry(output, geometry))
	}
	{
		output := []byte("metabox-geometry 1 2 100 100 0\nmetabox-geometry bad\n")
		require.Equal(t, geometry, parseGeometry(output, geometry))
	}
	require.Equal(t, geometry, parseGeometry(nil, geometry))
}

func TestRunElectron_Fake(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv(ElectronPlatform, "auto")
	arguments := filepath.Join(t.TempDir(), "arguments")
	electron := writeScript(t, "printf '%s\\n' \"$@\" > "+arguments+
		"\necho starting\necho 'metabox-geometry 30 40 1100 760 0'\n")
	geometry := Geometry{X: -1, Y: -1, Width: 1280, Height: 800, Maximized: true}
	result, err := RunElectron(context.Background(), electron, "metabox", "http://127.0.0.1:1/",
		geometry)
	require.NoError(t, err)
	require.Equal(t, Geometry{X: 30, Y: 40, Width: 1100, Height: 760}, result)
	data, err := os.ReadFile(arguments)
	require.NoError(t, err)
	directory := filepath.Join(cache, ElectronCache, "electron")
	require.Equal(t, []string{filepath.Join(directory, "app"), "--metabox-url=http://127.0.0.1:1/",
		"--metabox-title=metabox", "--metabox-watch=stdin",
		"--metabox-icon=" + filepath.Join(directory, "app", "icon.png"),
		"--metabox-profile=" + filepath.Join(directory, "profile"),
		"--metabox-geometry=-1,-1,1280,800,1", "--ozone-platform=auto"}, strings.Fields(string(data)))
	for _, name := range []string{"main.js", "preload.js", "package.json", "icon.png"} {
		info, err := os.Stat(filepath.Join(directory, "app", name))
		require.NoError(t, err)
		require.NotZero(t, info.Size())
	}
	main, err := os.ReadFile(filepath.Join(directory, "app", "main.js"))
	require.NoError(t, err)
	require.Contains(t, string(main), GeometryMarker)
	result, err = RunElectron(context.Background(), electron, "metabox", "http://127.0.0.1:1/",
		result)
	require.NoError(t, err)
	require.Equal(t, Geometry{X: 30, Y: 40, Width: 1100, Height: 760}, result)
}

func TestRunElectron_Failure(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	{
		electron := writeScript(t, "echo 'metabox-geometry 1 2 900 900 0'\nexit 3\n")
		geometry := DefaultGeometry()
		result, err := RunElectron(context.Background(), electron, "metabox", "http://x/", geometry)
		require.ErrorContains(t, err, "failed to run")
		require.Equal(t, geometry, result)
	}
	{
		electron := writeScript(t, "exit 0\n")
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := RunElectron(ctx, electron, "metabox", "http://x/", DefaultGeometry())
		require.Error(t, err)
	}
	{
		t.Setenv("XDG_CACHE_HOME", "")
		t.Setenv("HOME", "")
		_, err := RunElectron(context.Background(), "electron", "metabox", "http://x/",
			DefaultGeometry())
		require.ErrorContains(t, err, "failed to install Electron application")
	}
}
