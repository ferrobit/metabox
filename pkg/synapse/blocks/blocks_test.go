package blocks

import (
	"testing"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/synapse"
	"orion.io/tools/metabox/pkg/synapse/blocks/generic"
)

func TestNewRegistry_Blocks(t *testing.T) {
	{
		registry, err := NewRegistry()
		require.NoError(t, err)
		require.Len(t, registry.Classes(), 3)
		block, err := registry.Create("generic.Accum[quote.Point]")
		require.NoError(t, err)
		accum, ok := block.(*generic.Accum[synapse.Point])
		require.True(t, ok)
		source := synapse.Point{Price: 1.5}
		accum.Conf.Capacity, accum.In.In = 2, &source
		require.NoError(t, accum.Init(&synapse.Init{Arena: synapse.NewArena(1024)}))
		defer accum.Free()
		require.NoError(t, accum.Run())
		require.Equal(t, source, accum.Out.Out.Last())
	}
	{
		registry, err := synapse.NewRegistry()
		require.NoError(t, err)
		require.NoError(t, plain[synapse.Double](registry))
		require.ErrorContains(t, plain[synapse.Double](registry),
			"block 'generic.Accum[quote.Double]' is already registered")
	}
}
