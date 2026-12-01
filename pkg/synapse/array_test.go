package synapse

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewArray_Errors(t *testing.T) {
	arena := NewArena(1024)
	{
		_, err := NewArray[int](arena, 0)
		require.ErrorContains(t, err, "invalid array capacity (0)")
	}
	{
		_, err := NewArray[struct{}](arena, 4)
		require.ErrorContains(t, err, "unexpected zero-sized array element")
	}
	{
		_, err := NewArray[string](arena, 4)
		require.ErrorContains(t, err, "unexpected pointers in array element 'string'")
	}
	{
		_, err := NewArray[struct{ Values [2]*int }](arena, 4)
		require.ErrorContains(t, err, "unexpected pointers")
	}
}

func TestNewArray_Plain(t *testing.T) {
	arena := NewArena(1024)
	{
		array, err := NewArray[Tick](arena, 4)
		require.NoError(t, err)
		require.Equal(t, 4, array.Capacity())
		require.Equal(t, 0, array.Length())
		require.Zero(t, array.Copy(make([]Tick, 4)))
	}
	{
		array, err := NewArray[struct{ Values [0]*int }](arena, 4)
		require.ErrorContains(t, err, "zero-sized")
		require.Equal(t, 0, array.Capacity())
	}
}

func TestArray_Drop(t *testing.T) {
	arena := NewArena(1024)
	{
		array, err := NewArray[int](arena, 4)
		require.NoError(t, err)
		for index := range 6 {
			array.Push(index)
		}
		require.Equal(t, uint64(6), array.Version())
		array.Drop(1)
		require.Equal(t, 3, array.Length())
		require.Equal(t, 3, array.Get(0))
		require.Equal(t, uint64(6), array.Pushed())
		require.Equal(t, uint64(7), array.Version())
		array.Drop(-1)
		require.Equal(t, 3, array.Length())
		require.Equal(t, uint64(7), array.Version())
		array.Push(6)
		array.Push(7)
		require.Equal(t, []int{4, 5, 6, 7}, []int{array.Get(0), array.Get(1), array.Get(2),
			array.Last()})
		array.Drop(9)
		require.Zero(t, array.Length())
		array.Push(8)
		require.Equal(t, 8, array.Get(0))
	}
}

func TestArray_First(t *testing.T) {
	arena := NewArena(1024)
	{
		array, err := NewArray[int](arena, 3)
		require.NoError(t, err)
		iterator := array.First()
		require.False(t, iterator.Valid())
		for index := range 5 {
			array.Push(index)
		}
		var values []int
		for iterator := array.First(); iterator.Valid(); iterator.Next() {
			values = append(values, *iterator.Get())
		}
		require.Equal(t, []int{2, 3, 4}, values)
		iterator = array.First()
		require.Equal(t, 3, iterator.Count())
		*iterator.Get() = 7
		iterator.Next()
		require.Equal(t, 2, iterator.Count())
		require.Equal(t, 7, array.Get(0))
	}
	{
		array, err := NewArray[Double](arena, 4)
		require.NoError(t, err)
		for index := range 6 {
			array.Push(Double(index))
		}
		var sum Double
		allocs := testing.AllocsPerRun(100, func() {
			sum = 0
			for iterator := array.First(); iterator.Valid(); iterator.Next() {
				sum += *iterator.Get()
			}
		})
		require.Zero(t, allocs)
		require.Equal(t, Double(14), sum)
	}
}

func TestArray_Grow(t *testing.T) {
	arena := NewArena(1024)
	{
		array, err := NewArray[Point](arena, 3)
		require.NoError(t, err)
		for index := range 5 {
			array.Push(Point{Price: Double(index)})
		}
		version := array.Version()
		require.NoError(t, array.Grow(6))
		require.Equal(t, 6, array.Capacity())
		require.Equal(t, []Double{2, 3, 4}, []Double{array.Get(0).Price, array.Get(1).Price,
			array.Last().Price})
		require.Equal(t, uint64(5), array.Pushed())
		require.Equal(t, version+1, array.Version())
		for index := range 4 {
			array.Push(Point{Price: Double(5 + index)})
		}
		require.Equal(t, 6, array.Length())
		require.Equal(t, Double(3), array.Get(0).Price)
		require.NoError(t, array.Grow(2))
		require.Equal(t, []Double{7, 8}, []Double{array.Get(0).Price, array.Last().Price})
	}
	{
		var array Array[int]
		require.ErrorContains(t, array.Grow(0), "invalid array capacity (0)")
		require.NoError(t, array.Grow(2))
		array.Push(1)
		require.Equal(t, 1, array.Last())
		var empty Array[struct{}]
		require.ErrorContains(t, empty.Grow(2), "unexpected zero-sized array element")
		var text Array[string]
		require.ErrorContains(t, text.Grow(2), "unexpected pointers in array element 'string'")
	}
}

func TestArray_Push(t *testing.T) {
	arena := NewArena(1024)
	{
		array, err := NewArray[int](arena, 3)
		require.NoError(t, err)
		values := make([]int, 4)
		array.Push(0)
		require.Equal(t, 1, array.Copy(values))
		require.Equal(t, []int{0, 0, 0, 0}, values)
		for index := range 3 {
			array.Push(index + 1)
		}
		require.Equal(t, 3, array.Copy(values))
		require.Equal(t, []int{1, 2, 3}, values[:3])
		require.Equal(t, 1, array.Get(0))
		require.Equal(t, 3, array.Last())
		array.Push(4)
		array.Push(5)
		require.Equal(t, 0, array.offset)
		require.Equal(t, 2, array.Copy(values[:2]))
		require.Equal(t, []int{3, 4}, values[:2])
		array.Push(6)
		require.Equal(t, 3, array.Copy(values))
		require.Equal(t, []int{4, 5, 6}, values[:3])
		require.Equal(t, 6, array.Last())
		require.Equal(t, uint64(7), array.Pushed())
		array.Reset()
		require.Equal(t, 0, array.Length())
		require.Zero(t, array.Pushed())
		require.Equal(t, uint64(8), array.Version())
	}
	{
		array, err := NewArray[Double](arena, 3)
		require.NoError(t, err)
		allocs := testing.AllocsPerRun(100, func() {
			array.Push(1)
		})
		require.Zero(t, allocs)
	}
}

func TestArray_Reserve(t *testing.T) {
	arena := NewArena(1024)
	array, err := NewArray[int](arena, 2)
	require.NoError(t, err)
	array.Push(1)
	version := array.Version()
	require.NoError(t, array.Reserve(2))
	require.Equal(t, version, array.Version())
	require.NoError(t, array.Reserve(5))
	require.Equal(t, 5, array.Capacity())
	require.Equal(t, 1, array.Last())
	var text Array[string]
	require.ErrorContains(t, text.Reserve(2), "failed to reserve 2 values: unexpected pointers")
}
