package quote

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestNewPeriod_Microsecond(t *testing.T) {
	{
		value := NewPeriod(1500000)
		require.Equal(t, uint64(1500000), value.Microsecond())
		require.Equal(t, 1500*time.Millisecond, value.Duration())
		require.Equal(t, 1.5, value.Seconds())
	}
	{
		var value Period
		value.SetMicrosecond(42)
		require.Equal(t, uint64(42), value.Microsecond())
	}
}

func TestNewPeriodFromDuration_Values(t *testing.T) {
	require.Equal(t, uint64(2500000), NewPeriodFromDuration(2500*time.Millisecond).Microsecond())
	require.Equal(t, uint64(1), NewPeriodFromDuration(1999*time.Nanosecond).Microsecond())
	require.Equal(t, uint64(0), NewPeriodFromDuration(-time.Second).Microsecond())
}

func TestPeriod_String(t *testing.T) {
	require.Equal(t, "00:00:00.000000", NewPeriod(0).String())
	require.Equal(t, "01:02:03.000004", NewPeriod(3723000004).String())
	require.Equal(t, "2d 00:00:01.500000", NewPeriod(2*86400000000+1500000).String())
}
