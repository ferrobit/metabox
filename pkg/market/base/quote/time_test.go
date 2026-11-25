package quote

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestNewTime_Flags(t *testing.T) {
	{
		value := NewTime(1500000, 0)
		require.Equal(t, uint64(1500000), value.Microsecond())
	}
	{
		value := NewTime(5, 1<<TimeBits)
		require.Equal(t, uint64(5), value.Microsecond())
		require.Equal(t, uint64(1<<TimeBits|5), value.value.Get())
	}
}

func TestTime_DateTime(t *testing.T) {
	value := NewTime(1500000, 0)
	expected := time.Date(1970, 1, 1, 0, 0, 1, 500000000, time.UTC)
	require.Equal(t, expected, value.DateTime())
}

func TestTime_SetMicrosecond(t *testing.T) {
	{
		value := NewTime(5, 1<<TimeBits)
		value.SetMicrosecond(42)
		require.Equal(t, uint64(42), value.Microsecond())
		require.Equal(t, uint64(1<<TimeBits), value.value.Get()&FlagsMask)
	}
	{
		var value Time
		value.SetMicrosecond(TimeMask + 3)
		require.Equal(t, uint64(2), value.Microsecond())
	}
}

func TestTime_String(t *testing.T) {
	value := NewTime(1500000, 0)
	require.Equal(t, "19700101-000001.500000", value.String())
	require.Equal(t, "1970-01-01.000007", NewTime(7, 0).ToString("2006-01-02"))
}

func TestTime_Unpack(t *testing.T) {
	value := NewTime(1500000, 0)
	expected := UTime{Year: 1970, Month: 1, Day: 1, Second: 1, USecond: 500000}
	result := value.Unpack()
	require.True(t, expected.Equals(&result))
}
