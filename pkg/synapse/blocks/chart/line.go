package chart

import (
	"errors"
	"math"

	"orion.io/tools/metabox/pkg/robots/robot"
	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Line draws its input on the chart of the robot: over the prices, or in a pane under them
// when Pane names it. The title is the name of the block when Title is empty. A point is added
// when the value changes, NaN draws nothing.
type Line struct {
	Conf struct {
		Title string
		Pane  string
	}
	In struct {
		In *synapse.Double
	}
	line  robot.Line
	tick  *synapse.Tick
	value synapse.Double
	drawn bool
}

var _ synapse.Block = &Line{}

func (self *Line) Init(init *synapse.Init) error {
	self.Free()
	if self.In.In == nil {
		return errors.New("unexpected <nil> input 'In'")
	} else if init == nil || init.Tick == nil {
		return errors.New("unexpected <nil> tick")
	}
	plot := robot.Plot{Key: init.Name, Title: self.Conf.Title, Pane: self.Conf.Pane,
		Format: robot.FormatPrice}
	if plot.Title == "" {
		plot.Title = init.Name
	}
	if plot.Pane != "" {
		plot.Format = robot.FormatNumber
	}
	if chart := init.Settings.Chart; chart != nil {
		self.line = chart.Line(plot)
	}
	self.tick = init.Tick
	return nil
}

func (self *Line) Run() error {
	value := *self.In.In
	if math.IsNaN(float64(value)) || self.drawn && value == self.value {
		return nil
	}
	self.line.Add(int64(self.tick.Time.Microsecond()/1000), float64(value))
	self.value, self.drawn = value, true
	return nil
}

func (self *Line) Free() {
	self.line, self.tick, self.value, self.drawn = robot.NilLine{}, nil, 0, false
}
