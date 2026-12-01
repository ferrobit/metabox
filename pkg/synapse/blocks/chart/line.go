package chart

import (
	"errors"
	"math"

	"orion.io/tools/metabox/pkg/robots/robot"
	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Line draws its input on the chart of the robot: over the prices, or in the pane of the
// Pane block it is linked to. The title is the name of the block when Title is empty. A point is
// added when the value changes, NaN draws nothing.
type Line struct {
	Conf struct {
		Title string
	}
	In struct {
		In   *synapse.Double
		Pane *synapse.Pane
	}
	line  robot.Line
	tick  *synapse.Tick
	value synapse.Double
	drawn bool
}

var (
	_ synapse.Block     = &Line{}
	_ synapse.Describer = &Line{}
)

func (self *Line) Init(init *synapse.Init) error {
	self.Free()
	if self.In.In == nil {
		return errors.New("unexpected <nil> input 'In'")
	} else if init == nil || init.Tick == nil {
		return errors.New("unexpected <nil> tick")
	}
	plot := robot.Plot{Key: init.Name, Title: titleOf(self.Conf.Title, init),
		Format: robot.FormatPrice}
	if self.In.Pane != nil {
		plot.Pane, plot.Format = self.In.Pane.Title, robot.FormatNumber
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

func (self *Line) Description() string {
	return "Draws a number as a line over the prices or in the linked pane."
}

func titleOf(title string, init *synapse.Init) string {
	if title == "" {
		return init.Name
	}
	return title
}
