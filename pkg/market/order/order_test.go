package order

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
	"orion.io/tools/metabox/pkg/market/providers/mt5/virtual"
)

type market struct {
	target  *virtual.Virtual
	manager *Manager
	storage Storage
	time    Datetime
}

const (
	TestSymbol = "EURUSD"
	StartTime  = 1767225600
	TestMagic  = 77
)

func testSymbol() Symbol {
	return Symbol{Name: TestSymbol, Digits: 5, Point: 0.00001, VolumeMin: 0.01, VolumeMax: 100,
		VolumeStep: 0.01}
}

func testConfig() Config {
	return Config{Magic: TestMagic, Filling: types.OrderFillingFok, Deviation: 10,
		Symbol: testSymbol()}
}

func makeTarget(t *testing.T) *virtual.Virtual {
	result, err := virtual.New(virtual.Config{Balance: 10000, Leverage: 100,
		MarginMode: types.AccountMarginModeRetailNetting})
	require.NoError(t, err)
	require.NoError(t, result.AddSymbol(virtual.DefaultSymbol(TestSymbol)))
	require.NoError(t, result.Tick(TestSymbol, &MqlTick{Time: StartTime, Bid: 1.1, Ask: 1.1001}))
	return result
}

func makeMarket(t *testing.T, storage Storage) *market {
	result := &market{target: makeTarget(t), storage: storage, time: StartTime}
	manager, err := New(result.target, storage, testConfig())
	require.NoError(t, err)
	result.manager = manager
	result.step(t, 1.1)
	return result
}

func requireOpenError(t *testing.T, manager *Manager, request Request) {
	_, err := manager.Open(request)
	require.Error(t, err, "%+v", request)
}

func (self *market) step(t *testing.T, bid Double) {
	self.time += 60
	tick := MqlTick{Time: self.time, Bid: bid, Ask: bid + 0.0001}
	require.NoError(t, self.target.Tick(TestSymbol, &tick))
	require.NoError(t, self.manager.Tick(&tick))
}

func (self *market) open(t *testing.T, kind EnumOrderType, volume, stopLoss,
	takeProfit Double) *Position {
	result, err := self.manager.Open(Request{Type: kind, Volume: volume,
		StopLoss: stopLoss, TakeProfit: takeProfit, Comment: "test"})
	require.NoError(t, err)
	return result
}

func (self *market) real(t *testing.T) (Double, Double, Double) {
	if !self.target.PositionSelect(TestSymbol) {
		return 0, 0, 0
	}
	volume := self.target.PositionGetDouble(types.PositionVolume)
	if self.target.PositionGetInteger(types.PositionType) == Long(types.PositionTypeSell) {
		volume = -volume
	}
	return volume, self.target.PositionGetDouble(types.PositionSl),
		self.target.PositionGetDouble(types.PositionTp)
}

func TestClose_Partial(t *testing.T) {
	storage := &MemoryStorage{}
	market := makeMarket(t, storage)
	position := market.open(t, OrderTypeBuy, 0.3, 0, 0)
	require.NoError(t, market.manager.Sync())
	market.step(t, 1.101)
	require.NoError(t, position.ClosePartial(0.1))
	require.Equal(t, StateOpen, position.State())
	require.InDelta(t, 0.2, float64(position.Volume()), 1e-9)
	require.Len(t, storage.Closings, 1)
	require.Equal(t, Ulong(1), storage.Closings[0].Deal)
	require.InDelta(t, 0.1, float64(storage.Closings[0].Volume), 1e-9)
	require.InDelta(t, 9, float64(storage.Closings[0].Profit), 1e-6)
	require.Error(t, position.ClosePartial(0.015))
	require.NoError(t, market.manager.Sync())
	volume, _, _ := market.real(t)
	require.InDelta(t, 0.2, float64(volume), 1e-9)
	require.InDelta(t, 18, float64(position.Profit()), 1e-6)
	require.NoError(t, position.Close())
	require.Equal(t, StateClosed, position.State())
	require.Equal(t, ReasonClient, position.Reason())
	require.Equal(t, Double(1.101), position.PriceClose())
	require.Error(t, position.Close())
	require.Error(t, position.SetStopLoss(1))
	require.Error(t, position.SetTrailingStop(1, 0))
	require.Error(t, position.SetTrailingTakeProfit(1))
	require.Empty(t, market.manager.Positions())
	require.NoError(t, market.manager.Sync())
	volume, _, _ = market.real(t)
	require.Equal(t, Double(0), volume)
	{
		pending := market.open(t, OrderTypeSell, 0.1, 0, 0)
		require.NoError(t, pending.Close())
		require.Equal(t, StateClosed, pending.State())
		require.Equal(t, Double(0), pending.Profit())
		require.Len(t, storage.Closings, 2)
	}
}

func TestManager_Allocations(t *testing.T) {
	market := makeMarket(t, &MemoryStorage{})
	position := market.open(t, OrderTypeBuy, 0.1, 1.09, 1.12)
	require.NoError(t, position.SetTrailingStop(0.002, 0.0005))
	require.NoError(t, market.manager.Sync())
	tick := MqlTick{Time: StartTime + 3600, Bid: 1.1, Ask: 1.1001}
	var failure error
	allocations := testing.AllocsPerRun(100, func() {
		if err := market.manager.Tick(&tick); err != nil {
			failure = err
		} else if err = market.manager.Sync(); err != nil {
			failure = err
		}
	})
	require.Equal(t, float64(0), allocations)
	require.NoError(t, failure)
}

func TestNew_Errors(t *testing.T) {
	target := makeTarget(t)
	{
		_, err := New(nil, &MemoryStorage{}, testConfig())
		require.Error(t, err)
	}
	{
		_, err := New(target, nil, testConfig())
		require.Error(t, err)
	}
	{
		config := testConfig()
		config.Symbol.Digits = -1
		_, err := New(target, &MemoryStorage{}, config)
		require.Error(t, err)
	}
	{
		config := testConfig()
		config.Symbol.VolumeStep = 0
		_, err := New(target, &MemoryStorage{}, config)
		require.Error(t, err)
	}
	{
		config := testConfig()
		config.Symbol.Name = strings.Repeat("S", TextSize)
		_, err := New(target, &MemoryStorage{}, config)
		require.Error(t, err)
	}
	{
		storage := &MemoryStorage{Records: []Record{{Ticket: 1}}}
		_, err := New(target, storage, testConfig())
		require.Error(t, err)
	}
	{
		record := Record{Ticket: 1, State: StateClosed}
		copy(record.Symbol[:], TestSymbol)
		_, err := New(target, &MemoryStorage{Records: []Record{record}}, testConfig())
		require.Error(t, err)
	}
}

func TestOpen_Validation(t *testing.T) {
	target := makeTarget(t)
	manager, err := New(target, &MemoryStorage{}, testConfig())
	require.NoError(t, err)
	request := Request{Type: OrderTypeBuy, Volume: 0.1}
	{
		_, err := manager.Open(request)
		require.Error(t, err)
	}
	require.NoError(t, manager.Tick(&MqlTick{Time: StartTime, Bid: 1.1,
		Ask: 1.1001}))
	require.Error(t, manager.Tick(&MqlTick{Bid: 1.1, Ask: 1}))
	require.Error(t, manager.Tick(nil))
	requireOpenError(t, manager, Request{Type: types.OrderTypeBuyLimit,
		Volume: 0.1})
	requireOpenError(t, manager, Request{Type: OrderTypeBuy, Volume: 0.001})
	requireOpenError(t, manager, Request{Type: OrderTypeBuy, Volume: 200})
	requireOpenError(t, manager, Request{Type: OrderTypeBuy, Volume: 0.015})
	requireOpenError(t, manager, Request{Type: OrderTypeBuy, Volume: 0.1,
		StopLoss: 1.2})
	requireOpenError(t, manager, Request{Type: OrderTypeBuy, Volume: 0.1,
		TakeProfit: 1.05})
	requireOpenError(t, manager, Request{Type: OrderTypeSell, Volume: 0.1,
		StopLoss: 1.05})
	requireOpenError(t, manager, Request{Type: OrderTypeSell, Volume: 0.1,
		TakeProfit: 1.2})
	requireOpenError(t, manager, Request{Type: OrderTypeSell, Volume: 0.1,
		TakeProfit: -1})
	requireOpenError(t, manager, Request{Type: OrderTypeBuy, Volume: 0.1,
		TrailingStop: -1})
	requireOpenError(t, manager, Request{Type: OrderTypeBuy, Volume: 0.1,
		Comment: strings.Repeat("C", TextSize)})
	requireOpenError(t, manager, Request{Type: OrderTypeBuy, Volume: 0.1,
		Label: strings.Repeat("L", LabelSize)})
	position, err := manager.Open(Request{Type: OrderTypeSell, Volume: 0.1,
		StopLoss: 1.11, TakeProfit: 1.09, Magic: 5, Comment: "sell"})
	require.NoError(t, err)
	require.Equal(t, Ulong(1), position.Ticket())
	require.Equal(t, TestSymbol, position.Symbol())
	require.Equal(t, "sell", position.Comment())
	require.Equal(t, Ulong(5), position.Magic())
	require.Equal(t, OrderTypeSell, position.Type())
	require.Equal(t, StatePending, position.State())
	require.Equal(t, ReasonNone, position.Reason())
	require.Equal(t, Long(StartTime*1000), position.Time())
	require.Equal(t, Double(1.1001), position.PriceCurrent())
	require.Equal(t, Double(0), position.Profit())
	require.Error(t, position.SetStopLoss(1.09))
	require.Error(t, position.SetTrailingStop(-1, 0))
	require.Error(t, position.SetTrailingTakeProfit(-1))
	require.NoError(t, position.SetTakeProfit(1.08))
	require.Equal(t, Double(1.08), position.TakeProfit())
	require.Equal(t, position, manager.Position(1))
	require.Nil(t, manager.Position(2))
	require.Len(t, manager.Positions(), 1)
	require.Equal(t, Double(0), manager.Expected())
	require.Equal(t, TestSymbol, manager.Symbol().Name)
	{
		record := Record{Ticket: 1, State: StateOpen}
		copy(record.Symbol[:], "GBPUSD")
		_, err := New(target, &MemoryStorage{Records: []Record{record}}, testConfig())
		require.Error(t, err)
	}
	{
		require.NoError(t, position.Modify(1.1100004, 1.080006))
		require.Equal(t, Double(1.11), position.StopLoss())
		require.Equal(t, Double(1.08001), position.TakeProfit())
	}
}

func TestRestore_FileStorage(t *testing.T) {
	path := t.TempDir()
	target := makeTarget(t)
	tick := MqlTick{Time: StartTime + 60, Bid: 1.1, Ask: 1.1001}
	{
		storage, freeFunc, err := NewFileStorage(path, true)
		defer freeFunc()
		require.NoError(t, err)
		manager, err := New(target, storage, testConfig())
		require.NoError(t, err)
		require.NoError(t, manager.Tick(&tick))
		buy, err := manager.Open(Request{Type: OrderTypeBuy, Volume: 0.2,
			StopLoss: 1.09, Comment: "buy", Label: "robot-1/breakout"})
		require.NoError(t, err)
		require.NoError(t, buy.SetTrailingStop(0.003, 0.001))
		_, err = manager.Open(Request{Type: OrderTypeSell, Volume: 0.05})
		require.NoError(t, err)
		require.NoError(t, manager.Sync())
		require.NoError(t, buy.ClosePartial(0.05))
		require.NoError(t, manager.Sync())
		closings := make([]Closing, 4)
		count, err := storage.ReadArchive(1, closings)
		require.NoError(t, err)
		require.Equal(t, 1, count)
		require.Equal(t, Ulong(1), closings[0].Ticket)
		require.Equal(t, "robot-1/breakout", getText(closings[0].Label[:]))
		entries := make([]SyncEntry, 4)
		count, err = storage.ReadSyncs(1, entries)
		require.NoError(t, err)
		require.Equal(t, 3, count)
		require.Equal(t, Uint(types.TradeRetcodeDone), entries[0].Retcode)
		require.NotZero(t, entries[0].Deal)
		freeFunc()
	}
	storage, freeFunc, err := NewFileStorage(path, false)
	defer freeFunc()
	require.NoError(t, err)
	manager, err := New(target, storage, testConfig())
	require.NoError(t, err)
	positions := manager.Positions()
	require.Len(t, positions, 2)
	require.Equal(t, "buy", positions[0].Comment())
	require.Equal(t, "robot-1/breakout", positions[0].Label())
	require.Equal(t, StateOpen, positions[0].State())
	require.InDelta(t, 0.15, float64(positions[0].Volume()), 1e-9)
	require.Equal(t, Double(0.003), positions[0].Record().TrailingStop)
	require.InDelta(t, 0.1, float64(manager.Expected()), 1e-9)
	require.NoError(t, manager.Tick(&tick))
	position, err := manager.Open(Request{Type: OrderTypeBuy, Volume: 0.1})
	require.NoError(t, err)
	require.Equal(t, Ulong(3), position.Ticket())
	{
		require.NoError(t, writeFile(path+"/"+SnapshotName, []byte("bad"), false))
		_, _, err := storage.Load()
		require.Error(t, err)
		require.NoError(t, writeFile(path+"/"+SnapshotName, []byte(SnapshotMagic+
			strings.Repeat("\x01", 40)), false))
		_, _, err = storage.Load()
		require.Error(t, err)
	}
	{
		_, _, err := NewFileStorage(path+"/"+SnapshotName+"/x", false)
		require.Error(t, err)
	}
}

func TestRestore_InFlight(t *testing.T) {
	target := makeTarget(t)
	request := MqlTradeRequest{Action: types.TradeActionDeal, Magic: TestMagic,
		Symbol: TestSymbol, Volume: 0.1, Type: OrderTypeBuy, TypeFilling: types.OrderFillingFok,
		Comment: comment(4)}
	var result MqlTradeResult
	require.True(t, target.OrderSend(&request, &result))
	record := Record{Ticket: 9, Sync: 4, Volume: 0.1, Type: OrderTypeBuy, State: StatePending}
	copy(record.Symbol[:], TestSymbol)
	lost := record
	lost.Ticket, lost.Sync = 10, 5
	storage := &MemoryStorage{Header: Header{Ticket: 10, Sync: 5}, Records: []Record{record, lost}}
	manager, err := New(target, storage, testConfig())
	require.NoError(t, err)
	positions := manager.Positions()
	require.Equal(t, StateOpen, positions[0].State())
	require.Equal(t, result.Price, positions[0].PriceOpen())
	require.Equal(t, StatePending, positions[1].State())
	require.InDelta(t, 0.1, float64(manager.Expected()), 1e-9)
	require.NoError(t, manager.Tick(&MqlTick{Time: StartTime, Bid: 1.1, Ask: 1.1001}))
	require.NoError(t, manager.Sync())
	require.Equal(t, StateOpen, positions[1].State())
	require.InDelta(t, 0.2, float64(manager.Expected()), 1e-9)
	require.Equal(t, Ulong(6), storage.Entries[len(storage.Entries)-1].Sync)
}

func TestSync_Netting(t *testing.T) {
	storage := &MemoryStorage{}
	market := makeMarket(t, storage)
	far := market.open(t, OrderTypeBuy, 0.3, 1.09, 1.12)
	near := market.open(t, OrderTypeBuy, 0.1, 1.095, 1.11)
	hedge := market.open(t, OrderTypeSell, 0.1, 0, 0)
	require.NoError(t, market.manager.Sync())
	for _, position := range []*Position{far, near} {
		require.Equal(t, StateOpen, position.State())
		require.Equal(t, Double(1.1001), position.PriceOpen())
	}
	require.Equal(t, Double(1.1), hedge.PriceOpen())
	volume, stopLoss, takeProfit := market.real(t)
	require.InDelta(t, 0.3, float64(volume), 1e-9)
	require.Equal(t, Double(1.09), stopLoss)
	require.Equal(t, Double(1.12), takeProfit)
	require.InDelta(t, 0.3, float64(market.manager.Expected()), 1e-9)
	require.Equal(t, Ulong(2), storage.Header.Sync)
	require.Equal(t, "mb:1", comment(storage.Entries[0].Sync))
	market.step(t, 1.0949)
	require.Equal(t, StateClosed, near.State())
	require.Equal(t, ReasonStopLoss, near.Reason())
	require.Equal(t, Double(1.0949), near.PriceClose())
	require.Less(t, float64(near.Profit()), 0.0)
	require.NoError(t, market.manager.Sync())
	volume, _, _ = market.real(t)
	require.InDelta(t, 0.2, float64(volume), 1e-9)
	require.NoError(t, hedge.Close())
	require.NoError(t, far.SetStopLoss(1.085))
	require.NoError(t, market.manager.Sync())
	volume, stopLoss, _ = market.real(t)
	require.InDelta(t, 0.3, float64(volume), 1e-9)
	require.Equal(t, Double(1.085), stopLoss)
	reverse := market.open(t, OrderTypeSell, 0.5, 1.1, 1.05)
	require.NoError(t, market.manager.Sync())
	volume, stopLoss, takeProfit = market.real(t)
	require.InDelta(t, -0.2, float64(volume), 1e-9)
	require.Equal(t, Double(1.1), stopLoss)
	require.Equal(t, Double(1.05), takeProfit)
	require.Equal(t, StateOpen, reverse.State())
}

func TestTick_Reconcile(t *testing.T) {
	market := makeMarket(t, &MemoryStorage{})
	buy := market.open(t, OrderTypeBuy, 0.1, 1.09, 0)
	sell := market.open(t, OrderTypeSell, 0.05, 0, 0)
	require.NoError(t, market.manager.Sync())
	volume, stopLoss, _ := market.real(t)
	require.InDelta(t, 0.05, float64(volume), 1e-9)
	require.Equal(t, Double(1.09), stopLoss)
	market.step(t, 1.0899)
	require.Equal(t, StateClosed, buy.State())
	require.Equal(t, ReasonStopLoss, buy.Reason())
	require.Equal(t, StateOpen, sell.State())
	require.NoError(t, market.manager.Sync())
	volume, _, _ = market.real(t)
	require.InDelta(t, -0.05, float64(volume), 1e-9)
	{
		request := MqlTradeRequest{Action: types.TradeActionDeal, Symbol: TestSymbol,
			Volume: 0.1, Type: OrderTypeBuy, TypeFilling: types.OrderFillingFok}
		var result MqlTradeResult
		require.True(t, market.target.OrderSend(&request, &result))
		market.time += 60
		tick := MqlTick{Time: market.time, Bid: 1.09, Ask: 1.0901}
		require.NoError(t, market.target.Tick(TestSymbol, &tick))
		require.Error(t, market.manager.Tick(&tick))
		require.NoError(t, market.manager.Sync())
		volume, _, _ = market.real(t)
		require.InDelta(t, -0.05, float64(volume), 1e-9)
	}
	{
		request := MqlTradeRequest{Action: types.TradeActionDeal, Symbol: TestSymbol,
			Volume: 0.02, Type: OrderTypeBuy, TypeFilling: types.OrderFillingFok}
		var result MqlTradeResult
		require.True(t, market.target.OrderSend(&request, &result))
		market.step(t, 1.09)
		require.InDelta(t, 0.03, float64(sell.Volume()), 1e-9)
		require.Equal(t, ReasonNone, sell.Reason())
		closings := market.storage.(*MemoryStorage).Closings
		require.Equal(t, ReasonServer, closings[len(closings)-1].Reason)
		require.InDelta(t, 0.02, float64(closings[len(closings)-1].Volume), 1e-9)
		require.InDelta(t, -0.03, float64(market.manager.Expected()), 1e-9)
	}
}

func TestSync_Rejected(t *testing.T) {
	market := makeMarket(t, &MemoryStorage{})
	position := market.open(t, OrderTypeBuy, 90, 0, 0)
	require.Error(t, market.manager.Sync())
	require.Equal(t, StatePending, position.State())
	require.Equal(t, Ulong(1), position.Record().Sync)
	require.Equal(t, Double(0), market.manager.Expected())
	require.NoError(t, position.Close())
	require.NoError(t, market.manager.Sync())
	market.manager.book.symbol.StopsLevel = 10
	stopped := market.open(t, OrderTypeBuy, 0.1, 1.0998, 0)
	market.step(t, 1.09985)
	require.NoError(t, market.manager.Sync())
	require.Equal(t, StateOpen, stopped.State())
	volume, stopLoss, _ := market.real(t)
	require.InDelta(t, 0.1, float64(volume), 1e-9)
	require.Equal(t, Double(0), stopLoss)
}

func TestTick_Swap(t *testing.T) {
	target, err := virtual.New(virtual.Config{Balance: 10000, Leverage: 100,
		MarginMode: types.AccountMarginModeRetailNetting})
	require.NoError(t, err)
	spec := virtual.DefaultSymbol(TestSymbol)
	spec.SwapMode, spec.SwapLong, spec.SwapShort = types.SymbolSwapModePoints, -5, 2
	require.NoError(t, target.AddSymbol(spec))
	monday := Datetime(StartTime + 4*86400)
	tick := MqlTick{Time: monday, Bid: 1.1, Ask: 1.1001}
	require.NoError(t, target.Tick(TestSymbol, &tick))
	manager, err := New(target, &MemoryStorage{}, testConfig())
	require.NoError(t, err)
	require.NoError(t, manager.Tick(&tick))
	small, err := manager.Open(Request{Type: OrderTypeBuy, Volume: 0.25})
	require.NoError(t, err)
	large, err := manager.Open(Request{Type: OrderTypeBuy, Volume: 0.75})
	require.NoError(t, err)
	require.NoError(t, manager.Sync())
	tick.Time += 86400
	require.NoError(t, target.Tick(TestSymbol, &tick))
	require.NoError(t, manager.Tick(&tick))
	require.InDelta(t, -1.25, float64(small.Swap()), 1e-6)
	require.InDelta(t, -3.75, float64(large.Swap()), 1e-6)
	require.Equal(t, Double(0), large.Commission())
	require.NoError(t, small.Close())
	require.Equal(t, Long(tick.Time)*1000, small.TimeClose())
	require.InDelta(t, -1.25, float64(small.Swap()), 1e-6)
}

func TestTick_Trailing(t *testing.T) {
	market := makeMarket(t, &MemoryStorage{})
	stop := market.open(t, OrderTypeBuy, 0.1, 0, 0)
	require.NoError(t, stop.SetTrailingStop(0.002, 0.0005))
	take := market.open(t, OrderTypeSell, 0.1, 0, 1.098)
	require.NoError(t, take.SetTrailingTakeProfit(0.001))
	require.NoError(t, market.manager.Sync())
	_, _, takeProfit := market.real(t)
	require.Equal(t, Double(0), takeProfit)
	market.step(t, 1.1)
	require.Equal(t, Double(1.098), stop.StopLoss())
	market.step(t, 1.1003)
	require.Equal(t, Double(1.098), stop.StopLoss())
	market.step(t, 1.101)
	require.InDelta(t, 1.099, float64(stop.StopLoss()), 1e-9)
	market.step(t, 1.0978)
	require.Equal(t, StateClosed, stop.State())
	require.Equal(t, ReasonStopLoss, stop.Reason())
	require.Equal(t, StateOpen, take.State())
	require.Equal(t, Double(1.0979), take.Record().Extreme)
	market.step(t, 1.0965)
	require.Equal(t, Double(1.0966), take.Record().Extreme)
	market.step(t, 1.0975)
	require.Equal(t, StateClosed, take.State())
	require.Equal(t, ReasonTakeProfit, take.Reason())
	require.Greater(t, float64(take.Profit()), 0.0)
	plain := market.open(t, OrderTypeBuy, 0.1, 0, 1.0985)
	require.NoError(t, market.manager.Sync())
	market.step(t, 1.0986)
	require.Equal(t, ReasonTakeProfit, plain.Reason())
	short := market.open(t, OrderTypeSell, 0.1, 0, 0)
	require.NoError(t, short.SetTrailingStop(0.002, 0))
	require.NoError(t, market.manager.Sync())
	market.step(t, 1.0986)
	require.InDelta(t, 1.1007, float64(short.StopLoss()), 1e-9)
	market.step(t, 1.1007)
	require.Equal(t, ReasonStopLoss, short.Reason())
}
