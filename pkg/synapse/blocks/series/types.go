package series

import (
	"encoding"

	"orion.io/tools/metabox/pkg/synapse"
)

type Timeframe int

const (
	TimeframeChart Timeframe = iota
	TimeframeM1
	TimeframeM5
	TimeframeM15
	TimeframeM30
	TimeframeH1
	TimeframeH4
	TimeframeD1
)

var (
	_ synapse.Chooser          = TimeframeChart
	_ encoding.TextMarshaler   = TimeframeChart
	_ encoding.TextUnmarshaler = new(Timeframe)
)

func (self Timeframe) Choices() []string {
	return []string{"chart", "m1", "m5", "m15", "m30", "h1", "h4", "d1"}
}

// NOTE: Seconds is the length of a bar; the timeframe of the chart is the one of the robot.
func (self Timeframe) Seconds(chart int64) int64 {
	if seconds := []int64{chart, 60, 300, 900, 1800, 3600, 14400, 86400}; self < 0 ||
		int(self) >= len(seconds) {
		return 0
	} else {
		return seconds[self]
	}
}

func (self Timeframe) MarshalText() ([]byte, error) {
	return synapse.MarshalChoice(self)
}

func (self *Timeframe) UnmarshalText(text []byte) error {
	return synapse.UnmarshalChoice(self, text)
}
