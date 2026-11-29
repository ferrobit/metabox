package minimax

import (
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/expert"
	"orion.io/tools/metabox/pkg/market/providers/mt5"
	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
	"orion.io/tools/metabox/pkg/market/providers/mt5/virtual"
	"orion.io/tools/metabox/pkg/robots/robot"
)

type testJournal struct {
	lines []string
}

type testLine struct {
	plot   robot.Plot
	times  []int64
	values []float64
}

type testSpectrum struct {
	plot   robot.Plot
	count  int
	time   int64
	levels []float64
	top    float64
	window float64
	picked float64
	span   int64
}

type testChart struct {
	lines   []*testLine
	spectra []*testSpectrum
}

const (
	TestSymbol = "EURUSD"
	TestStart  = 1704153600
	TestTicks  = 6000
)

var (
	_ robot.Journal  = &testJournal{}
	_ robot.Chart    = &testChart{}
	_ robot.Line     = &testLine{}
	_ robot.Spectrum = &testSpectrum{}
)

// NOTE: The section as [b0, b1, b2, a1, a2] of the chart filter.
func testCoefficients(target section) []float64 {
	if rates := target.rates; target.pair {
		return []float64{rates[2], 2 * rates[2], rates[2], 2 * (rates[2] - rates[0]),
			2*(rates[0]+rates[2]) - 1}
	} else {
		return []float64{rates[0], rates[0], 0, 2*rates[0] - 1, 0}
	}
}

func (self *testJournal) Record(level robot.Level, text string) {
	self.lines = append(self.lines, string(level)+": "+text)
}

func (self *testJournal) has(text string) bool {
	for _, line := range self.lines {
		if strings.Contains(line, text) {
			return true
		}
	}
	return false
}

func (self *testChart) Line(plot robot.Plot) robot.Line {
	self.lines = append(self.lines, &testLine{plot: plot})
	return self.lines[len(self.lines)-1]
}

func (self *testChart) Spectrum(plot robot.Plot) robot.Spectrum {
	self.spectra = append(self.spectra, &testSpectrum{plot: plot})
	return self.spectra[len(self.spectra)-1]
}

func (self *testSpectrum) Set(time int64, levels []float64, top, window, picked float64,
	span int64) {
	self.count++
	self.time, self.top, self.window, self.picked, self.span = time, top, window, picked, span
	self.levels = append(self.levels[:0], levels...)
}

func (self *testLine) Add(time int64, value float64) {
	self.times, self.values = append(self.times, time), append(self.values, value)
}

func testSeries(count int) []float64 {
	result := make([]float64, count)
	for index := range result {
		value := float64(index)
		result[index] = 1.1 + 0.004*math.Sin(value/40) + 0.001*math.Sin(value/7) +
			0.0003*math.Sin(value*1.3)
	}
	return result
}

func testInputs(changes map[string]float64) map[string]float64 {
	result := map[string]float64{}
	for _, input := range Program.Inputs {
		result[input.Key] = input.Value
	}
	for key, value := range changes {
		result[key] = value
	}
	return result
}

func makeServer(t *testing.T, spec virtual.Symbol) *virtual.Virtual {
	result, err := virtual.New(virtual.Config{Balance: 1000, Leverage: 500})
	require.NoError(t, err)
	require.NoError(t, result.AddSymbol(spec))
	return result
}

func makeRobot(t *testing.T, server *virtual.Virtual, journal robot.Journal,
	changes map[string]float64) mt5.Handler {
	result, err := New(robot.Settings{Symbol: TestSymbol, Timeframe: 5, Magic: 7,
		Inputs: testInputs(changes), Journal: journal})
	require.NoError(t, err)
	result.(expert.Binder).Bind(server)
	return result
}

func play(t *testing.T, server *virtual.Virtual, handler mt5.Handler, prices []float64) {
	for index, bid := range prices {
		require.NoError(t, server.Tick(TestSymbol, &types.MqlTick{
			Time: types.Datetime(TestStart + index), Bid: types.Double(bid),
			Ask: types.Double(bid + 0.00008)}))
		handler.OnTick()
		server.Dispatch()
	}
}

func dealComments(t *testing.T, server *virtual.Virtual) []string {
	var result []string
	require.True(t, server.HistorySelect(0, TestStart+TestTicks*10))
	for index := range server.HistoryDealsTotal() {
		ticket := server.HistoryDealGetTicket(index)
		if kind := types.EnumDealType(server.HistoryDealGetInteger(ticket, types.DealType)); kind ==
			types.DealTypeBuy || kind == types.DealTypeSell {
			require.Equal(t, types.Long(7), server.HistoryDealGetInteger(ticket, types.DealMagic))
			result = append(result, server.HistoryDealGetString(ticket, types.DealComment))
		}
	}
	return result
}

func TestFamilyName_Values(t *testing.T) {
	require.Equal(t, "Bessel", FamilyName(FamilyBessel))
	require.Equal(t, "Butterworth", FamilyName(FamilyButterworth))
	require.Equal(t, "Chebyshev", FamilyName(FamilyChebyshev))
	require.Equal(t, "unknown", FamilyName(-1))
	require.Equal(t, "unknown", FamilyName(3))
}

func TestFilter_Design(t *testing.T) {
	{
		var filter Filter
		require.True(t, filter.Design(FamilyBessel, 2, 37.5))
		require.Equal(t, 1, filter.count)
		require.InDeltaSlice(t, []float64{0.00953624684637681, 0.01907249369275362,
			0.00953624684637681, -1.6525848663542604, 0.6907298537397677},
			testCoefficients(filter.sections[0]), 1e-12)
	}
	{
		var filter Filter
		require.True(t, filter.Design(FamilyButterworth, 8, 37.5))
		require.Equal(t, 4, filter.count)
		require.InDeltaSlice(t, []float64{0.006017700330027531, 0.012035400660055063,
			0.006017700330027531, -1.6947855996356747, 0.7188564009557848},
			testCoefficients(filter.sections[3]), 1e-12)
	}
	{
		var filter Filter
		require.True(t, filter.Design(FamilyChebyshev, 5, 37.5))
		require.Equal(t, 3, filter.count)
		require.InDeltaSlice(t, []float64{0.027920782152947347, 0.027920782152947347, 0,
			-0.9441584356941054, 0}, testCoefficients(filter.sections[2]), 1e-12)
		require.Equal(t, 37.5, filter.Period())
	}
	{
		var filter Filter
		require.False(t, filter.Design(FamilyBessel, 0, 20))
		require.False(t, filter.Design(FamilyBessel, MaxOrder+1, 20))
		require.False(t, filter.Design(-1, 2, 20))
		require.False(t, filter.Design(FamilyChebyshev+1, 2, 20))
		require.False(t, filter.Design(FamilyBessel, 2, 2))
		require.False(t, filter.Design(FamilyBessel, 2, math.NaN()))
		require.False(t, filter.Ready())
	}
}

func TestFilter_Tune(t *testing.T) {
	{
		var filter Filter
		require.False(t, filter.Tune(40))
		require.True(t, filter.Design(FamilyButterworth, 5, 50))
		require.False(t, filter.Tune(2))
		require.False(t, filter.Tune(math.NaN()))
		require.Equal(t, 50.0, filter.Period())
		require.True(t, filter.Tune(37.5))
		require.Equal(t, 37.5, filter.Period())
		var designed Filter
		require.True(t, designed.Design(FamilyButterworth, 5, 37.5))
		require.Equal(t, designed.sections, filter.sections)
	}
	for _, family := range []Family{FamilyBessel, FamilyButterworth, FamilyChebyshev} {
		for _, order := range []int{1, 2, 5, 8} {
			var filter Filter
			require.True(t, filter.Design(family, order, 200))
			filter.Reset(1.25)
			for _, period := range []float64{20, 500, 3, 64} {
				require.True(t, filter.Tune(period))
				require.InDelta(t, 1.25, filter.Step(1.25), 1e-12)
			}
			filter.Reset(0)
			previous, worst := 0.0, 0.0
			for index := range 400 {
				if index == 200 {
					require.True(t, filter.Tune(25))
				}
				output := filter.Step(float64(index) * 0.001)
				previous, worst = output, max(worst, math.Abs(output-previous))
			}
			require.Less(t, worst, 0.004)
		}
	}
}

func TestFilter_Response(t *testing.T) {
	for _, family := range []Family{FamilyBessel, FamilyButterworth, FamilyChebyshev} {
		for _, order := range []int{1, 2, 3, 8} {
			var filter Filter
			require.True(t, filter.Design(family, order, 50))
			filter.Reset(1.25)
			for range 10 {
				require.InDelta(t, 1.25, filter.Step(1.25), 1e-12)
			}
			filter.Reset(0)
			peak := 0.0
			for index := range 5000 {
				output := filter.Step(math.Sin(2 * math.Pi * float64(index) / 50))
				if index > 4000 {
					peak = max(peak, math.Abs(output))
				}
			}
			if family == FamilyChebyshev {
				require.InDelta(t, math.Sqrt2/2, peak, 0.05)
			} else {
				require.InDelta(t, math.Sqrt2/2, peak, 0.02)
			}
		}
	}
}

func TestNew_Errors(t *testing.T) {
	for _, changes := range []map[string]float64{{"window": 16}, {"window": MaxWindow + 1},
		{"harmonics": 1}, {"harmonics": 300}, {"family": 3}, {"family": 0.5}, {"order": 0},
		{"order": 9}, {"refit": 0}, {"lots": 0}, {"stop": -1}, {"ticks": -1}, {"ticks": 0.5},
		{"ticks": MaxTicks + 1}, {"period": 2}, {"period": -8}, {"period": MaxWindow + 1}} {
		_, err := New(robot.Settings{Symbol: TestSymbol, Inputs: testInputs(changes)})
		require.Error(t, err)
	}
	handler, err := New(robot.Settings{Symbol: TestSymbol, Inputs: testInputs(nil)})
	require.NoError(t, err)
	require.Equal(t, int64(1), handler.(*minimax).timeframe)
	require.Equal(t, robot.NilJournal{}, handler.(*minimax).journal)
}

func TestMinimax_Init(t *testing.T) {
	{
		journal := &testJournal{}
		server := makeServer(t, virtual.DefaultSymbol("GBPUSD"))
		handler := makeRobot(t, server, journal, nil)
		require.Equal(t, types.Int(types.InitFailed), handler.OnInit())
		require.True(t, journal.has("error: symbol EURUSD is not available"))
		handler.OnTick()
		require.Zero(t, server.PositionsTotal())
	}
	{
		journal := &testJournal{}
		spec := virtual.DefaultSymbol(TestSymbol)
		spec.VolumeMin, spec.VolumeStep, spec.FillingMode = 0.5, 0.5, types.SymbolFillingIoc
		handler := makeRobot(t, makeServer(t, spec), journal, map[string]float64{"lots": 0.2})
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		require.True(t, journal.has("info: started on EURUSD: window 512 samples (every tick), "+
			"64 waves, filter Bessel order 2, volume 0.50"))
		require.Equal(t, types.OrderFillingIoc, handler.(*minimax).filling)
		handler.OnDeinit(1)
		require.True(t, journal.has("info: stopped (reason 1)"))
	}
	{
		spec := virtual.DefaultSymbol(TestSymbol)
		spec.FillingMode = 0
		handler := makeRobot(t, makeServer(t, spec), &testJournal{}, nil)
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		require.Equal(t, types.OrderFillingReturn, handler.(*minimax).filling)
	}
}

func TestMinimax_Plots(t *testing.T) {
	chart := &testChart{}
	server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
	handler, err := New(robot.Settings{Symbol: TestSymbol, Timeframe: 5, Magic: 7,
		Inputs: testInputs(map[string]float64{"window": 64, "harmonics": 16, "refit": 4}),
		Chart:  chart})
	require.NoError(t, err)
	handler.(expert.Binder).Bind(server)
	require.Len(t, chart.lines, 1)
	require.Len(t, chart.spectra, 1)
	require.Equal(t, robot.Plot{Key: "line", Title: "Filtered price", Format: robot.FormatPrice},
		chart.lines[0].plot)
	require.Equal(t, robot.Plot{Key: "spectrum", Title: "Amplitude", Pane: "Fourier spectrum",
		Unit: "ticks"}, chart.spectra[0].plot)
	require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
	prices := testSeries(1000)
	for index, bid := range prices {
		require.NoError(t, server.Tick(TestSymbol, &types.MqlTick{
			Time: types.Datetime(TestStart + index), TimeMsc: types.Long(TestStart+index) * 1000,
			Bid: types.Double(bid), Ask: types.Double(bid + 0.00008)}))
		handler.OnTick()
		server.Dispatch()
	}
	line, shown, target := chart.lines[0], chart.spectra[0], handler.(*minimax)
	require.Len(t, line.values, len(prices)-63)
	require.Equal(t, int64(TestStart+63)*1000, line.times[0])
	require.Equal(t, int64(TestStart+len(prices)-1)*1000, line.times[len(line.times)-1])
	require.Equal(t, target.line, line.values[len(line.values)-1])
	for index, value := range line.values {
		require.InDelta(t, prices[index+63], value, 0.004)
	}
	require.Equal(t, 1+(len(prices)-64)/4, shown.count)
	require.Equal(t, target.spectrum.Level, shown.levels)
	require.Len(t, shown.levels, 64)
	require.Equal(t, 16.0, shown.top)
	require.Equal(t, 63.0, shown.window)
	require.Equal(t, int64(63000), shown.span)
	require.Equal(t, target.filter.Period(), shown.picked)
	require.Greater(t, shown.picked, 2.0)
	require.LessOrEqual(t, shown.picked, shown.window)
	require.Equal(t, int64(TestStart+len(prices)-1)*1000, shown.time)
	{
		require.Equal(t, "bars", unit(0))
		require.Equal(t, "ticks", unit(1))
		require.Equal(t, "samples", unit(5))
		chart := &testChart{}
		flat, err := New(robot.Settings{Symbol: TestSymbol, Timeframe: 5, Magic: 7,
			Inputs: testInputs(map[string]float64{"window": 64, "harmonics": 16, "refit": 4}),
			Chart:  chart})
		require.NoError(t, err)
		for range 70 {
			flat.(*minimax).add(1.1)
		}
		require.Equal(t, 7, chart.spectra[0].count)
		require.Zero(t, chart.spectra[0].picked)
		require.Empty(t, chart.lines[0].values)
	}
}

func TestMinimax_Glide(t *testing.T) {
	changes := map[string]float64{"window": 64, "harmonics": 16, "refit": 4}
	{
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		handler := makeRobot(t, server, &testJournal{}, changes).(*minimax)
		require.True(t, handler.filter.Design(FamilyBessel, 1, 3))
		for index := range handler.window {
			handler.window[index] = float64(index)
		}
		handler.start()
		require.Equal(t, 1, handler.slope)
		require.InDelta(t, 63, handler.line, 1)
		handler.window[63] = 50
		handler.start()
		require.Equal(t, -1, handler.slope)
		handler.target = 3
		handler.glide()
		require.Equal(t, 3.0, handler.filter.Period())
		handler.target = 30
		handler.glide()
		require.InDelta(t, 3*(1+PeriodGlide), handler.filter.Period(), 1e-12)
		handler.target = 2.5
		handler.glide()
		handler.glide()
		require.InDelta(t, 3/(1+PeriodGlide), handler.filter.Period(), 1e-12)
		for range 20 {
			handler.glide()
		}
		require.Equal(t, 2.5, handler.filter.Period())
	}
	{
		journal := &testJournal{}
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		handler := makeRobot(t, server, journal, changes).(*minimax)
		var reference Filter
		moved, signals, wanted := 0, 0, 0.0
		for _, value := range testSeries(TestTicks) {
			period, slope, ready := handler.filter.Period(), handler.slope, handler.filter.Ready()
			signal := handler.add(value)
			if !handler.filter.Ready() {
				require.Zero(t, signal)
				continue
			} else if !ready {
				reference = handler.filter
				require.Zero(t, signal)
				require.Equal(t, handler.target, handler.filter.Period())
				wanted = handler.target
				continue
			}
			if current := handler.filter.Period(); current != period {
				moved++
				require.LessOrEqual(t, max(current/period, period/current), 1+PeriodGlide+1e-12)
				require.Less(t, math.Abs(current-wanted), math.Abs(period-wanted))
				require.True(t, reference.Tune(current))
			}
			require.Equal(t, handler.line, reference.Step(value))
			require.Equal(t, slope != 0 && handler.slope != slope, signal != 0)
			if signal != 0 {
				signals++
				require.Equal(t, handler.slope, signal)
			}
			if handler.target != wanted {
				require.Greater(t, math.Abs(handler.target-wanted), wanted*PeriodChange)
				wanted = handler.target
			}
		}
		lines := 0
		for _, line := range journal.lines {
			if strings.Contains(line, "goes to the period of") {
				lines++
			}
		}
		require.Equal(t, []int{7, 80, 429}, []int{lines, moved, signals})
	}
	{
		journal := &testJournal{}
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		handler := makeRobot(t, server, journal, map[string]float64{"window": 64, "harmonics": 16,
			"refit": 4, "period": 20}).(*minimax)
		signals := 0
		for _, value := range testSeries(TestTicks) {
			if handler.add(value) != 0 {
				signals++
			}
			require.True(t, !handler.filter.Ready() || handler.filter.Period() == 20)
		}
		require.Equal(t, 20.0, handler.target)
		require.True(t, journal.has("Bessel filter of order 2 at the period of 20.0 samples, "+
			"given by hand"))
		require.False(t, journal.has("first dip"))
		require.Equal(t, 387, signals)
	}
}

func TestMinimax_Rejection(t *testing.T) {
	journal := &testJournal{}
	server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
	handler := makeRobot(t, server, journal, map[string]float64{"window": 64, "harmonics": 16,
		"refit": 4, "lots": 20})
	require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
	play(t, server, handler, testSeries(TestTicks))
	require.Zero(t, server.PositionsTotal())
	require.True(t, journal.has("error: order rejected:"))
}

func TestMinimax_Sampling(t *testing.T) {
	for _, item := range [][2]float64{{1, 64}, {3, 50}, {0, 29}} {
		journal := &testJournal{}
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		handler := makeRobot(t, server, journal, map[string]float64{"window": 64, "harmonics": 16,
			"ticks": item[0]})
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		play(t, server, handler, testSeries(150))
		require.Equal(t, int(item[1]), handler.(*minimax).filled)
	}
	{
		journal := &testJournal{}
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		handler := makeRobot(t, server, journal, map[string]float64{"ticks": 0})
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		require.True(t, journal.has("window 512 samples (closes of bars of 5 s)"))
		handler = makeRobot(t, server, journal, map[string]float64{"ticks": 3})
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		require.True(t, journal.has("window 512 samples (every 3 ticks)"))
	}
}

func TestMinimax_Silent(t *testing.T) {
	journal := &testJournal{}
	server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
	handler := makeRobot(t, server, journal, map[string]float64{"window": 64, "harmonics": 16})
	require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
	prices := make([]float64, 2000)
	for index := range prices {
		prices[index] = 1.1
	}
	play(t, server, handler, prices)
	require.True(t, journal.has("warning: the spectrum has no dip: no filter, no trades"))
	require.Zero(t, server.PositionsTotal())
}

func TestMinimax_Trading(t *testing.T) {
	for _, ticks := range []float64{1, 0} {
		journal := &testJournal{}
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		handler := makeRobot(t, server, journal, map[string]float64{"window": 64, "harmonics": 16,
			"refit": 4, "stop": 40, "ticks": ticks})
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		play(t, server, handler, testSeries(TestTicks))
		require.True(t, journal.has("info: first dip at "))
		require.True(t, journal.has("info: buy 1.00 EURUSD at"))
		require.True(t, journal.has("info: sell 1.00 EURUSD at"))
		require.True(t, journal.has("by the turn of the filtered price"))
		require.False(t, journal.has("error:"))
		require.LessOrEqual(t, server.PositionsTotal(), types.Int(1))
		comments := dealComments(t, server)
		require.Greater(t, len(comments), 10)
		stops := 0
		for _, comment := range comments {
			if strings.HasPrefix(comment, "[sl") {
				stops++
			}
		}
		require.NotZero(t, stops)
		require.NotEqual(t, types.Double(1000), server.AccountInfoDouble(types.AccountBalance))
	}
}

func TestSpectrum_Compute(t *testing.T) {
	{
		spectrum := MakeSpectrum(512)
		require.True(t, spectrum.Compute(testSeries(512), 64))
		require.Len(t, spectrum.Amplitude, 512)
		require.Equal(t, 64, spectrum.Top)
		require.Equal(t, 511, spectrum.Length)
		for index, expected := range map[int]float64{0: 0.0019387099216747591,
			10: 0.0021798178642247028, 100: 0.0038874342074075264, 300: 0.000989825516815836,
			511: 9.862461268670207e-10} {
			require.InDelta(t, expected, spectrum.Amplitude[index], 1e-14)
		}
		_, _, found := spectrum.FirstDip(0)
		require.False(t, found)
		spectrum.Average(0.25)
		require.Len(t, spectrum.Level, 512)
		period, point, found := spectrum.FirstDip(0)
		require.True(t, found)
		require.Greater(t, point, 0)
		require.InDelta(t, 511/spectrum.Frequency(point), period, 1e-9)
	}
	{
		spectrum := MakeSpectrum(5000)
		require.True(t, spectrum.Compute(testSeries(5000), 600))
		require.Len(t, spectrum.Amplitude, SpectrumPoints)
		require.Len(t, spectrum.residual, SpectrumSamples)
	}
	{
		spectrum := MakeSpectrum(64)
		require.False(t, spectrum.Compute(testSeries(7), 64))
		require.False(t, spectrum.Compute(testSeries(64), 1))
		_, _, found := spectrum.FirstDip(0)
		require.False(t, found)
	}
	{
		spectrum := MakeSpectrum(64)
		values := make([]float64, 64)
		for index := range values {
			values[index] = float64(index)
		}
		require.True(t, spectrum.Compute(values, 16))
		spectrum.Average(1)
		_, _, found := spectrum.FirstDip(0)
		require.False(t, found)
	}
}

func TestSpectrum_Dip(t *testing.T) {
	spectrum := Spectrum{Top: 16, Length: 80}
	{
		spectrum.Level = []float64{10, 9, 9.5, 12, 5, 4, 8, 3, 9}
		spectrum.Amplitude = spectrum.Level
		period, point, found := spectrum.FirstDip(0)
		require.True(t, found)
		require.Equal(t, 1, point)
		require.InDelta(t, 80/math.Pow(16, 1.0/8), period, 1e-9)
		_, point, found = spectrum.FirstDip(3)
		require.True(t, found)
		require.Equal(t, 5, point)
		_, point, found = spectrum.FirstDip(9)
		require.True(t, found)
		require.Equal(t, 7, point)
		_, _, found = spectrum.FirstDip(20)
		require.False(t, found)
	}
	{
		spectrum.Level = []float64{1, 2, 3, 3, 4}
		_, _, found := spectrum.FirstDip(0)
		require.False(t, found)
		spectrum.Level = []float64{5, 4, 3, 2, 1}
		_, _, found = spectrum.FirstDip(0)
		require.False(t, found)
		spectrum.Level = []float64{2, 1}
		_, _, found = spectrum.FirstDip(0)
		require.False(t, found)
	}
	{
		spectrum.Amplitude, spectrum.Level, spectrum.power = []float64{3, 4, 0, 0}, nil, nil
		spectrum.Level, spectrum.power = make([]float64, 0, 4), make([]float64, 0, 4)
		spectrum.Average(0.5)
		require.InDeltaSlice(t, []float64{1.2, 1.6, 0, 0}, spectrum.Level, 1e-12)
		spectrum.Amplitude = []float64{0, 0, 10, 0}
		spectrum.Average(0.5)
		require.InDeltaSlice(t, []float64{math.Sqrt(0.72), math.Sqrt(1.28), math.Sqrt(2), 0},
			spectrum.Level, 1e-12)
		spectrum.Amplitude = []float64{0, 0, 0, 0}
		spectrum.Average(1)
		require.Equal(t, []float64{0, 0, 0, 0}, spectrum.Level)
	}
}
