package blocks

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/defaults"
	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
	"orion.io/tools/metabox/pkg/market/providers/mt5/virtual"
	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/robots/robot"
	"orion.io/tools/metabox/pkg/synapse"
	"orion.io/tools/metabox/pkg/synapse/blocks/average"
	"orion.io/tools/metabox/pkg/synapse/blocks/chart"
	"orion.io/tools/metabox/pkg/synapse/blocks/cycles"
	"orion.io/tools/metabox/pkg/synapse/blocks/logic"
	"orion.io/tools/metabox/pkg/synapse/blocks/market"
	blockmath "orion.io/tools/metabox/pkg/synapse/blocks/math"
	"orion.io/tools/metabox/pkg/synapse/blocks/series"
	"orion.io/tools/metabox/pkg/synapse/blocks/trade"
	"orion.io/tools/metabox/pkg/synapse/blocks/transform"
)

type testJournal struct {
	lines []string
}

type testChart struct {
	robot.NilChart
	plots  []robot.Plot
	times  []int64
	values []float64
}

type testArea struct {
	robot.NilChart
	plots  []robot.Plot
	values [][2]int64
}

type testPicture struct {
	robot.NilChart
	plots    []robot.Plot
	times    []int64
	pictures [][]float64
	shapes   [][]float64
}

var (
	_ robot.Journal  = &testJournal{}
	_ robot.Chart    = &testChart{}
	_ robot.Line     = &testChart{}
	_ robot.Chart    = &testPicture{}
	_ robot.Spectrum = &testPicture{}
	_ robot.Curve    = &testPicture{}
	_ robot.Chart    = &testArea{}
	_ robot.Area     = &testArea{}
)

func (self *testJournal) Record(level robot.Level, text string) {
	self.lines = append(self.lines, string(level)+": "+text)
}

func (self *testChart) Line(plot robot.Plot) robot.Line {
	self.plots = append(self.plots, plot)
	return self
}

func (self *testChart) Add(time int64, value float64) {
	self.times, self.values = append(self.times, time), append(self.values, value)
}

func (self *testArea) Area(plot robot.Plot) robot.Area {
	self.plots = append(self.plots, plot)
	return self
}

func (self *testArea) Set(time int64, start int64) {
	self.values = append(self.values, [2]int64{time, start})
}

func (self *testPicture) Spectrum(plot robot.Plot) robot.Spectrum {
	self.plots = append(self.plots, plot)
	return self
}

func (self *testPicture) Curve(plot robot.Plot) robot.Curve {
	self.plots = append(self.plots, plot)
	return self
}

func (self *testPicture) Set(time int64, levels []float64, top, window, picked float64,
	span int64) {
	self.times, self.pictures = append(self.times, time), append(self.pictures, slices.Clone(levels))
	self.shapes = append(self.shapes, []float64{top, window, picked, float64(span)})
}

func (self *testPicture) Draw(time int64, span int64, values []float64) {
	self.times, self.pictures = append(self.times, time), append(self.pictures, slices.Clone(values))
	self.shapes = append(self.shapes, []float64{float64(span)})
}

func testNumber(t *testing.T, registry *synapse.Registry, name string,
	inputs ...*synapse.Double) float64 {
	block, err := registry.Create(name)
	require.NoError(t, err)
	value := reflect.ValueOf(block).Elem()
	for index, input := range inputs {
		value.FieldByName("In").Field(index).Set(reflect.ValueOf(input))
	}
	require.NoError(t, block.Init(&synapse.Init{}))
	require.NoError(t, block.Run())
	return float64(value.FieldByName("Out").Field(0).Interface().(synapse.Double))
}

func testFunction(t *testing.T, registry *synapse.Registry, formula string,
	input *synapse.Double) float64 {
	block, err := registry.Create("math.Function[quote.Double]")
	require.NoError(t, err)
	function := block.(*blockmath.Function[synapse.Double])
	require.NoError(t, function.Conf.Function.UnmarshalText([]byte(formula)))
	function.In.In = input
	require.NoError(t, function.Init(&synapse.Init{}))
	require.NoError(t, function.Run())
	return float64(function.Out.Out)
}

func testPoints(series *synapse.Array[synapse.Point]) []float64 {
	result := make([]float64, series.Length())
	for index := range result {
		result[index] = float64(series.Get(index).Price)
	}
	return result
}

func testPoint(seconds uint64, price synapse.Double) synapse.Point {
	return synapse.Point{Time: quote.NewTime(seconds*1000000, 0), Price: price}
}

func testTick(seconds uint64, bid synapse.Double) synapse.Tick {
	return synapse.Tick{Time: quote.NewTime(seconds*quote.MaxMicrosecond, 0),
		Price: synapse.Price{Ask: bid + 0.0001, Bid: bid}}
}

// NOTE: testConf sets the fields of the configuration of a block of a scheme.
func testConf(t *testing.T, scheme synapse.Scheme, id, text string) synapse.Scheme {
	blocks := slices.Clone(scheme.Blocks)
	for index := range blocks {
		if blocks[index].ID == id {
			conf := map[string]any{}
			require.NoError(t, json.Unmarshal(blocks[index].Conf, &conf))
			require.NoError(t, json.Unmarshal([]byte(text), &conf))
			data, err := json.Marshal(conf)
			require.NoError(t, err)
			blocks[index].Conf = data
		}
	}
	scheme.Blocks = blocks
	return scheme
}

func testScheme(t *testing.T, text string) synapse.Scheme {
	var result synapse.Scheme
	require.NoError(t, json.Unmarshal([]byte(text), &result))
	return result
}

func testWindow(t *testing.T, init *synapse.Init, tick *synapse.Tick) *cycles.Samples {
	result := &cycles.Samples{}
	require.NoError(t, synapse.ResetConf(result))
	result.In.Tick, result.Conf.Samples, result.Conf.Length = tick, 64, quote.NewPeriod(0)
	require.NoError(t, result.Init(init))
	return result
}

func testCheck(t *testing.T, block synapse.Block, texts ...string) {
	err := synapse.CheckBlock(block)
	require.NotEmpty(t, texts)
	for _, text := range texts {
		require.ErrorContains(t, err, text)
	}
}

func testProblems(t *testing.T, problems []synapse.SchemeProblem, expected [][]string) {
	require.Len(t, problems, len(expected))
	for index, item := range expected {
		require.Equal(t, item[0], problems[index].Place)
		for _, text := range item[1:] {
			require.Contains(t, problems[index].Text, text, item[0])
		}
	}
}

func testServer(t *testing.T, symbol string) *virtual.Virtual {
	result, err := virtual.New(virtual.Config{Balance: 10000, Leverage: 100})
	require.NoError(t, err)
	require.NoError(t, result.AddSymbol(virtual.DefaultSymbol(symbol)))
	return result
}

func TestBars_Run(t *testing.T) {
	{
		bars := &series.Bars{}
		require.NoError(t, synapse.ResetConf(bars))
		testCheck(t, bars, "unexpected <nil> input 'In'")
		source := synapse.Point{}
		bars.In.In = &source
		require.NoError(t, synapse.CheckBlock(bars))
		require.ErrorContains(t, bars.Init(&synapse.Init{}), "invalid timeframe (0)")
		bars.Conf.Timeframe = 9
		testCheck(t, bars, "invalid series.Timeframe (9)")
		bars.Conf.Timeframe, bars.Conf.Capacity = series.TimeframeM1, 0
		testCheck(t, bars, "invalid configuration 'Capacity'", "value (0) is less than 1")
		require.ErrorContains(t, bars.Init(&synapse.Init{}), "failed to create bar array")
		bars.Conf.Capacity = 2
		require.NoError(t, bars.Init(&synapse.Init{}))
		require.Equal(t, synapse.ArrayInfo{Span: quote.NewPeriod(120 * quote.MaxMicrosecond),
			Size: 2}, bars.Out.Out.Info())
		for _, second := range []uint64{60, 90, 119, 120, 300, 301} {
			source = synapse.Point{Time: quote.NewTime(second*quote.MaxMicrosecond, 0),
				Price: synapse.Double(second)}
			require.NoError(t, bars.Run())
		}
		require.Equal(t, uint64(2), bars.Out.Out.Pushed())
		require.Equal(t, synapse.Point{Time: quote.NewTime(60*quote.MaxMicrosecond, 0),
			Price: 119}, bars.Out.Out.Get(0))
		require.Equal(t, synapse.Point{Time: quote.NewTime(120*quote.MaxMicrosecond, 0),
			Price: 120}, bars.Out.Out.Last())
		bars.Free()
		require.Zero(t, bars.Out.Out.Capacity())
	}
	{
		var timeframe series.Timeframe
		require.ErrorContains(t, timeframe.UnmarshalText([]byte("w1")), "unknown series.Timeframe 'w1'")
		require.NoError(t, timeframe.UnmarshalText([]byte("h4")))
		require.Equal(t, int64(14400), timeframe.Seconds(5))
		require.Equal(t, int64(5), series.TimeframeChart.Seconds(5))
		require.Zero(t, series.Timeframe(-1).Seconds(5))
		_, err := series.Timeframe(8).MarshalText()
		require.ErrorContains(t, err, "invalid series.Timeframe (8)")
		data, err := series.TimeframeD1.MarshalText()
		require.NoError(t, err)
		require.Equal(t, "d1", string(data))
	}
}

func TestCross_Run(t *testing.T) {
	cross := &logic.Cross{}
	testCheck(t, cross, "unexpected <nil> input 'Fast'")
	fast, slow := synapse.Double(math.NaN()), synapse.Double(1)
	cross.In.Fast = &fast
	testCheck(t, cross, "unexpected <nil> input 'Slow'")
	cross.In.Slow = &slow
	require.NoError(t, synapse.CheckBlock(cross))
	require.NoError(t, cross.Init(nil))
	signals := []synapse.Int{}
	for _, value := range []float64{math.NaN(), 0.5, 0.7, 1, 1.2, 0.9, 0.9, 1.5} {
		fast = synapse.Double(value)
		require.NoError(t, cross.Run())
		signals = append(signals, cross.Out.Signal)
	}
	require.Equal(t, []synapse.Int{0, 0, 0, 1, 0, -1, 0, 1}, signals)
	cross.Free()
	require.Zero(t, cross.Out.Signal)
}

func TestCurve_Run(t *testing.T) {
	curve := &chart.Curve{}
	require.NoError(t, synapse.ResetConf(curve))
	require.True(t, curve.Conf.Points.Auto())
	testCheck(t, curve, "unexpected <nil> input 'In'")
	input, err := synapse.NewArray[synapse.Point](8)
	require.NoError(t, err)
	curve.In.In, curve.Conf.Points = &input, 1
	testCheck(t, curve, "invalid configuration 'Points'", "value (1) is less than 2")
	curve.Conf.Points = 5
	require.NoError(t, curve.Init(&synapse.Init{Name: "curve1"}))
	input.Push(testPoint(1, 1))
	require.NoError(t, curve.Run())
	target, pane := &testPicture{}, synapse.Pane{Title: "Waves"}
	curve.In.Pane = &pane
	require.NoError(t, curve.Init(&synapse.Init{Name: "curve1",
		Settings: robot.Settings{Chart: target}}))
	require.Equal(t, []robot.Plot{{Key: "curve1", Title: "curve1", Pane: "Waves",
		Format: robot.FormatPrice}}, target.plots)
	require.NoError(t, curve.Run())
	input.Push(testPoint(1, 2))
	require.NoError(t, curve.Run())
	require.Empty(t, target.pictures)
	input.Push(testPoint(3, 3))
	input.Push(testPoint(5, 5))
	require.NoError(t, curve.Run())
	require.NoError(t, curve.Run())
	require.Equal(t, [][]float64{{2, 2, 3, 3, 5}}, target.pictures)
	require.Equal(t, [][]float64{{4000}}, target.shapes)
	require.Equal(t, []int64{5000}, target.times)
	curve.Free()
	require.NoError(t, curve.Init(&synapse.Init{Name: "curve2"}))
	draw := func(points synapse.AutoCount, size int) int {
		curve.Conf.Points = points
		input.SetInfo(synapse.ArrayInfo{Size: size})
		require.NoError(t, curve.Init(&synapse.Init{Name: "curve3",
			Settings: robot.Settings{Chart: target}}))
		require.NoError(t, curve.Run())
		return len(target.pictures[len(target.pictures)-1])
	}
	require.Equal(t, 512, draw(0, 0))
	require.Equal(t, 3, draw(0, 3))
	require.Equal(t, []float64{2, 3, 5}, target.pictures[len(target.pictures)-1])
	require.Equal(t, 4, draw(4, 3))
	require.Equal(t, 4096, draw(4, 10000))
}

func TestDip_Init(t *testing.T) {
	tick := testTick(10, 1.1)
	init := &synapse.Init{}
	window := testWindow(t, init, &tick)
	block := &cycles.Dip{}
	require.NoError(t, synapse.ResetConf(block))
	testCheck(t, block, "unexpected <nil> input 'Window'")
	block.In.Window = &window.Out.Window
	require.ErrorContains(t, block.Init(init), "invalid number of waves (64)")
	block.Conf.Waves, block.Conf.Method = 16, 2
	testCheck(t, block, "invalid cycles.Method (2)")
	block.Conf.Method, block.Conf.Cycles = cycles.MethodWavelets, 0.1
	testCheck(t, block, "'Cycles': value (0.1) is less than 0.5")
	block.Conf.Cycles, block.Conf.Memory = 4, -1
	testCheck(t, block, "'Memory': value (-1) is less than 0")
	block.Conf.Memory, block.Conf.Refit = 0, 0
	testCheck(t, block, "'Refit': value (0) is less than 1")
	block.Conf.Refit, block.Conf.Depth = 4, 61
	testCheck(t, block, "'Depth': value (61) is more than 60")
	block.Conf.Depth, block.Conf.Change = 0, 101
	testCheck(t, block, "'Change': value (101) is more than 100")
	block.Conf.Change, block.Conf.Period = 20, 2
	require.NoError(t, synapse.CheckBlock(block))
	require.ErrorContains(t, block.Init(init), "invalid filter period (2)")
	block.Conf.Period = 0
	require.NoError(t, block.Init(init))
	require.Zero(t, block.Out.Spectrum.Span())
	require.False(t, block.Out.Spectrum.Restore(1, make([]float64, 4)))
	block.Free()
	require.Zero(t, (&cycles.Spectrum{}).Span())
}

func TestEngine_Run(t *testing.T) {
	registry, err := NewRegistry()
	require.NoError(t, err)
	text := `{"blocks":[
			{"id":"line","block":"chart.Line","type":"chart.Line","conf":{"Pane":"Ignored"}},
			{"id":"pane","block":"chart.Pane","type":"chart.Pane","conf":{"Title":"Average"}},
			{"id":"sma","block":"average.SMA","type":"average.SMA","conf":{"Period":2}},
			{"id":"bars","block":"series.Bars","type":"series.Bars","conf":{"Capacity":4}},
			{"id":"bid","block":"market.Bid","type":"market.Bid","conf":null},
			{"id":"tick","block":"market.Tick","type":"market.Tick","conf":{"Other":1}},
			{"id":"history","block":"series.History","type":"series.History[quote.Tick]"},
			{"id":"ask","block":"market.Ask","type":"market.Ask"}],
			"links":[{"from":"bid.Out.Bid","to":"bars.In.In"},{"from":"bars.Out.Out","to":"sma.In.In"},
			{"from":"sma.Out.Out","to":"line.In.In"},{"from":"tick.Out.Tick","to":"history.In.In"},
			{"from":"pane.Out.Pane","to":"line.In.Pane"}]}`
	{
		engine, err := synapse.NewEngine(registry, testScheme(t, text))
		require.NoError(t, err)
		require.Equal(t, []string{"pane", "bid", "bars", "sma", "line", "tick", "history", "ask"},
			engine.Names())
		err = engine.Run(testTick(10, 1))
		require.ErrorContains(t, err, "synapse.Engine.Run failed")
		require.ErrorContains(t, err, "engine is not initialized")
		chart := &testChart{}
		require.NoError(t, engine.Init(synapse.Init{Settings: robot.Settings{Timeframe: 5,
			Chart: chart}}))
		require.Equal(t, []robot.Plot{{Key: "line", Title: "line", Pane: "Average",
			Format: robot.FormatNumber}}, chart.plots)
		for index, bid := range []synapse.Double{1, 1.1, 1.2, 1.3, 1.4, 1.5, 1.5} {
			require.NoError(t, engine.Run(testTick([]uint64{10, 11, 15, 16, 20, 25, 30}[index],
				bid)))
		}
		require.Equal(t, []int64{20000, 25000, 30000}, chart.times)
		require.InDeltaSlice(t, []float64{1.2, 1.35, 1.45}, chart.values, 1e-12)
		block, ok := engine.Find("history")
		require.True(t, ok)
		require.Equal(t, testTick(30, 1.5), block.(*series.History[synapse.Tick]).Out.Out.Last())
		block, ok = engine.Find("ask")
		require.True(t, ok)
		require.Equal(t, synapse.Double(1.5001), block.(*market.Ask).Out.Ask.Price)
		_, ok = engine.Find("missing")
		require.False(t, ok)
		block, _ = engine.Find("bars")
		require.Equal(t, 4, block.(*series.Bars).Out.Out.Length())
		engine.Free()
		require.Zero(t, block.(*series.Bars).Out.Out.Capacity())
		engine.Free()
	}
	{
		scheme := testScheme(t, `{"blocks":[
			{"id":"tick","block":"market.Tick","type":"market.Tick"},
			{"id":"bid","block":"market.Bid","type":"market.Bid"},
			{"id":"bars","block":"series.Bars","type":"series.Bars"},
			{"id":"cross","block":"logic.Cross","type":"logic.Cross"},
			{"id":"sma","block":"average.SMA","type":"average.SMA"},
			{"id":"trade","block":"trade.Trade","type":"trade.Trade"}],
			"links":[{"from":"bid.Out.Bid","to":"bars.In.In"},{"from":"bars.Out.Out","to":"sma.In.In"},
			{"from":"sma.Out.Out","to":"cross.In.Fast"},
			{"from":"sma.Out.Out","to":"cross.In.Slow"},
			{"from":"tick.Out.Tick","to":"trade.In.Tick"},
			{"from":"cross.Out.Signal","to":"trade.In.Signal"}]}`)
		engine, err := synapse.NewEngine(registry, scheme)
		require.NoError(t, err)
		err = engine.Init(synapse.Init{Settings: robot.Settings{Timeframe: 5}})
		require.ErrorContains(t, err, "synapse.Engine.Init failed to init block 'trade'")
		require.ErrorContains(t, err, "unexpected <nil> terminal")
		require.ErrorContains(t, engine.Run(testTick(10, 1)), "engine is not initialized")
	}
	{
		engine, err := synapse.NewEngine(registry, testScheme(t, text))
		require.NoError(t, err)
		require.NoError(t, engine.Init(synapse.Init{Settings: robot.Settings{Timeframe: 5}}))
		defer engine.Free()
		second := uint64(0)
		require.Zero(t, testing.AllocsPerRun(1000, func() {
			second++
			require.NoError(t, engine.Run(testTick(second, synapse.Double(second%7))))
		}))
	}
}

func TestEngine_Replay(t *testing.T) {
	registry, err := NewRegistry()
	require.NoError(t, err)
	scheme := testScheme(t, `{"blocks":[
			{"id":"tick","block":"market.Tick","type":"market.Tick"},
			{"id":"samples","block":"cycles.Samples","type":"cycles.Samples",
			"conf":{"Samples":32,"Ticks":2,"Length":"0s","History":100}}],
			"links":[{"from":"tick.Out.Tick","to":"samples.In.Tick"}]}`)
	engine, err := synapse.NewEngine(registry, scheme)
	require.NoError(t, err)
	journal := &testJournal{}
	require.NoError(t, engine.Init(synapse.Init{Settings: robot.Settings{Timeframe: 5,
		Journal: journal}}))
	require.Equal(t, 64, engine.History())
	for second := range uint64(70) {
		require.NoError(t, engine.Replay(testTick(second, 1+synapse.Double(second)/100)))
	}
	engine.Primed(70)
	require.Equal(t, []string{"info: 70 ticks of the history taken: 32 of 32 samples of the " +
		"window are there"}, journal.lines)
	require.Zero(t, engine.History())
	block, _ := engine.Find("samples")
	window := &block.(*cycles.Samples).Out.Window
	require.True(t, window.Begun)
	require.Equal(t, uint64(35), window.Taken)
	require.Equal(t, 1.69, window.Samples.Last().Price)
	engine.Free()
	require.ErrorContains(t, engine.Replay(synapse.Tick{}), "synapse.Engine.Replay failed")
}

func TestEngine_State(t *testing.T) {
	registry, err := NewRegistry()
	require.NoError(t, err)
	engine, err := synapse.NewEngine(registry, testScheme(t, `{"blocks":[
			{"id":"bid","block":"market.Bid","type":"market.Bid"},
			{"id":"bars","block":"series.Bars","type":"series.Bars","conf":{"Capacity":4}},
			{"id":"sma","block":"average.SMA","type":"average.SMA","conf":{"Period":2}},
			{"id":"pane","block":"chart.Pane","type":"chart.Pane","conf":{"Title":"Average"}},
			{"id":"fourier","block":"transform.Fourier","type":"transform.Fourier",
			"conf":{"Waves":4}}],
			"links":[{"from":"bid.Out.Bid","to":"bars.In.In"},{"from":"bars.Out.Out","to":"sma.In.In"},
			{"from":"bars.Out.Out","to":"fourier.In.In"}]}`))
	require.NoError(t, err)
	state := engine.State()
	require.False(t, state.Ready)
	require.Nil(t, state.Time)
	require.Len(t, state.Ports, 5)
	require.Len(t, state.Blocks, 5)
	require.Equal(t, synapse.BlockState{Name: "bid", Class: "market.Bid",
		Conf: []synapse.ConfState{}, Inputs: []synapse.InputState{}}, state.Blocks[0])
	require.Equal(t, []string{"bars", "series.Bars"},
		[]string{state.Blocks[1].Name, state.Blocks[1].Class})
	require.Equal(t, []synapse.InputState{{Port: "In", From: "bid.Out.Bid"}},
		state.Blocks[1].Inputs)
	require.Contains(t, state.Blocks[1].Conf, synapse.ConfState{Name: "Capacity",
		Value: json.RawMessage("4")})
	require.Equal(t, []synapse.ConfState{{Name: "Title", Value: json.RawMessage(`"Average"`)}},
		state.Blocks[3].Conf)
	require.Contains(t, state.Blocks[4].Conf, synapse.ConfState{Name: "PeriodMin",
		Value: json.RawMessage(`"auto"`)})
	require.Equal(t, []synapse.InputState{{Port: "In", From: "bars.Out.Out"}},
		state.Blocks[4].Inputs)
	require.NoError(t, engine.Init(synapse.Init{Settings: robot.Settings{Timeframe: 5}}))
	require.NoError(t, engine.Run(testTick(10, 1)))
	ports := map[string]any{}
	for _, port := range engine.State().Ports {
		ports[port.Port] = port.Value
	}
	require.Equal(t, map[string]any{"Time": 10000.0, "Price": 1.0}, ports["bid.Out.Bid"])
	require.Equal(t, map[string]any{"length": 0, "capacity": 4, "pushed": uint64(0), "first": nil,
		"last": nil}, ports["bars.Out.Out"])
	require.Nil(t, ports["sma.Out.Out"])
	require.Equal(t, map[string]any{"Title": "Average"}, ports["pane.Out.Pane"])
	for index, second := range []uint64{15, 16, 20} {
		require.NoError(t, engine.Run(testTick(second, []synapse.Double{1.1, 1.2, 1.3}[index])))
	}
	state = engine.State()
	require.True(t, state.Ready)
	require.Equal(t, 20000.0, state.Time)
	for _, port := range state.Ports {
		ports[port.Port] = port.Value
	}
	require.Equal(t, map[string]any{"length": 2, "capacity": 4, "pushed": uint64(2),
		"first": map[string]any{"Time": 10000.0, "Price": 1.0},
		"last":  map[string]any{"Time": 15000.0, "Price": 1.2}}, ports["bars.Out.Out"])
	require.InDelta(t, 1.1, ports["sma.Out.Out"], 1e-12)
	waves := ports["fourier.Out.Out"].(map[string]any)
	require.Equal(t, 4, waves["length"])
	require.Contains(t, waves["last"], "Period")
	data, err := json.Marshal(state)
	require.NoError(t, err)
	require.Contains(t, string(data), `{"port":"bid.Out.Bid","value":{"Price":1.3,"Time":20000}}`)
	require.Contains(t, string(data), `{"name":"sma","class":"average.SMA","conf":[{"name":"Period",`+
		`"value":2}],"inputs":[{"port":"In","from":"bars.Out.Out"}]}`)
	engine.Free()
	require.Equal(t, 0, engine.State().Ports[1].Value.(map[string]any)["capacity"])
}

func TestHistory_Init(t *testing.T) {
	history, point := &series.History[synapse.Point]{}, testPoint(0, 1)
	require.NoError(t, synapse.ResetConf(history))
	init := &synapse.Init{}
	testCheck(t, history, "unexpected <nil> input 'In'")
	history.In.In, history.Conf.Capacity = &point, 1
	testCheck(t, history, "'Capacity': value (1) is less than 2")
	history.Conf.Capacity, history.Conf.Limit = 8, 4
	require.ErrorContains(t, history.Init(init), "invalid capacity (8) of the limit (4)")
	history.Conf.Capacity, history.Conf.Limit = 4, 1<<20
	require.NoError(t, history.Init(init))
	require.Equal(t, 4, history.Out.Out.Capacity())
	history.Free()
	require.Zero(t, history.Out.Out.Capacity())
	require.NoError(t, synapse.ResetConf(history))
	history.In.In = &point
	require.NoError(t, history.Init(init))
	require.Equal(t, 1024, history.Out.Out.Capacity())
	require.Equal(t, synapse.ArrayInfo{Span: quote.NewPeriod(600 * quote.MaxMicrosecond),
		Size: 1024}, history.Out.Out.Info())
	history.Conf.Limit = 512
	require.NoError(t, history.Init(init))
	require.Equal(t, 512, history.Out.Out.Capacity())
	history.Conf.Capacity, history.Conf.Limit = 1<<20, 0
	require.NoError(t, history.Init(init))
	require.Equal(t, 1<<20, history.Out.Out.Capacity())
}

func TestHistory_Run(t *testing.T) {
	init := &synapse.Init{}
	{
		history, point, chart := &series.History[synapse.Point]{}, synapse.Point{}, &testArea{}
		second := uint64(0)
		require.NoError(t, synapse.ResetConf(history))
		history.In.In, history.Conf.Span = &point, quote.NewPeriod(20*60*quote.MaxMicrosecond)
		require.NoError(t, history.Init(&synapse.Init{Name: "history1",
			Settings: robot.Settings{Chart: chart}}))
		require.Equal(t, []robot.Plot{{Key: "history1", Title: "history1 · 20m",
			Kind: robot.KindMark}}, chart.plots)
		for _, second := range []uint64{100, 700, 1500} {
			point = testPoint(second, 1)
			require.NoError(t, history.Run())
		}
		require.Equal(t, [][2]int64{{100000, 100000}, {700000, 100000}, {1500000, 300000}},
			chart.values)
		chart.values, second = make([][2]int64, 0, 1024), uint64(1500)
		require.Zero(t, testing.AllocsPerRun(1000, func() {
			second++
			point = testPoint(second, 1)
			_ = history.Run()
		}))
		history.Conf.Span = quote.NewPeriod(0)
		chart.plots = nil
		require.NoError(t, history.Init(&synapse.Init{Settings: robot.Settings{Chart: chart}}))
		require.Empty(t, chart.plots)
		require.NoError(t, history.Run())
		require.Len(t, chart.values, 1001)
		history.Conf.Span = quote.NewPeriod(9 * 86400 * quote.MaxMicrosecond)
		chart.plots = nil
		require.NoError(t, history.Init(&synapse.Init{Name: "history1",
			Settings: robot.Settings{Chart: chart}}))
		require.Equal(t, []robot.Plot{{Key: "history1", Title: "history1 · 1w2d",
			Kind: robot.KindMark}}, chart.plots)
	}
	{
		history, point := &series.History[synapse.Point]{}, synapse.Point{}
		require.NoError(t, synapse.ResetConf(history))
		history.In.In, history.Conf.Span, history.Conf.Capacity, history.Conf.Limit = &point,
			quote.NewPeriod(10*quote.MaxMicrosecond), 2, 16
		require.NoError(t, history.Init(init))
		for second := range uint64(21) {
			point = testPoint(second, synapse.Double(second))
			require.NoError(t, history.Run())
		}
		require.Equal(t, 11, history.Out.Out.Length())
		require.Equal(t, 16, history.Out.Out.Capacity())
		require.Equal(t, testPoint(10, 10), history.Out.Out.Get(0))
		require.Equal(t, uint64(21), history.Out.Out.Pushed())
		point = testPoint(35, 35)
		require.NoError(t, history.Run())
		require.Equal(t, []synapse.Point{testPoint(25, 20), testPoint(35, 35)},
			[]synapse.Point{history.Out.Out.Get(0), history.Out.Out.Get(1)})
		require.Equal(t, 2, history.Out.Out.Length())
		point = testPoint(36, 36)
		require.NoError(t, history.Run())
		require.Equal(t, testPoint(26, 20), history.Out.Out.Get(0))
	}
	{
		history, point, journal := &series.History[synapse.Point]{}, synapse.Point{},
			&testJournal{}
		require.NoError(t, synapse.ResetConf(history))
		history.In.In, history.Conf.Span, history.Conf.Capacity, history.Conf.Limit = &point,
			quote.NewPeriod(10*quote.MaxMicrosecond), 2, 4
		init.Settings.Journal = journal
		require.NoError(t, history.Init(init))
		for second := range uint64(8) {
			point = testPoint(second, synapse.Double(second))
			require.NoError(t, history.Run())
		}
		require.Equal(t, []string{"warning: 4 points of the history cover 4 s of the span of 10 " +
			"s: the oldest ones are dropped"}, journal.lines)
		require.Equal(t, 4, history.Out.Out.Length())
		require.Equal(t, testPoint(4, 4), history.Out.Out.Get(0))
		init.Settings.Journal = nil
	}
	{
		history, point := &series.History[synapse.Point]{}, synapse.Point{}
		require.NoError(t, synapse.ResetConf(history))
		history.In.In, history.Conf.Span, history.Conf.Capacity = &point, quote.Period{}, 3
		require.NoError(t, history.Init(init))
		for second := range uint64(5) {
			point = testPoint(second*100, synapse.Double(second))
			require.NoError(t, history.Run())
		}
		require.Equal(t, 3, history.Out.Out.Capacity())
		require.Equal(t, testPoint(200, 2), history.Out.Out.Get(0))
	}
	{
		history, tick := &series.History[synapse.Tick]{}, synapse.Tick{}
		require.NoError(t, synapse.ResetConf(history))
		history.In.In, history.Conf.Span = &tick, quote.NewPeriod(5*quote.MaxMicrosecond)
		require.NoError(t, history.Init(init))
		for _, second := range []uint64{0, 10} {
			tick = testTick(second, 1+synapse.Double(second))
			require.NoError(t, history.Run())
		}
		require.Equal(t, testTick(5, 1), history.Out.Out.Get(0))
		require.Equal(t, testTick(10, 11), history.Out.Out.Last())
	}
}

func TestLine_Run(t *testing.T) {
	line := &chart.Line{}
	tick := testTick(7, 1)
	testCheck(t, line, "unexpected <nil> input 'In'")
	value := synapse.Double(math.NaN())
	line.In.In = &value
	require.NoError(t, synapse.CheckBlock(line))
	require.NoError(t, line.Init(&synapse.Init{Tick: &tick}))
	require.NoError(t, line.Run())
	value = 2
	require.NoError(t, line.Run())
	target := &testChart{}
	line.Conf.Title = "Average"
	require.NoError(t, line.Init(&synapse.Init{Tick: &tick, Name: "line1",
		Settings: robot.Settings{Chart: target}}))
	require.Equal(t, []robot.Plot{{Key: "line1", Title: "Average", Format: robot.FormatPrice}},
		target.plots)
	for _, next := range []float64{math.NaN(), 2, 2, 3} {
		value, tick = synapse.Double(next), testTick(tick.Time.Microsecond()/1e6+1, 1)
		require.NoError(t, line.Run())
	}
	require.Equal(t, []int64{9000, 11000}, target.times)
	require.Equal(t, []float64{2, 3}, target.values)
	pane, target := synapse.Pane{Title: "Waves"}, &testChart{}
	line.In.Pane, line.Conf.Title = &pane, ""
	require.NoError(t, line.Init(&synapse.Init{Tick: &tick, Name: "line2",
		Settings: robot.Settings{Chart: target}}))
	require.Equal(t, []robot.Plot{{Key: "line2", Title: "line2", Pane: "Waves",
		Format: robot.FormatNumber}}, target.plots)
}

func TestLowpass_Init(t *testing.T) {
	tick, period := testTick(10, 1.1), synapse.Double(0)
	init := &synapse.Init{}
	window := testWindow(t, init, &tick)
	block := &cycles.Lowpass{}
	require.NoError(t, synapse.ResetConf(block))
	testCheck(t, block, "unexpected <nil> input 'Window'")
	block.In.Window, block.Conf.Family = &window.Out.Window, 4
	testCheck(t, block, "invalid cycles.Family (4)")
	block.Conf.Family = cycles.FamilyChebyshev
	require.NoError(t, synapse.CheckBlock(block))
	require.ErrorContains(t, block.Init(init), "unexpected <nil> input 'Period'")
	block.In.Period, block.Conf.Order = &period, 9
	testCheck(t, block, "'Order': value (9) is more than 8")
	block.Conf.Order, block.Conf.Glide = 2, 101
	testCheck(t, block, "'Glide': value (101) is more than 100")
	block.Conf.Glide = 0
	require.NoError(t, block.Init(init))
	require.True(t, math.IsNaN(float64(block.Out.Price)))
	for second := range uint64(80) {
		tick = testTick(second, 1.1+synapse.Double(math.Sin(float64(second)/5))/100)
		require.NoError(t, window.Run())
		if period = 0; second >= 64 {
			period = synapse.Double(12 + second%2*10)
		}
		require.NoError(t, block.Run())
	}
	require.True(t, block.Out.Line.Ready)
	require.Equal(t, 12.0, block.Out.Line.Period)
	require.Equal(t, block.Out.Line.Price, float64(block.Out.Price))
	block.Free()
	require.Equal(t, cycles.Line{}, block.Out.Line)
}

func TestMath_Init(t *testing.T) {
	init := &synapse.Init{}
	{
		var add blockmath.Add[synapse.Double, synapse.Double]
		require.ErrorContains(t, synapse.CheckBlock(&add), "unexpected <nil> input 'A'")
		var function blockmath.Function[synapse.Double]
		require.ErrorContains(t, synapse.CheckBlock(&function), "unexpected <nil> input 'In'")
		number := synapse.Double(1)
		function.In.In, function.Conf.Function = &number, blockmath.Formula(17)
		require.ErrorContains(t, function.Init(init), "invalid function (17)")
		require.ErrorContains(t, synapse.CheckBlock(&function), "invalid math.Formula (17)")
	}
	{
		var add blockmath.Add[synapse.Double, synapse.Array[synapse.Point]]
		number, series := synapse.Double(1), synapse.Array[synapse.Point]{}
		add.In.A, add.In.B = &number, &series
		require.NoError(t, synapse.CheckBlock(&add))
		require.ErrorContains(t, add.Init(init), "unexpected series 'B' for a number 'A'")
		var function blockmath.Function[synapse.Array[synapse.Point]]
		function.In.In = &series
		require.ErrorContains(t, function.Init(init), "failed to create result series")
	}
	{
		registry, err := NewRegistry()
		require.NoError(t, err)
		block, err := registry.Create("math.Pow[synapse.Array[quote.Point],quote.Double]")
		require.NoError(t, err)
		require.Equal(t, synapse.Double(2),
			block.(*blockmath.Pow[synapse.Array[synapse.Point], synapse.Double]).Conf.B)
		block, err = registry.Create("math.Function[synapse.Array[quote.Point]]")
		require.NoError(t, err)
		require.Equal(t, blockmath.FormulaAbs,
			block.(*blockmath.Function[synapse.Array[synapse.Point]]).Conf.Function)
		block, err = registry.Create("math.Const")
		require.NoError(t, err)
		constant := block.(*blockmath.Const)
		constant.Conf.Value = 3
		require.NoError(t, constant.Init(init))
		require.NoError(t, constant.Run())
		require.Equal(t, synapse.Double(3), constant.Out.Out)
	}
}

func TestMath_Numbers(t *testing.T) {
	registry, err := NewRegistry()
	require.NoError(t, err)
	{
		first, second := synapse.Double(7), synapse.Double(2)
		var linked, literal []float64
		for _, name := range []string{"Add", "Sub", "Mul", "Div", "Mod", "Pow", "Min", "Max"} {
			name = "math." + name + "[quote.Double,quote.Double]"
			linked = append(linked, testNumber(t, registry, name, &first, &second))
			literal = append(literal, testNumber(t, registry, name, &first))
		}
		require.Equal(t, []float64{9, 5, 14, 3.5, 1, 49, 2, 7}, linked)
		require.Equal(t, []float64{7, 7, 7, 7, 0, 49, 0, 7}, literal)
	}
	{
		value := synapse.Double(0.5)
		var results []float64
		for _, formula := range blockmath.FormulaNeg.Choices() {
			results = append(results, testFunction(t, registry, formula, &value))
		}
		require.InDeltaSlice(t, []float64{-0.5, 0.5, 1, math.Sqrt(0.5), math.Log(0.5),
			math.Log10(0.5), math.Exp(0.5), 0, 1, 1, 0, math.Sin(0.5), math.Cos(0.5), math.Tan(0.5),
			math.Asin(0.5), math.Acos(0.5), math.Atan(0.5)}, results, 1e-15)
		var signs []float64
		for _, next := range []float64{-3, 0, math.NaN()} {
			value = synapse.Double(next)
			signs = append(signs, testFunction(t, registry, "sign", &value))
		}
		require.Equal(t, []float64{-1, 0}, signs[:2])
		require.True(t, math.IsNaN(signs[2]))
	}
}

func TestMath_Series(t *testing.T) {
	init := &synapse.Init{}
	first, err := synapse.NewArray[synapse.Point](4)
	require.NoError(t, err)
	second, err := synapse.NewArray[synapse.Point](4)
	require.NoError(t, err)
	for index := range uint64(4) {
		first.Push(testPoint(index+1, synapse.Double(10*(index+1))))
	}
	{
		sub := &blockmath.Sub[synapse.Array[synapse.Point], synapse.Array[synapse.Point]]{}
		sub.In.A, sub.In.B = &first, &second
		first.SetInfo(synapse.ArrayInfo{Span: quote.NewPeriod(60000000), Size: 4})
		require.NoError(t, sub.Init(init))
		require.Equal(t, 4, sub.Out.Out.Capacity())
		require.Equal(t, first.Info(), sub.Out.Out.Info())
		require.NoError(t, sub.Run())
		require.Zero(t, sub.Out.Out.Length())
		second.Push(testPoint(2, 1))
		second.Push(testPoint(4, 3))
		require.NoError(t, sub.Run())
		require.Equal(t, []float64{9, 19, 29, 37}, testPoints(&sub.Out.Out))
		require.Equal(t, first.Last().Time, sub.Out.Out.Last().Time)
		version := sub.Out.Out.Version()
		require.NoError(t, sub.Run())
		require.Equal(t, version, sub.Out.Out.Version())
		sub.Free()
		require.Zero(t, sub.Out.Out.Capacity())
	}
	{
		source, err := synapse.NewArray[synapse.Point](2)
		require.NoError(t, err)
		add := &blockmath.Add[synapse.Array[synapse.Point], synapse.Double]{}
		add.In.A, add.Conf.B = &source, 1
		require.NoError(t, add.Init(init))
		require.NoError(t, source.Grow(4))
		for index := range uint64(4) {
			source.Push(testPoint(index, synapse.Double(index)))
		}
		require.NoError(t, add.Run())
		require.Equal(t, 4, add.Out.Out.Capacity())
		require.Equal(t, []float64{1, 2, 3, 4}, testPoints(&add.Out.Out))
	}
	{
		source, err := synapse.NewArray[synapse.Point](3)
		require.NoError(t, err)
		add := &blockmath.Add[synapse.Array[synapse.Point], synapse.Double]{}
		add.In.A, add.Conf.B = &source, 1
		require.NoError(t, add.Init(init))
		source.Push(testPoint(1, 1))
		source.Push(testPoint(2, 2))
		require.NoError(t, add.Run())
		require.Equal(t, []float64{2, 3}, testPoints(&add.Out.Out))
		pushed := add.Out.Out.Pushed()
		source.Push(testPoint(3, 3))
		source.Push(testPoint(4, 4))
		first := source.First()
		*first.Get() = testPoint(2, 5)
		require.NoError(t, add.Run())
		require.Equal(t, []float64{6, 4, 5}, testPoints(&add.Out.Out))
		require.Equal(t, pushed+2, add.Out.Out.Pushed())
		require.Equal(t, source.Get(0).Time, add.Out.Out.Get(0).Time)
		source.Reset()
		source.Push(testPoint(5, 7))
		require.NoError(t, add.Run())
		require.Equal(t, []float64{8}, testPoints(&add.Out.Out))
		require.Equal(t, uint64(1), add.Out.Out.Pushed())
	}
	{
		mul := &blockmath.Mul[synapse.Array[synapse.Point], synapse.Double]{}
		factor := synapse.Double(2)
		mul.In.A, mul.In.B = &first, &factor
		require.NoError(t, mul.Init(init))
		require.NoError(t, mul.Run())
		require.Equal(t, []float64{20, 40, 60, 80}, testPoints(&mul.Out.Out))
		version := mul.Out.Out.Version()
		require.NoError(t, mul.Run())
		require.Equal(t, version, mul.Out.Out.Version())
		factor = 3
		require.NoError(t, mul.Run())
		require.Equal(t, []float64{30, 60, 90, 120}, testPoints(&mul.Out.Out))
		half := &blockmath.Mul[synapse.Array[synapse.Point], synapse.Double]{}
		half.In.A, half.Conf.B = &first, 0.5
		require.NoError(t, half.Init(init))
		require.NoError(t, half.Run())
		require.Equal(t, []float64{5, 10, 15, 20}, testPoints(&half.Out.Out))
	}
	{
		neg := &blockmath.Function[synapse.Array[synapse.Point]]{}
		neg.In.In, neg.Conf.Function = &first, blockmath.FormulaNeg
		require.NoError(t, neg.Init(init))
		require.NoError(t, neg.Run())
		require.Equal(t, []float64{-10, -20, -30, -40}, testPoints(&neg.Out.Out))
		first.Push(testPoint(5, 50))
		require.NoError(t, neg.Run())
		require.Equal(t, []float64{-20, -30, -40, -50}, testPoints(&neg.Out.Out))
	}
}

func TestNewEngine_Errors(t *testing.T) {
	registry, err := NewRegistry()
	require.NoError(t, err)
	_, err = synapse.NewEngine(nil, synapse.Scheme{})
	require.ErrorContains(t, err, "synapse.NewEngine failed")
	require.ErrorContains(t, err, "unexpected <nil> registry")
	pair := `{"blocks":[{"id":"tick","block":"market.Tick","type":"market.Tick"},` +
		`{"id":"bars","block":"series.Bars","type":"series.Bars"}],"links":[`
	for _, item := range [][]string{
		{`{"blocks":[{"id":"a.b","block":"market.Bid"}]}`, "failed to check scheme"},
		{`{"blocks":[{"id":"bars","block":"series.Bars","type":"series.Bars"}]}`,
			"failed to check block 'bars'", "unexpected <nil> input 'In'"},
		{`{"blocks":[{"id":"sma","block":"average.SMA","type":"average.SMA","conf":{"Period":0}}]}`,
			"failed to check block 'sma'", "invalid configuration 'Period'",
			"value (0) is less than 1"},
		{`{"blocks":[{"id":"x","block":"none.None","type":"none.None"}]}`,
			"failed to create block 'x'", "unknown block 'none.None'"},
		{`{"blocks":[{"id":"x","block":"series.History"}]}`, "block has no type"},
		{`{"blocks":[{"id":"x","block":"average.SMA","type":"average.SMA","conf":{"Period":"x"}}]}`,
			"failed to decode configuration"},
		{pair + `{"from":"tick.Out.Tick","to":"bars.In.In"}]}`,
			"failed to link 'tick.Out.Tick' to 'bars.In.In'",
			"input 'Point' does not take 'Tick'"},
		{pair + `{"from":"tick.Out.Ask","to":"bars.In.In"}]}`,
			"block 'tick' has no port 'tick.Out.Ask'"},
		{pair + `{"from":"bars.Out.Out","to":"tick.In.In"}]}`, "block 'tick' has no ports 'In'"},
		{pair + `{"from":"tick.Out.Tick","to":"bars.In.Other"}]}`,
			"block 'bars' has no port 'bars.In.Other'"},
	} {
		_, err = synapse.NewEngine(registry, testScheme(t, item[0]))
		for _, text := range item[1:] {
			require.ErrorContains(t, err, text, item[0])
		}
	}
}

func TestNewRegistry_Blocks(t *testing.T) {
	{
		registry, err := NewRegistry()
		require.NoError(t, err)
		require.Len(t, registry.Classes(), 53)
		block, err := registry.Create("series.History[quote.Point]")
		require.NoError(t, err)
		history, ok := block.(*series.History[synapse.Point])
		require.True(t, ok)
		require.True(t, history.Conf.Capacity.Auto())
		require.Equal(t, uint64(600000000), history.Conf.Span.Microsecond())
	}
	{
		registry, err := NewRegistry()
		require.NoError(t, err)
		catalog, err := registry.Catalog()
		require.NoError(t, err)
		require.Len(t, catalog, 35)
		for _, block := range catalog {
			require.NotEmpty(t, block.Description, block.Name)
			require.LessOrEqual(t, len(block.Description), 130, block.Name)
			require.True(t, strings.HasSuffix(block.Description, "."), block.Name)
		}
		require.Equal(t, "The period of the first dip of the spectrum from the long waves, in seconds "+
			"(NaN while there is none).", catalog[11].Description)
		require.Equal(t, "market", catalog[0].Group)
		require.Equal(t, []string{"Bid", "Ask", "Tick"},
			[]string{catalog[0].Name, catalog[1].Name, catalog[2].Name})
		require.Empty(t, catalog[0].Variants[0].Conf)
		require.Empty(t, catalog[0].Variants[0].In)
		require.Equal(t, []string{"series", "History"}, []string{catalog[4].Group, catalog[4].Name})
		require.Len(t, catalog[4].Variants, 2)
		require.Equal(t, "series.History[quote.Point]", catalog[4].Variants[0].Type)
		require.Equal(t, "*"+catalog[0].Variants[0].Out[0].Type, catalog[4].Variants[0].In[0].Type)
		require.Equal(t, "*"+catalog[2].Variants[0].Out[0].Type, catalog[4].Variants[1].In[0].Type)
		require.Equal(t, []string{"series", "Bars"}, []string{catalog[3].Group, catalog[3].Name})
		require.Equal(t, "*"+catalog[0].Variants[0].Out[0].Type, catalog[3].Variants[0].In[0].Type)
		require.Equal(t, synapse.CatalogField{Name: "Timeframe", Type: "series.Timeframe",
			Kind: "int", Default: []byte(`"chart"`), Factory: []byte(`"chart"`),
			Choices: []string{"chart", "m1", "m5", "m15", "m30", "h1", "h4", "d1"}},
			catalog[3].Variants[0].Conf[0])
		require.Equal(t, []string{"average", "SMA"}, []string{catalog[5].Group, catalog[5].Name})
		require.Equal(t, "*"+catalog[3].Variants[0].Out[0].Type, catalog[5].Variants[0].In[0].Type)
		require.Equal(t, "transform", catalog[6].Group)
		require.Equal(t, "Fourier", catalog[6].Name)
		require.Equal(t, "Wavelet", catalog[7].Name)
		require.Equal(t, "*"+catalog[4].Variants[0].Out[0].Type, catalog[6].Variants[0].In[0].Type)
		require.Equal(t, synapse.CatalogField{Name: "Grid", Type: "transform.Grid", Kind: "int",
			Default: []byte(`"window"`), Factory: []byte(`"window"`),
			Choices: []string{"log", "window"}}, catalog[6].Variants[0].Conf[1])
		require.Equal(t, synapse.CatalogField{Name: "Trend", Type: "transform.Trend", Kind: "int",
			Default: []byte(`"ends"`), Factory: []byte(`"ends"`),
			Choices: []string{"mean", "ends", "fit"}}, catalog[6].Variants[0].Conf[4])
		require.Equal(t, synapse.CatalogField{Name: "PeriodMin", Type: "synapse.AutoPeriod",
			Kind: "struct", Default: []byte(`"auto"`), Factory: []byte(`"auto"`)},
			catalog[7].Variants[0].Conf[1])
		require.Equal(t, synapse.CatalogField{Name: "Waves", Type: "synapse.AutoCount",
			Kind: "int", Default: []byte(`"auto"`), Factory: []byte(`"auto"`),
			Min: []byte(`1`), Max: []byte(`1024`)}, catalog[7].Variants[0].Conf[0])
		require.Equal(t, []string{"mean", "fit"}, catalog[7].Variants[0].Conf[4].Choices)
		require.Equal(t, `"10m"`, string(catalog[4].Variants[1].Conf[0].Default))
		require.Equal(t, `"auto"`, string(catalog[4].Variants[1].Conf[1].Default))
		require.Equal(t, []string{"transform", "Hann", "Dip"}, []string{catalog[10].Group,
			catalog[10].Name, catalog[11].Name})
		require.Equal(t, "*"+catalog[6].Variants[0].Out[0].Type, catalog[10].Variants[0].In[0].Type)
		require.Equal(t, "*"+catalog[10].Variants[0].Out[0].Type, catalog[11].Variants[0].In[0].Type)
		require.Equal(t, []string{"transform", "Peak"}, []string{catalog[12].Group, catalog[12].Name})
		require.Equal(t, "*"+catalog[4].Variants[0].Out[0].Type, catalog[12].Variants[0].In[0].Type)
		require.Equal(t, []synapse.CatalogField{{Name: "Span", Type: "synapse.AutoPeriod",
			Kind: "struct", Default: []byte(`"auto"`), Factory: []byte(`"auto"`)}},
			catalog[12].Variants[0].Conf)
		require.Len(t, catalog[12].Variants[0].Out, 6)
		for index, name := range []string{"Max", "Min", "Mean", "Rise", "Fall", "Level"} {
			require.Equal(t, name, catalog[12].Variants[0].Out[index].Name)
		}
		require.Equal(t, "*"+catalog[11].Variants[0].Out[0].Type, catalog[8].Variants[0].In[1].Type)
		require.Equal(t, []string{"logic", "Cross"}, []string{catalog[13].Group, catalog[13].Name})
		require.Equal(t, "*"+catalog[5].Variants[0].Out[0].Type, catalog[13].Variants[0].In[1].Type)
		require.Equal(t, []string{"cycles", "Samples", "Dip", "Lowpass", "Noise"},
			[]string{catalog[14].Group, catalog[14].Name, catalog[15].Name, catalog[16].Name,
				catalog[17].Name})
		require.Equal(t, "*"+catalog[2].Variants[0].Out[0].Type, catalog[14].Variants[0].In[0].Type)
		require.Equal(t, synapse.CatalogField{Name: "Clock", Type: "cycles.Clock", Kind: "int",
			Default: []byte(`"clock"`), Factory: []byte(`"clock"`),
			Choices: []string{"clock", "number"}}, catalog[14].Variants[0].Conf[1])
		require.Equal(t, `"10m"`, string(catalog[14].Variants[0].Conf[2].Default))
		require.Equal(t, "*"+catalog[14].Variants[0].Out[0].Type, catalog[15].Variants[0].In[0].Type)
		require.Equal(t, []string{"fourier", "wavelets"}, catalog[15].Variants[0].Conf[0].Choices)
		require.Equal(t, "*"+catalog[15].Variants[0].Out[0].Type, catalog[16].Variants[0].In[1].Type)
		require.Equal(t, []string{"bessel", "butterworth", "chebyshev", "none"},
			catalog[16].Variants[0].Conf[0].Choices)
		require.Equal(t, "*"+catalog[15].Variants[0].Out[1].Type, catalog[17].Variants[0].In[1].Type)
		require.Equal(t, "*"+catalog[16].Variants[0].Out[0].Type, catalog[17].Variants[0].In[2].Type)
		require.Equal(t, synapse.CatalogField{Name: "Restore", Type: "bool", Kind: "bool",
			Default: []byte(`true`), Factory: []byte(`true`)}, catalog[17].Variants[0].Conf[1])
		require.Equal(t, []string{"trade", "Trade", "Trail", "Swing"}, []string{catalog[18].Group,
			catalog[18].Name, catalog[19].Name, catalog[20].Name})
		require.Equal(t, "*"+catalog[13].Variants[0].Out[0].Type, catalog[18].Variants[0].In[0].Type)
		require.Equal(t, "*"+catalog[2].Variants[0].Out[0].Type, catalog[18].Variants[0].In[1].Type)
		require.Equal(t, "*"+catalog[18].Variants[0].Out[0].Type, catalog[19].Variants[0].In[0].Type)
		require.Equal(t, "0.1", string(catalog[18].Variants[0].Conf[0].Default))
		require.Equal(t, "*"+catalog[16].Variants[0].Out[0].Type, catalog[20].Variants[0].In[1].Type)
		require.Equal(t, "*"+catalog[17].Variants[0].Out[0].Type, catalog[20].Variants[0].In[2].Type)
		require.Equal(t, []string{"breakout", "return"}, catalog[20].Variants[0].Conf[0].Choices)
		require.Equal(t, []string{"none", "fixed", "trailing"}, catalog[20].Variants[0].Conf[2].Choices)
		require.Equal(t, `"trailing"`, string(catalog[20].Variants[0].Conf[5].Default))
		require.Equal(t, []string{"inside", "opposite", "now"}, catalog[20].Variants[0].Conf[8].Choices)
		require.Equal(t, []string{"chart", "Spectrum"}, []string{catalog[34].Group, catalog[34].Name})
		require.Equal(t, "*"+catalog[6].Variants[0].Out[0].Type, catalog[34].Variants[0].In[0].Type)
		require.Equal(t, "*"+catalog[7].Variants[0].Out[0].Type, catalog[34].Variants[0].In[0].Type)
		require.Empty(t, catalog[34].Variants[0].Out)
		require.Len(t, catalog[34].Variants[0].Conf, 2)
		require.Equal(t, []string{"Shown", "true"}, []string{catalog[34].Variants[0].Conf[1].Name,
			string(catalog[34].Variants[0].Conf[1].Default)})
		require.Equal(t, []bool{false, true, true}, []bool{catalog[34].Variants[0].In[0].Optional,
			catalog[34].Variants[0].In[1].Optional, catalog[34].Variants[0].In[2].Optional})
		require.Equal(t, "*"+catalog[31].Variants[0].Out[0].Type, catalog[34].Variants[0].In[1].Type)
		require.Equal(t, "*"+catalog[15].Variants[0].Out[0].Type, catalog[34].Variants[0].In[2].Type)
		require.Equal(t, "Line", catalog[32].Name)
		require.Equal(t, "*"+catalog[5].Variants[0].Out[0].Type, catalog[32].Variants[0].In[0].Type)
		require.Equal(t, `""`, string(catalog[32].Variants[0].Conf[0].Factory))
		require.Equal(t, "*"+catalog[31].Variants[0].Out[0].Type, catalog[32].Variants[0].In[1].Type)
		require.Equal(t, []string{"chart", "Pane", "Line", "Curve", "Spectrum"},
			[]string{catalog[31].Group, catalog[31].Name, catalog[32].Name, catalog[33].Name,
				catalog[34].Name})
		require.Equal(t, "*"+catalog[9].Variants[0].Out[0].Type, catalog[33].Variants[0].In[0].Type)
		require.Equal(t, "*"+catalog[31].Variants[0].Out[0].Type, catalog[33].Variants[0].In[1].Type)
		require.Equal(t, []string{"transform", "Filter", "Restore"}, []string{catalog[8].Group,
			catalog[8].Name, catalog[9].Name})
		require.Equal(t, "*"+catalog[6].Variants[0].Out[0].Type, catalog[8].Variants[0].In[0].Type)
		require.Equal(t, []string{"lowpass", "highpass", "bandpass", "bandstop"},
			catalog[8].Variants[0].Conf[0].Choices)
		require.Equal(t, "*"+catalog[8].Variants[0].Out[0].Type, catalog[9].Variants[0].In[0].Type)
		require.Equal(t, "*"+catalog[4].Variants[0].Out[0].Type, catalog[9].Variants[0].In[1].Type)
		require.Equal(t, []string{"math", "Const", "Add", "Function"}, []string{catalog[21].Group,
			catalog[21].Name, catalog[22].Name, catalog[30].Name})
		require.Equal(t, []string{"math.Add[synapse.Array[quote.Point],quote.Double]",
			"math.Add[quote.Double,quote.Double]",
			"math.Add[synapse.Array[quote.Point],synapse.Array[quote.Point]]"},
			[]string{catalog[22].Variants[0].Type, catalog[22].Variants[1].Type,
				catalog[22].Variants[2].Type})
		require.Equal(t, "*"+catalog[4].Variants[0].Out[0].Type, catalog[22].Variants[0].In[0].Type)
		require.Equal(t, "*"+catalog[21].Variants[0].Out[0].Type, catalog[22].Variants[0].In[1].Type)
		require.Equal(t, "1", string(catalog[24].Variants[0].Conf[0].Default))
		require.Len(t, catalog[30].Variants, 2)
		require.Equal(t, `"abs"`, string(catalog[30].Variants[0].Conf[0].Default))
		require.Len(t, catalog[30].Variants[0].Conf[0].Choices, 17)
		require.Equal(t, "math.Function[quote.Double]", catalog[30].Variants[1].Type)
		block, err := registry.Create("transform.Wavelet")
		require.NoError(t, err)
		require.Equal(t, transform.TrendFit, block.(*transform.Wavelet).Conf.Trend)
	}
	{
		registry, err := synapse.NewRegistry()
		require.NoError(t, err)
		require.NoError(t, single(registry))
		require.ErrorContains(t, single(registry), "block 'series.Bars' is already registered")
	}
}

func TestNewRegistry_Defaults(t *testing.T) {
	registry, err := NewRegistry()
	require.NoError(t, err)
	var confs map[string]map[string]json.RawMessage
	require.NoError(t, defaults.Decode(&confs, "blocks"))
	names := map[string]bool{}
	for _, class := range registry.Classes() {
		conf, ok := class.FieldByName("Conf")
		if !ok || conf.Type.NumField() == 0 {
			continue
		}
		name, _, _ := strings.Cut(synapse.BlockName(class), "[")
		names[name] = true
		values, ok := confs[name]
		require.True(t, ok, name)
		require.Len(t, values, conf.Type.NumField(), name)
		block, err := registry.Create(synapse.BlockName(class))
		require.NoError(t, err)
		data, err := json.Marshal(reflect.ValueOf(block).Elem().FieldByName("Conf").Interface())
		require.NoError(t, err)
		expected, err := json.Marshal(values)
		require.NoError(t, err)
		require.JSONEq(t, string(expected), string(data), name)
	}
	require.Len(t, confs, len(names))
}

func TestNoise_Init(t *testing.T) {
	tick := testTick(10, 1.1)
	init := &synapse.Init{}
	window, spectrum, line := testWindow(t, init, &tick), cycles.Spectrum{}, cycles.Line{}
	block := &cycles.Noise{}
	require.NoError(t, synapse.ResetConf(block))
	testCheck(t, block, "unexpected <nil> input 'Window'")
	block.In.Window = &window.Out.Window
	testCheck(t, block, "unexpected <nil> input 'Spectrum'")
	block.In.Spectrum = &spectrum
	testCheck(t, block, "unexpected <nil> input 'Line'")
	block.In.Line, block.Conf.Band = &line, 101
	testCheck(t, block, "'Band': value (101) is more than 100")
	block.Conf.Band = 1.2
	chart := &testChart{}
	init.Settings.Chart, init.Name = chart, "noise"
	require.NoError(t, block.Init(init))
	require.True(t, block.Out.Band.On)
	require.Equal(t, []robot.Plot{{Key: "noise-upper", Title: "Upper level",
		Format: robot.FormatPrice, Fill: "noise-lower"}, {Key: "noise-lower", Title: "Lower level",
		Format: robot.FormatPrice}}, chart.plots)
	line.Plain = true
	require.NoError(t, block.Init(init))
	require.False(t, block.Out.Band.On)
	block.Free()
}

func TestPane_Init(t *testing.T) {
	pane := &chart.Pane{}
	require.NoError(t, synapse.CheckBlock(pane))
	require.NoError(t, pane.Init(&synapse.Init{Name: "pane1"}))
	require.Equal(t, "pane1", pane.Out.Pane.Title)
	pane.Conf.Title = "Waves"
	require.NoError(t, pane.Init(&synapse.Init{Name: "pane1"}))
	require.Equal(t, "Waves", pane.Out.Pane.Title)
	require.NoError(t, pane.Run())
}

func TestParseScheme_Broken(t *testing.T) {
	registry, err := NewRegistry()
	require.NoError(t, err)
	for _, item := range [][3]string{
		{"", "file", "file is empty"},
		{" \n", "file", "file is empty"},
		{"{\n  \"blocks\": [,]\n}", "line 2, column 14", "invalid JSON"},
		{`[1]`, "line 1, column 1", "not a scheme"},
		{`"x"`, "line 1, column 3", "not a scheme"},
		{`{"blocks":{}}`, "line 1, column 11", "'blocks' must be array"},
		{`{"blocks":[{"id":"a","x":"10"}]}`, "line 1, column 29", "'blocks.x' must be number"},
		{`{"blocks":[{"id":"a"},{"id":"b","x":true}]}`, "line 1, column 40",
			"'blocks.x' must be number"},
		{`{"links":[{"from":"a"},{"from":1}]}`, "line 1, column 32", "'links.from' must be string"},
		{`{"blocks":`, "line 1, column 10", "invalid JSON"},
	} {
		file := synapse.ParseScheme(registry, []byte(item[0]))
		require.Nil(t, file.Scheme, item[0])
		testProblems(t, file.Problems, [][]string{item[1:]})
	}
	file := synapse.ParseScheme(nil, []byte(`{}`))
	require.Nil(t, file.Scheme)
	testProblems(t, file.Problems, [][]string{{"file", "unexpected <nil> registry"}})
	data, err := json.Marshal(synapse.ParseScheme(registry, []byte(`null`)))
	require.NoError(t, err)
	require.Equal(t, `{"scheme":{"blocks":[],"links":[]},"problems":[]}`, string(data))
}

func TestParseScheme_Problems(t *testing.T) {
	registry, err := NewRegistry()
	require.NoError(t, err)
	{
		data := "\xef\xbb\xbf" + `{"blocks":[
			{"id":"bid","block":"market.Bid","type":"market.Bid","x":10,"y":20},
			{"id":"bars","block":"series.Bars","type":"series.Bars","conf":{"Capacity":16}}],
			"links":[{"from":"bid.Out.Bid","to":"bars.In.In"}]}`
		file := synapse.ParseScheme(registry, []byte(data))
		require.Empty(t, file.Problems)
		require.Len(t, file.Scheme.Blocks, 2)
		require.Equal(t, 20.0, file.Scheme.Blocks[0].Y)
		require.JSONEq(t, `{"Capacity":16}`, string(file.Scheme.Blocks[1].Conf))
		require.Equal(t, []synapse.SchemeLink{{From: "bid.Out.Bid", To: "bars.In.In"}},
			file.Scheme.Links)
	}
	{
		data := `{"name":"x","blocks":[
			{"id":"","block":"market.Bid"},
			{"id":"bid","block":"market.Bid","type":"market.Bid"},
			{"id":"bid","block":"market.Ask","type":"market.Ask"},
			{"id":"empty"},
			{"id":"abs","block":"math.Abs","type":"math.Abs"},
			{"id":"odd","block":"average.SMA","type":"average.EMA"},
			{"id":"sma","block":"average.SMA","type":"average.SMA","conf":{"Period":0,"Length":3}},
			{"id":"bad","block":"average.SMA","type":"average.SMA","conf":{"Period":"x"}},
			{"id":"tick","block":"market.Tick","type":"market.Tick"},
			{"id":"bars","block":"series.Bars","type":"series.Bars"},
			{"id":"history","block":"series.History"}],
			"links":[{"from":"bid.Out.Bid","to":"bars.In.In"},
			{"from":"tick.Out.Tick","to":"sma.In.In"},
			{"from":"bid.Out.Bid","to":"bars.In.In"},
			{"from":"abs.Out.Out","to":"sma.In.In"},
			{"from":"gone.Out.Out","to":"sma.In.In"},
			{"from":"bid.Out","to":"bad.In.In"},
			{"from":"bid.Out.Bid","to":"history.In.In"},
			{"from":"bars.Out.Out","to":"sma.In.In"}]}`
		file := synapse.ParseScheme(registry, []byte(data))
		testProblems(t, file.Problems, [][]string{
			{"file", "unknown field 'name'"},
			{"block 1", "invalid identity ''", "the block is dropped"},
			{"block 3", "identity 'bid' is taken", "the block is dropped"},
			{"block 4", "block 'empty' has no name", "it is dropped"},
			{"block 'abs'", "unknown block 'math.Abs'"},
			{"block 'odd'", "unknown type 'average.EMA'"},
			{"block 'sma'", "unknown setting 'Length'"},
			{"block 'sma'", "invalid configuration 'Period'", "value (0) is less than 1"},
			{"block 'bad'", "invalid configuration", "'Period' must be number"},
			{"link 'tick.Out.Tick' → 'sma.In.In'", "does not take 'Tick'",
				"the link is dropped"},
			{"link 'bid.Out.Bid' → 'bars.In.In'", "input 'bars.In.In' has a link already",
				"the link is dropped"},
			{"link 'abs.Out.Out' → 'sma.In.In'", "block 'abs' (math.Abs) is missing",
				"the link is dropped"},
			{"link 'gone.Out.Out' → 'sma.In.In'", "unknown block 'gone'", "the link is dropped"},
			{"link 'bid.Out' → 'bad.In.In'", "invalid port 'bid.Out'", "the link is dropped"},
		})
		identities := []string{}
		for _, block := range file.Scheme.Blocks {
			identities = append(identities, block.ID)
		}
		require.Equal(t, []string{"bid", "abs", "odd", "sma", "bad", "tick", "bars", "history"},
			identities)
		require.Equal(t, []synapse.SchemeLink{{From: "bid.Out.Bid", To: "bars.In.In"},
			{From: "bid.Out.Bid", To: "history.In.In"}, {From: "bars.Out.Out", To: "sma.In.In"}},
			file.Scheme.Links)
		require.NoError(t, file.Scheme.Check())
	}
	{
		function := `"block":"math.Function","type":"math.Function[quote.Double]"`
		data := `{"blocks":[{"id":"f1",` + function + `},{"id":"f2",` + function + `}],` +
			`"links":[{"from":"f1.Out.Out","to":"f2.In.In"},{"from":"f2.Out.Out","to":"f1.In.In"}]}`
		file := synapse.ParseScheme(registry, []byte(data))
		testProblems(t, file.Problems, [][]string{{"scheme", "loop through block 'f1'"}})
		require.Len(t, file.Scheme.Links, 2)
	}
}

func TestParseScheme_Samples(t *testing.T) {
	registry, err := NewRegistry()
	require.NoError(t, err)
	paths, err := filepath.Glob("../../../docs/scheme_samples/*" + synapse.SchemeFileExtension)
	require.NoError(t, err)
	require.NotEmpty(t, paths)
	for _, path := range paths {
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		file := synapse.ParseScheme(registry, data)
		require.NotNil(t, file.Scheme, path)
		require.Empty(t, file.Problems, path)
		engine, err := synapse.NewEngine(registry, *file.Scheme)
		require.NoError(t, err, path)
		require.NoError(t, engine.Init(synapse.Init{Settings: robot.Settings{Timeframe: 5,
			Chart: &testPicture{}}}), path)
		for second := range uint64(120) {
			require.NoError(t, engine.Run(testTick(second, 1+synapse.Double(second%7)/1000)), path)
		}
		engine.Free()
	}
	price := func(seconds float64, slow, fast float64) float64 {
		return 1.1 + 0.0002*seconds/600 + slow*0.001*math.Sin(2*math.Pi*seconds/300+0.7) +
			fast*0.0003*math.Sin(2*math.Pi*seconds/20+1.3)
	}
	gain := func(period float64) float64 {
		return 1 / math.Sqrt(1+math.Pow(60/period, 4))
	}
	for _, delay := range []bool{false, true} {
		data, err := os.ReadFile("../../../docs/scheme_samples/wavelet-filter.msh")
		require.NoError(t, err)
		scheme := *synapse.ParseScheme(registry, data).Scheme
		if delay {
			scheme = testConf(t, scheme, "restore", `{"Delay":true}`)
		}
		engine, err := synapse.NewEngine(registry, scheme)
		require.NoError(t, err)
		picture := &testPicture{}
		require.NoError(t, engine.Init(synapse.Init{Settings: robot.Settings{Timeframe: 5,
			Chart: picture}}))
		defer engine.Free()
		panes := make([]string, 0, len(picture.plots))
		for _, plot := range picture.plots {
			panes = append(panes, plot.Pane)
		}
		require.ElementsMatch(t, []string{"", "Waves", "Waves"}, panes)
		block, _ := engine.Find("restore")
		restored := &block.(*transform.Restore).Out.Out
		worst, sum, count := 0.0, 0.0, 0
		for second := range uint64(3600) {
			require.NoError(t, engine.Run(testTick(second, synapse.Double(price(float64(second), 1,
				1)))))
			if last := restored.Last(); second >= 1800 {
				seconds := float64(last.Time.Microsecond()) / 1e6
				lag := map[bool]float64{false: 0, true: 16.85}[delay]
				require.InDelta(t, float64(second)-lag, seconds, 0.01)
				miss := float64(last.Price) - price(seconds, gain(300), gain(20))
				worst, sum, count = max(worst, math.Abs(miss)), sum+miss*miss, count+1
			}
		}
		limits := map[bool][2]float64{false: {0.00035, 0.00017}, true: {0.00002, 0.00001}}[delay]
		require.Less(t, worst, limits[0])
		require.Less(t, math.Sqrt(sum/float64(count)), limits[1])
		stretch := func(size int) float64 {
			for index := len(picture.shapes) - 1; index >= 0; index-- {
				if shape := picture.shapes[index]; len(shape) == size {
					return shape[size-1]
				}
			}
			return 0
		}
		require.Equal(t, 600000.0, stretch(4))
		require.Equal(t, stretch(4), stretch(1))
	}
	for _, pass := range []string{`{"Period":"1m"}`, `{"Period":"0s"}`,
		`{"Period":"0s","Detail":false}`} {
		data, err := os.ReadFile("../../../docs/scheme_samples/fourier-filter.msh")
		require.NoError(t, err)
		scheme := *synapse.ParseScheme(registry, data).Scheme
		scheme = testConf(t, scheme, "filter", pass)
		if strings.Contains(pass, "Detail") {
			scheme = testConf(t, scheme, "restore", `{"Detail":false}`)
		}
		engine, err := synapse.NewEngine(registry, scheme)
		require.NoError(t, err)
		picture := &testPicture{}
		require.NoError(t, engine.Init(synapse.Init{Settings: robot.Settings{Timeframe: 5,
			Chart: picture}}))
		defer engine.Free()
		panes := make([]string, 0, len(picture.plots))
		for _, plot := range picture.plots {
			panes = append(panes, plot.Pane)
		}
		require.ElementsMatch(t, []string{"", "Spectrum", "Spectrum"}, panes)
		block, _ := engine.Find("restore")
		restored := &block.(*transform.Restore).Out.Out
		for second := range uint64(1800) {
			require.NoError(t, engine.Run(testTick(second, synapse.Double(price(float64(second), 1,
				1)))))
		}
		require.Equal(t, uint64(1799), restored.Last().Time.Microsecond()/quote.MaxMicrosecond)
		require.Equal(t, uint64(1199), restored.Get(0).Time.Microsecond()/quote.MaxMicrosecond)
		middle, last := 0.0, 0.0
		for index := range restored.Length() {
			point := restored.Get(index)
			seconds := float64(point.Time.Microsecond()) / 1e6
			truth := price(math.Floor(seconds), 1, 1)
			if strings.Contains(pass, "1m") {
				truth = price(seconds, gain(300), gain(20))
			}
			if miss := math.Abs(float64(point.Price) - truth); seconds > 1300 && seconds < 1700 {
				middle = max(middle, miss)
			} else if index == restored.Length()-1 {
				last = miss
			}
		}
		limits := map[string][2]float64{`{"Period":"1m"}`: {0.00002, 0.00002},
			`{"Period":"0s"}`: {1e-12, 1e-12}, `{"Period":"0s","Detail":false}`: {0.00007, 0.00005}}
		require.Less(t, middle, limits[pass][0])
		require.Less(t, last, limits[pass][1])
	}
	{
		data, err := os.ReadFile("../../../docs/scheme_samples/wavelet-restore.msh")
		require.NoError(t, err)
		engine, err := synapse.NewEngine(registry, *synapse.ParseScheme(registry, data).Scheme)
		require.NoError(t, err)
		picture := &testPicture{}
		require.NoError(t, engine.Init(synapse.Init{Settings: robot.Settings{Timeframe: 5,
			Chart: picture}}))
		defer engine.Free()
		panes := make([]string, 0, len(picture.plots))
		for _, plot := range picture.plots {
			panes = append(panes, plot.Pane)
		}
		require.ElementsMatch(t, []string{"Wavelet", ""}, panes)
		block, _ := engine.Find("restore")
		restored := &block.(*transform.Restore).Out.Out
		price := func(second uint64) float64 {
			seconds := float64(second)
			return 1.1 + 0.0002*seconds/600 + 0.0004*math.Sin(2*math.Pi*seconds/600+0.3) +
				0.0003*math.Sin(2*math.Pi*seconds/90+1.1) + 0.0001*math.Sin(2*math.Pi*seconds/20+0.7)
		}
		for second := range uint64(3600) {
			require.NoError(t, engine.Run(testTick(second, synapse.Double(price(second)))))
		}
		worst, sum := 0.0, 0.0
		for iterator := restored.First(); iterator.Valid(); iterator.Next() {
			point := iterator.Get()
			miss := float64(point.Price) - price(point.Time.Microsecond()/quote.MaxMicrosecond-1)
			worst, sum = max(worst, math.Abs(miss)), sum+miss*miss
		}
		require.Equal(t, 1201, restored.Length())
		require.Equal(t, uint64(2399), restored.Get(0).Time.Microsecond()/quote.MaxMicrosecond)
		require.Less(t, worst, 0.00004)
		require.Less(t, math.Sqrt(sum/float64(restored.Length())), 0.00002)
	}
	{
		data, err := os.ReadFile("../../../docs/scheme_samples/noise-peaks.msh")
		require.NoError(t, err)
		engine, err := synapse.NewEngine(registry, *synapse.ParseScheme(registry, data).Scheme)
		require.NoError(t, err)
		picture := &testPicture{}
		require.NoError(t, engine.Init(synapse.Init{Settings: robot.Settings{Timeframe: 5,
			Chart: picture}}))
		defer engine.Free()
		panes := make([]string, 0, len(picture.plots))
		for _, plot := range picture.plots {
			panes = append(panes, plot.Pane)
		}
		require.ElementsMatch(t, []string{"", "", "", "Noise"}, panes)
		find := func(id string) synapse.Block {
			block, ok := engine.Find(id)
			require.True(t, ok, id)
			return block
		}
		restored := &find("restore").(*transform.Restore).Out.Out
		peak := find("peak").(*transform.Peak)
		upper := &find("upper").(*blockmath.Add[synapse.Array[synapse.Point], synapse.Double]).Out.Out
		lower := &find("lower").(*blockmath.Sub[synapse.Array[synapse.Point], synapse.Double]).Out.Out
		for second := range uint64(1800) {
			require.NoError(t, engine.Run(testTick(second, synapse.Double(price(float64(second), 1,
				1)))))
		}
		noise := 0.0003 * (1 - gain(20))
		require.InDelta(t, 0, float64(peak.Out.Mean), 0.000002)
		require.InDelta(t, noise, float64(peak.Out.Rise), 0.00003)
		require.InDelta(t, noise, float64(peak.Out.Fall), 0.00003)
		require.Equal(t, max(peak.Out.Rise, peak.Out.Fall), peak.Out.Level)
		require.InDelta(t, float64(peak.Out.Max-peak.Out.Min), float64(peak.Out.Rise+peak.Out.Fall),
			1e-12)
		require.InDelta(t, float64(restored.Last().Price+peak.Out.Rise), float64(upper.Last().Price),
			1e-12)
		require.InDelta(t, float64(restored.Last().Price-peak.Out.Fall), float64(lower.Last().Price),
			1e-12)
	}
}

func TestSMA_Run(t *testing.T) {
	sma := &average.SMA{}
	require.NoError(t, synapse.ResetConf(sma))
	require.Equal(t, 12, sma.Conf.Period)
	testCheck(t, sma, "unexpected <nil> input 'In'")
	input, err := synapse.NewArray[synapse.Point](4)
	require.NoError(t, err)
	sma.In.In, sma.Conf.Period = &input, 0
	testCheck(t, sma, "'Period': value (0) is less than 1")
	sma.Conf.Period = 3
	require.NoError(t, sma.Init(&synapse.Init{}))
	require.True(t, math.IsNaN(float64(sma.Out.Out)))
	outputs := []float64{}
	for _, values := range [][]synapse.Double{{1, 2}, {}, {3}, {4, 5, 6}, {9}} {
		for _, value := range values {
			input.Push(synapse.Point{Price: value})
		}
		require.NoError(t, sma.Run())
		outputs = append(outputs, float64(sma.Out.Out))
	}
	require.True(t, math.IsNaN(outputs[0]) && math.IsNaN(outputs[1]))
	require.InDeltaSlice(t, []float64{2, 5, 20.0 / 3}, outputs[2:], 1e-12)
	input.Reset()
	input.Push(synapse.Point{Price: 1})
	require.NoError(t, sma.Run())
	require.True(t, math.IsNaN(float64(sma.Out.Out)))
	for _, value := range []synapse.Double{2, 6} {
		input.Push(synapse.Point{Price: value})
		require.NoError(t, sma.Run())
	}
	require.Equal(t, synapse.Double(3), sma.Out.Out)
}

func TestSamples_Init(t *testing.T) {
	tick := testTick(10, 1.1)
	journal := &testJournal{}
	init := &synapse.Init{Settings: robot.Settings{
		Timeframe: 5, Journal: journal}}
	block := &cycles.Samples{}
	require.NoError(t, synapse.ResetConf(block))
	testCheck(t, block, "unexpected <nil> input 'Tick'")
	block.In.Tick, block.Conf.Samples = &tick, 16
	testCheck(t, block, "'Samples': value (16) is less than 32")
	block.Conf.Samples, block.Conf.Length = 32, quote.NewPeriod(400*86400*quote.MaxMicrosecond)
	require.ErrorContains(t, block.Init(init), "invalid window")
	block.Conf.Length, block.Conf.Ticks = quote.NewPeriod(60*quote.MaxMicrosecond), 0
	require.ErrorContains(t, block.Init(init), "window of 60 s holds less than 32 bars of 5 s")
	block.Conf.Ticks, block.Conf.Least = 1, 0
	testCheck(t, block, "'Least': value (0) is less than 1")
	block.Conf.Least, block.Conf.Ticks = 100, -1
	testCheck(t, block, "'Ticks': value (-1) is less than 0")
	block.Conf.Ticks, block.Conf.Clock = 1, 2
	testCheck(t, block, "invalid cycles.Clock (2)")
	block.Conf.Clock, block.Conf.History = cycles.ClockTime, -1
	testCheck(t, block, "'History': value (-1) is less than 0")
	block.Conf.History = 0
	require.NoError(t, block.Init(init))
	require.Zero(t, block.History())
	for second := range uint64(40) {
		tick = testTick(second+1, 1.1)
		require.NoError(t, block.Run())
	}
	window := &block.Out.Window
	require.Equal(t, int64(31000), window.Reach)
	require.True(t, window.Short)
	require.True(t, window.Begun)
	require.Equal(t, []string{"warning: 32 samples cover 31 s of the window of 60 s: more " +
		"samples or more ticks per sample make it whole"}, journal.lines)
	block.Primed(5)
	require.Equal(t, "info: 5 ticks of the history taken: the window covers 31 of 60 s, 32 samples",
		journal.lines[1])
	block.Conf.Ticks, block.Conf.Length, block.Conf.History = 0, quote.NewPeriod(0), 50
	require.NoError(t, block.Init(&synapse.Init{Settings: robot.Settings{
		Timeframe: 5}}))
	require.Equal(t, 50, block.History())
	for second := range uint64(21) {
		tick = testTick(second, 1+synapse.Double(second)/100)
		require.NoError(t, block.Run())
	}
	require.Equal(t, uint64(4), block.Out.Window.Taken)
	require.Equal(t, 1.19, block.Out.Window.Samples.Last().Price)
	block.Free()
}

func TestSpectrum_Run(t *testing.T) {
	tick := testTick(10, 1)
	waves, err := synapse.NewArray[synapse.Wave](4)
	require.NoError(t, err)
	spectrum := &chart.Spectrum{}
	require.NoError(t, synapse.ResetConf(spectrum))
	spectrum.In.In = &waves
	require.NoError(t, synapse.CheckBlock(spectrum))
	target, period := &testPicture{}, synapse.Double(20)
	spectrum.In.Period = &period
	require.NoError(t, spectrum.Init(&synapse.Init{Tick: &tick, Name: "spectrum1",
		Settings: robot.Settings{Chart: target}}))
	require.Equal(t, []robot.Plot{{Key: "spectrum1", Title: "spectrum1", Pane: "spectrum1",
		Unit: "seconds"}}, target.plots)
	waves.Push(synapse.Wave{Period: quote.NewPeriod(10000000), Value: 3 + 4i})
	require.NoError(t, spectrum.Run())
	waves.Push(synapse.Wave{Period: quote.NewPeriod(40000000), Value: 1})
	require.NoError(t, spectrum.Run())
	require.NoError(t, spectrum.Run())
	period = 0
	waves.Reset()
	waves.Push(synapse.Wave{Period: quote.NewPeriod(40000000), Value: 2})
	waves.Push(synapse.Wave{Period: quote.NewPeriod(10000000), Value: 1i})
	require.NoError(t, spectrum.Run())
	waves.Reset()
	waves.Push(synapse.Wave{Period: quote.NewPeriod(10000000), Value: 2})
	waves.Push(synapse.Wave{Period: quote.NewPeriod(10000000), Value: 1})
	require.NoError(t, spectrum.Run())
	require.Equal(t, [][]float64{{1, 5}, {2, 1}}, target.pictures)
	require.Equal(t, [][]float64{{4, 40, 20, 40000}, {4, 40, 0, 40000}}, target.shapes)
	require.Equal(t, []int64{10000, 10000}, target.times)
	waves.Reset()
	for index, value := range []complex128{3, 2, 1} {
		waves.Push(synapse.Wave{Period: quote.NewPeriod(12000000 / uint64(3-index)),
			Value: value})
	}
	require.NoError(t, spectrum.Run())
	require.Len(t, target.pictures[2], 17)
	require.Equal(t, []float64{1, 3}, []float64{target.pictures[2][0], target.pictures[2][16]})
	require.InDelta(t, 1+math.Log(3)/2/math.Log(2), target.pictures[2][8], 1e-12)
	require.Equal(t, []float64{3, 12, 0, 12000}, target.shapes[2])
	pane, target := synapse.Pane{Title: "Waves"}, &testPicture{}
	spectrum.In.Pane, spectrum.Conf.Title = &pane, "Amplitude"
	require.NoError(t, spectrum.Init(&synapse.Init{Tick: &tick, Name: "spectrum2",
		Settings: robot.Settings{Chart: target}}))
	require.Equal(t, []robot.Plot{{Key: "spectrum2", Title: "Amplitude", Pane: "Waves",
		Unit: "seconds"}}, target.plots)
}

func TestSwing_Init(t *testing.T) {
	tick, line, band := testTick(10, 1.1), cycles.Line{Ready: true}, cycles.Band{}
	server := testServer(t, "EURUSD")
	init := &synapse.Init{API: server, Settings: robot.Settings{Symbol: "EURUSD", Magic: 3}}
	block := &trade.Swing{}
	require.NoError(t, synapse.ResetConf(block))
	testCheck(t, block, "unexpected <nil> input 'Tick'")
	block.In.Tick = &tick
	testCheck(t, block, "unexpected <nil> input 'Line'")
	block.In.Line, block.Conf.Lots = &line, 0
	testCheck(t, block, "'Lots': value (0) is less than 0.01")
	block.Conf.Lots, block.Conf.Stop = 0.1, -1
	testCheck(t, block, "'Stop': value (-1) is less than 0")
	block.Conf.Stop, block.Conf.Entry = 100, 2
	testCheck(t, block, "invalid trade.Entry (2)")
	block.Conf.Entry, block.Conf.Stops = trade.EntryReturn, 3
	testCheck(t, block, "invalid trade.Exit (3)")
	block.Conf.Stops, block.Conf.Takes = trade.ExitFixed, 3
	testCheck(t, block, "invalid trade.Exit (3)")
	block.Conf.Takes, block.Conf.Again = trade.ExitFixed, 3
	testCheck(t, block, "invalid trade.Again (3)")
	block.Conf.Again, block.Conf.Guard = trade.AgainNow, -1
	testCheck(t, block, "'Guard': value (-1) is less than 0")
	block.Conf.Guard, block.Conf.Take = 0.5, -1
	testCheck(t, block, "'Take': value (-1) is less than 0")
	block.Conf.Take, block.Conf.Back = 2, -1
	testCheck(t, block, "'Back': value (-1) is less than 0")
	block.Conf.Back = 0.25
	require.NoError(t, synapse.CheckBlock(block))
	require.ErrorContains(t, block.Init(&synapse.Init{}), "unexpected <nil> terminal")
	require.ErrorContains(t, block.Init(&synapse.Init{API: testServer(t, "GBPUSD"),
		Settings: robot.Settings{Symbol: "EURUSD"}}), "symbol EURUSD is not available")
	require.NoError(t, block.Init(init))
	require.Zero(t, block.History())
	block.Primed(0)
	require.NoError(t, server.Tick("EURUSD", &types.MqlTick{Time: 10, Bid: 1.1, Ask: 1.1001}))
	line.Turn = 1
	require.NoError(t, block.Run())
	require.Equal(t, synapse.Int(1), block.Out.Position.Side)
	require.Equal(t, synapse.Double(1.099), block.Out.Position.Sl)
	line.Turn = -1
	require.NoError(t, block.Run())
	require.Equal(t, synapse.Int(-1), block.Out.Position.Side)
	block.In.Band, band.On = &band, true
	require.NoError(t, block.Init(init))
	band.Gated, band.Above, band.Below, band.Rise, band.Fall = true, 0.001, 0.001, 0.002, 0.002
	line.Price, line.Turn, tick = 1.1, 0, testTick(11, 1.098)
	require.NoError(t, block.Run())
	require.Equal(t, synapse.Int(1), block.Out.Position.Side)
	block.Free()
	require.Equal(t, trade.Position{}, block.Out.Position)
}

func TestTrade_Init(t *testing.T) {
	signal, tick, position := synapse.Int(0), testTick(10, 1.1), trade.Position{}
	server := testServer(t, "EURUSD")
	init := &synapse.Init{API: server, Settings: robot.Settings{Symbol: "EURUSD", Magic: 3}}
	{
		block := &trade.Trade{}
		require.NoError(t, synapse.ResetConf(block))
		testCheck(t, block, "unexpected <nil> input 'Signal'")
		block.In.Signal = &signal
		testCheck(t, block, "unexpected <nil> input 'Tick'")
		block.In.Tick, block.Conf.Lots = &tick, 0
		testCheck(t, block, "'Lots': value (0) is less than 0.01")
		block.Conf.Lots, block.Conf.Take = 0.1, -1
		testCheck(t, block, "'Take': value (-1) is less than 0")
		block.Conf.Take = 700
		require.ErrorContains(t, block.Init(&synapse.Init{}), "unexpected <nil> terminal")
		require.ErrorContains(t, block.Init(&synapse.Init{API: testServer(t, "GBPUSD"),
			Settings: robot.Settings{Symbol: "EURUSD"}}), "symbol EURUSD is not available")
		require.NoError(t, block.Init(init))
		require.NoError(t, server.Tick("EURUSD", &types.MqlTick{Time: 10, Bid: 1.1, Ask: 1.1001}))
		require.NoError(t, block.Run())
		require.Equal(t, trade.Position{}, block.Out.Position)
		signal = -1
		require.NoError(t, block.Run())
		require.Equal(t, synapse.Int(-1), block.Out.Position.Side)
		require.Equal(t, synapse.Double(1.1), block.Out.Position.Open)
		require.Equal(t, synapse.Double(1.1036), block.Out.Position.Sl)
		position = block.Out.Position
		signal = 1
		require.NoError(t, block.Run())
		require.Equal(t, synapse.Int(1), block.Out.Position.Side)
		require.NotEqual(t, position.Ticket, block.Out.Position.Ticket)
		block.Free()
		require.Equal(t, trade.Position{}, block.Out.Position)
	}
	{
		block := &trade.Trail{}
		require.NoError(t, synapse.ResetConf(block))
		require.Equal(t, synapse.Double(200), block.Conf.Trail)
		testCheck(t, block, "unexpected <nil> input 'Position'")
		block.In.Position = &position
		testCheck(t, block, "unexpected <nil> input 'Tick'")
		block.In.Tick, block.Conf.Trail = &tick, -1
		testCheck(t, block, "'Trail': value (-1) is less than 0")
		block.Conf.Trail = 20
		require.ErrorContains(t, block.Init(&synapse.Init{}), "unexpected <nil> terminal")
		require.NoError(t, block.Init(init))
		position = trade.Position{}
		require.NoError(t, block.Run())
		position = trade.Position{Ticket: 99, Side: 1, Open: 1.0, Sl: 0.99}
		tick = testTick(11, 1.2)
		require.NoError(t, block.Run())
		block.Free()
	}
}
