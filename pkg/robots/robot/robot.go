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
// NOTE: pane under the prices and Pane is the title of that pane.
type Plot struct {
	Key    string `json:"key"`
	Title  string `json:"title"`
	Pane   string `json:"pane"`
	Format string `json:"format"`
}

// NOTE: Line takes the points of one plot: the time in milliseconds and the value. The line holds
// NOTE: its value until the next point.
type Line interface {
	Add(time int64, value float64)
}

// NOTE: Chart is where a robot declares its lines. It asks for them once, when it is created.
type Chart interface {
	Line(plot Plot) Line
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

var (
	_ Journal = NilJournal{}
	_ Chart   = NilChart{}
	_ Line    = NilLine{}
)

func (self NilJournal) Record(level Level, text string) {
}

func (self NilChart) Line(plot Plot) Line {
	return NilLine{}
}

func (self NilLine) Add(time int64, value float64) {
}
