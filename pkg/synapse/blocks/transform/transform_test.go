package transform

import (
	"testing"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/synapse"
)

func TestFourier_Init(t *testing.T) {
	init := &synapse.Init{Arena: synapse.NewArena(4096)}
	var source synapse.Array[synapse.Point]
	{
		var fourier Fourier
		defer fourier.Free()
		fourier.Conf.Waves, fourier.In.In = 64, &source
		require.NoError(t, fourier.Init(init))
		require.Equal(t, 64, fourier.Out.Out.Capacity())
		require.NoError(t, fourier.Run())
		require.NoError(t, fourier.Init(init))
	}
	{
		var fourier Fourier
		require.ErrorContains(t, fourier.Init(nil), "unexpected <nil> arena")
		require.ErrorContains(t, fourier.Init(init), "unexpected <nil> input 'In'")
		fourier.In.In = &source
		require.ErrorContains(t, fourier.Init(init), "failed to create fourier output")
	}
}

func TestWavelet_Init(t *testing.T) {
	init := &synapse.Init{Arena: synapse.NewArena(4096)}
	var source synapse.Array[synapse.Point]
	{
		var wavelet Wavelet
		defer wavelet.Free()
		wavelet.Conf.Waves, wavelet.In.In = 32, &source
		require.NoError(t, wavelet.Init(init))
		require.Equal(t, 32, wavelet.Out.Out.Capacity())
		require.NoError(t, wavelet.Run())
		require.NoError(t, wavelet.Init(init))
	}
	{
		var wavelet Wavelet
		require.ErrorContains(t, wavelet.Init(&synapse.Init{}), "unexpected <nil> arena")
		require.ErrorContains(t, wavelet.Init(init), "unexpected <nil> input 'In'")
		wavelet.In.In = &source
		require.ErrorContains(t, wavelet.Init(init), "failed to create wavelet output")
	}
}
