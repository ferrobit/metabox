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

type testCurve struct {
	plot   robot.Plot
	count  int
	time   int64
	span   int64
	values []float64
}

type testArea struct {
	plot   robot.Plot
	times  []int64
	starts []int64
}

type testStatus struct {
	texts []string
}

type testChart struct {
	lines   []*testLine
	spectra []*testSpectrum
	curves  []*testCurve
	windows []*testCurve
	areas   []*testArea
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
	_ robot.Curve    = &testCurve{}
	_ robot.Area     = &testArea{}
	_ robot.Status   = &testStatus{}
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

func (self *testChart) Curve(plot robot.Plot) robot.Curve {
	created := &testCurve{plot: plot}
	if plot.Pane != "" {
		self.windows = append(self.windows, created)
	} else {
		self.curves = append(self.curves, created)
	}
	return created
}

func (self *testChart) Area(plot robot.Plot) robot.Area {
	self.areas = append(self.areas, &testArea{plot: plot})
	return self.areas[len(self.areas)-1]
}

func (self *testArea) Set(time int64, start int64) {
	self.times, self.starts = append(self.times, time), append(self.starts, start)
}

func (self *testStatus) Wait(text string) {
	self.texts = append(self.texts, text)
}

func (self *testCurve) Draw(time int64, span int64, values []float64) {
	self.count++
	self.time, self.span, self.values = time, span, append(self.values[:0], values...)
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
	result["clock"], result["restore"], result["history"], result["window"] = 0, 0, 0, 0
	result["band"], result["stops"], result["takes"] = 0, StopFixed, TakeNone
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

func playFrom(t *testing.T, server *virtual.Virtual, tape *virtual.Tape, handler mt5.Handler,
	prices []float64, first int) {
	for index, bid := range prices {
		var tick types.MqlTick
		require.NoError(t, server.Tick(TestSymbol, &types.MqlTick{
			Time: types.Datetime(TestStart + first + index), Bid: types.Double(bid),
			Ask: types.Double(bid + 0.00008)}))
		require.True(t, server.SymbolInfoTick(TestSymbol, &tick))
		require.NoError(t, tape.Add(TestSymbol, &tick))
		if handler != nil {
			handler.OnTick()
		}
		server.Dispatch()
	}
}

func playAt(t *testing.T, server *virtual.Virtual, handler mt5.Handler, stamp int64,
	bid float64) {
	require.NoError(t, server.Tick(TestSymbol, &types.MqlTick{Time: types.Datetime(stamp / 1000),
		TimeMsc: types.Long(stamp), Bid: types.Double(bid), Ask: types.Double(bid + 0.00008)}))
	handler.OnTick()
	server.Dispatch()
}

func playSince(t *testing.T, server *virtual.Virtual, handler mt5.Handler, prices []float64,
	first int) {
	for index, bid := range prices {
		playAt(t, server, handler, int64(TestStart+first+index)*1000, bid)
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

func heldSide(server *virtual.Virtual) int {
	if server.PositionsTotal() == 0 || server.PositionGetTicket(0) == 0 {
		return 0
	} else if types.EnumPositionType(server.PositionGetInteger(types.PositionType)) ==
		types.PositionTypeBuy {
		return 1
	}
	return -1
}

func trackStops(t *testing.T, server *virtual.Virtual, handler mt5.Handler,
	prices []float64) (int, int, int) {
	ticket, stop := types.Ulong(0), types.Double(0)
	forward, backward, guarded := 0, 0, 0
	for index, bid := range prices {
		playAt(t, server, handler, int64(TestStart+index)*1000, bid)
		side := types.Double(heldSide(server))
		if side == 0 {
			ticket = 0
			continue
		}
		current, level := server.PositionGetTicket(0), server.PositionGetDouble(types.PositionSl)
		if level != 0 {
			guarded++
		}
		if current == ticket && (stop == 0 && level != 0 || stop != 0 && (level-stop)*side > 0) {
			forward++
		} else if current == ticket && level != stop {
			backward++
		}
		ticket, stop = current, level
	}
	return forward, backward, guarded
}

func TestFamilyName_Values(t *testing.T) {
	require.Equal(t, "Bessel", FamilyName(FamilyBessel))
	require.Equal(t, "Butterworth", FamilyName(FamilyButterworth))
	require.Equal(t, "Chebyshev", FamilyName(FamilyChebyshev))
	require.Equal(t, "None", FamilyName(FamilyNone))
	require.Equal(t, "unknown", FamilyName(-1))
	require.Equal(t, "unknown", FamilyName(4))
}

func TestFilter_Advance(t *testing.T) {
	var filter, reference Filter
	require.True(t, filter.Design(FamilyBessel, 2, 40))
	require.True(t, reference.Design(FamilyBessel, 2, 40))
	filter.Reset(1)
	reference.Reset(1)
	{
		require.Equal(t, 1.0, filter.Advance(2, 0))
		require.Equal(t, 1.0, filter.Advance(2, -3))
		require.Equal(t, 1.0, filter.Advance(2, math.NaN()))
	}
	{
		for range 30 {
			require.Equal(t, reference.Step(2), filter.Advance(2, 1))
		}
		require.Greater(t, filter.Advance(2, 1), 1.5)
	}
	{
		filter.Reset(1)
		reference.Reset(1)
		for range 12 {
			reference.Step(2)
		}
		require.InDelta(t, reference.Step(2), filter.Advance(2, 13), 5e-3)
		require.Equal(t, 13.0/11, filter.stride)
		require.Equal(t, 1.0, reference.stride)
	}
	{
		filter.Reset(1)
		reference.Reset(1)
		for range 40 {
			filter.Advance(2, 0.25)
			filter.Advance(2, 0)
		}
		for range 20 {
			reference.Advance(2, 0.5)
		}
		require.InDelta(t, reference.Advance(2, 0), filter.Advance(2, 0), 1e-2)
		require.InDelta(t, 1.63, filter.Advance(2, 0), 0.01)
	}
	{
		filter.Reset(1)
		require.InDelta(t, 2, filter.Advance(2, 1e9), 1e-9)
		require.Equal(t, 40/AdvanceShare, filter.stride)
		require.Equal(t, filter.output, filter.Advance(3, 0))
		require.True(t, filter.Tune(80))
		require.Equal(t, 1.0, filter.stride)
		require.InDelta(t, 2, filter.Step(2), 1e-9)
	}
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
	for _, changes := range []map[string]float64{{"samples": 16}, {"samples": MaxWindow + 1},
		{"harmonics": 1}, {"harmonics": 2049}, {"samples": 64.5}, {"window": -1},
		{"window": MaxSpan + 1}, {"least": 0}, {"least": 101}, {"ticks": 0, "window": 20},
		{"family": 4}, {"family": -1}, {"family": 0.5}, {"order": 0}, {"order": 9}, {"refit": 0},
		{"lots": 0},
		{"stop": -1}, {"ticks": -1}, {"ticks": 0.5},
		{"history": -1}, {"history": 1.5}, {"history": MaxHistory + 1},
		{"ticks": MaxTicks + 1}, {"period": 2}, {"period": -8}, {"period": MaxPeriod + 1},
		{"clock": 2}, {"clock": 0.5}, {"method": 2}, {"method": 0.5}, {"method": -1},
		{"cycles": 0.25}, {"cycles": MaxCycles + 1}, {"memory": -1}, {"memory": MaxMemory + 1},
		{"depth": -1}, {"depth": MaxDepth + 1}, {"change": -1}, {"change": 101}, {"glide": -1},
		{"glide": 101}, {"restore": 2}, {"band": -1}, {"band": MaxBand + 1}, {"entry": 2},
		{"entry": 0.5}, {"entry": -1}, {"stops": 3}, {"stops": 0.5}, {"stops": -1}, {"guard": -1},
		{"guard": MaxBand + 1}, {"take": -1}, {"take": MaxBand + 1}, {"back": -1},
		{"back": MaxBand + 1}, {"takes": 3}, {"takes": 0.5}, {"takes": -1}, {"again": 3},
		{"again": 0.5}, {"again": -1}} {
		_, err := New(robot.Settings{Symbol: TestSymbol, Inputs: testInputs(changes)})
		require.Error(t, err)
	}
	handler, err := New(robot.Settings{Symbol: TestSymbol, Inputs: testInputs(nil)})
	require.NoError(t, err)
	require.Equal(t, int64(1), handler.(*minimax).timeframe)
	require.Equal(t, robot.NilJournal{}, handler.(*minimax).journal)
}

func TestMinimax_Band(t *testing.T) {
	series := testSeries(TestTicks)
	inputs := map[string]float64{"window": 63, "samples": 64, "harmonics": 16, "refit": 4,
		"stops": StopNone, "band": 1.2, "lots": 0.01}
	{
		chart, status, journal := &testChart{}, &testStatus{}, &testJournal{}
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		handler, err := New(robot.Settings{Symbol: TestSymbol, Timeframe: 5, Magic: 7,
			Inputs: testInputs(inputs), Chart: chart, Status: status, Journal: journal})
		require.NoError(t, err)
		handler.(expert.Binder).Bind(server)
		require.Empty(t, chart.curves)
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		playSince(t, server, handler, series[:1000], 0)
		target, line := handler.(*minimax), chart.lines[0]
		upper, lower := chart.lines[1], chart.lines[2]
		require.Equal(t, WaitWindow, status.texts[0])
		require.Equal(t, WaitBand, status.texts[1])
		require.Equal(t, "", status.texts[len(status.texts)-1])
		require.Equal(t, robot.Plot{Key: "upper", Title: "Upper level",
			Format: robot.FormatPrice, Fill: "lower"}, upper.plot)
		require.Equal(t, robot.Plot{Key: "lower", Title: "Lower level",
			Format: robot.FormatPrice}, lower.plot)
		require.Len(t, line.values, 1000-63)
		require.Equal(t, line.times, upper.times)
		require.Equal(t, line.times, lower.times)
		for index, value := range line.values {
			require.Greater(t, upper.values[index], value)
			require.Less(t, lower.values[index], value)
		}
		require.InDelta(t, target.line+target.rise*1.2, upper.values[1000-64], 1e-12)
		require.InDelta(t, target.line-target.fall*1.2, lower.values[1000-64], 1e-12)
		require.Len(t, chart.areas[0].times, 1000)
		require.True(t, journal.has("by the price over the noise band ("))
		require.True(t, journal.has("by the price under the noise band ("))
		require.False(t, journal.has("by the turn of"))
		require.False(t, journal.has("error:"))
		require.Equal(t, target.side, heldSide(server))
		comments := dealComments(t, server)
		require.Greater(t, len(comments), 4)
		for index := 2; index < len(comments); index += 2 {
			require.Equal(t, CommentPrefix+" turn", comments[index-1])
			require.NotEqual(t, comments[index-2], comments[index])
		}
		stamp := int64(TestStart+1000) * 1000
		high := target.line + target.above + 0.01
		playAt(t, server, handler, stamp, high)
		require.Equal(t, 1, heldSide(server))
		count := len(dealComments(t, server))
		playAt(t, server, handler, stamp+1000, high)
		playAt(t, server, handler, stamp+2000, high+0.001)
		require.Equal(t, 1, heldSide(server))
		require.Len(t, dealComments(t, server), count)
		playAt(t, server, handler, stamp+3000, target.line-target.below-0.01)
		require.Equal(t, -1, heldSide(server))
		require.Len(t, dealComments(t, server), count+2)
	}
	{
		inputs["entry"] = EntryReturn
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		handler := makeRobot(t, server, nil, inputs)
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		playSince(t, server, handler, series[:1000], 0)
		target, stamp := handler.(*minimax), int64(TestStart+1000)*1000
		require.Equal(t, -target.side, heldSide(server))
		playAt(t, server, handler, stamp, target.line+target.above+0.01)
		require.Equal(t, -1, heldSide(server))
		playAt(t, server, handler, stamp+1000, target.line-target.below-0.01)
		require.Equal(t, 1, heldSide(server))
		inputs["entry"] = EntryBreakout
	}
	{
		inputs["band"] = MaxBand
		status := &testStatus{}
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		handler, err := New(robot.Settings{Symbol: TestSymbol, Timeframe: 5, Magic: 7,
			Inputs: testInputs(inputs), Status: status})
		require.NoError(t, err)
		handler.(expert.Binder).Bind(server)
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		playSince(t, server, handler, series[:1000], 0)
		require.Equal(t, []string{WaitWindow, WaitBand}, status.texts)
		require.Empty(t, dealComments(t, server))
		inputs["band"] = 1.2
	}
	for _, changes := range []map[string]float64{{"clock": 1}, {"method": MethodWavelets},
		{"restore": 1}} {
		chart := &testChart{}
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		for key, value := range changes {
			inputs[key] = value
		}
		handler, err := New(robot.Settings{Symbol: TestSymbol, Timeframe: 5, Magic: 7,
			Inputs: testInputs(inputs), Chart: chart})
		require.NoError(t, err)
		target := handler.(*minimax)
		handler.(expert.Binder).Bind(server)
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		playSince(t, server, handler, series[:1000], 0)
		require.True(t, target.gated)
		require.Greater(t, target.above, 0.0)
		require.Greater(t, target.below, 0.0)
		require.NotEmpty(t, dealComments(t, server))
		for key := range changes {
			inputs[key] = 0
		}
	}
	{
		inputs["family"] = float64(FamilyNone)
		chart, journal := &testChart{}, &testJournal{}
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		handler, err := New(robot.Settings{Symbol: TestSymbol, Timeframe: 5, Magic: 7,
			Inputs: testInputs(inputs), Chart: chart, Journal: journal})
		require.NoError(t, err)
		handler.(expert.Binder).Bind(server)
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		playSince(t, server, handler, series[:300], 0)
		require.Zero(t, handler.(*minimax).band)
		require.False(t, handler.(*minimax).gated)
		require.True(t, journal.has("by the turn of the price"))
		require.Len(t, chart.lines, 1)
	}
}

func TestMinimax_History(t *testing.T) {
	series := testSeries(TestTicks)
	inputs := map[string]float64{"samples": 64, "harmonics": 16, "refit": 4, "stop": 40,
		"history": 100000}
	{
		journal, tape := &testJournal{}, virtual.NewTape()
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		server.SetHistory(tape)
		playFrom(t, server, tape, nil, series[:300], 0)
		handler := makeRobot(t, server, journal, inputs)
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		primed := handler.(*minimax)
		require.True(t, journal.has("info: 64 ticks of the history taken: 64 of 64 samples of "+
			"the window are there"))
		require.True(t, primed.filter.Ready())
		require.Nil(t, primed.past)
		require.Zero(t, primed.attempts)
		require.Zero(t, server.PositionsTotal())
		playFrom(t, server, tape, handler, series[300:], 300)
		reference := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		inputs["history"] = 0
		other := makeRobot(t, reference, &testJournal{}, inputs)
		inputs["history"] = 100000
		require.Equal(t, types.Int(types.InitSucceeded), other.OnInit())
		playFrom(t, reference, virtual.NewTape(), other, series[236:], 236)
		require.Equal(t, other.(*minimax).line, primed.line)
		require.Equal(t, other.(*minimax).filter.Period(), primed.filter.Period())
		require.Equal(t, dealComments(t, reference), dealComments(t, server))
		require.Greater(t, len(dealComments(t, server)), 10)
		require.False(t, journal.has("error:"))
		require.False(t, journal.has("warning:"))
	}
	{
		journal, tape := &testJournal{}, virtual.NewTape()
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		server.SetHistory(tape)
		playFrom(t, server, tape, nil, series[:300], 0)
		inputs["history"], inputs["ticks"] = 10, 3
		handler := makeRobot(t, server, journal, inputs)
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		require.True(t, journal.has("info: 10 ticks of the history taken: 3 of 64 samples"))
		require.False(t, handler.(*minimax).filter.Ready())
		inputs["history"], inputs["ticks"] = 250, 0
		handler = makeRobot(t, server, journal, inputs)
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		require.True(t, journal.has("info: 250 ticks of the history taken: 49 of 64 samples"))
		inputs["history"], inputs["ticks"] = 100000, 1
	}
	{
		journal, tape := &testJournal{}, virtual.NewTape()
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		handler := makeRobot(t, server, journal, inputs)
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		late := handler.(*minimax)
		require.True(t, journal.has("warning: the terminal gave no ticks of the history (error "+
			"4401): the window fills with the ticks to come"))
		require.Equal(t, Attempts, late.attempts)
		playFrom(t, server, tape, handler, series[:1], 0)
		require.Equal(t, Attempts-1, late.attempts)
		require.Equal(t, 1, late.length)
		playFrom(t, server, tape, nil, series[1:100], 1)
		server.SetHistory(tape)
		playFrom(t, server, tape, handler, series[100:101], 100)
		require.Zero(t, late.attempts)
		require.True(t, journal.has("info: 64 ticks of the history taken: 64 of 64 samples"))
		require.Equal(t, int64(TestStart+100)*1000, late.stamp)
		require.Equal(t, series[100], late.held)
		require.Equal(t, series[37], late.closes[late.next])
		playFrom(t, server, tape, handler, series[101:102], 101)
		require.Equal(t, series[38], late.closes[late.next])
	}
	{
		journal := &testJournal{}
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		handler := makeRobot(t, server, journal, inputs)
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		play(t, server, handler, series[:Attempts+2])
		require.Zero(t, handler.(*minimax).attempts)
		require.Equal(t, Attempts+2, handler.(*minimax).length)
		require.Equal(t, 1, strings.Count(strings.Join(journal.lines, "\n"), "warning:"))
	}
	{
		journal, tape := &testJournal{}, virtual.NewTape()
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		server.SetHistory(tape)
		handler := makeRobot(t, server, journal, inputs)
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		require.True(t, journal.has("info: 0 ticks of the history taken: 0 of 64 samples"))
		require.Zero(t, handler.(*minimax).attempts)
	}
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
		require.True(t, journal.has("info: started on EURUSD: window 4096 samples (every tick), "+
			"Fourier spectrum, 64 waves, filter Bessel order 2, periods in samples, volume 0.50"))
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

func TestMinimax_Plain(t *testing.T) {
	series := testSeries(TestTicks)
	chart, status, journal := &testChart{}, &testStatus{}, &testJournal{}
	server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
	handler, err := New(robot.Settings{Symbol: TestSymbol, Timeframe: 5, Magic: 7,
		Inputs: testInputs(map[string]float64{"window": 63, "samples": 64, "harmonics": 16,
			"refit": 4, "stop": 40, "restore": 1, "family": float64(FamilyNone)}),
		Chart: chart, Status: status, Journal: journal})
	require.NoError(t, err)
	handler.(expert.Binder).Bind(server)
	require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
	require.Equal(t, []string{WaitPrice}, status.texts)
	require.True(t, journal.has("no smoothing, periods in"))
	{
		playSince(t, server, handler, series[:1], 0)
		require.Equal(t, []float64{series[0]}, chart.lines[0].values)
		require.Equal(t, []string{WaitPrice}, status.texts)
		require.Zero(t, server.PositionsTotal())
	}
	{
		playSince(t, server, handler, series[1:1000], 1)
		line := chart.lines[0]
		require.Len(t, line.values, 1000)
		for index, value := range line.values {
			require.InDelta(t, series[index], value, 1e-9)
			require.Equal(t, int64(TestStart+index)*1000, line.times[index])
		}
		require.Equal(t, []string{WaitPrice, ""}, status.texts)
		require.Greater(t, len(dealComments(t, server)), 10)
		require.True(t, journal.has("by the turn of the price"))
		require.False(t, journal.has("first dip at "))
		require.False(t, journal.has("the spectrum has no dip"))
		require.False(t, journal.has("error:"))
	}
	{
		shown := chart.spectra[0]
		require.NotZero(t, shown.count)
		require.Zero(t, shown.picked)
		require.Len(t, shown.levels, 64)
		require.False(t, handler.(*minimax).filter.Ready())
		require.Empty(t, chart.curves)
	}
}

func TestMinimax_Plots(t *testing.T) {
	chart := &testChart{}
	server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
	handler, err := New(robot.Settings{Symbol: TestSymbol, Timeframe: 5, Magic: 7,
		Inputs: testInputs(map[string]float64{"samples": 64, "harmonics": 16, "refit": 4}),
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
			Inputs: testInputs(map[string]float64{"samples": 64, "harmonics": 16, "refit": 4}),
			Chart:  chart})
		require.NoError(t, err)
		for range 70 {
			flat.(*minimax).add(1.1)
		}
		require.Equal(t, 2, chart.spectra[0].count)
		require.Zero(t, chart.spectra[0].picked)
		require.Empty(t, chart.lines[0].values)
		require.Equal(t, 2, chart.windows[0].count)
		require.Len(t, chart.windows[0].values, 64)
		require.Equal(t, 1.1, chart.windows[0].values[63])
	}
	{
		require.Equal(t, target.window, chart.windows[0].values)
		require.Equal(t, shown.time, chart.windows[0].time)
		require.Equal(t, int64(63000), chart.windows[0].span)
		chart := &testChart{}
		wide, err := New(robot.Settings{Symbol: TestSymbol, Timeframe: 5, Magic: 7,
			Inputs: testInputs(map[string]float64{"samples": 2048, "harmonics": 16,
				"refit": 2048}), Chart: chart})
		require.NoError(t, err)
		for index := range 2048 {
			wide.(*minimax).add(1.1 + float64(index)/1e6)
		}
		require.Equal(t, 1, chart.windows[0].count)
		require.Len(t, chart.windows[0].values, WindowPoints)
		require.Equal(t, 1.1, chart.windows[0].values[0])
		require.Equal(t, 1.1+2047.0/1e6, chart.windows[0].values[WindowPoints-1])
		require.InDelta(t, 1.1+1023.5/1e6, chart.windows[0].values[WindowPoints/2], 3e-6)
	}
}

func TestMinimax_Clock(t *testing.T) {
	chart, journal := &testChart{}, &testJournal{}
	server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
	handler, err := New(robot.Settings{Symbol: TestSymbol, Timeframe: 5, Magic: 7,
		Inputs: testInputs(map[string]float64{"samples": 64, "harmonics": 16, "refit": 4,
			"clock": 1, "restore": 1}), Chart: chart, Journal: journal})
	require.NoError(t, err)
	handler.(expert.Binder).Bind(server)
	require.Len(t, chart.curves, 1)
	require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
	require.True(t, journal.has("periods in s, volume"))
	target, prices := handler.(*minimax), testSeries(1000)
	stamp, stamps := int64(TestStart)*1000, make([]int64, 0, len(prices))
	for index, bid := range prices {
		switch index % 5 {
		case 0:
			stamp += 2500
		case 1:
			stamp += 250
		case 2:
		default:
			stamp += 500
		}
		stamps = append(stamps, stamp)
		require.NoError(t, server.Tick(TestSymbol, &types.MqlTick{
			Time: types.Datetime(stamp / 1000), TimeMsc: types.Long(stamp),
			Bid: types.Double(bid), Ask: types.Double(bid + 0.00008)}))
		handler.OnTick()
		server.Dispatch()
	}
	line, shown, curve := chart.lines[0], chart.spectra[0], chart.curves[0]
	require.True(t, target.clock)
	require.Len(t, line.values, len(prices)-63)
	for index, value := range line.values {
		require.InDelta(t, prices[index+63], value, 0.004)
	}
	{
		last := len(stamps) - 1 - (len(stamps)-64)%4
		span := stamps[last] - stamps[last-63]
		require.Equal(t, stamps[last], shown.time)
		require.InDelta(t, float64(span), float64(shown.span), 1)
		require.InDelta(t, float64(span)/1000, target.spectrum.Span, 1e-9)
		require.Equal(t, 63.0, shown.window)
		require.InDelta(t, target.filter.Period()*63*1000/float64(span), shown.picked, 1e-9)
		require.True(t, journal.has("goes to the period of"))
		require.True(t, journal.has(" s"))
		require.Equal(t, shown.count, curve.count+0)
		require.Equal(t, stamps[last], curve.time)
		require.Equal(t, span, curve.span)
		require.Len(t, curve.values, CurvePoints)
		require.InDelta(t, prices[last-63], curve.values[0], 0.0006)
		require.InDelta(t, prices[last], curve.values[CurvePoints-1], 0.0006)
	}
	{
		last := len(stamps) - 1 - (len(stamps)-64)%4
		window := chart.windows[0]
		require.Len(t, chart.windows, 1)
		require.Equal(t, robot.Plot{Key: "window", Title: "Price in the window",
			Pane: "Fourier spectrum", Format: robot.FormatPrice}, window.plot)
		require.Equal(t, shown.count, window.count)
		require.Equal(t, shown.time, window.time)
		require.Equal(t, stamps[last]-stamps[last-63], window.span)
		require.Len(t, window.values, 64)
		require.Equal(t, prices[last], window.values[63])
		held := 0
		for index, value := range window.values {
			moment := stamps[last-63] + window.span*int64(index)/63
			for held < 63 && stamps[last-63+held+1] <= moment {
				held++
			}
			require.InDelta(t, prices[last-63+held], value, 0.0003)
			require.GreaterOrEqual(t, held, index/2)
		}
	}
	{
		require.Greater(t, target.filter.Period(), 2.0)
		require.Less(t, target.filter.Period(), 64.0)
		require.NotEmpty(t, dealComments(t, server))
	}
	{
		even, err := New(robot.Settings{Symbol: TestSymbol, Timeframe: 5,
			Inputs: testInputs(map[string]float64{"ticks": 0, "clock": 1})})
		require.NoError(t, err)
		require.False(t, even.(*minimax).clock)
		require.Nil(t, even.(*minimax).moments)
		require.Equal(t, "samples", even.(*minimax).measure())
	}
}

func TestMinimax_Glide(t *testing.T) {
	changes := map[string]float64{"samples": 64, "harmonics": 16, "refit": 4}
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
		require.InDelta(t, 3*(1+handler.pace), handler.filter.Period(), 1e-12)
		handler.target = 2.5
		handler.glide()
		handler.glide()
		require.InDelta(t, 3/(1+handler.pace), handler.filter.Period(), 1e-12)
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
				require.LessOrEqual(t, max(current/period, period/current), 1+handler.pace+1e-12)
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
				require.Greater(t, math.Abs(handler.target-wanted), wanted*handler.change)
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
		handler := makeRobot(t, server, journal, map[string]float64{"samples": 64, "harmonics": 16,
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
	handler := makeRobot(t, server, journal, map[string]float64{"samples": 64, "harmonics": 16,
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
		handler := makeRobot(t, server, journal, map[string]float64{"samples": 64, "harmonics": 16,
			"ticks": item[0]})
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		play(t, server, handler, testSeries(150))
		require.Equal(t, int(item[1]), handler.(*minimax).length)
	}
	{
		journal := &testJournal{}
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		handler := makeRobot(t, server, journal, map[string]float64{"ticks": 0})
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		require.True(t, journal.has("window 4096 samples (closes of bars of 5 s)"))
		handler = makeRobot(t, server, journal, map[string]float64{"ticks": 3})
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		require.True(t, journal.has("window 4096 samples (every 3 ticks)"))
	}
}

func TestMinimax_Silent(t *testing.T) {
	journal := &testJournal{}
	server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
	handler := makeRobot(t, server, journal, map[string]float64{"samples": 64, "harmonics": 16})
	require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
	prices := make([]float64, 2000)
	for index := range prices {
		prices[index] = 1.1
	}
	play(t, server, handler, prices)
	require.True(t, journal.has("warning: the spectrum has no dip: no filter, no trades"))
	require.Zero(t, server.PositionsTotal())
}

func TestMinimax_Span(t *testing.T) {
	series := testSeries(TestTicks)
	{
		journal := &testJournal{}
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		handler := makeRobot(t, server, journal, map[string]float64{"window": 63, "samples": 64,
			"harmonics": 16, "refit": 4, "stop": 40})
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		require.True(t, journal.has("started on EURUSD: window 63 s, 64 samples at most (every tick)"))
		playSince(t, server, handler, series[:63], 0)
		require.False(t, handler.(*minimax).begun)
		playSince(t, server, handler, series[63:64], 63)
		require.True(t, handler.(*minimax).begun)
		reference := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		other := makeRobot(t, reference, &testJournal{}, map[string]float64{"samples": 64,
			"harmonics": 16, "refit": 4, "stop": 40})
		require.Equal(t, types.Int(types.InitSucceeded), other.OnInit())
		playSince(t, server, handler, series[64:], 64)
		play(t, reference, other, series)
		require.Equal(t, 64, handler.(*minimax).length)
		require.Equal(t, int64(63000), handler.(*minimax).reach())
		require.Equal(t, other.(*minimax).line, handler.(*minimax).line)
		require.Equal(t, other.(*minimax).filter.Period(), handler.(*minimax).filter.Period())
		require.Equal(t, dealComments(t, reference), dealComments(t, server))
		require.Greater(t, len(dealComments(t, server)), 10)
		require.False(t, journal.has("warning:"))
	}
	{
		journal, tape := &testJournal{}, virtual.NewTape()
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		server.SetHistory(tape)
		playFrom(t, server, tape, nil, series[:300], 0)
		handler := makeRobot(t, server, journal, map[string]float64{"window": 63, "harmonics": 16,
			"refit": 4, "history": 100000, "least": 50})
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		require.True(t, journal.has("started on EURUSD: window 63 s, 4096 samples at most"))
		require.True(t, journal.has("info: 300 ticks of the history taken: the window covers 63 "+
			"of 63 s, 64 samples"))
		require.True(t, handler.(*minimax).filter.Ready())
		require.Zero(t, server.PositionsTotal())
		empty := makeRobot(t, makeServer(t, virtual.DefaultSymbol(TestSymbol)), journal,
			map[string]float64{"window": 63, "harmonics": 16, "refit": 4, "least": 50})
		require.Equal(t, types.Int(types.InitSucceeded), empty.OnInit())
		require.Zero(t, empty.(*minimax).reach())
		for index, bid := range series[:32] {
			empty.(*minimax).stamp = int64(TestStart+index) * 1000
			empty.(*minimax).add(bid)
		}
		require.False(t, empty.(*minimax).begun)
		require.Equal(t, int64(31000), empty.(*minimax).reach())
		empty.(*minimax).stamp = int64(TestStart+32) * 1000
		empty.(*minimax).add(series[32])
		require.True(t, empty.(*minimax).begun)
		require.Equal(t, 33, empty.(*minimax).length)
		require.True(t, empty.(*minimax).filter.Ready())
		for index, bid := range series[33:200] {
			empty.(*minimax).stamp = int64(TestStart+33+index) * 1000
			empty.(*minimax).add(bid)
		}
		require.Equal(t, 64, empty.(*minimax).length)
		require.Equal(t, int64(63000), empty.(*minimax).reach())
	}
	{
		journal := &testJournal{}
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		handler := makeRobot(t, server, journal, map[string]float64{"window": 600, "samples": 64,
			"harmonics": 16, "refit": 4})
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		playSince(t, server, handler, series[:63], 0)
		require.False(t, handler.(*minimax).begun)
		require.False(t, journal.has("warning:"))
		playSince(t, server, handler, series[63:400], 63)
		require.True(t, handler.(*minimax).begun)
		require.True(t, handler.(*minimax).filter.Ready())
		require.True(t, journal.has("warning: 64 samples cover 63 s of the window of 600 s: more "+
			"samples or more ticks per sample make it whole"))
		require.Equal(t, 1, strings.Count(strings.Join(journal.lines, "\n"), "samples cover"))
	}
	{
		chart, journal := &testChart{}, &testJournal{}
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		handler, err := New(robot.Settings{Symbol: TestSymbol, Timeframe: 5, Magic: 7,
			Inputs: testInputs(map[string]float64{"window": 30, "harmonics": 16, "refit": 4,
				"clock": 1, "restore": 1}), Chart: chart, Journal: journal})
		require.NoError(t, err)
		handler.(expert.Binder).Bind(server)
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		target, stamp := handler.(*minimax), int64(TestStart)*1000
		size := len(target.closes)
		for index, bid := range series[:1000] {
			stamp += []int64{2500, 250, 0, 500, 500}[index%5]
			playAt(t, server, handler, stamp, bid)
			if first := (target.next + size - target.length) % size; target.begun {
				require.LessOrEqual(t, target.stamps[first], stamp-30000)
				require.Greater(t, target.stamps[(first+1)%size], stamp-30000)
				require.Equal(t, int64(30000), target.reach())
			} else {
				require.Less(t, target.reach(), int64(30000))
				require.Equal(t, index+1, target.length)
			}
		}
		shown, window, curve := chart.spectra[0], chart.windows[0], chart.curves[0]
		require.True(t, target.begun)
		require.InDelta(t, 41, float64(target.length), 2)
		require.InDelta(t, 30, target.spectrum.Span, 1e-9)
		require.InDelta(t, 30, target.times[len(target.times)-1]-target.times[0], 1e-9)
		require.Equal(t, int64(30000), shown.span)
		require.Equal(t, int64(30000), window.span)
		require.Equal(t, int64(30000), curve.span)
		require.Len(t, window.values, len(target.window))
		require.Equal(t, target.window[0], window.values[0])
		require.Equal(t, target.window[len(target.window)-1], window.values[len(window.values)-1])
		require.Greater(t, target.filter.Period(), 2.0)
		require.Less(t, target.filter.Period(), 30.0)
		require.False(t, journal.has("warning:"))
		fits, points, period := shown.count, len(chart.lines[0].values), target.filter.Period()
		stamp += 100000
		playAt(t, server, handler, stamp, series[1000])
		require.Equal(t, 2, target.length)
		require.Equal(t, int64(30000), target.reach())
		require.False(t, target.whole())
		require.True(t, target.covered())
		require.Equal(t, fits, shown.count)
		require.Len(t, chart.lines[0].values, points+1)
		require.InDelta(t, series[999], target.line, 1e-9)
		require.Equal(t, period, target.filter.Period())
		for index, bid := range series[1001:1007] {
			stamp += 500
			playAt(t, server, handler, stamp, bid)
			require.Equal(t, index+3, target.length)
		}
		require.True(t, target.whole())
		require.Equal(t, fits+1, shown.count)
		require.Equal(t, int64(30000), shown.span)
		require.Equal(t, series[999], window.values[0])
	}
	{
		journal := &testJournal{}
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		handler := makeRobot(t, server, journal, map[string]float64{"window": 320, "ticks": 0,
			"harmonics": 16, "refit": 4})
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		require.True(t, journal.has("window 320 s, 4096 samples at most (closes of bars of 5 s)"))
		playSince(t, server, handler, series[:325], 0)
		require.False(t, handler.(*minimax).begun)
		require.Equal(t, 64, handler.(*minimax).length)
		playSince(t, server, handler, series[325:1000], 325)
		require.True(t, handler.(*minimax).begun)
		require.Equal(t, 65, handler.(*minimax).length)
		require.Equal(t, int64(320000), handler.(*minimax).reach())
		require.True(t, handler.(*minimax).filter.Ready())
	}
	{
		chart := &testChart{}
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		handler, err := New(robot.Settings{Symbol: TestSymbol, Timeframe: 5, Magic: 7,
			Inputs: testInputs(map[string]float64{"window": 120, "harmonics": 16, "refit": 4,
				"clock": 1, "method": MethodWavelets, "least": 50}), Chart: chart})
		require.NoError(t, err)
		handler.(expert.Binder).Bind(server)
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		playSince(t, server, handler, series[:61], 0)
		require.True(t, handler.(*minimax).scalogram.Ready())
		require.Equal(t, 120.0, handler.(*minimax).scalogram.span)
		require.Equal(t, int64(60000), chart.windows[0].span)
		short, err := New(robot.Settings{Symbol: TestSymbol, Timeframe: 5, Magic: 7,
			Inputs: testInputs(map[string]float64{"window": 120, "samples": 64, "harmonics": 16,
				"refit": 4, "clock": 1, "method": MethodWavelets})})
		require.NoError(t, err)
		short.(expert.Binder).Bind(server)
		require.Equal(t, types.Int(types.InitSucceeded), short.OnInit())
		for index, bid := range series[:64] {
			short.(*minimax).stamp = int64(TestStart+index) * 1000
			short.(*minimax).add(bid)
		}
		require.True(t, short.(*minimax).short)
		require.Equal(t, 63.0, short.(*minimax).scalogram.span)
	}
}

func TestMinimax_Status(t *testing.T) {
	series := testSeries(TestTicks)
	inputs := map[string]float64{"window": 63, "samples": 64, "harmonics": 16, "refit": 4}
	{
		chart, status := &testChart{}, &testStatus{}
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		handler, err := New(robot.Settings{Symbol: TestSymbol, Timeframe: 5, Magic: 7,
			Inputs: testInputs(inputs), Chart: chart, Status: status})
		require.NoError(t, err)
		handler.(expert.Binder).Bind(server)
		require.Equal(t, robot.Plot{Key: "zone", Title: "Window"}, chart.areas[0].plot)
		require.Empty(t, status.texts)
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		require.Equal(t, []string{WaitWindow}, status.texts)
		playSince(t, server, handler, series[:63], 0)
		zone := chart.areas[0]
		require.Equal(t, []string{WaitWindow}, status.texts)
		require.Len(t, zone.times, 63)
		require.Equal(t, int64(TestStart)*1000, zone.starts[0])
		require.Equal(t, zone.times[0], zone.starts[62])
		require.Equal(t, int64(TestStart+62)*1000, zone.times[62])
		playSince(t, server, handler, series[63:64], 63)
		require.Equal(t, []string{WaitWindow, WaitTurn}, status.texts)
		require.Zero(t, server.PositionsTotal())
		playSince(t, server, handler, series[64:1000], 64)
		require.Equal(t, []string{WaitWindow, WaitTurn, ""}, status.texts)
		require.NotEmpty(t, dealComments(t, server))
		require.Len(t, zone.times, 1000)
		for index := 63; index < 1000; index++ {
			require.Equal(t, int64(TestStart+index)*1000, zone.times[index])
			require.Equal(t, zone.times[index]-63000, zone.starts[index])
		}
	}
	{
		status := &testStatus{}
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		handler, err := New(robot.Settings{Symbol: TestSymbol, Timeframe: 5, Magic: 7,
			Inputs: testInputs(inputs), Status: status})
		require.NoError(t, err)
		handler.(expert.Binder).Bind(server)
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		for index := range 200 {
			playAt(t, server, handler, int64(TestStart+index)*1000, 1.1)
		}
		require.Equal(t, []string{WaitWindow, WaitDip}, status.texts)
	}
	{
		status, tape := &testStatus{}, virtual.NewTape()
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		server.SetHistory(tape)
		playFrom(t, server, tape, nil, series[:300], 0)
		inputs["history"] = 100000
		handler, err := New(robot.Settings{Symbol: TestSymbol, Timeframe: 5, Magic: 7,
			Inputs: testInputs(inputs), Status: status})
		require.NoError(t, err)
		handler.(expert.Binder).Bind(server)
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		require.Equal(t, []string{WaitTurn}, status.texts)
	}
}

func TestMinimax_Stops(t *testing.T) {
	series := testSeries(TestTicks)
	inputs := map[string]float64{"window": 63, "samples": 64, "harmonics": 16, "refit": 4,
		"band": 1.2, "lots": 0.01, "stops": StopTrailing}
	{
		journal := &testJournal{}
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		handler := makeRobot(t, server, journal, inputs)
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		forward, backward, guarded := trackStops(t, server, handler, series[:2000])
		require.Greater(t, forward, 10)
		require.Zero(t, backward)
		require.Greater(t, guarded, 100)
		require.False(t, journal.has("error:"))
		require.False(t, journal.has("reached its target"))
		stops, entries := 0, 0
		for _, comment := range dealComments(t, server) {
			if strings.HasPrefix(comment, "[sl") {
				stops++
			} else if comment != CommentPrefix+" turn" {
				entries++
			}
		}
		require.Greater(t, stops, 2)
		require.GreaterOrEqual(t, entries, stops)
	}
	{
		inputs["stops"] = StopFixed
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		handler := makeRobot(t, server, nil, inputs)
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		forward, backward, guarded := trackStops(t, server, handler, series[:2000])
		require.Zero(t, forward)
		require.Zero(t, backward)
		require.Greater(t, guarded, 100)
	}
	{
		inputs["stops"] = StopNone
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		handler := makeRobot(t, server, nil, inputs)
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		forward, backward, guarded := trackStops(t, server, handler, series[:2000])
		require.Zero(t, forward+backward+guarded)
	}
	{
		inputs["takes"], inputs["take"], inputs["back"] = TakeTrailing, 0.5, 0.25
		journal := &testJournal{}
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		handler := makeRobot(t, server, journal, inputs)
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		forward, backward, guarded := trackStops(t, server, handler, series[:2000])
		require.NotZero(t, forward)
		require.Zero(t, backward)
		require.NotZero(t, guarded)
		require.True(t, journal.has("reached its target"))
		require.False(t, journal.has("by the target of the profit"))
		require.False(t, journal.has("error:"))
	}
	for _, changes := range [][2]float64{{TakeTrailing, 0}, {TakeFixed, 0.25}} {
		inputs["takes"], inputs["back"] = changes[0], changes[1]
		journal := &testJournal{}
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		handler := makeRobot(t, server, journal, inputs)
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		forward, backward, guarded := trackStops(t, server, handler, series[:2000])
		require.Zero(t, forward+backward+guarded)
		require.True(t, journal.has("by the target of the profit"))
		require.False(t, journal.has("reached its target"))
		require.False(t, journal.has("error:"))
	}
	{
		counts := map[float64]int{}
		for _, again := range []float64{AgainInside, AgainOpposite, AgainNow} {
			inputs["again"] = again
			journal := &testJournal{}
			server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
			handler := makeRobot(t, server, journal, inputs)
			require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
			playSince(t, server, handler, series[:2000], 0)
			require.False(t, journal.has("error:"))
			counts[again] = len(dealComments(t, server))
		}
		require.Greater(t, counts[AgainInside], counts[AgainOpposite])
		require.Greater(t, counts[AgainNow], counts[AgainInside])
		require.NotZero(t, counts[AgainOpposite])
		inputs["again"], inputs["takes"] = AgainInside, TakeNone
	}
	{
		inputs["band"], inputs["stops"], inputs["stop"] = 0, StopTrailing, 40
		journal := &testJournal{}
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		handler := makeRobot(t, server, journal, inputs)
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		forward, backward, guarded := trackStops(t, server, handler, series[:2000])
		require.NotZero(t, forward)
		require.Zero(t, backward)
		require.NotZero(t, guarded)
		require.Zero(t, handler.(*minimax).profit)
		require.False(t, journal.has("reached its target"))
		require.False(t, journal.has("error:"))
	}
	{
		inputs["stop"] = 0
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		handler := makeRobot(t, server, nil, inputs)
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		forward, backward, guarded := trackStops(t, server, handler, series[:1000])
		require.Zero(t, forward+backward+guarded)
		require.NotEmpty(t, dealComments(t, server))
	}
}

func TestMinimax_Trading(t *testing.T) {
	for _, ticks := range []float64{1, 0} {
		journal := &testJournal{}
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		handler := makeRobot(t, server, journal, map[string]float64{"samples": 64, "harmonics": 16,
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

func TestMinimax_Wavelets(t *testing.T) {
	for _, clock := range []float64{0, 1} {
		chart, journal := &testChart{}, &testJournal{}
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		handler, err := New(robot.Settings{Symbol: TestSymbol, Timeframe: 5, Magic: 7,
			Inputs: testInputs(map[string]float64{"samples": 64, "harmonics": 16, "refit": 4,
				"clock": clock, "method": MethodWavelets, "memory": 0, "glide": 0}),
			Chart: chart, Journal: journal})
		require.NoError(t, err)
		handler.(expert.Binder).Bind(server)
		require.Equal(t, "Wavelet spectrum", chart.spectra[0].plot.Pane)
		require.Empty(t, chart.curves)
		require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
		prices := testSeries(1000)
		for index, bid := range prices {
			require.NoError(t, server.Tick(TestSymbol, &types.MqlTick{
				Time: types.Datetime(TestStart + index), TimeMsc: types.Long(TestStart+index) * 1000,
				Bid: types.Double(bid), Ask: types.Double(bid + 0.00008)}))
			handler.OnTick()
			server.Dispatch()
		}
		target, shown := handler.(*minimax), chart.spectra[0]
		require.Zero(t, target.memory)
		require.Zero(t, target.spectrum.Span)
		require.True(t, target.scalogram.Ready())
		require.Equal(t, 63.0, target.scalogram.span)
		require.Len(t, shown.levels, ScalogramPoints)
		require.Equal(t, target.running.Level, shown.levels)
		require.Equal(t, 16.0, shown.top)
		require.Equal(t, 63.0, shown.window)
		require.Equal(t, int64(63000), shown.span)
		require.True(t, target.filter.Ready())
		require.Equal(t, target.target, target.filter.Period())
		require.InDelta(t, target.filter.Period(), shown.picked, 1e-9)
		require.True(t, journal.has("Wavelet spectrum, 16 waves"))
		require.NotEmpty(t, dealComments(t, server))
	}
}

func TestScalogram_Add(t *testing.T) {
	scalogram, spectrum := MakeScalogram(), MakeSpectrum(64)
	{
		require.False(t, scalogram.Ready())
		require.False(t, scalogram.Fill(&spectrum, 63))
		require.Empty(t, spectrum.Amplitude)
		require.False(t, scalogram.Design(0, 16, 4))
		require.False(t, scalogram.Design(100, 1, 4))
		require.False(t, scalogram.Design(100, 16, 0.25))
		require.False(t, scalogram.Design(100, 16, MaxCycles+1))
		require.False(t, scalogram.Design(100, 16, math.NaN()))
		require.False(t, scalogram.Ready())
	}
	{
		require.True(t, scalogram.Design(100, 16, 4))
		require.True(t, scalogram.Ready())
		moment, moments, changes, last := 0.0, []float64{}, []float64{}, 0.0
		for index := range 3000 {
			elapsed := []float64{0.5, 0.5, 0, 1.25, 0.5, 3}[index%6]
			moment += elapsed
			value := math.Sin(2 * math.Pi * moment / 25)
			if index > 0 {
				moments, changes = append(moments, moment), append(changes, value-last)
			}
			last = value
			scalogram.Add(value, elapsed)
		}
		require.True(t, scalogram.Fill(&spectrum, 63))
		require.Len(t, spectrum.Amplitude, ScalogramPoints)
		require.Equal(t, 16, spectrum.Top)
		require.Equal(t, 63, spectrum.Length)
		require.Equal(t, 100.0, spectrum.Span)
		loudest := 0
		for point, amplitude := range spectrum.Amplitude {
			if amplitude > spectrum.Amplitude[loudest] {
				loudest = point
			}
			real, imaginary := 0.0, 0.0
			for index, change := range changes {
				passed := moment - moments[index]
				fade := math.Exp(-scalogram.decays[point] * passed)
				real += change * fade * math.Cos(scalogram.speeds[point]*passed)
				imaginary -= change * fade * math.Sin(scalogram.speeds[point]*passed)
			}
			require.InDelta(t, real, scalogram.real[point], 1e-9)
			require.InDelta(t, imaginary, scalogram.imaginary[point], 1e-9)
		}
		require.InDelta(t, 25, 100/spectrum.Frequency(loudest), 1)
		require.InDelta(t, 1, spectrum.Amplitude[loudest]/(4*math.Pi), 0.1)
		spectrum.Average(1)
		period, _, found := spectrum.FirstDip(0)
		require.True(t, found)
		require.Less(t, period, 25.0)
	}
	{
		require.True(t, scalogram.Design(50, 8, 2))
		require.Equal(t, []float64{0, 0}, scalogram.real[:2])
		scalogram.Add(1, 1)
		scalogram.Add(3, 0)
		require.Equal(t, 2.0, scalogram.real[0])
		require.Zero(t, scalogram.imaginary[0])
	}
}

func TestSpectrum_Compute(t *testing.T) {
	{
		spectrum := MakeSpectrum(512)
		require.True(t, spectrum.Compute(nil, testSeries(512), 64))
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
		require.True(t, spectrum.Compute(nil, testSeries(5000), 600))
		require.Len(t, spectrum.Amplitude, SpectrumPoints)
		require.Len(t, spectrum.residual, SpectrumSamples)
	}
	{
		spectrum := MakeSpectrum(64)
		require.False(t, spectrum.Compute(nil, testSeries(7), 64))
		require.False(t, spectrum.Compute(nil, testSeries(64), 1))
		_, _, found := spectrum.FirstDip(0)
		require.False(t, found)
	}
	{
		spectrum := MakeSpectrum(64)
		values := make([]float64, 64)
		for index := range values {
			values[index] = float64(index)
		}
		require.True(t, spectrum.Compute(nil, values, 16))
		spectrum.Average(1)
		_, _, found := spectrum.FirstDip(0)
		require.False(t, found)
	}
}

func TestSpectrum_Moments(t *testing.T) {
	even, timed := MakeSpectrum(512), MakeSpectrum(512)
	values := testSeries(512)
	{
		moments := make([]float64, len(values))
		for index := range moments {
			moments[index] = 100 + float64(index)
		}
		require.True(t, even.Compute(nil, values, 64))
		require.True(t, timed.Compute(moments, values, 64))
		require.InDeltaSlice(t, even.Amplitude, timed.Amplitude, 1e-12)
		require.Equal(t, 511.0, even.Span)
		require.Equal(t, 511.0, timed.Span)
		for index := range moments {
			moments[index] = 0.25 * float64(index)
		}
		require.True(t, timed.Compute(moments, values, 64))
		require.InDeltaSlice(t, even.Amplitude, timed.Amplitude, 1e-12)
		require.Equal(t, 127.75, timed.Span)
		require.Equal(t, 511, timed.Length)
	}
	{
		wave := func(moment float64) float64 {
			return 1.1 + 0.001*math.Sin(2*math.Pi*moment/50) + 0.0002*math.Sin(2*math.Pi*moment/9)
		}
		moments, prices, moment := make([]float64, 512), make([]float64, 512), 0.0
		for index := range moments {
			moments[index], prices[index] = moment, wave(moment)
			if moment += 0.1; index%7 == 0 || index > 300 {
				moment += 0.9
			}
		}
		require.True(t, timed.Compute(moments, prices, 64))
		require.InDelta(t, moments[511], timed.Span, 1e-12)
		loudest := 0
		for point, amplitude := range timed.Amplitude {
			if amplitude > timed.Amplitude[loudest] {
				loudest = point
			}
		}
		require.InDelta(t, 50, timed.Span/timed.Frequency(loudest), 2)
		require.InDelta(t, 0.001, timed.Amplitude[loudest], 0.0001)
		require.True(t, even.Compute(nil, prices, 64))
		loudest = 0
		for point, amplitude := range even.Amplitude {
			if amplitude > even.Amplitude[loudest] {
				loudest = point
			}
		}
		require.Less(t, even.Amplitude[loudest], 0.0008)
	}
	{
		moments := make([]float64, 64)
		require.False(t, timed.Compute(moments, values[:64], 16))
		require.Zero(t, timed.Span)
		require.Empty(t, timed.Amplitude)
	}
}

func TestSpectrum_Restore(t *testing.T) {
	spectrum := MakeSpectrum(513)
	values, slow := make([]float64, 513), make([]float64, 513)
	for index := range values {
		place := float64(index) / 512
		slow[index] = 1.1 + 0.002*place + 0.001*math.Sin(2*math.Pi*3*place)
		values[index] = slow[index] + 0.0003*math.Sin(2*math.Pi*40*place)
	}
	target := make([]float64, 513)
	{
		require.False(t, spectrum.Restore(8, target))
		require.True(t, spectrum.Compute(nil, values, 64))
		require.False(t, spectrum.Restore(8, target[:1]))
		require.False(t, spectrum.Restore(-1, target))
		require.False(t, spectrum.Restore(math.NaN(), target))
	}
	{
		require.True(t, spectrum.Restore(8, target))
		for index, value := range target {
			require.InDelta(t, slow[index], value, 2e-5)
		}
		require.True(t, spectrum.Restore(100, target))
		for index := 1; index < 512; index++ {
			require.InDelta(t, (values[index-1]+values[index])/2, target[index], 2e-5)
		}
	}
	{
		short := make([]float64, 33)
		require.True(t, spectrum.Restore(0, short))
		for index, value := range short {
			require.InDelta(t, 1.1+0.002*float64(index)/32, value, 1e-5)
		}
		require.True(t, spectrum.Restore(2.5, short))
		half := append([]float64{}, short...)
		require.True(t, spectrum.Restore(2, short))
		whole := make([]float64, 33)
		require.True(t, spectrum.Restore(3, whole))
		for index, value := range half {
			require.InDelta(t, (short[index]+whole[index])/2, value, 1e-12)
		}
	}
	{
		moments := make([]float64, 513)
		for index := range moments {
			moments[index] = 7 * float64(index)
		}
		require.True(t, spectrum.Compute(moments, values, 64))
		require.True(t, spectrum.Restore(8, target))
		for index, value := range target {
			require.InDelta(t, slow[index], value, 2e-5)
		}
		require.False(t, spectrum.Compute(nil, values[:4], 64))
		require.False(t, spectrum.Restore(8, target))
	}
}

func TestSpectrum_Dip(t *testing.T) {
	spectrum := Spectrum{Top: 16, Length: 80, Span: 80}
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
