package transform

import (
	"errors"
	"fmt"
	"math"

	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Restore draws the price back from its waves: Points values evenly in time from the first
// point of In to the last one, the waves plus the line of the trend of the points (Trend, as the
// transform removed it; none without Line). A wave stands for the stretch of frequencies about it,
// so the waves of the spectrum of a window give the price of that window and filtered waves give
// the filtered price. In are the points the waves were computed from: the phase of a wave is taken
// at the last of them.
type Restore struct {
	Conf struct {
		Points int   `default:"512" min:"2" max:"4096"`
		Trend  Trend `default:"ends"`
		Line   bool  `default:"true"`
	}
	In struct {
		Waves *synapse.Array[synapse.Wave]
		In    *synapse.Array[synapse.Point]
	}
	Out struct {
		Out synapse.Array[synapse.Point]
	}
	terms  []restoreTerm
	waves  uint64
	points uint64
}

type restoreTerm struct {
	value complex128
	turn  complex128
}

var (
	_ synapse.Block     = &Restore{}
	_ synapse.Describer = &Restore{}
)

func (self *Restore) Init(init *synapse.Init) error {
	var err error
	self.Free()
	conf := &self.Conf
	if init == nil || init.Arena == nil {
		return errors.New("unexpected <nil> arena")
	} else if self.In.Waves == nil {
		return errors.New("unexpected <nil> input 'Waves'")
	} else if self.In.In == nil {
		return errors.New("unexpected <nil> input 'In'")
	} else if conf.Points < 2 {
		return fmt.Errorf("invalid number of points (%v)", conf.Points)
	} else if conf.Trend < TrendMean || conf.Trend > TrendFit {
		return fmt.Errorf("invalid trend (%v)", conf.Trend)
	} else if self.Out.Out, err = synapse.NewArray[synapse.Point](init.Arena,
		conf.Points); err != nil {
		return fmt.Errorf("failed to create restored points: %w", err)
	}
	self.terms = make([]restoreTerm, 0, self.In.Waves.Capacity())
	return nil
}

func (self *Restore) Run() error {
	waves, input, output := self.In.Waves, self.In.In, &self.Out.Out
	if waves.Version() == self.waves && input.Version() == self.points {
		return nil
	}
	self.waves, self.points = waves.Version(), input.Version()
	output.Reset()
	if input.Length() < 2 {
		return nil
	}
	start, end := input.Get(0).Time.Microsecond(), input.Last().Time.Microsecond()
	if end <= start {
		return nil
	}
	span, count := float64(end-start)/1e6, self.Conf.Points
	step := span / float64(count-1)
	mean, slope := self.trend(span)
	self.prepare(span, step)
	for index := range count {
		seconds, value := step*float64(index), 0.0
		for offset := range self.terms {
			term := &self.terms[offset]
			value += real(term.value)
			term.value *= term.turn
		}
		if self.Conf.Line {
			value += mean + slope*(seconds-span/2)
		}
		output.Push(synapse.Point{Time: quote.NewTime(start+uint64(math.Round(seconds*1e6)), 0),
			Price: synapse.Double(value)})
	}
	return nil
}

func (self *Restore) Free() {
	self.Out.Out, self.terms, self.waves, self.points = synapse.Array[synapse.Point]{}, nil, 0, 0
}

// NOTE: trend is the line the transform removed: the mean of the price held between the points,
// the slope through the ends or the slope of least squares, as Fourier counts them.
func (self *Restore) trend(span float64) (float64, float64) {
	input := self.In.In
	area, moment, origin := 0.0, 0.0, input.Get(0).Time.Microsecond()
	iterator := input.First()
	previous := *iterator.Get()
	for iterator.Next(); iterator.Valid(); iterator.Next() {
		point := *iterator.Get()
		start := float64(previous.Time.Microsecond()-origin) / 1e6
		end := float64(point.Time.Microsecond()-origin) / 1e6
		area += float64(previous.Price) * (end - start)
		moment += float64(previous.Price) * (end*end - start*start) / 2
		previous = point
	}
	switch self.Conf.Trend {
	case TrendEnds:
		return area / span, float64(input.Last().Price-input.Get(0).Price) / span
	case TrendFit:
		return area / span, (moment - span/2*area) * 12 / (span * span * span)
	}
	return area / span, 0
}

// NOTE: prepare turns every wave into a term that starts at the first point and turns by one step:
// a wave counts span / 2 pi times the stretch of frequencies it stands for (half the way to each
// neighbour, the whole way to the only one at the ends), so that the waves of the harmonics of the
// window count once, as in a Fourier series.
func (self *Restore) prepare(span, step float64) {
	waves := self.In.Waves
	self.terms = self.terms[:0]
	count := waves.Length()
	omega := func(index int) float64 {
		return 2 * math.Pi / waves.Get(index).Period.Seconds()
	}
	for index := range count {
		wave := waves.Get(index)
		if wave.Period.Microsecond() == 0 {
			continue
		}
		width := 2 * math.Pi / span
		if count > 1 {
			low, high := max(index-1, 0), min(index+1, count-1)
			width = math.Abs(omega(high)-omega(low)) / float64(high-low)
		}
		speed := omega(index)
		sin, cos := math.Sincos(-speed * span)
		turnSin, turnCos := math.Sincos(speed * step)
		self.terms = append(self.terms, restoreTerm{
			value: wave.Value * complex(span*width/(2*math.Pi), 0) * complex(cos, sin),
			turn:  complex(turnCos, turnSin)})
	}
}

func (self *Restore) Description() string {
	return "The price built back from waves: the trend line of the points plus the waves, Points " +
		"values over the window."
}
