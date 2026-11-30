package transform

import (
	"errors"
	"fmt"
	"math"

	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/synapse"
)

type Fourier struct {
	Conf struct {
		Waves     int            `default:"64" min:"1" max:"1024"`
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
	bins   synapse.Array[fourierBin]
	first  synapse.Point
	last   synapse.Point
	length int
	origin uint64
	area   float64
	moment float64
	runs   int
}

type fourierBin struct {
	period synapse.Period
	omega  float64
	sum    complex128
	first  complex128
	last   complex128
}

var _ synapse.Block = &Fourier{}

func (self *Fourier) Init(init *synapse.Init) error {
	var err error
	self.Free()
	conf := &self.Conf
	if init == nil || init.Arena == nil {
		return errors.New("unexpected <nil> arena")
	} else if self.In.In == nil {
		return errors.New("unexpected <nil> input 'In'")
	} else if conf.PeriodMin.Microsecond() == 0 || conf.PeriodMax.Microsecond() <
		conf.PeriodMin.Microsecond() {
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
		seconds := conf.PeriodMin.Seconds() * math.Pow(ratio,
			float64(index)/float64(max(conf.Waves-1, 1)))
		self.bins.Push(fourierBin{period: quote.NewPeriod(uint64(math.Round(seconds * 1e6))),
			omega: 2 * math.Pi / seconds})
	}
	return nil
}

func (self *Fourier) Run() error {
	input := self.In.In
	length := input.Length()
	if length < 2 {
		self.length = 0
		self.Out.Out.Reset()
		return nil
	}
	added := 0
	for added < length && (self.length == 0 ||
		input.Get(length-1-added).Time.Microsecond() > self.last.Time.Microsecond()) {
		added++
	}
	if added == 0 {
		return nil
	}
	first, last := input.Get(0), input.Last()
	if removed := self.length + added - length; self.length < 2 || added != 1 || removed > 1 ||
		self.runs >= input.Capacity() {
		self.refresh()
	} else {
		self.slide(first, last, removed == 1)
	}
	self.first, self.last, self.length = first, last, length
	self.publish()
	return nil
}

func (self *Fourier) Free() {
	self.Out.Out = synapse.Array[synapse.Wave]{}
	self.bins = synapse.Array[fourierBin]{}
	self.length = 0
}

func (self *Fourier) seconds(point synapse.Point) float64 {
	return float64(int64(point.Time.Microsecond())-int64(self.origin)) / 1e6
}

func (self *Fourier) refresh() {
	input := self.In.In
	first := input.Get(0)
	self.origin, self.area, self.moment, self.runs = first.Time.Microsecond(), 0, 0, 0
	for iterator := self.bins.First(); iterator.Valid(); iterator.Next() {
		bin := iterator.Get()
		bin.sum, bin.first = 0, rotation(bin.omega, self.seconds(first))
		bin.last = bin.first
	}
	iterator := input.First()
	previous := *iterator.Get()
	for iterator.Next(); iterator.Valid(); iterator.Next() {
		point := *iterator.Get()
		self.add(previous, point)
		previous = point
	}
}

func (self *Fourier) slide(first, last synapse.Point, removed bool) {
	self.runs++
	self.add(self.last, last)
	if removed {
		start, end := self.seconds(self.first), self.seconds(first)
		self.area -= float64(self.first.Price) * (end - start)
		self.moment -= float64(self.first.Price) * (end*end - start*start) / 2
		for iterator := self.bins.First(); iterator.Valid(); iterator.Next() {
			bin := iterator.Get()
			next := rotation(bin.omega, end)
			bin.sum -= complex(float64(self.first.Price), 0) * segment(bin.omega, bin.first, next)
			bin.first = next
		}
	}
}

func (self *Fourier) add(previous, point synapse.Point) {
	start, end := self.seconds(previous), self.seconds(point)
	self.area += float64(previous.Price) * (end - start)
	self.moment += float64(previous.Price) * (end*end - start*start) / 2
	for iterator := self.bins.First(); iterator.Valid(); iterator.Next() {
		bin := iterator.Get()
		next := rotation(bin.omega, end)
		bin.sum += complex(float64(previous.Price), 0) * segment(bin.omega, bin.last, next)
		bin.last = next
	}
}

func (self *Fourier) publish() {
	output := &self.Out.Out
	output.Reset()
	start, end := self.seconds(self.first), self.seconds(self.last)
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
