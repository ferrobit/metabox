package quote

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestUTime_Equals(t *testing.T) {
	first := UTime{Year: 2024, Month: 3, Day: 15, Hour: 10, Minute: 20, Second: 30, USecond: 1}
	second := first
	require.True(t, first.Equals(&second))
	second.USecond = 2
	require.False(t, first.Equals(&second))
}

func TestUTime_IsValid(t *testing.T) {
	{
		value := UTime{Year: 2024, Month: 3, Day: 15, Hour: 23, Minute: 59, Second: 59}
		require.True(t, value.IsValid())
	}
	{
		value := UTime{Year: 1899, Month: 1, Day: 1}
		require.False(t, value.IsValid())
	}
	{
		value := UTime{Year: 2024, Month: 13, Day: 1}
		require.False(t, value.IsValid())
	}
	{
		value := UTime{Year: 2024, Month: 1, Day: 1, Hour: 24}
		require.False(t, value.IsValid())
	}
	{
		value := UTime{Year: 2024, Month: 1, Day: 1, USecond: MaxMicrosecond}
		require.False(t, value.IsValid())
	}
}

func TestUTime_Microsecond(t *testing.T) {
	{
		value := UTime{Year: 1970, Month: 1, Day: 1, Second: 1, USecond: 500000}
		require.Equal(t, uint64(1500000), value.Microsecond())
	}
	{
		source := UTime{Year: 2024, Month: 3, Day: 15, Hour: 10, Minute: 20, Second: 30,
			USecond: 123456}
		var target UTime
		target.SetMicrosecond(source.Microsecond())
		require.True(t, source.Equals(&target))
	}
}

func TestUTime_SetMicrosecond(t *testing.T) {
	var value UTime
	value.SetMicrosecond(1700000000123456)
	expected := UTime{Year: 2023, Month: 11, Day: 14, Hour: 22, Minute: 13, Second: 20,
		USecond: 123456}
	require.True(t, expected.Equals(&value))
}
