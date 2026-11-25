package quote

import (
	"time"

	"orion.io/tools/metabox/pkg/utils"
)

type UTime struct {
	Year    uint
	Month   uint
	Day     uint
	Hour    uint
	Minute  uint
	Second  uint
	USecond uint
}

func (self *UTime) IsValid() bool {
	if self.Year < 1900 || self.Year > 9999 || self.Month < 1 ||
		self.Month > 12 || self.Hour > 23 || self.Minute > 59 ||
		self.Second > 59 || self.USecond >= MaxMicrosecond {
		return false
	}
	return true
}

func (self *UTime) Microsecond() uint64 {
	return uint64(time.Date(int(self.Year), time.Month(self.Month),
		int(self.Day), int(self.Hour), int(self.Minute),
		int(self.Second), int(self.USecond*1000), time.UTC).UnixMicro())
}

func (self *UTime) SetMicrosecond(microsecond uint64) {
	self.USecond = uint(microsecond % MaxMicrosecond)
	microsecond /= MaxMicrosecond
	year, month, day := utils.MakeUnixTime(microsecond, 0).Date()
	self.Year, self.Month, self.Day = uint(year), uint(month), uint(day)
	self.Second = uint(microsecond % 60)
	microsecond /= 60
	self.Minute = uint(microsecond % 60)
	microsecond /= 60
	self.Hour = uint(microsecond % 24)
}

func (self *UTime) Equals(other *UTime) bool {
	return self.Year == other.Year &&
		self.Month == other.Month &&
		self.Day == other.Day &&
		self.Hour == other.Hour &&
		self.Minute == other.Minute &&
		self.Second == other.Second &&
		self.USecond == other.USecond
}
