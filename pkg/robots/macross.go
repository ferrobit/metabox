package robots

import (
	"fmt"
	"math"

	"orion.io/tools/metabox/pkg/expert"
	"orion.io/tools/metabox/pkg/market/providers/mt5"
	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
	"orion.io/tools/metabox/pkg/robots/robot"
)

type average struct {
	values []types.Double
	sum    types.Double
	next   int
	count  int
}

type holding struct {
	ticket types.Ulong
	volume types.Double
	open   types.Double
	sl     types.Double
	tp     types.Double
	buy    bool
}

// NOTE: MA Cross follows the trend: it trades the cross of two simple moving averages
// NOTE: built from the bid of closed bars. It holds one position marked with its magic.
type maCross struct {
	expert.NilHandler
	symbol    string
	timeframe int64
	magic     types.Ulong
	journal   Journal
	fast      average
	slow      average
	fastLine  Line
	slowLine  Line
	stamp     int64
	lots      types.Double
	stop      types.Double
	take      types.Double
	trail     types.Double
	volume    types.Double
	point     types.Double
	scale     float64
	digits    int
	level     types.Double
	filling   types.EnumOrderTypeFilling
	barStart  int64
	barClose  types.Double
	barOpen   bool
	trend     int
	ready     bool
	tick      types.MqlTick
	request   types.MqlTradeRequest
	result    types.MqlTradeResult
}

const (
	MaCrossID      = "ma-cross"
	TrailStepShare = 10
)

var maCrossProgram = Program{ID: MaCrossID, Name: "MA Cross", Version: "1.5.0", Style: "Trend",
	Description: "Follows the trend: enters when the fast moving average crosses the slow one, " +
		"protects the position with a stop loss, a take profit and a trailing stop.",
	Inputs: robot.DefaultInputs(MaCrossID, []Input{{Key: "fast", Title: "Fast period"},
		{Key: "slow", Title: "Slow period"},
		{Key: "lots", Title: "Volume, lots"},
		{Key: "stop", Title: "Stop loss, points"},
		{Key: "take", Title: "Take profit, points"},
		{Key: "trail", Title: "Trailing stop, points"}})}

var (
	_ mt5.Handler   = &maCross{}
	_ expert.Binder = &maCross{}
)

func makeMaCross(settings Settings) (mt5.Handler, error) {
	inputs := settings.Inputs
	fast, slow := int(inputs["fast"]), int(inputs["slow"])
	if fast < 1 || slow <= fast || slow > 1<<16 {
		return nil, fmt.Errorf("invalid periods (%v, %v)", inputs["fast"], inputs["slow"])
	} else if inputs["lots"] <= 0 {
		return nil, fmt.Errorf("invalid volume (%v)", inputs["lots"])
	} else if inputs["stop"] < 0 || inputs["take"] < 0 || inputs["trail"] < 0 {
		return nil, fmt.Errorf("invalid stops (%v, %v, %v)", inputs["stop"], inputs["take"],
			inputs["trail"])
	}
	return &maCross{symbol: settings.Symbol, timeframe: settings.Timeframe, magic: settings.Magic,
		journal: settings.Journal, fast: makeAverage(fast), slow: makeAverage(slow),
		fastLine: settings.Chart.Line(Plot{Key: "fast", Title: fmt.Sprintf("Fast average %v", fast),
			Format: FormatPrice}),
		slowLine: settings.Chart.Line(Plot{Key: "slow", Title: fmt.Sprintf("Slow average %v", slow),
			Format: FormatPrice}),
		lots: types.Double(inputs["lots"]), stop: types.Double(inputs["stop"]),
		take: types.Double(inputs["take"]), trail: types.Double(inputs["trail"])}, nil
}

func makeAverage(period int) average {
	return average{values: make([]types.Double, period)}
}

func (self *average) add(value types.Double) {
	self.sum += value - self.values[self.next]
	self.values[self.next] = value
	if self.next++; self.next == len(self.values) {
		self.next = 0
	}
	self.count = min(self.count+1, len(self.values))
}

func (self *average) full() bool {
	return self.count == len(self.values)
}

func (self *average) value() types.Double {
	return self.sum / types.Double(len(self.values))
}

func (self *maCross) OnInit() types.Int {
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
		self.journal.Record(LevelError, fmt.Sprintf("symbol %v is not available", self.symbol))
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
	self.journal.Record(LevelInfo, fmt.Sprintf("started on %v: averages %v/%v, volume %.2f",
		self.symbol, len(self.fast.values), len(self.slow.values), float64(self.volume)))
	return types.Int(types.InitSucceeded)
}

func (self *maCross) OnDeinit(reason types.Int) {
	self.ready = false
	self.journal.Record(LevelInfo, fmt.Sprintf("stopped (reason %v)", reason))
}

func (self *maCross) OnTick() {
	if !self.ready || !self.SymbolInfoTick(self.symbol, &self.tick) {
		return
	}
	self.stamp = int64(self.tick.TimeMsc)
	signal := self.update(int64(self.tick.Time), self.tick.Bid)
	current, found := self.position()
	if found && signal != 0 && current.buy != (signal > 0) {
		found = !self.close(&current)
	}
	if !found && signal != 0 {
		self.open(signal > 0)
	} else if found && self.trail > 0 {
		self.follow(&current)
	}
}

func (self *maCross) update(seconds int64, price types.Double) int {
	start := seconds - seconds%self.timeframe
	if self.barOpen && start == self.barStart {
		self.barClose = price
		return 0
	}
	result := 0
	if self.barOpen {
		self.fast.add(self.barClose)
		self.slow.add(self.barClose)
		if self.fast.full() {
			self.fastLine.Add(self.stamp, float64(self.fast.value()))
		}
		if self.slow.full() {
			self.slowLine.Add(self.stamp, float64(self.slow.value()))
			trend := -1
			if self.fast.value() >= self.slow.value() {
				trend = 1
			}
			if self.trend != 0 && trend != self.trend {
				result = trend
			}
			self.trend = trend
		}
	}
	self.barStart, self.barClose, self.barOpen = start, price, true
	return result
}

func (self *maCross) position() (holding, bool) {
	for index := range self.PositionsTotal() {
		ticket := self.PositionGetTicket(index)
		if ticket == 0 || self.PositionGetString(types.PositionSymbol) != self.symbol ||
			types.Ulong(self.PositionGetInteger(types.PositionMagic)) != self.magic {
			continue
		}
		return holding{ticket: ticket, volume: self.PositionGetDouble(types.PositionVolume),
			open: self.PositionGetDouble(types.PositionPriceOpen),
			sl:   self.PositionGetDouble(types.PositionSl),
			tp:   self.PositionGetDouble(types.PositionTp),
			buy: types.EnumPositionType(self.PositionGetInteger(types.PositionType)) ==
				types.PositionTypeBuy}, true
	}
	return holding{}, false
}

func (self *maCross) open(buy bool) bool {
	price, side, direction := self.tick.Ask, "buy", types.Double(1)
	kind := types.OrderTypeBuy
	if !buy {
		price, side, direction, kind = self.tick.Bid, "sell", -1, types.OrderTypeSell
	}
	base := self.tick.Bid
	if !buy {
		base = self.tick.Ask
	}
	self.request = types.MqlTradeRequest{Action: types.TradeActionDeal, Magic: self.magic,
		Symbol: self.symbol, Volume: self.volume, Type: kind, TypeFilling: self.filling,
		Comment: MaCrossID}
	if self.stop > 0 {
		self.request.Sl = self.normalize(base - direction*max(self.stop, self.level)*self.point)
	}
	if self.take > 0 {
		self.request.Tp = self.normalize(base + direction*max(self.take, self.level)*self.point)
	}
	if !self.send() {
		return false
	}
	self.journal.Record(LevelInfo, fmt.Sprintf("%v %.2f %v at %v, sl %v, tp %v, order #%v", side,
		float64(self.result.Volume), self.symbol, self.format(self.pick(self.result.Price, price)),
		self.format(self.request.Sl), self.format(self.request.Tp), self.result.Order))
	return true
}

func (self *maCross) close(current *holding) bool {
	kind, price := types.OrderTypeSell, self.tick.Bid
	if !current.buy {
		kind, price = types.OrderTypeBuy, self.tick.Ask
	}
	self.request = types.MqlTradeRequest{Action: types.TradeActionDeal, Magic: self.magic,
		Symbol: self.symbol, Volume: current.volume, Type: kind, TypeFilling: self.filling,
		Position: current.ticket, Comment: MaCrossID}
	if !self.send() {
		return false
	}
	self.journal.Record(LevelInfo, fmt.Sprintf("position #%v closed at %v by the opposite signal",
		current.ticket, self.format(self.pick(self.result.Price, price))))
	return true
}

func (self *maCross) follow(current *holding) {
	distance, step := self.trail*self.point, self.trail/TrailStepShare*self.point
	if self.trail < self.level {
		return
	}
	target := self.normalize(self.tick.Bid - distance)
	if !current.buy {
		target = self.normalize(self.tick.Ask + distance)
	}
	if current.buy && (target < current.open || current.sl != 0 && target < current.sl+step) ||
		!current.buy && (target > current.open || current.sl != 0 && target > current.sl-step) {
		return
	}
	self.request = types.MqlTradeRequest{Action: types.TradeActionSltp, Magic: self.magic,
		Symbol: self.symbol, Position: current.ticket, Sl: target, Tp: current.tp}
	if self.send() {
		self.journal.Record(LevelInfo, fmt.Sprintf("trailing stop of #%v moved to %v",
			current.ticket, self.format(target)))
	}
}

func (self *maCross) send() bool {
	self.result = types.MqlTradeResult{}
	if self.OrderSend(&self.request, &self.result) &&
		(self.result.Retcode == types.Uint(types.TradeRetcodeDone) ||
			self.result.Retcode == types.Uint(types.TradeRetcodeDonePartial) ||
			self.result.Retcode == types.Uint(types.TradeRetcodePlaced)) {
		return true
	}
	self.journal.Record(LevelError, fmt.Sprintf("order rejected: %v (retcode %v, error %v)",
		self.result.Comment, self.result.Retcode, self.GetLastError()))
	return false
}

func (self *maCross) normalize(price types.Double) types.Double {
	return types.Double(math.Round(float64(price)*self.scale) / self.scale)
}

func (self *maCross) pick(price, fallback types.Double) types.Double {
	if price > 0 {
		return price
	}
	return fallback
}

func (self *maCross) format(price types.Double) string {
	return fmt.Sprintf("%.*f", self.digits, float64(price))
}
