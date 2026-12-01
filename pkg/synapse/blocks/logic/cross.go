package logic

import (
	"errors"
	"math"

	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Cross tells when the fast line crosses the slow one: Signal is 1 when the fast line goes
// above the slow one (or touches it), -1 when it goes below and 0 between the crosses. The first
// position of the lines is not a cross.
type Cross struct {
	In struct {
		Fast *synapse.Double
		Slow *synapse.Double
	}
	Out struct {
		Signal synapse.Int
	}
	trend synapse.Int
}

var (
	_ synapse.Block     = &Cross{}
	_ synapse.Describer = &Cross{}
)

func (self *Cross) Init(init *synapse.Init) error {
	self.Free()
	if self.In.Fast == nil {
		return errors.New("unexpected <nil> input 'Fast'")
	} else if self.In.Slow == nil {
		return errors.New("unexpected <nil> input 'Slow'")
	}
	return nil
}

func (self *Cross) Run() error {
	fast, slow := float64(*self.In.Fast), float64(*self.In.Slow)
	if self.Out.Signal = 0; math.IsNaN(fast) || math.IsNaN(slow) {
		return nil
	}
	trend := synapse.Int(-1)
	if fast >= slow {
		trend = 1
	}
	if self.trend != 0 && trend != self.trend {
		self.Out.Signal = trend
	}
	self.trend = trend
	return nil
}

func (self *Cross) Free() {
	self.Out.Signal, self.trend = 0, 0
}

func (self *Cross) Description() string {
	return "The cross of the fast line over the slow one: 1 up, -1 down, 0 between the crosses."
}
