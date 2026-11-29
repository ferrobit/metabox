package robot

import (
	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
)

type Level string

type Journal interface {
	Record(level Level, text string)
}

// NOTE: Plot describes a line a robot draws on the chart of its symbol: what it looks at when it
// NOTE: decides. An empty Pane puts the line over the prices, lines with the same Pane share one
// NOTE: pane under the prices and Pane is the title of that pane. Kind is set by the chart: a line
// NOTE: over time or a spectrum. Unit names a sample of a spectrum ("ticks", "bars").
type Plot struct {
	Key    string `json:"key"`
	Title  string `json:"title"`
	Pane   string `json:"pane"`
	Format string `json:"format"`
	Kind   string `json:"kind"`
	Unit   string `json:"unit"`
}

// NOTE: Line takes the points of one plot: the time in milliseconds and the value. The line holds
// NOTE: its value until the next point.
type Line interface {
	Add(time int64, value float64)
}

// NOTE: Spectrum takes a picture that is not a line over time: the amplitude spectrum a robot has
// NOTE: computed at the moment `time`. The levels stand at len(levels) frequencies from 1 to top
// NOTE: waves per window on a log scale, window is the length of the window in samples, span is
// NOTE: the time the window covers (milliseconds), picked is the period in samples the robot took
// NOTE: from the spectrum (0: none). The levels are copied. The chart shows the picture of the
// NOTE: moment on the screen, so the earlier pictures are kept.
type Spectrum interface {
	Set(time int64, levels []float64, top, window, picked float64, span int64)
}

// NOTE: Chart is where a robot declares what it draws. It asks once, when it is created.
type Chart interface {
	Line(plot Plot) Line
	Spectrum(plot Plot) Spectrum
}

type Input struct {
	Key   string  `json:"key"`
	Title string  `json:"title"`
	Value float64 `json:"value"`
}

type Program struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Version     string  `json:"version"`
	Style       string  `json:"style"`
	Description string  `json:"description"`
	Inputs      []Input `json:"inputs"`
}

type Settings struct {
	Symbol    string
	Timeframe int64
	Magic     types.Ulong
	Inputs    map[string]float64
	Journal   Journal
	Chart     Chart
}

type NilJournal struct{}
type NilChart struct{}
type NilLine struct{}
type NilSpectrum struct{}

const (
	LevelInfo    Level = "info"
	LevelWarning Level = "warning"
	LevelError   Level = "error"
)

const (
	FormatNumber = ""
	FormatPrice  = "price"
	FormatPoints = "points"
)

const (
	KindLine     = ""
	KindSpectrum = "spectrum"
)

var (
	_ Journal  = NilJournal{}
	_ Chart    = NilChart{}
	_ Line     = NilLine{}
	_ Spectrum = NilSpectrum{}
)

func (self NilJournal) Record(level Level, text string) {
}

func (self NilChart) Line(plot Plot) Line {
	return NilLine{}
}

func (self NilLine) Add(time int64, value float64) {
}

func (self NilChart) Spectrum(plot Plot) Spectrum {
	return NilSpectrum{}
}

func (self NilSpectrum) Set(time int64, levels []float64, top, window, picked float64,
	span int64) {
}
