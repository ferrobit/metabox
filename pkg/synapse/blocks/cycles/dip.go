package cycles

import (
	"errors"
	"fmt"
	"math"

	"orion.io/tools/metabox/pkg/robots/minimax"
	"orion.io/tools/metabox/pkg/robots/robot"
	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Dip looks at the spectrum of the window every Refit samples: the Fourier spectrum of the
// NOTE: window, or the running wavelets that take every sample (Cycles periods long). It blends
// NOTE: the spectrum into the average of the recent ones (about Memory windows, 0: none) and finds
// NOTE: the first dip of the average from the long waves: Period is its period, seconds by the
// NOTE: clock or samples, or the Period of the configuration when it is given by hand. A dip of
// NOTE: Depth dB counts, a dip that moved less than Change percent keeps the period. Spectrum is
// NOTE: the Fourier spectrum of the last look. The chart shows the spectrum and the window it was
// NOTE: computed from in a pane.
type Dip struct {
	Conf struct {
		Method Method         `default:"fourier"`
		Waves  int            `default:"64" min:"2"`
		Cycles synapse.Double `default:"4" min:"0.5" max:"64"`
		Memory synapse.Double `default:"2" min:"0" max:"1000"`
		Refit  int            `default:"16" min:"1"`
		Depth  synapse.Double `default:"0" min:"0" max:"60"`
		Change synapse.Double `default:"20" min:"0" max:"100"`
		Period synapse.Double `default:"0" min:"0"`
	}
	In struct {
		Window *Window
	}
	Out struct {
		Period   synapse.Double
		Spectrum Spectrum
	}
	journal   robot.Journal
	picture   robot.Spectrum
	curve     robot.Curve
	spectrum  minimax.Spectrum
	running   minimax.Spectrum
	scalogram minimax.Scalogram
	values    []float64
	times     []float64
	moments   []float64
	shown     []float64
	taken     uint64
	elapsed   int
	looked    bool
	silent    bool
}

var (
	_ synapse.Block     = &Dip{}
	_ synapse.Describer = &Dip{}
)

func (self *Dip) Init(init *synapse.Init) error {
	self.Free()
	conf, window := &self.Conf, self.In.Window
	if init == nil {
		return errors.New("unexpected <nil> init")
	} else if window == nil {
		return errors.New("unexpected <nil> input 'Window'")
	}
	size := window.Samples.Capacity()
	if conf.Waves < 2 || conf.Waves > size/2 {
		return fmt.Errorf("invalid number of waves (%v)", conf.Waves)
	} else if conf.Method != MethodFourier && conf.Method != MethodWavelets {
		return fmt.Errorf("invalid spectrum (%v)", conf.Method)
	} else if !(conf.Cycles >= minimax.MinCycles && conf.Cycles <= minimax.MaxCycles) {
		return fmt.Errorf("invalid wavelet length (%v)", conf.Cycles)
	} else if !(conf.Memory >= 0 && conf.Memory <= minimax.MaxMemory) {
		return fmt.Errorf("invalid spectrum averaging (%v)", conf.Memory)
	} else if conf.Refit < 1 {
		return fmt.Errorf("invalid refit (%v)", conf.Refit)
	} else if !(conf.Depth >= 0 && conf.Depth <= minimax.MaxDepth) {
		return fmt.Errorf("invalid dip depth (%v)", conf.Depth)
	} else if !(conf.Change >= 0 && conf.Change <= 100) {
		return fmt.Errorf("invalid period dead band (%v)", conf.Change)
	} else if conf.Period != 0 && !(conf.Period > 2 && conf.Period <= minimax.MaxPeriod) {
		return fmt.Errorf("invalid filter period (%v)", conf.Period)
	}
	cells := min(size, minimax.CellsPerWave*conf.Waves+1)
	self.spectrum = minimax.MakeSpectrum(cells)
	if conf.Method == MethodWavelets {
		self.running, self.scalogram = minimax.MakeSpectrum(cells), minimax.MakeScalogram()
	}
	self.values, self.times = make([]float64, size), make([]float64, size)
	self.shown = make([]float64, min(size, minimax.WindowPoints))
	self.Out.Spectrum = Spectrum{analysis: &self.spectrum}
	if self.journal = init.Settings.Journal; self.journal == nil {
		self.journal = robot.NilJournal{}
	}
	if chart := init.Settings.Chart; chart != nil {
		self.picture = chart.Spectrum(robot.Plot{Key: init.Name, Title: "Amplitude",
			Pane: paneNames[conf.Method], Unit: unit(window.Every)})
		self.curve = chart.Curve(robot.Plot{Key: init.Name + "-window", Title: "Price in the window",
			Pane: paneNames[conf.Method], Format: robot.FormatPrice})
	}
	return nil
}

func (self *Dip) Run() error {
	window := self.In.Window
	if window.Taken == self.taken {
		return nil
	} else if self.taken = window.Taken; !window.Begun {
		return nil
	}
	if self.scalogram.Ready() {
		self.scalogram.Add(window.Samples.Last().Price, window.Elapsed)
	}
	if self.elapsed++; (!self.looked || self.elapsed >= self.Conf.Refit) && window.Whole {
		self.elapsed, self.looked = 0, true
		self.fit()
	}
	return nil
}

func (self *Dip) Free() {
	self.Out.Period, self.Out.Spectrum = 0, Spectrum{}
	self.journal, self.picture, self.curve = robot.NilJournal{}, robot.NilSpectrum{},
		robot.NilCurve{}
	self.spectrum, self.running, self.scalogram = minimax.Spectrum{}, minimax.Spectrum{},
		minimax.Scalogram{}
	self.values, self.times, self.moments, self.shown = nil, nil, nil, nil
	self.taken, self.elapsed, self.looked, self.silent = 0, 0, false, false
}

// NOTE: fit looks at the spectrum again and shows it with the period that was found (0 while there
// NOTE: is none) and the time the window of the spectrum covers, and the prices of the window in
// NOTE: the same pane: the chart shows what the spectrum was computed from.
func (self *Dip) fit() {
	window := self.In.Window
	shown := self.choose()
	picked, span := 0.0, window.Reach
	if period := float64(self.Out.Period); shown.Span > 0 && period > 0 {
		picked = period * float64(shown.Length) / shown.Span
	}
	if window.Clock && shown.Span > 0 {
		span = int64(shown.Span * 1000)
	}
	self.picture.Set(window.Stamp, shown.Level, float64(shown.Top), float64(shown.Length), picked,
		span)
	self.curve.Draw(window.Stamp, window.Reach, self.thin())
	self.Out.Spectrum.Fits++
}

// NOTE: choose finds the period at the first dip of the averaged spectrum, or the period given by
// NOTE: hand. The result is the spectrum that was looked at.
func (self *Dip) choose() *minimax.Spectrum {
	conf := &self.Conf
	self.values, self.moments = self.In.Window.fill(self.values, self.times)
	share, change := 1.0, float64(conf.Change)/100
	if memory := float64(conf.Memory); memory > 0 {
		share = min(1, float64(conf.Refit)/(float64(len(self.values))*memory))
	}
	shown, computed := &self.spectrum, self.spectrum.Compute(self.moments, self.values, conf.Waves)
	if conf.Method == MethodWavelets {
		if shown = &self.running; !self.scalogram.Ready() {
			self.warm()
		}
		computed = self.scalogram.Fill(shown, len(self.values)-1)
	}
	period, point, found := 0.0, -1, false
	if computed {
		shown.Average(share)
		period, point, found = shown.FirstDip(float64(conf.Depth))
	}
	if manual := float64(conf.Period); manual > 0 {
		period, found = manual, true
	}
	if target := float64(self.Out.Period); !found || !(period > 2) {
		if !self.silent && target == 0 {
			self.silent = true
			self.journal.Record(robot.LevelWarning, "the spectrum has no dip: no period")
		}
		return shown
	} else if self.silent = false; target > 0 && math.Abs(period-target) <= target*change {
		return shown
	}
	self.Out.Period = synapse.Double(period)
	if units := measure(self.In.Window.Clock); conf.Period > 0 {
		self.journal.Record(robot.LevelInfo, fmt.Sprintf("the period of %.1f %v, given by hand",
			period, units))
	} else {
		self.journal.Record(robot.LevelInfo, fmt.Sprintf("first dip at %.1f waves per window: "+
			"the period goes to %.1f %v", shown.Frequency(point), period, units))
	}
	return shown
}

// NOTE: warm starts the wavelets from the window: their longest wave is as long as the window was
// NOTE: asked for (as long as it is now when it is counted in samples or cut by their number), and
// NOTE: they take its samples one by one as if they had been there.
func (self *Dip) warm() {
	window, values, times := self.In.Window, self.values, self.moments
	span := float64(len(values) - 1)
	if window.Clock {
		span = times[len(times)-1] - times[0]
	}
	if window.Clock && !window.Short {
		span = max(span, float64(window.Span)/1000)
	}
	if !self.scalogram.Design(span, self.Conf.Waves, float64(self.Conf.Cycles)) {
		return
	}
	for index, value := range values {
		if elapsed := 1.0; index > 0 && window.Clock {
			self.scalogram.Add(value, times[index]-times[index-1])
		} else {
			self.scalogram.Add(value, elapsed)
		}
	}
}

// NOTE: thin lays the window over the points of its picture: evenly over its time by the clock (a
// NOTE: price stands until the next sample), evenly over its samples otherwise.
func (self *Dip) thin() []float64 {
	values, times := self.values, self.moments
	last, place := len(values)-1, 0
	self.shown = self.shown[:min(len(values), cap(self.shown))]
	for index := range self.shown {
		share := float64(index) / float64(max(len(self.shown)-1, 1))
		if times != nil {
			moment := times[last] - (times[last]-times[0])*(1-share)
			for place < last && times[place+1] <= moment {
				place++
			}
		} else {
			place = int(math.Round(share * float64(last)))
		}
		self.shown[index] = values[place]
	}
	return self.shown
}

func (self *Dip) Description() string {
	return "Minimax as it is: the first dip of the averaged spectrum of the window as the period of " +
		"the filter."
}
