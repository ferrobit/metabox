package market

import (
	"errors"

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
	if init == nil || init.Tick == nil {
		return errors.New("unexpected <nil> tick")
	}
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
