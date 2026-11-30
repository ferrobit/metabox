package quote

import (
	"encoding"
	"fmt"
	"strings"
	"time"
)

type Period struct {
	value uint64
}

var (
	_ encoding.TextMarshaler   = Period{}
	_ encoding.TextUnmarshaler = &Period{}
)

func NewPeriod(microsecond uint64) Period {
	return Period{value: microsecond}
}

func NewPeriodFromDuration(duration time.Duration) Period {
	return Period{value: uint64(max(duration, 0) / time.Microsecond)}
}

func (self Period) Microsecond() uint64 {
	return self.value
}

func (self *Period) SetMicrosecond(microsecond uint64) {
	self.value = microsecond
}

func (self Period) Duration() time.Duration {
	return time.Duration(self.value) * time.Microsecond
}

func (self Period) Seconds() float64 {
	return float64(self.value) / MaxMicrosecond
}

func (self Period) MarshalText() ([]byte, error) {
	text := self.Duration().String()
	if strings.HasSuffix(text, "m0s") {
		text = strings.TrimSuffix(text, "0s")
	}
	if strings.HasSuffix(text, "h0m") {
		text = strings.TrimSuffix(text, "0m")
	}
	return []byte(text), nil
}

func (self *Period) UnmarshalText(text []byte) error {
	if duration, err := time.ParseDuration(string(text)); err != nil {
		return fmt.Errorf("cannot parse %q as period: %w", text, err)
	} else if duration < 0 {
		return fmt.Errorf("negative period '%v'", string(text))
	} else {
		*self = NewPeriodFromDuration(duration)
		return nil
	}
}

func (self Period) String() string {
	second := self.value / MaxMicrosecond
	result := fmt.Sprintf("%02v:%02v:%02v.%06v", second/3600%24, second/60%60, second%60,
		self.value%MaxMicrosecond)
	if day := second / 86400; day != 0 {
		result = fmt.Sprintf("%vd %v", day, result)
	}
	return result
}
