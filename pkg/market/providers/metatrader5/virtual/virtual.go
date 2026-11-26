package virtual

import (
	"errors"
	"fmt"
	"math"
	"slices"

	"orion.io/tools/metabox/pkg/market/providers/metatrader5"
)

type Config struct {
	Login          Long
	Name           string
	Server         string
	Company        string
	Currency       string
	CurrencyDigits Int
	Balance        Double
	Credit         Double
	Leverage       Long
	TradeMode      metatrader5.EnumAccountTradeMode
	MarginMode     metatrader5.EnumAccountMarginMode
	StopoutMode    metatrader5.EnumAccountStopoutMode
	MarginCall     Double
	StopOut        Double
	LimitOrders    Int
	FifoClose      bool
	Capacity       int
}

// NOTE: MarginRates are initial margin rates by order type (ORDER_TYPE_BUY ... SELL_STOP_LIMIT).
// NOTE: All zero rates mean 1 for market orders and 0 for pending orders.
// NOTE: TickValue is the value of one TickSize move of one lot in the profit currency.
type Symbol struct {
	Name              string
	CurrencyBase      string
	CurrencyProfit    string
	CurrencyMargin    string
	Digits            Int
	Point             Double
	TickSize          Double
	TickValue         Double
	ContractSize      Double
	VolumeMin         Double
	VolumeMax         Double
	VolumeStep        Double
	VolumeLimit       Double
	StopsLevel        Int
	FreezeLevel       Int
	CalcMode          metatrader5.EnumSymbolCalcMode
	TradeMode         metatrader5.EnumSymbolTradeMode
	Execution         metatrader5.EnumSymbolTradeExecution
	FillingMode       metatrader5.EnumSymbolFillingFlags
	ExpirationMode    metatrader5.EnumSymbolExpirationFlags
	OrderMode         metatrader5.EnumSymbolOrderFlags
	MarginInitial     Double
	MarginMaintenance Double
	MarginHedged      Double
	MarginHedgedLeg   bool
	MarginRates       [8]Double
	FaceValue         Double
	AccruedInterest   Double
	Commission        Double
	SwapMode          metatrader5.EnumSymbolSwapMode
	SwapLong          Double
	SwapShort         Double
	SwapTriple        metatrader5.EnumDayOfWeek
}

type Virtual struct {
	metatrader5.APIStub
	config    Config
	markets   []market
	index     map[string]int
	orders    []order
	positions []position
	history   []order
	deals     []deal
	orderIdx  map[Ulong]int
	dealIdx   map[Ulong]int
	ticket    Ulong
	dealID    Ulong
	balance   Double
	credit    Double
	time      Datetime
	timeMsc   Long
	selection selection
	lastError Int
	requestID Uint
	handler   metatrader5.Handler
	events    []event
	changed   bool
}

type market struct {
	spec  Symbol
	tick  MqlTick
	ready bool
	book  []MqlBookInfo
	left  []Double
	taken []Double
}

type order struct {
	ticket         Ulong
	symbol         int
	name           string
	kind           EnumOrderType
	state          EnumOrderState
	filling        metatrader5.EnumOrderTypeFilling
	lifetime       metatrader5.EnumOrderTypeTime
	timeSetup      Datetime
	timeExpiration Datetime
	timeDone       Datetime
	setupMsc       Long
	doneMsc        Long
	magic          Ulong
	reason         EnumOrderReason
	positionID     Ulong
	positionByID   Ulong
	volumeInitial  Double
	volumeCurrent  Double
	priceOpen      Double
	sl             Double
	tp             Double
	priceStoplimit Double
	comment        string
	mark           uint64
}

type position struct {
	ticket     Ulong
	identifier Ulong
	symbol     int
	name       string
	buy        bool
	time       Datetime
	timeMsc    Long
	timeUpdate Datetime
	updateMsc  Long
	magic      Ulong
	reason     metatrader5.EnumPositionReason
	volume     Double
	priceOpen  Double
	sl         Double
	tp         Double
	price      Double
	swap       Double
	profit     Double
	comment    string
}

type deal struct {
	ticket     Ulong
	order      Ulong
	symbol     int
	name       string
	time       Datetime
	timeMsc    Long
	kind       metatrader5.EnumDealType
	entry      metatrader5.EnumDealEntry
	magic      Ulong
	reason     EnumDealReason
	positionID Ulong
	volume     Double
	price      Double
	commission Double
	swap       Double
	profit     Double
	sl         Double
	tp         Double
	comment    string
	mark       uint64
}

type selection struct {
	orderSelected    bool
	positionSelected bool
	order            order
	position         position
	ordersMark       uint64
	dealsMark        uint64
	orders           []int
	deals            []int
}

type event struct {
	transaction MqlTradeTransaction
	request     MqlTradeRequest
	result      MqlTradeResult
}

const (
	DaySeconds   = 24 * 60 * 60
	EpochWeekday = 4
	Epsilon      = 1e-8
)

var _ metatrader5.API = &Virtual{}

func New(config Config) (*Virtual, error) {
	if config.Currency == "" {
		config.Currency = "USD"
	}
	if config.CurrencyDigits == 0 {
		config.CurrencyDigits = 2
	}
	if config.Leverage == 0 {
		config.Leverage = 100
	}
	if config.Capacity == 0 {
		config.Capacity = 1024
	}
	if config.MarginCall == 0 && config.StopOut == 0 &&
		config.StopoutMode == metatrader5.AccountStopoutModePercent {
		config.MarginCall, config.StopOut = 100, 50
	}
	if config.Leverage < 0 {
		return nil, fmt.Errorf("invalid leverage (%v)", config.Leverage)
	} else if config.Capacity < 0 {
		return nil, fmt.Errorf("invalid capacity (%v)", config.Capacity)
	}
	capacity := config.Capacity
	result := &Virtual{config: config, index: make(map[string]int),
		orders: make([]order, 0, capacity), positions: make([]position, 0, capacity),
		history: make([]order, 0, capacity), deals: make([]deal, 0, capacity),
		orderIdx: make(map[Ulong]int, capacity), dealIdx: make(map[Ulong]int, capacity),
		events: make([]event, 0, capacity), credit: config.Credit}
	result.selection.orders = make([]int, 0, capacity)
	result.selection.deals = make([]int, 0, capacity)
	if config.Balance != 0 {
		if err := result.Deposit(config.Balance, "initial deposit"); err != nil {
			return nil, fmt.Errorf("failed to deposit initial balance: %w", err)
		}
	}
	return result, nil
}

func DefaultSymbol(name string) Symbol {
	result := Symbol{Name: name, Digits: 5, ContractSize: 100000, VolumeMin: 0.01,
		VolumeMax: 100, VolumeStep: 0.01, CalcMode: metatrader5.SymbolCalcModeForex,
		TradeMode: metatrader5.SymbolTradeModeFull, Execution: metatrader5.SymbolTradeExecutionMarket,
		FillingMode: metatrader5.SymbolFillingFok | metatrader5.SymbolFillingIoc,
		ExpirationMode: metatrader5.SymbolExpirationGtc | metatrader5.SymbolExpirationDay |
			metatrader5.SymbolExpirationSpecified | metatrader5.SymbolExpirationSpecifiedDay,
		OrderMode: metatrader5.SymbolOrderMarket | metatrader5.SymbolOrderLimit |
			metatrader5.SymbolOrderStop | metatrader5.SymbolOrderStopLimit |
			metatrader5.SymbolOrderSl | metatrader5.SymbolOrderTp | metatrader5.SymbolOrderCloseby,
		SwapTriple: metatrader5.Wednesday}
	if len(name) == 6 {
		result.CurrencyBase, result.CurrencyProfit = name[:3], name[3:]
	}
	return result
}

func abs(value Double) Double {
	return Double(math.Abs(float64(value)))
}

func round(value Double) Double {
	return Double(math.Round(float64(value)))
}

func aligned(value, step Double) bool {
	ratio := value / step
	return abs(ratio-round(ratio)) <= 1e-6
}

func dealType(buy bool) metatrader5.EnumDealType {
	if buy {
		return metatrader5.DealTypeBuy
	} else {
		return metatrader5.DealTypeSell
	}
}

func orderType(buy bool) EnumOrderType {
	if buy {
		return metatrader5.OrderTypeBuy
	} else {
		return metatrader5.OrderTypeSell
	}
}

func dealReason(reason EnumOrderReason) EnumDealReason {
	switch reason {
	case metatrader5.OrderReasonClient:
		return metatrader5.DealReasonClient
	case metatrader5.OrderReasonMobile:
		return metatrader5.DealReasonMobile
	case metatrader5.OrderReasonWeb:
		return metatrader5.DealReasonWeb
	case metatrader5.OrderReasonSl:
		return metatrader5.DealReasonSl
	case metatrader5.OrderReasonTp:
		return metatrader5.DealReasonTp
	case metatrader5.OrderReasonSo:
		return metatrader5.DealReasonSo
	}
	return metatrader5.DealReasonExpert
}

func positionReason(reason EnumOrderReason) metatrader5.EnumPositionReason {
	switch reason {
	case metatrader5.OrderReasonClient:
		return metatrader5.PositionReasonClient
	case metatrader5.OrderReasonMobile:
		return metatrader5.PositionReasonMobile
	case metatrader5.OrderReasonWeb:
		return metatrader5.PositionReasonWeb
	}
	return metatrader5.PositionReasonExpert
}

func (self *Virtual) AddSymbol(spec Symbol) error {
	if spec.Name == "" {
		return errors.New("virtual.AddSymbol failed: empty symbol name")
	} else if _, ok := self.index[spec.Name]; ok {
		return fmt.Errorf("virtual.AddSymbol failed: symbol '%v' already exists", spec.Name)
	} else if err := self.normalize(&spec); err != nil {
		return fmt.Errorf("virtual.AddSymbol failed for '%v': %w", spec.Name, err)
	}
	self.index[spec.Name] = len(self.markets)
	self.markets = append(self.markets, market{spec: spec})
	return nil
}

func (self *Virtual) Book(symbol string, items []MqlBookInfo) error {
	index, ok := self.index[symbol]
	if !ok {
		return fmt.Errorf("virtual.Book failed: unknown symbol '%v'", symbol)
	}
	market := &self.markets[index]
	market.book = append(market.book[:0], items...)
	market.left, market.taken = market.left[:0], market.taken[:0]
	for _, item := range market.book {
		if item.VolumeReal > 0 {
			market.left = append(market.left, item.VolumeReal)
		} else {
			market.left = append(market.left, Double(item.Volume))
		}
		market.taken = append(market.taken, 0)
	}
	return nil
}

func (self *Virtual) Deposit(amount Double, comment string) error {
	if amount == 0 || math.IsNaN(float64(amount)) || math.IsInf(float64(amount), 0) {
		return fmt.Errorf("virtual.Deposit failed: invalid amount (%v)", amount)
	}
	kind := metatrader5.DealTypeBalance
	self.balance += amount
	self.addDeal(deal{ticket: self.nextDeal(), symbol: -1, time: self.time, timeMsc: self.timeMsc,
		kind: kind, entry: metatrader5.DealEntryIn, reason: metatrader5.DealReasonClient,
		profit: amount, comment: comment})
	return nil
}

func (self *Virtual) SetHandler(handler metatrader5.Handler) {
	self.handler = handler
	self.events = self.events[:0]
}

func (self *Virtual) Now() Datetime {
	return self.time
}

func (self *Virtual) normalize(spec *Symbol) error {
	if spec.Digits < 0 || spec.Digits > 15 {
		return fmt.Errorf("invalid digits (%v)", spec.Digits)
	}
	if spec.Point == 0 {
		spec.Point = Double(math.Pow10(-int(spec.Digits)))
	}
	if spec.TickSize == 0 {
		spec.TickSize = spec.Point
	}
	if spec.ContractSize == 0 {
		spec.ContractSize = 1
	}
	if spec.TickValue == 0 {
		spec.TickValue = spec.TickSize * spec.ContractSize
	}
	if spec.VolumeMin == 0 {
		spec.VolumeMin = 0.01
	}
	if spec.VolumeStep == 0 {
		spec.VolumeStep = spec.VolumeMin
	}
	if spec.VolumeMax == 0 {
		spec.VolumeMax = 100
	}
	if spec.CurrencyProfit == "" {
		spec.CurrencyProfit = self.config.Currency
	}
	if spec.CurrencyMargin == "" {
		switch spec.CalcMode {
		case metatrader5.SymbolCalcModeForex, metatrader5.SymbolCalcModeForexNoLeverage:
			if spec.CurrencyMargin = spec.CurrencyBase; spec.CurrencyMargin == "" {
				spec.CurrencyMargin = spec.CurrencyProfit
			}
		default:
			spec.CurrencyMargin = spec.CurrencyProfit
		}
	}
	if spec.MarginRates == [8]Double{} {
		spec.MarginRates[metatrader5.OrderTypeBuy] = 1
		spec.MarginRates[metatrader5.OrderTypeSell] = 1
	}
	if spec.Point <= 0 || spec.TickSize <= 0 || spec.ContractSize <= 0 || spec.TickValue <= 0 {
		return errors.New("point, tick size, tick value and contract size must be positive")
	} else if spec.VolumeMin <= 0 || spec.VolumeStep <= 0 || spec.VolumeMax < spec.VolumeMin {
		return fmt.Errorf("invalid volume range (%v, %v, %v)",
			spec.VolumeMin, spec.VolumeMax, spec.VolumeStep)
	} else if spec.StopsLevel < 0 || spec.FreezeLevel < 0 {
		return fmt.Errorf("invalid stops (%v) or freeze (%v) level", spec.StopsLevel, spec.FreezeLevel)
	}
	return nil
}

func (self *Virtual) hedging() bool {
	return self.config.MarginMode == metatrader5.AccountMarginModeRetailHedging
}

func (self *Virtual) nextTicket() Ulong {
	self.ticket++
	return self.ticket
}

func (self *Virtual) nextDeal() Ulong {
	self.dealID++
	return self.dealID
}

func (self *Virtual) addDeal(item deal) {
	self.dealIdx[item.ticket] = len(self.deals)
	self.deals = append(self.deals, item)
	self.changed = true
	self.emitDeal(&self.deals[len(self.deals)-1], 0)
}

func (self *Virtual) addHistory(item order) {
	self.orderIdx[item.ticket] = len(self.history)
	self.history = append(self.history, item)
	self.changed = true
	self.emitOrder(metatrader5.TradeTransactionHistoryAdd, &self.history[len(self.history)-1])
}

func (self *Virtual) removeOrder(idx int) order {
	result := self.orders[idx]
	self.orders = slices.Delete(self.orders, idx, idx+1)
	self.changed = true
	return result
}

func (self *Virtual) removePosition(idx int) {
	self.positions = slices.Delete(self.positions, idx, idx+1)
	self.changed = true
}

func (self *Virtual) findOrder(ticket Ulong) int {
	for index := range self.orders {
		if self.orders[index].ticket == ticket {
			return index
		}
	}
	return -1
}

func (self *Virtual) findPosition(ticket Ulong) int {
	for index := range self.positions {
		if self.positions[index].ticket == ticket {
			return index
		}
	}
	return -1
}

func (self *Virtual) symbolPosition(symbol int) int {
	for index := range self.positions {
		if self.positions[index].symbol == symbol {
			return index
		}
	}
	return -1
}

func (self *Virtual) oldest(idx int) bool {
	target := &self.positions[idx]
	for index := range self.positions {
		if position := &self.positions[index]; position.symbol == target.symbol &&
			position.timeMsc < target.timeMsc {
			return false
		}
	}
	return true
}

func (self *Virtual) setError(code metatrader5.EnumRuntimeErrors) {
	self.lastError = Int(code)
}

func (self *market) closePrice(buy bool) Double {
	if buy {
		return self.tick.Bid
	} else {
		return self.tick.Ask
	}
}

func (self *market) openPrice(buy bool) Double {
	if buy {
		return self.tick.Ask
	} else {
		return self.tick.Bid
	}
}

func (self *order) buy() bool {
	switch self.kind {
	case metatrader5.OrderTypeBuy, metatrader5.OrderTypeBuyLimit, metatrader5.OrderTypeBuyStop,
		metatrader5.OrderTypeBuyStopLimit:
		return true
	}
	return false
}

func (self *order) pending() bool {
	return self.kind >= metatrader5.OrderTypeBuyLimit &&
		self.kind <= metatrader5.OrderTypeSellStopLimit
}

func (self *position) kind() metatrader5.EnumPositionType {
	if self.buy {
		return metatrader5.PositionTypeBuy
	} else {
		return metatrader5.PositionTypeSell
	}
}
