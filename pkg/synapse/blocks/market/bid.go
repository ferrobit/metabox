package market

import (
	"orion.io/tools/metabox/pkg/synapse"
)

type Bid struct {
	Out struct {
		Bid synapse.Point
	}
}

var _ synapse.Block = &Bid{}

func (self *Bid) Init(init *synapse.Init) error {
	return nil
}

func (self *Bid) Run() error {
	return nil // NOTE: The engine writes Out before every run of the scheme.
}
