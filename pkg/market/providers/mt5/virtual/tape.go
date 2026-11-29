package virtual

import (
	"fmt"
	"sort"
)

// NOTE: Tape is a History kept in memory: the ticks it was given with Add, in the order of time.
// NOTE: Whoever plays ticks on a server puts them on the tape as they are played.
type Tape struct {
	ticks map[string][]MqlTick
}

var _ History = &Tape{}

func NewTape() *Tape {
	return &Tape{ticks: make(map[string][]MqlTick)}
}

func (self *Tape) Add(symbol string, tick *MqlTick) error {
	if tick == nil {
		return fmt.Errorf("virtual.Tape.Add failed: unexpected <nil> tick of '%v'", symbol)
	} else if ticks := self.ticks[symbol]; len(ticks) != 0 &&
		tick.TimeMsc < ticks[len(ticks)-1].TimeMsc {
		return fmt.Errorf("virtual.Tape.Add failed: tick of '%v' at %v is older than the last one",
			symbol, tick.TimeMsc)
	}
	self.ticks[symbol] = append(self.ticks[symbol], *tick)
	return nil
}

func (self *Tape) Recent(symbol string, count int, ticks *[]MqlTick) error {
	source := self.ticks[symbol]
	*ticks = append(*ticks, source[max(len(source)-max(count, 0), 0):]...)
	return nil
}

func (self *Tape) Range(symbol string, from, to Long, count int, ticks *[]MqlTick) error {
	source := self.ticks[symbol]
	first := sort.Search(len(source), func(index int) bool {
		return source[index].TimeMsc >= from
	})
	last := sort.Search(len(source), func(index int) bool {
		return source[index].TimeMsc > to
	})
	*ticks = append(*ticks, source[first:max(min(last, first+max(count, 0)), first)]...)
	return nil
}
