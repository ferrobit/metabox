package market

import (
	"errors"

	"orion.io/tools/metabox/pkg/synapse"
)

type Ask struct {
	Out struct {
		Ask synapse.Point
	}
	tick *synapse.Tick
}

var (
	_ synapse.Block     = &Ask{}
	_ synapse.Describer = &Ask{}
)

func (self *Ask) Init(init *synapse.Init) error {
	if init == nil || init.Tick == nil {
		return errors.New("unexpected <nil> tick")
	}
	self.tick = init.Tick
	return nil
}

func (self *Ask) Run() error {
	self.Out.Ask = synapse.Point{Time: self.tick.Time, Price: self.tick.Price.Ask}
	return nil
}

func (self *Ask) Description() string {
	return "The ask of the tick of the run as a point: its time and price."
}
