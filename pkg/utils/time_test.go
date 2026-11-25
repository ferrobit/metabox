package utils

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestMakeUnixTime_Epoch(t *testing.T) {
	result := MakeUnixTime(0, 0)
	require.Equal(t, time.UTC, result.Location())
	require.Equal(t, int64(0), result.UnixNano())
}

func TestMakeUnixTime_Value(t *testing.T) {
	result := MakeUnixTime(1700000000, 500)
	require.Equal(t, time.UTC, result.Location())
	require.Equal(t, int64(1700000000), result.Unix())
	require.Equal(t, 500, result.Nanosecond())
	require.Equal(t, 2023, result.Year())
}
