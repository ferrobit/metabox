package cycles

import (
	"errors"
	"fmt"
	"math"

	"orion.io/tools/metabox/pkg/robots/minimax"
	"orion.io/tools/metabox/pkg/robots/robot"
	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Lowpass is a causal low-pass filter of the samples: Bessel, Butterworth or Chebyshev of
// NOTE: the order given, or none (the line is the price itself). It is designed at the first
// NOTE: Period it gets and runs over the whole window then, so that its line starts settled; later
// NOTE: its period glides to the new one by Glide percent of itself per sample at most (0: at
// NOTE: once): the line bends, it does not jump. By the clock the price stood at the sample before
// NOTE: for the whole time since it, so the filter runs over that time with that price. The chart
// NOTE: shows the line.
type Lowpass struct {
	Conf struct {
		Family Family         `default:"bessel"`
		Order  int            `default:"2" min:"1" max:"8"`
		Glide  synapse.Double `default:"2" min:"0" max:"100"`
	}
	In struct {
		Window *Window
		Period *synapse.Double
	}
	Out struct {
		Line  Line
		Price synapse.Double
	}
	traced robot.Line
	filter minimax.Filter
	values []float64
	times  []float64
	taken  uint64
	target float64
	pace   float64
	slope  int
}

var (
	_ synapse.Block     = &Lowpass{}
	_ synapse.Describer = &Lowpass{}
)

func (self *Lowpass) Init(init *synapse.Init) error {
	self.Free()
	conf, window := &self.Conf, self.In.Window
	if init == nil {
		return errors.New("unexpected <nil> init")
	} else if window == nil {
		return errors.New("unexpected <nil> input 'Window'")
	} else if conf.Family < FamilyBessel || conf.Family > FamilyNone {
		return fmt.Errorf("invalid filter (%v)", conf.Family)
	} else if self.In.Period == nil && conf.Family != FamilyNone {
		return errors.New("unexpected <nil> input 'Period'")
	} else if conf.Order < 1 || conf.Order > minimax.MaxOrder {
		return fmt.Errorf("invalid filter order (%v)", conf.Order)
	} else if !(conf.Glide >= 0 && conf.Glide <= 100) {
		return fmt.Errorf("invalid period glide (%v)", conf.Glide)
	}
	size := window.Samples.Capacity()
	self.values, self.times = make([]float64, size), make([]float64, size)
	self.pace, self.Out.Price = float64(conf.Glide)/100, synapse.Double(math.NaN())
	self.Out.Line.Plain, self.Out.Line.Clock = conf.Family == FamilyNone, window.Clock
	if chart := init.Settings.Chart; chart != nil {
		self.traced = chart.Line(robot.Plot{Key: init.Name, Title: "Filtered price",
			Format: robot.FormatPrice})
	}
	return nil
}

// NOTE: Run moves the line on every new sample once the window has been whole (at once when the
// NOTE: line is the price itself) and takes a new period of the Dip block after that: the filter
// NOTE: is designed at the first one, its period glides to the others from the next sample on.
// NOTE: Turn is set on the sample the line turns.
func (self *Lowpass) Run() error {
	window, line := self.In.Window, &self.Out.Line
	line.Turn, line.Begun = 0, window.Begun
	if window.Taken == self.taken {
		return nil
	}
	self.taken = window.Taken
	previous := self.slope
	if line.Plain || window.Begun {
		self.step()
	}
	if line.Ready = line.Plain || self.filter.Ready(); line.Ready {
		self.traced.Add(window.Stamp, line.Price)
		self.Out.Price = synapse.Double(line.Price)
	}
	if line.Period = 0; self.filter.Ready() {
		line.Period = self.filter.Period()
	}
	if line.Ready && previous != 0 && self.slope != previous {
		line.Turn = self.slope
	}
	return nil
}

func (self *Lowpass) Free() {
	self.Out.Line, self.Out.Price, self.traced = Line{}, 0, robot.NilLine{}
	self.filter, self.values, self.times = minimax.Filter{}, nil, nil
	self.taken, self.target, self.pace, self.slope = 0, 0, 0, 0
}

func (self *Lowpass) step() {
	window, line := self.In.Window, &self.Out.Line
	sample := window.Samples.Last().Price
	if line.Plain {
		if window.Samples.Length() > 1 {
			self.slope = direction(sample-line.Price, self.slope)
		}
		line.Price = sample
		return
	} else if self.filter.Ready() {
		self.glide()
		next := self.advance(sample, window.Held, window.Elapsed)
		self.slope, line.Price = direction(next-line.Price, self.slope), next
	}
	if target := float64(*self.In.Period); target != self.target {
		if self.target = target; !self.filter.Ready() && target > 2 &&
			self.filter.Design(minimax.Family(self.Conf.Family), self.Conf.Order, target) {
			self.start()
		}
	}
}

func (self *Lowpass) advance(sample, held, elapsed float64) float64 {
	if self.Out.Line.Clock {
		return self.filter.Advance(held, elapsed)
	}
	return self.filter.Step(sample)
}

// NOTE: glide moves the period of the filter a step towards the wanted one. The filter keeps its
// NOTE: state, so the line bends to the new period, it does not jump.
func (self *Lowpass) glide() {
	if period := self.filter.Period(); period == self.target || !(self.target > 2) {
		return
	} else if self.pace > 0 {
		self.filter.Tune(period * min(max(self.target/period, 1/(1+self.pace)), 1+self.pace))
	} else {
		self.filter.Tune(self.target)
	}
}

// NOTE: start runs the new filter over the window: the line begins where a filter that has always
// NOTE: been there would be.
func (self *Lowpass) start() {
	values, times := self.In.Window.fill(self.values, self.times)
	self.filter.Reset(values[0])
	previous, line := values[0], values[0]
	for index, value := range values {
		if previous = line; times == nil {
			line = self.filter.Step(value)
		} else if index > 0 {
			line = self.filter.Advance(values[index-1], times[index]-times[index-1])
		}
	}
	self.slope, self.Out.Line.Price = direction(line-previous, self.slope), line
}

func (self *Lowpass) Description() string {
	return "Minimax as it is: a causal low-pass filter of the samples (Bessel, Butterworth or " +
		"Chebyshev) at the period."
}
