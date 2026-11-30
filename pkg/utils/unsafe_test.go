package utils

import (
	"encoding/binary"
	"testing"
	"unsafe"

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

func TestNewPointer_Get(t *testing.T) {
	value := uint64(42)
	pointer := NewPointer[uint64](unsafe.Pointer(&value))
	require.Equal(t, &value, pointer.Get())
	*pointer.Get() = 7
	require.Equal(t, uint64(7), value)
}

func TestPointer_IncDec(t *testing.T) {
	{
		values := [3]uint32{1, 2, 3}
		pointer := NewPointer[uint32](unsafe.Pointer(&values[0]))
		pointer.Inc()
		require.Equal(t, uint32(2), *pointer.Get())
		pointer.Inc()
		require.Equal(t, &values[2], pointer.Get())
		pointer.Dec()
		pointer.Dec()
		require.Equal(t, uint32(1), *pointer.Get())
	}
	{
		values := [2]struct {
			First  uint64
			Second uint16
		}{{First: 1}, {First: 2, Second: 3}}
		pointer := NewPointer[struct {
			First  uint64
			Second uint16
		}](unsafe.Pointer(&values[0]))
		pointer.Inc()
		require.Equal(t, values[1], *pointer.Get())
	}
}

func TestPointer_IndexOffset(t *testing.T) {
	values := [4]uint32{1, 2, 3, 4}
	pointer := NewPointer[uint32](unsafe.Pointer(&values[1]))
	require.Equal(t, &values[1], pointer.Index(0))
	require.Equal(t, uint32(4), *pointer.Index(2))
	require.Equal(t, uint32(1), *pointer.Index(-1))
	require.Equal(t, &values[2], pointer.Offset(4))
	require.Equal(t, &values[0], pointer.Offset(-4))
	*pointer.Index(1) = 7
	require.Equal(t, uint32(7), values[2])
}
