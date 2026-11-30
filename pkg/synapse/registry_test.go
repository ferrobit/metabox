package synapse

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
)

type testBlock[T any] struct {
	Out struct {
		Out T
	}
}

type testPlain struct {
}

func (self *testBlock[T]) Init(init *Init) error {
	return nil
}

func (self *testBlock[T]) Run() error {
	return nil
}

func TestBlockName_Generic(t *testing.T) {
	require.Equal(t, "synapse.testBlock[quote.Double]",
		BlockName(reflect.TypeFor[testBlock[Double]]()))
	require.Equal(t, "synapse.testPlain", BlockName(reflect.TypeFor[testPlain]()))
	require.Equal(t, "int", BlockName(reflect.TypeFor[int]()))
}

func TestNewRegistry_Errors(t *testing.T) {
	{
		_, err := NewRegistry(nil)
		require.ErrorContains(t, err, "unexpected <nil> block type")
	}
	{
		_, err := NewRegistry(reflect.TypeFor[*testBlock[Double]]())
		require.ErrorContains(t, err, "unexpected block kind 'ptr'")
	}
	{
		_, err := NewRegistry(reflect.TypeFor[testPlain]())
		require.ErrorContains(t, err, "failed to register block 'synapse.testPlain'")
		require.ErrorContains(t, err, "block interface is not implemented")
	}
	{
		_, err := NewRegistry(reflect.TypeFor[testBlock[Double]](),
			reflect.TypeFor[testBlock[Double]]())
		require.ErrorContains(t, err, "block 'synapse.testBlock[quote.Double]' is already registered")
	}
}

func TestRegistry_Create(t *testing.T) {
	registry, err := NewRegistry(reflect.TypeFor[testBlock[Double]](),
		reflect.TypeFor[testBlock[Point]]())
	require.NoError(t, err)
	require.Equal(t, []reflect.Type{reflect.TypeFor[testBlock[Double]](),
		reflect.TypeFor[testBlock[Point]]()}, registry.Classes())
	{
		class, ok := registry.Find("synapse.testBlock[quote.Point]")
		require.True(t, ok)
		require.Equal(t, reflect.TypeFor[testBlock[Point]](), class)
	}
	{
		_, ok := registry.Find("synapse.testBlock[quote.Tick]")
		require.False(t, ok)
	}
	{
		block, err := registry.Create("synapse.testBlock[quote.Double]")
		require.NoError(t, err)
		require.IsType(t, &testBlock[Double]{}, block)
		require.NoError(t, block.Init(nil))
		require.NoError(t, block.Run())
	}
	{
		_, err := registry.Create("synapse.testBlock[quote.Tick]")
		require.ErrorContains(t, err, "unknown block 'synapse.testBlock[quote.Tick]'")
	}
}
