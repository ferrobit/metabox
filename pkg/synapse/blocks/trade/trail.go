package trade

import (
	"errors"
	"fmt"

	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
	"orion.io/tools/metabox/pkg/robots/robot"
	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Trail moves the stop loss of the position after the price: Trail points behind it, by
// steps of a tenth of Trail and only past the open price (0: off). A trail closer than the stop
// level of the symbol is not used.
type Trail struct {
	Conf struct {
		Trail synapse.Double `default:"200" min:"0"`
	}
	In struct {
		Position *Position
		Tick     *synapse.Tick
	}
	broker broker
}

var (
	_ synapse.Block     = &Trail{}
	_ synapse.Describer = &Trail{}
)

func (self *Trail) Init(init *synapse.Init) error {
	var err error
	self.Free()
	if self.In.Position == nil {
		return errors.New("unexpected <nil> input 'Position'")
	} else if self.In.Tick == nil {
		return errors.New("unexpected <nil> input 'Tick'")
	} else if self.Conf.Trail < 0 {
		return fmt.Errorf("invalid trail (%v)", self.Conf.Trail)
	} else if self.broker, err = makeBroker(init); err != nil {
		return err
	}
	return nil
}

func (self *Trail) Run() error {
	broker, current, tick := &self.broker, self.In.Position, self.In.Tick
	trail := self.Conf.Trail
	if current.Side == 0 || !(trail > 0) || trail < broker.level {
		return nil
	}
	distance, step := trail*broker.point, trail/TrailStepShare*broker.point
	buy := current.Side > 0
	target := broker.normalize(tick.Price.Bid - distance)
	if !buy {
		target = broker.normalize(tick.Price.Ask + distance)
	}
	if buy && (target < current.Open || current.Sl != 0 && target < current.Sl+step) ||
		!buy && (target > current.Open || current.Sl != 0 && target > current.Sl-step) {
		return nil
	}
	broker.request = types.MqlTradeRequest{Action: types.TradeActionSltp, Magic: broker.magic,
		Symbol: broker.symbol, Position: types.Ulong(current.Ticket), Sl: target, Tp: current.Tp}
	if broker.send() {
		broker.journal.Record(robot.LevelInfo, fmt.Sprintf("trailing stop of #%v moved to %v",
			current.Ticket, broker.format(target)))
	}
	return nil
}

func (self *Trail) Free() {
	self.broker = broker{}
}

func (self *Trail) Description() string {
	return "Moves the stop loss of the position after the price, Trail points behind it."
}
