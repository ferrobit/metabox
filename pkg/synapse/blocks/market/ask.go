package market

import (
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
