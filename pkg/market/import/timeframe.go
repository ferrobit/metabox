package imports

import (
	"fmt"
	"math"

	"orion.io/tools/metabox/pkg/market/quote"
)

const (
	MinuteSeconds = 60
	HourSeconds   = 60 * MinuteSeconds
	DaySeconds    = 24 * HourSeconds
	WeekSeconds   = 7 * DaySeconds
)

func Timeframe(rates []quote.MqlRate) string {
	times := make([]quote.Datetime, len(rates))
	for index := range rates {
		times[index] = rates[index].Time
	}
	return timeframeOf(times)
}

func TimeframeName(seconds int64) string {
	switch {
	case seconds <= 0:
		return ""
	case seconds%MinuteSeconds != 0:
		return fmt.Sprintf("s%v", seconds)
	case seconds < HourSeconds || seconds%HourSeconds != 0:
		return fmt.Sprintf("m%v", seconds/MinuteSeconds)
	case seconds < DaySeconds || seconds%DaySeconds != 0:
		return fmt.Sprintf("h%v", seconds/HourSeconds)
	case seconds == WeekSeconds:
		return "w1"
	case seconds >= 28*DaySeconds && seconds <= 31*DaySeconds:
		return "mn1"
	default:
		return fmt.Sprintf("d%v", seconds/DaySeconds)
	}
}

func timeframeOf(times []quote.Datetime) string {
	step := int64(math.MaxInt64)
	for index := 1; index < len(times); index++ {
		if delta := int64(times[index] - times[index-1]); delta > 0 {
			step = min(step, delta)
		}
	}
	if step == math.MaxInt64 {
		return ""
	}
	return TimeframeName(step)
}
