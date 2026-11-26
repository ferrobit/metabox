package bars

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/market/quote"
)

func unix(year int, month time.Month, day, hour, minute int) int64 {
	return time.Date(year, month, day, hour, minute, 0, 0, time.UTC).Unix()
}

func TestBuilder_AddTick(t *testing.T) {
	builder := NewBuilder(300)
	start := unix(2024, 1, 2, 10, 0)
	_, ok := builder.Flush()
	require.False(t, ok)
	_, ok = builder.AddTick(start+61, 1.5)
	require.False(t, ok)
	_, ok = builder.AddTick(start+62, 1.7)
	require.False(t, ok)
	_, ok = builder.AddTick(start+299, 1.2)
	require.False(t, ok)
	_, ok = builder.AddTick(start+299, 1.4)
	require.False(t, ok)
	bar, ok := builder.AddTick(start+900, 2.0)
	require.True(t, ok)
	require.Equal(t, quote.MqlRate{Time: quote.Datetime(start), Open: 1.5, High: 1.7, Low: 1.2,
		Close: 1.4, TickVol: 4}, bar)
	bar, ok = builder.Flush()
	require.True(t, ok)
	require.Equal(t, quote.MqlRate{Time: quote.Datetime(start + 900), Open: 2, High: 2, Low: 2,
		Close: 2, TickVol: 1}, bar)
	_, ok = builder.Flush()
	require.False(t, ok)
	allocs := testing.AllocsPerRun(1000, func() {
		builder := NewBuilder(MonthSeconds)
		builder.AddTick(start, 1.1)
		builder.AddTick(start+40*86400, 1.2)
		builder.Flush()
	})
	require.Zero(t, allocs)
}

func TestParse_Names(t *testing.T) {
	for name, seconds := range map[string]int64{"s30": 30, "m1": 60, "m5": 300, "m15": 900,
		"m30": 1800, "h1": 3600, "h4": 14400, "d1": 86400, "d2": 172800, "w1": 604800,
		"mn1": MonthSeconds} {
		result, err := Parse(name)
		require.NoError(t, err, name)
		require.Equal(t, seconds, result, name)
	}
	for _, name := range []string{"", "m", "x5", "m0", "m05", "m+5", "m-5", "m5x", "d7", "d30",
		"d31", "s99999999999999999999", "h99999999"} {
		_, err := Parse(name)
		require.Error(t, err, name)
	}
}

func TestStart_Buckets(t *testing.T) {
	{
		require.Equal(t, unix(2024, 1, 2, 10, 5), Start(unix(2024, 1, 2, 10, 9)+59, 300))
		require.Equal(t, unix(2024, 1, 2, 8, 0), Start(unix(2024, 1, 2, 11, 59), 14400))
		require.Equal(t, int64(-300), Start(-1, 300))
		require.Equal(t, unix(2024, 1, 2, 10, 10), Next(unix(2024, 1, 2, 10, 5), 300))
	}
	{
		require.Equal(t, unix(2023, 12, 31, 0, 0), Start(unix(2024, 1, 6, 23, 59), 604800))
		require.Equal(t, unix(2024, 1, 7, 0, 0), Start(unix(2024, 1, 7, 0, 0), 604800))
		require.Equal(t, unix(2024, 1, 14, 0, 0), Next(unix(2024, 1, 7, 0, 0), 604800))
		require.Equal(t, int64(-4*86400), Start(0, 604800))
	}
	{
		require.Equal(t, unix(2024, 2, 1, 0, 0), Start(unix(2024, 2, 29, 23, 59), MonthSeconds))
		require.Equal(t, unix(2025, 1, 1, 0, 0), Next(unix(2024, 12, 1, 0, 0), MonthSeconds))
		require.Equal(t, unix(2024, 3, 1, 0, 0), Next(unix(2024, 2, 1, 0, 0), MonthSeconds))
	}
	{
		require.Equal(t, unix(2024, 1, 2, 10, 5), Aligned(unix(2024, 1, 2, 10, 5), 300))
		require.Equal(t, unix(2024, 1, 2, 10, 10), Aligned(unix(2024, 1, 2, 10, 5)+1, 300))
		require.Equal(t, unix(2024, 2, 1, 0, 0), Aligned(unix(2024, 1, 1, 0, 0)+1, MonthSeconds))
		require.Equal(t, int64(0), Aligned(0, 60))
	}
}

func TestTimeframes_Standard(t *testing.T) {
	result := Timeframes()
	require.Equal(t, Standard, result)
	result[0] = "changed"
	require.Equal(t, "m1", Standard[0])
	for _, name := range Standard {
		_, err := Parse(name)
		require.NoError(t, err, name)
	}
}
