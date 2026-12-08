package robots

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/defaults"
	"orion.io/tools/metabox/pkg/expert"
	"orion.io/tools/metabox/pkg/market/providers/mt5"
	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
	"orion.io/tools/metabox/pkg/market/providers/mt5/virtual"
	"orion.io/tools/metabox/pkg/robots/minimax"
	"orion.io/tools/metabox/pkg/robots/scheme"
	"orion.io/tools/metabox/pkg/synapse"
	"orion.io/tools/metabox/pkg/synapse/blocks/series"
	"orion.io/tools/metabox/pkg/synapse/standard"
)

type testJournal struct {
	lines []string
}

type testLine struct {
	plot   Plot
	times  []int64
	values []float64
}

type testChart struct {
	lines []*testLine
}

const (
	TestSymbol = "EURUSD"
	TestStart  = 1704153600
	TestTicks  = 4000
)

var (
	_ Journal = &testJournal{}
	_ Chart   = &testChart{}
	_ Line    = &testLine{}
)

func (self *testJournal) Record(level Level, text string) {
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

func (self *testChart) Line(plot Plot) Line {
	self.lines = append(self.lines, &testLine{plot: plot})
	return self.lines[len(self.lines)-1]
}

func (self *testChart) Spectrum(plot Plot) Spectrum {
	return NilSpectrum{}
}

func (self *testChart) Curve(plot Plot) Curve {
	return NilCurve{}
}

func (self *testChart) Area(plot Plot) Area {
	return NilArea{}
}

func (self *testLine) Add(time int64, value float64) {
	self.times, self.values = append(self.times, time), append(self.values, value)
}

func makeServer(t *testing.T, spec virtual.Symbol) *virtual.Virtual {
	result, err := virtual.New(virtual.Config{Balance: 10000, Leverage: 100})
	require.NoError(t, err)
	require.NoError(t, result.AddSymbol(spec))
	return result
}

func makeRobot(t *testing.T, server *virtual.Virtual, journal Journal,
	inputs map[string]float64) mt5.Handler {
	result, err := New(MaCrossID, Settings{Symbol: TestSymbol, Timeframe: 5, Magic: 9,
		Inputs: inputs, Journal: journal})
	require.NoError(t, err)
	result.(expert.Binder).Bind(server)
	return result
}

func runRobot(t *testing.T, id string, inputs map[string]float64,
	count int) (*virtual.Virtual, *testJournal, *testChart) {
	server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
	journal, chart := &testJournal{}, &testChart{}
	robot, err := New(id, Settings{Symbol: TestSymbol, Timeframe: 5, Magic: 9, Inputs: inputs,
		Journal: journal, Chart: chart})
	require.NoError(t, err)
	robot.(expert.Binder).Bind(server)
	require.Equal(t, types.Int(types.InitSucceeded), robot.OnInit())
	play(t, server, robot, count)
	robot.OnDeinit(1)
	return server, journal, chart
}

func serverDeals(t *testing.T, server *virtual.Virtual) []string {
	result := []string{}
	require.True(t, server.HistorySelect(0, TestStart+TestTicks*4))
	for index := range server.HistoryDealsTotal() {
		ticket := server.HistoryDealGetTicket(index)
		result = append(result, fmt.Sprintf("%v %v %v %v %v %v %v %v %v", ticket,
			server.HistoryDealGetInteger(ticket, types.DealTimeMsc),
			server.HistoryDealGetInteger(ticket, types.DealType),
			server.HistoryDealGetInteger(ticket, types.DealEntry),
			server.HistoryDealGetDouble(ticket, types.DealPrice),
			server.HistoryDealGetDouble(ticket, types.DealVolume),
			server.HistoryDealGetDouble(ticket, types.DealProfit),
			server.HistoryDealGetDouble(ticket, types.DealSl),
			server.HistoryDealGetDouble(ticket, types.DealTp)))
	}
	return result
}

func compareRobots(t *testing.T, native, other string, inputs map[string]float64,
	count int) *testJournal {
	nativeServer, nativeJournal, nativeChart := runRobot(t, native, inputs, count)
	otherServer, otherJournal, otherChart := runRobot(t, other, nil, count)
	deals := serverDeals(t, nativeServer)
	require.Greater(t, len(deals), 6)
	require.Equal(t, deals, serverDeals(t, otherServer))
	require.Equal(t, nativeServer.AccountInfoDouble(types.AccountBalance),
		otherServer.AccountInfoDouble(types.AccountBalance))
	require.Equal(t, nativeServer.PositionsTotal(), otherServer.PositionsTotal())
	trades := func(journal *testJournal) []string {
		return slices.DeleteFunc(slices.Clone(journal.lines), func(line string) bool {
			return strings.Contains(line, "started on")
		})
	}
	require.Equal(t, trades(nativeJournal), trades(otherJournal))
	require.True(t, otherJournal.has("info: trailing stop of #"))
	require.Len(t, otherChart.lines, 2)
	for index, line := range otherChart.lines {
		require.Equal(t, nativeChart.lines[index].times, line.times)
		require.Equal(t, nativeChart.lines[index].values, line.values)
	}
	require.Equal(t, Plot{Key: "fastline", Title: "Fast average", Format: FormatPrice},
		otherChart.lines[0].plot)
	return otherJournal
}

func playTape(t *testing.T, server *virtual.Virtual, tape *virtual.Tape, robot mt5.Handler,
	first, count int) {
	for index := first; index < first+count; index++ {
		var tick types.MqlTick
		value := float64(index)
		bid := 1.1 + 0.004*math.Sin(value/40) + 0.001*math.Sin(value/7) + 0.0003*math.Sin(value*1.3)
		require.NoError(t, server.Tick(TestSymbol, &types.MqlTick{
			Time: types.Datetime(TestStart + index), Bid: types.Double(bid),
			Ask: types.Double(bid + 0.00008)}))
		require.True(t, server.SymbolInfoTick(TestSymbol, &tick))
		require.NoError(t, tape.Add(TestSymbol, &tick))
		if robot != nil {
			robot.OnTick()
		}
		server.Dispatch()
	}
}

func runTape(t *testing.T, id string, inputs map[string]float64, history,
	count int) (*virtual.Virtual, *testJournal, *testChart) {
	server, tape := makeServer(t, virtual.DefaultSymbol(TestSymbol)), virtual.NewTape()
	if history >= 0 {
		server.SetHistory(tape)
	}
	playTape(t, server, tape, nil, 0, max(history, 0))
	journal, chart := &testJournal{}, &testChart{}
	robot, err := New(id, Settings{Symbol: TestSymbol, Timeframe: 5, Magic: 9, Inputs: inputs,
		Journal: journal, Chart: chart})
	require.NoError(t, err)
	robot.(expert.Binder).Bind(server)
	require.Equal(t, types.Int(types.InitSucceeded), robot.OnInit())
	playTape(t, server, tape, robot, max(history, 0), count)
	robot.OnDeinit(1)
	return server, journal, chart
}

func compareMinimax(t *testing.T, other string, inputs map[string]float64, history, count,
	least int) *testJournal {
	nativeServer, nativeJournal, nativeChart := runTape(t, minimax.ID, inputs, history, count)
	otherServer, otherJournal, otherChart := runTape(t, other, nil, history, count)
	deals := serverDeals(t, nativeServer)
	require.GreaterOrEqual(t, len(deals), least)
	require.Equal(t, deals, serverDeals(t, otherServer))
	require.Equal(t, nativeServer.AccountInfoDouble(types.AccountBalance),
		otherServer.AccountInfoDouble(types.AccountBalance))
	require.Equal(t, nativeServer.PositionsTotal(), otherServer.PositionsTotal())
	trades := func(journal *testJournal) []string {
		return slices.DeleteFunc(slices.Clone(journal.lines), func(line string) bool {
			return !strings.HasPrefix(line, "info: buy ") && !strings.HasPrefix(line, "info: sell ") &&
				!strings.HasPrefix(line, "info: position #") && !strings.HasPrefix(line, "error: ")
		})
	}
	require.Equal(t, trades(nativeJournal), trades(otherJournal))
	require.Len(t, otherChart.lines, len(nativeChart.lines))
	for index, line := range otherChart.lines {
		require.Equal(t, nativeChart.lines[index].times, line.times)
		require.Equal(t, nativeChart.lines[index].values, line.values)
	}
	return otherJournal
}

func play(t *testing.T, server *virtual.Virtual, robot mt5.Handler, count int) {
	for index := range count {
		bid := 1.1 + 0.004*math.Sin(float64(index)/40) + 0.001*math.Sin(float64(index)/7)
		require.NoError(t, server.Tick(TestSymbol, &types.MqlTick{
			Time: types.Datetime(TestStart + index), Bid: types.Double(bid),
			Ask: types.Double(bid + 0.00008)}))
		robot.OnTick()
		server.Dispatch()
	}
}

func TestCatalog_Defaults(t *testing.T) {
	var inputs map[string]map[string]float64
	require.NoError(t, defaults.Decode(&inputs, "robots", "inputs"))
	require.Len(t, inputs, len(registry))
	for _, item := range registry {
		values, ok := inputs[item.program.ID]
		require.True(t, ok, item.program.ID)
		require.Len(t, item.program.Inputs, len(values), item.program.ID)
		for _, input := range item.program.Inputs {
			require.Contains(t, values, input.Key, item.program.ID)
			require.Equal(t, values[input.Key], input.Value)
		}
	}
	require.Positive(t, DefaultTimeframe())
}

func TestCatalog_Programs(t *testing.T) {
	list, err := standard.List()
	require.NoError(t, err)
	programs := Catalog()
	require.Len(t, programs, 2+len(list))
	require.Equal(t, MaCrossID, programs[0].ID)
	require.Equal(t, minimax.ID, programs[1].ID)
	require.Equal(t, StandardPrefix+MaCrossID, programs[2].ID)
	require.Equal(t, StandardPrefix+minimax.ID, programs[3].ID)
	require.Equal(t, "Minimax Scheme", programs[3].Name)
	require.Equal(t, "MA Cross", programs[0].Name)
	require.Equal(t, GroupRobot, programs[0].Group)
	require.Equal(t, GroupStandard, programs[3].Group)
	require.Equal(t, GroupTest, programs[len(programs)-1].Group)
	require.True(t, slices.IsSortedFunc(programs, comparePrograms))
	require.Len(t, programs[0].Inputs, 6)
	programs[0].Inputs[0].Value = 99
	program, ok := Find(MaCrossID)
	require.True(t, ok)
	fast := Catalog()[0].Inputs[0].Value
	require.Equal(t, Input{Key: "fast", Title: "Fast period", Value: fast}, program.Inputs[0])
	program.Inputs[0].Value = 99
	require.Equal(t, fast, Catalog()[0].Inputs[0].Value)
	_, ok = Find("missing")
	require.False(t, ok)
	NilJournal{}.Record(LevelInfo, "ignored")
}

func TestCatalog_Schemes(t *testing.T) {
	folder := t.TempDir()
	SetSchemeFolder(folder)
	defer SetSchemeFolder("")
	source, err := standard.Read("MA Cross")
	require.NoError(t, err)
	require.NoError(t, synapse.WriteScheme(folder, "My Cross", source))
	_, err = standard.Read("Missing")
	require.ErrorContains(t, err, "standard.Read failed")
	require.ErrorContains(t, err, "unknown scheme 'Missing'")
	list, err := standard.List()
	require.NoError(t, err)
	programs := Catalog()
	require.Len(t, programs, 3+len(list))
	require.Equal(t, Program{ID: "standard:ma-cross", Name: "MA Cross Scheme",
		Version: SchemeVersion, Style: SchemeStyle, Description: programs[3].Description,
		Group: GroupStandard, Inputs: []Input{}}, programs[3])
	require.Equal(t, Program{ID: "scheme:My Cross", Name: "My Cross", Version: SchemeVersion,
		Style: SchemeStyle, Description: "Scheme of 10 blocks; the blocks are set in the scheme " +
			"editor.", Group: GroupScheme, Inputs: []Input{}}, programs[2])
	program, ok := Find("scheme:My Cross")
	require.True(t, ok)
	require.Equal(t, programs[2], program)
	program, ok = Find("standard:ma-cross")
	require.True(t, ok)
	require.Equal(t, programs[3], program)
	for _, id := range []string{"scheme:Missing", "standard:missing", "scheme:../x", "other:x"} {
		_, ok = Find(id)
		require.False(t, ok, id)
	}
	require.NoError(t, os.WriteFile(filepath.Join(folder, "Bad.json"), []byte("{"), 0o644))
	require.Len(t, Catalog(), 2+len(list))
	SetSchemeFolder("")
	_, ok = Find("scheme:My Cross")
	require.False(t, ok)
}

func TestCatalog_TestSchemes(t *testing.T) {
	list, err := standard.List()
	require.NoError(t, err)
	keys, names, tests := map[string]bool{}, map[string]bool{}, 0
	for _, info := range list {
		require.False(t, keys[info.Key], info.Key)
		require.False(t, names[info.Name], info.Name)
		keys[info.Key], names[info.Name] = true, true
		if info.Group == standard.GroupTest {
			tests++
			require.NotZero(t, info.Blocks, info.Key)
			_, err = New(StandardPrefix+info.Key, Settings{Symbol: TestSymbol})
			require.NoError(t, err, info.Key)
		}
	}
	require.NotZero(t, tests)
	program, ok := Find("standard:fourier-filter")
	require.True(t, ok)
	require.Equal(t, "Fourier Filter Scheme", program.Name)
	require.Contains(t, program.Description, "Blocks: Bid, History, Fourier")
	require.Contains(t, program.Description, "docs/scheme_samples/fourier-filter.msh")
	source, err := standard.Read("Fourier Filter")
	require.NoError(t, err)
	require.NotEmpty(t, source.Links)
	info, ok := standard.Find("wavelet-filter")
	require.True(t, ok)
	require.Equal(t, standard.GroupTest, info.Group)
	require.Equal(t, "Wavelet Filter", info.Name)
	info, ok = standard.Find("ma-cross")
	require.True(t, ok)
	require.Equal(t, standard.GroupStandard, info.Group)
}

func TestMaCross_Init(t *testing.T) {
	{
		journal := &testJournal{}
		server := makeServer(t, virtual.DefaultSymbol("GBPUSD"))
		robot := makeRobot(t, server, journal, nil)
		require.Equal(t, types.Int(types.InitFailed), robot.OnInit())
		require.True(t, journal.has("error: symbol EURUSD is not available"))
		robot.OnTick()
		require.Zero(t, server.PositionsTotal())
	}
	{
		journal := &testJournal{}
		spec := virtual.DefaultSymbol(TestSymbol)
		spec.VolumeMin, spec.VolumeStep, spec.FillingMode = 0.5, 0.5, types.SymbolFillingIoc
		server := makeServer(t, spec)
		robot := makeRobot(t, server, journal, map[string]float64{"lots": 0.1})
		require.Equal(t, types.Int(types.InitSucceeded), robot.OnInit())
		require.True(t, journal.has("info: started on EURUSD: averages 12/48, volume 0.50"))
		require.Equal(t, types.OrderFillingIoc, robot.(*maCross).filling)
		robot.OnTick()
		robot.OnDeinit(1)
		require.True(t, journal.has("info: stopped (reason 1)"))
		require.False(t, robot.(*maCross).ready)
	}
	{
		spec := virtual.DefaultSymbol(TestSymbol)
		spec.FillingMode = 0
		robot := makeRobot(t, makeServer(t, spec), &testJournal{}, nil)
		require.Equal(t, types.Int(types.InitSucceeded), robot.OnInit())
		require.Equal(t, types.OrderFillingReturn, robot.(*maCross).filling)
	}
}

func TestMaCross_Plots(t *testing.T) {
	chart := &testChart{}
	server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
	robot, err := New(MaCrossID, Settings{Symbol: TestSymbol, Timeframe: 5, Magic: 9,
		Inputs: map[string]float64{"fast": 3, "slow": 8}, Chart: chart})
	require.NoError(t, err)
	robot.(expert.Binder).Bind(server)
	require.Len(t, chart.lines, 2)
	require.Equal(t, Plot{Key: "fast", Title: "Fast average 3", Format: FormatPrice},
		chart.lines[0].plot)
	require.Equal(t, Plot{Key: "slow", Title: "Slow average 8", Format: FormatPrice},
		chart.lines[1].plot)
	require.Equal(t, types.Int(types.InitSucceeded), robot.OnInit())
	for index := range 100 {
		bid := 1.1 + 0.0001*float64(index/5)
		require.NoError(t, server.Tick(TestSymbol, &types.MqlTick{
			Time: types.Datetime(TestStart + index), TimeMsc: types.Long(TestStart+index) * 1000,
			Bid: types.Double(bid), Ask: types.Double(bid + 0.00008)}))
		robot.OnTick()
		server.Dispatch()
	}
	fast, slow := chart.lines[0], chart.lines[1]
	require.Len(t, fast.values, 17)
	require.Len(t, slow.values, 12)
	require.Equal(t, int64(TestStart+15)*1000, fast.times[0])
	require.Equal(t, int64(TestStart+40)*1000, slow.times[0])
	require.InDelta(t, 1.1001, fast.values[0], 1e-9)
	require.InDelta(t, 1.10035, slow.values[0], 1e-9)
	require.Equal(t, fast.times[len(fast.times)-1], slow.times[len(slow.times)-1])
	{
		NilChart{}.Line(Plot{Key: "none"}).Add(1, 2)
		NilChart{}.Spectrum(Plot{Key: "none"}).Set(1, []float64{1}, 2, 3, 4, 5)
		NilChart{}.Curve(Plot{Key: "none"}).Draw(1, 2, []float64{3})
		require.Equal(t, NilSpectrum{}, (&testChart{}).Spectrum(Plot{}))
		require.Equal(t, NilCurve{}, (&testChart{}).Curve(Plot{}))
		robot, err := New(MaCrossID, Settings{Symbol: TestSymbol})
		require.NoError(t, err)
		require.Equal(t, NilLine{}, robot.(*maCross).fastLine)
	}
}

func TestMaCross_Rejection(t *testing.T) {
	journal := &testJournal{}
	server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
	robot := makeRobot(t, server, journal, map[string]float64{"fast": 3, "slow": 8, "lots": 90})
	require.Equal(t, types.Int(types.InitSucceeded), robot.OnInit())
	play(t, server, robot, 600)
	require.Zero(t, server.PositionsTotal())
	require.True(t, journal.has("error: order rejected:"))
	require.False(t, journal.has("info: buy"))
}

func TestMaCross_Trading(t *testing.T) {
	{
		journal := &testJournal{}
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		robot := makeRobot(t, server, journal, map[string]float64{"fast": 3, "slow": 8,
			"stop": 150, "take": 300, "trail": 60})
		require.Equal(t, types.Int(types.InitSucceeded), robot.OnInit())
		play(t, server, robot, TestTicks)
		require.True(t, journal.has("info: buy 0.10 EURUSD at"))
		require.True(t, journal.has("info: sell 0.10 EURUSD at"))
		require.True(t, journal.has("by the opposite signal"))
		require.True(t, journal.has("closed at"))
		require.False(t, journal.has("error:"))
		require.LessOrEqual(t, server.PositionsTotal(), types.Int(1))
		require.True(t, server.HistorySelect(0, TestStart+TestTicks))
		require.Greater(t, server.HistoryDealsTotal(), types.Int(10))
		require.NotEqual(t, types.Double(10000), server.AccountInfoDouble(types.AccountBalance))
		for index := range server.HistoryDealsTotal() {
			ticket := server.HistoryDealGetTicket(index)
			if types.EnumDealType(server.HistoryDealGetInteger(ticket, types.DealType)) !=
				types.DealTypeBalance {
				require.Equal(t, types.Long(9), server.HistoryDealGetInteger(ticket,
					types.DealMagic))
			}
		}
	}
	{
		journal := &testJournal{}
		spec := virtual.DefaultSymbol(TestSymbol)
		spec.StopsLevel = 100
		server := makeServer(t, spec)
		robot := makeRobot(t, server, journal, map[string]float64{"fast": 3, "slow": 8,
			"stop": 0, "take": 0, "trail": 60})
		require.Equal(t, types.Int(types.InitSucceeded), robot.OnInit())
		play(t, server, robot, TestTicks/4)
		require.True(t, journal.has("sl 0.00000, tp 0.00000"))
		require.True(t, journal.has("closed at"))
		require.False(t, journal.has("trailing stop"))
		require.False(t, journal.has("error:"))
	}
	{
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		require.NoError(t, server.Tick(TestSymbol, &types.MqlTick{Time: TestStart, Bid: 1.1,
			Ask: 1.1001}))
		request := types.MqlTradeRequest{Action: types.TradeActionDeal, Symbol: TestSymbol,
			Volume: 0.3, Type: types.OrderTypeBuy, Magic: 5}
		var result types.MqlTradeResult
		require.True(t, server.OrderSend(&request, &result))
		journal := &testJournal{}
		robot := makeRobot(t, server, journal, map[string]float64{"fast": 3, "slow": 8})
		require.Equal(t, types.Int(types.InitSucceeded), robot.OnInit())
		_, found := robot.(*maCross).position()
		require.False(t, found)
	}
}

func TestNew_Errors(t *testing.T) {
	_, err := New(MaCrossID, Settings{})
	require.ErrorContains(t, err, "robots.New failed")
	require.ErrorContains(t, err, "robot 'ma-cross' has no symbol")
	_, err = New(MaCrossID, Settings{Symbol: TestSymbol, Timeframe: -1})
	require.ErrorContains(t, err, "invalid timeframe (-1)")
	_, err = New("missing", Settings{Symbol: TestSymbol})
	require.ErrorContains(t, err, "unknown robot 'missing'")
	_, err = New(MaCrossID, Settings{Symbol: TestSymbol, Inputs: map[string]float64{"other": 1}})
	require.ErrorContains(t, err, "robot 'ma-cross' has no input 'other'")
	for _, inputs := range []map[string]float64{{"fast": 0}, {"fast": 50}, {"slow": 1 << 20},
		{"lots": 0}, {"stop": -1}, {"take": -1}, {"trail": -1}} {
		_, err = New(MaCrossID, Settings{Symbol: TestSymbol, Inputs: inputs})
		require.ErrorContains(t, err, "failed to create robot 'ma-cross'", "%v", inputs)
	}
	robot, err := New(MaCrossID, Settings{Symbol: TestSymbol})
	require.NoError(t, err)
	require.Equal(t, DefaultTimeframe(), robot.(*maCross).timeframe)
	require.Equal(t, NilJournal{}, robot.(*maCross).journal)
}

func TestScheme_Errors(t *testing.T) {
	folder := t.TempDir()
	{
		_, err := New("scheme:Missing", Settings{Symbol: TestSymbol})
		require.ErrorContains(t, err, "unknown robot 'scheme:Missing'")
		_, err = New("standard:missing", Settings{Symbol: TestSymbol})
		require.ErrorContains(t, err, "unknown robot 'standard:missing'")
		_, err = New("standard:ma-cross", Settings{Symbol: TestSymbol,
			Inputs: map[string]float64{"fast": 3}})
		require.ErrorContains(t, err, "robot 'standard:ma-cross' has no input 'fast'")
	}
	{
		SetSchemeFolder(folder)
		defer SetSchemeFolder("")
		_, err := New("scheme:Missing", Settings{Symbol: TestSymbol})
		require.ErrorContains(t, err, "failed to read robot 'scheme:Missing'")
		require.NoError(t, synapse.WriteScheme(folder, "Empty", synapse.Scheme{}))
		_, err = New("scheme:Empty", Settings{Symbol: TestSymbol})
		require.ErrorContains(t, err, "scheme 'Empty' has no blocks")
		require.NoError(t, synapse.WriteScheme(folder, "Open", synapse.Scheme{
			Blocks: []synapse.SchemeBlock{{ID: "history1", Block: "series.History"}}}))
		_, err = New("scheme:Open", Settings{Symbol: TestSymbol})
		require.ErrorContains(t, err, "block has no type")
	}
	{
		journal := &testJournal{}
		robot, err := New("standard:ma-cross", Settings{Symbol: TestSymbol, Journal: journal})
		require.NoError(t, err)
		require.Equal(t, types.Int(types.InitFailed), robot.OnInit())
		require.True(t, journal.has("error: scheme 'MA Cross Scheme' has no terminal"))
		robot.(expert.Binder).Bind(makeServer(t, virtual.DefaultSymbol("GBPUSD")))
		require.Equal(t, types.Int(types.InitFailed), robot.OnInit())
		require.True(t, journal.has("error: failed to start scheme 'MA Cross Scheme'"))
		require.True(t, journal.has("symbol EURUSD is not available"))
		robot.OnTick()
		robot.OnDeinit(2)
		require.True(t, journal.has("info: stopped (reason 2)"))
	}
	{
		journal := &testJournal{}
		server := makeServer(t, virtual.DefaultSymbol(TestSymbol))
		robot, err := New("standard:ma-cross", Settings{Symbol: TestSymbol, Journal: journal})
		require.NoError(t, err)
		robot.(expert.Binder).Bind(server)
		require.Equal(t, types.Int(types.InitSucceeded), robot.OnInit())
		require.True(t, journal.has("info: started on EURUSD: scheme 'MA Cross Scheme', 10 blocks"))
		require.Len(t, robot.(*scheme.Robot).Engine().Names(), 10)
		robot.OnTick()
	}
	{
		tick := scheme.Convert(&types.MqlTick{Time: 5, Bid: 1.1, Ask: 1.2})
		require.Equal(t, uint64(5000000), tick.Time.Microsecond())
		tick = scheme.Convert(&types.MqlTick{Time: 5, TimeMsc: 5123, Bid: 1.1, Ask: 1.2})
		require.Equal(t, uint64(5123000), tick.Time.Microsecond())
		require.Equal(t, synapse.Price{Ask: 1.2, Bid: 1.1}, tick.Price)
	}
}

func TestScheme_Lookback(t *testing.T) {
	folder := t.TempDir()
	SetSchemeFolder(folder)
	defer SetSchemeFolder("")
	var spanned synapse.Scheme
	require.NoError(t, json.Unmarshal([]byte(`{"blocks":[
		{"id":"bid","block":"market.Bid","type":"market.Bid"},
		{"id":"history","block":"series.History","type":"series.History[quote.Point]",
		"conf":{"Span":"1m"}}],"links":[{"from":"bid.Out.Bid","to":"history.In.In"}]}`), &spanned))
	require.NoError(t, synapse.WriteScheme(folder, "Spanned", spanned))
	for _, kept := range []bool{true, false} {
		server, tape := makeServer(t, virtual.DefaultSymbol(TestSymbol)), virtual.NewTape()
		if kept {
			server.SetHistory(tape)
		}
		playTape(t, server, tape, nil, 0, 200)
		journal := &testJournal{}
		robot, err := New("scheme:Spanned", Settings{Symbol: TestSymbol, Journal: journal})
		require.NoError(t, err)
		robot.(expert.Binder).Bind(server)
		require.Equal(t, types.Int(types.InitSucceeded), robot.OnInit())
		engine := robot.(*scheme.Robot).Engine()
		block, _ := engine.Find("history")
		history := &block.(*series.History[synapse.Point]).Out.Out
		if !kept {
			require.True(t, journal.has("warning: the terminal gave no ticks of the history"))
			require.Zero(t, history.Length())
			require.Equal(t, uint64(60000000), engine.Lookback().Microsecond())
			continue
		}
		require.Equal(t, 61, history.Length())
		require.Equal(t, uint64(TestStart+139)*1000000, history.Get(0).Time.Microsecond())
		require.Equal(t, uint64(TestStart+199)*1000000, history.Last().Time.Microsecond())
		require.Zero(t, engine.Lookback().Microsecond())
		playTape(t, server, tape, robot, 200, 5)
		require.Equal(t, uint64(TestStart+144)*1000000, history.Get(0).Time.Microsecond())
	}
}

func TestScheme_MaCross(t *testing.T) {
	{
		compareRobots(t, MaCrossID, StandardPrefix+MaCrossID, nil, TestTicks*2)
	}
	{
		folder := t.TempDir()
		SetSchemeFolder(folder)
		defer SetSchemeFolder("")
		source, err := standard.Read("MA Cross")
		require.NoError(t, err)
		values := map[string]string{"fast": `{"Period":3}`, "slow": `{"Period":8}`,
			"trade": `{"Lots":0.1,"Stop":150,"Take":300}`, "trail": `{"Trail":60}`}
		for index, block := range source.Blocks {
			if value, ok := values[block.ID]; ok {
				source.Blocks[index].Conf = json.RawMessage(value)
			}
		}
		require.NoError(t, synapse.WriteScheme(folder, "Fast Cross", source))
		journal := compareRobots(t, MaCrossID, SchemePrefix+"Fast Cross", map[string]float64{
			"fast": 3, "slow": 8, "stop": 150, "take": 300, "trail": 60}, TestTicks)
		require.True(t, journal.has("by the opposite signal"))
	}
}

func TestScheme_Minimax(t *testing.T) {
	{
		journal := compareMinimax(t, StandardPrefix+minimax.ID, nil, 700, TestTicks, 1)
		require.True(t, journal.has("info: 700 ticks of the history taken: the window covers 600 "+
			"of 600 s, 601 samples"))
		require.True(t, journal.has("info: first dip at 1.0 waves per window: the period goes to "+
			"576.1 s"))
	}
	variants := []struct {
		name    string
		history int
		inputs  map[string]float64
		values  map[string]string
	}{{name: "Short Window", history: 700, inputs: map[string]float64{"window": 120},
		values: map[string]string{"samples": `{"Length":"2m"}`}},
		{name: "Wavelet Bars", history: -1, inputs: map[string]float64{"window": 300, "ticks": 0,
			"method": 1, "entry": 1, "stops": 1, "takes": 1, "again": 1},
			values: map[string]string{"samples": `{"Ticks":0,"Length":"5m"}`,
				"dip":   `{"Method":"wavelets"}`,
				"swing": `{"Entry":"return","Stops":"fixed","Takes":"fixed","Again":"opposite"}`}},
		{name: "Wavelet Ticks", history: 400, inputs: map[string]float64{"window": 120,
			"method": 1, "entry": 1, "stops": 1, "takes": 1, "again": 1},
			values: map[string]string{"samples": `{"Length":"2m"}`, "dip": `{"Method":"wavelets"}`,
				"swing": `{"Entry":"return","Stops":"fixed","Takes":"fixed","Again":"opposite"}`}},
		{name: "Plain Turns", history: 100, inputs: map[string]float64{"family": 3, "clock": 0,
			"ticks": 2, "window": 0, "samples": 256, "stops": 1, "stop": 40},
			values: map[string]string{"samples": `{"Clock":"number","Ticks":2,"Length":"0s",` +
				`"Samples":256}`, "lowpass": `{"Family":"none"}`,
				"swing": `{"Stops":"fixed","Stop":40}`}},
		{name: "Manual Butterworth", history: 0, inputs: map[string]float64{"period": 30,
			"family": 1, "order": 3, "glide": 0, "band": 0, "restore": 0, "stop": 60, "again": 2},
			values: map[string]string{"dip": `{"Period":30}`,
				"lowpass": `{"Family":"butterworth","Order":3,"Glide":0}`,
				"noise":   `{"Band":0,"Restore":false}`, "swing": `{"Stop":60,"Again":"now"}`}}}
	folder := t.TempDir()
	SetSchemeFolder(folder)
	defer SetSchemeFolder("")
	for _, variant := range variants {
		source, err := standard.Read("Minimax")
		require.NoError(t, err)
		for index, block := range source.Blocks {
			if value, ok := variant.values[block.ID]; ok {
				source.Blocks[index].Conf = json.RawMessage(value)
			}
		}
		require.NoError(t, synapse.WriteScheme(folder, variant.name, source))
		compareMinimax(t, SchemePrefix+variant.name, variant.inputs, variant.history, TestTicks, 50)
	}
}

func TestState_Scheme(t *testing.T) {
	robot, err := New("standard:ma-cross", Settings{Symbol: TestSymbol})
	require.NoError(t, err)
	state, ok := State(robot)
	require.True(t, ok)
	require.False(t, state.Ready)
	robot.(expert.Binder).Bind(makeServer(t, virtual.DefaultSymbol(TestSymbol)))
	require.Equal(t, types.Int(types.InitSucceeded), robot.OnInit())
	state, ok = State(robot)
	require.True(t, ok)
	require.True(t, state.Ready)
	ports := []string{}
	for _, port := range state.Ports {
		ports = append(ports, port.Port)
	}
	require.Contains(t, ports, "trade.Out.Position")
	native, err := New(MaCrossID, Settings{Symbol: TestSymbol})
	require.NoError(t, err)
	_, ok = State(native)
	require.False(t, ok)
	_, ok = State(nil)
	require.False(t, ok)
}
