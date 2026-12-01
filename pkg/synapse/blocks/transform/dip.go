package transform

import (
	"errors"
	"fmt"
	"math"
	"math/cmplx"

	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Dip finds the first dip of the spectrum from the long waves to the short ones, the one the
// eye finds first on the chart: the amplitude falls from a peak and rises again, both by Depth
// decibels at least (0: any fall and rise). Period is the period of the bottom of the dip in
// seconds, NaN while there is none: the waves shorter than it are the noise to a filter.
type Dip struct {
	Conf struct {
		Depth synapse.Double `default:"0" min:"0" max:"60"`
	}
	In struct {
		In *synapse.Array[synapse.Wave]
	}
	Out struct {
		Period synapse.Double
	}
	version uint64
}

var (
	_ synapse.Block     = &Dip{}
	_ synapse.Describer = &Dip{}
)

func (self *Dip) Init(init *synapse.Init) error {
	self.Free()
	if init == nil {
		return errors.New("unexpected <nil> init")
	} else if self.In.In == nil {
		return errors.New("unexpected <nil> input 'In'")
	} else if !(self.Conf.Depth >= 0 && self.Conf.Depth <= 60) {
		return fmt.Errorf("invalid depth (%v)", self.Conf.Depth)
	}
	return nil
}

func (self *Dip) Run() error {
	waves := self.In.In
	if waves.Version() == self.version {
		return nil
	}
	self.version = waves.Version()
	self.Out.Period = synapse.Double(math.NaN())
	count := waves.Length()
	if count < 3 {
		return nil
	}
	position := func(order int) int {
		return order
	}
	if waves.Get(0).Period.Microsecond() < waves.Get(count-1).Period.Microsecond() {
		position = func(order int) int {
			return count - 1 - order
		}
	}
	ratio := math.Pow(10, float64(self.Conf.Depth)/20)
	level := func(order int) float64 {
		return cmplx.Abs(waves.Get(position(order)).Value)
	}
	peak, low, place := level(0), level(0), 0
	for order := 1; order < count; order++ {
		if value := level(order); value < low {
			low, place = value, order
		} else if low < peak && value >= low*ratio && peak >= low*ratio {
			self.Out.Period = synapse.Double(waves.Get(position(place)).Period.Seconds())
			return nil
		} else if value > peak {
			peak, low, place = value, value, order
		}
	}
	return nil
}

func (self *Dip) Free() {
	self.Out.Period, self.version = synapse.Double(math.NaN()), 0
}

func (self *Dip) Description() string {
	return "The period of the first dip of the spectrum from the long waves, in seconds (NaN while " +
		"there is none)."
}
