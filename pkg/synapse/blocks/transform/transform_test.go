package transform

import (
	"encoding/json"
	"math"
	"math/cmplx"
	"testing"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/synapse"
)

func makeFourier(t *testing.T, arena *synapse.Arena, source *synapse.Array[synapse.Point],
	waves int, periodMin, periodMax uint64, trend Trend) *Fourier {
	fourier := &Fourier{}
	fourier.Conf.Waves, fourier.Conf.Trend, fourier.In.In = waves, trend, source
	fourier.Conf.PeriodMin = quote.NewPeriod(periodMin)
	fourier.Conf.PeriodMax = quote.NewPeriod(periodMax)
	require.NoError(t, fourier.Init(&synapse.Init{Arena: arena}))
	return fourier
}

func makeWavelet(t *testing.T, arena *synapse.Arena, source *synapse.Array[synapse.Point],
	waves int, periodMin, periodMax uint64, cycles synapse.Double, trend Trend) *Wavelet {
	wavelet := &Wavelet{}
	wavelet.Conf.Waves, wavelet.Conf.Cycles, wavelet.In.In = waves, cycles, source
	wavelet.Conf.Trend = trend
	wavelet.Conf.PeriodMin = quote.NewPeriod(periodMin)
	wavelet.Conf.PeriodMax = quote.NewPeriod(periodMax)
	require.NoError(t, wavelet.Init(&synapse.Init{Arena: arena}))
	return wavelet
}

func makePoint(microsecond uint64, price float64) synapse.Point {
	return synapse.Point{Time: quote.NewTime(1700000000000000+microsecond, 0),
		Price: synapse.Double(price)}
}

func sine(microsecond uint64) float64 {
	return 1.1 + 0.002*math.Sin(2*math.Pi*float64(microsecond)/1e6)
}

func slope(microsecond uint64) float64 {
	return sine(microsecond) + 0.001*float64(microsecond)/1e6
}

func TestFourier_Init(t *testing.T) {
	init := &synapse.Init{Arena: synapse.NewArena(4096)}
	var source synapse.Array[synapse.Point]
	{
		fourier := makeFourier(t, init.Arena, &source, 3, 1000000, 4000000, TrendMean)
		require.Equal(t, 3, fourier.Out.Out.Capacity())
		require.Equal(t, uint64(2000000), fourier.bins.Get(1).period.Microsecond())
		require.NoError(t, fourier.Run())
		require.Equal(t, 0, fourier.Out.Out.Length())
		fourier.Free()
		require.Equal(t, 0, fourier.Out.Out.Capacity())
	}
	{
		fourier := makeFourier(t, init.Arena, &source, 1, 1000000, 1000000, TrendMean)
		require.Equal(t, uint64(1000000), fourier.bins.Get(0).period.Microsecond())
	}
	{
		var fourier Fourier
		require.ErrorContains(t, fourier.Init(nil), "unexpected <nil> arena")
		require.ErrorContains(t, fourier.Init(init), "unexpected <nil> input 'In'")
		fourier.In.In = &source
		require.ErrorContains(t, fourier.Init(init), "invalid periods")
		fourier.Conf.PeriodMin = quote.NewPeriod(2)
		fourier.Conf.PeriodMax = quote.NewPeriod(1)
		require.ErrorContains(t, fourier.Init(init), "invalid periods")
		fourier.Conf.PeriodMax = quote.NewPeriod(3)
		fourier.Conf.Trend = TrendFit + 1
		require.ErrorContains(t, fourier.Init(init), "invalid trend (3)")
		fourier.Conf.Trend = TrendMean - 1
		require.ErrorContains(t, fourier.Init(init), "invalid trend (-1)")
		fourier.Conf.Trend = TrendFit
		require.ErrorContains(t, fourier.Init(init), "failed to create fourier output")
	}
}

func TestFourier_Run(t *testing.T) {
	arena := synapse.NewArena(synapse.ArenaChunkSize)
	{
		source, err := synapse.NewArray[synapse.Point](arena, 1000)
		require.NoError(t, err)
		fourier := makeFourier(t, arena, &source, 5, 250000, 4000000, TrendMean)
		for index := range uint64(1001) {
			source.Push(makePoint(index*10000, sine(index*10000)))
			require.NoError(t, fourier.Run())
		}
		require.Equal(t, 5, fourier.Out.Out.Length())
		for index := range 5 {
			wave := fourier.Out.Out.Get(index)
			if wave.Period.Microsecond() == 1000000 {
				require.InDelta(t, 0.002, cmplx.Abs(wave.Value), 0.0001)
			} else {
				require.Less(t, cmplx.Abs(wave.Value), 0.0002)
			}
		}
		require.NoError(t, fourier.Run())
	}
	{
		source, err := synapse.NewArray[synapse.Point](arena, 1000)
		require.NoError(t, err)
		mean := makeFourier(t, arena, &source, 5, 250000, 4000000, TrendMean)
		ends := makeFourier(t, arena, &source, 5, 250000, 4000000, TrendEnds)
		fit := makeFourier(t, arena, &source, 5, 250000, 4000000, TrendFit)
		for index := range uint64(1300) {
			microsecond := index*10000 + index%7*1000
			source.Push(makePoint(microsecond, slope(microsecond)))
			require.NoError(t, mean.Run())
			require.NoError(t, ends.Run())
			require.NoError(t, fit.Run())
		}
		require.Greater(t, cmplx.Abs(mean.Out.Out.Get(3).Value), 0.0006)
		for _, fourier := range []*Fourier{ends, fit} {
			require.InDelta(t, 0.002, cmplx.Abs(fourier.Out.Out.Get(2).Value), 0.00002)
			require.Less(t, cmplx.Abs(fourier.Out.Out.Get(0).Value), 0.00001)
			require.Less(t, cmplx.Abs(fourier.Out.Out.Get(1).Value), 0.00001)
			require.Less(t, cmplx.Abs(fourier.Out.Out.Get(3).Value), 0.00005)
			require.Less(t, cmplx.Abs(fourier.Out.Out.Get(4).Value), 0.0002)
		}
	}
	{
		source, err := synapse.NewArray[synapse.Point](arena, 500)
		require.NoError(t, err)
		sliding := []*Fourier{makeFourier(t, arena, &source, 16, 100000, 5000000, TrendMean),
			makeFourier(t, arena, &source, 16, 100000, 5000000, TrendEnds),
			makeFourier(t, arena, &source, 16, 100000, 5000000, TrendFit)}
		for index := range uint64(2900) {
			microsecond := index*5000 + index%7*700
			source.Push(makePoint(microsecond, slope(microsecond)+float64(index%13)*1e-4))
			for _, fourier := range sliding {
				require.NoError(t, fourier.Run())
			}
		}
		for _, fourier := range sliding {
			fresh := makeFourier(t, arena, &source, 16, 100000, 5000000, fourier.Conf.Trend)
			require.NoError(t, fresh.Run())
			for index := range 16 {
				require.InDelta(t, real(fresh.Out.Out.Get(index).Value),
					real(fourier.Out.Out.Get(index).Value), 1e-9)
				require.InDelta(t, imag(fresh.Out.Out.Get(index).Value),
					imag(fourier.Out.Out.Get(index).Value), 1e-9)
			}
		}
	}
	{
		source, err := synapse.NewArray[synapse.Point](arena, 8)
		require.NoError(t, err)
		fourier := makeFourier(t, arena, &source, 4, 100000, 1000000, TrendMean)
		source.Push(makePoint(5, 1))
		source.Push(makePoint(5, 1))
		require.NoError(t, fourier.Run())
		require.Equal(t, 0, fourier.Out.Out.Length())
		source.Push(makePoint(10, 1))
		source.Push(makePoint(20, 1))
		require.NoError(t, fourier.Run())
		require.Equal(t, 4, fourier.Out.Out.Length())
		source.Reset()
		require.NoError(t, fourier.Run())
		require.Equal(t, 0, fourier.Out.Out.Length())
	}
	{
		source, err := synapse.NewArray[synapse.Point](arena, 512)
		require.NoError(t, err)
		fourier := makeFourier(t, arena, &source, 64, 100000, 5000000, TrendFit)
		microsecond := uint64(0)
		allocs := testing.AllocsPerRun(1000, func() {
			microsecond += 3000
			source.Push(makePoint(microsecond, sine(microsecond)))
			fourier.Run()
		})
		require.Zero(t, allocs)
	}
}

func TestTrend_MarshalText(t *testing.T) {
	{
		data, err := json.Marshal(struct{ Trend Trend }{TrendFit})
		require.NoError(t, err)
		require.Equal(t, `{"Trend":"fit"}`, string(data))
		var value struct{ Trend Trend }
		require.NoError(t, json.Unmarshal([]byte(`{"Trend":"ends"}`), &value))
		require.Equal(t, TrendEnds, value.Trend)
	}
	{
		_, err := Trend(3).MarshalText()
		require.ErrorContains(t, err, "failed to encode trend: invalid choice (3)")
		value := TrendFit
		require.ErrorContains(t, value.UnmarshalText([]byte("slope")),
			"failed to decode trend: unknown choice 'slope'")
		require.Equal(t, TrendFit, value)
	}
	{
		fourier, wavelet := &Fourier{}, &Wavelet{}
		require.NoError(t, synapse.ResetConf(fourier))
		require.NoError(t, synapse.ResetConf(wavelet))
		require.Equal(t, 64, fourier.Conf.Waves)
		require.Equal(t, uint64(600000000), fourier.Conf.PeriodMax.Microsecond())
		require.Equal(t, TrendEnds, fourier.Conf.Trend)
		require.Equal(t, synapse.Double(4), wavelet.Conf.Cycles)
		require.Equal(t, TrendFit, wavelet.Conf.Trend)
	}
}

func TestWavelet_Init(t *testing.T) {
	init := &synapse.Init{Arena: synapse.NewArena(4096)}
	var source synapse.Array[synapse.Point]
	{
		wavelet := makeWavelet(t, init.Arena, &source, 3, 1000000, 4000000, 4, TrendMean)
		require.Equal(t, 3, wavelet.Out.Out.Capacity())
		require.Equal(t, uint64(2000000), wavelet.bins.Get(1).period.Microsecond())
		require.NoError(t, wavelet.Run())
		require.Equal(t, 0, wavelet.Out.Out.Length())
		wavelet.Free()
		require.Equal(t, 0, wavelet.Out.Out.Capacity())
	}
	{
		var wavelet Wavelet
		require.ErrorContains(t, wavelet.Init(&synapse.Init{}), "unexpected <nil> arena")
		require.ErrorContains(t, wavelet.Init(init), "unexpected <nil> input 'In'")
		wavelet.In.In = &source
		require.ErrorContains(t, wavelet.Init(init), "invalid periods")
		wavelet.Conf.PeriodMin = quote.NewPeriod(2)
		wavelet.Conf.PeriodMax = quote.NewPeriod(1)
		require.ErrorContains(t, wavelet.Init(init), "invalid periods")
		wavelet.Conf.PeriodMax = quote.NewPeriod(3)
		require.ErrorContains(t, wavelet.Init(init), "invalid cycles (0)")
		wavelet.Conf.Cycles = 4
		wavelet.Conf.Trend = TrendEnds
		require.ErrorContains(t, wavelet.Init(init), "invalid trend (1)")
		wavelet.Conf.Trend = TrendFit
		require.ErrorContains(t, wavelet.Init(init), "failed to create wavelet output")
	}
}

func TestWavelet_Run(t *testing.T) {
	arena := synapse.NewArena(synapse.ArenaChunkSize)
	{
		source, err := synapse.NewArray[synapse.Point](arena, 64)
		require.NoError(t, err)
		wavelet := makeWavelet(t, arena, &source, 5, 250000, 4000000, 4, TrendMean)
		for index := range uint64(1526) {
			source.Push(makePoint(index*10000, sine(index*10000)))
			if index%3 == 0 {
				require.NoError(t, wavelet.Run())
			}
		}
		require.NoError(t, wavelet.Run())
		require.Equal(t, 5, wavelet.Out.Out.Length())
		for index := range 5 {
			wave := wavelet.Out.Out.Get(index)
			if wave.Period.Microsecond() == 1000000 {
				require.InDelta(t, 0.002, cmplx.Abs(wave.Value), 0.0001)
				require.InDelta(t, 0.002, real(wave.Value), 0.0002)
			} else {
				require.Less(t, cmplx.Abs(wave.Value), 0.0003)
			}
		}
		require.NoError(t, wavelet.Run())
	}
	{
		source, err := synapse.NewArray[synapse.Point](arena, 64)
		require.NoError(t, err)
		mean := makeWavelet(t, arena, &source, 5, 250000, 4000000, 4, TrendMean)
		fit := makeWavelet(t, arena, &source, 5, 250000, 4000000, 4, TrendFit)
		line := makeWavelet(t, arena, &source, 5, 250000, 4000000, 4, TrendFit)
		for index := range uint64(20000) {
			microsecond := index*10000 + index%7*1000
			source.Push(makePoint(microsecond, slope(microsecond)))
			require.NoError(t, mean.Run())
			require.NoError(t, fit.Run())
		}
		require.Greater(t, cmplx.Abs(mean.Out.Out.Get(4).Value), 0.0012)
		require.InDelta(t, 0.002, cmplx.Abs(fit.Out.Out.Get(2).Value), 0.00002)
		for _, index := range []int{0, 1, 3, 4} {
			require.Less(t, cmplx.Abs(fit.Out.Out.Get(index).Value), 0.00015)
		}
		source.Reset()
		for index := range uint64(20000) {
			microsecond := index*10000 + index%7*1000
			source.Push(makePoint(microsecond, 1.1+0.001*float64(microsecond)/1e6))
			require.NoError(t, line.Run())
		}
		for index := range 5 {
			require.Less(t, cmplx.Abs(line.Out.Out.Get(index).Value), 1e-7)
		}
	}
	{
		source, err := synapse.NewArray[synapse.Point](arena, 8)
		require.NoError(t, err)
		wavelet := makeWavelet(t, arena, &source, 4, 100000, 1000000, 2, TrendFit)
		source.Push(makePoint(5, 1.5))
		source.Push(makePoint(5, 1.5))
		require.NoError(t, wavelet.Run())
		require.Equal(t, 4, wavelet.Out.Out.Length())
		require.InDelta(t, 0, cmplx.Abs(wavelet.Out.Out.Get(0).Value), 1e-12)
		source.Push(makePoint(400000, 1.5))
		require.NoError(t, wavelet.Run())
		require.InDelta(t, 0, cmplx.Abs(wavelet.Out.Out.Get(3).Value), 1e-12)
		source.Reset()
		require.NoError(t, wavelet.Run())
		require.Equal(t, 0, wavelet.Out.Out.Length())
	}
	{
		source, err := synapse.NewArray[synapse.Point](arena, 512)
		require.NoError(t, err)
		wavelet := makeWavelet(t, arena, &source, 64, 100000, 5000000, 4, TrendFit)
		microsecond := uint64(0)
		allocs := testing.AllocsPerRun(1000, func() {
			microsecond += 3000 + microsecond%2000
			source.Push(makePoint(microsecond, sine(microsecond)))
			wavelet.Run()
		})
		require.Zero(t, allocs)
	}
}

func BenchmarkFourier_Run(b *testing.B) {
	arena := synapse.NewArena(synapse.ArenaChunkSize)
	source, _ := synapse.NewArray[synapse.Point](arena, 4096)
	fourier := &Fourier{}
	fourier.Conf.Waves, fourier.Conf.Trend, fourier.In.In = 64, TrendFit, &source
	fourier.Conf.PeriodMin, fourier.Conf.PeriodMax = quote.NewPeriod(100000),
		quote.NewPeriod(5000000)
	fourier.Init(&synapse.Init{Arena: arena})
	for index := range uint64(4096) {
		source.Push(makePoint(index*1000, sine(index*1000)))
	}
	fourier.Run()
	microsecond := uint64(4096 * 1000)
	b.ResetTimer()
	for range b.N {
		microsecond += 1000
		source.Push(makePoint(microsecond, sine(microsecond)))
		fourier.Run()
	}
}

func BenchmarkWavelet_Run(b *testing.B) {
	arena := synapse.NewArena(synapse.ArenaChunkSize)
	source, _ := synapse.NewArray[synapse.Point](arena, 64)
	wavelet := &Wavelet{}
	wavelet.Conf.Waves, wavelet.Conf.Cycles, wavelet.In.In = 64, 4, &source
	wavelet.Conf.Trend = TrendFit
	wavelet.Conf.PeriodMin, wavelet.Conf.PeriodMax = quote.NewPeriod(100000),
		quote.NewPeriod(5000000)
	wavelet.Init(&synapse.Init{Arena: arena})
	microsecond := uint64(0)
	for range b.N {
		microsecond += 1000 + microsecond%3*500
		source.Push(makePoint(microsecond, sine(microsecond)))
		wavelet.Run()
	}
}
