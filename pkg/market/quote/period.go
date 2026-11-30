package quote

import (
	"fmt"
	"time"
)

type Period struct {
	value uint64
}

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

func (self Period) String() string {
	second := self.value / MaxMicrosecond
	result := fmt.Sprintf("%02v:%02v:%02v.%06v", second/3600%24, second/60%60, second%60,
		self.value%MaxMicrosecond)
	if day := second / 86400; day != 0 {
		result = fmt.Sprintf("%vd %v", day, result)
	}
	return result
}
