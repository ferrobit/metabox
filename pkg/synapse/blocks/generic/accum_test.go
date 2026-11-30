package generic

import (
	"testing"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/synapse"
)

func TestAccum_Init(t *testing.T) {
	init := &synapse.Init{Arena: synapse.NewArena(1024)}
	var source synapse.Double
	{
		var accum Accum[synapse.Double]
		defer accum.Free()
		accum.Conf.Capacity, accum.In.In = 3, &source
		require.NoError(t, accum.Init(init))
		require.Equal(t, 3, accum.Out.Out.Capacity())
		require.NoError(t, accum.Init(init))
		require.Equal(t, 3, accum.Out.Out.Capacity())
	}
	{
		var accum Accum[synapse.Double]
		accum.Conf.Capacity = 3
		require.ErrorContains(t, accum.Init(nil), "unexpected <nil> arena")
		require.ErrorContains(t, accum.Init(&synapse.Init{}), "unexpected <nil> arena")
	}
	{
		var accum Accum[synapse.Double]
		accum.Conf.Capacity = 3
		require.ErrorContains(t, accum.Init(init), "unexpected <nil> input 'In'")
	}
	{
		var accum Accum[synapse.Double]
		accum.In.In = &source
		require.ErrorContains(t, accum.Init(init), "invalid array capacity (0)")
	}
	{
		var accum Accum[string]
		accum.Conf.Capacity, accum.In.In = 3, new(string)
		require.ErrorContains(t, accum.Init(init), "failed to create accumulator array")
	}
}

func TestAccum_Run(t *testing.T) {
	init := &synapse.Init{Arena: synapse.NewArena(1024)}
	{
		var source synapse.Double
		var accum Accum[synapse.Double]
		defer accum.Free()
		accum.Conf.Capacity, accum.In.In = 3, &source
		require.NoError(t, accum.Init(init))
		for index := range 10 {
			source = synapse.Double(index)
			require.NoError(t, accum.Run())
		}
		values := make([]synapse.Double, 3)
		require.Equal(t, 3, accum.Out.Out.Copy(values))
		require.Equal(t, []synapse.Double{7, 8, 9}, values)
	}
	{
		var accum Accum[synapse.Point]
		defer accum.Free()
		accum.Conf.Capacity, accum.In.In = 2, &synapse.Point{}
		require.NoError(t, accum.Init(init))
		allocs := testing.AllocsPerRun(100, func() {
			require.NoError(t, accum.Run())
		})
		require.Zero(t, allocs)
	}
}
