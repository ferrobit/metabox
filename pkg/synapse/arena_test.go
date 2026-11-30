package synapse

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

func TestNewArena_Size(t *testing.T) {
	require.Equal(t, 8, NewArena(0).size)
	require.Equal(t, 1000, NewArena(1000).size)
	require.Equal(t, 1008, NewArena(1001).size)
	require.Equal(t, ArenaChunkSize, NewArena(ArenaChunkSize).size)
}

func TestArena_Alloc(t *testing.T) {
	arena := NewArena(64)
	{
		pointer, err := arena.Alloc(0)
		require.ErrorContains(t, err, "invalid allocation size (0)")
		require.Nil(t, pointer)
	}
	{
		first, err := arena.Alloc(10)
		require.NoError(t, err)
		second, err := arena.Alloc(40)
		require.NoError(t, err)
		require.Equal(t, uintptr(16), uintptr(second)-uintptr(first))
		require.Zero(t, *(*uint64)(second))
		require.Equal(t, 1, arena.Chunks())
		third, err := arena.Alloc(16)
		require.NoError(t, err)
		require.NotNil(t, third)
		require.Equal(t, 2, arena.Chunks())
	}
	{
		pointer, err := arena.Alloc(1000)
		require.NoError(t, err)
		require.Equal(t, 3, arena.Chunks())
		unsafe.Slice((*byte)(pointer), 1000)[999] = 1
		next, err := arena.Alloc(8)
		require.NoError(t, err)
		require.NotNil(t, next)
		require.Equal(t, 3, arena.Chunks())
	}
	{
		arena.Free()
		require.Equal(t, 0, arena.Chunks())
		pointer, err := arena.Alloc(8)
		require.NoError(t, err)
		require.NotNil(t, pointer)
		require.Equal(t, 1, arena.Chunks())
	}
}
