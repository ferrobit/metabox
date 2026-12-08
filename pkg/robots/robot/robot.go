package robot

import (
	"orion.io/tools/metabox/pkg/defaults"
	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
)

type Level string

type Journal interface {
	Record(level Level, text string)
}

// NOTE: Plot describes a line a robot draws on the chart of its symbol: what it looks at when it
// NOTE: decides. An empty Pane puts the line over the prices, lines with the same Pane share one
// NOTE: pane under the prices and Pane is the title of that pane. Kind is set by the chart: a line
// NOTE: over time, a spectrum or a curve. Unit names a sample of a spectrum ("ticks", "bars").
// NOTE: Fill is the key of another line of the same place: the chart fills the space between the
// NOTE: two lines (a band), the stretch of an area of the robot in another color.
type Plot struct {
	Key    string `json:"key"`
	Title  string `json:"title"`
	Pane   string `json:"pane"`
	Format string `json:"format"`
	Kind   string `json:"kind"`
	Unit   string `json:"unit"`
	Fill   string `json:"fill,omitempty"`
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

// NOTE: Curve takes a line that is drawn anew as a whole: the prices a robot has worked out at the
// NOTE: moment `time` for the stretch of `span` milliseconds that ends at it, len(values) of them
// NOTE: evenly in time. The values are copied. The chart shows the curve of the moment on the
// NOTE: screen over the prices, so the earlier curves are kept.
type Curve interface {
	Draw(time int64, span int64, values []float64)
}

// NOTE: Area takes the stretch of time a robot works on: at the moment `time` it looks at the
// NOTE: prices since `start` (milliseconds). The chart shades the stretch of the moment on the
// NOTE: screen over the prices: a robot that tells it with every tick has it up to the last tick.
type Area interface {
	Set(time int64, start int64)
}

// NOTE: Chart is where a robot declares what it draws. It asks once, when it is created.
type Chart interface {
	Line(plot Plot) Line
	Spectrum(plot Plot) Spectrum
	Curve(plot Plot) Curve
	Area(plot Plot) Area
}

// NOTE: Status takes what a robot waits for before it trades, in a few words that go on after
// NOTE: "Waits for": "" when it waits for nothing. A robot tells it when it changes, not with
// NOTE: every tick.
type Status interface {
	Wait(text string)
}

// NOTE: Group is the section of the dialog the input stands in: inputs of one group are shown
// NOTE: together under that title, in the order of the program. No group: the common section.
type Input struct {
	Key   string  `json:"key"`
	Title string  `json:"title"`
	Value float64 `json:"value"`
	Group string  `json:"group,omitempty"`
}

// NOTE: Group is the section of the list of robots the program stands in (robots.Group*).
type Program struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Version     string  `json:"version"`
	Style       string  `json:"style"`
	Description string  `json:"description"`
	Group       string  `json:"group"`
	Inputs      []Input `json:"inputs"`
}

type Settings struct {
	Symbol    string
	Timeframe int64
	Magic     types.Ulong
	Inputs    map[string]float64
	Journal   Journal
	Chart     Chart
	Status    Status
}

type NilJournal struct{}
type NilChart struct{}
type NilLine struct{}
type NilSpectrum struct{}
type NilCurve struct{}
type NilArea struct{}
type NilStatus struct{}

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

// NOTE: An area of the kind KindMark (Plot.Kind given to Chart.Area) is drawn as a lane at the
// NOTE: foot of the prices: a stripe as long as its stretch with the title, not a shaded stretch.
const (
	KindLine     = ""
	KindSpectrum = "spectrum"
	KindCurve    = "curve"
	KindArea     = "area"
	KindMark     = "mark"
)

var (
	_ Journal  = NilJournal{}
	_ Chart    = NilChart{}
	_ Line     = NilLine{}
	_ Spectrum = NilSpectrum{}
	_ Curve    = NilCurve{}
	_ Area     = NilArea{}
	_ Status   = NilStatus{}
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

func (self NilChart) Curve(plot Plot) Curve {
	return NilCurve{}
}

func (self NilCurve) Draw(time int64, span int64, values []float64) {
}

func (self NilChart) Area(plot Plot) Area {
	return NilArea{}
}

func (self NilArea) Set(time int64, start int64) {
}

func (self NilStatus) Wait(text string) {
}

// NOTE: DefaultInputs gives the inputs the values of the robot in defaults.json
// NOTE: (robots.inputs.<id>); an input the file does not name keeps 0, the catalog test finds it.
func DefaultInputs(id string, inputs []Input) []Input {
	var values map[string]float64
	if err := defaults.Decode(&values, "robots", "inputs", id); err == nil {
		for index := range inputs {
			inputs[index].Value = values[inputs[index].Key]
		}
	}
	return inputs
}
