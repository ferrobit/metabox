package market

import (
	"orion.io/tools/metabox/pkg/synapse"
)

type Tick struct {
	Out struct {
		Tick synapse.Tick
	}
	tick *synapse.Tick
}

var (
	_ synapse.Block     = &Tick{}
	_ synapse.Describer = &Tick{}
)

func (self *Tick) Init(init *synapse.Init) error {
	self.tick = init.Tick
	return nil
}

func (self *Tick) Run() error {
	self.Out.Tick = *self.tick
	return nil
}

func (self *Tick) Description() string {
	return "The tick of the run: its time, bid and ask."
}
