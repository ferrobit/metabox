package utils

import (
	"encoding/binary"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMakeSlice_Alias(t *testing.T) {
	value := uint32(0x01020304)
	result := MakeSlice(&value)
	require.Len(t, result, 4)
	require.Equal(t, 4, cap(result))
	require.Equal(t, value, binary.NativeEndian.Uint32(result))
	binary.NativeEndian.PutUint32(result, 7)
	require.Equal(t, uint32(7), value)
}

func TestMakeSlice_Struct(t *testing.T) {
	{
		value := struct {
			First  uint64
			Second uint64
		}{First: 1, Second: 2}
		result := MakeSlice(&value)
		require.Len(t, result, 16)
		require.Equal(t, uint64(1), binary.NativeEndian.Uint64(result[0:8]))
		require.Equal(t, uint64(2), binary.NativeEndian.Uint64(result[8:16]))
	}
	{
		value := struct{}{}
		require.Empty(t, MakeSlice(&value))
	}
}

func TestMaxSlice_Value(t *testing.T) {
	require.Equal(t, MaxInt, MaxSlice)
	require.Positive(t, MaxInt)
}
