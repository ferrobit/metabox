package chart

import (
	"errors"
	"fmt"

	"orion.io/tools/metabox/pkg/robots/robot"
	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Curve draws a series of points as a whole line of the moment: over the prices, or in the
// pane of the Pane block it is linked to (where a spectrum is, as the window of the spectrum).
// Points values lie evenly in time from the first point to the last one, each the price of the
// last point not later. The chart shows the curve of the moment on the screen.
type Curve struct {
	Conf struct {
		Title  string
		Points int `default:"512" min:"2" max:"4096"`
	}
	In struct {
		In   *synapse.Array[synapse.Point]
		Pane *synapse.Pane
	}
	curve   robot.Curve
	values  []float64
	version uint64
}

var (
	_ synapse.Block     = &Curve{}
	_ synapse.Describer = &Curve{}
)

func (self *Curve) Init(init *synapse.Init) error {
	self.Free()
	if self.In.In == nil {
		return errors.New("unexpected <nil> input 'In'")
	} else if init == nil {
		return errors.New("unexpected <nil> init")
	} else if self.Conf.Points < 2 {
		return fmt.Errorf("invalid number of points (%v)", self.Conf.Points)
	}
	plot := robot.Plot{Key: init.Name, Title: titleOf(self.Conf.Title, init),
		Format: robot.FormatPrice}
	if self.In.Pane != nil {
		plot.Pane = self.In.Pane.Title
	}
	if chart := init.Settings.Chart; chart != nil {
		self.curve = chart.Curve(plot)
	}
	self.values = make([]float64, self.Conf.Points)
	return nil
}

func (self *Curve) Run() error {
	input := self.In.In
	if input.Version() == self.version {
		return nil
	} else if self.version = input.Version(); input.Length() < 2 {
		return nil
	}
	start, end := input.Get(0).Time.Microsecond(), input.Last().Time.Microsecond()
	if end <= start {
		return nil
	}
	iterator, last := input.First(), len(self.values)-1
	held := float64(iterator.Get().Price)
	for index := range self.values {
		moment := start + (end-start)*uint64(index)/uint64(last)
		for ; iterator.Valid() && iterator.Get().Time.Microsecond() <= moment; iterator.Next() {
			held = float64(iterator.Get().Price)
		}
		self.values[index] = held
	}
	self.curve.Draw(int64(end/1000), int64((end-start)/1000), self.values)
	return nil
}

func (self *Curve) Free() {
	self.curve, self.values, self.version = robot.NilCurve{}, nil, 0
}

func (self *Curve) Description() string {
	return "Draws a series as a whole line of the moment, over the prices or in the linked pane."
}
