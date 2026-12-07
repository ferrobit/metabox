package desk

import (
	"encoding/json"
	"fmt"
	"math"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/catalog"
	"orion.io/tools/metabox/pkg/config"
	"orion.io/tools/metabox/pkg/log"
	"orion.io/tools/metabox/pkg/market/import/providers"
	"orion.io/tools/metabox/pkg/market/import/symbols"
	"orion.io/tools/metabox/pkg/market/providers/mt5/launcher"
	"orion.io/tools/metabox/pkg/market/providers/mt5/remote"
	"orion.io/tools/metabox/pkg/market/providers/mt5/terminal"
	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
	"orion.io/tools/metabox/pkg/market/providers/mt5/virtual"
	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/robots"
	"orion.io/tools/metabox/pkg/robots/minimax"
	"orion.io/tools/metabox/pkg/synapse"
	"orion.io/tools/metabox/pkg/synapse/standard"
)

const (
	TestTicks   = 6000
	TestCandles = 120
)

func tickText(count int, base, wave, spread float64, digits int) string {
	var result strings.Builder
	result.WriteString("<DATE>\t<TIME>\t<BID>\t<ASK>\t<LAST>\t<VOLUME>\t<FLAGS>\n")
	start := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	for index := range count {
		stamp := start.Add(time.Duration(index) * time.Second)
		bid := base + wave*math.Sin(float64(index)/40) + wave/4*math.Sin(float64(index)/7)
		fmt.Fprintf(&result, "%v\t%.*f\t%.*f\t\t\t6\n", stamp.Format("2006.01.02\t15:04:05.000"),
			digits, bid, digits, bid+spread)
	}
	return result.String()
}

func candleText(count int, base float64) string {
	var result strings.Builder
	result.WriteString("<DATE>\t<TIME>\t<OPEN>\t<HIGH>\t<LOW>\t<CLOSE>\t<TICKVOL>\t<VOL>\t<SPREAD>\n")
	start := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	for index := range count {
		stamp := start.Add(time.Duration(index) * time.Minute)
		open := base + 0.00011*float64(index%7)
		fmt.Fprintf(&result, "%v\t%.5f\t%.5f\t%.5f\t%.5f\t10\t0\t3\n",
			stamp.Format("2006.01.02\t15:04:05"), open, open+0.00041, open-0.00031, open+0.00021)
	}
	return result.String()
}

func importData(t *testing.T, library *catalog.Catalog, provider, symbol string,
	format quote.Format, text string) string {
	importer, err := providers.NewFactory().Find(format, "")
	require.NoError(t, err)
	name, _, err := library.ImportSymbol(catalog.KindTest, provider, symbol, "data.csv", importer,
		strings.NewReader(text))
	require.NoError(t, err)
	return name
}

func makeLibrary(t *testing.T) *catalog.Catalog {
	result := catalog.NewCatalog(t.TempDir())
	t.Cleanup(result.Free)
	dictionary, err := symbols.Defaults()
	require.NoError(t, err)
	result.SetDictionary(dictionary)
	for _, provider := range []string{"alpha", "beta"} {
		_, err := result.CreateProvider(catalog.KindTest, provider)
		require.NoError(t, err)
	}
	importData(t, result, "alpha", "EURUSD", quote.FormatMetaTrader5,
		tickText(TestTicks, 1.1, 0.004, 0.00008, 5))
	require.Equal(t, "GBPUSD.m1", importData(t, result, "alpha", "GBPUSD",
		quote.FormatMetaTrader5Bars, candleText(TestCandles, 1.27)))
	importData(t, result, "beta", "BTCUSDT", quote.FormatMetaTrader5,
		tickText(TestTicks/2, 65000, 300, 0.5, 2))
	importData(t, result, "beta", "EURUSD", quote.FormatMetaTrader5,
		tickText(TestTicks/2, 1.2, 0.002, 0.0001, 5))
	return result
}

func freePorts(t *testing.T) (int, int) {
	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	require.NoError(t, err)
	port := conn.LocalAddr().(*net.UDPAddr).Port
	require.NoError(t, conn.Close())
	return port, min(port+15, 65535)
}

func makeLiveManager(t *testing.T, directory string) *Manager {
	library := catalog.NewCatalog(t.TempDir())
	t.Cleanup(library.Free)
	manager, err := NewManager(library, directory)
	require.NoError(t, err)
	settings := manager.MetaTrader()
	settings.FirstPort, settings.LastPort = freePorts(t)
	_, err = manager.SetMetaTrader(settings)
	require.NoError(t, err)
	return manager
}

// NOTE: makeConnector plays the connector expert: a virtual terminal with two symbols and a
// NOTE: history of EURUSD that sends its events to the port of a MetaTrader terminal of metabox.
func makeConnector(t *testing.T, port int) (*terminal.Terminal, *virtual.Virtual,
	*terminal.RemoteLink) {
	target, err := virtual.New(virtual.Config{Balance: 10000, Leverage: 100,
		MarginMode: types.AccountMarginModeRetailHedging})
	require.NoError(t, err)
	for _, symbol := range []string{"EURUSD", "GBPUSD"} {
		require.NoError(t, target.AddSymbol(virtual.DefaultSymbol(symbol)))
	}
	tape := virtual.NewTape()
	target.SetHistory(tape)
	start := types.Long(1735725600000)
	for index := range 300 {
		moment := start + types.Long(index)*1000
		tick := types.MqlTick{Time: types.Datetime(moment / 1000), TimeMsc: moment,
			Bid: 1.1 + types.Double(index%9)*0.0001, Ask: 1.1003,
			Flags: types.Uint(types.TickFlagBid)}
		require.NoError(t, tape.Add("EURUSD", &tick))
		if index == 299 {
			require.NoError(t, target.Tick("EURUSD", &tick))
		}
	}
	require.NoError(t, target.Tick("GBPUSD", &types.MqlTick{Time: types.Datetime(start / 1000),
		TimeMsc: start, Bid: 1.27, Ask: 1.2702}))
	link, err := terminal.DialRemote("127.0.0.1:0", "127.0.0.1:"+strconv.Itoa(port),
		5*time.Second)
	require.NoError(t, err)
	t.Cleanup(func() { _ = link.Close() })
	driver, err := terminal.New(target, link, remote.DefaultConfig().Proxy)
	require.NoError(t, err)
	return driver, target, link
}

func pumpEvents(driver *terminal.Terminal) func() {
	done, finished := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(finished)
		ticker := time.NewTicker(5 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				driver.OnTimer()
			}
		}
	}()
	return func() {
		close(done)
		<-finished
	}
}

func makeSettings(sources ...Source) Settings {
	return Settings{Name: "Emulator", Sources: sources, Speed: SpeedMax, Paused: true}
}

func makeRobot(symbol string) Robot {
	return Robot{ID: "bot-1", Program: robots.MaCrossID, Symbol: symbol, Timeframe: "s5", Magic: 77,
		Inputs: map[string]float64{"fast": 3, "slow": 8, "lots": 0.1, "stop": 150, "take": 300,
			"trail": 60}}
}

func waitRestored(t *testing.T, emulator *Emulator) Snapshot {
	require.Eventually(t, func() bool {
		return emulator.Snapshot().State != StateRestoring
	}, 20*time.Second, time.Millisecond)
	return emulator.Snapshot()
}

func waitTerminal(t *testing.T, manager *Manager, id string) Snapshot {
	require.Eventually(t, func() bool {
		snapshot, err := manager.Terminal(id)
		return err == nil && snapshot.State != StateRestoring
	}, 20*time.Second, time.Millisecond)
	snapshot, err := manager.Terminal(id)
	require.NoError(t, err)
	return snapshot
}

func requireSameState(t *testing.T, expected, actual Snapshot) {
	require.Equal(t, expected.Ticks, actual.Ticks)
	require.Equal(t, expected.Time, actual.Time)
	require.Equal(t, expected.Account, actual.Account)
	require.Equal(t, expected.Symbols, actual.Symbols)
	require.Equal(t, expected.Positions, actual.Positions)
	require.Equal(t, expected.Orders, actual.Orders)
	require.Equal(t, expected.Deals, actual.Deals)
	require.Equal(t, expected.History, actual.History)
	require.Equal(t, expected.Instances, actual.Instances)
	require.Equal(t, expected.Robots, actual.Robots)
}

func drainLines(lines chan string) []string {
	var result []string
	for {
		select {
		case line := <-lines:
			result = append(result, line)
		default:
			return result
		}
	}
}

func journalHas(snapshot Snapshot, text string) bool {
	for _, record := range snapshot.Journal {
		if strings.Contains(record.Text, text) {
			return true
		}
	}
	return false
}

func TestEmulator_Breaks(t *testing.T) {
	library := makeLibrary(t)
	settings := makeSettings(Source{Provider: "alpha", Symbols: []string{"eurusd"}})
	start := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC).UnixMilli()
	settings.Breaks = []int64{start + 200500, start + 100000, start + 100000, start + 200900}
	emulator, err := NewEmulator(library, settings)
	require.NoError(t, err)
	defer emulator.Close()
	require.Equal(t, []int64{start + 100000, start + 200500, start + 200900},
		emulator.Settings().Breaks)
	wait := func() Snapshot {
		require.Eventually(t, func() bool {
			return emulator.Snapshot().State != StateRunning
		}, 10*time.Second, time.Millisecond)
		return emulator.Snapshot()
	}
	{
		emulator.Start()
		snapshot := wait()
		require.Equal(t, StatePaused, snapshot.State)
		require.True(t, snapshot.Paused)
		require.Equal(t, start+100000, snapshot.Break)
		require.Equal(t, uint64(100), snapshot.Ticks)
		require.Equal(t, start+99000, snapshot.Time)
		require.True(t, journalHas(snapshot, "replay paused at a breakpoint"))
	}
	{
		count, err := emulator.Advance(2)
		require.NoError(t, err)
		require.Equal(t, 2, count)
		snapshot := emulator.Snapshot()
		require.Equal(t, uint64(102), snapshot.Ticks)
		require.Zero(t, snapshot.Break)
		require.Equal(t, StatePaused, snapshot.State)
	}
	{
		emulator.Start()
		snapshot := wait()
		require.Equal(t, start+200500, snapshot.Break)
		require.Equal(t, uint64(201), snapshot.Ticks)
		emulator.Start()
		snapshot = wait()
		require.Equal(t, StateFinished, snapshot.State)
		require.Zero(t, snapshot.Break)
		require.Equal(t, uint64(TestTicks), snapshot.Ticks)
	}
	{
		require.NoError(t, emulator.Restart())
		snapshot := wait()
		require.Equal(t, start+100000, snapshot.Break)
		require.Equal(t, uint64(100), snapshot.Ticks)
		require.NoError(t, emulator.SetBreaks(nil))
		require.Empty(t, emulator.Settings().Breaks)
		emulator.Start()
		require.Equal(t, StateFinished, wait().State)
	}
	{
		require.NoError(t, emulator.SetBreaks([]int64{start + 100000}))
		emulator.Pause()
		require.NoError(t, emulator.Resume(Replay{ID: emulator.ID(), Ticks: 150}))
		snapshot := waitRestored(t, emulator)
		require.Equal(t, uint64(150), snapshot.Ticks)
		require.Equal(t, StatePaused, snapshot.State)
		require.Zero(t, snapshot.Break)
		require.Equal(t, []int64{start + 100000}, snapshot.Breaks)
	}
	{
		require.ErrorIs(t, emulator.SetBreaks([]int64{5, -1}), ErrInvalid)
		many := make([]int64, MaxBreaks+1)
		for index := range many {
			many[index] = start + int64(index)
		}
		require.ErrorIs(t, emulator.SetBreaks(many), ErrInvalid)
		require.NoError(t, emulator.SetBreaks(many[1:]))
		require.Len(t, emulator.Settings().Breaks, MaxBreaks)
		settings.Breaks = []int64{0}
		_, err := NewEmulator(library, settings)
		require.ErrorIs(t, err, ErrInvalid)
	}
}

func TestEmulator_Data(t *testing.T) {
	library := makeLibrary(t)
	emulator, err := NewEmulator(library, makeSettings(Source{Provider: "alpha"}))
	require.NoError(t, err)
	defer emulator.Close()
	_, err = emulator.Advance(600)
	require.NoError(t, err)
	{
		info, err := emulator.SymbolInfo("GBPUSD")
		require.NoError(t, err)
		require.Equal(t, "GBPUSD", info.Name)
		require.Equal(t, quote.DataCandles, info.Data)
		_, err = emulator.SymbolInfo("USDJPY")
		require.ErrorContains(t, err, "symbol 'USDJPY' does not exist")
	}
	{
		ticks := make([]quote.Tick, TestTicks)
		count, err := emulator.ReadQuotes("EURUSD", 0, ticks)
		require.NoError(t, err)
		require.Greater(t, count, 100)
		require.Less(t, count, 600)
		last := catalog.QuoteKey(&ticks[count-1])
		require.LessOrEqual(t, int64(last/MicrosecondsInUnit), emulator.Snapshot().Time)
		count, err = emulator.ReadQuotes("EURUSD", last, ticks)
		require.NoError(t, err)
		require.Equal(t, 1, count)
		count, err = emulator.ReadQuotes("EURUSD", last+1, ticks)
		require.NoError(t, err)
		require.Zero(t, count)
		count, err = emulator.ReadQuotes("EURUSD", 0, nil)
		require.NoError(t, err)
		require.Zero(t, count)
		_, err = emulator.ReadQuotes("GBPUSD", 0, ticks)
		require.ErrorContains(t, err, "has candles, not ticks")
		_, err = emulator.ReadQuotes("USDJPY", 0, ticks)
		require.ErrorContains(t, err, "does not exist")
	}
	{
		rates := make([]quote.MqlRate, 100)
		count, err := emulator.ReadCandles("EURUSD", "M1", 0, rates)
		require.NoError(t, err)
		require.Greater(t, count, 1)
		require.Equal(t, int64(1704153600), int64(rates[0].Time))
		require.Equal(t, int64(60), int64(rates[1].Time-rates[0].Time))
		require.LessOrEqual(t, int64(rates[count-1].Time)*MillisecondsInUnit,
			emulator.Snapshot().Time)
		count, err = emulator.ReadCandles("EURUSD", "m1", 1704153600+90, rates[:1])
		require.NoError(t, err)
		require.Equal(t, 1, count)
		require.Equal(t, int64(1704153720), int64(rates[0].Time))
		count, err = emulator.ReadCandles("EURUSD", "m1", 1704153600+1e6, rates)
		require.NoError(t, err)
		require.Zero(t, count)
		count, err = emulator.ReadCandles("EURUSD", "m1", 0, nil)
		require.NoError(t, err)
		require.Zero(t, count)
		_, err = emulator.ReadCandles("EURUSD", "x1", 0, rates)
		require.ErrorContains(t, err, "invalid timeframe 'x1'")
		count, err = emulator.ReadCandles("GBPUSD", "M1", 0, rates)
		require.NoError(t, err)
		require.Positive(t, count)
		require.Less(t, count, 11)
		require.Less(t, int64(rates[count-1].Time)*MillisecondsInUnit, emulator.Snapshot().Time)
		count, err = emulator.ReadCandles("GBPUSD", "", uint64(rates[count-1].Time)+60, rates)
		require.NoError(t, err)
		require.Zero(t, count)
		_, err = emulator.ReadCandles("GBPUSD", "h1", 0, rates)
		require.ErrorContains(t, err, "have only timeframe")
		_, err = emulator.ReadCandles("USDJPY", "m1", 0, rates)
		require.ErrorContains(t, err, "does not exist")
	}
}

func TestEmulator_Demo(t *testing.T) {
	library := makeLibrary(t)
	{
		settings, err := normalizeSettings(Settings{Kind: KindDemo, Name: "Demo", Speed: 5})
		require.NoError(t, err)
		require.Equal(t, 1.0, settings.Speed)
		require.Equal(t, settings.Start-DemoHistory, settings.Origin)
		require.WithinDuration(t, time.Now(), time.UnixMilli(settings.Start), time.Minute)
		require.Equal(t, []Source{{Provider: DemoProvider, Symbols: []string{}}}, settings.Sources)
		settings, err = normalizeSettings(Settings{Kind: KindEmulator, Name: "Emulator",
			Origin: 5, Sources: []Source{{Provider: "alpha"}}})
		require.NoError(t, err)
		require.Zero(t, settings.Origin)
		_, err = normalizeSettings(Settings{Kind: KindDemo, Name: "Demo",
			Sources: []Source{{Provider: "alpha"}}})
		require.ErrorContains(t, err, "demo terminal has no provider 'alpha'")
		_, err = normalizeSettings(Settings{Kind: KindDemo, Name: "Demo", Start: 1000,
			Origin: 2000})
		require.ErrorContains(t, err, "invalid origin time")
		_, err = normalizeSettings(Settings{Kind: "other", Name: "Other"})
		require.ErrorContains(t, err, "unknown terminal kind")
	}
	{
		settings := Settings{Kind: KindDemo, Name: "Demo", Start: time.Now().Add(-time.Hour).
			UnixMilli(), Sources: []Source{{Provider: DemoProvider,
			Symbols: []string{"eurusd", "XAUUSD"}}}}
		emulator, err := NewEmulator(library, settings)
		require.NoError(t, err)
		defer emulator.Close()
		snapshot := emulator.Snapshot()
		require.Equal(t, StatePaused, snapshot.State)
		require.Equal(t, KindDemo, snapshot.Kind)
		require.Len(t, snapshot.Symbols, 2)
		require.Equal(t, "XAUUSD", snapshot.Symbols[1].Name)
		require.True(t, journalHas(snapshot, "demo terminal is ready: 2 symbols"))
		require.NoError(t, emulator.AttachRobot(makeRobot("EURUSD")))
		emulator.Start()
		require.Eventually(t, func() bool {
			return time.UnixMilli(emulator.Snapshot().Time).After(time.Now().Add(-time.Minute))
		}, 20*time.Second, 5*time.Millisecond)
		snapshot = emulator.Snapshot()
		require.Equal(t, StateRunning, snapshot.State)
		require.Equal(t, StateRunning, snapshot.Instances[0].State)
		require.WithinDuration(t, time.Now(), time.UnixMilli(snapshot.Time), time.Minute)
		require.Greater(t, snapshot.Ticks, uint64(1000))
		require.Less(t, snapshot.Ticks, uint64(100000))
		time.Sleep(50 * time.Millisecond)
		require.Less(t, emulator.Snapshot().Ticks, snapshot.Ticks+100)
		ticks := make([]quote.Tick, 100)
		count, err := emulator.ReadQuotes("EURUSD",
			uint64(emulator.Settings().Origin)*MicrosecondsInUnit, ticks)
		require.NoError(t, err)
		require.Equal(t, 100, count)
		require.InDelta(t, 1.08412, float64(ticks[0].Price.Bid), 0.01)
		count, err = emulator.ReadQuotes("EURUSD", uint64(time.Now().Add(time.Hour).UnixMicro()),
			ticks)
		require.NoError(t, err)
		require.Zero(t, count)
		rates := make([]quote.MqlRate, 2000)
		count, err = emulator.ReadCandles("XAUUSD", "m1",
			uint64(emulator.Settings().Origin/MillisecondsInUnit), rates)
		require.NoError(t, err)
		require.Greater(t, count, 1400)
		emulator.Pause()
		advanced, err := emulator.Advance(20000)
		require.NoError(t, err)
		require.Equal(t, 20000, advanced)
		snapshot = emulator.Snapshot()
		require.NotEmpty(t, snapshot.Deals)
		require.Greater(t, snapshot.Time, time.Now().Add(30*time.Minute).UnixMilli())
		start := emulator.Settings().Start
		time.Sleep(2 * time.Millisecond)
		require.NoError(t, emulator.Restart())
		require.Greater(t, emulator.Settings().Start, start)
		require.Equal(t, emulator.Settings().Start-DemoHistory, emulator.Settings().Origin)
		require.Zero(t, emulator.Snapshot().Ticks)
		require.Len(t, emulator.Snapshot().Instances, 1)
	}
	{
		require.Equal(t, time.Duration(MaxWait), live(time.Now().Add(time.Hour).UnixMilli()))
		require.Negative(t, live(time.Now().Add(-time.Hour).UnixMilli()))
	}
}

func TestEmulator_Errors(t *testing.T) {
	library := makeLibrary(t)
	_, err := NewEmulator(nil, makeSettings(Source{Provider: "alpha"}))
	require.Error(t, err)
	for _, settings := range []Settings{{Name: "", Sources: []Source{{Provider: "alpha"}}},
		{Name: strings.Repeat("n", MaxNameLength+1), Sources: []Source{{Provider: "alpha"}}},
		{Name: "a"}, {Name: "a", Kind: "other", Sources: []Source{{Provider: "alpha"}}},
		{Name: "a", Balance: -1, Sources: []Source{{Provider: "alpha"}}},
		{Name: "a", Leverage: -1, Sources: []Source{{Provider: "alpha"}}},
		{Name: "a", Currency: "DOLLAR", Sources: []Source{{Provider: "alpha"}}},
		{Name: "a", Speed: -5, Sources: []Source{{Provider: "alpha"}}},
		{Name: "a", From: "yesterday", Sources: []Source{{Provider: "alpha"}}},
		{Name: "a", Sources: []Source{{Provider: "bad/name"}}},
		{Name: "a", Sources: []Source{{Provider: "alpha"}, {Provider: "ALPHA"}}},
		{Name: "a", Sources: []Source{{Provider: "alpha", Symbols: []string{"bad/name"}}}},
		{Name: "a", Sources: []Source{{Provider: "missing"}}},
		{Name: "a", Sources: []Source{{Provider: "alpha", Symbols: []string{"missing"}}}},
		{Name: "a", Robots: make([]Robot, MaxRobots+1), Sources: []Source{{Provider: "alpha"}}}} {
		_, err = NewEmulator(library, settings)
		require.ErrorIs(t, err, ErrInvalid, "%+v", settings)
	}
	_, err = library.CreateProvider(catalog.KindTest, "empty")
	require.NoError(t, err)
	_, err = NewEmulator(library, makeSettings(Source{Provider: "empty"}))
	require.ErrorIs(t, err, ErrInvalid)
}

func TestEmulator_History(t *testing.T) {
	library := makeLibrary(t)
	settings := makeSettings(Source{Provider: "alpha", Symbols: []string{"eurusd"}})
	settings.Balance, settings.Leverage = 1000, 500
	{
		emulator, err := NewEmulator(library, settings)
		require.NoError(t, err)
		defer emulator.Close()
		require.NoError(t, emulator.AttachRobot(Robot{ID: "bot-2", Program: minimax.ID,
			Symbol: "EURUSD", Timeframe: "s5", Magic: 78, Inputs: map[string]float64{"window": 0, "samples": 64,
				"harmonics": 16, "refit": 4, "stop": 5}}))
		count, err := emulator.Advance(TestTicks + 1)
		require.NoError(t, err)
		require.Equal(t, TestTicks, count)
		snapshot := emulator.Snapshot()
		require.Equal(t, TestTicks/60, len(snapshot.History))
		require.Equal(t, AccountPoint{Time: snapshot.History[0].Time, Balance: 1000, Equity: 1000},
			snapshot.History[0])
		require.Equal(t, int64(HistoryStep), snapshot.History[1].Time-snapshot.History[0].Time+
			snapshot.History[0].Time%HistoryStep)
		require.Equal(t, StateRunning, snapshot.Instances[0].State)
		require.Greater(t, snapshot.Instances[0].Trades, 10)
		require.True(t, journalHas(snapshot, "first dip at "))
		require.True(t, journalHas(snapshot, "buy 1.00 EURUSD at"))
		require.True(t, slices.ContainsFunc(snapshot.Deals, func(deal DealRecord) bool {
			return deal.Robot == "bot-2" && strings.HasPrefix(deal.Comment, "[sl")
		}))
		require.NotEqual(t, 1000.0, snapshot.History[len(snapshot.History)-1].Balance)
	}
	{
		emulator, err := NewEmulator(library, settings)
		require.NoError(t, err)
		defer emulator.Close()
		emulator.sampleStep = 1
		count, err := emulator.Advance(TestTicks)
		require.NoError(t, err)
		require.Equal(t, TestTicks, count)
		snapshot := emulator.Snapshot()
		require.LessOrEqual(t, len(snapshot.History), 2*HistoryLimit)
		require.GreaterOrEqual(t, len(snapshot.History), HistoryLimit)
		require.Greater(t, emulator.sampleStep, int64(64))
		for index := 1; index < len(snapshot.History); index++ {
			require.Less(t, snapshot.History[index-1].Time, snapshot.History[index].Time)
		}
		require.NoError(t, emulator.Restart())
		snapshot = emulator.Snapshot()
		require.Empty(t, snapshot.History)
		require.Equal(t, int64(HistoryStep), emulator.sampleStep)
	}
}

func TestEmulator_Inputs(t *testing.T) {
	library := makeLibrary(t)
	settings := makeSettings(Source{Provider: "alpha", Symbols: []string{"eurusd"}})
	second := makeRobot("EURUSD")
	second.ID, second.Magic, second.Stopped = "bot-2", 78, true
	settings.Robots = []Robot{makeRobot("EURUSD"), second}
	emulator, err := NewEmulator(library, settings)
	require.NoError(t, err)
	defer emulator.Close()
	_, err = emulator.Advance(900)
	require.NoError(t, err)
	before := emulator.Plots(0, 0)
	{
		require.ErrorIs(t, emulator.SetRobotInputs("missing", nil), ErrNotFound)
		require.ErrorIs(t, emulator.SetRobotInputs("bot-1", map[string]float64{"unknown": 1}),
			ErrInvalid)
		require.ErrorIs(t, emulator.SetRobotInputs("bot-1", map[string]float64{"fast": 9,
			"slow": 4}), ErrInvalid)
		snapshot := emulator.Snapshot()
		require.Equal(t, "bot-1", snapshot.Instances[0].ID)
		require.Equal(t, StateRunning, snapshot.Instances[0].State)
		require.Equal(t, 3.0, emulator.Settings().Robots[0].Inputs["fast"])
		require.Equal(t, before.Epoch, emulator.Plots(0, 0).Epoch)
		require.Len(t, emulator.Replay().Events, 2)
	}
	{
		require.NoError(t, emulator.SetRobotInputs("bot-1", map[string]float64{"fast": 4,
			"slow": 10}))
		snapshot := emulator.Snapshot()
		require.Len(t, snapshot.Instances, 2)
		require.Equal(t, "bot-1", snapshot.Instances[0].ID)
		require.Equal(t, StateRunning, snapshot.Instances[0].State)
		require.Equal(t, "Fast average 4", snapshot.Instances[0].Plots[0].Title)
		require.True(t, journalHas(snapshot, "robot started again with other inputs"))
		require.True(t, journalHas(snapshot, "started on EURUSD: averages 4/10, volume 0.10"))
		inputs := emulator.Settings().Robots[0].Inputs
		require.Equal(t, 4.0, inputs["fast"])
		require.Equal(t, 10.0, inputs["slow"])
		require.Equal(t, 0.1, inputs["lots"])
		require.Equal(t, uint64(77), emulator.Settings().Robots[0].Magic)
		after := emulator.Plots(before.Epoch, 0)
		require.Greater(t, after.Epoch, before.Epoch)
		require.Empty(t, after.Robots[0].Plots[0].Time)
		require.NoError(t, emulator.SetRobotInputs("bot-2", map[string]float64{"fast": 2}))
		snapshot = emulator.Snapshot()
		require.Equal(t, "bot-2", snapshot.Instances[1].ID)
		require.Equal(t, StateStopped, snapshot.Instances[1].State)
		require.True(t, emulator.Settings().Robots[1].Stopped)
		require.Equal(t, 2.0, emulator.Settings().Robots[1].Inputs["fast"])
	}
	{
		_, err = emulator.Advance(900)
		require.NoError(t, err)
		expected, replay := emulator.Snapshot(), emulator.Replay()
		actions := make([]string, 0, len(replay.Events))
		for _, event := range replay.Events {
			actions = append(actions, fmt.Sprint(event.Ticks, " ", event.Action))
		}
		require.Equal(t, []string{"0 attach", "0 attach", "900 inputs", "900 inputs"}, actions)
		require.Equal(t, 4.0, replay.Events[2].Robot.Inputs["fast"])
		other, err := NewEmulator(library, expected.Settings)
		require.NoError(t, err)
		defer other.Close()
		require.NoError(t, other.Resume(replay))
		restored := waitRestored(t, other)
		require.Equal(t, expected.Deals, restored.Deals)
		require.Equal(t, expected.Account.Balance, restored.Account.Balance)
		require.Equal(t, 4.0, other.Settings().Robots[0].Inputs["fast"])
		require.Equal(t, 2.0, other.Settings().Robots[1].Inputs["fast"])
		require.Equal(t, "Fast average 4", restored.Instances[0].Plots[0].Title)
		other.mutex.Lock()
		other.state = StateRestoring
		other.mutex.Unlock()
		require.ErrorIs(t, other.SetRobotInputs("bot-1", nil), ErrInvalid)
		other.mutex.Lock()
		other.state = StatePaused
		other.mutex.Unlock()
	}
}

func TestEmulator_Money(t *testing.T) {
	library := makeLibrary(t)
	settings := makeSettings(Source{Provider: "alpha", Symbols: []string{"eurusd"}})
	settings.Balance, settings.Robots = 5, []Robot{makeRobot("EURUSD")}
	emulator, err := NewEmulator(library, settings)
	require.NoError(t, err)
	defer emulator.Close()
	var first Snapshot
	{
		count, err := emulator.Advance(TestTicks)
		require.NoError(t, err)
		require.Less(t, count, TestTicks)
		first = emulator.Snapshot()
		require.Equal(t, uint64(count), first.Ticks)
		require.Contains(t, first.Halt, "not enough money: balance 5.00, equity 5.00")
		require.Empty(t, first.Error)
		require.Empty(t, first.Deals)
		last := first.Journal[len(first.Journal)-1]
		require.Equal(t, "replay paused: "+first.Halt, last.Text)
		require.Equal(t, "Emulator", last.Source)
		require.Empty(t, last.Robot)
		require.Equal(t, string(robots.LevelError), last.Level)
		require.Equal(t, first.Time, last.Time)
		require.True(t, journalHas(first, "Not enough money"))
	}
	{
		_, err := emulator.Trade(TradeRequest{Action: ActionOpen, Symbol: "EURUSD", Side: SideBuy,
			Volume: 5})
		require.ErrorIs(t, err, ErrRejected)
		count, err := emulator.Advance(1)
		require.NoError(t, err)
		require.Equal(t, 1, count)
		require.Empty(t, emulator.Snapshot().Halt)
	}
	{
		emulator.Start()
		require.Eventually(t, func() bool {
			return emulator.Snapshot().Halt != ""
		}, 10*time.Second, time.Millisecond)
		require.Eventually(t, func() bool {
			return emulator.Snapshot().State == StatePaused
		}, 10*time.Second, time.Millisecond)
		second := emulator.Snapshot()
		require.True(t, second.Paused)
		require.Greater(t, second.Ticks, first.Ticks+1)
		require.Less(t, second.Ticks, uint64(TestTicks))
		restored, err := NewEmulator(library, settings)
		require.NoError(t, err)
		defer restored.Close()
		require.NoError(t, restored.Resume(emulator.Replay()))
		actual := waitRestored(t, restored)
		require.Equal(t, StatePaused, actual.State)
		require.Equal(t, second.Halt, actual.Halt)
		expected, last := second.Journal[len(second.Journal)-1], actual.Journal[len(actual.Journal)-1]
		require.Equal(t, "replay paused: "+second.Halt, last.Text)
		require.Equal(t, expected.Time, last.Time)
		requireSameState(t, second, actual)
		restored.Start()
		require.Eventually(t, func() bool {
			return restored.Snapshot().Ticks > second.Ticks && restored.Snapshot().Halt != ""
		}, 10*time.Second, time.Millisecond)
	}
	{
		require.NoError(t, emulator.Restart())
		require.Empty(t, emulator.Snapshot().Halt)
		require.False(t, journalHas(emulator.Snapshot(), "replay paused"))
		require.Zero(t, emulator.Snapshot().Ticks)
	}
}

func TestEmulator_Pacing(t *testing.T) {
	library := makeLibrary(t)
	{
		emulator, err := NewEmulator(library, makeSettings(Source{Provider: "beta",
			Symbols: []string{"btcusdt"}}))
		require.NoError(t, err)
		require.Equal(t, StatePaused, emulator.Snapshot().State)
		emulator.Start()
		emulator.Start()
		require.Eventually(t, func() bool {
			return emulator.Snapshot().State == StateFinished
		}, 10*time.Second, 5*time.Millisecond)
		snapshot := emulator.Snapshot()
		require.Equal(t, uint64(TestTicks/2), snapshot.Ticks)
		require.True(t, snapshot.Symbols[0].Finished)
		require.True(t, journalHas(snapshot, "test data is over"))
		emulator.Start()
		require.Equal(t, StateFinished, emulator.Snapshot().State)
		emulator.Pause()
		require.Equal(t, StateFinished, emulator.Snapshot().State)
		require.NoError(t, emulator.Restart())
		require.Equal(t, StatePaused, emulator.Snapshot().State)
		require.Zero(t, emulator.Snapshot().Ticks)
		emulator.Close()
	}
	{
		settings := makeSettings(Source{Provider: "beta", Symbols: []string{"btcusdt"}})
		settings.Speed, settings.Paused = 20, false
		emulator, err := NewEmulator(library, settings)
		require.NoError(t, err)
		emulator.Start()
		require.Eventually(t, func() bool {
			return emulator.Snapshot().Ticks >= 3
		}, 10*time.Second, 5*time.Millisecond)
		require.Equal(t, StateRunning, emulator.Snapshot().State)
		emulator.Pause()
		snapshot := emulator.Snapshot()
		require.Equal(t, StatePaused, snapshot.State)
		require.True(t, snapshot.Paused)
		require.Less(t, snapshot.Ticks, uint64(TestTicks/4))
		time.Sleep(20 * time.Millisecond)
		require.Equal(t, snapshot.Ticks, emulator.Snapshot().Ticks)
		require.ErrorIs(t, emulator.SetSpeed(-3), ErrInvalid)
		require.NoError(t, emulator.SetSpeed(0))
		require.Equal(t, DefaultEmulator().Speed, emulator.Settings().Speed)
		require.NoError(t, emulator.SetSpeed(SpeedMax))
		require.ErrorIs(t, emulator.Rename(" "), ErrInvalid)
		require.NoError(t, emulator.Rename(" Second "))
		require.Equal(t, "Second", emulator.Settings().Name)
		emulator.Start()
		require.Eventually(t, func() bool {
			return emulator.Snapshot().State == StateFinished
		}, 10*time.Second, 5*time.Millisecond)
		emulator.Close()
	}
	{
		emulator := &Emulator{}
		emulator.anchored, emulator.anchorReal = true, time.Now().Add(-time.Hour)
		require.Negative(t, emulator.due(1000, 1))
		require.WithinDuration(t, time.Now(), emulator.anchorReal, time.Second)
		require.Equal(t, MaxWait, emulator.due(1000+3600*1000, 1))
		require.Equal(t, int64(1000+3600*1000), emulator.anchorModel)
	}
}

func TestEmulator_Plots(t *testing.T) {
	library := makeLibrary(t)
	emulator, err := NewEmulator(library, makeSettings(Source{Provider: "alpha",
		Symbols: []string{"eurusd"}}))
	require.NoError(t, err)
	defer emulator.Close()
	first := emulator.Plots(0, 0)
	require.NotZero(t, first.Epoch)
	require.Empty(t, first.Robots)
	require.NoError(t, emulator.AttachRobot(makeRobot("EURUSD")))
	require.Equal(t, []robots.Plot{{Key: "fast", Title: "Fast average 3", Format: "price"},
		{Key: "slow", Title: "Slow average 8", Format: "price"}}, emulator.Snapshot().Instances[0].Plots)
	_, err = emulator.Advance(1000)
	require.NoError(t, err)
	plots := emulator.Plots(0, 0)
	require.Greater(t, plots.Epoch, first.Epoch)
	require.Equal(t, emulator.Snapshot().Time, plots.Time)
	require.Len(t, plots.Robots, 1)
	record := plots.Robots[0]
	require.Equal(t, "bot-1", record.Robot)
	require.Equal(t, robots.MaCrossID, record.Program)
	require.Equal(t, "MA Cross", record.Name)
	require.Equal(t, "EURUSD", record.Symbol)
	require.Len(t, record.Plots, 2)
	fast, slow := record.Plots[0], record.Plots[1]
	require.Equal(t, "fast", fast.Key)
	require.Greater(t, len(fast.Time), 20)
	require.Len(t, fast.Value, len(fast.Time))
	require.Len(t, slow.Time, len(fast.Time)-5)
	require.True(t, slices.IsSorted(fast.Time))
	require.LessOrEqual(t, fast.Time[len(fast.Time)-1], plots.Time)
	for _, value := range fast.Value {
		require.InDelta(t, 1.1, value, 0.01)
	}
	{
		middle := fast.Time[len(fast.Time)/2]
		tail := emulator.Plots(plots.Epoch, middle).Robots[0].Plots[0]
		require.Equal(t, middle, tail.Time[0])
		require.Equal(t, fast.Time[len(fast.Time)/2:], tail.Time)
		require.Equal(t, fast.Value[len(fast.Value)/2:], tail.Value)
		require.Empty(t, emulator.Plots(plots.Epoch, plots.Time+1).Robots[0].Plots[0].Time)
		require.Len(t, emulator.Plots(plots.Epoch+7, plots.Time+1).Robots[0].Plots[0].Time,
			len(fast.Time))
	}
	{
		require.NoError(t, emulator.SetRobotActive("bot-1", false))
		require.NoError(t, emulator.SetRobotActive("bot-1", false))
		stopped := emulator.Plots(plots.Epoch, 0)
		require.Equal(t, plots.Epoch, stopped.Epoch)
		line := stopped.Robots[0].Plots[0]
		require.Len(t, line.Time, len(fast.Time)+1)
		require.True(t, math.IsNaN(line.Value[len(line.Value)-1]))
		require.Equal(t, plots.Time, line.Time[len(line.Time)-1])
		require.NoError(t, emulator.SetRobotActive("bot-1", true))
		_, err = emulator.Advance(1000)
		require.NoError(t, err)
		line = emulator.Plots(plots.Epoch, 0).Robots[0].Plots[0]
		require.Greater(t, len(line.Time), 2*len(fast.Time))
		require.False(t, math.IsNaN(line.Value[len(line.Value)-1]))
		require.True(t, math.IsNaN(line.Value[len(fast.Time)]))
	}
	{
		other := makeRobot("EURUSD")
		other.ID, other.Magic, other.Program, other.Inputs = "bot-2", 78, minimax.ID,
			map[string]float64{"window": 0, "samples": 64, "harmonics": 16, "refit": 4,
				"lots": 0.01}
		require.NoError(t, emulator.AttachRobot(other))
		require.Equal(t, minimax.WaitBand, emulator.Snapshot().Instances[1].Wait)
		require.Empty(t, emulator.Snapshot().Instances[0].Wait)
		_, err = emulator.Advance(500)
		require.NoError(t, err)
		require.Empty(t, emulator.Snapshot().Instances[1].Wait)
		both := emulator.Plots(plots.Epoch, 0)
		require.Greater(t, both.Epoch, plots.Epoch)
		require.Len(t, both.Robots, 2)
		require.Equal(t, "bot-2", both.Robots[1].Robot)
		require.Len(t, both.Robots[1].Plots, 4)
		require.Len(t, both.Robots[1].Plots[0].Time, 500+1)
		zone, upper, lower := both.Robots[1].Plots[1], both.Robots[1].Plots[2],
			both.Robots[1].Plots[3]
		require.Equal(t, robots.Plot{Key: "upper", Title: "Upper level",
			Format: robots.FormatPrice, Kind: robots.KindLine, Fill: "lower"}, upper.Plot)
		require.Equal(t, robots.Plot{Key: "lower", Title: "Lower level",
			Format: robots.FormatPrice, Kind: robots.KindLine}, lower.Plot)
		require.Greater(t, upper.Value[500], both.Robots[1].Plots[0].Value[500])
		require.Less(t, lower.Value[500], both.Robots[1].Plots[0].Value[500])
		require.Equal(t, robots.Plot{Key: "zone", Title: "Window", Kind: robots.KindArea}, zone.Plot)
		require.Len(t, zone.Time, 500)
		require.Equal(t, both.Robots[1].Plots[0].Time[500], zone.Time[499])
		require.Equal(t, 63.0, zone.Value[0])
		require.Equal(t, 63.0, zone.Value[499])
		require.True(t, journalHas(emulator.Snapshot(), "64 ticks of the history taken: 64 of 64"))
		require.Empty(t, both.Robots[0].Spectra)
		require.Len(t, both.Robots[1].Spectra, 3)
		shown, curve := both.Robots[1].Spectra[0], both.Robots[1].Spectra[2]
		window := both.Robots[1].Spectra[1]
		require.Equal(t, robots.Plot{Key: "window", Title: "Price in the window",
			Pane: "Fourier spectrum", Format: robots.FormatPrice, Kind: robots.KindCurve},
			window.Plot)
		require.Equal(t, shown.Time, window.Time)
		require.Equal(t, shown.Span, window.Span)
		require.Len(t, window.Levels, 64)
		require.Greater(t, window.Base, 1.0)
		require.Equal(t, robots.Plot{Key: "restored", Title: "Restored price",
			Format: robots.FormatPrice, Kind: robots.KindCurve}, curve.Plot)
		require.Equal(t, curve.Plot, emulator.Snapshot().Instances[1].Plots[6])
		require.Equal(t, shown.Time, curve.Time)
		require.Len(t, curve.Levels, minimax.CurvePoints)
		require.Greater(t, curve.Base, 1.0)
		require.Zero(t, curve.Levels[0])
		require.Greater(t, curve.Span, int64(0))
		require.Zero(t, shown.Base)
		require.Equal(t, robots.Plot{Key: "spectrum", Title: "Amplitude", Pane: "Fourier spectrum",
			Kind: robots.KindSpectrum, Unit: "ticks"}, shown.Plot)
		require.Equal(t, shown.Plot, emulator.Snapshot().Instances[1].Plots[4])
		require.Len(t, shown.Levels, 64)
		require.Equal(t, 16.0, shown.Top)
		require.Equal(t, 63.0, shown.Window)
		require.Greater(t, shown.Picked, 2.0)
		require.LessOrEqual(t, shown.Picked, shown.Window)
		require.LessOrEqual(t, shown.Time, both.Time)
		require.Greater(t, shown.Time, both.Time-10000)
		require.Equal(t, shown, emulator.Plots(both.Epoch, both.Time+1).Robots[1].Spectra[0])
		require.Greater(t, shown.Span, int64(0))
		require.Less(t, shown.Span, int64(100000))
		last := emulator.Spectra(math.MaxInt64)
		require.Equal(t, both.Epoch, last.Epoch)
		require.Len(t, last.Robots, 1)
		require.Equal(t, "bot-2", last.Robots[0].Robot)
		require.Empty(t, last.Robots[0].Plots)
		require.Equal(t, shown, last.Robots[0].Spectra[0])
		first := emulator.Spectra(0).Robots[0].Spectra[0]
		require.Less(t, first.Time, shown.Time)
		require.Len(t, first.Levels, 64)
		middle := (first.Time + shown.Time) / 2
		earlier := emulator.Spectra(middle).Robots[0].Spectra[0]
		require.LessOrEqual(t, earlier.Time, middle)
		require.Greater(t, earlier.Time, first.Time)
		require.NotEqual(t, shown.Levels, earlier.Levels)
		require.Equal(t, first, emulator.Spectra(first.Time).Robots[0].Spectra[0])
		require.NoError(t, emulator.RemoveRobot("bot-1"))
		require.Len(t, emulator.Plots(both.Epoch, 0).Robots, 1)
		require.NoError(t, emulator.Restart())
		again := emulator.Plots(both.Epoch, both.Time)
		require.Greater(t, again.Epoch, both.Epoch)
		require.Empty(t, again.Robots[0].Plots[0].Time)
		require.Empty(t, again.Robots[0].Spectra[0].Levels)
		require.Empty(t, again.Robots[0].Spectra[1].Levels)
		require.Empty(t, again.Robots[0].Spectra[2].Levels)
		require.Empty(t, emulator.Spectra(math.MaxInt64).Robots)
		require.NoError(t, emulator.SetRobotActive("bot-2", false))
		require.NoError(t, emulator.SetRobotActive("bot-2", true))
		require.Len(t, emulator.Plots(again.Epoch, 0).Robots[0].Spectra, 3)
	}
}

func TestEmulator_Replay(t *testing.T) {
	library := makeLibrary(t)
	settings := makeSettings(Source{Provider: "alpha"}, Source{Provider: "beta"})
	settings.Currency, settings.Balance, settings.Hedging = "chf", 5000, true
	emulator, err := NewEmulator(library, settings)
	require.NoError(t, err)
	defer emulator.Close()
	{
		snapshot := emulator.Snapshot()
		require.Equal(t, "emulator", snapshot.Kind)
		require.Equal(t, Account{Balance: 5000, Equity: 5000, Free: 5000, Currency: "CHF",
			Leverage: DefaultEmulator().Leverage, Hedging: true}, snapshot.Account)
		names := make([]string, 0, len(snapshot.Symbols))
		for _, symbol := range snapshot.Symbols {
			names = append(names, symbol.Name)
			require.Zero(t, symbol.Bid)
			require.Zero(t, symbol.Time)
		}
		require.Equal(t, []string{"EURUSD", "GBPUSD", "BTCUSDT", "EURUSD.BETA"}, names)
		require.Equal(t, SymbolRecord{Name: "GBPUSD", Provider: "alpha", Source: "GBPUSD.m1",
			Data: quote.DataCandles, Timeframe: "m1", Digits: 5, Point: 1e-5,
			ContractSize: 100000, Base: "GBP", Profit: "CHF"}, snapshot.Symbols[1])
		require.Equal(t, 2, snapshot.Symbols[2].Digits)
		require.Equal(t, float64(1), snapshot.Symbols[2].ContractSize)
		require.Equal(t, "CHF", snapshot.Symbols[2].Profit)
		require.True(t, journalHas(snapshot, "4 symbols of 2 providers"))
		require.True(t, journalHas(snapshot, "GBPUSD: no symbol converts USD to CHF"))
		require.Empty(t, snapshot.Positions)
		require.NotNil(t, snapshot.Deals)
		require.NotNil(t, snapshot.Orders)
	}
	{
		last := int64(0)
		for range 40 {
			count, err := emulator.Advance(1)
			require.NoError(t, err)
			require.Equal(t, 1, count)
			snapshot := emulator.Snapshot()
			require.GreaterOrEqual(t, snapshot.Time, last)
			last = snapshot.Time
		}
		snapshot := emulator.Snapshot()
		require.Equal(t, uint64(40), snapshot.Ticks)
		start := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC).UnixMilli()
		require.Equal(t, start+12000, last)
		require.Equal(t, uint64(13), snapshot.Symbols[0].Ticks)
		require.Equal(t, uint64(1), snapshot.Symbols[1].Ticks)
		require.Equal(t, 1.27, snapshot.Symbols[1].Bid)
		require.InDelta(t, 1.27003, snapshot.Symbols[1].Ask, 1e-9)
		require.Equal(t, start, snapshot.Symbols[1].Time)
		require.Equal(t, uint64(13), snapshot.Symbols[2].Ticks)
		require.LessOrEqual(t, snapshot.Symbols[0].Low, snapshot.Symbols[0].Open)
		require.GreaterOrEqual(t, snapshot.Symbols[0].High, snapshot.Symbols[0].Bid)
	}
	{
		count, err := emulator.Advance(3 * TestTicks)
		require.NoError(t, err)
		require.Equal(t, 2*TestTicks+CandlePhases*TestCandles-40, count)
		count, err = emulator.Advance(10)
		require.NoError(t, err)
		require.Zero(t, count)
		snapshot := emulator.Snapshot()
		require.Equal(t, uint64(CandlePhases*TestCandles), snapshot.Symbols[1].Ticks)
		open := 1.27 + 0.00011*float64((TestCandles-1)%7)
		require.InDelta(t, open+0.00021, snapshot.Symbols[1].Bid, 1e-9)
		require.InDelta(t, 1.27066+0.00041, snapshot.Symbols[1].High, 1e-9)
		require.InDelta(t, 1.27-0.00031, snapshot.Symbols[1].Low, 1e-9)
		for _, symbol := range snapshot.Symbols {
			require.True(t, symbol.Finished)
		}
	}
	{
		settings := makeSettings(Source{Provider: "alpha", Symbols: []string{"EURUSD"}})
		settings.From = "2024-01-02"
		other, err := NewEmulator(library, settings)
		require.NoError(t, err)
		count, err := other.Advance(2 * TestTicks)
		require.NoError(t, err)
		require.Equal(t, TestTicks, count)
		settings.From = "2024-01-03"
		other, err = NewEmulator(library, settings)
		require.NoError(t, err)
		count, err = other.Advance(10)
		require.NoError(t, err)
		require.Zero(t, count)
		require.True(t, journalHas(other.Snapshot(), "EURUSD: no test data in 'alpha/EURUSD'"))
	}
}

func TestEmulator_Resume(t *testing.T) {
	library := makeLibrary(t)
	settings := makeSettings(Source{Provider: "alpha", Symbols: []string{"eurusd"}})
	settings.Robots = []Robot{makeRobot("EURUSD")}
	emulator, err := NewEmulator(library, settings)
	require.NoError(t, err)
	defer emulator.Close()
	advance := func(target *Emulator, ticks int) {
		count, err := target.Advance(ticks)
		require.NoError(t, err)
		require.Equal(t, ticks, count)
	}
	{
		advance(emulator, 700)
		second := makeRobot("EURUSD")
		second.ID, second.Magic, second.Inputs = "bot-2", 78, map[string]float64{"fast": 5}
		require.NoError(t, emulator.AttachRobot(second))
		advance(emulator, 500)
		_, err = emulator.Trade(TradeRequest{Action: ActionOpen, Symbol: "EURUSD", Side: SideSell,
			Volume: 0.3, Comment: "by hand"})
		require.NoError(t, err)
		_, err = emulator.Trade(TradeRequest{Action: ActionOpen, Symbol: "missing", Side: SideBuy,
			Volume: 0.1})
		require.Error(t, err)
		advance(emulator, 400)
		require.NoError(t, emulator.SetRobotActive("bot-1", false))
		advance(emulator, 600)
		require.NoError(t, emulator.SetRobotActive("bot-1", true))
		third := makeRobot("EURUSD")
		third.ID, third.Magic = "bot-3", 79
		require.NoError(t, emulator.AttachRobot(third))
		require.NoError(t, emulator.RemoveRobot("bot-3"))
		advance(emulator, 800)
	}
	expected, replay := emulator.Snapshot(), emulator.Replay()
	{
		require.Equal(t, uint64(3000), replay.Ticks)
		require.Equal(t, settings.ID, replay.ID)
		actions := make([]string, 0, len(replay.Events))
		for _, event := range replay.Events {
			actions = append(actions, fmt.Sprint(event.Ticks, " ", event.Action))
		}
		require.Equal(t, []string{"0 attach", "700 attach", "1200 trade", "1600 stop", "2200 start",
			"2200 attach", "2200 remove"}, actions)
		require.Greater(t, len(expected.Deals), 4)
		require.Len(t, expected.Instances, 2)
		replay.Events[1].Robot.Inputs["fast"] = 99
		require.Equal(t, 5.0, emulator.Replay().Events[1].Robot.Inputs["fast"])
		replay = emulator.Replay()
	}
	{
		other, err := NewEmulator(library, expected.Settings)
		require.NoError(t, err)
		defer other.Close()
		require.NoError(t, other.Resume(replay))
		require.Equal(t, expected.Robots, other.Settings().Robots)
		require.Equal(t, replay, other.Replay())
		ticks, events := other.Progress()
		require.Equal(t, uint64(3000), ticks)
		require.Equal(t, len(replay.Events), events)
		actual := waitRestored(t, other)
		require.Equal(t, StatePaused, actual.State)
		require.Zero(t, actual.Resume)
		requireSameState(t, expected, actual)
		require.Equal(t, replay, other.Replay())
		advance(emulator, 500)
		advance(other, 500)
		requireSameState(t, emulator.Snapshot(), other.Snapshot())
		require.NoError(t, other.Resume(replay))
		requireSameState(t, expected, waitRestored(t, other))
	}
	{
		settings := expected.Settings
		settings.Paused, settings.Robots = false, nil
		other, err := NewEmulator(library, settings)
		require.NoError(t, err)
		defer other.Close()
		other.Start()
		require.NoError(t, other.Resume(replay))
		other.Pause()
		actual := waitRestored(t, other)
		require.Equal(t, StatePaused, actual.State)
		require.Equal(t, uint64(3000), actual.Ticks)
		require.Equal(t, expected.Deals, actual.Deals)
		require.Equal(t, expected.Robots, actual.Robots)
		other.Start()
		require.Eventually(t, func() bool {
			return other.Snapshot().State == StateFinished
		}, 20*time.Second, time.Millisecond)
		require.Equal(t, uint64(TestTicks), other.Snapshot().Ticks)
	}
	{
		other, err := NewEmulator(library, expected.Settings)
		require.NoError(t, err)
		defer other.Close()
		long := Replay{ID: replay.ID, Ticks: 10 * TestTicks, Events: []Event{{Ticks: 9 * TestTicks,
			Action: EventRemove, ID: "bot-2"}, {Ticks: 9 * TestTicks, Action: EventRemove,
			ID: "missing"}, {Ticks: 9 * TestTicks, Action: "unknown"}}}
		require.NoError(t, other.Resume(long))
		actual := waitRestored(t, other)
		require.Equal(t, uint64(TestTicks), actual.Ticks)
		require.Empty(t, actual.Instances)
		require.True(t, journalHas(actual, "saved action 'remove' was not repeated"))
		require.ErrorIs(t, other.Resume(Replay{Ticks: 5, Events: []Event{{Ticks: 6}}}), ErrInvalid)
		require.ErrorIs(t, other.Resume(Replay{Ticks: 5, Events: []Event{{Ticks: 4}, {Ticks: 3}}}),
			ErrInvalid)
		require.Equal(t, uint64(TestTicks), other.Snapshot().Ticks)
	}
	{
		other, err := NewEmulator(library, expected.Settings)
		require.NoError(t, err)
		defer other.Close()
		other.mutex.Lock()
		other.state = StateRestoring
		other.mutex.Unlock()
		_, err = other.Advance(1)
		require.ErrorIs(t, err, ErrInvalid)
		require.ErrorContains(t, err, "restoring")
		require.ErrorIs(t, other.AttachRobot(makeRobot("EURUSD")), ErrInvalid)
		require.ErrorIs(t, other.RemoveRobot("bot-1"), ErrInvalid)
		require.ErrorIs(t, other.SetRobotActive("bot-1", false), ErrInvalid)
		_, err = other.Trade(TradeRequest{Action: ActionOpen, Symbol: "EURUSD", Side: SideBuy,
			Volume: 0.1})
		require.ErrorIs(t, err, ErrInvalid)
		other.Pause()
		require.True(t, other.Settings().Paused)
		other.mutex.Lock()
		other.state = StatePaused
		other.mutex.Unlock()
	}
}

func TestEmulator_Robot(t *testing.T) {
	library := makeLibrary(t)
	emulator, err := NewEmulator(library, makeSettings(Source{Provider: "alpha",
		Symbols: []string{"eurusd"}}))
	require.NoError(t, err)
	defer emulator.Close()
	{
		bad := makeRobot("EURUSD")
		bad.ID = ""
		require.ErrorIs(t, emulator.AttachRobot(bad), ErrInvalid)
		bad = makeRobot("EURUSD")
		bad.Program = "missing"
		require.ErrorIs(t, emulator.AttachRobot(bad), ErrInvalid)
		bad = makeRobot("GBPUSD")
		require.ErrorIs(t, emulator.AttachRobot(bad), ErrInvalid)
		bad = makeRobot("EURUSD")
		bad.Timeframe = "x9"
		require.ErrorIs(t, emulator.AttachRobot(bad), ErrInvalid)
		bad = makeRobot("EURUSD")
		bad.Magic = 0
		require.ErrorIs(t, emulator.AttachRobot(bad), ErrInvalid)
		bad = makeRobot("EURUSD")
		bad.Inputs = map[string]float64{"unknown": 1}
		require.ErrorIs(t, emulator.AttachRobot(bad), ErrInvalid)
		require.ErrorIs(t, emulator.RemoveRobot("missing"), ErrNotFound)
		require.ErrorIs(t, emulator.SetRobotActive("missing", true), ErrNotFound)
	}
	{
		require.NoError(t, emulator.AttachRobot(makeRobot("EURUSD")))
		require.ErrorIs(t, emulator.AttachRobot(makeRobot("EURUSD")), ErrInvalid)
		other := makeRobot("EURUSD")
		other.ID = "bot-2"
		require.ErrorIs(t, emulator.AttachRobot(other), ErrInvalid)
		snapshot := emulator.Snapshot()
		require.Len(t, snapshot.Instances, 1)
		require.Equal(t, StateRunning, snapshot.Instances[0].State)
		require.Equal(t, "MA Cross", snapshot.Instances[0].Name)
		require.True(t, journalHas(snapshot, "started on EURUSD: averages 3/8, volume 0.10"))
		require.NotZero(t, snapshot.Time)
		for _, record := range snapshot.Journal {
			require.Equal(t, snapshot.Time, record.Time)
			require.Equal(t, record.Source != snapshot.Name, record.Robot == "bot-1")
		}
	}
	{
		count, err := emulator.Advance(TestTicks)
		require.NoError(t, err)
		require.Equal(t, TestTicks, count)
		snapshot := emulator.Snapshot()
		instance := snapshot.Instances[0]
		require.Equal(t, StateRunning, instance.State, instance.Error)
		require.Greater(t, instance.Trades, 5)
		require.Equal(t, snapshot.Deals[0].Time, instance.First)
		require.Greater(t, instance.Wins, 0)
		require.Less(t, instance.Wins, instance.Trades)
		require.Len(t, instance.Curve, instance.Trades)
		require.InDelta(t, instance.Profit, instance.Curve[len(instance.Curve)-1], 1e-9)
		require.Greater(t, instance.Drawdown, 0.0)
		require.True(t, journalHas(snapshot, "buy 0.10 EURUSD at"))
		require.True(t, journalHas(snapshot, "sell 0.10 EURUSD at"))
		require.True(t, journalHas(snapshot, "trailing stop of #"))
		require.True(t, journalHas(snapshot, "closed at"))
		require.False(t, journalHas(snapshot, "rejected"))
		entries, profit := map[string]int{}, 0.0
		for _, deal := range snapshot.Deals {
			require.Equal(t, "EURUSD", deal.Symbol)
			require.Equal(t, "bot-1", deal.Robot)
			require.Equal(t, uint64(77), deal.Magic)
			require.Equal(t, 0.1, deal.Volume)
			entries[deal.Entry]++
			profit += deal.Profit
		}
		require.Equal(t, instance.Trades, entries["out"])
		require.GreaterOrEqual(t, entries["in"], entries["out"])
		require.InDelta(t, instance.Profit, profit, 1e-6)
		require.InDelta(t, DefaultEmulator().Balance+profit, snapshot.Account.Balance, 1e-6)
		for _, position := range snapshot.Positions {
			require.Equal(t, "bot-1", position.Robot)
			require.NotZero(t, position.Stop)
			require.NotZero(t, position.Take)
		}
	}
	{
		require.NoError(t, emulator.SetRobotActive("bot-1", false))
		snapshot := emulator.Snapshot()
		require.Equal(t, StateStopped, snapshot.Instances[0].State)
		require.True(t, snapshot.Robots[0].Stopped)
		require.True(t, journalHas(snapshot, "stopped (reason 1)"))
		require.NoError(t, emulator.SetRobotActive("bot-1", true))
		require.Equal(t, StateRunning, emulator.Snapshot().Instances[0].State)
		require.NoError(t, emulator.Restart())
		snapshot = emulator.Snapshot()
		require.Equal(t, StateRunning, snapshot.Instances[0].State)
		require.Zero(t, snapshot.Instances[0].Trades)
		require.Zero(t, snapshot.Instances[0].First)
		require.Empty(t, snapshot.Deals)
		require.Equal(t, DefaultEmulator().Balance, snapshot.Account.Balance)
		require.NoError(t, emulator.RemoveRobot("bot-1"))
		require.Empty(t, emulator.Snapshot().Instances)
		require.Empty(t, emulator.Settings().Robots)
	}
	{
		settings := makeSettings(Source{Provider: "alpha", Symbols: []string{"eurusd"}})
		broken := makeRobot("EURUSD")
		broken.Program = "missing"
		stopped := makeRobot("EURUSD")
		stopped.ID, stopped.Magic, stopped.Stopped = "bot-2", 78, true
		settings.Robots = []Robot{broken, stopped}
		other, err := NewEmulator(library, settings)
		require.NoError(t, err)
		snapshot := other.Snapshot()
		require.Equal(t, StateError, snapshot.Instances[0].State)
		require.Contains(t, snapshot.Instances[0].Error, "unknown robot 'missing'")
		require.Equal(t, StateStopped, snapshot.Instances[1].State)
		err = other.SetRobotActive("bot-1", true)
		require.ErrorIs(t, err, ErrInvalid)
		require.ErrorContains(t, err, "unknown robot")
		require.Equal(t, StateError, other.Snapshot().Instances[0].State)
		_, err = other.Advance(100)
		require.NoError(t, err)
		require.Empty(t, other.Snapshot().Deals)
		other.Close()
	}
}

func TestEmulator_Start(t *testing.T) {
	library := makeLibrary(t)
	start := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC).UnixMilli()
	{
		settings := makeSettings(Source{Provider: "alpha", Symbols: []string{"eurusd"}})
		settings.Start, settings.From = start+1000500, "2024-01-03"
		emulator, err := NewEmulator(library, settings)
		require.NoError(t, err)
		defer emulator.Close()
		require.Equal(t, start+1001000, emulator.Snapshot().Time)
		count, err := emulator.Advance(1)
		require.NoError(t, err)
		require.Equal(t, 1, count)
		require.Equal(t, start+1001000, emulator.Snapshot().Symbols[0].Time)
		count, err = emulator.Advance(TestTicks)
		require.NoError(t, err)
		require.Equal(t, TestTicks-1002, count)
	}
	{
		settings := makeSettings(Source{Provider: "alpha", Symbols: []string{"gbpusd.m1"}})
		settings.Start = start + 90000
		emulator, err := NewEmulator(library, settings)
		require.NoError(t, err)
		defer emulator.Close()
		count, err := emulator.Advance(TestTicks)
		require.NoError(t, err)
		require.Equal(t, CandlePhases*(TestCandles-2), count)
		settings.Start = -1
		_, err = NewEmulator(library, settings)
		require.ErrorIs(t, err, ErrInvalid)
	}
}

func TestEmulator_TickAllocations(t *testing.T) {
	library := makeLibrary(t)
	emulator, err := NewEmulator(library, makeSettings(Source{Provider: "alpha",
		Symbols: []string{"eurusd"}}))
	require.NoError(t, err)
	defer emulator.Close()
	robot := makeRobot("EURUSD")
	robot.Timeframe, robot.Inputs = "h4", map[string]float64{"fast": 500, "slow": 1000}
	require.NoError(t, emulator.AttachRobot(robot))
	count, err := emulator.Advance(100)
	require.NoError(t, err)
	require.Equal(t, 100, count)
	var failure error
	allocations := testing.AllocsPerRun(2000, func() {
		if _, err := emulator.Advance(1); err != nil {
			failure = err
		}
	})
	require.Zero(t, allocations)
	require.NoError(t, failure)
	snapshot := emulator.Snapshot()
	require.Equal(t, uint64(2101), snapshot.Ticks)
	require.Equal(t, StateRunning, snapshot.Instances[0].State)
}

func TestEmulator_Ticks(t *testing.T) {
	library := makeLibrary(t)
	start := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC).UnixMilli()
	all := types.Uint(types.CopyTicksAll)
	var played, ticks []types.MqlTick
	{
		reference, err := NewEmulator(library, makeSettings(Source{Provider: "alpha",
			Symbols: []string{"eurusd"}}))
		require.NoError(t, err)
		defer reference.Close()
		require.Equal(t, types.Int(0), reference.virtual.CopyTicks("EURUSD", &played, all, 0, 10))
		_, err = reference.Advance(TestTicks)
		require.NoError(t, err)
		require.Equal(t, types.Int(TestTicks), reference.virtual.CopyTicks("EURUSD", &played, all,
			0, 1<<20))
		require.Equal(t, types.Long(start), played[0].TimeMsc)
		require.Equal(t, types.Long(start+(TestTicks-1)*1000), played[TestTicks-1].TimeMsc)
		require.Equal(t, types.Uint(types.TickFlagBid|types.TickFlagAsk), played[0].Flags)
		require.InDelta(t, 0.00008, float64(played[7].Ask-played[7].Bid), 1e-9)
	}
	{
		settings := makeSettings(Source{Provider: "alpha", Symbols: []string{"eurusd"}})
		settings.Start = start + 3000500
		emulator, err := NewEmulator(library, settings)
		require.NoError(t, err)
		defer emulator.Close()
		server := emulator.virtual
		require.Equal(t, types.Int(virtual.DefaultTicks), server.CopyTicks("EURUSD", &ticks, all,
			0, 0))
		require.Equal(t, played[3001-virtual.DefaultTicks:3001], ticks)
		require.Equal(t, types.Int(5), server.CopyTicks("EURUSD", &ticks, all, 0, 5))
		require.Equal(t, played[2996:3001], ticks)
		require.Equal(t, types.Int(3001), server.CopyTicks("EURUSD", &ticks, all, 0, 1<<20))
		require.Equal(t, played[:3001], ticks)
		require.Equal(t, types.Int(700), server.CopyTicks("EURUSD", &ticks, all, 0, 700))
		require.Equal(t, played[2301:3001], ticks)
		_, err = emulator.Advance(40)
		require.NoError(t, err)
		require.Equal(t, types.Int(100), server.CopyTicks("EURUSD", &ticks, all, 0, 100))
		require.Equal(t, played[2941:3041], ticks)
		var last types.MqlTick
		require.True(t, server.SymbolInfoTick("EURUSD", &last))
		require.Equal(t, last, ticks[99])
		from := types.Ulong(start + 2990000)
		require.Equal(t, types.Int(20), server.CopyTicks("EURUSD", &ticks, all, from, 20))
		require.Equal(t, played[2990:3010], ticks)
		require.Equal(t, types.Int(51), server.CopyTicks("EURUSD", &ticks, all, from, 5000))
		require.Equal(t, played[2990:3041], ticks)
		require.Equal(t, types.Int(11), server.CopyTicksRange("EURUSD", &ticks, all, from+1,
			from+11000))
		require.Equal(t, played[2991:3002], ticks)
		require.Equal(t, types.Int(41), server.CopyTicksRange("EURUSD", &ticks, all, from+10000, 0))
		require.Equal(t, played[3000:3041], ticks)
		require.Equal(t, types.Int(0), server.CopyTicksRange("EURUSD", &ticks, all,
			from+60000, 0))
		require.Equal(t, types.Int(-1), server.CopyTicks("GBPUSD", &ticks, all, 0, 5))
		require.Equal(t, types.Int(types.ErrMarketUnknownSymbol), server.GetLastError())
		require.Error(t, emulator.archive.Recent("GBPUSD", 5, &ticks))
		require.Error(t, emulator.archive.Range("GBPUSD", 0, 1, 5, &ticks))
		require.NoError(t, emulator.archive.Recent("EURUSD", 0, &ticks))
		require.NoError(t, emulator.archive.Range("EURUSD", 0, 1, 0, &ticks))
	}
	{
		settings := makeSettings(Source{Provider: "alpha", Symbols: []string{"gbpusd.m1"}})
		settings.Start = start + 600000
		emulator, err := NewEmulator(library, settings)
		require.NoError(t, err)
		defer emulator.Close()
		server := emulator.virtual
		require.Equal(t, types.Int(40), server.CopyTicks("GBPUSD", &ticks, all, 0, 1000))
		require.Equal(t, types.Long(start), ticks[0].TimeMsc)
		require.Equal(t, types.Long(start+599999), ticks[39].TimeMsc)
		require.InDelta(t, 1.27+0.00011*2+0.00021, float64(ticks[39].Bid), 1e-9)
		_, err = emulator.Advance(2)
		require.NoError(t, err)
		var last types.MqlTick
		require.True(t, server.SymbolInfoTick("GBPUSD", &last))
		require.Equal(t, types.Int(3), server.CopyTicks("GBPUSD", &ticks, all, 0, 3))
		require.Equal(t, last, ticks[2])
		require.Equal(t, types.Long(start+599999), ticks[0].TimeMsc)
		require.Equal(t, types.Long(start+615000), ticks[2].TimeMsc)
		require.Equal(t, types.Int(4), server.CopyTicksRange("GBPUSD", &ticks, all,
			types.Ulong(start+570000), 0))
		require.Equal(t, types.Long(start+570000), ticks[0].TimeMsc)
		require.Equal(t, types.Long(start+599999), ticks[1].TimeMsc)
		require.Equal(t, types.Int(2), server.CopyTicks("GBPUSD", &ticks, all,
			types.Ulong(start+600000), 100))
		require.Equal(t, last, ticks[1])
	}
	{
		settings := makeSettings(Source{Provider: "alpha", Symbols: []string{"eurusd"}})
		settings.Start = start + 3000000
		emulator, err := NewEmulator(library, settings)
		require.NoError(t, err)
		defer emulator.Close()
		robot := makeRobot("EURUSD")
		robot.Program, robot.Inputs = minimax.ID, map[string]float64{"window": 0, "samples": 256,
			"lots": 0.01}
		require.NoError(t, emulator.AttachRobot(robot))
		require.True(t, journalHas(emulator.Snapshot(), "256 ticks of the history taken: 256 of "+
			"256 samples of the window are there"))
		require.True(t, journalHas(emulator.Snapshot(), "first dip at"))
		_, err = emulator.Advance(300)
		require.NoError(t, err)
		snapshot := emulator.Snapshot()
		require.Equal(t, StateRunning, snapshot.Instances[0].State)
		require.NotEmpty(t, snapshot.Deals)
		require.Less(t, snapshot.Deals[0].Time, start+3000000+256000)
		replay := emulator.Replay()
		other, err := NewEmulator(library, settings)
		require.NoError(t, err)
		defer other.Close()
		require.NoError(t, other.Resume(replay))
		requireSameState(t, snapshot, waitRestored(t, other))
	}
}

func TestEmulator_Trade(t *testing.T) {
	library := makeLibrary(t)
	emulator, err := NewEmulator(library, makeSettings(Source{Provider: "alpha",
		Symbols: []string{"eurusd"}}))
	require.NoError(t, err)
	defer emulator.Close()
	{
		_, err = emulator.Trade(TradeRequest{Action: ActionOpen, Symbol: "EURUSD", Side: SideBuy,
			Volume: 0.2})
		require.ErrorIs(t, err, ErrRejected)
		for _, request := range []TradeRequest{{Action: "other"},
			{Action: ActionOpen, Symbol: "EURUSD", Side: "up", Volume: 0.1},
			{Action: ActionOpen, Symbol: "MISSING", Side: SideBuy, Volume: 0.1},
			{Action: ActionOpen, Symbol: "EURUSD", Side: SideBuy, Type: "iceberg", Volume: 0.1},
			{Action: ActionClose, Ticket: 999}, {Action: ActionModify, Ticket: 999},
			{Action: ActionCancel, Ticket: 999}} {
			_, err = emulator.Trade(request)
			require.ErrorIs(t, err, ErrInvalid, "%+v", request)
		}
	}
	_, err = emulator.Advance(10)
	require.NoError(t, err)
	quote := emulator.Snapshot().Symbols[0]
	var ticket uint64
	{
		result, err := emulator.Trade(TradeRequest{Action: ActionOpen, Symbol: "EURUSD",
			Side: SideSell, Volume: 0.2, Stop: quote.Ask + 0.005, Take: quote.Bid - 0.005,
			Comment: "manual"})
		require.NoError(t, err)
		require.Equal(t, uint32(types.TradeRetcodeDone), result.Retcode)
		require.Equal(t, quote.Bid, result.Price)
		require.Equal(t, 0.2, result.Volume)
		snapshot := emulator.Snapshot()
		require.Len(t, snapshot.Positions, 1)
		position := snapshot.Positions[0]
		ticket = position.Ticket
		require.Equal(t, PositionRecord{Ticket: ticket, Symbol: "EURUSD", Side: SideSell,
			Volume: 0.2, Price: quote.Bid, Stop: quote.Ask + 0.005, Take: quote.Bid - 0.005,
			Current: quote.Ask, Profit: position.Profit, Time: quote.Time, Comment: "manual"},
			position)
		require.InDelta(t, (quote.Bid-quote.Ask)*0.2*100000, position.Profit, 1e-6)
		require.Len(t, snapshot.Deals, 1)
		require.Equal(t, "in", snapshot.Deals[0].Entry)
		require.Equal(t, SideSell, snapshot.Deals[0].Side)
		require.Empty(t, snapshot.Deals[0].Robot)
		require.Greater(t, snapshot.Account.Margin, 0.0)
		require.True(t, journalHas(snapshot, "sell 0.20 EURUSD at"))
	}
	{
		_, err = emulator.Trade(TradeRequest{Action: ActionModify, Ticket: ticket,
			Stop: quote.Ask + 0.004, Take: quote.Bid - 0.006})
		require.NoError(t, err)
		position := emulator.Snapshot().Positions[0]
		require.Equal(t, quote.Ask+0.004, position.Stop)
		require.Equal(t, quote.Bid-0.006, position.Take)
		require.True(t, journalHas(emulator.Snapshot(), fmt.Sprintf("position #%v modified: sl "+
			"%.5f, tp %.5f", ticket, quote.Ask+0.004, quote.Bid-0.006)))
		_, err = emulator.Trade(TradeRequest{Action: ActionModify, Ticket: ticket,
			Stop: quote.Bid - 0.004})
		require.ErrorIs(t, err, ErrRejected)
		require.True(t, journalHas(emulator.Snapshot(), "modify EURUSD rejected"))
	}
	{
		limit, err := emulator.Trade(TradeRequest{Action: ActionOpen, Symbol: "EURUSD",
			Side: SideBuy, Type: TypeLimit, Volume: 0.1, Price: quote.Bid - 0.05})
		require.NoError(t, err)
		require.Equal(t, uint32(types.TradeRetcodeDone), limit.Retcode)
		stop, err := emulator.Trade(TradeRequest{Action: ActionOpen, Symbol: "EURUSD",
			Side: SideSell, Type: TypeStop, Volume: 0.1, Price: quote.Bid - 0.05})
		require.NoError(t, err)
		snapshot := emulator.Snapshot()
		require.Len(t, snapshot.Orders, 2)
		require.Equal(t, OrderRecord{Ticket: limit.Order, Symbol: "EURUSD", Side: SideBuy,
			Type: "buy limit", Volume: 0.1, Price: quote.Bid - 0.05, Time: quote.Time},
			snapshot.Orders[0])
		require.Equal(t, "sell stop", snapshot.Orders[1].Type)
		_, err = emulator.Trade(TradeRequest{Action: ActionModify, Ticket: limit.Order,
			Price: quote.Bid - 0.04, Take: quote.Bid})
		require.NoError(t, err)
		require.Equal(t, quote.Bid-0.04, emulator.Snapshot().Orders[0].Price)
		require.True(t, journalHas(emulator.Snapshot(), fmt.Sprintf("order #%v modified: price "+
			"%.5f, sl 0.00000, tp %.5f", limit.Order, quote.Bid-0.04, quote.Bid)))
		_, err = emulator.Trade(TradeRequest{Action: ActionModify, Ticket: stop.Order,
			Stop: quote.Bid})
		require.NoError(t, err)
		require.Equal(t, quote.Bid-0.05, emulator.Snapshot().Orders[1].Price)
		_, err = emulator.Trade(TradeRequest{Action: ActionCancel, Ticket: limit.Order})
		require.NoError(t, err)
		_, err = emulator.Trade(TradeRequest{Action: ActionCancel, Ticket: stop.Order})
		require.NoError(t, err)
		require.Empty(t, emulator.Snapshot().Orders)
		require.True(t, journalHas(emulator.Snapshot(), "cancelled"))
	}
	{
		_, err = emulator.Advance(20)
		require.NoError(t, err)
		result, err := emulator.Trade(TradeRequest{Action: ActionClose, Ticket: ticket})
		require.NoError(t, err)
		snapshot := emulator.Snapshot()
		require.Empty(t, snapshot.Positions)
		require.Len(t, snapshot.Deals, 2)
		require.Equal(t, "out", snapshot.Deals[1].Entry)
		require.Equal(t, SideBuy, snapshot.Deals[1].Side)
		require.Equal(t, result.Price, snapshot.Deals[1].Price)
		require.InDelta(t, DefaultEmulator().Balance+snapshot.Deals[1].Profit, snapshot.Account.Balance,
			1e-9)
		require.True(t, journalHas(snapshot, fmt.Sprintf("0.20 of position #%v closed at %.5f",
			ticket, result.Price)))
	}
	{
		quote = emulator.Snapshot().Symbols[0]
		_, err = emulator.Trade(TradeRequest{Action: ActionOpen, Symbol: "EURUSD", Side: SideBuy,
			Volume: 0.1, Stop: quote.Bid - 0.0002})
		require.NoError(t, err)
		_, err = emulator.Advance(400)
		require.NoError(t, err)
		snapshot := emulator.Snapshot()
		require.Empty(t, snapshot.Positions)
		require.True(t, journalHas(snapshot, "[sl "))
	}
}

func TestGenerated_Ticks(t *testing.T) {
	origin := time.Now().Add(-time.Hour).UnixMilli()
	library := makeGenerated(origin)
	{
		providers, err := library.Providers(catalog.KindTest)
		require.NoError(t, err)
		require.Equal(t, []catalog.Provider{{Name: DemoProvider, Symbols: demoNames()}}, providers)
		_, err = library.Providers(catalog.KindRealtime)
		require.ErrorContains(t, err, "demo data is not 'realtime' data")
		info, err := library.SymbolInfo(catalog.KindTest, DemoProvider, "XAUUSD")
		require.NoError(t, err)
		require.Equal(t, quote.DataTicks, info.Data)
		require.Equal(t, uint64(origin)*MicrosecondsInUnit, info.First)
		_, err = library.SymbolInfo(catalog.KindTest, DemoProvider, "BTCUSD")
		require.ErrorContains(t, err, "demo data has no symbol 'BTCUSD'")
		_, err = library.SymbolInfo(catalog.KindTest, "alpha", "EURUSD")
		require.ErrorContains(t, err, "unknown test data provider 'alpha'")
		_, err = library.ReadQuotes(catalog.KindTest, DemoProvider, "BTCUSD", 0, nil)
		require.ErrorContains(t, err, "demo data has no symbol")
		_, err = library.ReadRates(catalog.KindTest, DemoProvider, "EURUSD", 0, nil)
		require.ErrorContains(t, err, "has ticks, not candles")
		require.Len(t, DemoSymbols(), len(demoNames()))
	}
	{
		first := make([]quote.Tick, 2*GeneratedMarks+200)
		count, err := library.ReadQuotes(catalog.KindTest, DemoProvider, "EURUSD", 0, first)
		require.NoError(t, err)
		require.Equal(t, len(first), count)
		require.GreaterOrEqual(t, catalog.QuoteKey(&first[0]), uint64(origin)*MicrosecondsInUnit)
		require.Less(t, catalog.QuoteKey(&first[0]), uint64(origin+MillisecondsInUnit*600)*
			MicrosecondsInUnit)
		source, err := library.source(catalog.KindTest, DemoProvider, "EURUSD")
		require.NoError(t, err)
		require.Len(t, source.marks, 3)
		other, part := makeGenerated(origin), make([]quote.Tick, 50)
		for _, index := range []int{GeneratedMarks + 5, 10, 2*GeneratedMarks + 7, 3,
			GeneratedMarks - 1, 2 * GeneratedMarks, 100, 7, 2*GeneratedMarks + 100, 60, 61} {
			for _, target := range []*generated{library, other} {
				count, err := target.ReadQuotes(catalog.KindTest, DemoProvider, "EURUSD",
					catalog.QuoteKey(&first[index]), part)
				require.NoError(t, err)
				require.Equal(t, len(part), count)
				require.Equal(t, first[index:index+len(part)], part)
			}
		}
		count, err = library.ReadQuotes(catalog.KindTest, DemoProvider, "EURUSD",
			uint64(time.Now().Add(8*24*time.Hour).UnixMicro()), part)
		require.NoError(t, err)
		require.Zero(t, count)
		count, err = makeGenerated(origin+1).ReadQuotes(catalog.KindTest, DemoProvider, "EURUSD", 0,
			part)
		require.NoError(t, err)
		require.Equal(t, len(part), count)
		require.NotEqual(t, first[:len(part)], part)
	}
	{
		options := demoOptions(DemoSymbol{Name: "TINY", Price: 0.5, Digits: 1, Spread: 1}, origin)
		require.Equal(t, MinDemoVolatility, options.Volatility)
		options = demoOptions(DemoSymbol{Name: "HUGE", Price: 1e6, Digits: 3, Spread: 1}, origin)
		require.Equal(t, float64(MaxDemoVolatility), options.Volatility)
		require.True(t, options.Nonstop)
	}
}

func TestMakeSpec_Kinds(t *testing.T) {
	{
		spec := makeSpec("EURUSD", 5)
		require.Equal(t, "EUR", spec.CurrencyBase)
		require.Equal(t, "USD", spec.CurrencyProfit)
		require.Equal(t, types.Double(100000), spec.ContractSize)
		require.Equal(t, types.SymbolCalcModeForex, spec.CalcMode)
		require.Equal(t, types.Int(5), spec.Digits)
		spec = makeSpec("EURUSD@20261127.m1", 5)
		require.Equal(t, "EUR", spec.CurrencyBase)
		require.Equal(t, "USD", spec.CurrencyProfit)
	}
	{
		spec := makeSpec("XAUUSD", 2)
		require.Equal(t, "XAU", spec.CurrencyBase)
		require.Equal(t, types.Double(100), spec.ContractSize)
		require.Equal(t, types.SymbolCalcModeCfdleverage, spec.CalcMode)
	}
	{
		spec := makeSpec("BTCUSDT.BETA", 1)
		require.Equal(t, "BTC", spec.CurrencyBase)
		require.Equal(t, "USD", spec.CurrencyProfit)
		require.Equal(t, types.Double(1), spec.ContractSize)
		require.Equal(t, types.SymbolCalcModeCfdleverage, spec.CalcMode)
	}
	{
		spec := makeSpec("ETHBTC", 6)
		require.Equal(t, "ETH", spec.CurrencyBase)
		require.Equal(t, "BTC", spec.CurrencyProfit)
	}
	{
		spec := makeSpec("US500", 1)
		require.Empty(t, spec.CurrencyBase)
		require.Empty(t, spec.CurrencyProfit)
		require.Equal(t, types.Double(1), spec.ContractSize)
		spec = makeSpec("SI-12.26", 0)
		require.Empty(t, spec.CurrencyProfit)
		spec = makeSpec("USD", 2)
		require.Empty(t, spec.CurrencyProfit)
	}
}

func TestManager_Breaks(t *testing.T) {
	library := makeLibrary(t)
	directory := filepath.Join(t.TempDir(), "config")
	manager, err := NewManager(library, directory)
	require.NoError(t, err)
	start := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC).UnixMilli()
	{
		_, err := manager.Add(makeSettings(Source{Provider: "alpha", Symbols: []string{"eurusd"}}))
		require.NoError(t, err)
		snapshot, err := manager.SetBreaks("emu-1", []int64{start + 50000, start + 20000})
		require.NoError(t, err)
		require.Equal(t, []int64{start + 20000, start + 50000}, snapshot.Breaks)
		_, err = manager.SetBreaks("emu-1", []int64{0})
		require.ErrorIs(t, err, ErrInvalid)
		_, err = manager.SetBreaks("emu-2", nil)
		require.ErrorIs(t, err, ErrNotFound)
	}
	{
		snapshot, err := manager.Step("emu-1", 3)
		require.NoError(t, err)
		require.Equal(t, uint64(3), snapshot.Ticks)
		require.Equal(t, StatePaused, snapshot.State)
		_, err = manager.Step("emu-1", 0)
		require.ErrorIs(t, err, ErrInvalid)
		_, err = manager.Step("emu-1", MaxStep+1)
		require.ErrorIs(t, err, ErrInvalid)
		_, err = manager.Step("emu-2", 1)
		require.ErrorIs(t, err, ErrNotFound)
	}
	{
		_, err := manager.SetActive("emu-1", true)
		require.NoError(t, err)
		require.Eventually(t, func() bool {
			snapshot, err := manager.Terminal("emu-1")
			return err == nil && snapshot.Break == start+20000
		}, 10*time.Second, time.Millisecond)
		snapshot, err := manager.Step("emu-1", 1)
		require.NoError(t, err)
		require.Equal(t, uint64(21), snapshot.Ticks)
		require.Zero(t, snapshot.Break)
		require.True(t, snapshot.Paused)
	}
	{
		settings := makeSettings(Source{Provider: "alpha", Symbols: []string{"eurusd"}})
		settings.Name, settings.Breaks = "Other", []int64{start + 1000}
		snapshot, err := manager.Update("emu-1", settings)
		require.NoError(t, err)
		require.Equal(t, "Other", snapshot.Name)
		require.Equal(t, []int64{start + 20000, start + 50000}, snapshot.Breaks)
		require.Equal(t, uint64(21), snapshot.Ticks)
	}
	{
		require.NoError(t, manager.Close())
		manager, err = NewManager(library, directory)
		require.NoError(t, err)
		defer func() { require.NoError(t, manager.Close()) }()
		snapshot, err := manager.Terminal("emu-1")
		require.NoError(t, err)
		require.Equal(t, []int64{start + 20000, start + 50000}, snapshot.Breaks)
	}
}

func TestManager_Demo(t *testing.T) {
	library := makeLibrary(t)
	directory := filepath.Join(t.TempDir(), "config")
	manager, err := NewManager(library, directory)
	require.NoError(t, err)
	var main Snapshot
	{
		_, err := manager.Add(makeSettings(Source{Provider: "alpha", Symbols: []string{"eurusd"}}))
		require.NoError(t, err)
		list, err := manager.Demo()
		require.NoError(t, err)
		require.Len(t, list, 2)
		main = list[0]
		require.Equal(t, "mt5-main", main.ID)
		require.Equal(t, KindDemo, main.Kind)
		require.Equal(t, 25000.0, main.Account.Balance)
		require.Len(t, main.Symbols, 10)
		require.Len(t, main.Instances, 2)
		require.Equal(t, "bot-5001", main.Robots[0].ID)
		require.Equal(t, "minimax", main.Robots[1].Program)
		require.Equal(t, "mt5-hedge", list[1].ID)
		require.True(t, list[1].Hedging)
		require.Equal(t, "standard:ma-cross", list[1].Robots[0].Program)
		require.Equal(t, StateRunning, list[1].Instances[0].State)
		again, err := manager.Demo()
		require.NoError(t, err)
		require.Len(t, again, 2)
		require.Len(t, manager.Terminals(), 3)
		snapshot, err := manager.Add(Settings{ID: "mt5-main", Kind: KindDemo, Name: "Third"})
		require.NoError(t, err)
		require.Equal(t, "emu-2", snapshot.ID)
		require.NoError(t, manager.Remove("emu-2"))
	}
	{
		settings := cloneSettings(main.Settings)
		settings.Name, settings.Start, settings.Origin, settings.From = "Main", 5, 1, "2024-01-01"
		snapshot, err := manager.Update("mt5-main", settings)
		require.NoError(t, err)
		require.Equal(t, "Main", snapshot.Name)
		require.Equal(t, main.Start, snapshot.Start)
		require.Equal(t, main.Origin, snapshot.Origin)
		time.Sleep(2 * time.Millisecond)
		settings.Balance = 30000
		snapshot, err = manager.Update("mt5-main", settings)
		require.NoError(t, err)
		require.Greater(t, snapshot.Start, main.Start)
		require.Equal(t, snapshot.Start-DemoHistory, snapshot.Origin)
		require.Equal(t, 30000.0, snapshot.Account.Balance)
		require.Len(t, snapshot.Instances, 2)
		main = snapshot
		settings.Sources = []Source{{Provider: "alpha"}}
		_, err = manager.Update("mt5-main", settings)
		require.ErrorContains(t, err, "demo terminal has no provider 'alpha'")
		hedge, err := manager.Terminal("mt5-hedge")
		require.NoError(t, err)
		time.Sleep(2 * time.Millisecond)
		snapshot, err = manager.Restart("mt5-hedge")
		require.NoError(t, err)
		require.Greater(t, snapshot.Start, hedge.Start)
		require.NoError(t, manager.Close())
	}
	{
		manager, err := NewManager(library, directory)
		require.NoError(t, err)
		defer func() { require.NoError(t, manager.Close()) }()
		list := manager.Terminals()
		require.Len(t, list, 3)
		require.Equal(t, "mt5-main", list[1].ID)
		require.Equal(t, "Main", list[1].Name)
		require.Equal(t, main.Start, list[1].Start)
		require.Equal(t, main.Origin, list[1].Origin)
		require.Len(t, list[1].Robots, 2)
		require.NoError(t, manager.Remove("mt5-hedge"))
		demo, err := manager.Demo()
		require.NoError(t, err)
		require.Len(t, demo, 1)
		require.NoError(t, manager.Remove("mt5-main"))
		demo, err = manager.Demo()
		require.NoError(t, err)
		require.Len(t, demo, 2)
		require.Equal(t, "MT5 Main", demo[0].Name)
		require.Equal(t, "bot-5004", demo[0].Robots[0].ID)
	}
}

func TestManager_Errors(t *testing.T) {
	library := makeLibrary(t)
	_, err := NewManager(nil, "")
	require.Error(t, err)
	manager, err := NewManager(library, "")
	require.NoError(t, err)
	defer func() { require.NoError(t, manager.Close()) }()
	require.Equal(t, []Kind{{ID: KindEmulator, Name: "Terminal emulator",
		Description: Kinds()[0].Description}, {ID: KindDemo, Name: "Demo terminal",
		Description: Kinds()[1].Description}, {ID: KindMetaTrader, Name: "MetaTrader 5 terminal",
		Description: Kinds()[2].Description}}, Kinds())
	require.Empty(t, manager.Terminals())
	_, err = manager.Add(Settings{Name: "a"})
	require.ErrorIs(t, err, ErrInvalid)
	_, err = manager.Terminal("emu-1")
	require.ErrorIs(t, err, ErrNotFound)
	_, err = manager.Plots("emu-1", 0, 0)
	require.ErrorIs(t, err, ErrNotFound)
	_, err = manager.Spectra("emu-1", 0)
	require.ErrorIs(t, err, ErrNotFound)
	_, err = manager.Update("emu-1", makeSettings(Source{Provider: "alpha"}))
	require.ErrorIs(t, err, ErrNotFound)
	require.ErrorIs(t, manager.Remove("emu-1"), ErrNotFound)
	_, err = manager.SetActive("emu-1", true)
	require.ErrorIs(t, err, ErrNotFound)
	_, err = manager.Restart("emu-1")
	require.ErrorIs(t, err, ErrNotFound)
	_, err = manager.AttachRobot("emu-1", Robot{})
	require.ErrorIs(t, err, ErrNotFound)
	_, err = manager.RemoveRobot("emu-1", "bot-1")
	require.ErrorIs(t, err, ErrNotFound)
	_, err = manager.SetRobotActive("emu-1", "bot-1", true)
	require.ErrorIs(t, err, ErrNotFound)
	_, err = manager.SetRobotInputs("emu-1", "bot-1", nil)
	require.ErrorIs(t, err, ErrNotFound)
	_, err = manager.Trade("emu-1", TradeRequest{})
	require.ErrorIs(t, err, ErrNotFound)
	_, err = manager.SymbolInfo("emu-1", "EURUSD")
	require.ErrorContains(t, err, "terminal 'emu-1' does not exist")
	_, err = manager.ReadQuotes("emu-1", "EURUSD", 0, nil)
	require.ErrorContains(t, err, "terminal 'emu-1' does not exist")
	_, err = manager.ReadCandles("emu-1", "EURUSD", "m1", 0, nil)
	require.ErrorContains(t, err, "terminal 'emu-1' does not exist")
	snapshot, err := manager.Add(makeSettings(Source{Provider: "alpha"}))
	require.NoError(t, err)
	require.Equal(t, "emu-1", snapshot.ID)
	{
		info, err := manager.SymbolInfo("emu-1", "EURUSD")
		require.NoError(t, err)
		require.Equal(t, "EURUSD", info.Name)
		_, err = manager.SymbolInfo("emu-1", "USDJPY")
		require.ErrorContains(t, err, "symbol 'USDJPY' does not exist")
		_, err = manager.Step("emu-1", 100)
		require.NoError(t, err)
		ticks := make([]quote.Tick, 100)
		count, err := manager.ReadQuotes("emu-1", "EURUSD", 0, ticks)
		require.NoError(t, err)
		require.Positive(t, count)
		_, err = manager.ReadQuotes("emu-1", "GBPUSD", 0, ticks)
		require.ErrorContains(t, err, "has candles, not ticks")
		rates := make([]quote.MqlRate, 10)
		count, err = manager.ReadCandles("emu-1", "EURUSD", "m1", 0, rates)
		require.NoError(t, err)
		require.Positive(t, count)
		_, err = manager.ReadCandles("emu-1", "EURUSD", "", 0, rates)
		require.ErrorContains(t, err, "invalid timeframe ''")
	}
	_, err = manager.Update("emu-1", Settings{Name: ""})
	require.ErrorIs(t, err, ErrInvalid)
	_, err = manager.Update("emu-1", makeSettings(Source{Provider: "missing"}))
	require.ErrorIs(t, err, ErrInvalid)
	_, err = manager.AttachRobot("emu-1", Robot{Program: "missing", Symbol: "EURUSD"})
	require.ErrorIs(t, err, ErrInvalid)
	_, err = manager.RemoveRobot("emu-1", "bot-1")
	require.ErrorIs(t, err, ErrNotFound)
	_, err = manager.SetRobotActive("emu-1", "bot-1", true)
	require.ErrorIs(t, err, ErrNotFound)
	_, err = manager.SetRobotInputs("emu-1", "bot-1", nil)
	require.ErrorIs(t, err, ErrNotFound)
	_, err = manager.Trade("emu-1", TradeRequest{Action: "other"})
	require.ErrorIs(t, err, ErrInvalid)
	{
		directory := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(directory, StoreName), []byte("= bad"),
			0o644))
		_, err = NewManager(library, directory)
		require.Error(t, err)
	}
}

func TestManager_Import(t *testing.T) {
	t.Setenv("DISPLAY", ":99")
	manager := makeLiveManager(t, t.TempDir())
	defer func() { require.NoError(t, manager.Close()) }()
	prefix := t.TempDir()
	programs := filepath.Join(prefix, "drive_c", "Program Files")
	for _, folder := range []string{"MetaTrader 5", "Broker"} {
		path := filepath.Join(programs, folder, "terminal64.exe")
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte("MZ"), 0o644))
	}
	require.NoError(t, os.MkdirAll(filepath.Join(programs, "Broker", "MQL5"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(programs, "Broker", "MetaEditor64.exe"),
		[]byte("MZ"), 0o644))
	settings := manager.MetaTrader()
	settings.Paths = []string{prefix}
	settings.Wine = filepath.Join(t.TempDir(), "wine")
	_, err := manager.SetMetaTrader(settings)
	require.NoError(t, err)
	result, err := manager.Import()
	require.NoError(t, err)
	require.Equal(t, 2, result.Found)
	require.Equal(t, 2, result.Added)
	require.Len(t, result.Terminals, 2)
	broker := result.Terminals[0]
	require.Equal(t, KindMetaTrader, broker.Kind)
	require.Equal(t, "Broker ("+filepath.Base(prefix)+")", broker.Name)
	require.Equal(t, filepath.Join(programs, "Broker", "terminal64.exe"), broker.Path)
	require.Equal(t, StatePaused, broker.State)
	require.NotEqual(t, broker.Port, result.Terminals[1].Port)
	require.GreaterOrEqual(t, broker.Port, settings.FirstPort)
	again, err := manager.Import()
	require.NoError(t, err)
	require.Equal(t, 0, again.Added)
	require.NoError(t, os.Remove(filepath.Join(programs, "MetaTrader 5", "terminal64.exe")))
	again, err = manager.Import()
	require.NoError(t, err)
	require.Equal(t, 1, again.Missing)
	require.Equal(t, StateError, again.Terminals[1].State)
	require.Contains(t, again.Terminals[1].Error, "is not found")
	_, err = manager.SetActive(broker.ID, true)
	require.NoError(t, err)
	require.Eventually(t, func() bool {
		snapshot, err := manager.Terminal(broker.ID)
		return err == nil && snapshot.State == StateError &&
			strings.Contains(snapshot.Error, "failed to run MetaEditor")
	}, 5*time.Second, 10*time.Millisecond)
	require.FileExists(t, filepath.Join(programs, "Broker", "MQL5", "Experts", "metabox",
		"connector.mq5"))
	require.FileExists(t, filepath.Join(programs, "Broker", "MQL5", "Include", "metabox",
		"bridge.mqh"))
	{
		settings.Symbol = ""
		_, err := manager.SetMetaTrader(settings)
		require.ErrorIs(t, err, ErrInvalid)
	}
}

func TestManager_MetaTrader(t *testing.T) {
	directory := t.TempDir()
	manager := makeLiveManager(t, directory)
	require.FileExists(t, filepath.Join(directory, "metatrader.toml"))
	lines := make(chan string, 256)
	manager.SetOutput(func(level, title, text string) {
		select {
		case lines <- level + " " + title + ": " + text:
		default:
		}
	})
	snapshot, err := manager.Add(Settings{Kind: KindMetaTrader, Name: "Remote",
		Address: "::ffff:127.0.0.1"})
	require.NoError(t, err)
	id, port := snapshot.ID, snapshot.Port
	require.Equal(t, "mt5-1", id)
	require.Equal(t, "127.0.0.1", snapshot.Address)
	require.Equal(t, StateConnecting, snapshot.State)
	require.Contains(t, snapshot.Note, "waiting for the connector on port "+strconv.Itoa(port))
	driver, target, link := makeConnector(t, port)
	require.Equal(t, types.Int(0), driver.OnInit())
	snapshot, err = manager.Terminal(id)
	require.NoError(t, err)
	require.Equal(t, StateRunning, snapshot.State)
	require.Equal(t, link.Address().String(), snapshot.Remote)
	require.NotNil(t, snapshot.Monitor)
	require.Equal(t, "", snapshot.Monitor.Process)
	require.Equal(t, uint64(1), snapshot.Monitor.Answered)
	require.Greater(t, snapshot.Monitor.Ping, 0.0)
	require.GreaterOrEqual(t, snapshot.Monitor.Event, 0.0)
	require.Equal(t, 10000.0, snapshot.Account.Balance)
	require.Equal(t, int64(100), snapshot.Account.Leverage)
	require.True(t, snapshot.Account.Hedging)
	require.Len(t, snapshot.Symbols, 2)
	require.Equal(t, "EURUSD", snapshot.Symbols[0].Name)
	require.Equal(t, 1.1003, snapshot.Symbols[0].Ask)
	require.Equal(t, 5, snapshot.Symbols[0].Digits)
	require.Equal(t, "USD", snapshot.Symbols[0].Profit)
	require.Equal(t, uint64(1), snapshot.Symbols[1].Ticks)
	require.True(t, journalHas(snapshot, "connector connected from"))
	require.True(t, slices.ContainsFunc(drainLines(lines), func(line string) bool {
		return strings.HasPrefix(line, "info Remote: connector connected from")
	}))
	manager.SetOutput(nil)
	require.NoError(t, target.Tick("GBPUSD", &types.MqlTick{Time: 1735725700,
		TimeMsc: 1735725700000, Bid: 1.2705, Ask: 1.2707}))
	driver.OnTimer()
	driver.OnTick()
	snapshot, err = manager.Terminal(id)
	require.NoError(t, err)
	require.Equal(t, uint64(2), snapshot.Symbols[1].Ticks)
	require.Equal(t, 1.2705, snapshot.Symbols[1].Bid)
	require.Equal(t, uint64(3), snapshot.Ticks)
	require.Equal(t, int64(1735725899000), snapshot.Time)
	info, err := manager.SymbolInfo(id, "EURUSD")
	require.NoError(t, err)
	require.Equal(t, quote.DataTicks, info.Data)
	_, err = manager.SymbolInfo(id, "USDJPY")
	require.ErrorIs(t, err, ErrNotFound)
	stop := pumpEvents(driver)
	ticks := make([]quote.Tick, 50)
	count, err := manager.ReadQuotes(id, "EURUSD", 1735725610000500, ticks)
	require.NoError(t, err)
	require.Equal(t, 50, count)
	require.Equal(t, uint64(1735725611000000), ticks[0].Time.Microsecond())
	require.Equal(t, quote.Double(1.1003), ticks[0].Price.Ask)
	candles := make([]quote.MqlRate, 10)
	count, err = manager.ReadCandles(id, "EURUSD", "m1", 1735725600, candles)
	require.NoError(t, err)
	require.Equal(t, 5, count)
	require.Equal(t, quote.Datetime(1735725600), candles[0].Time)
	require.Equal(t, int64(60), int64(candles[0].TickVol))
	_, err = manager.ReadCandles(id, "EURUSD", "x1", 0, candles)
	require.ErrorIs(t, err, ErrInvalid)
	_, err = manager.ReadQuotes(id, "USDJPY", 0, ticks)
	require.ErrorIs(t, err, ErrNotFound)
	stop()
	driver.OnDeinit(4)
	snapshot, err = manager.Terminal(id)
	require.NoError(t, err)
	require.Equal(t, StateConnecting, snapshot.State)
	require.True(t, journalHas(snapshot, "connector stopped: the chart was closed"))
	_, err = manager.ReadQuotes(id, "EURUSD", 0, ticks)
	require.ErrorIs(t, err, ErrInvalid)
	_, err = manager.Step(id, 1)
	require.ErrorIs(t, err, ErrInvalid)
	_, err = manager.AttachRobot(id, makeRobot("EURUSD"))
	require.ErrorIs(t, err, ErrInvalid)
	paused, err := manager.Add(Settings{Kind: KindMetaTrader, Name: "Paused", Paused: true,
		Symbol: "GBPUSD"})
	require.NoError(t, err)
	require.Equal(t, StatePaused, paused.State)
	require.NotEqual(t, port, paused.Port)
	_, err = manager.Update(id, Settings{Name: "Remote 2", Address: "127.0.0.1",
		Port: paused.Port})
	require.ErrorIs(t, err, ErrInvalid)
	_, err = manager.Add(Settings{Kind: KindMetaTrader, Name: "Taken", Port: port})
	require.ErrorIs(t, err, ErrInvalid)
	for _, settings := range []Settings{{Kind: KindMetaTrader, Name: "x", Path: "relative"},
		{Kind: KindMetaTrader, Name: "x", Address: "host"},
		{Kind: KindMetaTrader, Name: "x", Port: 70000},
		{Kind: KindMetaTrader, Name: "x", Symbol: "EUR USD"}} {
		_, err = manager.Add(settings)
		require.ErrorIs(t, err, ErrInvalid)
	}
	_, err = manager.Update(id, Settings{Name: "Remote", Robots: []Robot{makeRobot("EURUSD")}})
	require.ErrorIs(t, err, ErrInvalid)
	snapshot, err = manager.Update(id, Settings{Name: "Remote 2", Address: "127.0.0.1:1"})
	require.NoError(t, err)
	require.Equal(t, "Remote 2", snapshot.Name)
	require.Equal(t, port, snapshot.Port)
	require.Equal(t, "127.0.0.1:1", snapshot.Address)
	snapshot, err = manager.SetActive(id, false)
	require.NoError(t, err)
	require.Equal(t, StatePaused, snapshot.State)
	snapshot, err = manager.Restart(id)
	require.NoError(t, err)
	require.Equal(t, StateConnecting, snapshot.State)
	require.NoError(t, manager.Close())
	again := makeLiveManager(t, directory)
	defer func() { require.NoError(t, again.Close()) }()
	terminals := again.Terminals()
	require.Len(t, terminals, 2)
	require.Equal(t, StateConnecting, terminals[0].State)
	require.Equal(t, port, terminals[0].Port)
	require.Equal(t, StatePaused, terminals[1].State)
	require.Equal(t, "GBPUSD", terminals[1].Symbol)
	require.NoError(t, again.Remove(id))
	require.Len(t, again.Terminals(), 1)
}

func TestManager_SchemeRobots(t *testing.T) {
	library := makeLibrary(t)
	directory := filepath.Join(t.TempDir(), "config")
	folder := t.TempDir()
	source, err := standard.Read("Wavelet Restore")
	require.NoError(t, err)
	require.NoError(t, synapse.WriteScheme(folder, "wavelet-restore", source))
	robots.SetSchemeFolder(folder)
	defer robots.SetSchemeFolder("")
	manager, err := NewManager(library, directory)
	require.NoError(t, err)
	snapshot, err := manager.Add(makeSettings(Source{Provider: "alpha",
		Symbols: []string{"eurusd"}}))
	require.NoError(t, err)
	id := snapshot.ID
	snapshot, err = manager.AttachRobot(id, Robot{Program: "scheme:wavelet-restore",
		Symbol: "EURUSD"})
	require.NoError(t, err)
	require.Equal(t, StateRunning, snapshot.Instances[0].State)
	robot := snapshot.Instances[0].ID
	_, err = manager.Step(id, 500)
	require.NoError(t, err)
	require.NoError(t, manager.Close())
	{
		robots.SetSchemeFolder("")
		manager, err = NewManager(library, directory)
		require.NoError(t, err)
		snapshot = waitTerminal(t, manager, id)
		require.Equal(t, uint64(500), snapshot.Ticks)
		require.Equal(t, StateError, snapshot.Instances[0].State)
		require.Contains(t, snapshot.Instances[0].Error, "unknown robot")
		_, err = manager.SetRobotActive(id, robot, true)
		require.ErrorIs(t, err, ErrInvalid)
		require.ErrorContains(t, err, "unknown robot")
		robots.SetSchemeFolder(folder)
		snapshot, err = manager.SetRobotActive(id, robot, true)
		require.NoError(t, err)
		require.Equal(t, StateRunning, snapshot.Instances[0].State)
		require.Empty(t, snapshot.Instances[0].Error)
		snapshot, err = manager.Step(id, 500)
		require.NoError(t, err)
		require.Equal(t, StateRunning, snapshot.Instances[0].State)
		require.NoError(t, manager.Close())
	}
	{
		manager, err = NewManager(library, directory)
		require.NoError(t, err)
		defer func() { require.NoError(t, manager.Close()) }()
		snapshot = waitTerminal(t, manager, id)
		require.Equal(t, uint64(1000), snapshot.Ticks)
		require.Equal(t, StateRunning, snapshot.Instances[0].State)
		require.Empty(t, snapshot.Instances[0].Error)
	}
}

func TestManager_Terminals(t *testing.T) {
	library := makeLibrary(t)
	directory := filepath.Join(t.TempDir(), "config")
	manager, err := NewManager(library, directory)
	require.NoError(t, err)
	{
		first, err := manager.Add(makeSettings(Source{Provider: "alpha",
			Symbols: []string{"eurusd"}}))
		require.NoError(t, err)
		require.Equal(t, "emu-1", first.ID)
		require.Equal(t, StatePaused, first.State)
		settings := makeSettings(Source{Provider: "beta"})
		settings.Name, settings.Paused, settings.Speed, settings.Hedging = "Crypto", false, 5, true
		settings.Robots = []Robot{makeRobot("BTCUSDT")}
		second, err := manager.Add(settings)
		require.NoError(t, err)
		require.Equal(t, "emu-2", second.ID)
		require.Empty(t, second.Robots)
		require.Equal(t, StateRunning, second.State)
		require.Len(t, second.Symbols, 2)
		require.Len(t, manager.Terminals(), 2)
	}
	{
		snapshot, err := manager.AttachRobot("emu-1", Robot{Program: robots.MaCrossID,
			Symbol: "EURUSD", Timeframe: "s5", Inputs: makeRobot("EURUSD").Inputs})
		require.NoError(t, err)
		require.Equal(t, "bot-5001", snapshot.Instances[0].ID)
		require.Equal(t, uint64(5001), snapshot.Instances[0].Magic)
		require.Equal(t, StateRunning, snapshot.Instances[0].State)
		snapshot, err = manager.AttachRobot("emu-2", Robot{Program: robots.MaCrossID,
			Symbol: "BTCUSDT", Stopped: true})
		require.NoError(t, err)
		require.Equal(t, "bot-5002", snapshot.Instances[0].ID)
		require.Equal(t, StateStopped, snapshot.Instances[0].State)
		require.Equal(t, 12.0, snapshot.Instances[0].Inputs["fast"])
		snapshot, err = manager.SetRobotActive("emu-2", "bot-5002", true)
		require.NoError(t, err)
		require.Equal(t, StateRunning, snapshot.Instances[0].State)
		_, err = manager.SetRobotInputs("emu-2", "bot-5002", map[string]float64{"unknown": 1})
		require.ErrorIs(t, err, ErrInvalid)
		snapshot, err = manager.SetRobotInputs("emu-2", "bot-5002", map[string]float64{"fast": 12,
			"slow": 48})
		require.NoError(t, err)
		require.Equal(t, StateRunning, snapshot.Instances[0].State)
		require.Equal(t, 48.0, snapshot.Instances[0].Inputs["slow"])
		snapshot, err = manager.SetActive("emu-2", false)
		require.NoError(t, err)
		require.Equal(t, StatePaused, snapshot.State)
		snapshot, err = manager.SetActive("emu-1", true)
		require.NoError(t, err)
		require.NotEqual(t, StatePaused, snapshot.State)
		require.Eventually(t, func() bool {
			terminal, err := manager.Terminal("emu-1")
			return err == nil && terminal.State == StateFinished && terminal.Instances[0].Trades > 5
		}, 20*time.Second, 5*time.Millisecond)
		_, err = manager.Trade("emu-1", TradeRequest{Action: ActionOpen, Symbol: "EURUSD",
			Side: SideBuy, Volume: 0.1})
		require.NoError(t, err)
		manager.mutex.Lock()
		require.True(t, manager.changed())
		require.NoError(t, manager.saveReplay())
		require.False(t, manager.changed())
		manager.mutex.Unlock()
	}
	saved, err := manager.Terminal("emu-1")
	require.NoError(t, err)
	require.NoError(t, manager.Close())
	require.NoError(t, manager.Close())
	require.FileExists(t, filepath.Join(directory, ReplayName))
	{
		manager, err = NewManager(library, directory)
		require.NoError(t, err)
		for _, item := range manager.entries {
			waitRestored(t, item.emulator)
		}
		require.Eventually(t, func() bool {
			terminal, err := manager.Terminal("emu-1")
			return err == nil && terminal.State == saved.State
		}, 20*time.Second, time.Millisecond)
		restored, err := manager.Terminal("emu-1")
		require.NoError(t, err)
		require.Len(t, restored.Positions, 1)
		require.Greater(t, len(restored.Deals), 5)
		requireSameState(t, saved, restored)
		terminals := manager.Terminals()
		require.Len(t, terminals, 2)
		require.Equal(t, "Emulator", terminals[0].Name)
		require.Equal(t, []Source{{Provider: "alpha", Symbols: []string{"eurusd"}}},
			terminals[0].Sources)
		require.False(t, terminals[0].Paused)
		require.Equal(t, "bot-5001", terminals[0].Instances[0].ID)
		require.Equal(t, 3.0, terminals[0].Instances[0].Inputs["fast"])
		require.Eventually(t, func() bool {
			terminal, err := manager.Terminal("emu-1")
			return err == nil && terminal.State == StateFinished && terminal.Instances[0].Trades > 5
		}, 20*time.Second, 5*time.Millisecond)
		require.Equal(t, "Crypto", terminals[1].Name)
		require.True(t, terminals[1].Paused)
		require.True(t, terminals[1].Hedging)
		require.Equal(t, 5.0, terminals[1].Speed)
		require.Equal(t, StatePaused, terminals[1].State)
		require.False(t, terminals[1].Robots[0].Stopped)
		snapshot, err := manager.AttachRobot("emu-2", Robot{Program: robots.MaCrossID,
			Symbol: "EURUSD"})
		require.NoError(t, err)
		require.Equal(t, "bot-5003", snapshot.Instances[1].ID)
		snapshot, err = manager.RemoveRobot("emu-2", "bot-5003")
		require.NoError(t, err)
		require.Len(t, snapshot.Instances, 1)
		snapshot, err = manager.AttachRobot("emu-2", Robot{Program: robots.MaCrossID,
			Symbol: "EURUSD", Magic: 5006})
		require.NoError(t, err)
		require.Equal(t, "bot-5004", snapshot.Instances[1].ID)
		require.Equal(t, uint64(5006), snapshot.Instances[1].Magic)
		snapshot, err = manager.AttachRobot("emu-2", Robot{Program: robots.MaCrossID,
			Symbol: "EURUSD"})
		require.NoError(t, err)
		require.Equal(t, "bot-5007", snapshot.Instances[2].ID)
		_, err = manager.RemoveRobot("emu-2", "bot-5004")
		require.NoError(t, err)
		snapshot, err = manager.RemoveRobot("emu-2", "bot-5007")
		require.NoError(t, err)
		require.Len(t, snapshot.Instances, 1)
	}
	{
		settings := manager.Terminals()[1].Settings
		settings.Name, settings.Speed = "Renamed", SpeedMax
		snapshot, err := manager.Update("emu-2", settings)
		require.NoError(t, err)
		require.Equal(t, "Renamed", snapshot.Name)
		require.Equal(t, float64(SpeedMax), snapshot.Speed)
		require.Len(t, snapshot.Symbols, 2)
		require.Equal(t, StatePaused, snapshot.State)
		settings.Sources = []Source{{Provider: "beta", Symbols: []string{"btcusdt"}}}
		settings.Balance, settings.Paused = 500, false
		snapshot, err = manager.Update("emu-2", settings)
		require.NoError(t, err)
		require.Len(t, snapshot.Symbols, 1)
		require.Equal(t, 500.0, snapshot.Account.Balance)
		require.Equal(t, "bot-5002", snapshot.Instances[0].ID)
		require.Eventually(t, func() bool {
			terminal, err := manager.Terminal("emu-2")
			return err == nil && terminal.State == StateFinished
		}, 20*time.Second, 5*time.Millisecond)
		snapshot, err = manager.Restart("emu-2")
		require.NoError(t, err)
		require.Contains(t, []State{StateRunning, StateFinished}, snapshot.State)
	}
	{
		require.NoError(t, manager.Remove("emu-1"))
		require.Len(t, manager.Terminals(), 1)
		require.NoError(t, manager.Close())
		{
			path := filepath.Join(directory, ReplayName)
			data, err := os.ReadFile(path)
			require.NoError(t, err)
			require.Contains(t, string(data), "id = \"emu-2\"")
			require.NotContains(t, string(data), "emu-1")
			require.NoError(t, os.WriteFile(path, []byte("terminal = 5"), 0o644))
			manager, err = NewManager(library, directory)
			require.NoError(t, err)
			var output strings.Builder
			manager.SetLog(log.NewLogger(&output, log.LevelInfo))
			require.Contains(t, output.String(), "failed to read saved state of terminals")
			manager.SetLog(nil)
			require.Zero(t, manager.Terminals()[0].Resume)
			require.NoError(t, manager.Close())
			require.NoError(t, os.WriteFile(path, []byte("[[terminal]]\nid = \"emu-2\"\n"+
				"ticks = 1\n[[terminal.event]]\nticks = 2\naction = \"stop\"\n"), 0o644))
			manager, err = NewManager(library, directory)
			require.NoError(t, err)
			manager.SetLog(log.NewLogger(&output, log.LevelInfo))
			require.Contains(t, output.String(), "terminal 'emu-2' starts from the beginning")
			require.NoError(t, manager.Close())
		}
		library.Free()
		require.NoError(t, os.RemoveAll(filepath.Join(library.Root(), catalog.KindTest, "beta")))
		manager, err = NewManager(library, directory)
		require.NoError(t, err)
		terminals := manager.Terminals()
		require.Len(t, terminals, 1)
		require.Equal(t, StateError, terminals[0].State)
		require.Contains(t, terminals[0].Error, "unknown test data provider 'beta'")
		require.NotNil(t, terminals[0].Journal)
		_, err = manager.SetActive("emu-2", true)
		require.ErrorIs(t, err, ErrInvalid)
		_, err = manager.Restart("emu-2")
		require.ErrorIs(t, err, ErrInvalid)
		settings := terminals[0].Settings
		settings.Sources = []Source{{Provider: "alpha", Symbols: []string{"gbpusd.m1"}}}
		snapshot, err := manager.Update("emu-2", settings)
		require.NoError(t, err)
		require.Equal(t, "GBPUSD", snapshot.Symbols[0].Name)
		require.Equal(t, StateError, snapshot.Instances[0].State)
		snapshot, err = manager.Add(makeSettings(Source{Provider: "alpha"}))
		require.NoError(t, err)
		require.Equal(t, "emu-3", snapshot.ID)
		require.NoError(t, manager.Close())
	}
}

func TestMetaTrader_Monitor(t *testing.T) {
	var lines []string
	trader := makeMetaTrader(Settings{Kind: KindMetaTrader, Name: "Main", Port: 8901,
		Path: "/x/terminal64.exe"}, config.DefaultMetaTrader(),
		func(level, title, text string) {
			lines = append(lines, level+" "+text)
		})
	now := time.Now()
	trader.listened = now.Add(-10 * time.Second)
	ours := launcher.Process{PID: 42, Arguments: []string{`/config:config\metabox.ini`,
		"/portable"}, Ours: true}
	trader.noteProcesses([]launcher.Process{ours}, true)
	trader.noteProcesses([]launcher.Process{ours}, true)
	require.Equal(t, []string{"info terminal64.exe runs: PID 42, started by metabox with the " +
		"connector"}, lines)
	health := remote.Health{Sent: 5, Answered: 4, Lost: 1, RoundTrip: 420 * time.Microsecond,
		Busy: 1500 * time.Millisecond, Answer: now.Add(-time.Second)}
	require.Equal(t, Monitor{Process: ProcessRunning, PID: 42,
		Arguments: `/config:config\metabox.ini /portable`, Ours: true, Count: 1, Ping: 0.42,
		Busy: 1500, Pings: 5, Answered: 4, Lost: 1, Answer: 1, Event: -1},
		trader.monitorRecord(health, now))
	require.Equal(t, "terminal64.exe runs (PID 42), waiting for the connector on port 8901",
		trader.waiting(health, now))
	trader.seen = now.Add(-12 * time.Second)
	require.Contains(t, trader.waiting(health, now), "the connector is silent for 12s")
	health.Problem = "failed to load event packet: unexpected protocol hash '0x1'"
	require.Contains(t, trader.waiting(health, now), "the connector answers ping, its events are "+
		"refused: failed to load event packet")
	lines = nil
	trader.noteHealth(remote.Health{Sent: 9, Answered: 4, Answer: now.Add(-5 * time.Second)}, now)
	trader.noteHealth(remote.Health{Sent: 10, Answered: 4, Answer: now.Add(-6 * time.Second)}, now)
	trader.noteHealth(remote.Health{Sent: 11, Answered: 5, RoundTrip: 3100 * time.Microsecond,
		Answer: now}, now)
	trader.noteHealth(health, now)
	trader.noteHealth(health, now)
	require.Len(t, lines, 3)
	require.Equal(t, "warning the connector does not answer ping for 3s", lines[0])
	require.Equal(t, "info the connector answers ping again: 3.1 ms", lines[1])
	require.Contains(t, lines[2], "error metabox refuses the events of the connector")
	require.Contains(t, lines[2], "Restart compiles it again")
	lines = nil
	trader.noteProcesses(nil, true)
	require.Equal(t, []string{"warning terminal64.exe exited (PID 42)"}, lines)
	require.Equal(t, ProcessStopped, trader.monitorRecord(health, now).Process)
	trader.noteProcesses(nil, false)
	require.Equal(t, ProcessUnknown, trader.process)
	trader.settings.Path = ""
	trader.noteProcesses(nil, false)
	require.Equal(t, "", trader.process)
	require.Equal(t, "38 ms", pingText(38*time.Millisecond))
	require.Equal(t, "", problemHint("failed to load event packet: truncated record header"))
	require.Equal(t, -1.0, age(time.Time{}, now))
}

func TestPriceDigits_Values(t *testing.T) {
	require.Equal(t, 0, priceDigits(103480))
	require.Equal(t, 1, priceDigits(5987.4))
	require.Equal(t, 2, priceDigits(65000.12))
	require.Equal(t, 3, priceDigits(151.284))
	require.Equal(t, 5, priceDigits(1.10372))
	require.Equal(t, MaxDigits, priceDigits(1.0/3))
	require.Equal(t, 5, tickDigits([]quote.Tick{{Price: quote.Price{Bid: 1.1, Ask: 1.10002}},
		{Price: quote.Price{Bid: 1.2}}}))
	require.Equal(t, DefaultDigits, tickDigits(nil))
	require.Equal(t, 3, rateDigits([]quote.MqlRate{{Open: 151.2, High: 151.284, Low: 151,
		Close: 151.25}}))
	require.Equal(t, DefaultDigits, rateDigits([]quote.MqlRate{{}}))
}

func TestResolveCurrencies_Fallback(t *testing.T) {
	specs := []virtual.Symbol{makeSpec("EURUSD", 5), makeSpec("USDJPY", 3), makeSpec("EURJPY", 3),
		makeSpec("EURGBP", 5), makeSpec("GBPCHF", 5), makeSpec("US500", 1)}
	warnings := resolveCurrencies(specs, "USD")
	require.Len(t, warnings, 2)
	require.Contains(t, warnings[0], "EURGBP: no symbol converts GBP to USD")
	require.Contains(t, warnings[1], "GBPCHF: no symbol converts CHF to USD")
	require.Equal(t, "USD", specs[0].CurrencyProfit)
	require.Equal(t, "JPY", specs[1].CurrencyProfit)
	require.Equal(t, types.SymbolCalcModeForex, specs[2].CalcMode)
	require.Equal(t, "USD", specs[3].CurrencyProfit)
	require.Equal(t, types.SymbolCalcModeForex, specs[3].CalcMode)
	require.Equal(t, "USD", specs[4].CurrencyProfit)
	require.Equal(t, types.SymbolCalcModeCfdleverage, specs[4].CalcMode)
	require.Equal(t, "USD", specs[4].CurrencyMargin)
	require.Empty(t, specs[5].CurrencyProfit)
}

func TestLevelValues_MarshalJSON(t *testing.T) {
	data, err := json.Marshal(LevelValues{1.0868212, float32(math.NaN()), 37.5,
		float32(math.Inf(-1)), 0, 2e-7})
	require.NoError(t, err)
	require.Equal(t, "[1.08682,null,37.5,null,0,2e-07]", string(data))
	data, err = json.Marshal(SpectrumRecord{Plot: robots.Plot{Key: "spectrum"}, Time: 5, Top: 64,
		Window: 511, Picked: 37.5, Span: 9000, Levels: LevelValues{}})
	require.NoError(t, err)
	require.Equal(t, `{"key":"spectrum","title":"","pane":"","format":"","kind":"","unit":"",`+
		`"time":5,"top":64,"window":511,"picked":37.5,"span":9000,"base":0,"levels":[]}`, string(data))
}

func TestPicture_Frames(t *testing.T) {
	{
		shown := makePicture(robots.Plot{Key: "spectrum"})
		empty, found := shown.at(100)
		require.False(t, found)
		require.Equal(t, SpectrumRecord{Plot: shown.plot, Levels: LevelValues{}}, empty)
		require.Equal(t, empty, shown.read())
		shown.Draw(500, 100, nil)
		require.Equal(t, empty, shown.read())
		shown.Set(1000, []float64{3, 2, 1}, 16, 63, 20, 9000)
		shown.Set(2000, []float64{4, 5}, 16, 63, 21, 9500)
		first, found := shown.at(1999)
		require.True(t, found)
		require.Equal(t, SpectrumRecord{Plot: shown.plot, Time: 1000, Top: 16, Window: 63,
			Picked: 20, Span: 9000, Levels: LevelValues{3, 2, 1}}, first)
		early, found := shown.at(5)
		require.True(t, found)
		require.Equal(t, first, early)
		require.Equal(t, LevelValues{4, 5}, shown.read().Levels)
		require.Equal(t, int64(2000), shown.read().Time)
		shown.Draw(3000, 700, []float64{1.25, 1.5, 1})
		require.Equal(t, SpectrumRecord{Plot: shown.plot, Time: 3000, Span: 700, Base: 1.25,
			Levels: LevelValues{0, 0.25, -0.25}}, shown.read())
	}
	{
		shown := makePicture(robots.Plot{Key: "spectrum"})
		count := PictureRecent + 3*PictureHistory + 7
		levels := make([]float64, 8)
		for index := range count {
			levels[0] = float64(index)
			shown.Set(int64(index)*10, levels, 16, 63, 20, 9000)
		}
		require.Equal(t, 4, shown.stride)
		require.LessOrEqual(t, len(shown.frames), PictureHistory)
		require.GreaterOrEqual(t, len(shown.frames), PictureHistory/2)
		require.Equal(t, PictureRecent, shown.filled)
		for index := 1; index < len(shown.frames); index++ {
			require.Greater(t, shown.frames[index].time, shown.frames[index-1].time)
			require.Len(t, shown.frames[index].levels, 8)
		}
		require.Equal(t, int64(count-1)*10, shown.read().Time)
		require.Equal(t, float32(count-1), shown.read().Levels[0])
		for _, moment := range []int64{0, 5, 12345, 20000, int64(count-PictureRecent) * 10,
			int64(count-PictureRecent)*10 - 1, int64(count-3)*10 + 4, int64(count) * 100} {
			record, found := shown.at(moment)
			require.True(t, found)
			require.Equal(t, float32(record.Time/10), record.Levels[0])
			if moment < shown.frames[0].time {
				require.Equal(t, shown.frames[0].time, record.Time)
			} else {
				require.LessOrEqual(t, record.Time, moment)
				require.Less(t, min(moment, int64(count-1)*10)-record.Time, int64(80))
			}
		}
		require.Less(t, len(shown.spare), PictureHistory)
		require.Less(t, testing.AllocsPerRun(200, func() {
			shown.Set(int64(count)*10, levels, 16, 63, 20, 9000)
		}), 1.0)
	}
}

func TestPlotValues_MarshalJSON(t *testing.T) {
	data, err := json.Marshal(PlotValues{1.0868212345678, math.NaN(), 37.5, math.Inf(1), 0, -2e-7})
	require.NoError(t, err)
	require.Equal(t, "[1.086821235,null,37.5,null,0,-2e-07]", string(data))
	data, err = json.Marshal(PlotRecord{Plot: robots.Plot{Key: "line", Title: "Line"},
		Time: []int64{}, Value: PlotValues{}})
	require.NoError(t, err)
	require.Equal(t, `{"key":"line","title":"Line","pane":"","format":"","kind":"","unit":"",`+
		`"time":[],"value":[]}`, string(data))
}

func TestTrace_Points(t *testing.T) {
	{
		line := makeTrace(robots.Plot{Key: "line"})
		line.cut(5)
		require.Empty(t, line.read(0).Time)
		for index := range TraceRecent + 10 {
			line.Add(int64(index), float64(index))
		}
		record := line.read(0)
		require.Len(t, record.Time, TraceRecent+10)
		require.Len(t, line.times, 10)
		for index, time := range record.Time {
			require.Equal(t, int64(index), time)
			require.Equal(t, float64(index), record.Value[index])
		}
		require.Equal(t, []int64{TraceRecent + 8, TraceRecent + 9}, line.read(TraceRecent+8).Time)
		require.Equal(t, int64(5), line.read(5).Time[0])
		line.cut(3)
		line.cut(TraceRecent + 20)
		record = line.read(TraceRecent + 9)
		require.Equal(t, []int64{TraceRecent + 9, TraceRecent + 9}, record.Time)
		require.True(t, math.IsNaN(record.Value[1]))
	}
	{
		line := makeTrace(robots.Plot{Key: "line"})
		total := TraceRecent + 3*TraceHistory
		for index := range total {
			if index == 100 || index == TraceHistory+201 {
				line.Add(int64(index), math.NaN())
			} else {
				line.Add(int64(index), float64(index))
			}
		}
		require.Equal(t, 4, line.stride)
		require.LessOrEqual(t, len(line.times), TraceHistory)
		require.Greater(t, len(line.times), TraceHistory/2)
		record := line.read(0)
		require.True(t, slices.IsSorted(record.Time))
		require.Len(t, record.Time, len(line.times)+TraceRecent)
		require.Equal(t, int64(total-1), record.Time[len(record.Time)-1])
		require.Equal(t, int64(4), record.Time[2]-record.Time[1])
		breaks := 0
		for index, value := range record.Value {
			if math.IsNaN(value) {
				breaks++
			} else {
				require.Equal(t, float64(record.Time[index]), value)
			}
		}
		require.Equal(t, 2, breaks)
	}
}
