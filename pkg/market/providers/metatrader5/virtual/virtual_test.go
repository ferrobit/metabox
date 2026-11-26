package virtual

import (
	"testing"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/market/providers/metatrader5"
)

type recorder struct {
	metatrader5.HandlerStub
	types  []EnumTradeTransactionType
	trades int
}

const (
	StartTime  = 1767225600
	TestSymbol = "EURUSD"
)

func makeVirtual(t *testing.T, mode metatrader5.EnumAccountMarginMode) *Virtual {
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
	return MqlTradeRequest{Action: metatrader5.TradeActionDeal, Type: orderType(buy), Volume: volume,
		TypeFilling: metatrader5.OrderFillingFok}
}

func pending(kind EnumOrderType, volume, price Double) MqlTradeRequest {
	return MqlTradeRequest{Action: metatrader5.TradeActionPending, Type: kind, Volume: volume,
		Price: price, TypeFilling: metatrader5.OrderFillingReturn}
}

func requireRetcode(t *testing.T, expected EnumTradeRetcodes, result MqlTradeResult) {
	require.Equal(t, Uint(expected), result.Retcode, result.Comment)
}

func TestAccountInfo_Values(t *testing.T) {
	virtual := makeVirtual(t, metatrader5.AccountMarginModeRetailNetting)
	require.Equal(t, Double(10000), virtual.AccountInfoDouble(metatrader5.AccountBalance))
	require.Equal(t, Double(10000), virtual.AccountInfoDouble(metatrader5.AccountEquity))
	require.Equal(t, Double(10000), virtual.AccountInfoDouble(metatrader5.AccountMarginFree))
	require.Equal(t, Long(100), virtual.AccountInfoInteger(metatrader5.AccountLeverage))
	require.Equal(t, "USD", virtual.AccountInfoString(metatrader5.AccountCurrency))
	requireRetcode(t, metatrader5.TradeRetcodeDone, send(t, virtual, marketRequest(true, 1)))
	require.InDelta(t, 1100, float64(virtual.AccountInfoDouble(metatrader5.AccountMargin)), 1e-6)
	require.InDelta(t, -10, float64(virtual.AccountInfoDouble(metatrader5.AccountProfit)), 1e-6)
	require.InDelta(t, 8890, float64(virtual.AccountInfoDouble(metatrader5.AccountMarginFree)), 1e-6)
	require.InDelta(t, 9990.0/1100*100,
		float64(virtual.AccountInfoDouble(metatrader5.AccountMarginLevel)), 1e-6)
}

func TestDispatch_Transactions(t *testing.T) {
	virtual := makeVirtual(t, metatrader5.AccountMarginModeRetailNetting)
	handler := &recorder{}
	virtual.SetHandler(handler)
	requireRetcode(t, metatrader5.TradeRetcodeDone, send(t, virtual, marketRequest(true, 0.1)))
	virtual.Dispatch()
	require.Equal(t, []EnumTradeTransactionType{metatrader5.TradeTransactionOrderAdd,
		metatrader5.TradeTransactionDealAdd, metatrader5.TradeTransactionOrderDelete,
		metatrader5.TradeTransactionHistoryAdd, metatrader5.TradeTransactionRequest}, handler.types)
	require.Equal(t, 1, handler.trades)
	handler.types = nil
	request := MqlTradeRequest{Action: metatrader5.TradeActionSltp, Symbol: TestSymbol, Sl: 1.09}
	requireRetcode(t, metatrader5.TradeRetcodeDone, send(t, virtual, request))
	virtual.Dispatch()
	require.Equal(t, []EnumTradeTransactionType{metatrader5.TradeTransactionPosition,
		metatrader5.TradeTransactionRequest}, handler.types)
	require.Equal(t, 2, handler.trades)
}

func TestHistorySelect_Deals(t *testing.T) {
	virtual := makeVirtual(t, metatrader5.AccountMarginModeRetailNetting)
	opened := send(t, virtual, marketRequest(true, 0.1))
	tick(t, virtual, StartTime+60, 1.10100, 1.10110)
	closed := send(t, virtual, marketRequest(false, 0.1))
	require.True(t, virtual.HistorySelect(0, StartTime+60))
	require.Equal(t, Int(2), virtual.HistoryOrdersTotal())
	require.Equal(t, Int(3), virtual.HistoryDealsTotal())
	ticket := virtual.HistoryDealGetTicket(2)
	require.Equal(t, closed.Deal, ticket)
	require.Equal(t, Long(metatrader5.DealEntryOut),
		virtual.HistoryDealGetInteger(ticket, metatrader5.DealEntry))
	require.InDelta(t, 9, float64(virtual.HistoryDealGetDouble(ticket, metatrader5.DealProfit)), 1e-6)
	require.Equal(t, Long(opened.Order),
		virtual.HistoryDealGetInteger(ticket, metatrader5.DealPositionId))
	require.Equal(t, TestSymbol, virtual.HistoryDealGetString(ticket, metatrader5.DealSymbol))
	require.True(t, virtual.HistorySelectByPosition(opened.Order))
	require.Equal(t, Int(2), virtual.HistoryDealsTotal())
	require.True(t, virtual.HistoryOrderSelect(opened.Order))
	require.Equal(t, Long(metatrader5.OrderStateFilled),
		virtual.HistoryOrderGetInteger(opened.Order, metatrader5.OrderState))
	require.False(t, virtual.HistoryOrderSelect(12345))
	require.Equal(t, Int(metatrader5.ErrTradeOrderNotFound), virtual.GetLastError())
	require.True(t, virtual.HistorySelect(StartTime+1, StartTime+60))
	require.Equal(t, Int(1), virtual.HistoryDealsTotal())
	require.Equal(t, Long(0), virtual.HistoryDealGetInteger(opened.Deal, metatrader5.DealTicket))
	require.InDelta(t, 10009, float64(virtual.AccountInfoDouble(metatrader5.AccountBalance)), 1e-6)
}

func TestOrderCalc_MarginProfit(t *testing.T) {
	virtual := makeVirtual(t, metatrader5.AccountMarginModeRetailNetting)
	var margin, profit Double
	require.True(t, virtual.OrderCalcMargin(metatrader5.OrderTypeBuy, TestSymbol, 1, 1.1001, &margin))
	require.InDelta(t, 1100, float64(margin), 1e-6)
	require.True(t, virtual.OrderCalcProfit(metatrader5.OrderTypeSell, TestSymbol, 1, 1.1, 1.09,
		&profit))
	require.InDelta(t, 1000, float64(profit), 1e-6)
	require.False(t, virtual.OrderCalcProfit(metatrader5.OrderTypeBuyLimit, TestSymbol, 1, 1, 1,
		&profit))
	require.False(t, virtual.OrderCalcMargin(metatrader5.OrderTypeBuy, "XAUUSD", 1, 1, &margin))
	require.Equal(t, Int(metatrader5.ErrMarketUnknownSymbol), virtual.GetLastError())
}

func TestOrderCheck_Margin(t *testing.T) {
	virtual := makeVirtual(t, metatrader5.AccountMarginModeRetailNetting)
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
	require.Equal(t, Uint(metatrader5.TradeRetcodeNoMoney), check.Retcode)
}

func TestOrderSend_Book(t *testing.T) {
	virtual := makeVirtual(t, metatrader5.AccountMarginModeRetailNetting)
	require.NoError(t, virtual.Book(TestSymbol, []MqlBookInfo{
		{Type: metatrader5.BookTypeSell, Price: 1.10030, VolumeReal: 0.5},
		{Type: metatrader5.BookTypeSell, Price: 1.10010, VolumeReal: 0.2},
		{Type: metatrader5.BookTypeBuy, Price: 1.10000, VolumeReal: 0.3}}))
	requireRetcode(t, metatrader5.TradeRetcodeReject, send(t, virtual, marketRequest(true, 1)))
	request := marketRequest(true, 1)
	request.TypeFilling = metatrader5.OrderFillingIoc
	result := send(t, virtual, request)
	requireRetcode(t, metatrader5.TradeRetcodeDonePartial, result)
	require.InDelta(t, 0.7, float64(result.Volume), 1e-9)
	require.InDelta(t, (0.2*1.10010+0.5*1.10030)/0.7, float64(result.Price), 1e-9)
	requireRetcode(t, metatrader5.TradeRetcodeReject, send(t, virtual, request))
	request = marketRequest(false, 0.2)
	request.Price, request.Deviation = 1.10010, 20
	requireRetcode(t, metatrader5.TradeRetcodeDone, send(t, virtual, request))
}

func TestOrderSend_CloseBy(t *testing.T) {
	virtual := makeVirtual(t, metatrader5.AccountMarginModeRetailHedging)
	buy := send(t, virtual, marketRequest(true, 0.3))
	tick(t, virtual, StartTime+60, 1.10200, 1.10210)
	sell := send(t, virtual, marketRequest(false, 0.1))
	request := MqlTradeRequest{Action: metatrader5.TradeActionCloseBy, Position: buy.Order,
		PositionBy: sell.Order}
	requireRetcode(t, metatrader5.TradeRetcodeDone, send(t, virtual, request))
	require.Equal(t, Int(1), virtual.PositionsTotal())
	require.True(t, virtual.PositionSelectByTicket(buy.Order))
	require.InDelta(t, 0.2, float64(virtual.PositionGetDouble(metatrader5.PositionVolume)), 1e-9)
	require.InDelta(t, 10000+0.1*100000*(1.10200-1.10010),
		float64(virtual.AccountInfoDouble(metatrader5.AccountBalance)), 1e-6)
	request.Position = buy.Order
	requireRetcode(t, metatrader5.TradeRetcodePositionClosed, send(t, virtual, request))
	netting := makeVirtual(t, metatrader5.AccountMarginModeRetailNetting)
	requireRetcode(t, metatrader5.TradeRetcodeInvalid, send(t, netting, request))
}

func TestOrderSend_Hedging(t *testing.T) {
	virtual := makeVirtual(t, metatrader5.AccountMarginModeRetailHedging)
	first := send(t, virtual, marketRequest(true, 0.1))
	second := send(t, virtual, marketRequest(true, 0.2))
	require.Equal(t, Int(2), virtual.PositionsTotal())
	request := marketRequest(false, 0.3)
	request.Position = first.Order
	requireRetcode(t, metatrader5.TradeRetcodeInvalidCloseVolume, send(t, virtual, request))
	request.Volume = 0.05
	requireRetcode(t, metatrader5.TradeRetcodeDone, send(t, virtual, request))
	require.True(t, virtual.PositionSelectByTicket(first.Order))
	require.InDelta(t, 0.05, float64(virtual.PositionGetDouble(metatrader5.PositionVolume)), 1e-9)
	request = marketRequest(true, 0.1)
	request.Position = second.Order
	requireRetcode(t, metatrader5.TradeRetcodeInvalid, send(t, virtual, request))
	request = marketRequest(false, 0.2)
	request.Position = second.Order
	requireRetcode(t, metatrader5.TradeRetcodeDone, send(t, virtual, request))
	require.Equal(t, Int(1), virtual.PositionsTotal())
	require.Equal(t, first.Order, virtual.PositionGetTicket(0))
	require.Equal(t, TestSymbol, virtual.PositionGetSymbol(0))
	require.Equal(t, Ulong(0), virtual.PositionGetTicket(1))
}

func TestOrderSend_Netting(t *testing.T) {
	virtual := makeVirtual(t, metatrader5.AccountMarginModeRetailNetting)
	first := send(t, virtual, marketRequest(true, 0.1))
	requireRetcode(t, metatrader5.TradeRetcodeDone, first)
	require.InDelta(t, 1.10010, float64(first.Price), 1e-9)
	tick(t, virtual, StartTime+60, 1.10100, 1.10110)
	requireRetcode(t, metatrader5.TradeRetcodeDone, send(t, virtual, marketRequest(true, 0.1)))
	require.True(t, virtual.PositionSelect(TestSymbol))
	require.InDelta(t, 0.2, float64(virtual.PositionGetDouble(metatrader5.PositionVolume)), 1e-9)
	require.InDelta(t, 1.10060, float64(virtual.PositionGetDouble(metatrader5.PositionPriceOpen)),
		1e-9)
	third := send(t, virtual, marketRequest(false, 0.5))
	requireRetcode(t, metatrader5.TradeRetcodeDone, third)
	require.True(t, virtual.PositionSelect(TestSymbol))
	require.Equal(t, Long(metatrader5.PositionTypeSell),
		virtual.PositionGetInteger(metatrader5.PositionType))
	require.InDelta(t, 0.3, float64(virtual.PositionGetDouble(metatrader5.PositionVolume)), 1e-9)
	require.Equal(t, Long(first.Order), virtual.PositionGetInteger(metatrader5.PositionIdentifier))
	require.Equal(t, Long(third.Order), virtual.PositionGetInteger(metatrader5.PositionTicket))
	require.True(t, virtual.HistoryDealSelect(third.Deal))
	require.Equal(t, Long(metatrader5.DealEntryInout),
		virtual.HistoryDealGetInteger(third.Deal, metatrader5.DealEntry))
	require.InDelta(t, 0.2*100000*(1.10100-1.10060),
		float64(virtual.HistoryDealGetDouble(third.Deal, metatrader5.DealProfit)), 1e-6)
}

func TestOrderSend_Pending(t *testing.T) {
	virtual := makeVirtual(t, metatrader5.AccountMarginModeRetailHedging)
	limit := send(t, virtual, pending(metatrader5.OrderTypeBuyLimit, 0.1, 1.09900))
	requireRetcode(t, metatrader5.TradeRetcodeDone, limit)
	stop := send(t, virtual, pending(metatrader5.OrderTypeSellStop, 0.1, 1.09800))
	requireRetcode(t, metatrader5.TradeRetcodeDone, stop)
	request := pending(metatrader5.OrderTypeBuyStopLimit, 0.1, 1.10100)
	request.Stoplimit = 1.10050
	stopLimit := send(t, virtual, request)
	requireRetcode(t, metatrader5.TradeRetcodeDone, stopLimit)
	request = pending(metatrader5.OrderTypeSellLimit, 0.1, 1.10500)
	request.TypeTime = metatrader5.OrderTimeDay
	day := send(t, virtual, request)
	requireRetcode(t, metatrader5.TradeRetcodeDone, day)
	require.Equal(t, Int(4), virtual.OrdersTotal())
	require.True(t, virtual.OrderSelect(day.Order))
	require.Equal(t, Long(StartTime/DaySeconds+1)*DaySeconds,
		virtual.OrderGetInteger(metatrader5.OrderTimeExpiration))
	tick(t, virtual, StartTime+10, 1.09890, 1.09900)
	require.Equal(t, Int(3), virtual.OrdersTotal())
	require.True(t, virtual.PositionSelectByTicket(limit.Order))
	require.InDelta(t, 1.09900, float64(virtual.PositionGetDouble(metatrader5.PositionPriceOpen)),
		1e-9)
	tick(t, virtual, StartTime+20, 1.09780, 1.09790)
	require.True(t, virtual.PositionSelectByTicket(stop.Order))
	require.InDelta(t, 1.09780, float64(virtual.PositionGetDouble(metatrader5.PositionPriceOpen)),
		1e-9)
	tick(t, virtual, StartTime+30, 1.10100, 1.10110)
	require.True(t, virtual.OrderSelect(stopLimit.Order))
	require.Equal(t, Long(metatrader5.OrderTypeBuyLimit),
		virtual.OrderGetInteger(metatrader5.OrderType))
	tick(t, virtual, StartTime+40, 1.10040, 1.10050)
	require.True(t, virtual.PositionSelectByTicket(stopLimit.Order))
	require.Equal(t, Int(1), virtual.OrdersTotal())
	tick(t, virtual, StartTime+DaySeconds, 1.10040, 1.10050)
	require.Equal(t, Int(0), virtual.OrdersTotal())
	require.True(t, virtual.HistoryOrderSelect(day.Order))
	require.Equal(t, Long(metatrader5.OrderStateExpired),
		virtual.HistoryOrderGetInteger(day.Order, metatrader5.OrderState))
}

func TestOrderSend_PendingModify(t *testing.T) {
	virtual := makeVirtual(t, metatrader5.AccountMarginModeRetailNetting)
	placed := send(t, virtual, pending(metatrader5.OrderTypeBuyLimit, 0.1, 1.09900))
	request := MqlTradeRequest{Action: metatrader5.TradeActionModify, Order: placed.Order,
		Price: 1.09800, Sl: 1.09700, Tp: 1.10000}
	requireRetcode(t, metatrader5.TradeRetcodeDone, send(t, virtual, request))
	requireRetcode(t, metatrader5.TradeRetcodeNoChanges, send(t, virtual, request))
	require.True(t, virtual.OrderSelect(placed.Order))
	require.Equal(t, Double(1.09800), virtual.OrderGetDouble(metatrader5.OrderPriceOpen))
	require.Equal(t, Double(1.09700), virtual.OrderGetDouble(metatrader5.OrderSl))
	request.Sl = 1.09900
	requireRetcode(t, metatrader5.TradeRetcodeInvalidStops, send(t, virtual, request))
	request = MqlTradeRequest{Action: metatrader5.TradeActionRemove, Order: placed.Order}
	requireRetcode(t, metatrader5.TradeRetcodeDone, send(t, virtual, request))
	requireRetcode(t, metatrader5.TradeRetcodeInvalidOrder, send(t, virtual, request))
	require.True(t, virtual.HistoryOrderSelect(placed.Order))
	require.Equal(t, Long(metatrader5.OrderStateCanceled),
		virtual.HistoryOrderGetInteger(placed.Order, metatrader5.OrderState))
	require.Equal(t, TestSymbol, virtual.HistoryOrderGetString(placed.Order, metatrader5.OrderSymbol))
}

func TestOrderSend_StopLossTakeProfit(t *testing.T) {
	virtual := makeVirtual(t, metatrader5.AccountMarginModeRetailHedging)
	request := marketRequest(true, 0.1)
	request.Sl, request.Tp = 1.09900, 1.10200
	buy := send(t, virtual, request)
	requireRetcode(t, metatrader5.TradeRetcodeDone, buy)
	request = marketRequest(false, 0.1)
	request.Sl, request.Tp = 1.10200, 1.09900
	sell := send(t, virtual, request)
	requireRetcode(t, metatrader5.TradeRetcodeDone, sell)
	tick(t, virtual, StartTime+10, 1.10210, 1.10220)
	require.Equal(t, Int(0), virtual.PositionsTotal())
	require.True(t, virtual.HistorySelectByPosition(buy.Order))
	ticket := virtual.HistoryDealGetTicket(1)
	require.Equal(t, Long(metatrader5.DealReasonTp),
		virtual.HistoryDealGetInteger(ticket, metatrader5.DealReason))
	require.InDelta(t, 1.10200, float64(virtual.HistoryDealGetDouble(ticket, metatrader5.DealPrice)),
		1e-9)
	require.True(t, virtual.HistorySelectByPosition(sell.Order))
	ticket = virtual.HistoryDealGetTicket(1)
	require.Equal(t, Long(metatrader5.DealReasonSl),
		virtual.HistoryDealGetInteger(ticket, metatrader5.DealReason))
	require.InDelta(t, 1.10220, float64(virtual.HistoryDealGetDouble(ticket, metatrader5.DealPrice)),
		1e-9)
}

func TestOrderSend_Validation(t *testing.T) {
	virtual := makeVirtual(t, metatrader5.AccountMarginModeRetailNetting)
	requireRetcode(t, metatrader5.TradeRetcodeInvalidVolume,
		send(t, virtual, marketRequest(true, 0.015)))
	requireRetcode(t, metatrader5.TradeRetcodeInvalidVolume,
		send(t, virtual, marketRequest(true, 1000)))
	requireRetcode(t, metatrader5.TradeRetcodeNoMoney, send(t, virtual, marketRequest(true, 100)))
	require.Equal(t, Int(metatrader5.ErrTradeSendFailed), virtual.GetLastError())
	virtual.ResetLastError()
	require.Equal(t, Int(0), virtual.GetLastError())
	request := marketRequest(true, 0.1)
	request.TypeFilling = metatrader5.OrderFillingReturn
	requireRetcode(t, metatrader5.TradeRetcodeInvalidFill, send(t, virtual, request))
	request = marketRequest(true, 0.1)
	request.Sl = 1.10000
	requireRetcode(t, metatrader5.TradeRetcodeInvalidStops, send(t, virtual, request))
	request.Sl, request.Tp = 0, 1.09
	requireRetcode(t, metatrader5.TradeRetcodeInvalidStops, send(t, virtual, request))
	request = marketRequest(true, 0.1)
	request.Symbol = "GBPUSD"
	requireRetcode(t, metatrader5.TradeRetcodeInvalid, send(t, virtual, request))
	requireRetcode(t, metatrader5.TradeRetcodeInvalid,
		send(t, virtual, MqlTradeRequest{Action: metatrader5.TradeActionDeal, Volume: 0.1,
			Type: metatrader5.OrderTypeBuyLimit}))
	requireRetcode(t, metatrader5.TradeRetcodeInvalidPrice,
		send(t, virtual, pending(metatrader5.OrderTypeBuyLimit, 0.1, 1.10100)))
	requireRetcode(t, metatrader5.TradeRetcodeInvalidPrice,
		send(t, virtual, pending(metatrader5.OrderTypeSellStop, 0.1, 1.10100)))
	request = pending(metatrader5.OrderTypeBuyStop, 0.1, 1.10100)
	request.TypeTime, request.Expiration = metatrader5.OrderTimeSpecified, StartTime-1
	requireRetcode(t, metatrader5.TradeRetcodeInvalidExpiration, send(t, virtual, request))
	request = MqlTradeRequest{Action: metatrader5.TradeActionSltp, Symbol: TestSymbol, Sl: 1}
	requireRetcode(t, metatrader5.TradeRetcodePositionClosed, send(t, virtual, request))
	require.False(t, virtual.OrderSend(nil, nil))
	require.False(t, virtual.PositionSelect(TestSymbol))
	require.Equal(t, Double(0), virtual.PositionGetDouble(metatrader5.PositionVolume))
	require.Equal(t, Int(metatrader5.ErrTradePositionNotFound), virtual.GetLastError())
}

func TestOrderSend_ExecutionModes(t *testing.T) {
	virtual, err := New(Config{Balance: 1000, LimitOrders: 1})
	require.NoError(t, err)
	spec := DefaultSymbol(TestSymbol)
	spec.Execution, spec.TradeMode = metatrader5.SymbolTradeExecutionInstant,
		metatrader5.SymbolTradeModeLongonly
	spec.StopsLevel, spec.FreezeLevel = 50, 20
	require.NoError(t, virtual.AddSymbol(spec))
	requireRetcode(t, metatrader5.TradeRetcodePriceOff, send(t, virtual, marketRequest(true, 0.1)))
	tick(t, virtual, StartTime, 1.10000, 1.10010)
	requireRetcode(t, metatrader5.TradeRetcodeInvalidPrice, send(t, virtual, marketRequest(true, 0.1)))
	request := marketRequest(true, 0.1)
	request.Price, request.Deviation = 1.10030, 10
	result := send(t, virtual, request)
	requireRetcode(t, metatrader5.TradeRetcodeRequote, result)
	require.Equal(t, Double(1.10010), result.Ask)
	request.Price = 1.10015
	requireRetcode(t, metatrader5.TradeRetcodeDone, send(t, virtual, request))
	request = marketRequest(false, 0.2)
	request.Price = 1.10000
	requireRetcode(t, metatrader5.TradeRetcodeLongOnly, send(t, virtual, request))
	request.Volume = 0.1
	requireRetcode(t, metatrader5.TradeRetcodeDone, send(t, virtual, request))
	requireRetcode(t, metatrader5.TradeRetcodeInvalidPrice,
		send(t, virtual, pending(metatrader5.OrderTypeBuyLimit, 0.1, 1.09980)))
	placed := send(t, virtual, pending(metatrader5.OrderTypeBuyLimit, 0.1, 1.09950))
	requireRetcode(t, metatrader5.TradeRetcodeDone, placed)
	requireRetcode(t, metatrader5.TradeRetcodeLimitOrders,
		send(t, virtual, pending(metatrader5.OrderTypeBuyLimit, 0.1, 1.09900)))
	tick(t, virtual, StartTime+1, 1.09960, 1.09970)
	request = MqlTradeRequest{Action: metatrader5.TradeActionRemove, Order: placed.Order}
	requireRetcode(t, metatrader5.TradeRetcodeFrozen, send(t, virtual, request))
	require.Error(t, virtual.AddSymbol(spec))
	require.Error(t, virtual.Tick("GBPUSD", &MqlTick{}))
	require.Error(t, virtual.Tick(TestSymbol, &MqlTick{Bid: 1.2, Ask: 1.1}))
}

func TestOrderSendAsync_Placed(t *testing.T) {
	virtual := makeVirtual(t, metatrader5.AccountMarginModeRetailNetting)
	request := marketRequest(true, 0.1)
	request.Symbol = TestSymbol
	var result MqlTradeResult
	require.True(t, virtual.OrderSendAsync(&request, &result))
	require.Equal(t, Uint(metatrader5.TradeRetcodePlaced), result.Retcode)
	require.Equal(t, Ulong(0), result.Deal)
	require.Equal(t, Int(1), virtual.PositionsTotal())
}

func TestTick_Allocations(t *testing.T) {
	virtual := makeVirtual(t, metatrader5.AccountMarginModeRetailHedging)
	virtual.SetHandler(&recorder{})
	send(t, virtual, marketRequest(true, 0.1))
	send(t, virtual, pending(metatrader5.OrderTypeBuyLimit, 0.1, 1.09000))
	virtual.Dispatch()
	time := Datetime(StartTime)
	allocations := testing.AllocsPerRun(1000, func() {
		time++
		tick(t, virtual, time, 1.10000, 1.10010)
	})
	require.Equal(t, float64(0), allocations)
}

func TestTick_StopOut(t *testing.T) {
	virtual, err := New(Config{Balance: 1000, MarginMode: metatrader5.AccountMarginModeRetailHedging})
	require.NoError(t, err)
	require.NoError(t, virtual.AddSymbol(DefaultSymbol(TestSymbol)))
	tick(t, virtual, StartTime, 1.10000, 1.10010)
	requireRetcode(t, metatrader5.TradeRetcodeDone, send(t, virtual, marketRequest(true, 0.5)))
	requireRetcode(t, metatrader5.TradeRetcodeDone, send(t, virtual, marketRequest(true, 0.3)))
	tick(t, virtual, StartTime+10, 1.09000, 1.09010)
	require.Equal(t, Int(1), virtual.PositionsTotal())
	require.True(t, virtual.HistorySelect(0, StartTime+10))
	ticket := virtual.HistoryDealGetTicket(virtual.HistoryDealsTotal() - 1)
	require.Equal(t, Long(metatrader5.DealReasonSo),
		virtual.HistoryDealGetInteger(ticket, metatrader5.DealReason))
}

func TestTick_Swap(t *testing.T) {
	virtual, err := New(Config{Balance: 10000})
	require.NoError(t, err)
	spec := DefaultSymbol(TestSymbol)
	spec.SwapMode, spec.SwapLong, spec.SwapShort = metatrader5.SymbolSwapModePoints, -5, 2
	require.NoError(t, virtual.AddSymbol(spec))
	monday := Datetime(StartTime + 4*DaySeconds)
	tick(t, virtual, monday, 1.10000, 1.10010)
	requireRetcode(t, metatrader5.TradeRetcodeDone, send(t, virtual, marketRequest(true, 1)))
	tick(t, virtual, monday+DaySeconds, 1.10000, 1.10010)
	require.True(t, virtual.PositionSelect(TestSymbol))
	require.InDelta(t, -5, float64(virtual.PositionGetDouble(metatrader5.PositionSwap)), 1e-6)
	tick(t, virtual, monday+2*DaySeconds, 1.10000, 1.10010)
	tick(t, virtual, monday+3*DaySeconds, 1.10000, 1.10010)
	require.True(t, virtual.PositionSelect(TestSymbol))
	require.InDelta(t, -25, float64(virtual.PositionGetDouble(metatrader5.PositionSwap)), 1e-6)
	result := send(t, virtual, marketRequest(false, 1))
	require.True(t, virtual.HistoryDealSelect(result.Deal))
	require.InDelta(t, -25, float64(virtual.HistoryDealGetDouble(result.Deal, metatrader5.DealSwap)),
		1e-6)
}

func (self *recorder) OnTradeTransaction(trans *MqlTradeTransaction, request *MqlTradeRequest,
	result *MqlTradeResult) {
	self.types = append(self.types, trans.Type)
}

func (self *recorder) OnTrade() {
	self.trades++
}
