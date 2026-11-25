package utils

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewUint64BE_Layout(t *testing.T) {
	{
		number := NewUint64BE(0x0102030405060708)
		require.Equal(t, Uint64BE{1, 2, 3, 4, 5, 6, 7, 8}, number)
		require.Equal(t, uint64(0x0102030405060708), number.Get())
	}
	{
		number := NewUint64BE(0)
		require.Equal(t, Uint64BE{}, number)
		require.Zero(t, number.Get())
	}
}

func TestUint64BE_Bytes(t *testing.T) {
	number := NewUint64BE(1)
	result := number.Bytes()
	require.Equal(t, []byte{0, 0, 0, 0, 0, 0, 0, 1}, result)
	result[0] = 0xff
	require.Equal(t, uint64(0xff00000000000001), number.Get())
}

func TestUint64BE_Order(t *testing.T) {
	source, target := NewUint64BE(255), NewUint64BE(256)
	require.Negative(t, bytes.Compare(source.Bytes(), target.Bytes()))
	require.Len(t, MakeSlice(&source), 8)
}

func TestUint64BE_Set(t *testing.T) {
	var number Uint64BE
	number.Set(^uint64(0))
	require.Equal(t, ^uint64(0), number.Get())
	number.Set(42)
	require.Equal(t, uint64(42), number.Get())
}
