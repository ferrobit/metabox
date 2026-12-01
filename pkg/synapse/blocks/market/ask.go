package market

import (
	"orion.io/tools/metabox/pkg/synapse"
)

type Ask struct {
	Out struct {
		Ask synapse.Point
	}
}

var _ synapse.Block = &Ask{}

func (self *Ask) Init(init *synapse.Init) error {
	return nil
}

func (self *Ask) Run() error {
	return nil // NOTE: The engine writes Out before every run of the scheme.
}
