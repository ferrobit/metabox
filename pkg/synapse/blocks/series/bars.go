package series

import (
	"fmt"

	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Bars cuts the prices into bars of the timeframe and pushes the close of a bar when the
// first price of the next bar comes: the time of the point is the start of the bar. The output
// tells the blocks after it the span of Capacity bars (ArrayInfo).
type Bars struct {
	Conf struct {
		Timeframe Timeframe `default:"chart"`
		Capacity  int       `default:"1024" min:"1"`
	}
	In struct {
		In *synapse.Point
	}
	Out struct {
		Out synapse.Array[synapse.Point]
	}
	length uint64
	start  uint64
	close  synapse.Double
	open   bool
}

var (
	_ synapse.Block     = &Bars{}
	_ synapse.Describer = &Bars{}
)

func (self *Bars) Init(init *synapse.Init) error {
	var err error
	self.Free()
	if seconds := self.Conf.Timeframe.Seconds(init.Settings.Timeframe); seconds <= 0 {
		return fmt.Errorf("invalid timeframe (%v)", seconds)
	} else if self.Out.Out, err = synapse.NewArray[synapse.Point](self.Conf.Capacity); err != nil {
		return fmt.Errorf("failed to create bar array: %w", err)
	} else {
		self.length = uint64(seconds) * quote.MaxMicrosecond
		self.Out.Out.SetInfo(synapse.ArrayInfo{Span: quote.NewPeriod(uint64(self.Conf.Capacity) *
			self.length), Size: self.Conf.Capacity})
		return nil
	}
}

func (self *Bars) Run() error {
	microsecond := self.In.In.Time.Microsecond()
	start := microsecond - microsecond%self.length
	if self.open && start != self.start {
		self.Out.Out.Push(synapse.Point{Time: quote.NewTime(self.start, 0), Price: self.close})
	}
	self.start, self.close, self.open = start, self.In.In.Price, true
	return nil
}

func (self *Bars) Free() {
	self.Out.Out, self.length, self.start, self.close, self.open = synapse.Array[synapse.Point]{},
		0, 0, 0, false
}

func (self *Bars) Description() string {
	return "The closes of the bars of a timeframe: a point at the start of a bar when the next one " +
		"begins."
}
