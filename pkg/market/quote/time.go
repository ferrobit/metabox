package quote

import (
	"fmt"
	"time"

	"orion.io/tools/metabox/pkg/utils"
)

const (
	MaxMicrosecond = 1000000
	TimeBits       = 56 // NOTE: Microseconds up to year 4253, top 8 bits are flags.
	TimeMask       = uint64((1 << TimeBits) - 1)
	FlagsMask      = uint64(^TimeMask)
	DateFormat     = "20060102-150405"
)

type Time struct {
	value uint64
}

func NewTime(microsecond, flags uint64) Time {
	return Time{value: microsecond | flags}
}

func (self Time) Microsecond() uint64 {
	return self.value & TimeMask
}

func (self *Time) SetMicrosecond(microsecond uint64) {
	self.value &= FlagsMask
	self.value |= microsecond & TimeMask
}

func (self Time) Unpack() UTime {
	var result UTime
	result.SetMicrosecond(self.Microsecond())
	return result
}

func (self Time) DateTime() time.Time {
	microsecond := self.Microsecond()
	return utils.MakeUnixTime(microsecond/MaxMicrosecond, microsecond%MaxMicrosecond*1000)
}

func (self Time) String() string {
	return self.ToString(DateFormat)
}

func (self Time) ToString(format string) string {
	return fmt.Sprintf("%v.%6.6v", self.DateTime().Format(format),
		self.Microsecond()%MaxMicrosecond)
}
