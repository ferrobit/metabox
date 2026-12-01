package average

import (
	"errors"
	"fmt"
	"math"

	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: SMA is the simple moving average of the last Period values of its input: NaN until it has
// them all. It takes every value pushed to the input since its last run.
type SMA struct {
	Conf struct {
		Period int `default:"12" min:"1" max:"65536"`
	}
	In struct {
		In *synapse.Array[synapse.Point]
	}
	Out struct {
		Out synapse.Double
	}
	values synapse.Array[synapse.Double]
	sum    synapse.Double
	pushed uint64
}

var (
	_ synapse.Block     = &SMA{}
	_ synapse.Describer = &SMA{}
)

func (self *SMA) Init(init *synapse.Init) error {
	var err error
	self.Free()
	if init == nil || init.Arena == nil {
		return errors.New("unexpected <nil> arena")
	} else if self.In.In == nil {
		return errors.New("unexpected <nil> input 'In'")
	} else if self.Conf.Period < 1 {
		return fmt.Errorf("invalid period (%v)", self.Conf.Period)
	} else if self.values, err = synapse.NewArray[synapse.Double](init.Arena,
		self.Conf.Period); err != nil {
		return fmt.Errorf("failed to create average values: %w", err)
	}
	return nil
}

func (self *SMA) Run() error {
	input := self.In.In
	if pushed := input.Pushed(); pushed < self.pushed {
		self.values.Reset()
		self.sum, self.pushed = 0, 0
	}
	length := input.Length()
	for index := length - min(int(input.Pushed()-self.pushed), length); index < length; index++ {
		self.add(input.Get(index).Price)
	}
	self.pushed = input.Pushed()
	if self.values.Length() < self.Conf.Period {
		self.Out.Out = synapse.Double(math.NaN())
	} else {
		self.Out.Out = self.sum / synapse.Double(self.Conf.Period)
	}
	return nil
}

func (self *SMA) Free() {
	self.values, self.sum, self.pushed = synapse.Array[synapse.Double]{}, 0, 0
	self.Out.Out = synapse.Double(math.NaN())
}

func (self *SMA) add(value synapse.Double) {
	var old synapse.Double
	if self.values.Length() == self.Conf.Period {
		old = self.values.Get(0)
	}
	self.sum += value - old
	self.values.Push(value)
}

func (self *SMA) Description() string {
	return "The simple moving average of the last Period points of a series."
}
