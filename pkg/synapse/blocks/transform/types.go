package transform

import (
	"encoding"

	"orion.io/tools/metabox/pkg/synapse"
)

type Trend int
type Pass int
type Grid int

const (
	TrendMean Trend = iota
	TrendEnds
	TrendFit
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

func (self Trend) Choices() []string {
	return []string{"mean", "ends", "fit"}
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
