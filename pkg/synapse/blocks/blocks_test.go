package blocks

import (
	"testing"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/synapse"
	"orion.io/tools/metabox/pkg/synapse/blocks/chart"
	"orion.io/tools/metabox/pkg/synapse/blocks/generic"
	"orion.io/tools/metabox/pkg/synapse/blocks/transform"
)

func TestNewRegistry_Blocks(t *testing.T) {
	{
		registry, err := NewRegistry()
		require.NoError(t, err)
		require.Len(t, registry.Classes(), 9)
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
		require.Len(t, catalog, 7)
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
		require.Equal(t, []string{"chart", "Spectrum"}, []string{catalog[6].Group, catalog[6].Name})
		require.Equal(t, "*"+catalog[4].Variants[0].Out[0].Type, catalog[6].Variants[0].In[0].Type)
		require.Equal(t, "*"+catalog[5].Variants[0].Out[0].Type, catalog[6].Variants[0].In[0].Type)
		require.Empty(t, catalog[6].Variants[0].Out)
		require.Equal(t, []string{"decibel", "linear"}, catalog[6].Variants[0].Conf[0].Choices)
		require.Equal(t, "-60", string(catalog[6].Variants[0].Conf[1].Default))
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

func TestSpectrum_Snapshot(t *testing.T) {
	{
		registry, err := NewRegistry()
		require.NoError(t, err)
		block, err := registry.Create("chart.Spectrum")
		require.NoError(t, err)
		spectrum, ok := block.(*chart.Spectrum)
		require.True(t, ok)
		require.Equal(t, chart.ScaleDecibel, spectrum.Conf.Scale)
		require.Equal(t, synapse.Double(-60), spectrum.Conf.Floor)
		arena := synapse.NewArena(1024)
		target := make([]synapse.Wave, 4)
		count, version := spectrum.Snapshot(target)
		require.Equal(t, []any{0, uint64(0)}, []any{count, version})
		require.ErrorContains(t, spectrum.Init(nil), "unexpected <nil> arena")
		require.ErrorContains(t, spectrum.Init(&synapse.Init{Arena: arena}),
			"unexpected <nil> input 'In'")
		waves, err := synapse.NewArray[synapse.Wave](arena, 4)
		require.NoError(t, err)
		spectrum.In.In, spectrum.Conf.Scale = &waves, 2
		require.ErrorContains(t, spectrum.Init(&synapse.Init{Arena: arena}), "invalid scale (2)")
		spectrum.Conf.Scale, spectrum.Conf.Floor = chart.ScaleLinear, 0
		require.ErrorContains(t, spectrum.Init(&synapse.Init{Arena: arena}), "invalid floor (0)")
		spectrum.Conf.Floor = -40
		require.NoError(t, spectrum.Init(&synapse.Init{Arena: arena}))
		wave := synapse.Wave{Period: quote.NewPeriod(1000000), Value: 1 + 2i}
		waves.Push(wave)
		require.NoError(t, spectrum.Run())
		count, version = spectrum.Snapshot(target)
		require.Equal(t, []any{1, uint64(1)}, []any{count, version})
		require.Equal(t, wave, target[0])
		require.NoError(t, spectrum.Init(&synapse.Init{Arena: arena}))
		count, version = spectrum.Snapshot(target)
		require.Equal(t, []any{1, uint64(0)}, []any{count, version})
	}
	{
		var scale chart.Scale
		require.ErrorContains(t, scale.UnmarshalText([]byte("bogus")), "failed to decode scale")
		_, err := chart.Scale(2).MarshalText()
		require.ErrorContains(t, err, "failed to encode scale")
		require.NoError(t, scale.UnmarshalText([]byte("linear")))
		require.Equal(t, chart.ScaleLinear, scale)
	}
}
