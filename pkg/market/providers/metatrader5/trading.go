package metatrader5

type EnumTradeRequestActions Int
type EnumOrderType Int
type EnumOrderTypeFilling Int
type EnumOrderTypeTime Int
type EnumOrderPropertyInteger Int
type EnumOrderPropertyDouble Int
type EnumOrderPropertyString Int
type EnumOrderReason Int
type EnumPositionPropertyInteger Int
type EnumPositionPropertyDouble Int
type EnumPositionPropertyString Int
type EnumPositionType Int
type EnumPositionReason Int
type EnumDealPropertyInteger Int
type EnumDealPropertyDouble Int
type EnumDealPropertyString Int
type EnumDealEntry Int
type EnumDealReason Int
type EnumTradeRetcodes Int

type MqlTradeRequest struct {
	Action      EnumTradeRequestActions
	Magic       Ulong
	Order       Ulong
	Symbol      string
	Volume      Double
	Price       Double
	Stoplimit   Double
	Sl          Double
	Tp          Double
	Deviation   Ulong
	Type        EnumOrderType
	TypeFilling EnumOrderTypeFilling
	TypeTime    EnumOrderTypeTime
	Expiration  Datetime
	Comment     string
	Position    Ulong
	PositionBy  Ulong
}

type MqlTradeCheckResult struct {
	Retcode     Uint
	Balance     Double
	Equity      Double
	Profit      Double
	Margin      Double
	MarginFree  Double
	MarginLevel Double
	Comment     string
}

type MqlTradeResult struct {
	Retcode         Uint
	Deal            Ulong
	Order           Ulong
	Volume          Double
	Price           Double
	Bid             Double
	Ask             Double
	Comment         string
	RequestId       Uint
	RetcodeExternal Uint
}

type Trading interface {
	OrderCalcMargin(action EnumOrderType, symbol string, volume, price Double, margin *Double) bool
	OrderCalcProfit(action EnumOrderType, symbol string, volume, openPrice, closePrice Double,
		profit *Double) bool
	OrderCheck(request *MqlTradeRequest, result *MqlTradeCheckResult) bool
	OrderSend(request *MqlTradeRequest, result *MqlTradeResult) bool
	OrderSendAsync(request *MqlTradeRequest, result *MqlTradeResult) bool
	OrdersTotal() Int
	OrderGetTicket(index Uint) Ulong
	OrderSelect(ticket Ulong) bool
	OrderGetInteger(property EnumOrderPropertyInteger) Long
	OrderGetIntegerValue(property EnumOrderPropertyInteger, value *Long) bool
	OrderGetDouble(property EnumOrderPropertyDouble) Double
	OrderGetDoubleValue(property EnumOrderPropertyDouble, value *Double) bool
	OrderGetString(property EnumOrderPropertyString) string
	OrderGetStringValue(property EnumOrderPropertyString, value *string) bool
	PositionsTotal() Int
	PositionGetSymbol(index Int) string
	PositionGetTicket(index Int) Ulong
	PositionSelect(symbol string) bool
	PositionSelectByTicket(ticket Ulong) bool
	PositionGetInteger(property EnumPositionPropertyInteger) Long
	PositionGetIntegerValue(property EnumPositionPropertyInteger, value *Long) bool
	PositionGetDouble(property EnumPositionPropertyDouble) Double
	PositionGetDoubleValue(property EnumPositionPropertyDouble, value *Double) bool
	PositionGetString(property EnumPositionPropertyString) string
	PositionGetStringValue(property EnumPositionPropertyString, value *string) bool
	HistorySelect(from, to Datetime) bool
	HistorySelectByPosition(positionID Ulong) bool
	HistoryOrderSelect(ticket Ulong) bool
	HistoryDealSelect(ticket Ulong) bool
	HistoryOrdersTotal() Int
	HistoryOrderGetTicket(index Int) Ulong
	HistoryDealsTotal() Int
	HistoryDealGetTicket(index Int) Ulong
	HistoryOrderGetInteger(ticket Ulong, property EnumOrderPropertyInteger) Long
	HistoryOrderGetIntegerValue(ticket Ulong, property EnumOrderPropertyInteger, value *Long) bool
	HistoryOrderGetDouble(ticket Ulong, property EnumOrderPropertyDouble) Double
	HistoryOrderGetDoubleValue(ticket Ulong, property EnumOrderPropertyDouble, value *Double) bool
	HistoryOrderGetString(ticket Ulong, property EnumOrderPropertyString) string
	HistoryOrderGetStringValue(ticket Ulong, property EnumOrderPropertyString, value *string) bool
	HistoryDealGetInteger(ticket Ulong, property EnumDealPropertyInteger) Long
	HistoryDealGetIntegerValue(ticket Ulong, property EnumDealPropertyInteger, value *Long) bool
	HistoryDealGetDouble(ticket Ulong, property EnumDealPropertyDouble) Double
	HistoryDealGetDoubleValue(ticket Ulong, property EnumDealPropertyDouble, value *Double) bool
	HistoryDealGetString(ticket Ulong, property EnumDealPropertyString) string
	HistoryDealGetStringValue(ticket Ulong, property EnumDealPropertyString, value *string) bool
}

type TradingStub struct{}

const (
	TradeActionDeal EnumTradeRequestActions = iota
	TradeActionPending
	TradeActionSltp
	TradeActionModify
	TradeActionRemove
	TradeActionCloseBy
)

const (
	OrderTypeBuy           EnumOrderType = 0
	OrderTypeSell          EnumOrderType = 1
	OrderTypeBuyLimit      EnumOrderType = 2
	OrderTypeSellLimit     EnumOrderType = 3
	OrderTypeBuyStop       EnumOrderType = 4
	OrderTypeSellStop      EnumOrderType = 5
	OrderTypeBuyStopLimit  EnumOrderType = 6
	OrderTypeSellStopLimit EnumOrderType = 7
	OrderTypeCloseBy       EnumOrderType = 8
)

const (
	OrderFillingFok EnumOrderTypeFilling = iota
	OrderFillingIoc
	OrderFillingBoc
	OrderFillingReturn
)

const (
	OrderTimeGtc          EnumOrderTypeTime = 0
	OrderTimeDay          EnumOrderTypeTime = 1
	OrderTimeSpecified    EnumOrderTypeTime = 2
	OrderTimeSpecifiedDay EnumOrderTypeTime = 3
)

const (
	OrderTicket EnumOrderPropertyInteger = iota
	OrderTimeSetup
	OrderType
	OrderState
	OrderTimeExpiration
	OrderTimeDone
	OrderTimeSetupMsc
	OrderTimeDoneMsc
	OrderTypeFilling
	OrderTypeTime
	OrderMagic
	OrderReason
	OrderPositionId
	OrderPositionById
)

const (
	OrderVolumeInitial EnumOrderPropertyDouble = iota
	OrderVolumeCurrent
	OrderPriceOpen
	OrderSl
	OrderTp
	OrderPriceCurrent
	OrderPriceStoplimit
)

const (
	OrderSymbol EnumOrderPropertyString = iota
	OrderComment
	OrderExternalId
)

const (
	OrderReasonClient EnumOrderReason = iota
	OrderReasonExpert
	OrderReasonMobile
	OrderReasonWeb
	OrderReasonSl
	OrderReasonTp
	OrderReasonSo
)

const (
	PositionTicket EnumPositionPropertyInteger = iota
	PositionTime
	PositionTimeMsc
	PositionTimeUpdate
	PositionTimeUpdateMsc
	PositionType
	PositionMagic
	PositionIdentifier
	PositionReason
)

const (
	PositionVolume EnumPositionPropertyDouble = iota
	PositionPriceOpen
	PositionSl
	PositionTp
	PositionPriceCurrent
	PositionSwap
	PositionProfit
	PositionCommission
)

const (
	PositionSymbol EnumPositionPropertyString = iota
	PositionComment
	PositionExternalId
)

const (
	PositionTypeBuy EnumPositionType = iota
	PositionTypeSell
)

const (
	PositionReasonClient EnumPositionReason = iota
	PositionReasonMobile
	PositionReasonWeb
	PositionReasonExpert
)

const (
	DealTicket EnumDealPropertyInteger = iota
	DealOrder
	DealTime
	DealTimeMsc
	DealType
	DealEntry
	DealMagic
	DealReason
	DealPositionId
)

const (
	DealVolume EnumDealPropertyDouble = iota
	DealPrice
	DealCommission
	DealSwap
	DealProfit
	DealFee
	DealSl
	DealTp
)

const (
	DealSymbol EnumDealPropertyString = iota
	DealComment
	DealExternalId
)

const (
	DealEntryIn EnumDealEntry = iota
	DealEntryOut
	DealEntryInout
	DealEntryOutBy
)

const (
	DealReasonClient EnumDealReason = iota
	DealReasonMobile
	DealReasonWeb
	DealReasonExpert
	DealReasonSl
	DealReasonTp
	DealReasonSo
	DealReasonRollover
	DealReasonVmargin
	DealReasonSplit
	DealReasonCorporateAction
)

const (
	TradeRetcodeRequote            EnumTradeRetcodes = 10004
	TradeRetcodeReject             EnumTradeRetcodes = 10006
	TradeRetcodeCancel             EnumTradeRetcodes = 10007
	TradeRetcodePlaced             EnumTradeRetcodes = 10008
	TradeRetcodeDone               EnumTradeRetcodes = 10009
	TradeRetcodeDonePartial        EnumTradeRetcodes = 10010
	TradeRetcodeError              EnumTradeRetcodes = 10011
	TradeRetcodeTimeout            EnumTradeRetcodes = 10012
	TradeRetcodeInvalid            EnumTradeRetcodes = 10013
	TradeRetcodeInvalidVolume      EnumTradeRetcodes = 10014
	TradeRetcodeInvalidPrice       EnumTradeRetcodes = 10015
	TradeRetcodeInvalidStops       EnumTradeRetcodes = 10016
	TradeRetcodeTradeDisabled      EnumTradeRetcodes = 10017
	TradeRetcodeMarketClosed       EnumTradeRetcodes = 10018
	TradeRetcodeNoMoney            EnumTradeRetcodes = 10019
	TradeRetcodePriceChanged       EnumTradeRetcodes = 10020
	TradeRetcodePriceOff           EnumTradeRetcodes = 10021
	TradeRetcodeInvalidExpiration  EnumTradeRetcodes = 10022
	TradeRetcodeOrderChanged       EnumTradeRetcodes = 10023
	TradeRetcodeTooManyRequests    EnumTradeRetcodes = 10024
	TradeRetcodeNoChanges          EnumTradeRetcodes = 10025
	TradeRetcodeServerDisablesAt   EnumTradeRetcodes = 10026
	TradeRetcodeClientDisablesAt   EnumTradeRetcodes = 10027
	TradeRetcodeLocked             EnumTradeRetcodes = 10028
	TradeRetcodeFrozen             EnumTradeRetcodes = 10029
	TradeRetcodeInvalidFill        EnumTradeRetcodes = 10030
	TradeRetcodeConnection         EnumTradeRetcodes = 10031
	TradeRetcodeOnlyReal           EnumTradeRetcodes = 10032
	TradeRetcodeLimitOrders        EnumTradeRetcodes = 10033
	TradeRetcodeLimitVolume        EnumTradeRetcodes = 10034
	TradeRetcodeInvalidOrder       EnumTradeRetcodes = 10035
	TradeRetcodePositionClosed     EnumTradeRetcodes = 10036
	TradeRetcodeInvalidCloseVolume EnumTradeRetcodes = 10038
	TradeRetcodeCloseOrderExist    EnumTradeRetcodes = 10039
	TradeRetcodeLimitPositions     EnumTradeRetcodes = 10040
	TradeRetcodeRejectCancel       EnumTradeRetcodes = 10041
	TradeRetcodeLongOnly           EnumTradeRetcodes = 10042
	TradeRetcodeShortOnly          EnumTradeRetcodes = 10043
	TradeRetcodeCloseOnly          EnumTradeRetcodes = 10044
	TradeRetcodeFifoClose          EnumTradeRetcodes = 10045
	TradeRetcodeHedgeProhibited    EnumTradeRetcodes = 10046
)

var _ Trading = TradingStub{}

func (self TradingStub) OrderCalcMargin(action EnumOrderType, symbol string, volume, price Double,
	margin *Double) bool {
	panic("metatrader5.Trading.OrderCalcMargin is not implemented")
}

func (self TradingStub) OrderCalcProfit(action EnumOrderType, symbol string,
	volume, openPrice, closePrice Double, profit *Double) bool {
	panic("metatrader5.Trading.OrderCalcProfit is not implemented")
}

func (self TradingStub) OrderCheck(request *MqlTradeRequest, result *MqlTradeCheckResult) bool {
	panic("metatrader5.Trading.OrderCheck is not implemented")
}

func (self TradingStub) OrderSend(request *MqlTradeRequest, result *MqlTradeResult) bool {
	panic("metatrader5.Trading.OrderSend is not implemented")
}

func (self TradingStub) OrderSendAsync(request *MqlTradeRequest, result *MqlTradeResult) bool {
	panic("metatrader5.Trading.OrderSendAsync is not implemented")
}

func (self TradingStub) OrdersTotal() Int {
	panic("metatrader5.Trading.OrdersTotal is not implemented")
}

func (self TradingStub) OrderGetTicket(index Uint) Ulong {
	panic("metatrader5.Trading.OrderGetTicket is not implemented")
}

func (self TradingStub) OrderSelect(ticket Ulong) bool {
	panic("metatrader5.Trading.OrderSelect is not implemented")
}

func (self TradingStub) OrderGetInteger(property EnumOrderPropertyInteger) Long {
	panic("metatrader5.Trading.OrderGetInteger is not implemented")
}

func (self TradingStub) OrderGetIntegerValue(property EnumOrderPropertyInteger, value *Long) bool {
	panic("metatrader5.Trading.OrderGetIntegerValue is not implemented")
}

func (self TradingStub) OrderGetDouble(property EnumOrderPropertyDouble) Double {
	panic("metatrader5.Trading.OrderGetDouble is not implemented")
}

func (self TradingStub) OrderGetDoubleValue(property EnumOrderPropertyDouble, value *Double) bool {
	panic("metatrader5.Trading.OrderGetDoubleValue is not implemented")
}

func (self TradingStub) OrderGetString(property EnumOrderPropertyString) string {
	panic("metatrader5.Trading.OrderGetString is not implemented")
}

func (self TradingStub) OrderGetStringValue(property EnumOrderPropertyString, value *string) bool {
	panic("metatrader5.Trading.OrderGetStringValue is not implemented")
}

func (self TradingStub) PositionsTotal() Int {
	panic("metatrader5.Trading.PositionsTotal is not implemented")
}

func (self TradingStub) PositionGetSymbol(index Int) string {
	panic("metatrader5.Trading.PositionGetSymbol is not implemented")
}

func (self TradingStub) PositionGetTicket(index Int) Ulong {
	panic("metatrader5.Trading.PositionGetTicket is not implemented")
}

func (self TradingStub) PositionSelect(symbol string) bool {
	panic("metatrader5.Trading.PositionSelect is not implemented")
}

func (self TradingStub) PositionSelectByTicket(ticket Ulong) bool {
	panic("metatrader5.Trading.PositionSelectByTicket is not implemented")
}

func (self TradingStub) PositionGetInteger(property EnumPositionPropertyInteger) Long {
	panic("metatrader5.Trading.PositionGetInteger is not implemented")
}

func (self TradingStub) PositionGetIntegerValue(property EnumPositionPropertyInteger,
	value *Long) bool {
	panic("metatrader5.Trading.PositionGetIntegerValue is not implemented")
}

func (self TradingStub) PositionGetDouble(property EnumPositionPropertyDouble) Double {
	panic("metatrader5.Trading.PositionGetDouble is not implemented")
}

func (self TradingStub) PositionGetDoubleValue(property EnumPositionPropertyDouble,
	value *Double) bool {
	panic("metatrader5.Trading.PositionGetDoubleValue is not implemented")
}

func (self TradingStub) PositionGetString(property EnumPositionPropertyString) string {
	panic("metatrader5.Trading.PositionGetString is not implemented")
}

func (self TradingStub) PositionGetStringValue(property EnumPositionPropertyString,
	value *string) bool {
	panic("metatrader5.Trading.PositionGetStringValue is not implemented")
}

func (self TradingStub) HistorySelect(from, to Datetime) bool {
	panic("metatrader5.Trading.HistorySelect is not implemented")
}

func (self TradingStub) HistorySelectByPosition(positionID Ulong) bool {
	panic("metatrader5.Trading.HistorySelectByPosition is not implemented")
}

func (self TradingStub) HistoryOrderSelect(ticket Ulong) bool {
	panic("metatrader5.Trading.HistoryOrderSelect is not implemented")
}

func (self TradingStub) HistoryDealSelect(ticket Ulong) bool {
	panic("metatrader5.Trading.HistoryDealSelect is not implemented")
}

func (self TradingStub) HistoryOrdersTotal() Int {
	panic("metatrader5.Trading.HistoryOrdersTotal is not implemented")
}

func (self TradingStub) HistoryOrderGetTicket(index Int) Ulong {
	panic("metatrader5.Trading.HistoryOrderGetTicket is not implemented")
}

func (self TradingStub) HistoryDealsTotal() Int {
	panic("metatrader5.Trading.HistoryDealsTotal is not implemented")
}

func (self TradingStub) HistoryDealGetTicket(index Int) Ulong {
	panic("metatrader5.Trading.HistoryDealGetTicket is not implemented")
}

func (self TradingStub) HistoryOrderGetInteger(ticket Ulong,
	property EnumOrderPropertyInteger) Long {
	panic("metatrader5.Trading.HistoryOrderGetInteger is not implemented")
}

func (self TradingStub) HistoryOrderGetIntegerValue(ticket Ulong, property EnumOrderPropertyInteger,
	value *Long) bool {
	panic("metatrader5.Trading.HistoryOrderGetIntegerValue is not implemented")
}

func (self TradingStub) HistoryOrderGetDouble(ticket Ulong,
	property EnumOrderPropertyDouble) Double {
	panic("metatrader5.Trading.HistoryOrderGetDouble is not implemented")
}

func (self TradingStub) HistoryOrderGetDoubleValue(ticket Ulong, property EnumOrderPropertyDouble,
	value *Double) bool {
	panic("metatrader5.Trading.HistoryOrderGetDoubleValue is not implemented")
}

func (self TradingStub) HistoryOrderGetString(ticket Ulong,
	property EnumOrderPropertyString) string {
	panic("metatrader5.Trading.HistoryOrderGetString is not implemented")
}

func (self TradingStub) HistoryOrderGetStringValue(ticket Ulong, property EnumOrderPropertyString,
	value *string) bool {
	panic("metatrader5.Trading.HistoryOrderGetStringValue is not implemented")
}

func (self TradingStub) HistoryDealGetInteger(ticket Ulong, property EnumDealPropertyInteger) Long {
	panic("metatrader5.Trading.HistoryDealGetInteger is not implemented")
}

func (self TradingStub) HistoryDealGetIntegerValue(ticket Ulong, property EnumDealPropertyInteger,
	value *Long) bool {
	panic("metatrader5.Trading.HistoryDealGetIntegerValue is not implemented")
}

func (self TradingStub) HistoryDealGetDouble(ticket Ulong, property EnumDealPropertyDouble) Double {
	panic("metatrader5.Trading.HistoryDealGetDouble is not implemented")
}

func (self TradingStub) HistoryDealGetDoubleValue(ticket Ulong, property EnumDealPropertyDouble,
	value *Double) bool {
	panic("metatrader5.Trading.HistoryDealGetDoubleValue is not implemented")
}

func (self TradingStub) HistoryDealGetString(ticket Ulong, property EnumDealPropertyString) string {
	panic("metatrader5.Trading.HistoryDealGetString is not implemented")
}

func (self TradingStub) HistoryDealGetStringValue(ticket Ulong, property EnumDealPropertyString,
	value *string) bool {
	panic("metatrader5.Trading.HistoryDealGetStringValue is not implemented")
}
