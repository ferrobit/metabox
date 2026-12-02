package chart

import (
	"orion.io/tools/metabox/pkg/robots/robot"
	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Curve draws a series of points as a whole line of the moment: over the prices at their
// times, or across the whole width of the pane of the Pane block it is linked to. Points values
// (auto: as many as In is expected to hold, at most 4096) lie evenly in time from the first point
// to the last one, each the price of the last point not later. The chart shows the curve of the
// moment on the screen. Shown is for the chart: whether it shows the curve; the switch of the curve
// on the chart writes it into the scheme.
type Curve struct {
	Conf struct {
		Title  string
		Points synapse.AutoCount `default:"auto" min:"2" max:"4096"`
		Shown  bool              `default:"true"`
	}
	In struct {
		In   *synapse.Array[synapse.Point]
		Pane *synapse.Pane `optional:"true"`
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
	plot := robot.Plot{Key: init.Name, Title: titleOf(self.Conf.Title, init),
		Format: robot.FormatPrice}
	if self.In.Pane != nil {
		plot.Pane = self.In.Pane.Title
	}
	points := min(self.Conf.Points.Resolve(self.In.In.Info().Size, 512), 4096)
	self.curve, self.values = init.Chart().Curve(plot), make([]float64, points)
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
