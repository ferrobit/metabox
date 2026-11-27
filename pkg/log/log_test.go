package log

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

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
