package chart

import (
	"encoding"
	"fmt"

	"orion.io/tools/metabox/pkg/synapse"
)

type Scale int

const (
	ScaleDecibel Scale = iota
	ScaleLinear
)

var (
	_ synapse.Chooser          = ScaleDecibel
	_ encoding.TextMarshaler   = ScaleDecibel
	_ encoding.TextUnmarshaler = new(Scale)
)

func (self Scale) Choices() []string {
	return []string{"decibel", "linear"}
}

func (self Scale) MarshalText() ([]byte, error) {
	if data, err := synapse.MarshalChoice(self.Choices(), int(self)); err != nil {
		return nil, fmt.Errorf("failed to encode scale: %w", err)
	} else {
		return data, nil
	}
}

func (self *Scale) UnmarshalText(text []byte) error {
	if index, err := synapse.UnmarshalChoice(self.Choices(), text); err != nil {
		return fmt.Errorf("failed to decode scale: %w", err)
	} else {
		*self = Scale(index)
		return nil
	}
}
