package market

import (
	"orion.io/tools/metabox/pkg/synapse"
)

type Tick struct {
	Out struct {
		Tick synapse.Tick
	}
}

var _ synapse.Block = &Tick{}

func (self *Tick) Init(init *synapse.Init) error {
	return nil
}

func (self *Tick) Run() error {
	return nil // NOTE: The engine writes Out before every run of the scheme.
}
