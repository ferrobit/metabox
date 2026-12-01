package blocks

import (
	"testing"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/synapse"
	"orion.io/tools/metabox/pkg/synapse/blocks/generic"
	"orion.io/tools/metabox/pkg/synapse/blocks/transform"
)

func TestNewRegistry_Blocks(t *testing.T) {
	{
		registry, err := NewRegistry()
		require.NoError(t, err)
		require.Len(t, registry.Classes(), 8)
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
		registry, err := NewRegistry()
		require.NoError(t, err)
		catalog, err := registry.Catalog()
		require.NoError(t, err)
		require.Len(t, catalog, 6)
		require.Equal(t, "market", catalog[0].Group)
		require.Equal(t, []string{"Bid", "Ask", "Tick"},
			[]string{catalog[0].Name, catalog[1].Name, catalog[2].Name})
		require.Empty(t, catalog[0].Variants[0].Conf)
		require.Empty(t, catalog[0].Variants[0].In)
		require.Equal(t, "generic", catalog[3].Group)
		require.Equal(t, "Accum", catalog[3].Name)
		require.Len(t, catalog[3].Variants, 3)
		require.Equal(t, "generic.Accum[quote.Point]", catalog[3].Variants[1].Type)
		require.Equal(t, "*"+catalog[0].Variants[0].Out[0].Type, catalog[3].Variants[1].In[0].Type)
		require.Equal(t, "*"+catalog[2].Variants[0].Out[0].Type, catalog[3].Variants[2].In[0].Type)
		require.Equal(t, "transform", catalog[4].Group)
		require.Equal(t, "Fourier", catalog[4].Name)
		require.Equal(t, "Wavelet", catalog[5].Name)
		require.Equal(t, "*"+catalog[3].Variants[1].Out[0].Type, catalog[4].Variants[0].In[0].Type)
		require.Equal(t, synapse.CatalogField{Name: "Trend", Type: "transform.Trend", Kind: "int",
			Default: []byte(`"ends"`), Factory: []byte(`"ends"`),
			Choices: []string{"mean", "ends", "fit"}}, catalog[4].Variants[0].Conf[3])
		require.Equal(t, "quote.Period", catalog[5].Variants[0].Conf[1].Type)
		require.Equal(t, `"1s"`, string(catalog[5].Variants[0].Conf[1].Default))
		require.Equal(t, []string{"mean", "fit"}, catalog[5].Variants[0].Conf[4].Choices)
		require.Equal(t, "1024", string(catalog[3].Variants[2].Conf[0].Default))
		block, err := registry.Create("transform.Wavelet")
		require.NoError(t, err)
		require.Equal(t, transform.TrendFit, block.(*transform.Wavelet).Conf.Trend)
	}
	{
		registry, err := synapse.NewRegistry()
		require.NoError(t, err)
		require.NoError(t, plain[synapse.Double](registry))
		require.ErrorContains(t, plain[synapse.Double](registry),
			"block 'generic.Accum[quote.Double]' is already registered")
	}
}
