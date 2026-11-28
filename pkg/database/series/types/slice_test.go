package types

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/market/quote"
)

func TestMakeRawSlice_Sizes(t *testing.T) {
	size := int(unsafe.Sizeof(quote.Tick{}))
	{
		slice := MakeRawSlice(make([]byte, 3*size+1), size)
		require.NoError(t, slice.Err())
		require.Equal(t, size, slice.Size())
		require.Equal(t, 3, slice.Count())
		require.Len(t, slice.Data(), 3*size)
	}
	{
		slice := MakeRawSlice(nil, size)
		require.NoError(t, slice.Err())
		require.Zero(t, slice.Count())
		require.Empty(t, slice.Data())
	}
	{
		slice := MakeRawSlice(make([]byte, 8), 0)
		require.Error(t, slice.Err())
		require.Zero(t, slice.Count())
	}
}

func TestMakeSlice_Types(t *testing.T) {
	size := int(unsafe.Sizeof(quote.Tick{}))
	{
		slice := MakeSlice(make([]quote.Tick, 2))
		require.NoError(t, slice.Err())
		require.Equal(t, size, slice.Size())
		require.Equal(t, 2, slice.Count())
		require.Len(t, slice.Data(), 2*size)
	}
	{
		slice := MakeSlice(make([]quote.MqlRate, 3))
		require.NoError(t, slice.Err())
		require.Equal(t, int(unsafe.Sizeof(quote.MqlRate{})), slice.Size())
		require.Len(t, slice.Data(), 3*slice.Size())
	}
	{
		slice := MakeSlice[quote.Tick](nil)
		require.NoError(t, slice.Err())
		require.Zero(t, slice.Count())
		require.Empty(t, slice.Data())
	}
	{
		slice := MakeSlice(make([]struct{}, 3))
		require.Error(t, slice.Err())
		require.Equal(t, 3, slice.Count())
	}
}
