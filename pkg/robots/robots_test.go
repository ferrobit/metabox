package robots

import (
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/expert"
	"orion.io/tools/metabox/pkg/market/providers/mt5"
	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
	"orion.io/tools/metabox/pkg/market/providers/mt5/virtual"
	"orion.io/tools/metabox/pkg/robots/minimax"
)

type testJournal struct {
	lines []string
}

const (
	TestSymbol = "EURUSD"
	TestStart  = 1704153600
	TestTicks  = 4000
)

var _ Journal = &testJournal{}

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

func TestCatalog_Programs(t *testing.T) {
	programs := Catalog()
	require.Len(t, programs, 2)
	require.Equal(t, MaCrossID, programs[0].ID)
	require.Equal(t, minimax.ID, programs[1].ID)
	require.Equal(t, "MA Cross", programs[0].Name)
	require.Len(t, programs[0].Inputs, 6)
	programs[0].Inputs[0].Value = 99
	program, ok := Find(MaCrossID)
	require.True(t, ok)
	require.Equal(t, Input{Key: "fast", Title: "Fast period", Value: 12}, program.Inputs[0])
	program.Inputs[0].Value = 99
	require.Equal(t, 12.0, Catalog()[0].Inputs[0].Value)
	_, ok = Find("missing")
	require.False(t, ok)
	NilJournal{}.Record(LevelInfo, "ignored")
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
		require.True(t, journal.has("info: trailing stop of #"))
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
	require.ErrorContains(t, err, "robots.New failed: robot 'ma-cross' has no symbol")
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
	require.Equal(t, int64(DefaultTimeframe), robot.(*maCross).timeframe)
	require.Equal(t, NilJournal{}, robot.(*maCross).journal)
}
