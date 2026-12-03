package synapse

import (
	"orion.io/tools/metabox/pkg/market/providers/mt5"
	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/robots/robot"
)

type Datetime = quote.Datetime
type Double = quote.Double
type Int = quote.Int
type Long = quote.Long
type Period = quote.Period
type Point = quote.Point
type Price = quote.Price
type Tick = quote.Tick
type Time = quote.Time

type Wave struct {
	Period Period
	Value  complex128
}

// NOTE: Pane is a pane of the chart under the prices: the indicators linked to one pane draw in it
// together, Title names it.
type Pane struct {
	Title string
}

type Array[T any] struct {
	buffer  []T
	offset  int
	length  int
	pushed  uint64
	resets  uint64
	version uint64
	info    ArrayInfo
}

// NOTE: ArrayInfo tells the blocks that read an array what it holds: Span is the time its values
// cover (0: not known), Size the number of values it is expected to hold (0: not known), Cycles
// how the waves of a spectrum were measured: 0 over a window, else by wavelets that fade in Cycles
// periods, Trend the name of the line the transform took out of the points before it measured the
// waves ("mean", "ends", "fit"; empty: not known). Filtered waves tell the waves before the filters
// (Source) and the gain of the filters for every wave of them (Gains, by the index of the wave), nil
// for waves that no filter changed. A block sets the info of its output in Init: a block after it
// reads it in its own Init.
type ArrayInfo struct {
	Span   Period
	Size   int
	Cycles Double
	Trend  string
	Source *Array[Wave]
	Gains  *Array[Double]
}

// NOTE: AutoPeriod is a period of the configuration that may be "auto" (the zero period): the
// block takes it from the span of its input then (ArrayInfo).
type AutoPeriod struct {
	Period
}

// NOTE: AutoCount is a count of the configuration that may be "auto" (0): the block takes it from
// the size its input expects then (ArrayInfo), else the larger of its own and that size.
type AutoCount int

// NOTE: ArrayMark is where a reader of an array stands: the values pushed and the resets it has
// seen (Array.Mark, Array.Added).
type ArrayMark struct {
	pushed uint64
	resets uint64
}

type ArrayIterator[T any] struct {
	buffer []T
	index  int
	count  int
}

type Chooser interface {
	Choices() []string
}

// NOTE: Choice is a type of the configuration with a list of named values: its MarshalText and
// UnmarshalText call MarshalChoice and UnmarshalChoice.
type Choice interface {
	~int
	Chooser
}

type Block interface {
	Init(init *Init) error
	Run() error
}

// NOTE: A block tells in a sentence what it does: the palette of the scheme editor and the dialog
// of its configuration show it (Catalog).
type Describer interface {
	Description() string
}

// NOTE: A block that wants the ticks of the past before the first tick of the trading: the engine
// asks it for History ticks (0: none) after Init, runs them through the whole scheme with Replay
// set and tells Primed how many ticks the terminal gave.
type Historian interface {
	History() int
	Primed(copied int)
}

// NOTE: A block that wants the ticks of a stretch of the past before the first tick (a History of
// a span): the engine asks it for Lookback (0: none) after Init and runs the ticks of the terminal
// of that stretch through the whole scheme as the ones of a Historian.
type Lookback interface {
	Lookback() Period
}

// NOTE: The engine gives every block the terminal of its robot (API), the settings of the robot
// (symbol, timeframe, magic, journal, chart), the tick of the current run and the name of the block
// on the scheme. Replay is true while the engine runs the ticks of the history: a block does not
// trade then. A block alone (in a test) may get only what it needs.
type Init struct {
	API      mt5.API
	Settings robot.Settings
	Tick     *Tick
	Replay   *bool
	Name     string
}
