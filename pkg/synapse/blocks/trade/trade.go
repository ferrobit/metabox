package trade

import (
	"errors"
	"fmt"
	"math"

	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
	"orion.io/tools/metabox/pkg/robots/robot"
	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Trade holds one position marked with the magic of the robot: a signal opens a position on
// its side when the robot holds none and closes a position on the other side first. Stop and Take
// are in points from the price the position closes at (0: none).
type Trade struct {
	Conf struct {
		Lots synapse.Double `default:"0.1" min:"0.01"`
		Stop synapse.Double `default:"350" min:"0"`
		Take synapse.Double `default:"700" min:"0"`
	}
	In struct {
		Signal *synapse.Int
		Tick   *synapse.Tick
	}
	Out struct {
		Position Position
	}
	broker  broker
	volume  types.Double
	filling types.EnumOrderTypeFilling
}

var _ synapse.Block = &Trade{}

func (self *Trade) Init(init *synapse.Init) error {
	var err error
	self.Free()
	conf := &self.Conf
	if self.In.Signal == nil {
		return errors.New("unexpected <nil> input 'Signal'")
	} else if self.In.Tick == nil {
		return errors.New("unexpected <nil> input 'Tick'")
	} else if !(conf.Lots > 0) {
		return fmt.Errorf("invalid volume (%v)", conf.Lots)
	} else if conf.Stop < 0 || conf.Take < 0 {
		return fmt.Errorf("invalid stops (%v, %v)", conf.Stop, conf.Take)
	} else if self.broker, err = makeBroker(init); err != nil {
		return err
	}
	api, symbol := self.broker.api, self.broker.symbol
	minimum := api.SymbolInfoDouble(symbol, types.SymbolVolumeMin)
	maximum := api.SymbolInfoDouble(symbol, types.SymbolVolumeMax)
	step := api.SymbolInfoDouble(symbol, types.SymbolVolumeStep)
	modes := types.EnumSymbolFillingFlags(api.SymbolInfoInteger(symbol, types.SymbolFillingMode))
	if step <= 0 || minimum <= 0 || maximum < minimum {
		self.Free()
		return fmt.Errorf("symbol %v is not available", symbol)
	}
	self.volume = types.Double(math.Round(float64(conf.Lots/step))) * step
	self.volume = min(max(self.volume, minimum), maximum)
	switch {
	case modes&types.SymbolFillingFok != 0:
		self.filling = types.OrderFillingFok
	case modes&types.SymbolFillingIoc != 0:
		self.filling = types.OrderFillingIoc
	default:
		self.filling = types.OrderFillingReturn
	}
	return nil
}

func (self *Trade) Run() error {
	signal := *self.In.Signal
	current, found := self.broker.position()
	if found && signal != 0 && (current.Side > 0) != (signal > 0) {
		found = !self.close(&current)
	}
	if !found && signal != 0 && self.open(signal > 0) {
		current, found = self.broker.position()
	}
	if found {
		self.Out.Position = current
	} else {
		self.Out.Position = Position{}
	}
	return nil
}

func (self *Trade) Free() {
	self.broker, self.volume, self.filling, self.Out.Position = broker{}, 0, 0, Position{}
}

func (self *Trade) open(buy bool) bool {
	broker, tick := &self.broker, self.In.Tick
	price, side, direction := tick.Price.Ask, "buy", types.Double(1)
	kind := types.OrderTypeBuy
	if !buy {
		price, side, direction, kind = tick.Price.Bid, "sell", -1, types.OrderTypeSell
	}
	base := tick.Price.Bid
	if !buy {
		base = tick.Price.Ask
	}
	broker.request = types.MqlTradeRequest{Action: types.TradeActionDeal, Magic: broker.magic,
		Symbol: broker.symbol, Volume: self.volume, Type: kind, TypeFilling: self.filling,
		Comment: Comment}
	if self.Conf.Stop > 0 {
		broker.request.Sl = broker.normalize(base -
			direction*max(self.Conf.Stop, broker.level)*broker.point)
	}
	if self.Conf.Take > 0 {
		broker.request.Tp = broker.normalize(base +
			direction*max(self.Conf.Take, broker.level)*broker.point)
	}
	if !broker.send() {
		return false
	}
	broker.journal.Record(robot.LevelInfo, fmt.Sprintf("%v %.2f %v at %v, sl %v, tp %v, order #%v",
		side, float64(broker.result.Volume), broker.symbol,
		broker.format(broker.pick(broker.result.Price, price)), broker.format(broker.request.Sl),
		broker.format(broker.request.Tp), broker.result.Order))
	return true
}

func (self *Trade) close(current *Position) bool {
	broker, tick := &self.broker, self.In.Tick
	kind, price := types.OrderTypeSell, tick.Price.Bid
	if current.Side < 0 {
		kind, price = types.OrderTypeBuy, tick.Price.Ask
	}
	broker.request = types.MqlTradeRequest{Action: types.TradeActionDeal, Magic: broker.magic,
		Symbol: broker.symbol, Volume: current.Volume, Type: kind, TypeFilling: self.filling,
		Position: types.Ulong(current.Ticket), Comment: Comment}
	if !broker.send() {
		return false
	}
	broker.journal.Record(robot.LevelInfo, fmt.Sprintf(
		"position #%v closed at %v by the opposite signal", current.Ticket,
		broker.format(broker.pick(broker.result.Price, price))))
	return true
}
