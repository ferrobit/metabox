package chart

import (
	"errors"
	"fmt"

	"orion.io/tools/metabox/pkg/synapse"
)

type Spectrum struct {
	Conf struct {
		Scale Scale          `default:"decibel"`
		Floor synapse.Double `default:"-60" min:"-200" max:"-1"`
	}
	In struct {
		In *synapse.Array[synapse.Wave]
	}
	version uint64
}

var _ synapse.Block = &Spectrum{}

func (self *Spectrum) Init(init *synapse.Init) error {
	self.Free()
	if init == nil || init.Arena == nil {
		return errors.New("unexpected <nil> arena")
	} else if self.In.In == nil {
		return errors.New("unexpected <nil> input 'In'")
	} else if self.Conf.Scale < ScaleDecibel || self.Conf.Scale > ScaleLinear {
		return fmt.Errorf("invalid scale (%v)", self.Conf.Scale)
	} else if !(self.Conf.Floor < 0) {
		return fmt.Errorf("invalid floor (%v)", self.Conf.Floor)
	}
	return nil
}

func (self *Spectrum) Run() error {
	self.version++
	return nil
}

func (self *Spectrum) Free() {
	self.version = 0
}

// NOTE: The chart asks for the picture between the runs of the scheme: the engine holds the scheme
// while it copies, the version tells the chart whether the waves changed since it asked last.
func (self *Spectrum) Snapshot(target []synapse.Wave) (int, uint64) {
	if self.In.In == nil {
		return 0, self.version
	}
	return self.In.In.Copy(target), self.version
}
