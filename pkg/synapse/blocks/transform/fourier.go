package transform

import (
	"errors"
	"fmt"
	"math"

	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Fourier takes the spectrum of the price held between the points of In, from the first
// point to the last one, less the line of the trend. The grid of the window gives the harmonics of
// the time In covers: its whole length, a half of it and so on, Waves of them; the log grid gives
// Waves periods from PeriodMin to PeriodMax evenly on a log scale. A wave is the amplitude and the
// phase at the last point; the shortest wave comes first. One new point costs a step for every
// wave while the length of In stays (a History with a span keeps it), else the spectrum is taken
// again from all the points.
type Fourier struct {
	Conf struct {
		Waves     int            `default:"64" min:"1" max:"1024"`
		Grid      Grid           `default:"window"`
		PeriodMin synapse.Period `default:"1s"`
		PeriodMax synapse.Period `default:"10m"`
		Trend     Trend          `default:"ends"`
	}
	In struct {
		In *synapse.Array[synapse.Point]
	}
	Out struct {
		Out synapse.Array[synapse.Wave]
	}
	bins    synapse.Array[fourierBin]
	first   synapse.Point
	last    synapse.Point
	next    uint64
	length  int
	pushed  uint64
	version uint64
	origin  uint64
	start   uint64
	span    uint64
	area    float64
	moment  float64
	runs    int
}

type fourierBin struct {
	period synapse.Period
	omega  float64
	sum    complex128
	first  complex128
	last   complex128
}

var (
	_ synapse.Block     = &Fourier{}
	_ synapse.Describer = &Fourier{}
)

func (self *Fourier) Init(init *synapse.Init) error {
	var err error
	self.Free()
	conf := &self.Conf
	if init == nil || init.Arena == nil {
		return errors.New("unexpected <nil> arena")
	} else if self.In.In == nil {
		return errors.New("unexpected <nil> input 'In'")
	} else if conf.Grid != GridLog && conf.Grid != GridWindow {
		return fmt.Errorf("invalid grid (%v)", conf.Grid)
	} else if conf.Grid == GridLog && (conf.PeriodMin.Microsecond() == 0 ||
		conf.PeriodMax.Microsecond() < conf.PeriodMin.Microsecond()) {
		return fmt.Errorf("invalid periods (%v - %v)", conf.PeriodMin, conf.PeriodMax)
	} else if conf.Trend < TrendMean || conf.Trend > TrendFit {
		return fmt.Errorf("invalid trend (%v)", conf.Trend)
	} else if self.Out.Out, err = synapse.NewArray[synapse.Wave](init.Arena,
		conf.Waves); err != nil {
		return fmt.Errorf("failed to create fourier output: %w", err)
	} else if self.bins, err = synapse.NewArray[fourierBin](init.Arena, conf.Waves); err != nil {
		return fmt.Errorf("failed to create fourier bins: %w", err)
	}
	ratio := conf.PeriodMax.Seconds() / conf.PeriodMin.Seconds()
	for index := range conf.Waves {
		if conf.Grid == GridWindow {
			self.bins.Push(fourierBin{})
			continue
		}
		seconds := conf.PeriodMin.Seconds() * math.Pow(ratio,
			float64(index)/float64(max(conf.Waves-1, 1)))
		self.bins.Push(fourierBin{period: quote.NewPeriod(uint64(math.Round(seconds * 1e6))),
			omega: 2 * math.Pi / seconds})
	}
	return nil
}

// NOTE: Run counts the new points by Pushed: one new point slides the spectrum, the start of the
// window moves to the time of the first point (the price the first point held before it leaves the
// sums, and the price of a point that left), anything else takes it again.
func (self *Fourier) Run() error {
	input := self.In.In
	if input.Version() == self.version {
		return nil
	}
	self.version = input.Version()
	length := input.Length()
	if length < 2 || input.Last().Time.Microsecond() <= input.Get(0).Time.Microsecond() {
		self.length = 0
		self.Out.Out.Reset()
		return nil
	}
	first, last, pushed := input.Get(0), input.Last(), input.Pushed()
	added := int(pushed - self.pushed)
	if removed := self.length + added - length; self.length < 2 || pushed < self.pushed ||
		added != 1 || removed < 0 || removed > 1 || self.runs >= input.Capacity() ||
		first.Time.Microsecond() < self.first.Time.Microsecond() ||
		last.Time.Microsecond() < self.last.Time.Microsecond() ||
		self.Conf.Grid == GridWindow &&
			last.Time.Microsecond()-first.Time.Microsecond() != self.span {
		self.refresh()
	} else {
		self.slide(first, last, removed == 1)
	}
	self.first, self.last, self.length, self.pushed = first, last, length, pushed
	self.next = input.Get(1).Time.Microsecond()
	self.publish()
	return nil
}

func (self *Fourier) Free() {
	self.Out.Out = synapse.Array[synapse.Wave]{}
	self.bins = synapse.Array[fourierBin]{}
	self.length, self.pushed, self.version, self.span = 0, 0, 0, 0
}

func (self *Fourier) seconds(microsecond uint64) float64 {
	return float64(int64(microsecond)-int64(self.origin)) / 1e6
}

// NOTE: harmonics sets the waves of the grid of the window: the harmonic k of the span, the
// shortest first.
func (self *Fourier) harmonics(span uint64) {
	harmonic := self.bins.Length()
	self.span = span
	for iterator := self.bins.First(); iterator.Valid(); iterator.Next() {
		bin := iterator.Get()
		bin.period = quote.NewPeriod(uint64(math.Round(float64(span) / float64(harmonic))))
		bin.omega = 2 * math.Pi * float64(harmonic) / (float64(span) / 1e6)
		harmonic--
	}
}

func (self *Fourier) refresh() {
	input := self.In.In
	first := input.Get(0)
	self.origin, self.area, self.moment, self.runs = first.Time.Microsecond(), 0, 0, 0
	self.start = self.origin
	if self.Conf.Grid == GridWindow {
		self.harmonics(input.Last().Time.Microsecond() - first.Time.Microsecond())
	}
	for iterator := self.bins.First(); iterator.Valid(); iterator.Next() {
		bin := iterator.Get()
		bin.sum, bin.first, bin.last = 0, 1, 1
	}
	iterator := input.First()
	previous := *iterator.Get()
	for iterator.Next(); iterator.Valid(); iterator.Next() {
		point := *iterator.Get()
		self.add(previous, point)
		previous = point
	}
}

// NOTE: slide adds the price held from the last point to the new one and takes away the stretch
// the start of the window has left: the first point held its price until the time of the next one,
// that one held its own price on when it has become the first.
func (self *Fourier) slide(first, last synapse.Point, removed bool) {
	self.runs++
	self.add(self.last, last)
	if end := first.Time.Microsecond(); removed {
		self.take(self.first.Price, min(self.next, end))
		self.take(first.Price, end)
	} else {
		self.take(self.first.Price, end)
	}
}

func (self *Fourier) add(previous, point synapse.Point) {
	start, end := self.seconds(previous.Time.Microsecond()), self.seconds(point.Time.Microsecond())
	self.area += float64(previous.Price) * (end - start)
	self.moment += float64(previous.Price) * (end*end - start*start) / 2
	for iterator := self.bins.First(); iterator.Valid(); iterator.Next() {
		bin := iterator.Get()
		next := rotation(bin.omega, end)
		bin.sum += complex(float64(previous.Price), 0) * segment(bin.omega, bin.last, next)
		bin.last = next
	}
}

func (self *Fourier) take(price synapse.Double, microsecond uint64) {
	if microsecond <= self.start {
		return
	}
	start, end := self.seconds(self.start), self.seconds(microsecond)
	self.area -= float64(price) * (end - start)
	self.moment -= float64(price) * (end*end - start*start) / 2
	for iterator := self.bins.First(); iterator.Valid(); iterator.Next() {
		bin := iterator.Get()
		next := rotation(bin.omega, end)
		bin.sum -= complex(float64(price), 0) * segment(bin.omega, bin.first, next)
		bin.first = next
	}
	self.start = microsecond
}

func (self *Fourier) publish() {
	output := &self.Out.Out
	output.Reset()
	start, end := self.seconds(self.start), self.seconds(self.last.Time.Microsecond())
	span := end - start
	if span <= 0 {
		return
	}
	middle, slope := (start+end)/2, 0.0
	switch self.Conf.Trend {
	case TrendEnds:
		slope = float64(self.last.Price-self.first.Price) / span
	case TrendFit:
		slope = (self.moment - middle*self.area) * 12 / (span * span * span)
	}
	mean := complex(self.area/span, 0)
	for iterator := self.bins.First(); iterator.Valid(); iterator.Next() {
		bin := iterator.Get()
		window := segment(bin.omega, bin.first, bin.last)
		line := ramp(bin.omega, start, end, bin.first, bin.last) - complex(middle, 0)*window
		sum := bin.sum - mean*window - complex(slope, 0)*line
		output.Push(synapse.Wave{Period: bin.period,
			Value: sum * complex(real(bin.last)*2/span, -imag(bin.last)*2/span)})
	}
}

func (self *Fourier) Description() string {
	return "The spectrum of a series less its trend: amplitudes and phases of the harmonics of the " +
		"window or of periods on a log scale."
}

func rotation(omega, seconds float64) complex128 {
	sin, cos := math.Sincos(omega * seconds)
	return complex(cos, -sin)
}

func segment(omega float64, start, end complex128) complex128 {
	return (start - end) * complex(0, -1/omega)
}

func ramp(omega, start, end float64, first, last complex128) complex128 {
	square := 1 / (omega * omega)
	return last*complex(square, end/omega) - first*complex(square, start/omega)
}
