package metatrader5

import "orion.io/tools/metabox/pkg/market/quote"

// NOTE: Declarations follow ports/mql5/include/mql5book.mqh; descriptions are there.
// NOTE: Enumerations without values in the book keep the book order, not real numbers.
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

const (
	CharMin         = -128
	CharMax         = 127
	UcharMax        = 255
	ShortMin        = -32768
	ShortMax        = 32767
	UshortMax       = 65535
	IntMin          = -2147483648
	IntMax          = 2147483647
	UintMax         = 4294967295
	LongMin         = -9223372036854775807 - 1
	LongMax         = 9223372036854775807
	UlongMax        = Ulong(18446744073709551615)
	FltMin          = 1.175494351e-38
	FltMax          = 3.402823466e+38
	FltEpsilon      = 1.192092896e-07
	FltDig          = 6
	FltMantDig      = 24
	DblMin          = 2.2250738585072014e-308
	DblMax          = 1.7976931348623158e+308
	DblEpsilon      = 2.2204460492503131e-016
	DblDig          = 15
	DblMantDig      = 53
	ME              = 2.71828182845904523536
	MLog2e          = 1.44269504088896340736
	MLog10e         = 0.434294481903251827651
	MLn2            = 0.693147180559945309417
	MLn10           = 2.30258509299404568402
	MPi             = 3.14159265358979323846
	MPi2            = 1.57079632679489661923
	MPi4            = 0.785398163397448309616
	M1Pi            = 0.318309886183790671538
	M2Pi            = 0.636619772367581343076
	M2Sqrtpi        = 1.12837916709551257390
	MSqrt2          = 1.41421356237309504880
	MSqrt12         = 0.707106781186547524401
	ChartsMax       = 100
	ClrNone         = Color(-1)
	EmptyValue      = DblMax
	InvalidHandle   = -1
	WholeArray      = -1
	WrongValue      = -1
	IsDebugMode     = 0
	IsProfileMode   = 0
	ClrBlack        = Color(0x000000)
	ClrWhite        = Color(0xFFFFFF)
	ClrRed          = Color(0x0000FF)
	ClrGreen        = Color(0x008000)
	ClrBlue         = Color(0xFF0000)
	ClrYellow       = Color(0x00FFFF)
	ClrAqua         = Color(0xFFFF00)
	ClrCyan         = Color(0xFFFF00)
	ClrFuchsia      = Color(0xFF00FF)
	ClrMagenta      = Color(0xFF00FF)
	ClrGray         = Color(0x808080)
	ClrSilver       = Color(0xC0C0C0)
	ClrLightGray    = Color(0xD3D3D3)
	ClrAzure        = Color(0xFFFFF0)
	ClrLightCyan    = Color(0xFFFFE0)
	ClrOrange       = Color(0x00A5FF)
	ClrOrangeRed    = Color(0x0045FF)
	ClrChocolate    = Color(0x1E69D2)
	ClrDeepSkyBlue  = Color(0xFFBF00)
	ClrDodgerBlue   = Color(0xFF901E)
	ClrMediumOrchid = Color(0xD355BA)
)

const (
	InitSucceeded EnumInitRetcode = iota
	InitFailed
	InitParametersIncorrect
	InitAgentNotSuitable
)

const (
	OrderStateStarted EnumOrderState = iota
	OrderStatePlaced
	OrderStateCanceled
	OrderStatePartial
	OrderStateFilled
	OrderStateRejected
	OrderStateExpired
	OrderStateRequestAdd
	OrderStateRequestModify
	OrderStateRequestCancel
)

const (
	DealTypeBuy EnumDealType = iota
	DealTypeSell
	DealTypeBalance
	DealTypeCredit
	DealTypeCharge
	DealTypeCorrection
	DealTypeBonus
	DealTypeCommission
	DealTypeCommissionDaily
	DealTypeCommissionMonthly
	DealTypeCommissionAgentDaily
	DealTypeCommissionAgentMonthly
	DealTypeInterest
	DealTypeBuyCanceled
	DealTypeSellCanceled
	DealDividend
	DealDividendFranked
	DealTax
)

const (
	TradeTransactionOrderAdd EnumTradeTransactionType = iota
	TradeTransactionOrderUpdate
	TradeTransactionOrderDelete
	TradeTransactionDealAdd
	TradeTransactionDealUpdate
	TradeTransactionDealDelete
	TradeTransactionHistoryAdd
	TradeTransactionHistoryUpdate
	TradeTransactionHistoryDelete
	TradeTransactionPosition
	TradeTransactionRequest
)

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
