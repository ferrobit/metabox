package transform

import (
	"encoding"
	"fmt"

	"orion.io/tools/metabox/pkg/synapse"
)

type Trend int

const (
	TrendMean Trend = iota
	TrendEnds
	TrendFit
)

var (
	_ synapse.Chooser          = TrendMean
	_ encoding.TextMarshaler   = TrendMean
	_ encoding.TextUnmarshaler = new(Trend)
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
