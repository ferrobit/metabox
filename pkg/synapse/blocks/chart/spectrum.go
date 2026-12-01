package chart

import (
	"math"
	"math/cmplx"

	"orion.io/tools/metabox/pkg/robots/robot"
	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Spectrum draws the amplitudes of waves (Fourier, Wavelet, Filter) in a pane under the
// prices: the pane of the Pane block it is linked to, else a pane of its own named by its title
// (the name of the block when Title is empty). The periods lie on a log scale, the longest on the
// left: waves on another grid (the harmonics of a window) are drawn through, spectrumCells levels
// between two of them. Period, when it is linked, is marked (seconds: the Dip block finds one).
// The chart draws the levels in decibels under the loudest one of the pane, down to -60. Shown is
// for the chart: whether it shows the spectrum; its switch on the chart writes it into the scheme.
type Spectrum struct {
	Conf struct {
		Title string
		Shown bool `default:"true"`
	}
	In struct {
		In     *synapse.Array[synapse.Wave]
		Pane   *synapse.Pane   `optional:"true"`
		Period *synapse.Double `optional:"true"`
	}
	picture robot.Spectrum
	tick    *synapse.Tick
	levels  []float64
	logs    []float64
	cells   []float64
	drawn   uint64
}

const spectrumCells = 8

var (
	_ synapse.Block     = &Spectrum{}
	_ synapse.Describer = &Spectrum{}
)

func (self *Spectrum) Init(init *synapse.Init) error {
	self.Free()
	plot := robot.Plot{Key: init.Name, Title: titleOf(self.Conf.Title, init), Unit: "seconds"}
	if plot.Pane = plot.Title; self.In.Pane != nil {
		plot.Pane = self.In.Pane.Title
	}
	self.picture, self.tick = init.Chart().Spectrum(plot), init.Tick
	return nil
}

func (self *Spectrum) Run() error {
	if waves := self.In.In; waves.Version() != self.drawn {
		self.drawn = waves.Version()
		self.draw()
	}
	return nil
}

func (self *Spectrum) Free() {
	self.picture, self.tick, self.levels, self.logs, self.cells = robot.NilSpectrum{}, nil, nil,
		nil, nil
	self.drawn = 0
}

// NOTE: draw gives the chart the levels from the longest wave to the shortest one: the window is
// the longest period (seconds), so that the chart tells the periods in time.
func (self *Spectrum) draw() {
	waves := self.In.In
	count := waves.Length()
	if count < 2 {
		return
	}
	first, last := waves.Get(0).Period.Seconds(), waves.Get(count-1).Period.Seconds()
	longest, shortest := max(first, last), min(first, last)
	if !(shortest > 0) || longest == shortest {
		return
	} else if len(self.levels) < count {
		self.levels, self.logs = make([]float64, count), make([]float64, count)
	}
	for index := range count {
		wave := waves.Get(index)
		if first < last {
			wave = waves.Get(count - 1 - index)
		}
		self.levels[index], self.logs[index] = cmplx.Abs(wave.Value), math.Log(wave.Period.Seconds())
	}
	levels := self.levels[:count]
	if !self.even(count) {
		levels = self.resample(count)
	}
	picked := 0.0
	if self.In.Period != nil && *self.In.Period > 0 {
		picked = float64(*self.In.Period)
	}
	self.picture.Set(int64(self.tick.Time.Microsecond()/1000), levels, longest/shortest, longest,
		picked, int64(longest*1000))
}

// NOTE: even tells whether the periods lie evenly on a log scale, as the chart wants them.
func (self *Spectrum) even(count int) bool {
	step := (self.logs[count-1] - self.logs[0]) / float64(count-1)
	for index := 1; index < count; index++ {
		if math.Abs(self.logs[index]-self.logs[index-1]-step) > 1e-6*math.Abs(step) {
			return false
		}
	}
	return true
}

// NOTE: resample draws the levels through the waves evenly on a log scale of the periods, the
// level between two waves on the straight line between them.
func (self *Spectrum) resample(count int) []float64 {
	size := spectrumCells*(count-1) + 1
	if len(self.cells) < size {
		self.cells = make([]float64, size)
	}
	cells, place := self.cells[:size], 0
	for index := range size {
		value := self.logs[0] + (self.logs[count-1]-self.logs[0])*float64(index)/float64(size-1)
		for place < count-2 && self.logs[place+1] >= value {
			place++
		}
		share := 0.0
		if width := self.logs[place] - self.logs[place+1]; width > 0 {
			share = min(max((self.logs[place]-value)/width, 0), 1)
		}
		cells[index] = self.levels[place] + (self.levels[place+1]-self.levels[place])*share
	}
	return cells
}

func (self *Spectrum) Description() string {
	return "Draws the amplitudes of waves in a pane by their periods and marks the linked period."
}
