package desk

import (
	"math"
	"sort"
	"strconv"

	"orion.io/tools/metabox/pkg/robots"
)

type PlotValues []float64
type LevelValues []float32

// NOTE: PlotRecord is a line of a robot: the points not older than the asked moment. A value that
// NOTE: is not a number (null in JSON) breaks the line: the robot was stopped there. An area of a
// NOTE: robot (Kind is "area") is such a line: its value is the length in seconds of the stretch
// NOTE: of time that ends at the point; Upper and Lower are the levels of its last moment.
type PlotRecord struct {
	robots.Plot
	Time  []int64    `json:"time"`
	Value PlotValues `json:"value"`
	Upper float64    `json:"upper,omitempty"`
	Lower float64    `json:"lower,omitempty"`
}

// NOTE: SpectrumRecord is a spectrum a robot has shown at the moment Time: Levels at frequencies
// NOTE: from 1 to Top waves per window on a log scale, Window in samples, Span is the time the
// NOTE: window covers (milliseconds), Picked is the period the robot took (samples). A curve of a
// NOTE: robot (Kind is "curve") is such a record too: its Levels are prices less Base, evenly in
// NOTE: time over the Span that ends at Time.
type SpectrumRecord struct {
	robots.Plot
	Time   int64       `json:"time"`
	Top    float64     `json:"top"`
	Window float64     `json:"window"`
	Picked float64     `json:"picked"`
	Span   int64       `json:"span"`
	Base   float64     `json:"base"`
	Levels LevelValues `json:"levels"`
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
	upper  float64
	lower  float64
}

type frame struct {
	time   int64
	top    float64
	window float64
	picked float64
	span   int64
	base   float64
	levels []float32
}

// NOTE: picture keeps the spectra of a robot in bounded memory like a trace keeps a line: the last
// NOTE: ones as they came and a thinned history, so that a chart scrolled back shows the spectrum
// NOTE: the robot had at that moment. The levels of a dropped spectrum are used again.
type picture struct {
	plot   robots.Plot
	frames []frame
	stride int
	passed int
	ring   []frame
	next   int
	filled int
	spare  [][]float32
}

const (
	TraceRecent    = 4096
	TraceHistory   = 1 << 17
	PictureRecent  = 64
	PictureHistory = 1024
	PlotPrecision  = 10
	LevelPrecision = 6
)

var (
	_ robots.Line     = &trace{}
	_ robots.Area     = &trace{}
	_ robots.Spectrum = &picture{}
	_ robots.Curve    = &picture{}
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

func (self LevelValues) MarshalJSON() ([]byte, error) {
	result := append(make([]byte, 0, 2+len(self)*(LevelPrecision+7)), '[')
	for index, value := range self {
		if index > 0 {
			result = append(result, ',')
		}
		if number := float64(value); math.IsNaN(number) || math.IsInf(number, 0) {
			result = append(result, "null"...)
		} else {
			result = strconv.AppendFloat(result, number, 'g', LevelPrecision, 32)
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

// NOTE: Set keeps an area of a robot as a line: at the moment `time` its value is the length of
// NOTE: the area in seconds, the area ends at that moment. Its levels are kept for the last
// NOTE: moment only: the chart draws the area the robot has now.
func (self *trace) Set(time int64, start int64, upper float64, lower float64) {
	self.upper, self.lower = upper, lower
	self.Add(time, float64(time-start)/1000)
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
		Value: make(PlotValues, 0, count), Upper: self.upper, Lower: self.lower}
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

func makePicture(plot robots.Plot) *picture {
	return &picture{plot: plot, stride: 1, ring: make([]frame, PictureRecent)}
}

func (self *picture) Set(time int64, levels []float64, top, window, picked float64,
	span int64) {
	self.put(time, levels, top, window, picked, span, 0)
}

// NOTE: Draw keeps a curve as a picture: the prices less the first one, so that the short numbers
// NOTE: of a picture hold every digit of a price.
func (self *picture) Draw(time int64, span int64, values []float64) {
	if len(values) > 0 {
		self.put(time, values, 0, 0, 0, span, values[0])
	}
}

func (self *picture) put(time int64, levels []float64, top, window, picked float64, span int64,
	base float64) {
	target := &self.ring[self.next]
	if self.filled == len(self.ring) {
		self.keep(target)
	} else {
		self.filled++
	}
	if target.levels == nil && len(self.spare) > 0 {
		target.levels, self.spare = self.spare[len(self.spare)-1], self.spare[:len(self.spare)-1]
	}
	target.time, target.top, target.window, target.picked, target.span = time, top, window, picked,
		span
	target.base, target.levels = base, target.levels[:0]
	for _, level := range levels {
		target.levels = append(target.levels, float32(level-base))
	}
	if self.next++; self.next == len(self.ring) {
		self.next = 0
	}
}

// NOTE: keep moves the oldest of the last spectra into the history, every stride-th one. A full
// NOTE: history drops every second spectrum and takes half as many from then on.
func (self *picture) keep(source *frame) {
	if self.passed++; self.passed < self.stride {
		return
	}
	self.passed = 0
	if len(self.frames) >= PictureHistory {
		count := 0
		for index := range self.frames {
			if index%2 == 1 {
				self.frames[count] = self.frames[index]
				count++
			} else {
				self.spare = append(self.spare, self.frames[index].levels)
			}
		}
		clear(self.frames[count:])
		self.frames, self.stride = self.frames[:count], 2*self.stride
	}
	self.frames = append(self.frames, *source)
	source.levels = nil
}

func (self *picture) recent(index int) *frame {
	return &self.ring[(self.next+len(self.ring)-self.filled+index)%len(self.ring)]
}

// NOTE: at finds the spectrum the robot had at the moment: the last one not later than it, the
// NOTE: first one when the moment is before every spectrum.
func (self *picture) at(time int64) (SpectrumRecord, bool) {
	var found *frame
	if place := sort.Search(self.filled, func(index int) bool {
		return self.recent(index).time > time
	}); place > 0 {
		found = self.recent(place - 1)
	} else if place := sort.Search(len(self.frames), func(index int) bool {
		return self.frames[index].time > time
	}); place > 0 {
		found = &self.frames[place-1]
	} else if len(self.frames) > 0 {
		found = &self.frames[0]
	} else if self.filled > 0 {
		found = self.recent(0)
	} else {
		return SpectrumRecord{Plot: self.plot, Levels: LevelValues{}}, false
	}
	return SpectrumRecord{Plot: self.plot, Time: found.time, Top: found.top, Window: found.window,
		Picked: found.picked, Span: found.span, Base: found.base,
		Levels: append(make(LevelValues, 0, len(found.levels)), found.levels...)}, true
}

func (self *picture) read() SpectrumRecord {
	result, _ := self.at(math.MaxInt64)
	return result
}
