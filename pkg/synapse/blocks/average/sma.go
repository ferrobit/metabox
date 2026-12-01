package average

import (
	"fmt"
	"math"

	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: SMA is the simple moving average of the last Period values of its input: NaN until it has
// them all. It takes every value pushed to the input since its last run, all of them again when the
// input was reset.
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
	mark   synapse.ArrayMark
}

var (
	_ synapse.Block     = &SMA{}
	_ synapse.Describer = &SMA{}
)

func (self *SMA) Init(init *synapse.Init) error {
	var err error
	self.Free()
	if self.values, err = synapse.NewArray[synapse.Double](self.Conf.Period); err != nil {
		return fmt.Errorf("failed to create average values: %w", err)
	}
	return nil
}

func (self *SMA) Run() error {
	input, length := self.In.In, self.In.In.Length()
	added, ok := input.Added(self.mark)
	if !ok {
		self.values.Reset()
		self.sum, added = 0, length
	}
	for index := length - min(added, length); index < length; index++ {
		self.add(input.Get(index).Price)
	}
	self.mark = input.Mark()
	if self.values.Length() < self.Conf.Period {
		self.Out.Out = synapse.Double(math.NaN())
	} else {
		self.Out.Out = self.sum / synapse.Double(self.Conf.Period)
	}
	return nil
}

func (self *SMA) Free() {
	self.values, self.sum, self.mark = synapse.Array[synapse.Double]{}, 0, synapse.ArrayMark{}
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
