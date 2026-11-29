package virtual

import (
	"math"

	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
)

// NOTE: History is where the ticks of the past come from: the server itself keeps only the last
// NOTE: tick of a symbol. Recent gives the last `count` ticks, Range the first `count` ticks of
// NOTE: the time from `from` to `to` (milliseconds, both ends in). Both put the ticks at the end
// NOTE: of the slice, the oldest first, and never give a tick the server has not played yet.
type History interface {
	Recent(symbol string, count int, ticks *[]MqlTick) error
	Range(symbol string, from, to Long, count int, ticks *[]MqlTick) error
}

// NOTE: DefaultTicks is what MetaTrader 5 gives when the number of ticks is not named.
const (
	DefaultTicks = 2000
	MaxTicks     = 1 << 20
)

var _ types.Timeseries = &Virtual{}

func (self *Virtual) SetHistory(history History) {
	self.archive = history
}

func (self *Virtual) CopyTicks(symbol string, ticks *[]MqlTick, flags Uint, from Ulong,
	count Uint) Int {
	if count == 0 {
		count = DefaultTicks
	}
	limit := int(min(count, MaxTicks))
	if !self.openTicks(symbol, ticks) {
		return -1
	} else if flags&Uint(types.CopyTicksInfo) == 0 {
		return 0
	} else if from == 0 {
		return self.closeTicks(ticks, limit, self.archive.Recent(symbol, limit, ticks))
	}
	return self.closeTicks(ticks, limit, self.archive.Range(symbol,
		Long(min(from, math.MaxInt64)), math.MaxInt64, limit, ticks))
}

func (self *Virtual) CopyTicksRange(symbol string, ticks *[]MqlTick, flags Uint, from,
	to Ulong) Int {
	if to == 0 {
		to = math.MaxInt64
	}
	if !self.openTicks(symbol, ticks) {
		return -1
	} else if to < from {
		self.setError(types.ErrInvalidParameter)
		return -1
	} else if flags&Uint(types.CopyTicksInfo) == 0 {
		return 0
	}
	return self.closeTicks(ticks, MaxTicks, self.archive.Range(symbol,
		Long(min(from, math.MaxInt64)), Long(min(to, math.MaxInt64)), MaxTicks+1, ticks))
}

// NOTE: Every tick of the emulator is a change of the bid or of the ask: there are no trade ticks.
func (self *Virtual) openTicks(symbol string, ticks *[]MqlTick) bool {
	if ticks == nil {
		self.setError(types.ErrInvalidParameter)
		return false
	}
	if *ticks = (*ticks)[:0]; self.market(symbol) == nil {
		return false
	} else if self.archive == nil {
		self.setError(types.ErrHistoryNotFound)
		return false
	}
	return true
}

func (self *Virtual) closeTicks(ticks *[]MqlTick, limit int, err error) Int {
	if err != nil {
		*ticks = (*ticks)[:0]
		self.setError(types.ErrHistoryLoadErrors)
		return -1
	} else if len(*ticks) > limit {
		*ticks = (*ticks)[:0]
		self.setError(types.ErrNotEnoughMemory)
		return -1
	}
	return Int(len(*ticks))
}
