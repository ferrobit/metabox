package cycles

import (
	"encoding"

	"orion.io/tools/metabox/pkg/robots/minimax"
	"orion.io/tools/metabox/pkg/synapse"
)

type Clock int
type Method int
type Family int

// NOTE: Sample is a price of the window: Stamp is the time of its tick (milliseconds), Moment the
// seconds since the first sample by the clock (0 without the clock).
type Sample struct {
	Stamp  int64
	Moment float64
	Price  float64
}

// NOTE: Window is the window of samples of the Samples block. Taken counts the samples (a new
// sample came when it grows), Stamp is the time of the last tick, Held and Elapsed are the
// sample before the last one and the time between them (1 without the clock). Span is the
// time the window was asked for and Reach the time it covers now (milliseconds). Begun is
// set once the window was whole, Whole when it holds enough for a spectrum now, Short when
// its samples cover less than its span. Every is the number of ticks per sample (0: bars).
type Window struct {
	Samples synapse.Array[Sample]
	Taken   uint64
	Stamp   int64
	Held    float64
	Elapsed float64
	Span    int64
	Reach   int64
	Every   int
	Begun   bool
	Whole   bool
	Short   bool
	Clock   bool
}

// NOTE: Spectrum is the Fourier spectrum of the window the Dip block looked at last: Fits counts
// its looks. The price of the window is restored from it without its short waves.
type Spectrum struct {
	Fits     uint64
	analysis *minimax.Spectrum
}

// NOTE: Line is the filtered price of the Lowpass block: Price and the period of the filter (0
// while there is none), Turn is +1 or -1 on the sample the line turns up or down. Ready is
// set when the line is drawn, Plain when it is the price itself (no filter), Begun when the
// window was whole once, Clock when the periods are seconds (else samples).
type Line struct {
	Price  float64
	Period float64
	Turn   int
	Ready  bool
	Plain  bool
	Begun  bool
	Clock  bool
}

// NOTE: Band is the band of the noise around the line of the Noise block: the levels are the line
// plus Above and the line minus Below, Rise and Fall are the largest moves of the noise up
// and down (without the multiplier). Gated is set once the band was measured, On when the
// block has a band at all.
type Band struct {
	Above float64
	Below float64
	Rise  float64
	Fall  float64
	Gated bool
	On    bool
}

const (
	ClockTime Clock = iota
	ClockNumber
)

const (
	MethodFourier Method = iota
	MethodWavelets
)

const (
	FamilyBessel Family = iota
	FamilyButterworth
	FamilyChebyshev
	FamilyNone
)

var paneNames = []string{"Fourier spectrum", "Wavelet spectrum"}

var (
	_ synapse.Chooser          = ClockTime
	_ encoding.TextMarshaler   = ClockTime
	_ encoding.TextUnmarshaler = new(Clock)
	_ synapse.Chooser          = MethodFourier
	_ encoding.TextMarshaler   = MethodFourier
	_ encoding.TextUnmarshaler = new(Method)
	_ synapse.Chooser          = FamilyBessel
	_ encoding.TextMarshaler   = FamilyBessel
	_ encoding.TextUnmarshaler = new(Family)
)

func unit(every int) string {
	switch every {
	case 0:
		return "bars"
	case 1:
		return "ticks"
	}
	return "samples"
}

func measure(clock bool) string {
	if clock {
		return "s"
	}
	return "samples"
}

func direction(change float64, fallback int) int {
	if change > 0 {
		return 1
	} else if change < 0 {
		return -1
	}
	return fallback
}

func (self Clock) Choices() []string {
	return []string{"clock", "number"}
}

func (self Clock) MarshalText() ([]byte, error) {
	return synapse.MarshalChoice(self)
}

func (self *Clock) UnmarshalText(text []byte) error {
	return synapse.UnmarshalChoice(self, text)
}

func (self Method) Choices() []string {
	return []string{"fourier", "wavelets"}
}

func (self Method) MarshalText() ([]byte, error) {
	return synapse.MarshalChoice(self)
}

func (self *Method) UnmarshalText(text []byte) error {
	return synapse.UnmarshalChoice(self, text)
}

func (self Family) Choices() []string {
	return []string{"bessel", "butterworth", "chebyshev", "none"}
}

func (self Family) MarshalText() ([]byte, error) {
	return synapse.MarshalChoice(self)
}

func (self *Family) UnmarshalText(text []byte) error {
	return synapse.UnmarshalChoice(self, text)
}

// NOTE: fill lays the window out oldest first into values and, by the clock, its moments into
// times (nil without the clock). The first moment is not older than the span of the window:
// the oldest sample stands from the far edge of the window on.
func (self *Window) fill(values, times []float64) ([]float64, []float64) {
	length := self.Samples.Length()
	values = values[:length]
	if self.Clock {
		times = times[:length]
	} else {
		times = nil
	}
	index := 0
	for iterator := self.Samples.First(); iterator.Valid(); iterator.Next() {
		sample := iterator.Get()
		if values[index] = sample.Price; times != nil {
			times[index] = sample.Moment
		}
		index++
	}
	if last := length - 1; times != nil && last >= 0 && self.Span > 0 {
		times[0] = max(times[0], times[last]-float64(self.Span)/1000)
	}
	return values, times
}

func (self *Spectrum) Span() float64 {
	if self.analysis == nil {
		return 0
	}
	return self.analysis.Span
}

func (self *Spectrum) Restore(waves float64, target []float64) bool {
	return self.analysis != nil && self.analysis.Restore(waves, target)
}
