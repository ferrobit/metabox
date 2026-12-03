package transform

import (
	"fmt"
	"math"
	"math/cmplx"

	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Wavelet takes the running spectrum of a series by fading wavelets: a wave of a period
// remembers Cycles periods of the past, less the line of the trend of that memory (Trend). The
// periods lie from PeriodMin to PeriodMax evenly on a log scale; PeriodMax "auto" is the span of In
// (the Span of a History), PeriodMin "auto" a 600th of PeriodMax. Waves "auto" are as many as cover
// the periods without gaps (pi * Cycles waves for a ratio of e of the periods, at most 256), so
// that Restore builds the price back from them. A wave is the amplitude and the phase at the last
// point, as Fourier gives them; the output tells the blocks after it the span of In and Cycles
// (ArrayInfo).
type Wavelet struct {
	Conf struct {
		Waves     synapse.AutoCount  `default:"auto" min:"1" max:"1024"`
		PeriodMin synapse.AutoPeriod `default:"auto"`
		PeriodMax synapse.AutoPeriod `default:"auto"`
		Cycles    synapse.Double     `default:"4" min:"0.5" max:"64"`
		Trend     Trend              `default:"fit" choices:"mean,fit"`
	}
	In struct {
		In *synapse.Array[synapse.Point]
	}
	Out struct {
		Out synapse.Array[synapse.Wave]
	}
	bins    synapse.Array[waveletBin]
	last    synapse.Point
	started bool
	elapsed float64
}

type waveletBin struct {
	period synapse.Period
	speed  complex128
	decay  float64
	wave   complex128
	mean   float64
	moment float64
	turn   complex128
	gain   complex128
	fade   float64
	weight float64
	ramp   float64
}

var (
	_ synapse.Block     = &Wavelet{}
	_ synapse.Describer = &Wavelet{}
)

func (self *Wavelet) Init(init *synapse.Init) error {
	self.Free()
	conf := &self.Conf
	shortest, longest, err := periodsOf(conf.PeriodMin, conf.PeriodMax, self.In.In)
	if err != nil {
		return err
	}
	ratio := longest.Seconds() / shortest.Seconds()
	needed := min(int(math.Ceil(math.Pi*float64(conf.Cycles)*math.Log(ratio)))+1, 256)
	waves := conf.Waves.Resolve(0, needed)
	if self.Out.Out, err = synapse.NewArray[synapse.Wave](waves); err != nil {
		return fmt.Errorf("failed to create wavelet output: %w", err)
	} else if self.bins, err = synapse.NewArray[waveletBin](waves); err != nil {
		return fmt.Errorf("failed to create wavelet bins: %w", err)
	}
	trend, err := conf.Trend.MarshalText()
	if err != nil {
		return fmt.Errorf("failed to name the trend: %w", err)
	}
	self.Out.Out.SetInfo(synapse.ArrayInfo{Span: self.In.In.Info().Span, Size: waves,
		Cycles: conf.Cycles, Trend: string(trend)})
	for index := range waves {
		seconds := shortest.Seconds() * math.Pow(ratio, float64(index)/float64(max(waves-1, 1)))
		decay := 1 / (float64(conf.Cycles) * seconds)
		self.bins.Push(waveletBin{period: quote.NewPeriod(uint64(math.Round(seconds * 1e6))),
			speed: complex(decay, 2*math.Pi/seconds), decay: decay})
	}
	return nil
}

func (self *Wavelet) Run() error {
	input := self.In.In
	length := input.Length()
	if length == 0 {
		self.started = false
		self.Out.Out.Reset()
		return nil
	}
	added := 0
	for added < length && (!self.started ||
		input.Get(length-1-added).Time.Microsecond() > self.last.Time.Microsecond()) {
		added++
	}
	if added == 0 {
		return nil
	}
	for index := length - added; index < length; index++ {
		self.add(input.Get(index))
	}
	self.publish()
	return nil
}

func (self *Wavelet) Free() {
	self.Out.Out = synapse.Array[synapse.Wave]{}
	self.bins = synapse.Array[waveletBin]{}
	self.started = false
}

func (self *Wavelet) add(point synapse.Point) {
	if !self.started {
		self.last, self.started, self.elapsed = point, true, -1
		price := float64(point.Price)
		for iterator := self.bins.First(); iterator.Valid(); iterator.Next() {
			bin := iterator.Get()
			bin.wave, bin.mean = complex(price, 0)/bin.speed, price/bin.decay
			bin.moment = bin.mean / bin.decay
		}
		return
	}
	elapsed := float64(int64(point.Time.Microsecond())-int64(self.last.Time.Microsecond())) / 1e6
	price := float64(self.last.Price)
	self.last = point
	if !(elapsed > 0) {
		return
	}
	if elapsed != self.elapsed {
		self.elapsed = elapsed
		for iterator := self.bins.First(); iterator.Valid(); iterator.Next() {
			bin := iterator.Get()
			fall := bin.decay * elapsed
			fade, rise := math.Exp(-fall), -math.Expm1(-fall)
			sin, cos := math.Sincos(imag(bin.speed) * elapsed)
			bin.turn = complex(fade*cos, -fade*sin)
			bin.gain = (1 - bin.turn) / bin.speed
			bin.fade, bin.weight = fade, rise/bin.decay
			bin.ramp = (rise - fall*fade) / (bin.decay * bin.decay)
		}
	}
	for iterator := self.bins.First(); iterator.Valid(); iterator.Next() {
		bin := iterator.Get()
		bin.wave = bin.wave*bin.turn + complex(price, 0)*bin.gain
		bin.moment = (bin.moment+elapsed*bin.mean)*bin.fade + price*bin.ramp
		bin.mean = bin.mean*bin.fade + price*bin.weight
	}
}

func (self *Wavelet) publish() {
	output := &self.Out.Out
	output.Reset()
	for iterator := self.bins.First(); iterator.Valid(); iterator.Next() {
		bin := iterator.Get()
		level, slope := bin.decay*bin.mean, 0.0
		if self.Conf.Trend == TrendFit {
			moment := bin.decay * bin.decay * bin.moment
			level, slope = 2*level-moment, bin.decay*(level-moment)
		}
		wave := bin.wave - (complex(level, 0)-complex(slope, 0)/bin.speed)/bin.speed
		output.Push(synapse.Wave{Period: bin.period,
			Value: cmplx.Conj(wave) * complex(2*bin.decay, 0)})
	}
}

func (self *Wavelet) Description() string {
	return "The running spectrum of a series: fading wavelets that remember Cycles periods of the " +
		"past."
}
