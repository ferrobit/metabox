package quote

import (
	"fmt"
	"time"

	"orion.io/tools/metabox/pkg/utils"
)

const (
	MaxMicrosecond = 1000000
	TimeBits       = 24
	TimeMask       = uint64((1 << TimeBits) - 1)
	FlagsMask      = uint64(^TimeMask)
	DateFormat     = "20060102-150405"
)

type Time struct {
	value utils.Uint64BE
}

func NewTime(microsecond, flags uint64) Time {
	return Time{value: utils.NewUint64BE(microsecond | flags)}
}

func (self Time) Microsecond() uint64 {
	return self.value.Get() & TimeMask
}

func (self *Time) SetMicrosecond(microsecond uint64) {
	self.value.Set(self.value.Get()&FlagsMask | microsecond&TimeMask)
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
	return fmt.Sprintf("%v.%6.6v", self.DateTime().Format(format), self.value.Get()%MaxMicrosecond)
}
