package utils

import (
	"strings"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

func TestNewPool_Errors(t *testing.T) {
	{
		_, err := NewPool(0, 1)
		require.Error(t, err)
	}
	{
		_, err := NewPool(12, 1)
		require.Error(t, err)
	}
	{
		_, err := NewPool(64, 0)
		require.Error(t, err)
	}
}

func TestPool_Alignment(t *testing.T) {
	pool, err := NewPool(64, 2)
	require.NoError(t, err)
	first, err := pool.Alloc(7)
	require.NoError(t, err)
	second, err := pool.Alloc(1)
	require.NoError(t, err)
	require.Len(t, first, 7)
	require.Equal(t, 7, cap(first))
	require.Equal(t, uintptr(8), uintptr(unsafe.Pointer(&second[0]))-
		uintptr(unsafe.Pointer(&first[0])))
	require.Zero(t, uintptr(unsafe.Pointer(&first[0]))%Alignment)
	require.Equal(t, 16, pool.Stats().Used)
	empty, err := pool.Alloc(0)
	require.NoError(t, err)
	require.Nil(t, empty)
	_, err = pool.Alloc(-1)
	require.Error(t, err)
}

func TestPool_Blocks(t *testing.T) {
	pool, err := NewPool(32, 2)
	require.NoError(t, err)
	for range 4 {
		_, err := pool.Alloc(16)
		require.NoError(t, err)
	}
	require.Equal(t, Stats{BlockSize: 32, Blocks: 2, Full: 1, Used: 64}, pool.Stats())
	_, err = pool.Alloc(24)
	require.NoError(t, err)
	require.Equal(t, Stats{BlockSize: 32, Blocks: 3, Full: 2, Used: 88, Grown: 1}, pool.Stats())
	_, err = pool.Alloc(5)
	require.NoError(t, err)
	require.Equal(t, 96, pool.Stats().Used)
	large, err := pool.Alloc(33)
	require.NoError(t, err)
	require.Len(t, large, 33)
	require.Equal(t, 1, pool.Stats().Oversized)
	pool.Free()
	require.Equal(t, Stats{BlockSize: 32, Blocks: 3, Peak: 96, Grown: 1, Oversized: 1},
		pool.Stats())
	for range 6 {
		_, err := pool.Alloc(16)
		require.NoError(t, err)
	}
	require.Equal(t, Stats{BlockSize: 32, Blocks: 3, Full: 2, Used: 96, Peak: 96, Grown: 1,
		Oversized: 1}, pool.Stats())
	pool.Free()
	require.Equal(t, 96, pool.Stats().Peak)
	for range 7 {
		_, err := pool.Alloc(16)
		require.NoError(t, err)
	}
	pool.Free()
	require.Equal(t, Stats{BlockSize: 32, Blocks: 4, Peak: 112, Grown: 2, Oversized: 1},
		pool.Stats())
}

func TestPool_String(t *testing.T) {
	pool, err := NewPool(64, 1)
	require.NoError(t, err)
	source := []byte("EURUSD")
	text, err := pool.String(unsafe.Pointer(&source[0]), len(source))
	require.NoError(t, err)
	source[0] = 'X'
	require.Equal(t, "EURUSD", text)
	data, err := pool.Bytes(unsafe.Pointer(&source[0]), 3)
	require.NoError(t, err)
	require.Equal(t, []byte("XUR"), data)
	empty, err := pool.String(nil, 0)
	require.NoError(t, err)
	require.Equal(t, "", empty)
	_, err = pool.String(nil, 1)
	require.Error(t, err)
	long := []byte(strings.Repeat("L", 100))
	text, err = pool.String(unsafe.Pointer(&long[0]), len(long))
	require.NoError(t, err)
	require.Equal(t, strings.Repeat("L", 100), text)
	_, err = pool.Bytes(unsafe.Pointer(&long[0]), -1)
	require.Error(t, err)
}

func TestPool_Allocations(t *testing.T) {
	pool, err := NewPool(4096, 4)
	require.NoError(t, err)
	source := []byte("EURUSD comment")
	var failure error
	allocations := testing.AllocsPerRun(1000, func() {
		for range 100 {
			if _, err := pool.String(unsafe.Pointer(&source[0]), len(source)); err != nil {
				failure = err
			}
		}
		pool.Free()
	})
	require.Equal(t, float64(0), allocations)
	require.NoError(t, failure)
	require.Equal(t, 0, pool.Stats().Grown)
}
