package virtual

import (
	"errors"
	"math"
	"testing"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/market/providers/mt5"
	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
)

type recorder struct {
	mt5.HandlerStub
	types  []EnumTradeTransactionType
	trades int
}

type failingHistory struct{}

const (
	StartTime  = 1767225600
	TestSymbol = "EURUSD"
)

func makeVirtual(t *testing.T, mode types.EnumAccountMarginMode) *Virtual {
	result, err := New(Config{Balance: 10000, MarginMode: mode, Leverage: 100})
	require.NoError(t, err)
	require.NoError(t, result.AddSymbol(DefaultSymbol(TestSymbol)))
	tick(t, result, StartTime, 1.10000, 1.10010)
	return result
}

func tick(t *testing.T, virtual *Virtual, time Datetime, bid, ask Double) {
	require.NoError(t, virtual.Tick(TestSymbol, &MqlTick{Time: time, Bid: bid, Ask: ask}))
}

func send(t *testing.T, virtual *Virtual, request MqlTradeRequest) MqlTradeResult {
	var result MqlTradeResult
	if request.Symbol == "" {
		request.Symbol = TestSymbol
	}
	virtual.OrderSend(&request, &result)
	return result
}

func marketRequest(buy bool, volume Double) MqlTradeRequest {
	return MqlTradeRequest{Action: types.TradeActionDeal, Type: orderType(buy), Volume: volume,
		TypeFilling: types.OrderFillingFok}
}

func pending(kind EnumOrderType, volume, price Double) MqlTradeRequest {
	return MqlTradeRequest{Action: types.TradeActionPending, Type: kind, Volume: volume,
		Price: price, TypeFilling: types.OrderFillingReturn}
}

func requireRetcode(t *testing.T, expected EnumTradeRetcodes, result MqlTradeResult) {
	require.Equal(t, Uint(expected), result.Retcode, result.Comment)
}

func TestAccountInfo_Values(t *testing.T) {
	virtual := makeVirtual(t, types.AccountMarginModeRetailNetting)
	require.Equal(t, Double(10000), virtual.AccountInfoDouble(types.AccountBalance))
	require.Equal(t, Double(10000), virtual.AccountInfoDouble(types.AccountEquity))
	require.Equal(t, Double(10000), virtual.AccountInfoDouble(types.AccountMarginFree))
	require.Equal(t, Long(100), virtual.AccountInfoInteger(types.AccountLeverage))
	require.Equal(t, "USD", virtual.AccountInfoString(types.AccountCurrency))
	requireRetcode(t, types.TradeRetcodeDone, send(t, virtual, marketRequest(true, 1)))
	require.InDelta(t, 1100, float64(virtual.AccountInfoDouble(types.AccountMargin)), 1e-6)
	require.InDelta(t, -10, float64(virtual.AccountInfoDouble(types.AccountProfit)), 1e-6)
	require.InDelta(t, 8890, float64(virtual.AccountInfoDouble(types.AccountMarginFree)), 1e-6)
	require.InDelta(t, 9990.0/1100*100,
		float64(virtual.AccountInfoDouble(types.AccountMarginLevel)), 1e-6)
}

func TestCopyTicks_History(t *testing.T) {
	virtual := makeVirtual(t, types.AccountMarginModeRetailHedging)
	var ticks []MqlTick
	{
		require.Equal(t, Int(-1), virtual.CopyTicks(TestSymbol, &ticks, 3, 0, 10))
		require.Equal(t, Int(types.ErrHistoryNotFound), virtual.GetLastError())
		require.Equal(t, Int(-1), virtual.CopyTicksRange(TestSymbol, &ticks, 3, 0, 0))
		require.Equal(t, Int(types.ErrHistoryNotFound), virtual.GetLastError())
	}
	tape := NewTape()
	virtual.SetHistory(tape)
	for index := range 3000 {
		moment := Long(StartTime*1000 + 500*index)
		require.NoError(t, tape.Add(TestSymbol, &MqlTick{Time: Datetime(moment / 1000),
			Bid: 1.1 + Double(index)*0.00001, Ask: 1.1001 + Double(index)*0.00001, TimeMsc: moment,
			Flags: Uint(types.TickFlagBid | types.TickFlagAsk)}))
	}
	require.Error(t, tape.Add(TestSymbol, &MqlTick{TimeMsc: 1}))
	require.Error(t, tape.Add(TestSymbol, nil))
	first, last := Ulong(StartTime*1000), Ulong(StartTime*1000+500*2999)
	{
		require.Equal(t, Int(DefaultTicks), virtual.CopyTicks(TestSymbol, &ticks, 3, 0, 0))
		require.Len(t, ticks, DefaultTicks)
		require.Equal(t, Long(last), ticks[DefaultTicks-1].TimeMsc)
		require.Equal(t, Long(last)-500*(DefaultTicks-1), ticks[0].TimeMsc)
		require.Equal(t, Int(5), virtual.CopyTicks(TestSymbol, &ticks, 1, 0, 5))
		require.Equal(t, Long(last)-2000, ticks[0].TimeMsc)
		require.Equal(t, Int(3000), virtual.CopyTicks(TestSymbol, &ticks, 3, 0, 1<<30))
		require.Equal(t, Long(first), ticks[0].TimeMsc)
	}
	{
		require.Equal(t, Int(4), virtual.CopyTicks(TestSymbol, &ticks, 3, first+1000, 4))
		require.Equal(t, Long(first)+1000, ticks[0].TimeMsc)
		require.Equal(t, Long(first)+2500, ticks[3].TimeMsc)
		require.Equal(t, Int(2), virtual.CopyTicks(TestSymbol, &ticks, 3, last-500, 100))
		require.Equal(t, Int(0), virtual.CopyTicks(TestSymbol, &ticks, 3, last+1, 100))
		require.Empty(t, ticks)
		require.Equal(t, Int(0), virtual.CopyTicks(TestSymbol, &ticks, 3, 1<<63+5, 100))
	}
	{
		require.Equal(t, Int(3), virtual.CopyTicksRange(TestSymbol, &ticks, 3, first+1,
			first+1500))
		require.Equal(t, Long(first)+500, ticks[0].TimeMsc)
		require.Equal(t, Long(first)+1500, ticks[2].TimeMsc)
		require.Equal(t, Int(3000), virtual.CopyTicksRange(TestSymbol, &ticks, 3, 0, 0))
		require.Equal(t, Int(1), virtual.CopyTicksRange(TestSymbol, &ticks, 3, last, 1<<63+5))
		require.Equal(t, Int(-1), virtual.CopyTicksRange(TestSymbol, &ticks, 3, last, first))
		require.Equal(t, Int(types.ErrInvalidParameter), virtual.GetLastError())
		require.Empty(t, ticks)
	}
	{
		require.Equal(t, Int(0), virtual.CopyTicks(TestSymbol, &ticks, 2, 0, 10))
		require.Equal(t, Int(0), virtual.CopyTicksRange(TestSymbol, &ticks, 2, 0, 0))
		require.Equal(t, Int(-1), virtual.CopyTicks("GBPUSD", &ticks, 3, 0, 10))
		require.Equal(t, Int(types.ErrMarketUnknownSymbol), virtual.GetLastError())
		require.Equal(t, Int(-1), virtual.CopyTicks(TestSymbol, nil, 3, 0, 10))
		require.Equal(t, Int(types.ErrInvalidParameter), virtual.GetLastError())
		require.Equal(t, Int(-1), virtual.CopyTicksRange(TestSymbol, nil, 3, 0, 0))
	}
	{
		virtual.SetHistory(failingHistory{})
		require.Equal(t, Int(-1), virtual.CopyTicks(TestSymbol, &ticks, 3, 0, 10))
		require.Equal(t, Int(types.ErrHistoryLoadErrors), virtual.GetLastError())
		require.Equal(t, Int(-1), virtual.CopyTicksRange(TestSymbol, &ticks, 3, 0, 0))
		require.Equal(t, Int(types.ErrNotEnoughMemory), virtual.GetLastError())
		require.Empty(t, ticks)
	}
}

func TestDispatch_Transactions(t *testing.T) {
	virtual := makeVirtual(t, types.AccountMarginModeRetailNetting)
	handler := &recorder{}
	virtual.SetHandler(handler)
	requireRetcode(t, types.TradeRetcodeDone, send(t, virtual, marketRequest(true, 0.1)))
	virtual.Dispatch()
	require.Equal(t, []EnumTradeTransactionType{types.TradeTransactionOrderAdd,
		types.TradeTransactionDealAdd, types.TradeTransactionOrderDelete,
		types.TradeTransactionHistoryAdd, types.TradeTransactionRequest}, handler.types)
	require.Equal(t, 1, handler.trades)
	handler.types = nil
	request := MqlTradeRequest{Action: types.TradeActionSltp, Symbol: TestSymbol, Sl: 1.09}
	requireRetcode(t, types.TradeRetcodeDone, send(t, virtual, request))
	virtual.Dispatch()
	require.Equal(t, []EnumTradeTransactionType{types.TradeTransactionPosition,
		types.TradeTransactionRequest}, handler.types)
	require.Equal(t, 2, handler.trades)
}

func TestHistorySelect_Deals(t *testing.T) {
	virtual := makeVirtual(t, types.AccountMarginModeRetailNetting)
	opened := send(t, virtual, marketRequest(true, 0.1))
	tick(t, virtual, StartTime+60, 1.10100, 1.10110)
	closed := send(t, virtual, marketRequest(false, 0.1))
	require.True(t, virtual.HistorySelect(0, StartTime+60))
	require.Equal(t, Int(2), virtual.HistoryOrdersTotal())
	require.Equal(t, Int(3), virtual.HistoryDealsTotal())
	ticket := virtual.HistoryDealGetTicket(2)
	require.Equal(t, closed.Deal, ticket)
	require.Equal(t, Long(types.DealEntryOut),
		virtual.HistoryDealGetInteger(ticket, types.DealEntry))
	require.InDelta(t, 9, float64(virtual.HistoryDealGetDouble(ticket, types.DealProfit)), 1e-6)
	require.Equal(t, Long(opened.Order),
		virtual.HistoryDealGetInteger(ticket, types.DealPositionId))
	require.Equal(t, TestSymbol, virtual.HistoryDealGetString(ticket, types.DealSymbol))
	require.True(t, virtual.HistorySelectByPosition(opened.Order))
	require.Equal(t, Int(2), virtual.HistoryDealsTotal())
	require.True(t, virtual.HistoryOrderSelect(opened.Order))
	require.Equal(t, Long(types.OrderStateFilled),
		virtual.HistoryOrderGetInteger(opened.Order, types.OrderState))
	require.False(t, virtual.HistoryOrderSelect(12345))
	require.Equal(t, Int(types.ErrTradeOrderNotFound), virtual.GetLastError())
	require.True(t, virtual.HistorySelect(StartTime+1, StartTime+60))
	require.Equal(t, Int(1), virtual.HistoryDealsTotal())
	require.Equal(t, Long(0), virtual.HistoryDealGetInteger(opened.Deal, types.DealTicket))
	require.InDelta(t, 10009, float64(virtual.AccountInfoDouble(types.AccountBalance)), 1e-6)
}

func TestOrderCalc_MarginProfit(t *testing.T) {
	virtual := makeVirtual(t, types.AccountMarginModeRetailNetting)
	var margin, profit Double
	require.True(t, virtual.OrderCalcMargin(types.OrderTypeBuy, TestSymbol, 1, 1.1001, &margin))
	require.InDelta(t, 1100, float64(margin), 1e-6)
	require.True(t, virtual.OrderCalcProfit(types.OrderTypeSell, TestSymbol, 1, 1.1, 1.09,
		&profit))
	require.InDelta(t, 1000, float64(profit), 1e-6)
	require.False(t, virtual.OrderCalcProfit(types.OrderTypeBuyLimit, TestSymbol, 1, 1, 1,
		&profit))
	require.False(t, virtual.OrderCalcMargin(types.OrderTypeBuy, "XAUUSD", 1, 1, &margin))
	require.Equal(t, Int(types.ErrMarketUnknownSymbol), virtual.GetLastError())
}

func TestOrderCheck_Margin(t *testing.T) {
	virtual := makeVirtual(t, types.AccountMarginModeRetailNetting)
	request := marketRequest(true, 1)
	request.Symbol = TestSymbol
	var check MqlTradeCheckResult
	require.True(t, virtual.OrderCheck(&request, &check))
	require.Equal(t, Uint(0), check.Retcode)
	require.InDelta(t, 1100, float64(check.Margin), 1e-6)
	require.InDelta(t, 8900, float64(check.MarginFree), 1e-6)
	require.Equal(t, Int(0), virtual.PositionsTotal())
	request.Volume = 100
	require.False(t, virtual.OrderCheck(&request, &check))
	require.Equal(t, Uint(types.TradeRetcodeNoMoney), check.Retcode)
}

func TestOrderSend_Book(t *testing.T) {
	virtual := makeVirtual(t, types.AccountMarginModeRetailNetting)
	require.NoError(t, virtual.Book(TestSymbol, []MqlBookInfo{
		{Type: types.BookTypeSell, Price: 1.10030, VolumeReal: 0.5},
		{Type: types.BookTypeSell, Price: 1.10010, VolumeReal: 0.2},
		{Type: types.BookTypeBuy, Price: 1.10000, VolumeReal: 0.3}}))
	requireRetcode(t, types.TradeRetcodeReject, send(t, virtual, marketRequest(true, 1)))
	request := marketRequest(true, 1)
	request.TypeFilling = types.OrderFillingIoc
	result := send(t, virtual, request)
	requireRetcode(t, types.TradeRetcodeDonePartial, result)
	require.InDelta(t, 0.7, float64(result.Volume), 1e-9)
	require.InDelta(t, (0.2*1.10010+0.5*1.10030)/0.7, float64(result.Price), 1e-9)
	requireRetcode(t, types.TradeRetcodeReject, send(t, virtual, request))
	request = marketRequest(false, 0.2)
	request.Price, request.Deviation = 1.10010, 20
	requireRetcode(t, types.TradeRetcodeDone, send(t, virtual, request))
}

func TestOrderSend_CloseBy(t *testing.T) {
	virtual := makeVirtual(t, types.AccountMarginModeRetailHedging)
	buy := send(t, virtual, marketRequest(true, 0.3))
	tick(t, virtual, StartTime+60, 1.10200, 1.10210)
	sell := send(t, virtual, marketRequest(false, 0.1))
	request := MqlTradeRequest{Action: types.TradeActionCloseBy, Position: buy.Order,
		PositionBy: sell.Order}
	requireRetcode(t, types.TradeRetcodeDone, send(t, virtual, request))
	require.Equal(t, Int(1), virtual.PositionsTotal())
	require.True(t, virtual.PositionSelectByTicket(buy.Order))
	require.InDelta(t, 0.2, float64(virtual.PositionGetDouble(types.PositionVolume)), 1e-9)
	require.InDelta(t, 10000+0.1*100000*(1.10200-1.10010),
		float64(virtual.AccountInfoDouble(types.AccountBalance)), 1e-6)
	request.Position = buy.Order
	requireRetcode(t, types.TradeRetcodePositionClosed, send(t, virtual, request))
	netting := makeVirtual(t, types.AccountMarginModeRetailNetting)
	requireRetcode(t, types.TradeRetcodeInvalid, send(t, netting, request))
}

func TestOrderSend_Hedging(t *testing.T) {
	virtual := makeVirtual(t, types.AccountMarginModeRetailHedging)
	first := send(t, virtual, marketRequest(true, 0.1))
	second := send(t, virtual, marketRequest(true, 0.2))
	require.Equal(t, Int(2), virtual.PositionsTotal())
	request := marketRequest(false, 0.3)
	request.Position = first.Order
	requireRetcode(t, types.TradeRetcodeInvalidCloseVolume, send(t, virtual, request))
	request.Volume = 0.05
	requireRetcode(t, types.TradeRetcodeDone, send(t, virtual, request))
	require.True(t, virtual.PositionSelectByTicket(first.Order))
	require.InDelta(t, 0.05, float64(virtual.PositionGetDouble(types.PositionVolume)), 1e-9)
	request = marketRequest(true, 0.1)
	request.Position = second.Order
	requireRetcode(t, types.TradeRetcodeInvalid, send(t, virtual, request))
	request = marketRequest(false, 0.2)
	request.Position = second.Order
	requireRetcode(t, types.TradeRetcodeDone, send(t, virtual, request))
	require.Equal(t, Int(1), virtual.PositionsTotal())
	require.Equal(t, first.Order, virtual.PositionGetTicket(0))
	require.Equal(t, TestSymbol, virtual.PositionGetSymbol(0))
	require.Equal(t, Ulong(0), virtual.PositionGetTicket(1))
	{
		third := send(t, virtual, marketRequest(true, 0.2))
		tick(t, virtual, StartTime+60, 1.0999873, 1.1000873)
		request = marketRequest(false, 0.05)
		request.Position = third.Order
		closed := send(t, virtual, request)
		requireRetcode(t, types.TradeRetcodeDone, closed)
		require.True(t, virtual.PositionSelectByTicket(third.Order))
		require.Equal(t, Double(0.15), virtual.PositionGetDouble(types.PositionVolume))
		require.True(t, virtual.HistoryDealSelect(closed.Deal))
		require.Equal(t, Double(-0.56),
			virtual.HistoryDealGetDouble(closed.Deal, types.DealProfit))
		balance := float64(virtual.AccountInfoDouble(types.AccountBalance))
		require.Equal(t, math.Round(balance*100)/100, balance)
	}
}

func TestOrderSend_Netting(t *testing.T) {
	virtual := makeVirtual(t, types.AccountMarginModeRetailNetting)
	first := send(t, virtual, marketRequest(true, 0.1))
	requireRetcode(t, types.TradeRetcodeDone, first)
	require.InDelta(t, 1.10010, float64(first.Price), 1e-9)
	tick(t, virtual, StartTime+60, 1.10100, 1.10110)
	requireRetcode(t, types.TradeRetcodeDone, send(t, virtual, marketRequest(true, 0.1)))
	require.True(t, virtual.PositionSelect(TestSymbol))
	require.InDelta(t, 0.2, float64(virtual.PositionGetDouble(types.PositionVolume)), 1e-9)
	require.InDelta(t, 1.10060, float64(virtual.PositionGetDouble(types.PositionPriceOpen)),
		1e-9)
	third := send(t, virtual, marketRequest(false, 0.5))
	requireRetcode(t, types.TradeRetcodeDone, third)
	require.True(t, virtual.PositionSelect(TestSymbol))
	require.Equal(t, Long(types.PositionTypeSell),
		virtual.PositionGetInteger(types.PositionType))
	require.InDelta(t, 0.3, float64(virtual.PositionGetDouble(types.PositionVolume)), 1e-9)
	require.Equal(t, Long(first.Order), virtual.PositionGetInteger(types.PositionIdentifier))
	require.Equal(t, Long(third.Order), virtual.PositionGetInteger(types.PositionTicket))
	require.True(t, virtual.HistoryDealSelect(third.Deal))
	require.Equal(t, Long(types.DealEntryInout),
		virtual.HistoryDealGetInteger(third.Deal, types.DealEntry))
	require.InDelta(t, 0.2*100000*(1.10100-1.10060),
		float64(virtual.HistoryDealGetDouble(third.Deal, types.DealProfit)), 1e-6)
}

func TestOrderSend_Pending(t *testing.T) {
	virtual := makeVirtual(t, types.AccountMarginModeRetailHedging)
	limit := send(t, virtual, pending(types.OrderTypeBuyLimit, 0.1, 1.09900))
	requireRetcode(t, types.TradeRetcodeDone, limit)
	stop := send(t, virtual, pending(types.OrderTypeSellStop, 0.1, 1.09800))
	requireRetcode(t, types.TradeRetcodeDone, stop)
	request := pending(types.OrderTypeBuyStopLimit, 0.1, 1.10100)
	request.Stoplimit = 1.10050
	stopLimit := send(t, virtual, request)
	requireRetcode(t, types.TradeRetcodeDone, stopLimit)
	request = pending(types.OrderTypeSellLimit, 0.1, 1.10500)
	request.TypeTime = types.OrderTimeDay
	day := send(t, virtual, request)
	requireRetcode(t, types.TradeRetcodeDone, day)
	require.Equal(t, Int(4), virtual.OrdersTotal())
	require.True(t, virtual.OrderSelect(day.Order))
	require.Equal(t, Long(StartTime/DaySeconds+1)*DaySeconds,
		virtual.OrderGetInteger(types.OrderTimeExpiration))
	tick(t, virtual, StartTime+10, 1.09890, 1.09900)
	require.Equal(t, Int(3), virtual.OrdersTotal())
	require.True(t, virtual.PositionSelectByTicket(limit.Order))
	require.InDelta(t, 1.09900, float64(virtual.PositionGetDouble(types.PositionPriceOpen)),
		1e-9)
	tick(t, virtual, StartTime+20, 1.09780, 1.09790)
	require.True(t, virtual.PositionSelectByTicket(stop.Order))
	require.InDelta(t, 1.09780, float64(virtual.PositionGetDouble(types.PositionPriceOpen)),
		1e-9)
	tick(t, virtual, StartTime+30, 1.10100, 1.10110)
	require.True(t, virtual.OrderSelect(stopLimit.Order))
	require.Equal(t, Long(types.OrderTypeBuyLimit),
		virtual.OrderGetInteger(types.OrderType))
	tick(t, virtual, StartTime+40, 1.10040, 1.10050)
	require.True(t, virtual.PositionSelectByTicket(stopLimit.Order))
	require.Equal(t, Int(1), virtual.OrdersTotal())
	tick(t, virtual, StartTime+DaySeconds, 1.10040, 1.10050)
	require.Equal(t, Int(0), virtual.OrdersTotal())
	require.True(t, virtual.HistoryOrderSelect(day.Order))
	require.Equal(t, Long(types.OrderStateExpired),
		virtual.HistoryOrderGetInteger(day.Order, types.OrderState))
}

func TestOrderSend_PendingModify(t *testing.T) {
	virtual := makeVirtual(t, types.AccountMarginModeRetailNetting)
	placed := send(t, virtual, pending(types.OrderTypeBuyLimit, 0.1, 1.09900))
	request := MqlTradeRequest{Action: types.TradeActionModify, Order: placed.Order,
		Price: 1.09800, Sl: 1.09700, Tp: 1.10000}
	requireRetcode(t, types.TradeRetcodeDone, send(t, virtual, request))
	requireRetcode(t, types.TradeRetcodeNoChanges, send(t, virtual, request))
	require.True(t, virtual.OrderSelect(placed.Order))
	require.Equal(t, Double(1.09800), virtual.OrderGetDouble(types.OrderPriceOpen))
	require.Equal(t, Double(1.09700), virtual.OrderGetDouble(types.OrderSl))
	request.Sl = 1.09900
	requireRetcode(t, types.TradeRetcodeInvalidStops, send(t, virtual, request))
	request = MqlTradeRequest{Action: types.TradeActionRemove, Order: placed.Order}
	requireRetcode(t, types.TradeRetcodeDone, send(t, virtual, request))
	requireRetcode(t, types.TradeRetcodeInvalidOrder, send(t, virtual, request))
	require.True(t, virtual.HistoryOrderSelect(placed.Order))
	require.Equal(t, Long(types.OrderStateCanceled),
		virtual.HistoryOrderGetInteger(placed.Order, types.OrderState))
	require.Equal(t, TestSymbol, virtual.HistoryOrderGetString(placed.Order, types.OrderSymbol))
}

func TestOrderSend_StopLossTakeProfit(t *testing.T) {
	virtual := makeVirtual(t, types.AccountMarginModeRetailHedging)
	request := marketRequest(true, 0.1)
	request.Sl, request.Tp = 1.09900, 1.10200
	buy := send(t, virtual, request)
	requireRetcode(t, types.TradeRetcodeDone, buy)
	request = marketRequest(false, 0.1)
	point := virtual.SymbolInfoDouble(TestSymbol, types.SymbolPoint)
	request.Sl, request.Tp = 110201*point, 1.09900
	require.NotEqual(t, Double(1.10201), request.Sl)
	sell := send(t, virtual, request)
	requireRetcode(t, types.TradeRetcodeDone, sell)
	tick(t, virtual, StartTime+10, 1.10210, 1.10220)
	require.Equal(t, Int(0), virtual.PositionsTotal())
	require.True(t, virtual.HistorySelectByPosition(buy.Order))
	ticket := virtual.HistoryDealGetTicket(1)
	require.Equal(t, Long(types.DealReasonTp),
		virtual.HistoryDealGetInteger(ticket, types.DealReason))
	require.InDelta(t, 1.10200, float64(virtual.HistoryDealGetDouble(ticket, types.DealPrice)),
		1e-9)
	require.Equal(t, "[tp 1.10200]", virtual.HistoryDealGetString(ticket, types.DealComment))
	require.True(t, virtual.HistorySelectByPosition(sell.Order))
	ticket = virtual.HistoryDealGetTicket(1)
	require.Equal(t, Long(types.DealReasonSl),
		virtual.HistoryDealGetInteger(ticket, types.DealReason))
	require.InDelta(t, 1.10220, float64(virtual.HistoryDealGetDouble(ticket, types.DealPrice)),
		1e-9)
	require.Equal(t, "[sl 1.10201]", virtual.HistoryDealGetString(ticket, types.DealComment))
}

func TestOrderSend_Validation(t *testing.T) {
	virtual := makeVirtual(t, types.AccountMarginModeRetailNetting)
	requireRetcode(t, types.TradeRetcodeInvalidVolume,
		send(t, virtual, marketRequest(true, 0.015)))
	requireRetcode(t, types.TradeRetcodeInvalidVolume,
		send(t, virtual, marketRequest(true, 1000)))
	requireRetcode(t, types.TradeRetcodeNoMoney, send(t, virtual, marketRequest(true, 100)))
	require.Equal(t, Int(types.ErrTradeSendFailed), virtual.GetLastError())
	virtual.ResetLastError()
	require.Equal(t, Int(0), virtual.GetLastError())
	request := marketRequest(true, 0.1)
	request.TypeFilling = types.OrderFillingReturn
	requireRetcode(t, types.TradeRetcodeInvalidFill, send(t, virtual, request))
	request = marketRequest(true, 0.1)
	request.Sl = 1.10000
	requireRetcode(t, types.TradeRetcodeInvalidStops, send(t, virtual, request))
	request.Sl, request.Tp = 0, 1.09
	requireRetcode(t, types.TradeRetcodeInvalidStops, send(t, virtual, request))
	request = marketRequest(true, 0.1)
	request.Symbol = "GBPUSD"
	requireRetcode(t, types.TradeRetcodeInvalid, send(t, virtual, request))
	requireRetcode(t, types.TradeRetcodeInvalid,
		send(t, virtual, MqlTradeRequest{Action: types.TradeActionDeal, Volume: 0.1,
			Type: types.OrderTypeBuyLimit}))
	requireRetcode(t, types.TradeRetcodeInvalidPrice,
		send(t, virtual, pending(types.OrderTypeBuyLimit, 0.1, 1.10100)))
	requireRetcode(t, types.TradeRetcodeInvalidPrice,
		send(t, virtual, pending(types.OrderTypeSellStop, 0.1, 1.10100)))
	request = pending(types.OrderTypeBuyStop, 0.1, 1.10100)
	request.TypeTime, request.Expiration = types.OrderTimeSpecified, StartTime-1
	requireRetcode(t, types.TradeRetcodeInvalidExpiration, send(t, virtual, request))
	request = MqlTradeRequest{Action: types.TradeActionSltp, Symbol: TestSymbol, Sl: 1}
	requireRetcode(t, types.TradeRetcodePositionClosed, send(t, virtual, request))
	require.False(t, virtual.OrderSend(nil, nil))
	require.False(t, virtual.PositionSelect(TestSymbol))
	require.Equal(t, Double(0), virtual.PositionGetDouble(types.PositionVolume))
	require.Equal(t, Int(types.ErrTradePositionNotFound), virtual.GetLastError())
}

func TestOrderSend_ExecutionModes(t *testing.T) {
	virtual, err := New(Config{Balance: 1000, LimitOrders: 1})
	require.NoError(t, err)
	spec := DefaultSymbol(TestSymbol)
	spec.Execution, spec.TradeMode = types.SymbolTradeExecutionInstant,
		types.SymbolTradeModeLongonly
	spec.StopsLevel, spec.FreezeLevel = 50, 20
	require.NoError(t, virtual.AddSymbol(spec))
	requireRetcode(t, types.TradeRetcodePriceOff, send(t, virtual, marketRequest(true, 0.1)))
	tick(t, virtual, StartTime, 1.10000, 1.10010)
	requireRetcode(t, types.TradeRetcodeInvalidPrice, send(t, virtual, marketRequest(true, 0.1)))
	request := marketRequest(true, 0.1)
	request.Price, request.Deviation = 1.10030, 10
	result := send(t, virtual, request)
	requireRetcode(t, types.TradeRetcodeRequote, result)
	require.Equal(t, Double(1.10010), result.Ask)
	request.Price = 1.10015
	requireRetcode(t, types.TradeRetcodeDone, send(t, virtual, request))
	request = marketRequest(false, 0.2)
	request.Price = 1.10000
	requireRetcode(t, types.TradeRetcodeLongOnly, send(t, virtual, request))
	request.Volume = 0.1
	requireRetcode(t, types.TradeRetcodeDone, send(t, virtual, request))
	requireRetcode(t, types.TradeRetcodeInvalidPrice,
		send(t, virtual, pending(types.OrderTypeBuyLimit, 0.1, 1.09980)))
	placed := send(t, virtual, pending(types.OrderTypeBuyLimit, 0.1, 1.09950))
	requireRetcode(t, types.TradeRetcodeDone, placed)
	requireRetcode(t, types.TradeRetcodeLimitOrders,
		send(t, virtual, pending(types.OrderTypeBuyLimit, 0.1, 1.09900)))
	tick(t, virtual, StartTime+1, 1.09960, 1.09970)
	request = MqlTradeRequest{Action: types.TradeActionRemove, Order: placed.Order}
	requireRetcode(t, types.TradeRetcodeFrozen, send(t, virtual, request))
	require.Error(t, virtual.AddSymbol(spec))
	require.Error(t, virtual.Tick("GBPUSD", &MqlTick{}))
	require.Error(t, virtual.Tick(TestSymbol, &MqlTick{Bid: 1.2, Ask: 1.1}))
}

func TestOrderSendAsync_Placed(t *testing.T) {
	virtual := makeVirtual(t, types.AccountMarginModeRetailNetting)
	request := marketRequest(true, 0.1)
	request.Symbol = TestSymbol
	var result MqlTradeResult
	require.True(t, virtual.OrderSendAsync(&request, &result))
	require.Equal(t, Uint(types.TradeRetcodePlaced), result.Retcode)
	require.Equal(t, Ulong(0), result.Deal)
	require.Equal(t, Int(1), virtual.PositionsTotal())
}

func TestSymbolInfo_Values(t *testing.T) {
	virtual := makeVirtual(t, types.AccountMarginModeRetailNetting)
	require.Equal(t, Int(1), virtual.SymbolsTotal(true))
	require.Equal(t, TestSymbol, virtual.SymbolName(0, true))
	require.True(t, virtual.SymbolSelect(TestSymbol, true))
	require.True(t, virtual.SymbolIsSynchronized(TestSymbol))
	custom := true
	require.True(t, virtual.SymbolExist(TestSymbol, &custom))
	require.False(t, custom)
	require.False(t, virtual.SymbolExist("GBPUSD", nil))
	var tick MqlTick
	require.True(t, virtual.SymbolInfoTick(TestSymbol, &tick))
	require.Equal(t, Double(1.1), tick.Bid)
	require.Equal(t, Double(1.1001), tick.Ask)
	require.Equal(t, Datetime(StartTime), tick.Time)
	var initial, maintenance Double
	require.True(t, virtual.SymbolInfoMarginRate(TestSymbol, types.OrderTypeBuy, &initial,
		&maintenance))
	require.Equal(t, Double(1), initial)
	require.Equal(t, Double(1), maintenance)
	{
		for property, expected := range map[types.EnumSymbolInfoInteger]Long{
			types.SymbolDigits: 5, types.SymbolSpread: 10, types.SymbolSelect: 1,
			types.SymbolCustom: 0, types.SymbolTime: StartTime,
			types.SymbolTimeMsc: StartTime * 1000, types.SymbolTicksBookdepth: 0,
			types.SymbolTradeCalcMode:      Long(types.SymbolCalcModeForex),
			types.SymbolTradeMode:          Long(types.SymbolTradeModeFull),
			types.SymbolTradeStopsLevel:    0,
			types.SymbolTradeFreezeLevel:   0,
			types.SymbolTradeExemode:       Long(types.SymbolTradeExecutionMarket),
			types.SymbolSwapMode:           0,
			types.SymbolSwapRollover3days:  Long(types.Wednesday),
			types.SymbolFillingMode:        Long(types.SymbolFillingFok | types.SymbolFillingIoc),
			types.SymbolMarginHedgedUseLeg: 0} {
			require.Equal(t, expected, virtual.SymbolInfoInteger(TestSymbol, property), property)
		}
		require.NotZero(t, virtual.SymbolInfoInteger(TestSymbol, types.SymbolExpirationMode))
		require.NotZero(t, virtual.SymbolInfoInteger(TestSymbol, types.SymbolOrderMode))
	}
	{
		for property, expected := range map[types.EnumSymbolInfoDouble]Double{
			types.SymbolBid: 1.1, types.SymbolAsk: 1.1001, types.SymbolLast: 0,
			types.SymbolVolumeReal: 0, types.SymbolPoint: 0.00001,
			types.SymbolTradeTickValue: 1, types.SymbolTradeTickSize: 0.00001,
			types.SymbolTradeContractSize: 100000, types.SymbolVolumeMin: 0.01,
			types.SymbolVolumeMax: 100, types.SymbolVolumeStep: 0.01, types.SymbolVolumeLimit: 0,
			types.SymbolSwapLong: 0, types.SymbolSwapShort: 0, types.SymbolMarginInitial: 0,
			types.SymbolMarginMaintenance: 0, types.SymbolMarginHedged: 0,
			types.SymbolTradeFaceValue: 0, types.SymbolTradeAccruedInterest: 0} {
			require.InDelta(t, float64(expected),
				float64(virtual.SymbolInfoDouble(TestSymbol, property)), 1e-9, property)
		}
	}
	{
		require.Equal(t, "EUR", virtual.SymbolInfoString(TestSymbol, types.SymbolCurrencyBase))
		require.Equal(t, "USD", virtual.SymbolInfoString(TestSymbol, types.SymbolCurrencyProfit))
		require.Equal(t, "EUR", virtual.SymbolInfoString(TestSymbol, types.SymbolCurrencyMargin))
		require.Equal(t, TestSymbol, virtual.SymbolInfoString(TestSymbol, types.SymbolDescription))
		require.Equal(t, "", virtual.SymbolInfoString(TestSymbol, types.SymbolIsin))
	}
	{
		virtual.ResetLastError()
		require.False(t, virtual.SymbolInfoTick("GBPUSD", &tick))
		require.Equal(t, Int(types.ErrMarketUnknownSymbol), virtual.GetLastError())
		require.False(t, virtual.SymbolInfoTick(TestSymbol, nil))
		require.Equal(t, Int(types.ErrInvalidParameter), virtual.GetLastError())
		require.False(t, virtual.SymbolSelect(TestSymbol, false))
		require.Equal(t, Int(types.ErrMarketSelectError), virtual.GetLastError())
		require.False(t, virtual.SymbolSelect("GBPUSD", true))
		require.False(t, virtual.SymbolIsSynchronized("GBPUSD"))
		require.Equal(t, "", virtual.SymbolName(-1, true))
		require.False(t, virtual.SymbolInfoMarginRate("GBPUSD", types.OrderTypeBuy, &initial,
			&maintenance))
		require.False(t, virtual.SymbolInfoMarginRate(TestSymbol, types.OrderTypeBuy, nil, nil))
		require.False(t, virtual.SymbolInfoIntegerValue(TestSymbol, types.SymbolDigits, nil))
		require.False(t, virtual.SymbolInfoDoubleValue(TestSymbol, types.SymbolBid, nil))
		require.False(t, virtual.SymbolInfoStringValue(TestSymbol, types.SymbolPath, nil))
		require.Zero(t, virtual.SymbolInfoInteger("GBPUSD", types.SymbolDigits))
		require.Zero(t, virtual.SymbolInfoDouble("GBPUSD", types.SymbolBid))
		require.Equal(t, "", virtual.SymbolInfoString("GBPUSD", types.SymbolPath))
		require.Zero(t, virtual.SymbolInfoInteger(TestSymbol, types.SymbolSector))
		require.Equal(t, Int(types.ErrMarketWrongProperty), virtual.GetLastError())
		require.Zero(t, virtual.SymbolInfoDouble(TestSymbol, types.SymbolSessionOpen))
		require.Equal(t, "", virtual.SymbolInfoString(TestSymbol,
			types.EnumSymbolInfoString(-1)))
	}
	{
		fresh, err := New(Config{})
		require.NoError(t, err)
		require.NoError(t, fresh.AddSymbol(DefaultSymbol("USDJPY")))
		require.False(t, fresh.SymbolInfoTick("USDJPY", &tick))
		require.Equal(t, Int(types.ErrMarketLasttimeUnknown), fresh.GetLastError())
		require.Zero(t, fresh.SymbolInfoDouble("USDJPY", types.SymbolTradeTickValue))
	}
}

func TestTick_Allocations(t *testing.T) {
	virtual := makeVirtual(t, types.AccountMarginModeRetailHedging)
	virtual.SetHandler(&recorder{})
	send(t, virtual, marketRequest(true, 0.1))
	send(t, virtual, pending(types.OrderTypeBuyLimit, 0.1, 1.09000))
	virtual.Dispatch()
	time := Datetime(StartTime)
	allocations := testing.AllocsPerRun(1000, func() {
		time++
		tick(t, virtual, time, 1.10000, 1.10010)
	})
	require.Equal(t, float64(0), allocations)
}

func TestTick_StopOut(t *testing.T) {
	virtual, err := New(Config{Balance: 1000, MarginMode: types.AccountMarginModeRetailHedging})
	require.NoError(t, err)
	require.NoError(t, virtual.AddSymbol(DefaultSymbol(TestSymbol)))
	tick(t, virtual, StartTime, 1.10000, 1.10010)
	requireRetcode(t, types.TradeRetcodeDone, send(t, virtual, marketRequest(true, 0.5)))
	requireRetcode(t, types.TradeRetcodeDone, send(t, virtual, marketRequest(true, 0.3)))
	tick(t, virtual, StartTime+10, 1.09000, 1.09010)
	require.Equal(t, Int(1), virtual.PositionsTotal())
	require.True(t, virtual.HistorySelect(0, StartTime+10))
	ticket := virtual.HistoryDealGetTicket(virtual.HistoryDealsTotal() - 1)
	require.Equal(t, Long(types.DealReasonSo),
		virtual.HistoryDealGetInteger(ticket, types.DealReason))
}

func TestTick_Swap(t *testing.T) {
	virtual, err := New(Config{Balance: 10000})
	require.NoError(t, err)
	spec := DefaultSymbol(TestSymbol)
	spec.SwapMode, spec.SwapLong, spec.SwapShort = types.SymbolSwapModePoints, -5, 2
	require.NoError(t, virtual.AddSymbol(spec))
	monday := Datetime(StartTime + 4*DaySeconds)
	tick(t, virtual, monday, 1.10000, 1.10010)
	requireRetcode(t, types.TradeRetcodeDone, send(t, virtual, marketRequest(true, 1)))
	tick(t, virtual, monday+DaySeconds, 1.10000, 1.10010)
	require.True(t, virtual.PositionSelect(TestSymbol))
	require.InDelta(t, -5, float64(virtual.PositionGetDouble(types.PositionSwap)), 1e-6)
	tick(t, virtual, monday+2*DaySeconds, 1.10000, 1.10010)
	tick(t, virtual, monday+3*DaySeconds, 1.10000, 1.10010)
	require.True(t, virtual.PositionSelect(TestSymbol))
	require.InDelta(t, -25, float64(virtual.PositionGetDouble(types.PositionSwap)), 1e-6)
	result := send(t, virtual, marketRequest(false, 1))
	require.True(t, virtual.HistoryDealSelect(result.Deal))
	require.InDelta(t, -25, float64(virtual.HistoryDealGetDouble(result.Deal, types.DealSwap)),
		1e-6)
}

func (self *recorder) OnTradeTransaction(trans *MqlTradeTransaction, request *MqlTradeRequest,
	result *MqlTradeResult) {
	self.types = append(self.types, trans.Type)
}

func (self *recorder) OnTrade() {
	self.trades++
}

func (self failingHistory) Recent(symbol string, count int, ticks *[]MqlTick) error {
	*ticks = append(*ticks, MqlTick{})
	return errors.New("the history is broken")
}

func (self failingHistory) Range(symbol string, from, to Long, count int,
	ticks *[]MqlTick) error {
	*ticks = append(*ticks, make([]MqlTick, count)...)
	return nil
}
