package metatrader5

import "orion.io/tools/metabox/pkg/market/quote"

// NOTE: Declarations follow ports/mql5/include/mql5book.mqh; descriptions are there.
// NOTE: Constants with real values are in constants.go, exported by experts/metabox/constants.mq5.
type Char int8
type Uchar uint8
type Short int16
type Ushort uint16
type Int = quote.Int
type Uint uint32
type Color int32
type Float float32
type Long = quote.Long
type Ulong uint64
type Datetime = quote.Datetime
type Double = quote.Double
type Complex complex128
type MqlRates = quote.MqlRate

type EnumInitRetcode Int
type EnumOrderState Int
type EnumDealType Int
type EnumTradeTransactionType Int

type MqlTradeTransaction struct {
	Deal           Ulong
	Order          Ulong
	Symbol         string
	Type           EnumTradeTransactionType
	OrderType      EnumOrderType
	OrderState     EnumOrderState
	DealType       EnumDealType
	TimeType       EnumOrderTypeTime
	TimeExpiration Datetime
	Price          Double
	PriceTrigger   Double
	PriceSl        Double
	PriceTp        Double
	Volume         Double
	Position       Ulong
	PositionBy     Ulong
}

type Scalar interface {
	Double | Float | Complex
}

type API interface {
	Pointers
	Conversions
	Strings
	Arrays
	Math
	Files
	GlobalVariables
	Time
	Interaction
	Environment
	Execution
	Timeseries
	CustomIndicators
	Indicators
	Timer
	Charts
	Objects
	ChartEvents
	Symbols
	MarketBook
	Account
	Trading
	Tester
	Resources
	CustomSymbols
	Calendar
	Cryptography
	Network
	Database
	OpenCL
}

type Handler interface {
	OnInit() Int
	OnDeinit(reason Int)
	OnStart()
	OnTick()
	OnCalculateArray(ratesTotal, prevCalculated, begin Int, data []Double) Int
	OnCalculate(ratesTotal, prevCalculated Int, time []Datetime, open, high, low, close []Double,
		tickVolume, volume []Long, spread []Int) Int
	OnTimer()
	OnChartEvent(event Int, lparam Long, dparam Double, sparam string)
	OnBookEvent(symbol string)
	OnTrade()
	OnTradeTransaction(trans *MqlTradeTransaction, request *MqlTradeRequest, result *MqlTradeResult)
	OnTester() Double
	OnTesterInit() Int
	OnTesterPass()
	OnTesterDeinit()
}

type APIStub struct {
	PointersStub
	ConversionsStub
	StringsStub
	ArraysStub
	MathStub
	FilesStub
	GlobalVariablesStub
	TimeStub
	InteractionStub
	EnvironmentStub
	ExecutionStub
	TimeseriesStub
	CustomIndicatorsStub
	IndicatorsStub
	TimerStub
	ChartsStub
	ObjectsStub
	ChartEventsStub
	SymbolsStub
	MarketBookStub
	AccountStub
	TradingStub
	TesterStub
	ResourcesStub
	CustomSymbolsStub
	CalendarStub
	CryptographyStub
	NetworkStub
	DatabaseStub
	OpenCLStub
}

type HandlerStub struct{}

var (
	_ API     = APIStub{}
	_ Handler = HandlerStub{}
)

func (self HandlerStub) OnInit() Int {
	panic("metatrader5.Handler.OnInit is not implemented")
}

func (self HandlerStub) OnDeinit(reason Int) {
	panic("metatrader5.Handler.OnDeinit is not implemented")
}

func (self HandlerStub) OnStart() {
	panic("metatrader5.Handler.OnStart is not implemented")
}

func (self HandlerStub) OnTick() {
	panic("metatrader5.Handler.OnTick is not implemented")
}

func (self HandlerStub) OnCalculateArray(ratesTotal, prevCalculated, begin Int, data []Double) Int {
	panic("metatrader5.Handler.OnCalculateArray is not implemented")
}

func (self HandlerStub) OnCalculate(ratesTotal, prevCalculated Int, time []Datetime,
	open, high, low, close []Double, tickVolume, volume []Long, spread []Int) Int {
	panic("metatrader5.Handler.OnCalculate is not implemented")
}

func (self HandlerStub) OnTimer() {
	panic("metatrader5.Handler.OnTimer is not implemented")
}

func (self HandlerStub) OnChartEvent(event Int, lparam Long, dparam Double, sparam string) {
	panic("metatrader5.Handler.OnChartEvent is not implemented")
}

func (self HandlerStub) OnBookEvent(symbol string) {
	panic("metatrader5.Handler.OnBookEvent is not implemented")
}

func (self HandlerStub) OnTrade() {
	panic("metatrader5.Handler.OnTrade is not implemented")
}

func (self HandlerStub) OnTradeTransaction(trans *MqlTradeTransaction, request *MqlTradeRequest,
	result *MqlTradeResult) {
	panic("metatrader5.Handler.OnTradeTransaction is not implemented")
}

func (self HandlerStub) OnTester() Double {
	panic("metatrader5.Handler.OnTester is not implemented")
}

func (self HandlerStub) OnTesterInit() Int {
	panic("metatrader5.Handler.OnTesterInit is not implemented")
}

func (self HandlerStub) OnTesterPass() {
	panic("metatrader5.Handler.OnTesterPass is not implemented")
}

func (self HandlerStub) OnTesterDeinit() {
	panic("metatrader5.Handler.OnTesterDeinit is not implemented")
}
