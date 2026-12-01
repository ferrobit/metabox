package chart

import (
	"errors"

	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Pane is a pane of the chart under the prices: the chart blocks linked to it draw in it
// together. Title names it, the name of the block when it is empty; panes of one title are one.
type Pane struct {
	Conf struct {
		Title string
	}
	Out struct {
		Pane synapse.Pane
	}
}

var (
	_ synapse.Block     = &Pane{}
	_ synapse.Describer = &Pane{}
)

func (self *Pane) Init(init *synapse.Init) error {
	if init == nil {
		return errors.New("unexpected <nil> init")
	} else if self.Out.Pane.Title = self.Conf.Title; self.Out.Pane.Title == "" {
		self.Out.Pane.Title = init.Name
	}
	return nil
}

func (self *Pane) Run() error {
	return nil
}

func (self *Pane) Description() string {
	return "A pane under the prices: Line, Curve and Spectrum linked to it draw in it together."
}
