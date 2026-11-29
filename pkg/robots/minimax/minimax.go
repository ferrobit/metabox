package minimax

import (
	"fmt"
	"math"

	"orion.io/tools/metabox/pkg/expert"
	"orion.io/tools/metabox/pkg/market/providers/mt5"
	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
	"orion.io/tools/metabox/pkg/robots/robot"
)

type holding struct {
	ticket types.Ulong
	volume types.Double
	buy    bool
}

// NOTE: Minimax trades the turns of the price filtered at the first dip of its Fourier spectrum.
// NOTE: Every few bars it computes the spectrum of the last closed bars, finds the first dip from
// NOTE: the long waves, puts the low-pass filter of the chosen family and order at that period and
// NOTE: buys when the filtered line turns up, sells when it turns down. One position, stop loss.
type minimax struct {
	expert.NilHandler
	symbol    string
	timeframe int64
	magic     types.Ulong
	journal   robot.Journal
	family    Family
	order     int
	harmonics int
	refit     int
	lots      types.Double
	stop      types.Double
	closes    []float64
	window    []float64
	next      int
	filled    int
	spectrum  Spectrum
	filter    Filter
	line      float64
	slope     int
	elapsed   int
	silent    bool
	volume    types.Double
	point     types.Double
	scale     float64
	digits    int
	level     types.Double
	filling   types.EnumOrderTypeFilling
	barStart  int64
	barClose  types.Double
	barOpen   bool
	ready     bool
	tick      types.MqlTick
	request   types.MqlTradeRequest
	result    types.MqlTradeResult
}

const (
	ID            = "minimax"
	MinWindow     = 32
	MaxWindow     = 1 << 16
	PeriodChange  = 0.1
	CommentPrefix = "minimax"
)

var Program = robot.Program{ID: ID, Name: "Minimax", Version: "1.0.0", Style: "Cycles",
	Description: "Finds the first dip of the Fourier spectrum of the last bars (the same spectrum " +
		"as the chart indicator FT), puts a low-pass filter at that period and trades the turns " +
		"of the filtered price: buys when it turns up, sells when it turns down. The filter runs " +
		"forward only, so the line lags. Filter: 0 Bessel, 1 Butterworth, 2 Chebyshev.",
	Inputs: []robot.Input{{Key: "window", Title: "Spectrum window, bars", Value: 512},
		{Key: "harmonics", Title: "Waves", Value: 64},
		{Key: "family", Title: "Filter", Value: 0},
		{Key: "order", Title: "Filter order", Value: 2},
		{Key: "refit", Title: "Refit every N bars", Value: 16},
		{Key: "lots", Title: "Volume, lots", Value: 1},
		{Key: "stop", Title: "Stop loss, points", Value: 300}}}

var (
	_ mt5.Handler   = &minimax{}
	_ expert.Binder = &minimax{}
)

func New(settings robot.Settings) (mt5.Handler, error) {
	inputs := settings.Inputs
	window, harmonics := int(inputs["window"]), int(inputs["harmonics"])
	family, order, refit := Family(inputs["family"]), int(inputs["order"]), int(inputs["refit"])
	if window < MinWindow || window > MaxWindow {
		return nil, fmt.Errorf("invalid window (%v)", inputs["window"])
	} else if harmonics < 2 || harmonics > window/2 {
		return nil, fmt.Errorf("invalid number of waves (%v)", inputs["harmonics"])
	} else if family < FamilyBessel || family > FamilyChebyshev || float64(family) != inputs["family"] {
		return nil, fmt.Errorf("invalid filter (%v)", inputs["family"])
	} else if order < 1 || order > MaxOrder {
		return nil, fmt.Errorf("invalid filter order (%v)", inputs["order"])
	} else if refit < 1 {
		return nil, fmt.Errorf("invalid refit (%v)", inputs["refit"])
	} else if inputs["lots"] <= 0 {
		return nil, fmt.Errorf("invalid volume (%v)", inputs["lots"])
	} else if inputs["stop"] < 0 {
		return nil, fmt.Errorf("invalid stop loss (%v)", inputs["stop"])
	}
	journal := settings.Journal
	if journal == nil {
		journal = robot.NilJournal{}
	}
	return &minimax{symbol: settings.Symbol, timeframe: max(settings.Timeframe, 1),
		magic: settings.Magic, journal: journal, family: family, order: order,
		harmonics: harmonics, refit: refit, lots: types.Double(inputs["lots"]),
		stop: types.Double(inputs["stop"]), closes: make([]float64, window),
		window: make([]float64, window), spectrum: MakeSpectrum(window)}, nil
}

func (self *minimax) OnInit() types.Int {
	self.point = self.SymbolInfoDouble(self.symbol, types.SymbolPoint)
	self.digits = int(self.SymbolInfoInteger(self.symbol, types.SymbolDigits))
	self.scale = math.Pow10(self.digits)
	self.level = types.Double(self.SymbolInfoInteger(self.symbol, types.SymbolTradeStopsLevel))
	minimum := self.SymbolInfoDouble(self.symbol, types.SymbolVolumeMin)
	maximum := self.SymbolInfoDouble(self.symbol, types.SymbolVolumeMax)
	step := self.SymbolInfoDouble(self.symbol, types.SymbolVolumeStep)
	modes := types.EnumSymbolFillingFlags(self.SymbolInfoInteger(self.symbol,
		types.SymbolFillingMode))
	if self.point <= 0 || step <= 0 || minimum <= 0 || maximum < minimum {
		self.journal.Record(robot.LevelError, fmt.Sprintf("symbol %v is not available", self.symbol))
		return types.Int(types.InitFailed)
	}
	self.volume = types.Double(math.Round(float64(self.lots/step))) * step
	self.volume = min(max(self.volume, minimum), maximum)
	switch {
	case modes&types.SymbolFillingFok != 0:
		self.filling = types.OrderFillingFok
	case modes&types.SymbolFillingIoc != 0:
		self.filling = types.OrderFillingIoc
	default:
		self.filling = types.OrderFillingReturn
	}
	self.ready = true
	self.journal.Record(robot.LevelInfo, fmt.Sprintf("started on %v: window %v bars, %v waves, "+
		"filter %v order %v, volume %.2f", self.symbol, len(self.closes), self.harmonics,
		FamilyName(self.family), self.order, float64(self.volume)))
	return types.Int(types.InitSucceeded)
}

func (self *minimax) OnDeinit(reason types.Int) {
	self.ready = false
	self.journal.Record(robot.LevelInfo, fmt.Sprintf("stopped (reason %v)", reason))
}

func (self *minimax) OnTick() {
	if !self.ready || !self.SymbolInfoTick(self.symbol, &self.tick) {
		return
	}
	signal := self.update(int64(self.tick.Time), self.tick.Bid)
	if signal == 0 {
		return
	}
	current, found := self.position()
	if found && current.buy != (signal > 0) {
		found = !self.close(&current)
	}
	if !found {
		self.open(signal > 0)
	}
}

func (self *minimax) update(seconds int64, price types.Double) int {
	start := seconds - seconds%self.timeframe
	if self.barOpen && start == self.barStart {
		self.barClose = price
		return 0
	}
	result := 0
	if self.barOpen {
		result = self.add(float64(self.barClose))
	}
	self.barStart, self.barClose, self.barOpen = start, price, true
	return result
}

// NOTE: add takes the close of a finished bar and returns +1 when the filtered line turns up,
// NOTE: -1 when it turns down and 0 otherwise.
func (self *minimax) add(close float64) int {
	self.closes[self.next] = close
	if self.next++; self.next == len(self.closes) {
		self.next = 0
	}
	if self.filled = min(self.filled+1, len(self.closes)); self.filled < len(self.closes) {
		return 0
	}
	previous := self.slope
	if self.elapsed++; !self.filter.Ready() || self.elapsed >= self.refit {
		self.elapsed = 0
		if !self.fit() {
			return 0
		}
	} else {
		line := self.filter.Step(close)
		self.slope, self.line = direction(line-self.line, self.slope), line
	}
	if previous != 0 && self.slope != previous {
		return self.slope
	}
	return 0
}

// NOTE: fit finds the period of the first dip and runs the filter over the whole window again,
// NOTE: so a new cut-off starts without a jump. The slope of the line is taken from its last step.
func (self *minimax) fit() bool {
	count := copy(self.window, self.closes[self.next:])
	copy(self.window[count:], self.closes[:self.next])
	period, point, found := 0.0, -1, false
	if self.spectrum.Compute(self.window, self.harmonics) {
		period, point, found = self.spectrum.FirstDip()
	}
	if !found || !(period > 2) {
		if !self.silent {
			self.silent = true
			self.journal.Record(robot.LevelWarning, "the spectrum has no dip: no filter, no trades")
		}
		return self.filter.Ready() && self.refilter()
	}
	if self.silent = false; !self.filter.Ready() ||
		math.Abs(period-self.filter.Period()) > self.filter.Period()*PeriodChange {
		if !self.filter.Design(self.family, self.order, period) {
			return false
		}
		self.journal.Record(robot.LevelInfo, fmt.Sprintf("first dip at %.1f waves per window: "+
			"%v filter of order %v at the period of %.1f bars", self.spectrum.Frequency(point),
			FamilyName(self.family), self.order, period))
	}
	return self.refilter()
}

func (self *minimax) refilter() bool {
	self.filter.Reset(self.window[0])
	previous, line := self.window[0], self.window[0]
	for _, value := range self.window {
		previous, line = line, self.filter.Step(value)
	}
	self.slope, self.line = direction(line-previous, self.slope), line
	return true
}

func direction(change float64, fallback int) int {
	if change > 0 {
		return 1
	} else if change < 0 {
		return -1
	}
	return fallback
}

func (self *minimax) position() (holding, bool) {
	for index := range self.PositionsTotal() {
		ticket := self.PositionGetTicket(index)
		if ticket == 0 || self.PositionGetString(types.PositionSymbol) != self.symbol ||
			types.Ulong(self.PositionGetInteger(types.PositionMagic)) != self.magic {
			continue
		}
		return holding{ticket: ticket, volume: self.PositionGetDouble(types.PositionVolume),
			buy: types.EnumPositionType(self.PositionGetInteger(types.PositionType)) ==
				types.PositionTypeBuy}, true
	}
	return holding{}, false
}

func (self *minimax) open(buy bool) bool {
	price, base, side, direction := self.tick.Ask, self.tick.Bid, "buy", types.Double(1)
	kind := types.OrderTypeBuy
	if !buy {
		price, base, side, direction, kind = self.tick.Bid, self.tick.Ask, "sell", -1,
			types.OrderTypeSell
	}
	self.request = types.MqlTradeRequest{Action: types.TradeActionDeal, Magic: self.magic,
		Symbol: self.symbol, Volume: self.volume, Type: kind, TypeFilling: self.filling,
		Comment: CommentPrefix + " " + side}
	if self.stop > 0 {
		self.request.Sl = self.normalize(base - direction*max(self.stop, self.level)*self.point)
	}
	if !self.send() {
		return false
	}
	self.journal.Record(robot.LevelInfo, fmt.Sprintf("%v %.2f %v at %v, sl %v, filter period "+
		"%.1f bars, order #%v", side, float64(self.result.Volume), self.symbol,
		self.format(self.pick(self.result.Price, price)), self.format(self.request.Sl),
		self.filter.Period(), self.result.Order))
	return true
}

func (self *minimax) close(current *holding) bool {
	kind, price := types.OrderTypeSell, self.tick.Bid
	if !current.buy {
		kind, price = types.OrderTypeBuy, self.tick.Ask
	}
	self.request = types.MqlTradeRequest{Action: types.TradeActionDeal, Magic: self.magic,
		Symbol: self.symbol, Volume: current.volume, Type: kind, TypeFilling: self.filling,
		Position: current.ticket, Comment: CommentPrefix + " turn"}
	if !self.send() {
		return false
	}
	self.journal.Record(robot.LevelInfo, fmt.Sprintf("position #%v closed at %v by the turn of "+
		"the filtered price", current.ticket, self.format(self.pick(self.result.Price, price))))
	return true
}

func (self *minimax) send() bool {
	self.result = types.MqlTradeResult{}
	if self.OrderSend(&self.request, &self.result) &&
		(self.result.Retcode == types.Uint(types.TradeRetcodeDone) ||
			self.result.Retcode == types.Uint(types.TradeRetcodeDonePartial) ||
			self.result.Retcode == types.Uint(types.TradeRetcodePlaced)) {
		return true
	}
	self.journal.Record(robot.LevelError, fmt.Sprintf("order rejected: %v (retcode %v, error %v)",
		self.result.Comment, self.result.Retcode, self.GetLastError()))
	return false
}

func (self *minimax) normalize(price types.Double) types.Double {
	return types.Double(math.Round(float64(price)*self.scale) / self.scale)
}

func (self *minimax) pick(price, fallback types.Double) types.Double {
	if price > 0 {
		return price
	}
	return fallback
}

func (self *minimax) format(price types.Double) string {
	return fmt.Sprintf("%.*f", self.digits, float64(price))
}
