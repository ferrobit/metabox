package market

import (
	"errors"

	"orion.io/tools/metabox/pkg/synapse"
)

type Bid struct {
	Out struct {
		Bid synapse.Point
	}
	tick *synapse.Tick
}

var (
	_ synapse.Block     = &Bid{}
	_ synapse.Describer = &Bid{}
)

func (self *Bid) Init(init *synapse.Init) error {
	if init == nil || init.Tick == nil {
		return errors.New("unexpected <nil> tick")
	}
	self.tick = init.Tick
	return nil
}

func (self *Bid) Run() error {
	self.Out.Bid = synapse.Point{Time: self.tick.Time, Price: self.tick.Price.Bid}
	return nil
}

func (self *Bid) Description() string {
	return "The bid of the tick of the run as a point: its time and price."
}
