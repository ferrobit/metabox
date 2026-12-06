package mt5_test

import (
	"fmt"
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/market/providers/mt5"
	"orion.io/tools/metabox/pkg/market/providers/mt5/direct"
	"orion.io/tools/metabox/pkg/market/providers/mt5/proxy"
	"orion.io/tools/metabox/pkg/market/providers/mt5/remote"
	"orion.io/tools/metabox/pkg/market/providers/mt5/terminal"
	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
	"orion.io/tools/metabox/pkg/market/providers/mt5/virtual"
)

type recorder struct {
	mt5.HandlerStub
	api      mt5.API
	lock     sync.Mutex
	journal  strings.Builder
	ticks    int
	position types.Ulong
	order    types.Ulong
	open     types.Double
	past     []types.MqlTick
}

type loopbackLink struct {
	proxy  *proxy.Proxy
	buffer []byte
}

const (
	ChainSymbol = "EURUSD"
	ChainStart  = 1767225600
	ChainTicks  = 300
	ChainPast   = 1000
	ChainMagic  = 42
)

var (
	_ mt5.Handler     = &recorder{}
	_ proxy.Transport = &loopbackLink{}
)

var (
	accountIntegers = []types.EnumAccountInfoInteger{types.AccountLogin,
		types.AccountCurrencyDigits, types.AccountTradeAllowed, types.AccountTradeExpert,
		types.AccountLimitOrders, types.AccountFifoClose, types.AccountLeverage,
		types.AccountMarginSoMode, types.AccountTradeMode, types.AccountMarginMode}
	accountDoubles = []types.EnumAccountInfoDouble{types.AccountMargin,
		types.AccountMarginFree, types.AccountMarginLevel, types.AccountMarginSoCall,
		types.AccountMarginSoSo, types.AccountMarginInitial, types.AccountMarginMaintenance,
		types.AccountBalance, types.AccountProfit, types.AccountEquity, types.AccountCredit,
		types.AccountAssets, types.AccountLiabilities, types.AccountCommissionBlocked}
	accountStrings = []types.EnumAccountInfoString{types.AccountName, types.AccountServer,
		types.AccountCompany, types.AccountCurrency}
	orderIntegers = []types.EnumOrderPropertyInteger{types.OrderTicket, types.OrderTimeSetup,
		types.OrderType, types.OrderState, types.OrderTimeExpiration, types.OrderTimeDone,
		types.OrderTimeSetupMsc, types.OrderTimeDoneMsc, types.OrderTypeFilling,
		types.OrderTypeTime, types.OrderMagic, types.OrderReason, types.OrderPositionId,
		types.OrderPositionById}
	orderDoubles = []types.EnumOrderPropertyDouble{types.OrderVolumeInitial,
		types.OrderVolumeCurrent, types.OrderPriceOpen, types.OrderSl, types.OrderTp,
		types.OrderPriceCurrent, types.OrderPriceStoplimit}
	orderStrings = []types.EnumOrderPropertyString{types.OrderSymbol, types.OrderComment,
		types.OrderExternalId}
	positionIntegers = []types.EnumPositionPropertyInteger{types.PositionTicket,
		types.PositionTime, types.PositionTimeMsc, types.PositionTimeUpdate,
		types.PositionTimeUpdateMsc, types.PositionType, types.PositionMagic,
		types.PositionIdentifier, types.PositionReason}
	positionDoubles = []types.EnumPositionPropertyDouble{types.PositionVolume,
		types.PositionPriceOpen, types.PositionSl, types.PositionTp, types.PositionPriceCurrent,
		types.PositionSwap, types.PositionProfit}
	positionStrings = []types.EnumPositionPropertyString{types.PositionSymbol,
		types.PositionComment, types.PositionExternalId}
	dealIntegers = []types.EnumDealPropertyInteger{types.DealTicket, types.DealOrder,
		types.DealTime, types.DealTimeMsc, types.DealType, types.DealEntry, types.DealMagic,
		types.DealReason, types.DealPositionId}
	dealDoubles = []types.EnumDealPropertyDouble{types.DealVolume, types.DealPrice,
		types.DealCommission, types.DealSwap, types.DealProfit, types.DealFee, types.DealSl,
		types.DealTp}
	dealStrings = []types.EnumDealPropertyString{types.DealSymbol, types.DealComment,
		types.DealExternalId}
)

func makeChainVirtual(t *testing.T) *virtual.Virtual {
	result, err := virtual.New(virtual.Config{Balance: 10000, Leverage: 100,
		MarginMode: types.AccountMarginModeRetailHedging})
	require.NoError(t, err)
	require.NoError(t, result.AddSymbol(virtual.DefaultSymbol(ChainSymbol)))
	require.NoError(t, result.Tick(ChainSymbol, &types.MqlTick{Time: ChainStart, Bid: 1.1,
		Ask: 1.1001}))
	return result
}

func runChain(t *testing.T, target *virtual.Virtual, driver mt5.Handler,
	recorder *recorder) string {
	target.SetHandler(driver)
	tape := virtual.NewTape()
	target.SetHistory(tape)
	for index := range ChainPast {
		moment := types.Long(ChainStart-ChainPast+index) * 1000
		require.NoError(t, tape.Add(ChainSymbol, &types.MqlTick{
			Time: types.Datetime(moment / 1000), Bid: 1.1 + types.Double(index%7)*0.0001,
			Ask: 1.1002, TimeMsc: moment, Flags: types.Uint(types.TickFlagBid)}))
	}
	recorder.note("return OnInit %v", driver.OnInit())
	driver.OnStart()
	state, bid := uint64(1), types.Double(1.1)
	for index := range ChainTicks {
		state = state*6364136223846793005 + 1442695040888963407
		bid += types.Double(int(state>>60)-8) * 0.0001
		played := types.MqlTick{Time: types.Datetime(ChainStart + 60*(index+1)), Bid: bid,
			Ask: bid + 0.0001, TimeMsc: types.Long(ChainStart+60*(index+1)) * 1000}
		require.NoError(t, target.Tick(ChainSymbol, &played))
		require.NoError(t, tape.Add(ChainSymbol, &played))
		driver.OnTick()
		target.Dispatch()
	}
	driver.OnTimer()
	driver.OnChartEvent(1001, -5, 2.5, "chart")
	driver.OnChartEvent(0, 0, 0, "")
	driver.OnBookEvent(ChainSymbol)
	driver.OnBookEvent(strings.Repeat("S", 1000))
	recorder.note("return OnTesterInit %v", driver.OnTesterInit())
	driver.OnTesterPass()
	recorder.note("return OnTester %v", driver.OnTester())
	driver.OnTesterDeinit()
	driver.OnDeinit(4)
	recorder.lock.Lock()
	defer recorder.lock.Unlock()
	return recorder.journal.String()
}

func runReference(t *testing.T) string {
	target := makeChainVirtual(t)
	recorder := &recorder{api: target}
	return runChain(t, target, recorder, recorder)
}

func checkChain(t *testing.T, journal string, emulator *terminal.Terminal, api *proxy.Proxy) {
	require.NoError(t, emulator.Err())
	require.NoError(t, api.Err())
	require.Equal(t, types.Int(0), emulator.Status())
	require.Greater(t, emulator.Events(), uint64(ChainTicks+12))
	reference := runReference(t)
	if journal != reference {
		referenceLines, journalLines := strings.Split(reference, "\n"),
			strings.Split(journal, "\n")
		for index := range min(len(referenceLines), len(journalLines)) {
			require.Equal(t, referenceLines[index], journalLines[index], "journal line %v", index)
		}
		require.Equal(t, len(referenceLines), len(journalLines))
	}
}

func TestChain_Direct(t *testing.T) {
	target := makeChainVirtual(t)
	entry, err := direct.New(proxy.DefaultConfig())
	require.NoError(t, err)
	defer entry.Free()
	recorder := &recorder{api: entry.Proxy()}
	entry.Proxy().SetHandler(recorder)
	link, err := terminal.NewDirectLink(entry)
	require.NoError(t, err)
	emulator, err := terminal.New(target, link, proxy.DefaultConfig())
	require.NoError(t, err)
	journal := runChain(t, target, emulator, recorder)
	require.False(t, entry.Running())
	checkChain(t, journal, emulator, entry.Proxy())
}

func TestChain_Loopback(t *testing.T) {
	target := makeChainVirtual(t)
	emulator, err := terminal.New(target, nil, proxy.DefaultConfig())
	require.NoError(t, err)
	api, err := proxy.New(proxy.DefaultConfig(), emulator)
	require.NoError(t, err)
	recorder := &recorder{api: api}
	api.SetHandler(recorder)
	emulator.SetLink(&loopbackLink{proxy: api})
	journal := runChain(t, target, emulator, recorder)
	checkChain(t, journal, emulator, api)
}

func TestChain_Reference(t *testing.T) {
	journal := runReference(t)
	require.Equal(t, journal, runReference(t))
	for _, text := range []string{"return OnInit 7", "OnTradeTransaction", "OnTrade\n",
		"CopyTicks 5000: 1000 1000 ", "CopyTicks 300: 300 300 ", "CopyTicksRange 50: 10 10 status=0",
		"CopyTicks GBPUSD: -1 0 status=4301",
		"OnChartEvent 1001 -5 2.5 \"chart\"", "OnDeinit 4", "SetUserError 9 status=65545",
		fmt.Sprintf("Retcode:%v", types.TradeRetcodeDone)} {
		require.Contains(t, journal, text)
	}
	require.Greater(t, strings.Count(journal, "\n"), 10000)
}

func TestChain_Remote(t *testing.T) {
	target := makeChainVirtual(t)
	link, err := terminal.DialRemote("127.0.0.1:0", "127.0.0.1:1", 5*time.Second)
	require.NoError(t, err)
	defer func() { require.NoError(t, link.Close()) }()
	config := remote.DefaultConfig()
	config.Listen, config.Terminal = "127.0.0.1:0", link.Address().String()
	server, err := remote.Listen(config)
	require.NoError(t, err)
	link.SetServer(server.Address())
	recorder := &recorder{api: server.Proxy()}
	server.Proxy().SetHandler(recorder)
	served := make(chan error, 1)
	go func() {
		served <- server.Serve()
	}()
	emulator, err := terminal.New(target, link, config.Proxy)
	require.NoError(t, err)
	journal := runChain(t, target, emulator, recorder)
	require.NoError(t, server.Close())
	require.NoError(t, <-served)
	checkChain(t, journal, emulator, server.Proxy())
}

func TestChain_RemoteLearn(t *testing.T) {
	for _, address := range []string{"", "127.0.0.1"} {
		target := makeChainVirtual(t)
		link, err := terminal.DialRemote("127.0.0.1:0", "127.0.0.1:1", 5*time.Second)
		require.NoError(t, err)
		config := remote.DefaultConfig()
		config.Listen, config.Terminal = "127.0.0.1:0", address
		server, err := remote.Listen(config)
		require.NoError(t, err)
		require.False(t, server.Terminal().IsValid())
		link.SetServer(server.Address())
		recorder := &recorder{api: server.Proxy()}
		server.Proxy().SetHandler(recorder)
		served := make(chan error, 1)
		go func() {
			served <- server.Serve()
		}()
		emulator, err := terminal.New(target, link, config.Proxy)
		require.NoError(t, err)
		journal := runChain(t, target, emulator, recorder)
		require.NoError(t, server.Close())
		require.NoError(t, <-served)
		require.Equal(t, link.Address(), server.Terminal())
		require.NoError(t, link.Close())
		checkChain(t, journal, emulator, server.Proxy())
	}
	{
		link, err := terminal.DialRemote("127.0.0.1:0", "127.0.0.1:1", 200*time.Millisecond)
		require.NoError(t, err)
		defer func() { require.NoError(t, link.Close()) }()
		config := remote.DefaultConfig()
		config.Listen, config.Terminal = "127.0.0.1:0", "10.1.2.3"
		server, err := remote.Listen(config)
		require.NoError(t, err)
		link.SetServer(server.Address())
		server.Proxy().SetHandler(mt5.HandlerStub{})
		served := make(chan error, 1)
		go func() {
			served <- server.Serve()
		}()
		_, err = link.Exchange([]byte("event"))
		require.ErrorContains(t, err, "failed to receive packet")
		require.NoError(t, server.Close())
		require.NoError(t, <-served)
		config.Terminal = "10.1.2.3:x"
		_, err = remote.Listen(config)
		require.ErrorContains(t, err, "failed to parse terminal address")
	}
}

func TestChain_RemotePing(t *testing.T) {
	link, err := terminal.DialRemote("127.0.0.1:0", "127.0.0.1:1", 300*time.Millisecond)
	require.NoError(t, err)
	defer func() { require.NoError(t, link.Close()) }()
	config := remote.DefaultConfig()
	config.Listen, config.Terminal, config.Ping = "127.0.0.1:0", link.Address().String(),
		20*time.Millisecond
	server, err := remote.Listen(config)
	require.NoError(t, err)
	link.SetServer(server.Address())
	server.Proxy().SetHandler(&recorder{api: server.Proxy()})
	served := make(chan error, 1)
	go func() {
		served <- server.Serve()
	}()
	require.Eventually(t, func() bool {
		return server.Health().Sent > 2
	}, 5*time.Second, 5*time.Millisecond)
	link.SetBusy(1500 * time.Millisecond)
	require.Eventually(t, func() bool {
		return link.Poll() == nil && server.Health().Answered != 0
	}, 5*time.Second, 5*time.Millisecond)
	health := server.Health()
	require.Greater(t, health.Lost, uint64(0))
	require.False(t, health.Answer.IsZero())
	require.Equal(t, 1500*time.Millisecond, health.Busy)
	link.SetBusy(0)
	emulator, err := terminal.New(makeChainVirtual(t), link, config.Proxy)
	require.NoError(t, err)
	answered := server.Health().Answered
	for range 5 {
		time.Sleep(25 * time.Millisecond)
		emulator.OnTimer()
		require.NoError(t, emulator.Err())
	}
	health = server.Health()
	require.Greater(t, health.Answered, answered)
	require.Greater(t, health.RoundTrip, time.Duration(0))
	require.Less(t, health.RoundTrip, time.Second)
	require.Empty(t, health.Problem)
	packet := proxy.MakePing(make([]byte, proxy.PingSize), proxy.KindEvent, 1)
	copy(packet, "badhash!")
	_, err = link.Exchange(packet)
	require.ErrorContains(t, err, "failed to receive packet")
	require.Contains(t, server.Health().Problem, "unexpected protocol hash")
	emulator.OnTimer()
	require.NoError(t, emulator.Err())
	require.Empty(t, server.Health().Problem)
	require.NoError(t, server.Close())
	require.NoError(t, <-served)
	kind, sequence, ok := proxy.ReadPing(proxy.MakePing(make([]byte, proxy.PingSize),
		proxy.KindPong, 7))
	require.True(t, ok)
	require.Equal(t, proxy.KindPong, kind)
	require.Equal(t, uint32(7), sequence)
	pong := proxy.MakePing(make([]byte, proxy.PingSize), proxy.KindPong, 8)
	require.Equal(t, time.Duration(0), proxy.ReadBusy(pong))
	proxy.SetBusy(pong, 2345*time.Millisecond)
	require.Equal(t, 2345*time.Millisecond, proxy.ReadBusy(pong))
	proxy.SetBusy(pong, -time.Second)
	require.Equal(t, time.Duration(0), proxy.ReadBusy(pong))
	proxy.SetBusy(pong, 1000*time.Hour)
	require.Equal(t, time.Duration(math.MaxInt32)*time.Millisecond, proxy.ReadBusy(pong))
	_, _, ok = proxy.ReadPing(packet)
	require.False(t, ok)
	_, _, ok = proxy.ReadPing(packet[:8])
	require.False(t, ok)
	config.Ping = -time.Second
	_, err = remote.Listen(config)
	require.ErrorContains(t, err, "invalid ping period")
}

func (self *loopbackLink) Exchange(packet []byte) ([]byte, error) {
	self.buffer = append(self.buffer[:0], packet...)
	return self.proxy.Handle(self.buffer)
}

func (self *recorder) note(format string, args ...any) {
	self.lock.Lock()
	defer self.lock.Unlock()
	fmt.Fprintf(&self.journal, format, args...)
	self.journal.WriteByte('\n')
}

func (self *recorder) record(format string, args ...any) {
	status := self.api.GetLastError()
	self.lock.Lock()
	defer self.lock.Unlock()
	fmt.Fprintf(&self.journal, format, args...)
	fmt.Fprintf(&self.journal, " status=%v\n", status)
	self.api.ResetLastError()
}

func (self *recorder) send(request types.MqlTradeRequest, async bool) types.MqlTradeResult {
	var result types.MqlTradeResult
	if async {
		sent := self.api.OrderSendAsync(&request, &result)
		self.record("OrderSendAsync %+v %v %+v", request, sent, result)
	} else {
		sent := self.api.OrderSend(&request, &result)
		self.record("OrderSend %+v %v %+v", request, sent, result)
	}
	return result
}

func (self *recorder) market(kind types.EnumOrderType, volume types.Double,
	position types.Ulong) types.MqlTradeResult {
	return self.send(types.MqlTradeRequest{Action: types.TradeActionDeal, Magic: ChainMagic,
		Symbol: ChainSymbol, Volume: volume, Type: kind, TypeFilling: types.OrderFillingFok,
		Comment: "chain", Position: position}, false)
}

func (self *recorder) closeAll() {
	for range self.api.PositionsTotal() {
		ticket := self.api.PositionGetTicket(0)
		self.record("PositionGetTicket 0 %v", ticket)
		if !self.api.PositionSelectByTicket(ticket) {
			self.record("PositionSelectByTicket %v false", ticket)
			continue
		}
		kind := types.OrderTypeBuy
		if self.api.PositionGetInteger(types.PositionType) == types.Long(types.PositionTypeBuy) {
			kind = types.OrderTypeSell
		}
		self.market(kind, self.api.PositionGetDouble(types.PositionVolume), ticket)
	}
}

func (self *recorder) protect(ticket types.Ulong, distance types.Double) {
	if !self.api.PositionSelectByTicket(ticket) {
		self.record("PositionSelectByTicket %v false", ticket)
		return
	}
	open, sign := self.api.PositionGetDouble(types.PositionPriceOpen), types.Double(1)
	if self.api.PositionGetInteger(types.PositionType) == types.Long(types.PositionTypeSell) {
		sign = -1
	}
	self.send(types.MqlTradeRequest{Action: types.TradeActionSltp, Symbol: ChainSymbol,
		Position: ticket, Sl: open - sign*distance, Tp: open + sign*distance}, false)
}

func (self *recorder) dumpAccount() {
	for _, property := range accountIntegers {
		self.record("AccountInfoInteger %v %v", property, self.api.AccountInfoInteger(property))
	}
	for _, property := range accountDoubles {
		self.record("AccountInfoDouble %v %v", property, self.api.AccountInfoDouble(property))
	}
	for _, property := range accountStrings {
		self.record("AccountInfoString %v %q", property, self.api.AccountInfoString(property))
	}
}

func (self *recorder) dumpOrders() {
	var integer types.Long
	var real types.Double
	var text string
	total := self.api.OrdersTotal()
	self.record("OrdersTotal %v", total)
	for index := range total {
		ticket := self.api.OrderGetTicket(index)
		self.record("OrderGetTicket %v %v", index, ticket)
		self.record("OrderSelect %v %v", ticket, self.api.OrderSelect(ticket))
		for _, property := range orderIntegers {
			self.record("OrderGetInteger %v %v", property, self.api.OrderGetInteger(property))
			ok := self.api.OrderGetIntegerValue(property, &integer)
			self.record("OrderGetIntegerValue %v %v %v", property, ok, integer)
		}
		for _, property := range orderDoubles {
			self.record("OrderGetDouble %v %v", property, self.api.OrderGetDouble(property))
			ok := self.api.OrderGetDoubleValue(property, &real)
			self.record("OrderGetDoubleValue %v %v %v", property, ok, real)
		}
		for _, property := range orderStrings {
			self.record("OrderGetString %v %q", property, self.api.OrderGetString(property))
			ok := self.api.OrderGetStringValue(property, &text)
			self.record("OrderGetStringValue %v %v %q", property, ok, text)
		}
	}
}

func (self *recorder) dumpPositions() {
	var integer types.Long
	var real types.Double
	var text string
	total := self.api.PositionsTotal()
	self.record("PositionsTotal %v", total)
	for index := range total {
		symbol, ticket := self.api.PositionGetSymbol(index), self.api.PositionGetTicket(index)
		self.record("PositionGetSymbol %v %q ticket %v", index, symbol, ticket)
		self.record("PositionSelect %q %v", symbol, self.api.PositionSelect(symbol))
		self.record("PositionSelectByTicket %v %v", ticket, self.api.PositionSelectByTicket(ticket))
		for _, property := range positionIntegers {
			self.record("PositionGetInteger %v %v", property, self.api.PositionGetInteger(property))
			ok := self.api.PositionGetIntegerValue(property, &integer)
			self.record("PositionGetIntegerValue %v %v %v", property, ok, integer)
		}
		for _, property := range positionDoubles {
			self.record("PositionGetDouble %v %v", property, self.api.PositionGetDouble(property))
			ok := self.api.PositionGetDoubleValue(property, &real)
			self.record("PositionGetDoubleValue %v %v %v", property, ok, real)
		}
		for _, property := range positionStrings {
			self.record("PositionGetString %v %q", property, self.api.PositionGetString(property))
			ok := self.api.PositionGetStringValue(property, &text)
			self.record("PositionGetStringValue %v %v %q", property, ok, text)
		}
		identifier := types.Ulong(self.api.PositionGetInteger(types.PositionIdentifier))
		self.record("HistorySelectByPosition %v %v", identifier,
			self.api.HistorySelectByPosition(identifier))
		self.record("HistoryDealsTotal %v", self.api.HistoryDealsTotal())
	}
}

func (self *recorder) dumpHistory() {
	self.record("HistorySelect %v", self.api.HistorySelect(0, ChainStart+60*(ChainTicks+1)))
	orders, deals := self.api.HistoryOrdersTotal(), self.api.HistoryDealsTotal()
	self.record("HistoryOrdersTotal %v HistoryDealsTotal %v", orders, deals)
	var tickets []types.Ulong
	for index := range orders {
		tickets = append(tickets, self.api.HistoryOrderGetTicket(index))
		self.record("HistoryOrderGetTicket %v %v", index, tickets[index])
	}
	for index := range deals {
		tickets = append(tickets, self.api.HistoryDealGetTicket(index))
		self.record("HistoryDealGetTicket %v %v", index, tickets[int(orders)+int(index)])
	}
	for index, ticket := range tickets {
		if index < int(orders) {
			self.dumpHistoryOrder(ticket)
		} else {
			self.dumpHistoryDeal(ticket)
		}
	}
}

func (self *recorder) dumpHistoryOrder(ticket types.Ulong) {
	var integer types.Long
	var real types.Double
	var text string
	self.record("HistoryOrderSelect %v %v", ticket, self.api.HistoryOrderSelect(ticket))
	for _, property := range orderIntegers {
		self.record("HistoryOrderGetInteger %v %v", property,
			self.api.HistoryOrderGetInteger(ticket, property))
		ok := self.api.HistoryOrderGetIntegerValue(ticket, property, &integer)
		self.record("HistoryOrderGetIntegerValue %v %v %v", property, ok, integer)
	}
	for _, property := range orderDoubles {
		self.record("HistoryOrderGetDouble %v %v", property,
			self.api.HistoryOrderGetDouble(ticket, property))
		ok := self.api.HistoryOrderGetDoubleValue(ticket, property, &real)
		self.record("HistoryOrderGetDoubleValue %v %v %v", property, ok, real)
	}
	for _, property := range orderStrings {
		self.record("HistoryOrderGetString %v %q", property,
			self.api.HistoryOrderGetString(ticket, property))
		ok := self.api.HistoryOrderGetStringValue(ticket, property, &text)
		self.record("HistoryOrderGetStringValue %v %v %q", property, ok, text)
	}
}

func (self *recorder) dumpHistoryDeal(ticket types.Ulong) {
	var integer types.Long
	var real types.Double
	var text string
	self.record("HistoryDealSelect %v %v", ticket, self.api.HistoryDealSelect(ticket))
	for _, property := range dealIntegers {
		self.record("HistoryDealGetInteger %v %v", property,
			self.api.HistoryDealGetInteger(ticket, property))
		ok := self.api.HistoryDealGetIntegerValue(ticket, property, &integer)
		self.record("HistoryDealGetIntegerValue %v %v %v", property, ok, integer)
	}
	for _, property := range dealDoubles {
		self.record("HistoryDealGetDouble %v %v", property,
			self.api.HistoryDealGetDouble(ticket, property))
		ok := self.api.HistoryDealGetDoubleValue(ticket, property, &real)
		self.record("HistoryDealGetDoubleValue %v %v %v", property, ok, real)
	}
	for _, property := range dealStrings {
		self.record("HistoryDealGetString %v %q", property,
			self.api.HistoryDealGetString(ticket, property))
		ok := self.api.HistoryDealGetStringValue(ticket, property, &text)
		self.record("HistoryDealGetStringValue %v %v %q", property, ok, text)
	}
}

func (self *recorder) dump() {
	self.dumpAccount()
	self.dumpOrders()
	self.dumpPositions()
	self.dumpHistory()
}

func (self *recorder) script() {
	switch self.ticks {
	case 1:
		var margin, profit types.Double
		ok := self.api.OrderCalcMargin(types.OrderTypeBuy, ChainSymbol, 0.1, 1.1001, &margin)
		self.record("OrderCalcMargin %v %v", ok, margin)
		ok = self.api.OrderCalcProfit(types.OrderTypeSell, ChainSymbol, 0.1, 1.1, 1.09, &profit)
		self.record("OrderCalcProfit %v %v", ok, profit)
		request := types.MqlTradeRequest{Action: types.TradeActionDeal, Symbol: ChainSymbol,
			Volume: 0.1, Type: types.OrderTypeBuy, TypeFilling: types.OrderFillingFok}
		var check types.MqlTradeCheckResult
		ok = self.api.OrderCheck(&request, &check)
		self.record("OrderCheck %v %+v", ok, check)
		self.market(types.OrderTypeBuy, 0.1, 0)
		self.position = self.api.PositionGetTicket(0)
		self.api.PositionSelectByTicket(self.position)
		self.open = self.api.PositionGetDouble(types.PositionPriceOpen)
	case 2:
		self.send(types.MqlTradeRequest{Action: types.TradeActionPending, Magic: ChainMagic,
			Symbol: ChainSymbol, Volume: 0.1, Price: self.open - 0.005,
			Type: types.OrderTypeBuyLimit, TypeFilling: types.OrderFillingReturn,
			Comment: "pending"}, true)
		self.order = self.api.OrderGetTicket(0)
		self.market(types.OrderTypeBuy, 0, 0)
	case 3:
		self.protect(self.position, 0.004)
	case 4:
		self.send(types.MqlTradeRequest{Action: types.TradeActionModify, Order: self.order,
			Symbol: ChainSymbol, Price: self.open - 0.006, TypeTime: types.OrderTimeGtc}, false)
	case 5:
		self.send(types.MqlTradeRequest{Action: types.TradeActionRemove, Order: self.order},
			false)
	case 6:
		self.market(types.OrderTypeSell, 0.1, 0)
		for index := range self.api.PositionsTotal() {
			if ticket := self.api.PositionGetTicket(index); ticket != self.position {
				self.send(types.MqlTradeRequest{Action: types.TradeActionCloseBy,
					Symbol: ChainSymbol, Position: self.position, PositionBy: ticket}, false)
				break
			}
		}
	case 7:
		self.record("OrderSelect 999999 %v", self.api.OrderSelect(999999))
		self.api.SetUserError(9)
		self.record("SetUserError 9")
		self.api.ResetLastError()
		self.record("ResetLastError")
	case 8:
		self.closeAll()
	}
}

func (self *recorder) trade() {
	switch {
	case self.ticks%11 == 0:
		self.closeAll()
	case self.ticks%7 == 0:
		kind := types.OrderTypeBuy
		if self.ticks%14 == 0 {
			kind = types.OrderTypeSell
		}
		if result := self.market(kind, 0.05, 0); result.Retcode ==
			types.Uint(types.TradeRetcodeDone) {
			self.protect(self.api.PositionGetTicket(self.api.PositionsTotal()-1), 0.003)
		}
	}
	for _, property := range []types.EnumAccountInfoDouble{types.AccountBalance,
		types.AccountEquity, types.AccountMargin} {
		self.record("AccountInfoDouble %v %v", property, self.api.AccountInfoDouble(property))
	}
	if self.ticks%50 == 0 {
		self.dump()
		self.dumpTicks(types.Uint(self.ticks))
	}
}

func (self *recorder) dumpTicks(count types.Uint) {
	copied := self.api.CopyTicks(ChainSymbol, &self.past, types.Uint(types.CopyTicksAll), 0, count)
	sum := types.Double(0)
	for index := range self.past {
		sum += self.past[index].Bid + types.Double(self.past[index].TimeMsc%1000003)
	}
	self.record("CopyTicks %v: %v %v %v", count, copied, len(self.past), sum)
	if len(self.past) != 0 {
		self.note("CopyTicks first %+v last %+v", self.past[0], self.past[len(self.past)-1])
	}
	from := types.Ulong(ChainStart-10) * 1000
	copied = self.api.CopyTicksRange(ChainSymbol, &self.past, types.Uint(types.CopyTicksInfo), from,
		from+types.Ulong(count)*1000)
	self.record("CopyTicksRange %v: %v %v", count, copied, len(self.past))
	copied = self.api.CopyTicks("GBPUSD", &self.past, types.Uint(types.CopyTicksAll), from, count)
	self.record("CopyTicks GBPUSD: %v %v", copied, len(self.past))
}

func (self *recorder) OnInit() types.Int {
	self.note("OnInit")
	self.dumpAccount()
	self.dumpTicks(5000)
	return 7
}

func (self *recorder) OnDeinit(reason types.Int) {
	self.note("OnDeinit %v", reason)
	self.dump()
}

func (self *recorder) OnStart() {
	self.note("OnStart")
}

func (self *recorder) OnTick() {
	self.ticks++
	self.note("OnTick %v", self.ticks)
	if self.ticks <= 8 {
		self.script()
		self.dump()
	} else {
		self.trade()
	}
}

func (self *recorder) OnTimer() {
	self.note("OnTimer")
	self.record("PositionsTotal %v", self.api.PositionsTotal())
}

func (self *recorder) OnChartEvent(event types.Int, lparam types.Long, dparam types.Double,
	sparam string) {
	self.note("OnChartEvent %v %v %v %q", event, lparam, dparam, sparam)
}

func (self *recorder) OnBookEvent(symbol string) {
	self.note("OnBookEvent %q", symbol)
}

func (self *recorder) OnTrade() {
	self.note("OnTrade")
}

func (self *recorder) OnTradeTransaction(trans *types.MqlTradeTransaction,
	request *types.MqlTradeRequest, result *types.MqlTradeResult) {
	self.note("OnTradeTransaction %+v %+v %+v", *trans, *request, *result)
}

func (self *recorder) OnTester() types.Double {
	self.note("OnTester")
	return self.api.AccountInfoDouble(types.AccountEquity)
}

func (self *recorder) OnTesterInit() types.Int {
	self.note("OnTesterInit")
	return 3
}

func (self *recorder) OnTesterPass() {
	self.note("OnTesterPass")
}

func (self *recorder) OnTesterDeinit() {
	self.note("OnTesterDeinit")
}
