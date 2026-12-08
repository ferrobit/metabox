package quote

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func formatPeriod(t *testing.T, microsecond uint64) string {
	data, err := NewPeriod(microsecond).MarshalText()
	require.NoError(t, err)
	return string(data)
}

func periodText(t *testing.T, text string) string {
	var value Period
	require.NoError(t, value.UnmarshalText([]byte(text)))
	data, err := value.MarshalText()
	require.NoError(t, err)
	return string(data)
}

func periodMicroseconds(t *testing.T, text string) uint64 {
	value, err := ParsePeriod(text)
	require.NoError(t, err)
	return value.Microsecond()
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

func TestParsePeriod_DaysWeeks(t *testing.T) {
	day := uint64(86400000000)
	require.Equal(t, day, periodMicroseconds(t, "1d"))
	require.Equal(t, 7*day, periodMicroseconds(t, "1w"))
	require.Equal(t, 9*day, periodMicroseconds(t, "1w2d"))
	require.Equal(t, 9*day, periodMicroseconds(t, "2d1w"))
	require.Equal(t, day+day/2, periodMicroseconds(t, "1.5d"))
	require.Equal(t, day*7/2, periodMicroseconds(t, "0.5w"))
	require.Equal(t, day+day/2, periodMicroseconds(t, "1d 12h"))
	require.Equal(t, day+day/2, periodMicroseconds(t, " 1 d12 h "))
	require.Equal(t, 2*day+3600000000+60000000+1500000, periodMicroseconds(t, "2d1h1m1.5s"))
	require.Equal(t, 104*7*day, periodMicroseconds(t, "104w"))
}

func TestParsePeriod_GoDurations(t *testing.T) {
	for _, text := range []string{"0", "0s", "1h30m", "1.5h", "2m3.25s", "250ms", "1500us", "1500µs",
		"7ns", "1999ns", "1h0m5s", ".5s", "1.s", "+90s", "-0s", "0.333333333s", "2562047h47m16s"} {
		duration, err := time.ParseDuration(text)
		require.NoError(t, err)
		require.Equal(t, NewPeriodFromDuration(duration), Period{value: periodMicroseconds(t, text)},
			text)
	}
	require.Equal(t, uint64(1), periodMicroseconds(t, "1μs"))
	require.Equal(t, uint64(1), periodMicroseconds(t, "1us"))
}

func TestParsePeriod_Errors(t *testing.T) {
	for _, item := range [][2]string{
		{"", "empty period"},
		{"  ", "empty period"},
		{"+", "empty period"},
		{"1", "missing unit after '1'"},
		{"1d2", "missing unit after '2'"},
		{"1.5.3s", "missing unit after '1.5'"},
		{"d", "missing number at 'd'"},
		{"1d,", "missing number at ','"},
		{".s", "missing number at '.s'"},
		{"1mo", "unknown unit 'mo'"},
		{"1y", "unknown unit 'y'"},
		{"1D", "unknown unit 'D'"},
		{"auto", "missing number at 'auto'"},
		{"15251w", "period is too long"},
		{"15250w15250w", "period is too long"},
		{"99999999999999999999s", "period is too long"},
	} {
		_, err := ParsePeriod(item[0])
		require.ErrorContains(t, err, "cannot parse", item[0])
		require.ErrorContains(t, err, item[1], item[0])
	}
	{
		_, err := ParsePeriod("-1d")
		require.ErrorContains(t, err, "negative period '-1d'")
	}
	require.Equal(t, uint64(15250*7*86400000000), periodMicroseconds(t, "15250w"))
}

func TestPeriod_MarshalText(t *testing.T) {
	require.Equal(t, "0s", periodText(t, "0s"))
	require.Equal(t, "0s", periodText(t, "0"))
	require.Equal(t, "1.5s", periodText(t, "1500ms"))
	require.Equal(t, "250ms", periodText(t, "250ms"))
	require.Equal(t, "1.5ms", periodText(t, "1500us"))
	require.Equal(t, "7µs", periodText(t, "7us"))
	require.Equal(t, "10m", periodText(t, "600s"))
	require.Equal(t, "1h", periodText(t, "1h0m0s"))
	require.Equal(t, "1h30m", periodText(t, "90m"))
	require.Equal(t, "1h5s", periodText(t, "1h0m5s"))
	require.Equal(t, "2d", periodText(t, "48h"))
	require.Equal(t, "1d12h", periodText(t, "1.5d"))
	require.Equal(t, "1w", periodText(t, "7d"))
	require.Equal(t, "1w1d", periodText(t, "192h"))
	require.Equal(t, "2w", periodText(t, "336h"))
	require.Equal(t, "1w2d3h4m5.5s", periodText(t, "5.5s4m3h2d1w"))
	require.Equal(t, "1m0.5s", periodText(t, "60.5s"))
	require.Equal(t, "1s", periodText(t, "1.0000009s"))
	require.Equal(t, "1.000001s", periodText(t, "1000001us"))
	{
		var value Period
		require.NoError(t, value.UnmarshalText([]byte("1h0m0s")))
		require.Equal(t, uint64(3600000000), value.Microsecond())
		require.ErrorContains(t, value.UnmarshalText([]byte("ten")), `cannot parse "ten" as period`)
		require.ErrorContains(t, value.UnmarshalText([]byte("-1s")), "negative period '-1s'")
		require.Equal(t, uint64(3600000000), value.Microsecond())
	}
	for _, microsecond := range []uint64{1, 999, 1000, 999999, 1000000, 59999999, 86399999999,
		86400000001, 604800000000, 694861000001, 9223372036854775} {
		text := formatPeriod(t, microsecond)
		require.Equal(t, microsecond, periodMicroseconds(t, text), text)
	}
}

func TestPeriod_String(t *testing.T) {
	require.Equal(t, "00:00:00.000000", NewPeriod(0).String())
	require.Equal(t, "01:02:03.000004", NewPeriod(3723000004).String())
	require.Equal(t, "2d 00:00:01.500000", NewPeriod(2*86400000000+1500000).String())
}
