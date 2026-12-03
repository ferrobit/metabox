package transform

import (
	"encoding"
	"errors"
	"fmt"

	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/synapse"
)

type Trend int
type Pass int
type Grid int

const (
	TrendMean Trend = iota
	TrendEnds
	TrendFit
	TrendAuto
)

const (
	PassLowpass Pass = iota
	PassHighpass
	PassBandpass
	PassBandstop
)

const (
	GridLog Grid = iota
	GridWindow
)

var (
	_ synapse.Chooser          = TrendMean
	_ encoding.TextMarshaler   = TrendMean
	_ encoding.TextUnmarshaler = new(Trend)
	_ synapse.Chooser          = PassLowpass
	_ encoding.TextMarshaler   = PassLowpass
	_ encoding.TextUnmarshaler = new(Pass)
	_ synapse.Chooser          = GridLog
	_ encoding.TextMarshaler   = GridLog
	_ encoding.TextUnmarshaler = new(Grid)
)

// NOTE: periodsOf gives the shortest and the longest period of a spectrum on a log scale:
// PeriodMax "auto" is the span of the input, PeriodMin "auto" a 600th of PeriodMax (1s for 10m).
func periodsOf(periodMin, periodMax synapse.AutoPeriod,
	input *synapse.Array[synapse.Point]) (synapse.Period, synapse.Period, error) {
	longest := periodMax.Resolve(input.Info().Span)
	shortest := periodMin.Resolve(quote.NewPeriod(longest.Microsecond() / 600))
	if longest.Microsecond() == 0 {
		return synapse.Period{}, synapse.Period{}, errors.New("auto PeriodMax needs the span of " +
			"the input (the Span of a History): set PeriodMax")
	} else if shortest.Microsecond() == 0 || longest.Microsecond() < shortest.Microsecond() {
		return synapse.Period{}, synapse.Period{}, fmt.Errorf("invalid periods (%v - %v)", shortest,
			longest)
	}
	return shortest, longest, nil
}

func (self Trend) Choices() []string {
	return []string{"mean", "ends", "fit", "auto"}
}

func (self Trend) MarshalText() ([]byte, error) {
	return synapse.MarshalChoice(self)
}

func (self *Trend) UnmarshalText(text []byte) error {
	return synapse.UnmarshalChoice(self, text)
}

func (self Pass) Choices() []string {
	return []string{"lowpass", "highpass", "bandpass", "bandstop"}
}

func (self Pass) MarshalText() ([]byte, error) {
	return synapse.MarshalChoice(self)
}

func (self *Pass) UnmarshalText(text []byte) error {
	return synapse.UnmarshalChoice(self, text)
}

func (self Grid) Choices() []string {
	return []string{"log", "window"}
}

func (self Grid) MarshalText() ([]byte, error) {
	return synapse.MarshalChoice(self)
}

func (self *Grid) UnmarshalText(text []byte) error {
	return synapse.UnmarshalChoice(self, text)
}
