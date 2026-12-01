package transform

import (
	"encoding"
	"fmt"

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
	if data, err := synapse.MarshalChoice(self.Choices(), int(self)); err != nil {
		return nil, fmt.Errorf("failed to encode trend: %w", err)
	} else {
		return data, nil
	}
}

func (self *Trend) UnmarshalText(text []byte) error {
	if index, err := synapse.UnmarshalChoice(self.Choices(), text); err != nil {
		return fmt.Errorf("failed to decode trend: %w", err)
	} else {
		*self = Trend(index)
		return nil
	}
}

func (self Pass) Choices() []string {
	return []string{"lowpass", "highpass", "bandpass", "bandstop"}
}

func (self Pass) MarshalText() ([]byte, error) {
	if data, err := synapse.MarshalChoice(self.Choices(), int(self)); err != nil {
		return nil, fmt.Errorf("failed to encode pass: %w", err)
	} else {
		return data, nil
	}
}

func (self *Pass) UnmarshalText(text []byte) error {
	if index, err := synapse.UnmarshalChoice(self.Choices(), text); err != nil {
		return fmt.Errorf("failed to decode pass: %w", err)
	} else {
		*self = Pass(index)
		return nil
	}
}

func (self Grid) Choices() []string {
	return []string{"log", "window"}
}

func (self Grid) MarshalText() ([]byte, error) {
	if data, err := synapse.MarshalChoice(self.Choices(), int(self)); err != nil {
		return nil, fmt.Errorf("failed to encode grid: %w", err)
	} else {
		return data, nil
	}
}

func (self *Grid) UnmarshalText(text []byte) error {
	if index, err := synapse.UnmarshalChoice(self.Choices(), text); err != nil {
		return fmt.Errorf("failed to decode grid: %w", err)
	} else {
		*self = Grid(index)
		return nil
	}
}
