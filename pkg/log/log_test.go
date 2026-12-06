package log

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestFile_Lines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logs", "metabox.log")
	file := NewFile()
	count, err := file.Write([]byte("nowhere\n"))
	require.NoError(t, err)
	require.Equal(t, 8, count)
	file.Line("info", "", "nowhere")
	require.NoError(t, file.Open(path))
	require.Equal(t, path, file.Path())
	file.Line("info", "MT5 Main", "run: wine\n")
	file.Line("warning", "", "first\nsecond")
	NewLogger(file, LevelInfo).Error("failed %v", 1)
	require.NoError(t, file.Open(""))
	require.Empty(t, file.Path())
	file.Line("error", "", "closed")
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	lines := strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
	require.Len(t, lines, 4)
	require.True(t, strings.HasSuffix(lines[0], " INFO [MT5 Main] run: wine"))
	require.True(t, strings.HasSuffix(lines[1], " WARN first"))
	require.Equal(t, "\tsecond", lines[2])
	require.True(t, strings.HasSuffix(lines[3], " ERROR failed 1"))
	_, err = time.Parse(TimeLayout, lines[0][:len(TimeLayout)])
	require.NoError(t, err)
	require.NoError(t, file.Close())
}

func TestFile_Open(t *testing.T) {
	folder := t.TempDir()
	path := filepath.Join(folder, "metabox.log")
	require.NoError(t, os.WriteFile(path, make([]byte, FileLimit+1), 0o644))
	file := NewFile()
	require.NoError(t, file.Open(path))
	file.Line("info", "", "fresh")
	require.NoError(t, file.Close())
	require.FileExists(t, path+OldSuffix)
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Contains(t, string(data), "INFO fresh")
	require.NoError(t, file.Open(path))
	file.Line("info", "", "again")
	require.NoError(t, file.Close())
	data, err = os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, 2, strings.Count(string(data), "\n"))
	blocker := filepath.Join(folder, "file")
	require.NoError(t, os.WriteFile(blocker, nil, 0o644))
	require.ErrorContains(t, file.Open(filepath.Join(blocker, "metabox.log")),
		"failed to create folder of log file")
	require.ErrorContains(t, file.Open(folder), "failed to open log file")
	require.NoError(t, file.Close())
}

func TestLevel_String(t *testing.T) {
	require.Equal(t, "DEBUG", LevelDebug.String())
	require.Equal(t, "INFO", LevelInfo.String())
	require.Equal(t, "WARN", LevelWarn.String())
	require.Equal(t, "ERROR", LevelError.String())
	require.Equal(t, "PANIC", LevelPanic.String())
	require.Equal(t, "OFF", LevelOff.String())
	require.Equal(t, "LEVEL(-1)", Level(-1).String())
	require.Equal(t, "LEVEL(6)", Level(6).String())
}

func TestNewLogger_Levels(t *testing.T) {
	{
		var buffer bytes.Buffer
		logger := NewLogger(&buffer, LevelWarn)
		require.False(t, logger.Enabled(LevelDebug))
		require.False(t, logger.Enabled(LevelInfo))
		require.True(t, logger.Enabled(LevelWarn))
		require.True(t, logger.Enabled(LevelPanic))
		require.False(t, logger.Enabled(LevelOff))
		logger.Debug("debug %v", 1)
		logger.Info("info %v", 2)
		require.Zero(t, buffer.Len())
		before := time.Now().Truncate(time.Millisecond)
		logger.Warn("file '%v' is removed", "name")
		logger.Error("failed to read %v bytes", 16)
		lines := strings.Split(buffer.String(), "\n")
		require.Len(t, lines, 3)
		require.Empty(t, lines[2])
		require.Equal(t, " WARN file 'name' is removed", lines[0][len(TimeLayout):])
		require.Equal(t, " ERROR failed to read 16 bytes", lines[1][len(TimeLayout):])
		stamp, err := time.ParseInLocation(TimeLayout, lines[0][:len(TimeLayout)], time.Local)
		require.NoError(t, err)
		require.False(t, stamp.Before(before))
		require.False(t, stamp.After(time.Now()))
	}
	{
		var buffer bytes.Buffer
		logger := NewLogger(&buffer, LevelDebug)
		logger.Debug("debug")
		logger.Info("info")
		require.Equal(t, 2, strings.Count(buffer.String(), "\n"))
		require.Contains(t, buffer.String(), " DEBUG debug\n")
		require.Contains(t, buffer.String(), " INFO info\n")
	}
	{
		var buffer bytes.Buffer
		logger := NewLogger(&buffer, LevelOff)
		logger.Error("error")
		require.PanicsWithValue(t, "stop 3", func() { logger.Panic("stop %v", 3) })
		require.Zero(t, buffer.Len())
	}
}

func TestNewLogger_Panic(t *testing.T) {
	var buffer bytes.Buffer
	logger := NewLogger(&buffer, LevelInfo)
	require.PanicsWithValue(t, "cannot continue (7)", func() {
		logger.Panic("cannot continue (%v)", 7)
	})
	require.Contains(t, buffer.String(), " PANIC cannot continue (7)\n")
}

func TestNilLogger_Methods(t *testing.T) {
	logger := NilLogger{}
	logger.Debug("debug")
	logger.Info("info")
	logger.Warn("warn")
	logger.Error("error")
	require.False(t, logger.Enabled(LevelDebug))
	require.False(t, logger.Enabled(LevelPanic))
	require.PanicsWithValue(t, "stop 3", func() { logger.Panic("stop %v", 3) })
}

func TestParseLevel_Names(t *testing.T) {
	for index, name := range []string{"debug", "Info", "WARN", "error", "panic", "off"} {
		level, err := ParseLevel(name)
		require.NoError(t, err)
		require.Equal(t, Level(index), level)
	}
	_, err := ParseLevel("trace")
	require.ErrorContains(t, err, "unknown log level 'trace'")
}
