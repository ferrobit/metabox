package transform

import (
	"encoding/json"
	"math"
	"math/cmplx"
	"testing"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/robots/robot"
	"orion.io/tools/metabox/pkg/synapse"
	"orion.io/tools/metabox/pkg/synapse/blocks/series"
)

type testJournal struct {
	lines []string
}

var _ robot.Journal = &testJournal{}

func (self *testJournal) Record(level robot.Level, text string) {
	self.lines = append(self.lines, string(level)+": "+text)
}

func makeFourier(t *testing.T, source *synapse.Array[synapse.Point],
	waves int, periodMin, periodMax uint64, trend Trend) *Fourier {
	fourier := &Fourier{}
	fourier.Conf.Waves, fourier.Conf.Trend, fourier.In.In = waves, trend, source
	fourier.Conf.PeriodMin = synapse.NewAutoPeriod(periodMin)
	fourier.Conf.PeriodMax = synapse.NewAutoPeriod(periodMax)
	require.NoError(t, fourier.Init(&synapse.Init{}))
	return fourier
}

func makeHarmonics(t *testing.T, source *synapse.Array[synapse.Point],
	waves int, trend Trend) *Fourier {
	fourier := &Fourier{}
	fourier.Conf.Waves, fourier.Conf.Grid, fourier.Conf.Trend = waves, GridWindow, trend
	fourier.In.In = source
	require.NoError(t, fourier.Init(&synapse.Init{}))
	return fourier
}

func makeHistory(t *testing.T, point *synapse.Point,
	span uint64) *series.History[synapse.Point] {
	history := &series.History[synapse.Point]{}
	require.NoError(t, synapse.ResetConf(history))
	history.In.In, history.Conf.Span, history.Conf.Capacity = point, quote.NewPeriod(span), 16
	require.NoError(t, history.Init(&synapse.Init{}))
	return history
}

func makeSpectrum(t *testing.T, span uint64,
	values ...complex128) *synapse.Array[synapse.Wave] {
	waves, err := synapse.NewArray[synapse.Wave](len(values))
	require.NoError(t, err)
	for index, value := range values {
		waves.Push(synapse.Wave{Period: quote.NewPeriod(span / uint64(len(values)-index)),
			Value: value})
	}
	return &waves
}

func makeWavelet(t *testing.T, source *synapse.Array[synapse.Point],
	waves int, periodMin, periodMax uint64, cycles synapse.Double, trend Trend) *Wavelet {
	wavelet := &Wavelet{}
	wavelet.Conf.Waves, wavelet.Conf.Cycles, wavelet.In.In = synapse.AutoCount(waves), cycles, source
	wavelet.Conf.Trend = trend
	wavelet.Conf.PeriodMin = synapse.NewAutoPeriod(periodMin)
	wavelet.Conf.PeriodMax = synapse.NewAutoPeriod(periodMax)
	require.NoError(t, wavelet.Init(&synapse.Init{}))
	return wavelet
}

func makePoint(microsecond uint64, price float64) synapse.Point {
	return synapse.Point{Time: quote.NewTime(1700000000000000+microsecond, 0),
		Price: synapse.Double(price)}
}

func makeRestore(t *testing.T, waves *synapse.Array[synapse.Wave],
	source *synapse.Array[synapse.Point], trend Trend, line bool) *Restore {
	restore := &Restore{}
	restore.Conf.Points, restore.Conf.Trend, restore.Conf.Line = 512, trend, line
	restore.Conf.Detail, restore.Conf.Delay = true, true
	restore.In.Waves, restore.In.In = waves, source
	require.NoError(t, restore.Init(&synapse.Init{}))
	return restore
}

func makeWaves(t *testing.T, count int) *synapse.Array[synapse.Wave] {
	waves, err := synapse.NewArray[synapse.Wave](count)
	require.NoError(t, err)
	for index := range count {
		waves.Push(synapse.Wave{Period: quote.NewPeriod(uint64(index+1) * 1000000), Value: 1i})
	}
	return &waves
}

func peakOuts(peak *Peak) [6]synapse.Double {
	return [6]synapse.Double{peak.Out.Max, peak.Out.Min, peak.Out.Mean, peak.Out.Rise,
		peak.Out.Fall, peak.Out.Level}
}

func testCheck(t *testing.T, block synapse.Block, text string) {
	require.ErrorContains(t, synapse.CheckBlock(block), text)
}

func gains(waves *synapse.Array[synapse.Wave]) []float64 {
	result := make([]float64, waves.Length())
	for index := range result {
		result[index] = math.Round(imag(waves.Get(index).Value)*1000) / 1000
	}
	return result
}

func doubles(array *synapse.Array[synapse.Double]) []float64 {
	result := make([]float64, array.Length())
	for index := range result {
		result[index] = math.Round(float64(array.Get(index))*1000) / 1000
	}
	return result
}

func wobble(microsecond uint64) float64 {
	return slope(microsecond) + 0.001*math.Sin(2*math.Pi*float64(microsecond)/6e6)
}

func sine(microsecond uint64) float64 {
	return 1.1 + 0.002*math.Sin(2*math.Pi*float64(microsecond)/1e6)
}

func slope(microsecond uint64) float64 {
	return sine(microsecond) + 0.001*float64(microsecond)/1e6
}

func TestDip_Run(t *testing.T) {
	{
		dip := &Dip{}
		testCheck(t, dip, "unexpected <nil> input 'In'")
		dip.In.In, dip.Conf.Depth = makeSpectrum(t, 60000000, 1, 2), 61
		testCheck(t, dip, "'Depth': value (61) is more than 60")
		dip.Conf.Depth = 0
		require.NoError(t, dip.Init(&synapse.Init{}))
		require.NoError(t, dip.Run())
		require.True(t, math.IsNaN(float64(dip.Out.Period)))
		dip.Free()
		require.True(t, math.IsNaN(float64(dip.Out.Period)))
	}
	{
		dip := &Dip{}
		dip.In.In = makeSpectrum(t, 60000000, 4, 2, 1, 3, 5)
		require.NoError(t, dip.Init(&synapse.Init{}))
		require.NoError(t, dip.Run())
		require.Equal(t, synapse.Double(20), dip.Out.Period)
		dip.In.In.Reset()
		require.NoError(t, dip.Run())
		require.True(t, math.IsNaN(float64(dip.Out.Period)))
	}
	{
		dip := &Dip{}
		dip.In.In = makeSpectrum(t, 60000000, 200i, 20, 1, 50, 100)
		dip.Conf.Depth = 20
		require.NoError(t, dip.Init(&synapse.Init{}))
		require.NoError(t, dip.Run())
		require.Equal(t, synapse.Double(20), dip.Out.Period)
		dip.Conf.Depth, dip.version = 41, 0
		require.NoError(t, dip.Run())
		require.True(t, math.IsNaN(float64(dip.Out.Period)))
	}
	{
		waves, err := synapse.NewArray[synapse.Wave](4)
		require.NoError(t, err)
		for index, level := range []complex128{9, 3, 4, 1} {
			waves.Push(synapse.Wave{Period: quote.NewPeriod(uint64(8-index) * 1000000),
				Value: level})
		}
		dip := &Dip{}
		dip.In.In = &waves
		require.NoError(t, dip.Init(&synapse.Init{}))
		require.NoError(t, dip.Run())
		require.Equal(t, synapse.Double(7), dip.Out.Period)
		dip.Out.Period = 0
		require.NoError(t, dip.Run())
		require.Equal(t, synapse.Double(0), dip.Out.Period)
	}
}

func TestFilter_Init(t *testing.T) {
	init := &synapse.Init{}
	waves := makeWaves(t, 5)
	{
		var filter Filter
		testCheck(t, &filter, "unexpected <nil> input 'In'")
		filter.In.In = waves
		filter.Conf.Pass = 4
		testCheck(t, &filter, "invalid transform.Pass (4)")
		filter.Conf.Pass, filter.Conf.Order = PassBandstop, 17
		testCheck(t, &filter, "'Order': value (17) is more than 16")
		filter.Conf.Order = -1
		testCheck(t, &filter, "'Order': value (-1) is less than 0")
		filter.Conf.Order = 0
		waves.SetInfo(synapse.ArrayInfo{Span: quote.NewPeriod(60000000), Size: 5, Cycles: 4})
		require.NoError(t, filter.Init(init))
		require.Equal(t, 5, filter.Out.Out.Capacity())
		info := filter.Out.Out.Info()
		require.Equal(t, synapse.ArrayInfo{Span: quote.NewPeriod(60000000), Size: 5, Cycles: 4},
			synapse.ArrayInfo{Span: info.Span, Size: info.Size, Cycles: info.Cycles})
		require.Same(t, waves, info.Source)
		require.Same(t, &filter.gains, info.Gains)
		require.Nil(t, filter.previous)
		var second Filter
		second.In.In = &filter.Out.Out
		require.NoError(t, second.Init(init))
		require.Same(t, waves, second.Out.Out.Info().Source)
		require.Same(t, &second.gains, second.Out.Out.Info().Gains)
		require.Same(t, &filter.gains, second.previous)
		filter.Free()
		require.Equal(t, 0, filter.Out.Out.Capacity())
		require.Equal(t, 0, filter.gains.Capacity())
	}
	{
		filter := &Filter{}
		require.NoError(t, synapse.ResetConf(filter))
		require.Equal(t, PassLowpass, filter.Conf.Pass)
		require.Equal(t, uint64(60000000), filter.Conf.Period.Microsecond())
		require.Equal(t, uint64(300000000), filter.Conf.Upper.Microsecond())
		require.Equal(t, 2, filter.Conf.Order)
	}
}

func TestFilter_Run(t *testing.T) {
	waves := makeWaves(t, 5)
	run := func(pass Pass, order int, period, upper uint64) []float64 {
		filter := &Filter{}
		filter.Conf.Pass, filter.Conf.Order, filter.In.In = pass, order, waves
		filter.Conf.Period, filter.Conf.Upper = quote.NewPeriod(period), quote.NewPeriod(upper)
		require.NoError(t, filter.Init(&synapse.Init{}))
		require.NoError(t, filter.Run())
		return gains(&filter.Out.Out)
	}
	{
		require.Equal(t, []float64{0, 0, 1, 1, 1}, run(PassLowpass, 0, 3000000, 0))
		require.Equal(t, []float64{1, 1, 1, 0, 0}, run(PassHighpass, 0, 3000000, 0))
		require.Equal(t, []float64{0, 1, 1, 1, 0}, run(PassBandpass, 0, 4000000, 2000000))
		require.Equal(t, []float64{1, 0, 0, 0, 1}, run(PassBandstop, 0, 2000000, 4000000))
		require.Equal(t, []float64{1, 1, 1, 1, 1}, run(PassLowpass, 0, 0, 0))
	}
	{
		require.Equal(t, []float64{0.243, 0.707, 0.914, 0.97, 0.987}, run(PassLowpass, 2, 2000000, 0))
		require.Equal(t, []float64{0.97, 0.707, 0.406, 0.243, 0.158}, run(PassHighpass, 2, 2000000,
			0))
		require.Equal(t, []float64{0.242, 0.686, 0.796, 0.686, 0.532}, run(PassBandpass, 2, 2000000,
			4000000))
	}
	{
		filter := &Filter{}
		period := synapse.Double(2)
		filter.Conf.Period, filter.In.In, filter.In.Period = quote.NewPeriod(9000000), waves,
			&period
		require.NoError(t, filter.Init(&synapse.Init{}))
		require.NoError(t, filter.Run())
		require.Equal(t, []float64{0, 1, 1, 1, 1}, gains(&filter.Out.Out))
		require.Equal(t, []float64{0, 1, 1, 1, 1}, doubles(&filter.gains))
		version, gained := filter.Out.Out.Version(), filter.gains.Version()
		require.NoError(t, filter.Run())
		require.Equal(t, version, filter.Out.Out.Version())
		period = synapse.Double(math.NaN())
		require.NoError(t, filter.Run())
		require.Equal(t, []float64{1, 1, 1, 1, 1}, gains(&filter.Out.Out))
		require.Equal(t, []float64{1, 1, 1, 1, 1}, doubles(&filter.gains))
		require.Greater(t, filter.gains.Version(), gained)
		version, gained = filter.Out.Out.Version(), filter.gains.Version()
		require.NoError(t, filter.Run())
		require.Equal(t, version, filter.Out.Out.Version())
		waves.Push(synapse.Wave{Period: quote.NewPeriod(1000000), Value: 1i})
		require.NoError(t, filter.Run())
		require.Equal(t, []float64{1, 1, 1, 1, 1}, gains(&filter.Out.Out))
		require.Greater(t, filter.Out.Out.Version(), version)
		require.Equal(t, gained, filter.gains.Version())
	}
	{
		waves := makeWaves(t, 5)
		low, high := &Filter{}, &Filter{}
		low.Conf.Period, low.In.In = quote.NewPeriod(3000000), waves
		high.Conf.Pass, high.Conf.Period, high.In.In = PassHighpass, quote.NewPeriod(4000000),
			&low.Out.Out
		require.NoError(t, low.Init(&synapse.Init{}))
		require.NoError(t, high.Init(&synapse.Init{}))
		require.NoError(t, low.Run())
		require.NoError(t, high.Run())
		require.Equal(t, []float64{0, 0, 1, 1, 0}, gains(&high.Out.Out))
		require.Equal(t, []float64{0, 0, 1, 1, 0}, doubles(&high.gains))
		require.Equal(t, []float64{0, 0, 1, 1, 1}, doubles(&low.gains))
	}
}

func TestFourier_Init(t *testing.T) {
	init := &synapse.Init{}
	var source synapse.Array[synapse.Point]
	{
		fourier := makeFourier(t, &source, 3, 1000000, 4000000, TrendMean)
		require.Equal(t, 3, fourier.Out.Out.Capacity())
		require.Equal(t, uint64(2000000), fourier.bins.Get(1).period.Microsecond())
		require.NoError(t, fourier.Run())
		require.Equal(t, 0, fourier.Out.Out.Length())
		fourier.Free()
		require.Equal(t, 0, fourier.Out.Out.Capacity())
	}
	{
		fourier := makeFourier(t, &source, 1, 1000000, 1000000, TrendMean)
		require.Equal(t, uint64(1000000), fourier.bins.Get(0).period.Microsecond())
	}
	{
		var fourier Fourier
		testCheck(t, &fourier, "'Waves': value (0) is less than 1")
		fourier.In.In = &source
		require.ErrorContains(t, fourier.Init(init), "auto PeriodMax needs the span of the input")
		spanned := synapse.Array[synapse.Point]{}
		spanned.SetInfo(synapse.ArrayInfo{Span: quote.NewPeriod(600000000), Size: 100})
		fourier.In.In, fourier.Conf.Waves = &spanned, 3
		require.NoError(t, fourier.Init(init))
		require.Equal(t, uint64(1000000), fourier.bins.Get(0).period.Microsecond())
		require.Equal(t, uint64(600000000), fourier.bins.Get(2).period.Microsecond())
		require.Equal(t, synapse.ArrayInfo{Span: quote.NewPeriod(600000000), Size: 3,
			Trend: "mean"}, fourier.Out.Out.Info())
		fourier.Conf.Trend = TrendAuto
		testCheck(t, &fourier, "'auto' is not one of 'mean,ends,fit'")
		fourier.Conf.Trend = TrendMean
		fourier.Conf.PeriodMin = synapse.NewAutoPeriod(60000000)
		require.NoError(t, fourier.Init(init))
		require.Equal(t, uint64(60000000), fourier.bins.Get(0).period.Microsecond())
		fourier.In.In, fourier.Conf.Waves = &source, 0
		fourier.Conf.PeriodMin = synapse.NewAutoPeriod(2)
		fourier.Conf.PeriodMax = synapse.NewAutoPeriod(1)
		require.ErrorContains(t, fourier.Init(init), "invalid periods")
		fourier.Conf.PeriodMax = synapse.NewAutoPeriod(3)
		fourier.Conf.Waves, fourier.Conf.Trend = 1, TrendAuto+1
		testCheck(t, &fourier, "invalid transform.Trend (4)")
		fourier.Conf.Trend = TrendMean - 1
		testCheck(t, &fourier, "invalid transform.Trend (-1)")
		fourier.Conf.Waves, fourier.Conf.Trend = 0, TrendFit
		require.ErrorContains(t, fourier.Init(init), "failed to create fourier output")
	}
	{
		var fourier Fourier
		fourier.In.In, fourier.Conf.Grid, fourier.Conf.Waves = &source, GridWindow+1, 4
		testCheck(t, &fourier, "invalid transform.Grid (2)")
		fourier.Conf.Grid = GridWindow
		require.NoError(t, fourier.Init(init))
		require.Equal(t, 4, fourier.bins.Length())
	}
}

func TestFourier_Run(t *testing.T) {
	{
		source, err := synapse.NewArray[synapse.Point](1000)
		require.NoError(t, err)
		fourier := makeFourier(t, &source, 5, 250000, 4000000, TrendMean)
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
		source, err := synapse.NewArray[synapse.Point](1000)
		require.NoError(t, err)
		mean := makeFourier(t, &source, 5, 250000, 4000000, TrendMean)
		ends := makeFourier(t, &source, 5, 250000, 4000000, TrendEnds)
		fit := makeFourier(t, &source, 5, 250000, 4000000, TrendFit)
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
		source, err := synapse.NewArray[synapse.Point](500)
		require.NoError(t, err)
		sliding := []*Fourier{makeFourier(t, &source, 16, 100000, 5000000, TrendMean),
			makeFourier(t, &source, 16, 100000, 5000000, TrendEnds),
			makeFourier(t, &source, 16, 100000, 5000000, TrendFit)}
		for index := range uint64(2900) {
			microsecond := index*5000 + index%7*700
			source.Push(makePoint(microsecond, slope(microsecond)+float64(index%13)*1e-4))
			for _, fourier := range sliding {
				require.NoError(t, fourier.Run())
			}
		}
		for _, fourier := range sliding {
			fresh := makeFourier(t, &source, 16, 100000, 5000000, fourier.Conf.Trend)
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
		source, err := synapse.NewArray[synapse.Point](8)
		require.NoError(t, err)
		fourier := makeFourier(t, &source, 4, 100000, 1000000, TrendMean)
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
		source, err := synapse.NewArray[synapse.Point](512)
		require.NoError(t, err)
		fourier := makeFourier(t, &source, 64, 100000, 5000000, TrendFit)
		microsecond := uint64(0)
		allocs := testing.AllocsPerRun(1000, func() {
			microsecond += 3000
			source.Push(makePoint(microsecond, sine(microsecond)))
			fourier.Run()
		})
		require.Zero(t, allocs)
	}
}

func TestFourier_Window(t *testing.T) {
	{
		source, err := synapse.NewArray[synapse.Point](8192)
		require.NoError(t, err)
		fourier := makeHarmonics(t, &source, 8, TrendMean)
		for index := range uint64(6401) {
			seconds := float64(index) / 100
			source.Push(makePoint(index*10000, 1.1+0.002*math.Cos(2*math.Pi*3*seconds/64+0.5)))
		}
		require.NoError(t, fourier.Run())
		require.Equal(t, uint64(8000000), fourier.Out.Out.Get(0).Period.Microsecond())
		require.Equal(t, uint64(64000000), fourier.Out.Out.Get(7).Period.Microsecond())
		for index := range 8 {
			if value := fourier.Out.Out.Get(index).Value; index == 5 {
				require.InDelta(t, 0.002, cmplx.Abs(value), 1e-6)
				require.InDelta(t, 0.5, cmplx.Phase(value), 0.01)
			} else {
				require.Less(t, cmplx.Abs(value), 1e-6)
			}
		}
	}
	{
		point := synapse.Point{}
		history := makeHistory(t, &point, 3000000)
		sliding := []*Fourier{makeHarmonics(t, &history.Out.Out, 16, TrendMean),
			makeHarmonics(t, &history.Out.Out, 16, TrendEnds),
			makeHarmonics(t, &history.Out.Out, 16, TrendFit),
			makeFourier(t, &history.Out.Out, 16, 100000, 5000000, TrendFit)}
		microsecond := uint64(0)
		for index := range uint64(2900) {
			if index%97 != 0 {
				microsecond = index*5000 + index%7*700 + index/1500*5000000
			}
			point = makePoint(microsecond, slope(microsecond)+float64(index%13)*1e-4)
			require.NoError(t, history.Run())
			for _, fourier := range sliding {
				require.NoError(t, fourier.Run())
			}
		}
		require.Equal(t, uint64(3000000), history.Out.Out.Last().Time.Microsecond()-
			history.Out.Out.Get(0).Time.Microsecond())
		for _, fourier := range sliding {
			require.Positive(t, fourier.runs)
			fresh := &Fourier{}
			fresh.Conf, fresh.In.In = fourier.Conf, fourier.In.In
			require.NoError(t, fresh.Init(&synapse.Init{}))
			require.NoError(t, fresh.Run())
			for index := range 16 {
				require.Equal(t, fresh.Out.Out.Get(index).Period, fourier.Out.Out.Get(index).Period)
				require.InDelta(t, real(fresh.Out.Out.Get(index).Value),
					real(fourier.Out.Out.Get(index).Value), 1e-9)
				require.InDelta(t, imag(fresh.Out.Out.Get(index).Value),
					imag(fourier.Out.Out.Get(index).Value), 1e-9)
			}
		}
		allocs := testing.AllocsPerRun(1000, func() {
			microsecond += 3000
			point = makePoint(microsecond, sine(microsecond))
			history.Run()
			sliding[0].Run()
		})
		require.Zero(t, allocs)
	}
}

func TestGrid_MarshalText(t *testing.T) {
	{
		data, err := json.Marshal(struct{ Grid Grid }{GridWindow})
		require.NoError(t, err)
		require.Equal(t, `{"Grid":"window"}`, string(data))
		var value struct{ Grid Grid }
		require.NoError(t, json.Unmarshal([]byte(`{"Grid":"log"}`), &value))
		require.Equal(t, GridLog, value.Grid)
	}
	{
		_, err := Grid(2).MarshalText()
		require.ErrorContains(t, err, "invalid transform.Grid (2)")
		value := GridWindow
		require.ErrorContains(t, value.UnmarshalText([]byte("linear")),
			"unknown transform.Grid 'linear'")
		require.Equal(t, GridWindow, value)
	}
}

func TestHann_Run(t *testing.T) {
	{
		hann := &Hann{}
		testCheck(t, hann, "unexpected <nil> input 'In'")
		hann.In.In = makeSpectrum(t, 12000000, 0, 0, 0, 1)
		filtered, err := synapse.NewArray[synapse.Double](4)
		require.NoError(t, err)
		hann.In.In.SetInfo(synapse.ArrayInfo{Span: quote.NewPeriod(12000000), Size: 4,
			Source: hann.In.In, Gains: &filtered})
		require.NoError(t, hann.Init(&synapse.Init{}))
		require.Equal(t, synapse.ArrayInfo{Span: quote.NewPeriod(12000000), Size: 4},
			hann.Out.Out.Info())
		require.NoError(t, hann.Run())
		require.Equal(t, []synapse.Wave{{Period: quote.NewPeriod(4000000), Value: 0},
			{Period: quote.NewPeriod(6000000), Value: -0.5},
			{Period: quote.NewPeriod(12000000), Value: 1}},
			[]synapse.Wave{hann.Out.Out.Get(0), hann.Out.Out.Get(1), hann.Out.Out.Get(2)})
		require.Equal(t, 3, hann.Out.Out.Length())
		hann.Out.Out.Reset()
		require.NoError(t, hann.Run())
		require.Zero(t, hann.Out.Out.Length())
		hann.Free()
		require.Zero(t, hann.Out.Out.Capacity())
	}
	{
		waves, err := synapse.NewArray[synapse.Wave](4)
		require.NoError(t, err)
		for index, value := range []complex128{2i, 1, 0, 4} {
			waves.Push(synapse.Wave{Period: quote.NewPeriod(12000000 / uint64(index+1)),
				Value: value})
		}
		hann := &Hann{}
		hann.In.In = &waves
		require.NoError(t, hann.Init(&synapse.Init{}))
		require.NoError(t, hann.Run())
		require.Equal(t, []complex128{2i - 0.5, 1 - 1i, -2.5},
			[]complex128{hann.Out.Out.Get(0).Value, hann.Out.Out.Get(1).Value,
				hann.Out.Out.Get(2).Value})
		require.NoError(t, waves.Grow(8))
		waves.Push(synapse.Wave{Period: quote.NewPeriod(2400000), Value: 1})
		require.NoError(t, hann.Run())
		require.Equal(t, 8, hann.Out.Out.Capacity())
		require.Equal(t, 4, hann.Out.Out.Length())
	}
	{
		journal := &testJournal{}
		hann := &Hann{}
		hann.In.In = makeWaves(t, 3)
		require.NoError(t, hann.Init(&synapse.Init{Settings: robot.Settings{Journal: journal}}))
		require.NoError(t, hann.Run())
		hann.In.In.Push(synapse.Wave{Period: quote.NewPeriod(5000000)})
		require.NoError(t, hann.Run())
		require.Zero(t, hann.Out.Out.Length())
		require.Len(t, journal.lines, 1)
		require.Contains(t, journal.lines[0], "the waves are not the harmonics of a window")
		hann.In.In.Reset()
		hann.In.In.Push(synapse.Wave{})
		hann.In.In.Push(synapse.Wave{})
		require.NoError(t, hann.Run())
		require.Zero(t, hann.Out.Out.Length())
	}
}

func TestPass_MarshalText(t *testing.T) {
	{
		data, err := json.Marshal(struct{ Pass Pass }{PassBandstop})
		require.NoError(t, err)
		require.Equal(t, `{"Pass":"bandstop"}`, string(data))
		var value struct{ Pass Pass }
		require.NoError(t, json.Unmarshal([]byte(`{"Pass":"highpass"}`), &value))
		require.Equal(t, PassHighpass, value.Pass)
	}
	{
		_, err := Pass(4).MarshalText()
		require.ErrorContains(t, err, "invalid transform.Pass (4)")
		value := PassBandpass
		require.ErrorContains(t, value.UnmarshalText([]byte("notch")),
			"unknown transform.Pass 'notch'")
		require.Equal(t, PassBandpass, value)
	}
}

func TestPeak_Run(t *testing.T) {
	{
		peak := &Peak{}
		testCheck(t, peak, "unexpected <nil> input 'In'")
		points, err := synapse.NewArray[synapse.Point](8)
		require.NoError(t, err)
		peak.In.In = &points
		require.NoError(t, peak.Init(&synapse.Init{}))
		require.NoError(t, peak.Run())
		for _, value := range peakOuts(peak) {
			require.True(t, math.IsNaN(float64(value)))
		}
		points.Push(makePoint(5000000, 1.5))
		require.NoError(t, peak.Run())
		require.Equal(t, [6]synapse.Double{1.5, 1.5, 1.5, 0, 0, 0}, peakOuts(peak))
		for _, point := range []synapse.Point{makePoint(6000000, 3.5), makePoint(8000000, 0.5),
			makePoint(9000000, 2.5)} {
			points.Push(point)
		}
		require.NoError(t, peak.Run())
		require.Equal(t, [6]synapse.Double{3.5, 0.5, 2.25, 1.25, 1.75, 1.75}, peakOuts(peak))
		peak.Out.Rise = 0
		require.NoError(t, peak.Run())
		require.Equal(t, synapse.Double(0), peak.Out.Rise)
		points.Reset()
		require.NoError(t, peak.Run())
		for _, value := range peakOuts(peak) {
			require.True(t, math.IsNaN(float64(value)))
		}
		points.Push(makePoint(1000000, 2))
		require.NoError(t, peak.Run())
		require.Equal(t, synapse.Double(2), peak.Out.Max)
		peak.Free()
		for _, value := range peakOuts(peak) {
			require.True(t, math.IsNaN(float64(value)))
		}
		require.Equal(t, uint64(0), peak.version)
	}
	{
		points, err := synapse.NewArray[synapse.Point](4)
		require.NoError(t, err)
		points.Push(makePoint(1000000, 1))
		points.Push(makePoint(1000000, 4))
		peak := &Peak{}
		peak.In.In = &points
		require.NoError(t, peak.Init(&synapse.Init{}))
		require.NoError(t, peak.Run())
		require.Equal(t, [6]synapse.Double{4, 1, 2.5, 1.5, 1.5, 1.5}, peakOuts(peak))
	}
	{
		points, err := synapse.NewArray[synapse.Point](600)
		require.NoError(t, err)
		for second := range uint64(600) {
			points.Push(makePoint(second*1000000, 0.0001+0.0003*math.Sin(2*math.Pi*float64(second)/60)))
		}
		peak := &Peak{}
		peak.In.In = &points
		require.NoError(t, peak.Init(&synapse.Init{}))
		require.NoError(t, peak.Run())
		require.InDelta(t, 0.0004, float64(peak.Out.Max), 0.000002)
		require.InDelta(t, -0.0002, float64(peak.Out.Min), 0.000002)
		require.InDelta(t, 0.0001, float64(peak.Out.Mean), 0.000002)
		require.InDelta(t, 0.0003, float64(peak.Out.Rise), 0.000002)
		require.InDelta(t, 0.0003, float64(peak.Out.Fall), 0.000002)
		require.InDelta(t, 0.0003, float64(peak.Out.Level), 0.000002)
	}
}

func TestPeak_Span(t *testing.T) {
	points, err := synapse.NewArray[synapse.Point](8)
	require.NoError(t, err)
	for _, point := range []synapse.Point{makePoint(1000000, 9), makePoint(4000000, 1),
		makePoint(6000000, 2), makePoint(8000000, 5), makePoint(10000000, 3)} {
		points.Push(point)
	}
	{
		peak := &Peak{}
		require.NoError(t, json.Unmarshal([]byte(`{"Span": "4s"}`), &peak.Conf))
		peak.In.In = &points
		require.NoError(t, synapse.CheckBlock(peak))
		require.NoError(t, peak.Init(&synapse.Init{}))
		require.NoError(t, peak.Run())
		require.Equal(t, [6]synapse.Double{5, 2, 3.5, 1.5, 1.5, 1.5}, peakOuts(peak))
		points.Push(makePoint(12000000, 0))
		require.NoError(t, peak.Run())
		require.Equal(t, [6]synapse.Double{5, 0, 4, 1, 4, 4}, peakOuts(peak))
	}
	{
		peak := &Peak{}
		peak.Conf.Span = synapse.NewAutoPeriod(1)
		peak.In.In = &points
		require.NoError(t, peak.Init(&synapse.Init{}))
		require.NoError(t, peak.Run())
		require.Equal(t, [6]synapse.Double{0, 0, 0, 0, 0, 0}, peakOuts(peak))
	}
	{
		peak := &Peak{}
		peak.Conf.Span = synapse.NewAutoPeriod(3600000000)
		peak.In.In = &points
		require.NoError(t, peak.Init(&synapse.Init{}))
		require.NoError(t, peak.Run())
		whole := &Peak{}
		whole.In.In = &points
		require.NoError(t, whole.Init(&synapse.Init{}))
		require.NoError(t, whole.Run())
		require.Equal(t, peakOuts(whole), peakOuts(peak))
		require.Equal(t, synapse.Double(9), peak.Out.Max)
	}
}

func TestRestore_Init(t *testing.T) {
	init := &synapse.Init{}
	waves := makeWaves(t, 3)
	var source synapse.Array[synapse.Point]
	{
		var restore Restore
		restore.Conf.Points = 2
		testCheck(t, &restore, "unexpected <nil> input 'Waves'")
		restore.In.Waves = waves
		testCheck(t, &restore, "unexpected <nil> input 'In'")
		restore.In.In, restore.Conf.Points = &source, 1
		testCheck(t, &restore, "'Points': value (1) is less than 2")
		restore.Conf.Points, restore.Conf.Trend = 4, 4
		testCheck(t, &restore, "invalid transform.Trend (4)")
		restore.Conf.Trend = TrendFit
		require.NoError(t, restore.Init(init))
		require.Equal(t, 4, restore.Out.Out.Capacity())
		require.Equal(t, 3, cap(restore.terms))
		restore.Free()
		require.Equal(t, 0, restore.Out.Out.Capacity())
	}
	{
		restore := &Restore{}
		require.NoError(t, synapse.ResetConf(restore))
		require.True(t, restore.Conf.Points.Auto())
		require.Equal(t, TrendAuto, restore.Conf.Trend)
		require.True(t, restore.Conf.Line)
		require.True(t, restore.Conf.Detail)
		require.False(t, restore.Conf.Delay)
		require.True(t, restore.Conf.Lag.Auto())
		restore.In.Waves, restore.In.In = waves, &source
		require.NoError(t, restore.Init(init))
		require.Equal(t, 512, restore.Out.Out.Capacity())
		source.SetInfo(synapse.ArrayInfo{Span: quote.NewPeriod(60000000), Size: 5000})
		require.NoError(t, restore.Init(init))
		require.Equal(t, 4096, restore.Out.Out.Capacity())
		require.Zero(t, restore.cycles)
		waves.SetInfo(synapse.ArrayInfo{Size: 3, Cycles: 4})
		restore.Conf.Points = 100
		require.NoError(t, restore.Init(init))
		require.Equal(t, 5000, restore.Out.Out.Capacity())
		require.Equal(t, synapse.ArrayInfo{Span: quote.NewPeriod(60000000), Size: 5000},
			restore.Out.Out.Info())
		require.Equal(t, 4.0, restore.cycles)
		require.Equal(t, TrendEnds, restore.removed)
		waves.SetInfo(synapse.ArrayInfo{Size: 3, Cycles: 4, Trend: "mean"})
		require.NoError(t, restore.Init(init))
		require.Equal(t, TrendMean, restore.removed)
		restore.Conf.Trend = TrendFit
		require.NoError(t, restore.Init(init))
		require.Equal(t, TrendFit, restore.removed)
		restore.Conf.Trend = TrendAuto
		waves.SetInfo(synapse.ArrayInfo{Size: 3, Cycles: 4, Trend: "slope"})
		require.ErrorContains(t, restore.Init(init), "failed to take the trend of the waves")
	}
}

func TestRestore_Run(t *testing.T) {
	worst := func(restore *Restore, truth func(microsecond uint64) float64) float64 {
		result, output := 0.0, &restore.Out.Out
		for index := 51; index < output.Length()-51; index++ {
			point := output.Get(index)
			microsecond := (point.Time.Microsecond() - 1700000000000000) / 10000 * 10000
			result = max(result, math.Abs(float64(point.Price)-truth(microsecond)))
		}
		return result
	}
	{
		source, err := synapse.NewArray[synapse.Point](1000)
		require.NoError(t, err)
		waves := makeWaves(t, 2)
		restore := makeRestore(t, waves, &source, TrendEnds, true)
		restore.Conf.Detail = false
		require.NoError(t, restore.Run())
		require.Zero(t, restore.Out.Out.Length())
		source.Push(makePoint(0, 1))
		source.Push(makePoint(0, 2))
		require.NoError(t, restore.Run())
		require.Zero(t, restore.Out.Out.Length())
		source.Push(makePoint(1000000, 3))
		waves.Reset()
		waves.Push(synapse.Wave{Period: quote.NewPeriod(2000000), Value: 1})
		require.NoError(t, restore.Run())
		require.Equal(t, 512, restore.Out.Out.Length())
		require.InDelta(t, 0, float64(restore.Out.Out.Get(0).Price), 1e-9)
		require.InDelta(t, 4, float64(restore.Out.Out.Last().Price), 1e-9)
		require.Equal(t, uint64(1000000), restore.Out.Out.Last().Time.Microsecond()-
			restore.Out.Out.Get(0).Time.Microsecond())
		version := restore.Out.Out.Version()
		require.NoError(t, restore.Run())
		require.Equal(t, version, restore.Out.Out.Version())
	}
	{
		source, err := synapse.NewArray[synapse.Point](1000)
		require.NoError(t, err)
		for index := range uint64(1000) {
			source.Push(makePoint(index*10000, wobble(index*10000)))
		}
		for _, trend := range []Trend{TrendMean, TrendEnds, TrendFit} {
			fourier := makeFourier(t, &source, 128, 250000, 20000000, trend)
			restore := makeRestore(t, &fourier.Out.Out, &source, TrendAuto, true)
			detail := makeRestore(t, &fourier.Out.Out, &source, TrendAuto, true)
			restore.Conf.Detail = false
			require.NoError(t, fourier.Run())
			require.NoError(t, restore.Run())
			require.NoError(t, detail.Run())
			require.Equal(t, trend, restore.removed)
			if trend == TrendMean {
				require.Less(t, worst(restore, wobble), 0.0012)
			} else {
				require.Less(t, worst(restore, wobble), 0.00015)
			}
			require.Less(t, worst(detail, wobble), 1e-12)
		}
		fourier := makeFourier(t, &source, 128, 250000, 20000000, TrendFit)
		filter := &Filter{}
		filter.Conf.Period, filter.Conf.Order, filter.In.In = quote.NewPeriod(3000000), 4,
			&fourier.Out.Out
		require.NoError(t, filter.Init(&synapse.Init{}))
		smooth := makeRestore(t, &filter.Out.Out, &source, TrendFit, true)
		whole := makeRestore(t, &fourier.Out.Out, &source, TrendFit, true)
		waves := makeRestore(t, &fourier.Out.Out, &source, TrendFit, false)
		whole.Conf.Detail, waves.Conf.Detail = false, false
		require.NoError(t, fourier.Run())
		require.NoError(t, filter.Run())
		require.NoError(t, smooth.Run())
		require.NoError(t, whole.Run())
		require.NoError(t, waves.Run())
		require.Less(t, worst(smooth, func(microsecond uint64) float64 {
			return wobble(microsecond) - sine(microsecond) + 1.1
		}), 0.0003)
		sum, line := 0.0, make([]float64, 512)
		for index := range line {
			line[index] = float64(whole.Out.Out.Get(index).Price - waves.Out.Out.Get(index).Price)
			sum += float64(waves.Out.Out.Get(index).Price)
		}
		require.Less(t, math.Abs(sum/512), 0.0002)
		for index := 1; index < 511; index++ {
			require.InDelta(t, 0, line[index+1]-2*line[index]+line[index-1], 1e-12)
		}
	}
	for _, trend := range []Trend{TrendFit, TrendMean} {
		point := synapse.Point{}
		history := makeHistory(t, &point, 120000000)
		wavelet := makeWavelet(t, &history.Out.Out, 0, 0, 0, 4, trend)
		restore := makeRestore(t, &wavelet.Out.Out, &history.Out.Out, TrendAuto, true)
		restore.Conf.Detail = false
		require.Equal(t, trend, restore.removed)
		price := func(microsecond uint64) float64 {
			seconds := float64(microsecond) / 1e6
			return 1.1 + 0.0002*seconds/60 + 0.0005*math.Sin(2*math.Pi*seconds/40+0.4) +
				0.0002*math.Sin(2*math.Pi*seconds/7+1.2)
		}
		for index := range uint64(3000) {
			point = makePoint(index*100000+index%3*20000, price(index*100000+index%3*20000))
			require.NoError(t, history.Run())
			require.NoError(t, wavelet.Run())
			require.NoError(t, restore.Run())
		}
		output, input := &restore.Out.Out, &history.Out.Out
		worst, sum := 0.0, 0.0
		for index := range output.Length() {
			restored := output.Get(output.Length() - 1 - index)
			held := input.Get(input.Length() - 2 - index)
			miss := float64(restored.Price - held.Price)
			worst, sum = max(worst, math.Abs(miss)), sum+miss*miss
		}
		require.Equal(t, input.Length(), output.Length())
		require.Equal(t, input.Capacity(), output.Capacity())
		require.Less(t, worst, 0.00004)
		require.Less(t, math.Sqrt(sum/float64(output.Length())), 0.000015)
		pushed := output.Pushed()
		require.NoError(t, wavelet.Run())
		require.NoError(t, restore.Run())
		require.Equal(t, pushed, output.Pushed())
		history.Out.Out.Reset()
		require.NoError(t, restore.Run())
		require.Zero(t, output.Length())
		require.False(t, restore.line.started)
		restore.Free()
		require.Nil(t, restore.weights)
	}
	for _, pass := range []Pass{PassLowpass, PassHighpass} {
		point := synapse.Point{}
		history := makeHistory(t, &point, 120000000)
		wavelet := makeWavelet(t, &history.Out.Out, 0, 0, 0, 4, TrendFit)
		filter := &Filter{}
		filter.Conf.Pass, filter.Conf.Period, filter.Conf.Order, filter.In.In = pass,
			quote.NewPeriod(10000000), 2, &wavelet.Out.Out
		require.NoError(t, filter.Init(&synapse.Init{}))
		restore := makeRestore(t, &filter.Out.Out, &history.Out.Out, TrendFit, true)
		waves := makeRestore(t, &filter.Out.Out, &history.Out.Out, TrendFit, false)
		instant := makeRestore(t, &filter.Out.Out, &history.Out.Out, TrendFit, true)
		instant.Conf.Delay = false
		gain, trend := func(period float64) float64 {
			return 1 / math.Sqrt(1+math.Pow(10/period, 4))
		}, 1.0
		if pass == PassHighpass {
			gain, trend = func(period float64) float64 {
				return 1 / math.Sqrt(1+math.Pow(period/10, 4))
			}, 0
		}
		price := func(seconds, trend, slow, fast float64) float64 {
			return trend*(1.1+0.0002*seconds/60) + slow*0.0005*math.Sin(2*math.Pi*seconds/40+0.4) +
				fast*0.0002*math.Sin(2*math.Pi*seconds/7+1.2)
		}
		worst, sum := 0.0, 0.0
		for index := range uint64(3000) {
			microsecond := index*100000 + index%3*20000
			point = makePoint(microsecond, price(float64(microsecond)/1e6, 1, 1, 1))
			require.NoError(t, history.Run())
			require.NoError(t, wavelet.Run())
			require.NoError(t, filter.Run())
			require.NoError(t, restore.Run())
			require.NoError(t, waves.Run())
			require.NoError(t, instant.Run())
			require.Equal(t, 1700000000000000+microsecond,
				instant.Out.Out.Last().Time.Microsecond())
			if last := restore.Out.Out.Last(); index >= 1500 {
				seconds := float64(last.Time.Microsecond()-1700000000000000) / 1e6
				miss := float64(last.Price) - price(seconds, trend, gain(40), gain(7))
				worst, sum = max(worst, math.Abs(miss)), sum+miss*miss
			}
		}
		output := &restore.Out.Out
		require.Less(t, worst, 0.00004)
		require.Less(t, math.Sqrt(sum/1500), 0.000015)
		require.InDelta(t, map[Pass]float64{PassLowpass: 2.81, PassHighpass: 4.63}[pass],
			restore.lag, 0.01)
		require.Zero(t, instant.lag)
		require.Equal(t, history.Out.Out.Length(), instant.Out.Out.Length())
		require.Equal(t, map[Pass][2]float64{PassLowpass: {0, 1}, PassHighpass: {1, -1}}[pass],
			[2]float64{restore.floor, restore.share})
		require.Equal(t, history.Out.Out.Last().Time.Microsecond()-
			uint64(math.Round(restore.lag*1e6)), output.Last().Time.Microsecond())
		require.InDelta(t, restore.share*restore.line.level(restore.lag),
			float64(output.Last().Price-waves.Out.Out.Last().Price), 1e-12)
		require.Equal(t, 1201, output.Length())
	}
	{
		point := synapse.Point{}
		history := makeHistory(t, &point, 120000000)
		wavelet := makeWavelet(t, &history.Out.Out, 0, 0, 0, 4, TrendFit)
		filter := &Filter{}
		filter.In.In = &wavelet.Out.Out
		require.NoError(t, filter.Init(&synapse.Init{}))
		whole := makeRestore(t, &filter.Out.Out, &history.Out.Out, TrendFit, true)
		late := makeRestore(t, &wavelet.Out.Out, &history.Out.Out, TrendFit, true)
		late.Conf.Lag, late.Conf.Detail = synapse.NewAutoPeriod(5000000), false
		price := func(microsecond uint64) float64 {
			seconds := float64(microsecond) / 1e6
			return 1.1 + 0.0002*seconds/60 + 0.0005*math.Sin(2*math.Pi*seconds/40+0.4) +
				0.0002*math.Sin(2*math.Pi*seconds/7+1.2)
		}
		worst := 0.0
		for index := range uint64(2000) {
			point = makePoint(index*100000, price(index*100000))
			require.NoError(t, history.Run())
			require.NoError(t, wavelet.Run())
			require.NoError(t, filter.Run())
			require.NoError(t, whole.Run())
			require.NoError(t, late.Run())
			require.InDelta(t, float64(point.Price), float64(whole.Out.Out.Last().Price), 1e-9)
			if last := late.Out.Out.Last(); index >= 1000 {
				microsecond := last.Time.Microsecond() - 1700000000000000
				require.Equal(t, index*100000-5000000, microsecond)
				worst = max(worst, math.Abs(float64(last.Price)-price(microsecond-100000)))
			}
		}
		require.Zero(t, whole.lag)
		require.Equal(t, [2]float64{1, 0}, [2]float64{whole.floor, whole.share})
		require.Equal(t, [2]float64{0, 1}, [2]float64{late.floor, late.share})
		require.Less(t, worst, 0.00004)
		require.Equal(t, float64(history.Out.Out.Get(0).Price), whole.held(&history.Out.Out, 0))
	}
	{
		restore := &Restore{cycles: 0.5, nodes: []restoreNode{{1, 1}, {2, 0}}}
		require.Equal(t, 0.0, restore.gain(3))
		require.Equal(t, 0.5, restore.gain(1.5))
		require.Equal(t, 1.0, restore.gain(0.5))
		require.InDelta(t, math.Pi, restore.delay(), 1e-9)
		waves, filtered := makeSpectrum(t, 4000000, 1, 1, 1), makeSpectrum(t, 4000000, 1, 1, 1)
		gains, err := synapse.NewArray[synapse.Double](1)
		require.NoError(t, err)
		gains.Push(0.25)
		filtered.SetInfo(synapse.ArrayInfo{Cycles: 4, Source: waves, Gains: &gains})
		source, err := synapse.NewArray[synapse.Point](8)
		require.NoError(t, err)
		restore = makeRestore(t, filtered, &source, TrendFit, true)
		source.Push(makePoint(0, 1))
		require.NoError(t, restore.Run())
		require.Equal(t, []float64{1, 1, 0.25}, []float64{restore.nodes[0].gain,
			restore.nodes[1].gain, restore.nodes[2].gain})
		require.InDelta(t, 1.5*math.Pi, restore.nodes[2].frequency, 1e-5)
		require.Equal(t, [2]float64{0, 1}, [2]float64{restore.floor, restore.share})
	}
	{
		waves := makeSpectrum(t, 0, 1, 2)
		source, err := synapse.NewArray[synapse.Point](8)
		require.NoError(t, err)
		waves.SetInfo(synapse.ArrayInfo{Cycles: 4})
		restore := makeRestore(t, waves, &source, TrendFit, true)
		require.NoError(t, restore.Run())
		source.Push(makePoint(0, 1))
		source.Push(makePoint(1000000, 1))
		require.NoError(t, restore.Run())
		require.Zero(t, restore.Out.Out.Length())
		require.Zero(t, restore.line.decay)
		require.ErrorContains(t, factorNormal([]float64{0}, 1), "matrix is not positive definite")
	}
}

func TestRestore_Stretch(t *testing.T) {
	point := synapse.Point{}
	history := makeHistory(t, &point, 60000000)
	wavelet := makeWavelet(t, &history.Out.Out, 0, 1000000, 600000000, 8, TrendFit)
	restore := makeRestore(t, &wavelet.Out.Out, &history.Out.Out, TrendAuto, true)
	restore.Conf.Delay = false
	capacity := restore.Out.Out.Capacity()
	for index := range uint64(2880) {
		point = makePoint(index*250000, sine(index*250000))
		require.NoError(t, history.Run())
		require.NoError(t, wavelet.Run())
		require.NoError(t, restore.Run())
	}
	output, now := &restore.Out.Out, history.Out.Out.Last().Time.Microsecond()
	require.Equal(t, uint64(600000000), restore.reach)
	require.Equal(t, now, output.Last().Time.Microsecond())
	require.Equal(t, now-restore.reach, output.Get(0).Time.Microsecond())
	require.Equal(t, 2401, output.Length())
	require.Equal(t, 4096, output.Capacity())
	require.Less(t, capacity, output.Capacity())
	require.Less(t, history.Out.Out.Length(), 300)
	restore.Free()
	require.Zero(t, restore.reach)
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
		_, err := Trend(4).MarshalText()
		require.ErrorContains(t, err, "invalid transform.Trend (4)")
		value := TrendFit
		require.ErrorContains(t, value.UnmarshalText([]byte("slope")),
			"unknown transform.Trend 'slope'")
		require.Equal(t, TrendFit, value)
	}
	{
		fourier, wavelet := &Fourier{}, &Wavelet{}
		require.NoError(t, synapse.ResetConf(fourier))
		require.NoError(t, synapse.ResetConf(wavelet))
		require.Equal(t, 64, fourier.Conf.Waves)
		require.True(t, fourier.Conf.PeriodMax.Auto())
		require.True(t, fourier.Conf.PeriodMin.Auto())
		require.True(t, wavelet.Conf.Waves.Auto())
		require.True(t, wavelet.Conf.PeriodMax.Auto())
		require.Equal(t, TrendEnds, fourier.Conf.Trend)
		require.Equal(t, synapse.Double(4), wavelet.Conf.Cycles)
		require.Equal(t, TrendFit, wavelet.Conf.Trend)
	}
}

func TestWavelet_Init(t *testing.T) {
	init := &synapse.Init{}
	var source synapse.Array[synapse.Point]
	{
		wavelet := makeWavelet(t, &source, 3, 1000000, 4000000, 4, TrendMean)
		require.Equal(t, 3, wavelet.Out.Out.Capacity())
		require.Equal(t, uint64(2000000), wavelet.bins.Get(1).period.Microsecond())
		require.NoError(t, wavelet.Run())
		require.Equal(t, 0, wavelet.Out.Out.Length())
		wavelet.Free()
		require.Equal(t, 0, wavelet.Out.Out.Capacity())
	}
	{
		var wavelet Wavelet
		testCheck(t, &wavelet, "'Cycles': value (0) is less than 0.5")
		wavelet.In.In, wavelet.Conf.Cycles = &source, 4
		require.ErrorContains(t, wavelet.Init(init), "auto PeriodMax needs the span of the input")
		spanned := synapse.Array[synapse.Point]{}
		spanned.SetInfo(synapse.ArrayInfo{Span: quote.NewPeriod(600000000), Size: 100})
		wavelet.In.In = &spanned
		require.NoError(t, wavelet.Init(init))
		require.Equal(t, 82, wavelet.bins.Length())
		require.Equal(t, uint64(1000000), wavelet.bins.Get(0).period.Microsecond())
		require.Equal(t, uint64(600000000), wavelet.bins.Get(81).period.Microsecond())
		require.Equal(t, synapse.ArrayInfo{Span: quote.NewPeriod(600000000), Size: 82, Cycles: 4,
			Trend: "mean"}, wavelet.Out.Out.Info())
		wavelet.Conf.Waves = 8
		require.NoError(t, wavelet.Init(init))
		require.Equal(t, 8, wavelet.bins.Length())
		wavelet.In.In, wavelet.Conf.Waves = &source, 0
		wavelet.Conf.PeriodMin = synapse.NewAutoPeriod(2)
		wavelet.Conf.PeriodMax = synapse.NewAutoPeriod(1)
		require.ErrorContains(t, wavelet.Init(init), "invalid periods")
		wavelet.Conf.PeriodMax = synapse.NewAutoPeriod(3)
		wavelet.Conf.Trend = TrendEnds
		testCheck(t, &wavelet, "'ends' is not one of 'mean,fit'")
		wavelet.Conf.Trend = TrendFit
		require.NoError(t, wavelet.Init(init))
		require.Equal(t, 7, wavelet.bins.Length())
	}
}

func TestWavelet_Run(t *testing.T) {
	{
		source, err := synapse.NewArray[synapse.Point](64)
		require.NoError(t, err)
		wavelet := makeWavelet(t, &source, 5, 250000, 4000000, 4, TrendMean)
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
		for index := range uint64(12) {
			source.Push(makePoint((1526+index)*10000, sine((1526+index)*10000)))
		}
		require.NoError(t, wavelet.Run())
		require.InDelta(t, 2*math.Pi*0.37-math.Pi/2, cmplx.Phase(wavelet.Out.Out.Get(2).Value), 0.05)
	}
	{
		source, err := synapse.NewArray[synapse.Point](64)
		require.NoError(t, err)
		mean := makeWavelet(t, &source, 5, 250000, 4000000, 4, TrendMean)
		fit := makeWavelet(t, &source, 5, 250000, 4000000, 4, TrendFit)
		line := makeWavelet(t, &source, 5, 250000, 4000000, 4, TrendFit)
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
		source, err := synapse.NewArray[synapse.Point](8)
		require.NoError(t, err)
		wavelet := makeWavelet(t, &source, 4, 100000, 1000000, 2, TrendFit)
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
		source, err := synapse.NewArray[synapse.Point](512)
		require.NoError(t, err)
		wavelet := makeWavelet(t, &source, 64, 100000, 5000000, 4, TrendFit)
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
	source, _ := synapse.NewArray[synapse.Point](4096)
	fourier := &Fourier{}
	fourier.Conf.Waves, fourier.Conf.Trend, fourier.In.In = 64, TrendFit, &source
	fourier.Conf.PeriodMin, fourier.Conf.PeriodMax = synapse.NewAutoPeriod(100000),
		synapse.NewAutoPeriod(5000000)
	fourier.Init(&synapse.Init{})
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

func BenchmarkFourier_Window(b *testing.B) {
	point := synapse.Point{}
	history := &series.History[synapse.Point]{}
	synapse.ResetConf(history)
	history.In.In = &point
	history.Init(&synapse.Init{})
	fourier := &Fourier{}
	synapse.ResetConf(fourier)
	fourier.In.In = &history.Out.Out
	fourier.Init(&synapse.Init{})
	microsecond := uint64(0)
	for range 4000 {
		microsecond += 300000
		point = makePoint(microsecond, sine(microsecond))
		history.Run()
		fourier.Run()
	}
	b.ResetTimer()
	for range b.N {
		microsecond += 300000
		point = makePoint(microsecond, sine(microsecond))
		history.Run()
		fourier.Run()
	}
}

func BenchmarkWavelet_Run(b *testing.B) {
	source, _ := synapse.NewArray[synapse.Point](64)
	wavelet := &Wavelet{}
	wavelet.Conf.Waves, wavelet.Conf.Cycles, wavelet.In.In = 64, 4, &source
	wavelet.Conf.Trend = TrendFit
	wavelet.Conf.PeriodMin, wavelet.Conf.PeriodMax = synapse.NewAutoPeriod(100000),
		synapse.NewAutoPeriod(5000000)
	wavelet.Init(&synapse.Init{})
	microsecond := uint64(0)
	for range b.N {
		microsecond += 1000 + microsecond%3*500
		source.Push(makePoint(microsecond, sine(microsecond)))
		wavelet.Run()
	}
}
