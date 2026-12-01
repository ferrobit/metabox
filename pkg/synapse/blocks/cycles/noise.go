package cycles

import (
	"errors"
	"fmt"

	"orion.io/tools/metabox/pkg/robots/minimax"
	"orion.io/tools/metabox/pkg/robots/robot"
	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Noise measures the noise of the window at every look of the Dip block: the window without
// NOTE: its waves shorter than the period of the filter is the restored price (hindsight: every
// NOTE: point of it knows the prices on both sides of it), what is left of the prices is the
// NOTE: noise. Its largest rise over the restored price and its largest fall under it, times Band,
// NOTE: are the levels over and under the line that the price has to pass (0: no band, nor with a
// NOTE: line that is the price itself). The chart shows the restored price (Restore) and the band.
type Noise struct {
	Conf struct {
		Band    synapse.Double `default:"1.2" min:"0" max:"100"`
		Restore bool           `default:"true"`
	}
	In struct {
		Window   *Window
		Spectrum *Spectrum
		Line     *Line
	}
	Out struct {
		Band Band
	}
	curve    robot.Curve
	top      robot.Line
	bottom   robot.Line
	restored []float64
	values   []float64
	times    []float64
	taken    uint64
	fits     uint64
	restore  bool
}

var (
	_ synapse.Block     = &Noise{}
	_ synapse.Describer = &Noise{}
)

func (self *Noise) Init(init *synapse.Init) error {
	self.Free()
	conf := &self.Conf
	if init == nil {
		return errors.New("unexpected <nil> init")
	} else if self.In.Window == nil {
		return errors.New("unexpected <nil> input 'Window'")
	} else if self.In.Spectrum == nil {
		return errors.New("unexpected <nil> input 'Spectrum'")
	} else if self.In.Line == nil {
		return errors.New("unexpected <nil> input 'Line'")
	} else if !(conf.Band >= 0 && conf.Band <= minimax.MaxBand) {
		return fmt.Errorf("invalid noise multiplier (%v)", conf.Band)
	}
	size, plain := self.In.Window.Samples.Capacity(), self.In.Line.Plain
	self.values, self.times = make([]float64, size), make([]float64, size)
	self.restored = make([]float64, minimax.CurvePoints)
	self.Out.Band.On, self.restore = conf.Band > 0 && !plain, conf.Restore && !plain
	chart := init.Settings.Chart
	if chart == nil {
		return nil
	}
	if self.restore {
		self.curve = chart.Curve(robot.Plot{Key: init.Name + "-restored", Title: "Restored price",
			Format: robot.FormatPrice})
	}
	if self.Out.Band.On {
		self.top = chart.Line(robot.Plot{Key: init.Name + "-upper", Title: "Upper level",
			Format: robot.FormatPrice, Fill: init.Name + "-lower"})
		self.bottom = chart.Line(robot.Plot{Key: init.Name + "-lower", Title: "Lower level",
			Format: robot.FormatPrice})
	}
	return nil
}

func (self *Noise) Run() error {
	window, spectrum, line, band := self.In.Window, self.In.Spectrum, self.In.Line, &self.Out.Band
	if window.Taken == self.taken {
		return nil
	}
	self.taken = window.Taken
	if spectrum.Fits != self.fits {
		self.fits = spectrum.Fits
		if span := spectrum.Span(); line.Period > 0 && span > 0 &&
			spectrum.Restore(span/line.Period, self.restored) {
			if self.restore {
				self.curve.Draw(window.Stamp, window.Reach, self.restored)
			}
			if band.On {
				self.gauge()
			}
		}
	}
	if band.Gated {
		self.top.Add(window.Stamp, line.Price+band.Above)
		self.bottom.Add(window.Stamp, line.Price-band.Below)
	}
	return nil
}

func (self *Noise) Free() {
	self.Out.Band, self.curve, self.top, self.bottom = Band{}, robot.NilCurve{}, robot.NilLine{},
		robot.NilLine{}
	self.restored, self.values, self.times = nil, nil, nil
	self.taken, self.fits, self.restore = 0, 0, false
}

// NOTE: gauge takes the noise of the window: what is left of its prices without the restored
// NOTE: price. The largest rise over the restored price and the largest fall under it, times the
// NOTE: multiplier, are the levels over and under the line.
func (self *Noise) gauge() {
	values, times := self.In.Window.fill(self.values, self.times)
	restored, band := self.restored, &self.Out.Band
	last, points := len(values)-1, len(restored)-1
	up, down, span := 0.0, 0.0, 0.0
	if times != nil {
		span = times[last] - times[0]
	}
	for index, value := range values {
		place := float64(index) / float64(max(last, 1)) * float64(points)
		if span > 0 {
			place = (times[index] - times[0]) / span * float64(points)
		}
		lower := min(int(place), points-1)
		smooth := restored[lower] + (restored[lower+1]-restored[lower])*(place-float64(lower))
		up, down = max(up, value-smooth), max(down, smooth-value)
	}
	multiplier := float64(self.Conf.Band)
	band.Rise, band.Fall = up, down
	band.Above, band.Below, band.Gated = up*multiplier, down*multiplier, true
}

func (self *Noise) Description() string {
	return "Minimax as it is: the band of the noise around the line, from the window less its long " +
		"waves."
}
