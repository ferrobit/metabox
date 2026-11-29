package desk

import (
	"math"
	"sort"
	"strconv"

	"orion.io/tools/metabox/pkg/robots"
)

type PlotValues []float64

// NOTE: PlotRecord is a line of a robot: the points not older than the asked moment. A value that
// NOTE: is not a number (null in JSON) breaks the line: the robot was stopped there.
type PlotRecord struct {
	robots.Plot
	Time  []int64    `json:"time"`
	Value PlotValues `json:"value"`
}

// NOTE: SpectrumRecord is the last spectrum a robot has shown: Levels at frequencies from 1 to Top
// NOTE: waves per window on a log scale, Window in samples, Picked is the period the robot took.
type SpectrumRecord struct {
	robots.Plot
	Time   int64      `json:"time"`
	Top    float64    `json:"top"`
	Window float64    `json:"window"`
	Picked float64    `json:"picked"`
	Levels PlotValues `json:"levels"`
}

type RobotPlots struct {
	Robot   string           `json:"robot"`
	Program string           `json:"program"`
	Name    string           `json:"name"`
	Symbol  string           `json:"symbol"`
	Plots   []PlotRecord     `json:"plots"`
	Spectra []SpectrumRecord `json:"spectra"`
}

// NOTE: Plots are the lines of the robots of a terminal. Epoch changes when the lines start again
// NOTE: (a restart, a new robot): what was read under another epoch must be dropped.
type Plots struct {
	Epoch  uint64       `json:"epoch"`
	Time   int64        `json:"time"`
	Robots []RobotPlots `json:"robots"`
}

type tracePoint struct {
	time  int64
	value float64
}

// NOTE: trace keeps a line of a robot in bounded memory: the last points as they came and a
// NOTE: thinned history. When the history is full, every second point of it is dropped and from
// NOTE: then on it takes half as many points as before.
type trace struct {
	plot   robots.Plot
	times  []int64
	values []float64
	stride int
	passed int
	ring   []tracePoint
	next   int
	filled int
}

type picture struct {
	plot   robots.Plot
	time   int64
	top    float64
	window float64
	picked float64
	levels []float64
}

const (
	TraceRecent   = 4096
	TraceHistory  = 1 << 17
	PlotPrecision = 10
)

var (
	_ robots.Line     = &trace{}
	_ robots.Spectrum = &picture{}
)

func (self PlotValues) MarshalJSON() ([]byte, error) {
	result := append(make([]byte, 0, 2+len(self)*(PlotPrecision+3)), '[')
	for index, value := range self {
		if index > 0 {
			result = append(result, ',')
		}
		if math.IsNaN(value) || math.IsInf(value, 0) {
			result = append(result, "null"...)
		} else {
			result = strconv.AppendFloat(result, value, 'g', PlotPrecision, 64)
		}
	}
	return append(result, ']'), nil
}

func makeTrace(plot robots.Plot) *trace {
	return &trace{plot: plot, stride: 1, ring: make([]tracePoint, TraceRecent)}
}

func (self *trace) Add(time int64, value float64) {
	if self.filled == len(self.ring) {
		self.keep(self.ring[self.next])
	} else {
		self.filled++
	}
	self.ring[self.next] = tracePoint{time: time, value: value}
	if self.next++; self.next == len(self.ring) {
		self.next = 0
	}
}

func (self *trace) keep(point tracePoint) {
	if self.passed++; self.passed < self.stride && !math.IsNaN(point.value) {
		return
	}
	self.passed = 0
	if len(self.times) >= TraceHistory {
		count := 0
		for index := 1; index < len(self.times); index += 2 {
			self.times[count], self.values[count] = self.times[index], self.values[index]
			if math.IsNaN(self.values[index-1]) {
				self.values[count] = math.NaN()
			}
			count++
		}
		self.times, self.values, self.stride = self.times[:count], self.values[:count], 2*self.stride
	}
	self.times, self.values = append(self.times, point.time), append(self.values, point.value)
}

func (self *trace) last() (tracePoint, bool) {
	if self.filled == 0 {
		return tracePoint{}, false
	}
	return self.ring[(self.next+len(self.ring)-1)%len(self.ring)], true
}

// NOTE: cut breaks the line: a stopped robot does not know the value until it adds a point again.
func (self *trace) cut(time int64) {
	if point, ok := self.last(); ok && !math.IsNaN(point.value) {
		self.Add(max(time, point.time), math.NaN())
	}
}

func (self *trace) read(after int64) PlotRecord {
	first := sort.Search(len(self.times), func(index int) bool {
		return self.times[index] >= after
	})
	count := len(self.times) - first + self.filled
	result := PlotRecord{Plot: self.plot, Time: make([]int64, 0, count),
		Value: make(PlotValues, 0, count)}
	result.Time = append(result.Time, self.times[first:]...)
	result.Value = append(result.Value, self.values[first:]...)
	start := self.next + len(self.ring) - self.filled
	for index := range self.filled {
		if point := self.ring[(start+index)%len(self.ring)]; point.time >= after {
			result.Time, result.Value = append(result.Time, point.time),
				append(result.Value, point.value)
		}
	}
	return result
}

func (self *picture) Set(time int64, levels []float64, top, window, picked float64) {
	self.time, self.top, self.window, self.picked = time, top, window, picked
	self.levels = append(self.levels[:0], levels...)
}

func (self *picture) read() SpectrumRecord {
	return SpectrumRecord{Plot: self.plot, Time: self.time, Top: self.top, Window: self.window,
		Picked: self.picked, Levels: append(make(PlotValues, 0, len(self.levels)), self.levels...)}
}
