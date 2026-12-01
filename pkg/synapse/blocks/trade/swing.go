package trade

import (
	"errors"
	"fmt"

	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
	"orion.io/tools/metabox/pkg/robots/minimax"
	"orion.io/tools/metabox/pkg/robots/robot"
	"orion.io/tools/metabox/pkg/synapse"
	"orion.io/tools/metabox/pkg/synapse/blocks/cycles"
)

// NOTE: Swing trades the band of the noise around the line, one position at a time: a Schmitt
// NOTE: trigger switches up when the price has risen over the upper level, down when it has fallen
// NOTE: under the lower one, and stays as it is in between. A switch is a trade: with the breakout
// NOTE: up is a buy, with the return up is a sell; the price held against a level is the one of the
// NOTE: trade (the ask for a buy, the bid for a sell). Without a band (no input Band, or a band of
// NOTE: 0) it trades the turns of the line. The stop loss is the noise against the position times
// NOTE: Guard (Stop points without a band), fixed or trailing. The target is the noise with the
// NOTE: position times Take from the open price: a fixed take profit closes the position there, a
// NOTE: trailing one lets the stop follow the price at the noise times Back. After a stop it trades
// NOTE: again when the price has come back inside the band, only on the other side, or at once.
type Swing struct {
	Conf struct {
		Entry Entry          `default:"breakout"`
		Lots  synapse.Double `default:"1" min:"0.01"`
		Stops Exit           `default:"trailing"`
		Guard synapse.Double `default:"0.5" min:"0" max:"100"`
		Stop  synapse.Double `default:"300" min:"0"`
		Takes Exit           `default:"trailing"`
		Take  synapse.Double `default:"2" min:"0" max:"100"`
		Back  synapse.Double `default:"0.25" min:"0" max:"100"`
		Again Again          `default:"inside"`
	}
	In struct {
		Tick *synapse.Tick
		Line *cycles.Line
		Band *cycles.Band
	}
	Out struct {
		Position Position
	}
	broker  broker
	status  robot.Status
	replay  *bool
	blank   cycles.Band
	idle    bool
	volume  types.Double
	filling types.EnumOrderTypeFilling
	takes   Exit
	again   Again
	profit  float64
	back    float64
	waits   string
	side    int
	entered bool
	turned  bool
	armed   bool
	ticket  uint64
	goal    types.Double
}

var (
	_ synapse.Block     = &Swing{}
	_ synapse.Historian = &Swing{}
	_ synapse.Describer = &Swing{}
)

func (self *Swing) Init(init *synapse.Init) error {
	var err error
	self.Free()
	conf := &self.Conf
	if self.In.Tick == nil {
		return errors.New("unexpected <nil> input 'Tick'")
	} else if self.In.Line == nil {
		return errors.New("unexpected <nil> input 'Line'")
	} else if !(conf.Lots > 0) {
		return fmt.Errorf("invalid volume (%v)", conf.Lots)
	} else if conf.Stop < 0 {
		return fmt.Errorf("invalid stop loss (%v)", conf.Stop)
	} else if conf.Entry != EntryBreakout && conf.Entry != EntryReturn {
		return fmt.Errorf("invalid entry beyond the band (%v)", conf.Entry)
	} else if conf.Stops < ExitNone || conf.Stops > ExitTrailing {
		return fmt.Errorf("invalid kind of the stop loss (%v)", conf.Stops)
	} else if conf.Takes < ExitNone || conf.Takes > ExitTrailing {
		return fmt.Errorf("invalid kind of the take profit (%v)", conf.Takes)
	} else if conf.Again < AgainInside || conf.Again > AgainNow {
		return fmt.Errorf("invalid entry after a stop (%v)", conf.Again)
	} else if !(conf.Guard >= 0 && conf.Guard <= minimax.MaxBand) {
		return fmt.Errorf("invalid stop multiplier (%v)", conf.Guard)
	} else if !(conf.Take >= 0 && conf.Take <= minimax.MaxBand) {
		return fmt.Errorf("invalid target multiplier (%v)", conf.Take)
	} else if !(conf.Back >= 0 && conf.Back <= minimax.MaxBand) {
		return fmt.Errorf("invalid pullback multiplier (%v)", conf.Back)
	} else if self.broker, err = makeBroker(init); err != nil {
		return err
	} else if self.volume, self.filling, err = self.broker.sizing(conf.Lots); err != nil {
		self.Free()
		return err
	}
	if self.In.Band == nil {
		self.In.Band = &self.blank
	}
	if self.In.Band.On {
		self.takes, self.again, self.back = conf.Takes, conf.Again, float64(conf.Back)
		if self.takes != ExitNone {
			self.profit = float64(conf.Take)
		}
	}
	if self.replay, self.status = init.Replay, init.Settings.Status; self.replay == nil {
		self.replay = &self.idle
	}
	if self.status == nil {
		self.status = robot.NilStatus{}
	}
	self.waits = self.waiting()
	self.status.Wait(self.waits)
	return nil
}

// NOTE: Run looks after the position on every tick and trades the band, or the turns of the line
// NOTE: without a band. The ticks of the history are not traded.
func (self *Swing) Run() error {
	if *self.replay {
		return nil
	}
	current, found := self.broker.position()
	if found {
		found = self.protect(&current)
	}
	if line, band := self.In.Line, self.In.Band; band.Gated {
		self.trigger(&current, found)
	} else if line.Turn != 0 && !band.On {
		self.turned = true
		self.enter(&current, found, line.Turn > 0, self.turn())
	}
	if self.waits != "" {
		self.tell()
	}
	if current, found = self.broker.position(); found {
		self.Out.Position = current
	} else {
		self.Out.Position = Position{}
	}
	return nil
}

func (self *Swing) Free() {
	self.broker, self.status, self.replay, self.blank = broker{}, robot.NilStatus{}, nil,
		cycles.Band{}
	self.idle, self.volume, self.filling, self.takes, self.again = false, 0, 0, ExitNone,
		AgainInside
	self.profit, self.back, self.waits, self.side = 0, 0, "", 0
	self.entered, self.turned, self.armed, self.ticket, self.goal = false, false, false, 0, 0
	self.Out.Position = Position{}
}

func (self *Swing) History() int {
	return 0
}

func (self *Swing) Primed(copied int) {
	self.waits = self.waiting()
	self.status.Wait(self.waits)
}

// NOTE: trigger is the Schmitt trigger over the band: a switch to a side is a trade, a robot whose
// NOTE: position was closed by its stop or at its target trades again as Again tells: after the
// NOTE: price has come back inside the band (it is switched off there), only on the other side, or
// NOTE: at once.
func (self *Swing) trigger(current *Position, found bool) {
	line, band, tick := self.In.Line, self.In.Band, self.In.Tick
	upper, lower := line.Price+band.Above, line.Price-band.Below
	rise, fall := tick.Price.Ask, tick.Price.Bid
	if self.Conf.Entry == EntryReturn {
		rise, fall = fall, rise
	}
	if !found && self.again == AgainNow {
		self.side = 0
	}
	side := self.side
	if float64(rise) > upper {
		side = 1
	} else if float64(fall) < lower {
		side = -1
	} else if !found && self.again == AgainInside {
		side = 0
	}
	if side == self.side {
		return
	} else if self.side = side; side == 0 {
		return
	}
	self.entered = true
	reason := fmt.Sprintf("the price over the noise band (%v)",
		self.broker.format(types.Double(upper)))
	if side < 0 {
		reason = fmt.Sprintf("the price under the noise band (%v)",
			self.broker.format(types.Double(lower)))
	}
	self.enter(current, found, (side > 0) == (self.Conf.Entry == EntryBreakout), reason)
}

// NOTE: enter turns to a side: a position of the other side is closed, a new one is opened unless
// NOTE: there is one of that side already.
func (self *Swing) enter(current *Position, found bool, buy bool, reason string) {
	if found && (current.Side > 0) != buy {
		found = !self.close(current, reason)
	}
	if !found {
		self.open(buy)
	}
}

// NOTE: noise is the largest move of the window against a position of that side (the fall for a
// NOTE: buy) or with it, times a multiplier: 0 while the band has not been measured.
func (self *Swing) noise(buy bool, against bool, factor float64) types.Double {
	if buy == against {
		return types.Double(self.In.Band.Fall * factor)
	}
	return types.Double(self.In.Band.Rise * factor)
}

// NOTE: reserve is the distance of the stop loss of a position: the noise against it times Guard,
// NOTE: or Stop points without a band. Never closer than the terminal lets a stop stand, 0 without
// NOTE: a stop.
func (self *Swing) reserve(buy bool) types.Double {
	broker, conf := &self.broker, &self.Conf
	if conf.Stops == ExitNone {
		return 0
	} else if self.In.Band.Gated {
		return max(self.noise(buy, true, float64(conf.Guard)), broker.level*broker.point)
	} else if conf.Stop > 0 {
		return max(conf.Stop, broker.level) * broker.point
	}
	return 0
}

// NOTE: protect moves the trailing stop after the price, only towards the profit, and watches the
// NOTE: target: once the price has reached it the stop follows the price at the pullback, a fixed
// NOTE: take profit closes the position there. It is false when the position is closed here.
func (self *Swing) protect(current *Position) bool {
	broker, tick := &self.broker, self.In.Tick
	buy := current.Side > 0
	price, direction := tick.Price.Bid, types.Double(1)
	if !buy {
		price, direction = tick.Price.Ask, -1
	}
	if current.Ticket != self.ticket {
		self.ticket, self.armed, self.goal = current.Ticket, false, 0
		if reach := self.noise(buy, false, self.profit); reach > 0 {
			self.goal = current.Open + direction*reach
		}
	}
	if self.goal != 0 && !self.armed && (price-self.goal)*direction >= 0 {
		if self.armed = true; self.takes == ExitFixed || self.back == 0 {
			return !self.close(current, "the target of the profit")
		}
		broker.journal.Record(robot.LevelInfo, fmt.Sprintf("position #%v reached its target %v: "+
			"the stop follows the price", current.Ticket, broker.format(self.goal)))
	}
	distance := types.Double(0)
	if self.armed {
		distance = max(self.noise(buy, true, self.back), broker.level*broker.point)
	} else if self.Conf.Stops == ExitTrailing {
		distance = self.reserve(buy)
	}
	wanted := broker.normalize(price - direction*distance)
	if distance <= 0 || current.Sl != 0 &&
		(wanted-current.Sl)*direction < distance/TrailStepShare {
		return true
	}
	broker.request = types.MqlTradeRequest{Action: types.TradeActionSltp, Magic: broker.magic,
		Symbol: broker.symbol, Position: types.Ulong(current.Ticket), Sl: wanted}
	broker.send()
	return true
}

// NOTE: waiting names what Swing waits for before its first trade: the window, then a period of
// NOTE: the filter, then the price beyond the band or, without a band, the first turn of the line.
func (self *Swing) waiting() string {
	line, on := self.In.Line, self.In.Band.On
	if !line.Begun && !line.Plain {
		return minimax.WaitWindow
	} else if !line.Ready {
		return minimax.WaitDip
	} else if on && !self.entered {
		return minimax.WaitBand
	} else if on || self.turned {
		return ""
	} else if line.Plain {
		return minimax.WaitPrice
	}
	return minimax.WaitTurn
}

func (self *Swing) tell() {
	if waits := self.waiting(); waits != self.waits {
		self.waits = waits
		self.status.Wait(waits)
	}
}

func (self *Swing) turn() string {
	if self.In.Line.Plain {
		return "the turn of the price"
	}
	return "the turn of the filtered price"
}

func (self *Swing) measure() string {
	if self.In.Line.Clock {
		return "s"
	}
	return "samples"
}

func (self *Swing) open(buy bool) bool {
	broker, tick := &self.broker, self.In.Tick
	price, base, side, direction := tick.Price.Ask, tick.Price.Bid, "buy", types.Double(1)
	kind := types.OrderTypeBuy
	if !buy {
		price, base, side, direction, kind = tick.Price.Bid, tick.Price.Ask, "sell", -1,
			types.OrderTypeSell
	}
	broker.request = types.MqlTradeRequest{Action: types.TradeActionDeal, Magic: broker.magic,
		Symbol: broker.symbol, Volume: self.volume, Type: kind, TypeFilling: self.filling,
		Comment: Comment + " " + side}
	if distance := self.reserve(buy); distance > 0 {
		broker.request.Sl = broker.normalize(base - direction*distance)
	}
	if !broker.send() {
		return false
	}
	broker.journal.Record(robot.LevelInfo, fmt.Sprintf("%v %.2f %v at %v, sl %v, filter period "+
		"%.1f %v, order #%v", side, float64(broker.result.Volume), broker.symbol,
		broker.format(broker.pick(broker.result.Price, price)), broker.format(broker.request.Sl),
		self.In.Line.Period, self.measure(), broker.result.Order))
	return true
}

func (self *Swing) close(current *Position, reason string) bool {
	broker, tick := &self.broker, self.In.Tick
	kind, price := types.OrderTypeSell, tick.Price.Bid
	if current.Side < 0 {
		kind, price = types.OrderTypeBuy, tick.Price.Ask
	}
	broker.request = types.MqlTradeRequest{Action: types.TradeActionDeal, Magic: broker.magic,
		Symbol: broker.symbol, Volume: current.Volume, Type: kind, TypeFilling: self.filling,
		Position: types.Ulong(current.Ticket), Comment: Comment + " turn"}
	if !broker.send() {
		return false
	}
	broker.journal.Record(robot.LevelInfo, fmt.Sprintf("position #%v closed at %v by %v",
		current.Ticket, broker.format(broker.pick(broker.result.Price, price)), reason))
	return true
}

func (self *Swing) Description() string {
	return "Trades the band of the noise around the line by a Schmitt trigger, with stops and " +
		"targets by the noise."
}
