package quote

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func periodText(t *testing.T, text string) string {
	var value Period
	require.NoError(t, value.UnmarshalText([]byte(text)))
	data, err := value.MarshalText()
	require.NoError(t, err)
	return string(data)
}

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

func TestPeriod_MarshalText(t *testing.T) {
	require.Equal(t, "0s", periodText(t, "0s"))
	require.Equal(t, "1.5s", periodText(t, "1500ms"))
	require.Equal(t, "250ms", periodText(t, "250ms"))
	require.Equal(t, "10m", periodText(t, "600s"))
	require.Equal(t, "1h", periodText(t, "1h0m0s"))
	require.Equal(t, "1h30m", periodText(t, "90m"))
	require.Equal(t, "48h", periodText(t, "48h"))
	require.Equal(t, "1m0.5s", periodText(t, "60.5s"))
	{
		var value Period
		require.NoError(t, value.UnmarshalText([]byte("1h0m0s")))
		require.Equal(t, uint64(3600000000), value.Microsecond())
		require.ErrorContains(t, value.UnmarshalText([]byte("ten")), `cannot parse "ten" as period`)
		require.ErrorContains(t, value.UnmarshalText([]byte("-1s")), "negative period '-1s'")
		require.Equal(t, uint64(3600000000), value.Microsecond())
	}
}

func TestPeriod_String(t *testing.T) {
	require.Equal(t, "00:00:00.000000", NewPeriod(0).String())
	require.Equal(t, "01:02:03.000004", NewPeriod(3723000004).String())
	require.Equal(t, "2d 00:00:01.500000", NewPeriod(2*86400000000+1500000).String())
}
