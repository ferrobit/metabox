package series

import (
	"fmt"

	"orion.io/tools/metabox/pkg/robots/robot"
	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: History keeps the points of the last Span of time. The oldest point stays until the next
// one is as old as the span and stands at the far edge of it: its price is the one that stood
// there, so the history covers the span exactly once it has points as old. The room starts with
// Capacity points (auto: 1024, at most Limit) and doubles when the span does not fit, up to Limit
// points (auto: the most a history holds): a room of Limit points drops the oldest ones, the
// history is shorter then and the journal tells it once. A Span of 0 keeps the last Capacity
// points. The output tells the blocks after it the span and the capacity it starts with
// (ArrayInfo).
type History[T Stamped] struct {
	Conf struct {
		Span     synapse.Period    `default:"10m"`
		Capacity synapse.AutoCount `default:"auto" min:"2" max:"1048576"`
		Limit    synapse.AutoCount `default:"auto" min:"2" max:"16777216"`
	}
	In struct {
		In *T
	}
	Out struct {
		Out synapse.Array[T]
	}
	journal   robot.Journal
	mark      robot.Area
	stampFunc func(T) uint64
	moveFunc  func(*T, uint64)
	span      uint64
	limit     int
	short     bool
}

type Stamped interface {
	synapse.Point | synapse.Tick
}

var (
	_ synapse.Block     = &History[synapse.Point]{}
	_ synapse.Block     = &History[synapse.Tick]{}
	_ synapse.Describer = &History[synapse.Point]{}
	_ synapse.Describer = &History[synapse.Tick]{}
	_ synapse.Lookback  = &History[synapse.Point]{}
	_ synapse.Lookback  = &History[synapse.Tick]{}
)

func (self *History[T]) Init(init *synapse.Init) error {
	var err error
	self.Free()
	conf := &self.Conf
	limit := conf.Limit.Resolve(0, 16777216)
	capacity := conf.Capacity.Resolve(0, min(1024, limit))
	if capacity > limit {
		return fmt.Errorf("invalid capacity (%v) of the limit (%v)", capacity, limit)
	} else if self.Out.Out, err = synapse.NewArray[T](capacity); err != nil {
		return fmt.Errorf("failed to create history array: %w", err)
	}
	self.Out.Out.SetInfo(synapse.ArrayInfo{Span: conf.Span, Size: capacity})
	self.journal, self.span, self.limit = init.Journal(), conf.Span.Microsecond(), limit
	if span, err := conf.Span.MarshalText(); err != nil {
		return fmt.Errorf("failed to name the span: %w", err)
	} else if self.span > 0 {
		self.mark = init.Chart().Area(robot.Plot{Key: init.Name, Kind: robot.KindMark,
			Title: fmt.Sprintf("%v · %v", init.Name, string(span))})
	}
	self.stampFunc, self.moveFunc = stampsOf[T]()
	return nil
}

func (self *History[T]) Run() error {
	history, value := &self.Out.Out, *self.In.In
	now := self.stampFunc(value)
	edge := now - min(self.span, now)
	if self.span > 0 {
		for history.Length() > 1 && self.stamp(history, 1) <= edge {
			history.Drop(1)
		}
	}
	if length, capacity := history.Length(), history.Capacity(); self.span > 0 &&
		length == capacity && capacity < self.limit {
		if err := history.Grow(min(2*capacity, self.limit)); err != nil {
			return fmt.Errorf("failed to grow history of %v points: %w", capacity, err)
		}
	} else if self.span > 0 && length == capacity && !self.short {
		self.short = true
		self.journal.Record(robot.LevelWarning, fmt.Sprintf("%v points of the history cover %v "+
			"s of the span of %v s: the oldest ones are dropped", capacity,
			float64(now-self.stamp(history, 0))/1e6, self.Conf.Span.Seconds()))
	}
	history.Push(value)
	if first := history.First(); self.span > 0 && self.stamp(history, 0) < edge {
		self.moveFunc(first.Get(), edge)
	}
	self.mark.Set(int64(now/1000), int64(self.stamp(history, 0)/1000))
	return nil
}

func (self *History[T]) Free() {
	self.Out.Out, self.journal, self.stampFunc, self.moveFunc = synapse.Array[T]{},
		robot.NilJournal{}, nil, nil
	self.mark = robot.NilArea{}
	self.span, self.limit, self.short = 0, 0, false
}

func (self *History[T]) stamp(history *synapse.Array[T], index int) uint64 {
	return self.stampFunc(history.Get(index))
}

// NOTE: Lookback is the Span of the past while the history is empty, so a robot fills it with the
// ticks of the terminal before its first tick.
func (self *History[T]) Lookback() synapse.Period {
	if self.Out.Out.Length() > 0 {
		return synapse.Period{}
	}
	return self.Conf.Span
}

func (self *History[T]) Description() string {
	return "The points of the last Span of time; the memory grows when they do not fit (Span 0: the " +
		"last Capacity points)."
}

// NOTE: stampsOf gives the functions that read and move the time of a point or a tick: the reading
// one takes the value, not a pointer to it, so that nothing goes to the heap.
func stampsOf[T Stamped]() (func(T) uint64, func(*T, uint64)) {
	var zero T
	if _, ok := any(zero).(synapse.Point); ok {
		stampFunc := func(point synapse.Point) uint64 {
			return point.Time.Microsecond()
		}
		moveFunc := func(point *synapse.Point, microsecond uint64) {
			point.Time.SetMicrosecond(microsecond)
		}
		return any(stampFunc).(func(T) uint64), any(moveFunc).(func(*T, uint64))
	}
	stampFunc := func(tick synapse.Tick) uint64 {
		return tick.Time.Microsecond()
	}
	moveFunc := func(tick *synapse.Tick, microsecond uint64) {
		tick.Time.SetMicrosecond(microsecond)
	}
	return any(stampFunc).(func(T) uint64), any(moveFunc).(func(*T, uint64))
}
