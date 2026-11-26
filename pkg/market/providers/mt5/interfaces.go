package mt5

import "orion.io/tools/metabox/pkg/market/providers/mt5/types"

type API interface {
	types.Pointers
	types.Conversions
	types.Strings
	types.Arrays
	types.Math
	types.Files
	types.GlobalVariables
	types.Time
	types.Interaction
	types.Environment
	types.Execution
	types.Timeseries
	types.CustomIndicators
	types.Indicators
	types.Timer
	types.Charts
	types.Objects
	types.ChartEvents
	types.Symbols
	types.MarketBook
	types.Account
	types.Trading
	types.Tester
	types.Resources
	types.CustomSymbols
	types.Calendar
	types.Cryptography
	types.Network
	types.Database
	types.OpenCL
}

type Handler interface {
	OnInit() types.Int
	OnDeinit(reason types.Int)
	OnStart()
	OnTick()
	OnCalculateArray(ratesTotal, prevCalculated, begin types.Int, data []types.Double) types.Int
	OnCalculate(ratesTotal, prevCalculated types.Int, time []types.Datetime,
		open, high, low, close []types.Double, tickVolume, volume []types.Long,
		spread []types.Int) types.Int
	OnTimer()
	OnChartEvent(event types.Int, lparam types.Long, dparam types.Double, sparam string)
	OnBookEvent(symbol string)
	OnTrade()
	OnTradeTransaction(trans *types.MqlTradeTransaction, request *types.MqlTradeRequest,
		result *types.MqlTradeResult)
	OnTester() types.Double
	OnTesterInit() types.Int
	OnTesterPass()
	OnTesterDeinit()
}

type APIStub struct {
	types.PointersStub
	types.ConversionsStub
	types.StringsStub
	types.ArraysStub
	types.MathStub
	types.FilesStub
	types.GlobalVariablesStub
	types.TimeStub
	types.InteractionStub
	types.EnvironmentStub
	types.ExecutionStub
	types.TimeseriesStub
	types.CustomIndicatorsStub
	types.IndicatorsStub
	types.TimerStub
	types.ChartsStub
	types.ObjectsStub
	types.ChartEventsStub
	types.SymbolsStub
	types.MarketBookStub
	types.AccountStub
	types.TradingStub
	types.TesterStub
	types.ResourcesStub
	types.CustomSymbolsStub
	types.CalendarStub
	types.CryptographyStub
	types.NetworkStub
	types.DatabaseStub
	types.OpenCLStub
}

type HandlerStub struct{}

var (
	_ API     = APIStub{}
	_ Handler = HandlerStub{}
)

func (self HandlerStub) OnInit() types.Int {
	panic("mt5.Handler.OnInit is not implemented")
}

func (self HandlerStub) OnDeinit(reason types.Int) {
	panic("mt5.Handler.OnDeinit is not implemented")
}

func (self HandlerStub) OnStart() {
	panic("mt5.Handler.OnStart is not implemented")
}

func (self HandlerStub) OnTick() {
	panic("mt5.Handler.OnTick is not implemented")
}

func (self HandlerStub) OnCalculateArray(ratesTotal, prevCalculated, begin types.Int,
	data []types.Double) types.Int {
	panic("mt5.Handler.OnCalculateArray is not implemented")
}

func (self HandlerStub) OnCalculate(ratesTotal, prevCalculated types.Int, time []types.Datetime,
	open, high, low, close []types.Double, tickVolume, volume []types.Long,
	spread []types.Int) types.Int {
	panic("mt5.Handler.OnCalculate is not implemented")
}

func (self HandlerStub) OnTimer() {
	panic("mt5.Handler.OnTimer is not implemented")
}

func (self HandlerStub) OnChartEvent(event types.Int, lparam types.Long, dparam types.Double,
	sparam string) {
	panic("mt5.Handler.OnChartEvent is not implemented")
}

func (self HandlerStub) OnBookEvent(symbol string) {
	panic("mt5.Handler.OnBookEvent is not implemented")
}

func (self HandlerStub) OnTrade() {
	panic("mt5.Handler.OnTrade is not implemented")
}

func (self HandlerStub) OnTradeTransaction(trans *types.MqlTradeTransaction,
	request *types.MqlTradeRequest, result *types.MqlTradeResult) {
	panic("mt5.Handler.OnTradeTransaction is not implemented")
}

func (self HandlerStub) OnTester() types.Double {
	panic("mt5.Handler.OnTester is not implemented")
}

func (self HandlerStub) OnTesterInit() types.Int {
	panic("mt5.Handler.OnTesterInit is not implemented")
}

func (self HandlerStub) OnTesterPass() {
	panic("mt5.Handler.OnTesterPass is not implemented")
}

func (self HandlerStub) OnTesterDeinit() {
	panic("mt5.Handler.OnTesterDeinit is not implemented")
}
