package desk

import (
	"fmt"
	"math"

	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
	"orion.io/tools/metabox/pkg/market/providers/mt5/virtual"
)

// NOTE: archive gives the robots the ticks of the past: the test data of a symbol read once more
// NOTE: by a second stream, the scout, up to the place of the replay and never beyond it. So a
// NOTE: robot attached in the middle of the data gets the ticks before its start, exactly those
// NOTE: a replay from the beginning would have played. A tick of one side takes the other side
// NOTE: from the tick before it, so the first ticks of the scout may differ from the replay when
// NOTE: the data has such ticks.
type archive struct {
	owner *Emulator
	scout stream
}

// NOTE: The last ticks are found by going back in time: the scout starts RecentSpan before the
// NOTE: place, and while it finds too few ticks the span grows by how many are still missing.
const (
	RecentSpan = 10 * 60 * MillisecondsInUnit
	MinGrowth  = 2
	MaxGrowth  = 64
	SpareShare = 1.5
)

var _ virtual.History = &archive{}

func (self *archive) Recent(symbol string, count int, ticks *[]types.MqlTick) error {
	source, err := self.aim(symbol)
	if err != nil || count < 1 {
		return err
	}
	base, span, last := len(*ticks), int64(RecentSpan), max(source.time, source.origin)
	for {
		from := max(last-span, 0)
		found, err := self.gather(source, from, math.MaxInt64, count, true, ticks, base)
		if err != nil {
			return fmt.Errorf("failed to read the last ticks of '%v': %w", symbol, err)
		} else if found >= count || from == 0 {
			return nil
		}
		growth := float64(MaxGrowth)
		if found > 0 {
			growth = min(max(SpareShare*float64(count)/float64(found), MinGrowth), MaxGrowth)
		}
		span = int64(min(float64(span)*growth, float64(last)))
	}
}

func (self *archive) Range(symbol string, from, to types.Long, count int,
	ticks *[]types.MqlTick) error {
	source, err := self.aim(symbol)
	if err != nil || count < 1 {
		return err
	} else if _, err = self.gather(source, max(int64(from), 0), int64(to), count, false, ticks,
		len(*ticks)); err != nil {
		return fmt.Errorf("failed to read ticks of '%v': %w", symbol, err)
	}
	return nil
}

func (self *archive) aim(symbol string) (*stream, error) {
	index := self.owner.feed.find(symbol)
	if index < 0 {
		return nil, fmt.Errorf("unknown symbol '%v'", symbol)
	}
	source := &self.owner.feed.streams[index]
	self.scout.follow(source)
	return source, nil
}

// NOTE: gather puts the played ticks of the time from `from` to `to` after the first `base`
// NOTE: ticks of the slice and returns how many it has met: the first `count` of them, or the
// NOTE: last `count` when `tail` is set. A candle that began before `from` may still have ticks
// NOTE: after it, so the scout starts a candle earlier.
func (self *archive) gather(source *stream, from, to int64, count int, tail bool,
	ticks *[]types.MqlTick, base int) (int, error) {
	scout, found := &self.scout, 0
	if err := scout.seek(max(from-scout.lead(), 0)); err != nil {
		return 0, err
	}
	for *ticks = (*ticks)[:base]; ; scout.consume() {
		if err := scout.load(); err != nil {
			return 0, err
		} else if !scout.loaded || !source.played(scout) || scout.time > to {
			break
		} else if scout.time < from {
			continue
		}
		if found++; !tail && found > count {
			return count, nil
		} else if len(*ticks) == base+2*count {
			*ticks = append((*ticks)[:base], (*ticks)[base+count:]...)
		}
		*ticks = append(*ticks, scout.current)
	}
	if excess := len(*ticks) - base - count; excess > 0 {
		*ticks = append((*ticks)[:base], (*ticks)[base+excess:]...)
	}
	return found, nil
}
