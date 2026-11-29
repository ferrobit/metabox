package terminal

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/market/providers/mt5"
	"orion.io/tools/metabox/pkg/market/providers/mt5/direct"
	"orion.io/tools/metabox/pkg/market/providers/mt5/proxy"
	"orion.io/tools/metabox/pkg/market/providers/mt5/remote"
	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
	"orion.io/tools/metabox/pkg/market/providers/mt5/virtual"
)

type expert struct {
	mt5.HandlerStub
	api     *proxy.Proxy
	balance Double
	ticks   int
	trades  int
	deinit  Int
	retcode Uint
	comment string
	types   []types.EnumTradeTransactionType
	symbols []string
}

const (
	StartTime  = 1767225600
	TestSymbol = "EURUSD"
)

var _ mt5.Handler = &expert{}

func makeVirtual(t *testing.T) *virtual.Virtual {
	result, err := virtual.New(virtual.Config{Balance: 10000, Leverage: 100,
		MarginMode: types.AccountMarginModeRetailHedging})
	require.NoError(t, err)
	require.NoError(t, result.AddSymbol(virtual.DefaultSymbol(TestSymbol)))
	require.NoError(t, result.Tick(TestSymbol, &types.MqlTick{Time: StartTime, Bid: 1.1,
		Ask: 1.1001}))
	return result
}

func makeLocal(t *testing.T) (*virtual.Virtual, *proxy.Proxy, *Terminal) {
	target := makeVirtual(t)
	terminal, err := New(target, nil, proxy.DefaultConfig())
	require.NoError(t, err)
	api, err := proxy.New(proxy.DefaultConfig(), terminal)
	require.NoError(t, err)
	return target, api, terminal
}

func marketRequest(volume Double) MqlTradeRequest {
	return MqlTradeRequest{Action: types.TradeActionDeal, Symbol: TestSymbol, Volume: volume,
		Type: types.OrderTypeBuy, TypeFilling: types.OrderFillingFok, Comment: "metabox"}
}

func runScenario(t *testing.T, target *virtual.Virtual, terminal *Terminal, expert *expert) {
	target.SetHandler(terminal)
	require.Equal(t, Int(7), terminal.OnInit())
	require.NoError(t, terminal.Err())
	require.Equal(t, Double(10000), expert.balance)
	terminal.OnTick()
	require.NoError(t, terminal.Err())
	require.Equal(t, Uint(types.TradeRetcodeDone), expert.retcode, expert.comment)
	require.Equal(t, Int(1), target.PositionsTotal())
	target.Dispatch()
	require.NoError(t, terminal.Err())
	require.Equal(t, []types.EnumTradeTransactionType{types.TradeTransactionOrderAdd,
		types.TradeTransactionDealAdd, types.TradeTransactionOrderDelete,
		types.TradeTransactionHistoryAdd, types.TradeTransactionRequest}, expert.types)
	require.Equal(t, TestSymbol, expert.symbols[0])
	require.Equal(t, 1, expert.trades)
	terminal.OnTick()
	require.Equal(t, 2, expert.ticks)
	require.Equal(t, Int(1), target.PositionsTotal())
	require.Equal(t, target.AccountInfoDouble(types.AccountEquity), terminal.OnTester())
	terminal.OnDeinit(3)
	require.Equal(t, Int(3), expert.deinit)
	require.NoError(t, terminal.Err())
	require.Equal(t, Int(0), terminal.Status())
	require.Equal(t, uint64(11), terminal.Events())
}

func TestDirect_Scenario(t *testing.T) {
	target := makeVirtual(t)
	entry, err := direct.New(proxy.DefaultConfig())
	require.NoError(t, err)
	defer entry.Free()
	expert := &expert{api: entry.Proxy()}
	entry.Proxy().SetHandler(expert)
	link, err := NewDirectLink(entry)
	require.NoError(t, err)
	terminal, err := New(target, link, proxy.DefaultConfig())
	require.NoError(t, err)
	runScenario(t, target, terminal, expert)
	require.False(t, entry.Running())
	require.Equal(t, uint64(16), terminal.Exchanges())
}

func TestDirect_ExchangeOutsideHandler(t *testing.T) {
	entry, err := direct.New(proxy.DefaultConfig())
	require.NoError(t, err)
	defer entry.Free()
	_, err = entry.Exchange(nil)
	require.Error(t, err)
	require.Equal(t, Int(0), entry.Proxy().OrdersTotal())
	require.Error(t, entry.Proxy().Err())
	require.Equal(t, Int(types.ErrInternalError), entry.Proxy().GetLastError())
}

func TestExchange_BadPackets(t *testing.T) {
	_, api, terminal := makeLocal(t)
	{
		_, err := terminal.Exchange([]byte{1, 2, 3})
		require.Error(t, err)
	}
	{
		packet := proxy.NewWriter(proxy.MinCapacity, 4)
		_, err := terminal.Exchange(packet.Finish(proxy.KindDone))
		require.Error(t, err)
	}
	{
		packet := proxy.NewWriter(proxy.MinCapacity, 4)
		data := packet.Finish(proxy.KindCalls)
		data[8]++
		_, err := terminal.Exchange(data)
		require.Error(t, err)
	}
	{
		_, err := api.Handle([]byte{1})
		require.Error(t, err)
	}
}

func TestProxy_Batch(t *testing.T) {
	target, api, terminal := makeLocal(t)
	request := marketRequest(0.2)
	send := api.DeferOrderSend(&request)
	total := api.DeferPositionsTotal()
	balance := api.DeferAccountInfoDouble(types.AccountBalance)
	currency := api.DeferAccountInfoString(types.AccountCurrency)
	require.Equal(t, uint32(4), api.Pending())
	require.Equal(t, uint64(0), api.Exchanges())
	require.False(t, total.Ready())
	var result MqlTradeResult
	sent, err := send.Get(&result)
	require.NoError(t, err)
	require.True(t, sent)
	require.Equal(t, Uint(types.TradeRetcodeDone), result.Retcode)
	require.NotZero(t, result.Deal)
	require.Equal(t, uint64(1), api.Exchanges())
	require.True(t, total.Ready())
	count, err := total.Get()
	require.NoError(t, err)
	require.Equal(t, Int(1), count)
	value, err := balance.Get()
	require.NoError(t, err)
	require.Equal(t, Double(10000), value)
	text, err := currency.Get()
	require.NoError(t, err)
	require.Equal(t, "USD", text)
	require.Equal(t, uint64(1), api.Exchanges())
	require.Equal(t, uint64(1), terminal.Exchanges()+1)
	api.DeferOrdersTotal()
	require.NoError(t, api.Flush())
	_, err = total.Get()
	require.Error(t, err)
	require.Equal(t, Int(1), target.PositionsTotal())
}

func TestProxy_Errors(t *testing.T) {
	_, api, terminal := makeLocal(t)
	require.Equal(t, Int(0), api.GetLastError())
	api.SetUserError(5)
	require.Equal(t, Int(types.ErrUserErrorFirst+5), api.GetLastError())
	api.ResetLastError()
	require.Equal(t, Int(0), api.GetLastError())
	require.False(t, api.OrderSelect(12345))
	require.NotEqual(t, Int(0), api.GetLastError())
	require.NoError(t, api.Flush())
	{
		_, err := proxy.New(proxy.Config{Capacity: 10, Records: 1}, terminal)
		require.Error(t, err)
	}
	{
		_, err := proxy.New(proxy.Config{Capacity: proxy.MinCapacity}, terminal)
		require.Error(t, err)
	}
	{
		_, err := proxy.New(proxy.DefaultConfig(), nil)
		require.Error(t, err)
	}
	{
		_, err := proxy.New(proxy.Config{Capacity: proxy.MinCapacity, Records: 4}, terminal)
		require.Error(t, err)
	}
	{
		huge := make([]byte, 2*proxy.MinCapacity)
		small, err := proxy.New(proxy.Config{Capacity: proxy.MinCapacity, Records: 4, Block: 64,
			Blocks: 1}, terminal)
		require.NoError(t, err)
		_, err = small.DeferPositionSelect(string(huge)).Get()
		require.Error(t, err)
	}
}

func TestProxy_Symbols(t *testing.T) {
	target, api, _ := makeLocal(t)
	require.Equal(t, Int(1), api.SymbolsTotal(false))
	require.Equal(t, TestSymbol, api.SymbolName(0, true))
	require.True(t, api.SymbolSelect(TestSymbol, true))
	var tick MqlTick
	require.True(t, api.SymbolInfoTick(TestSymbol, &tick))
	require.Equal(t, MqlTick{Time: StartTime, Bid: 1.1, Ask: 1.1001, TimeMsc: StartTime * 1000},
		tick)
	require.Equal(t, Long(5), api.SymbolInfoInteger(TestSymbol, types.SymbolDigits))
	require.Equal(t, Long(10), api.SymbolInfoInteger(TestSymbol, types.SymbolSpread))
	require.Equal(t, Double(1.1), api.SymbolInfoDouble(TestSymbol, types.SymbolBid))
	require.Equal(t, target.SymbolInfoDouble(TestSymbol, types.SymbolPoint),
		api.SymbolInfoDouble(TestSymbol, types.SymbolPoint))
	require.Equal(t, "USD", api.SymbolInfoString(TestSymbol, types.SymbolCurrencyProfit))
	require.Equal(t, Int(0), api.GetLastError())
	require.NoError(t, api.Err())
	{
		require.False(t, api.SymbolInfoTick("GBPUSD", &tick))
		require.Equal(t, Int(types.ErrMarketUnknownSymbol), api.GetLastError())
		require.False(t, api.SymbolSelect("GBPUSD", true))
		require.Equal(t, "", api.SymbolName(5, true))
		require.Zero(t, api.SymbolInfoDouble("GBPUSD", types.SymbolBid))
		require.Zero(t, api.SymbolInfoInteger(TestSymbol, types.SymbolSector))
		require.Equal(t, Int(types.ErrMarketWrongProperty), api.GetLastError())
		require.Equal(t, "", api.SymbolInfoString("GBPUSD", types.SymbolPath))
		require.NoError(t, api.Err())
	}
	{
		var failure error
		allocations := testing.AllocsPerRun(100, func() {
			info := api.DeferSymbolInfoTick(TestSymbol)
			point := api.DeferSymbolInfoDouble(TestSymbol, types.SymbolPoint)
			if _, err := info.Get(&tick); err != nil {
				failure = err
			} else if _, err = point.Get(); err != nil {
				failure = err
			}
			api.SymbolInfoInteger(TestSymbol, types.SymbolTradeStopsLevel)
			api.SymbolInfoString(TestSymbol, types.SymbolCurrencyBase)
		})
		require.Zero(t, allocations)
		require.NoError(t, failure)
	}
}

func TestProxy_Ticks(t *testing.T) {
	target, api, terminal := makeLocal(t)
	tape := virtual.NewTape()
	target.SetHistory(tape)
	for index := range 1300 {
		moment := Long(StartTime*1000 + 250*index)
		require.NoError(t, tape.Add(TestSymbol, &MqlTick{Time: types.Datetime(moment / 1000),
			Bid: 1.1 + Double(index)*0.00001, Ask: 1.1001 + Double(index)*0.00001,
			Last: Double(index), Volume: types.Ulong(index), TimeMsc: moment,
			Flags: Uint(types.TickFlagBid), VolumeReal: Double(index) / 2}))
	}
	var ticks, direct []MqlTick
	{
		exchanges := api.Exchanges()
		require.Equal(t, Int(1300), api.CopyTicks(TestSymbol, &ticks, 3, 0, 5000))
		require.Equal(t, exchanges+3, api.Exchanges())
		require.Equal(t, Int(1300), target.CopyTicks(TestSymbol, &direct, 3, 0, 5000))
		require.Equal(t, direct, ticks)
		require.Equal(t, Double(1299)/2, ticks[1299].VolumeReal)
		require.Equal(t, Int(0), api.GetLastError())
		require.Equal(t, Int(7), api.CopyTicks(TestSymbol, &ticks, 1, 0, 7))
		require.Equal(t, direct[1293:], ticks)
		require.Equal(t, exchanges+4, api.Exchanges())
		require.Equal(t, Int(600), api.CopyTicks(TestSymbol, &ticks, 3, StartTime*1000+2500, 600))
		require.Equal(t, direct[10:610], ticks)
		require.Equal(t, Int(0), api.CopyTicks(TestSymbol, &ticks, 2, 0, 7))
		require.Empty(t, ticks)
		require.NoError(t, api.Err())
	}
	{
		require.Equal(t, Int(1300), api.CopyTicksRange(TestSymbol, &ticks, 3, 0, 0))
		require.Equal(t, direct, ticks)
		require.Equal(t, Int(3), api.CopyTicksRange(TestSymbol, &ticks, 3, StartTime*1000+1,
			StartTime*1000+750))
		require.Equal(t, direct[1:4], ticks)
		require.NoError(t, api.Err())
	}
	{
		pending := api.DeferAccountInfoDouble(types.AccountBalance)
		require.Equal(t, Int(2), api.CopyTicks(TestSymbol, &ticks, 3, 0, 2))
		_, err := pending.Get()
		require.Error(t, err)
		require.Equal(t, Int(-1), api.CopyTicks("GBPUSD", &ticks, 3, 0, 2))
		require.Equal(t, Int(types.ErrMarketUnknownSymbol), api.GetLastError())
		require.Empty(t, ticks)
		require.Equal(t, Int(-1), api.CopyTicksRange(TestSymbol, &ticks, 3, 9, 1))
		require.Equal(t, Int(types.ErrInvalidParameter), api.GetLastError())
		require.NoError(t, api.Err())
		require.NoError(t, terminal.Err())
	}
	{
		allocations := testing.AllocsPerRun(20, func() {
			api.CopyTicks(TestSymbol, &ticks, 3, 0, 1000)
			api.CopyTicksRange(TestSymbol, &ticks, 3, StartTime*1000, 0)
		})
		require.Zero(t, allocations)
		require.Len(t, ticks, 1300)
	}
	{
		config := proxy.DefaultConfig()
		config.Capacity = proxy.MinCapacity
		terminal, err := New(target, nil, config)
		require.NoError(t, err)
		small, err := proxy.New(config, terminal)
		require.NoError(t, err)
		exchanges := small.Exchanges()
		require.Equal(t, Int(1300), small.CopyTicks(TestSymbol, &ticks, 3, 0, 5000))
		require.Equal(t, direct, ticks)
		require.Equal(t, exchanges+87, small.Exchanges())
		require.NoError(t, small.Err())
	}
	{
		config := proxy.DefaultConfig()
		config.Capacity = proxy.MinCapacity
		terminal, err := New(target, nil, config)
		require.NoError(t, err)
		wide, err := proxy.New(proxy.DefaultConfig(), terminal)
		require.NoError(t, err)
		require.Equal(t, Int(1300), wide.CopyTicksRange(TestSymbol, &ticks, 3, 0, 0))
		require.Equal(t, direct, ticks)
		require.NoError(t, wide.Err())
	}
	{
		require.Equal(t, Int(-1), api.CopyTicks(TestSymbol, nil, 3, 0, 2))
		require.Error(t, api.Err())
		require.Equal(t, Int(-1), api.CopyTicksRange(TestSymbol, nil, 3, 0, 2))
		require.Equal(t, Int(types.ErrInternalError), api.GetLastError())
	}
}

func TestProxy_Trading(t *testing.T) {
	target, api, _ := makeLocal(t)
	var margin, profit, value Double
	require.True(t, api.OrderCalcMargin(types.OrderTypeBuy, TestSymbol, 1, 1.1001, &margin))
	require.InDelta(t, 1100, float64(margin), 1e-6)
	require.True(t, api.OrderCalcProfit(types.OrderTypeBuy, TestSymbol, 1, 1.1, 1.2, &profit))
	require.InDelta(t, 10000, float64(profit), 1e-6)
	request := marketRequest(0.1)
	var check MqlTradeCheckResult
	require.True(t, api.OrderCheck(&request, &check))
	require.Equal(t, Uint(0), check.Retcode)
	var result MqlTradeResult
	require.True(t, api.OrderSend(&request, &result))
	ticket := api.PositionGetTicket(0)
	require.NotZero(t, ticket)
	require.Equal(t, TestSymbol, api.PositionGetSymbol(0))
	require.True(t, api.PositionSelect(TestSymbol))
	require.True(t, api.PositionSelectByTicket(ticket))
	require.Equal(t, Long(ticket), api.PositionGetInteger(types.PositionTicket))
	require.True(t, api.PositionGetDoubleValue(types.PositionVolume, &value))
	require.Equal(t, Double(0.1), value)
	var comment string
	require.True(t, api.PositionGetStringValue(types.PositionComment, &comment))
	require.Equal(t, "metabox", comment)
	require.Equal(t, "metabox", api.PositionGetString(types.PositionComment))
	require.Equal(t, Double(0.1), api.PositionGetDouble(types.PositionVolume))
	pending := MqlTradeRequest{Action: types.TradeActionPending, Symbol: TestSymbol,
		Volume: 0.1, Price: 1.05, Type: types.OrderTypeBuyLimit,
		TypeFilling: types.OrderFillingReturn}
	require.True(t, api.OrderSendAsync(&pending, &result))
	require.Equal(t, Int(1), api.OrdersTotal())
	order := api.OrderGetTicket(0)
	require.True(t, api.OrderSelect(order))
	require.Equal(t, Long(types.OrderTypeBuyLimit), api.OrderGetInteger(types.OrderType))
	var integer Long
	require.True(t, api.OrderGetIntegerValue(types.OrderType, &integer))
	require.Equal(t, Double(1.05), api.OrderGetDouble(types.OrderPriceOpen))
	require.True(t, api.OrderGetDoubleValue(types.OrderPriceOpen, &value))
	require.Equal(t, TestSymbol, api.OrderGetString(types.OrderSymbol))
	require.True(t, api.OrderGetStringValue(types.OrderSymbol, &comment))
	require.True(t, api.HistorySelect(0, StartTime+1))
	require.Equal(t, target.HistoryOrdersTotal(), api.HistoryOrdersTotal())
	require.Equal(t, target.HistoryDealsTotal(), api.HistoryDealsTotal())
	historyOrder := api.HistoryOrderGetTicket(0)
	deal := api.HistoryDealGetTicket(api.HistoryDealsTotal() - 1)
	require.True(t, api.HistoryOrderSelect(historyOrder))
	require.True(t, api.HistoryDealSelect(deal))
	require.True(t, api.HistorySelectByPosition(ticket))
	require.True(t, api.HistorySelect(0, StartTime+1))
	require.Equal(t, TestSymbol, api.HistoryOrderGetString(historyOrder, types.OrderSymbol))
	require.True(t, api.HistoryOrderGetStringValue(historyOrder, types.OrderSymbol, &comment))
	require.Equal(t, Long(historyOrder),
		api.HistoryOrderGetInteger(historyOrder, types.OrderTicket))
	require.True(t, api.HistoryOrderGetIntegerValue(historyOrder, types.OrderTicket,
		&integer))
	require.Equal(t, Double(0.1),
		api.HistoryOrderGetDouble(historyOrder, types.OrderVolumeInitial))
	require.True(t, api.HistoryOrderGetDoubleValue(historyOrder, types.OrderVolumeInitial,
		&value))
	require.Equal(t, Long(deal), api.HistoryDealGetInteger(deal, types.DealTicket))
	require.True(t, api.HistoryDealGetIntegerValue(deal, types.DealTicket, &integer))
	require.Equal(t, Double(0.1), api.HistoryDealGetDouble(deal, types.DealVolume))
	require.True(t, api.HistoryDealGetDoubleValue(deal, types.DealVolume, &value))
	require.Equal(t, TestSymbol, api.HistoryDealGetString(deal, types.DealSymbol))
	require.True(t, api.HistoryDealGetStringValue(deal, types.DealSymbol, &comment))
	require.Equal(t, Long(100), api.AccountInfoInteger(types.AccountLeverage))
	require.Equal(t, target.AccountInfoDouble(types.AccountMargin),
		api.AccountInfoDouble(types.AccountMargin))
	require.NoError(t, api.Err())
}

func TestProxy_Allocations(t *testing.T) {
	_, api, _ := makeLocal(t)
	var margin Double
	var failure error
	allocations := testing.AllocsPerRun(100, func() {
		calc := api.DeferOrderCalcMargin(types.OrderTypeBuy, TestSymbol, 1, 1.1)
		balance := api.DeferAccountInfoDouble(types.AccountBalance)
		if _, err := calc.Get(&margin); err != nil {
			failure = err
		} else if _, err = balance.Get(); err != nil {
			failure = err
		}
		api.AccountInfoString(types.AccountCurrency)
	})
	require.Equal(t, float64(0), allocations)
	require.NoError(t, failure)
}

func TestProxy_Memory(t *testing.T) {
	target := makeVirtual(t)
	entry, err := direct.New(proxy.DefaultConfig())
	require.NoError(t, err)
	defer entry.Free()
	api := entry.Proxy()
	expert := &expert{api: api}
	api.SetHandler(expert)
	link, err := NewDirectLink(entry)
	require.NoError(t, err)
	terminal, err := New(target, link, proxy.DefaultConfig())
	require.NoError(t, err)
	runScenario(t, target, terminal, expert)
	stats := api.Memory()
	require.Positive(t, stats.Peak)
	require.Zero(t, stats.Grown)
	require.Zero(t, stats.Oversized)
	{
		_, api, _ := makeLocal(t)
		require.NotEmpty(t, api.AccountInfoString(types.AccountCurrency))
		used := api.Memory().Used
		require.Positive(t, used)
		require.Zero(t, api.Memory().Peak)
		api.Free()
		require.Zero(t, api.Memory().Used)
		require.Equal(t, used, api.Memory().Peak)
	}
}

func TestRemote_Scenario(t *testing.T) {
	target := makeVirtual(t)
	link, err := DialRemote("127.0.0.1:0", "127.0.0.1:1", 5*time.Second)
	require.NoError(t, err)
	defer func() { require.NoError(t, link.Close()) }()
	config := remote.DefaultConfig()
	config.Listen, config.Terminal = "127.0.0.1:0", link.Address().String()
	server, err := remote.Listen(config)
	require.NoError(t, err)
	link.SetServer(server.Address())
	expert := &expert{api: server.Proxy()}
	server.Proxy().SetHandler(expert)
	served := make(chan error, 1)
	go func() {
		served <- server.Serve()
	}()
	terminal, err := New(target, link, config.Proxy)
	require.NoError(t, err)
	runScenario(t, target, terminal, expert)
	require.NoError(t, server.Close())
	require.NoError(t, <-served)
	{
		_, err := remote.Listen(remote.Config{Proxy: proxy.DefaultConfig(), Timeout: time.Second})
		require.Error(t, err)
	}
	{
		_, err := DialRemote("bad", "127.0.0.1:1", time.Second)
		require.Error(t, err)
	}
}

func (self *expert) OnInit() Int {
	self.balance = self.api.AccountInfoDouble(types.AccountBalance)
	return 7
}

func (self *expert) OnDeinit(reason Int) {
	self.deinit = reason
}

func (self *expert) OnTick() {
	if self.ticks++; self.api.PositionsTotal() != 0 {
		return
	}
	request := marketRequest(0.1)
	var result MqlTradeResult
	self.api.OrderSend(&request, &result)
	self.retcode, self.comment = result.Retcode, strings.Clone(result.Comment)
}

func (self *expert) OnTrade() {
	self.trades++
}

func (self *expert) OnTradeTransaction(trans *MqlTradeTransaction, request *MqlTradeRequest,
	result *MqlTradeResult) {
	self.types = append(self.types, trans.Type)
	self.symbols = append(self.symbols, strings.Clone(trans.Symbol))
}

func (self *expert) OnTester() Double {
	return self.api.AccountInfoDouble(types.AccountEquity)
}
