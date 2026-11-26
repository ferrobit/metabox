package bars

import (
	"fmt"
	"slices"
	"strconv"
	"time"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/quote"
)

type Builder struct {
	timeframe int64
	current   quote.MqlRate
	end       int64
	active    bool
}

const (
	MonthSeconds = 30 * imports.DaySeconds
	weekOffset   = 3 * imports.DaySeconds
)

var Standard = []string{"m1", "m5", "m15", "m30", "h1", "h4", "d1", "w1", "mn1"}

func Parse(name string) (int64, error) {
	switch name {
	case "w1":
		return imports.WeekSeconds, nil
	case "mn1":
		return MonthSeconds, nil
	}
	if len(name) < 2 {
		return 0, fmt.Errorf("unknown timeframe '%v'", name)
	}
	unit := int64(0)
	switch name[0] {
	case 's':
		unit = 1
	case 'm':
		unit = imports.MinuteSeconds
	case 'h':
		unit = imports.HourSeconds
	case 'd':
		unit = imports.DaySeconds
	default:
		return 0, fmt.Errorf("unknown timeframe '%v'", name)
	}
	if count, err := strconv.ParseInt(name[1:], 10, 64); err != nil || count <= 0 ||
		count > MonthSeconds/unit || name[1] == '0' || name[1] == '+' {
		return 0, fmt.Errorf("unknown timeframe '%v'", name)
	} else if result := count * unit; result == imports.WeekSeconds || result >= MonthSeconds {
		return 0, fmt.Errorf("unknown timeframe '%v'", name)
	} else {
		return result, nil
	}
}

func Start(seconds, timeframe int64) int64 {
	switch timeframe {
	case MonthSeconds:
		date := time.Unix(seconds, 0).UTC()
		return time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, time.UTC).Unix()
	case imports.WeekSeconds:
		return floor(seconds-weekOffset, timeframe) + weekOffset
	default:
		return floor(seconds, timeframe)
	}
}

func Next(start, timeframe int64) int64 {
	if timeframe == MonthSeconds {
		date := time.Unix(start, 0).UTC()
		return time.Date(date.Year(), date.Month()+1, 1, 0, 0, 0, 0, time.UTC).Unix()
	}
	return start + timeframe
}

func Aligned(seconds, timeframe int64) int64 {
	if start := Start(seconds, timeframe); start < seconds {
		return Next(start, timeframe)
	} else {
		return start
	}
}

func Timeframes() []string {
	return slices.Clone(Standard)
}

func NewBuilder(timeframe int64) Builder {
	return Builder{timeframe: timeframe}
}

func floor(value, step int64) int64 {
	if result := value / step * step; result > value {
		return result - step
	} else {
		return result
	}
}

func (self *Builder) AddTick(seconds int64, price quote.Double) (quote.MqlRate, bool) {
	if self.active && seconds < self.end {
		bar := &self.current
		bar.High, bar.Low, bar.Close = max(bar.High, price), min(bar.Low, price), price
		bar.TickVol++
		return quote.MqlRate{}, false
	}
	result, ok := self.current, self.active
	start := Start(seconds, self.timeframe)
	self.current = quote.MqlRate{Time: quote.Datetime(start), Open: price, High: price, Low: price,
		Close: price, TickVol: 1}
	self.end, self.active = Next(start, self.timeframe), true
	return result, ok
}

func (self *Builder) Flush() (quote.MqlRate, bool) {
	result, ok := self.current, self.active
	self.current, self.active = quote.MqlRate{}, false
	return result, ok
}
