package chart

import (
	"math"

	"orion.io/tools/metabox/pkg/robots/robot"
	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Line draws its input on the chart of the robot: over the prices, or in the pane of the
// Pane block it is linked to. The title is the name of the block when Title is empty. A point is
// added when the value changes, NaN draws nothing. Shown is for the chart: whether it shows the
// line; the switch of the line on the chart writes it into the scheme.
type Line struct {
	Conf struct {
		Title string
		Shown bool `default:"true"`
	}
	In struct {
		In   *synapse.Double
		Pane *synapse.Pane `optional:"true"`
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
	plot := robot.Plot{Key: init.Name, Title: titleOf(self.Conf.Title, init),
		Format: robot.FormatPrice}
	if self.In.Pane != nil {
		plot.Pane, plot.Format = self.In.Pane.Title, robot.FormatNumber
	}
	self.line, self.tick = init.Chart().Line(plot), init.Tick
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
