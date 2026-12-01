package cycles

import (
	"errors"
	"fmt"

	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/robots/minimax"
	"orion.io/tools/metabox/pkg/robots/robot"
	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Samples takes a sample of the bid every Ticks ticks, or the close of a bar of the chart
// NOTE: when Ticks is 0 (the first tick of the next bar closes it), and keeps the window of the
// NOTE: samples: the samples of the last Length, Samples of them at most, or the last Samples
// NOTE: samples when Length is 0. The oldest sample stays until the next one is as old as the
// NOTE: window is long, so the window knows the price that stood at its far edge. By the clock a
// NOTE: sample stands at its time and the periods are seconds, by the number a sample is a step of
// NOTE: one. The window is whole when it covers Least percent of its Length or has all its samples.
// NOTE: History is the number of ticks of the past taken at the start, so the window fills before
// NOTE: the trading. The chart shades the window.
type Samples struct {
	Conf struct {
		Ticks   int            `default:"1" min:"0" max:"1048576"`
		Clock   Clock          `default:"clock"`
		Length  synapse.Period `default:"10m"`
		Samples int            `default:"4096" min:"32" max:"65536"`
		Least   synapse.Double `default:"100" min:"1" max:"100"`
		History int            `default:"100000" min:"0" max:"1048576"`
	}
	In struct {
		Tick *synapse.Tick
	}
	Out struct {
		Window Window
	}
	journal   robot.Journal
	zone      robot.Area
	replay    *bool
	idle      bool
	least     float64
	timeframe int64
	origin    int64
	before    float64
	held      float64
	count     int
	barStart  int64
	barClose  float64
	barOpen   bool
}

var (
	_ synapse.Block     = &Samples{}
	_ synapse.Historian = &Samples{}
	_ synapse.Describer = &Samples{}
)

func (self *Samples) Init(init *synapse.Init) error {
	var err error
	self.Free()
	conf, window := &self.Conf, &self.Out.Window
	if init == nil || init.Arena == nil {
		return errors.New("unexpected <nil> arena")
	} else if self.In.Tick == nil {
		return errors.New("unexpected <nil> input 'Tick'")
	}
	span, timeframe := conf.Length.Seconds(), max(init.Settings.Timeframe, 1)
	if conf.Samples < minimax.MinWindow || conf.Samples > minimax.MaxWindow {
		return fmt.Errorf("invalid number of samples (%v)", conf.Samples)
	} else if span > minimax.MaxSpan {
		return fmt.Errorf("invalid window (%v)", conf.Length)
	} else if conf.Ticks == 0 && span > 0 && span < float64(minimax.MinWindow*timeframe) {
		return fmt.Errorf("window of %v s holds less than %v bars of %v s", span,
			minimax.MinWindow, timeframe)
	} else if !(conf.Least >= 1 && conf.Least <= 100) {
		return fmt.Errorf("invalid share of the window (%v)", conf.Least)
	} else if conf.Ticks < 0 || conf.Ticks > minimax.MaxTicks {
		return fmt.Errorf("invalid number of ticks per sample (%v)", conf.Ticks)
	} else if conf.Clock != ClockTime && conf.Clock != ClockNumber {
		return fmt.Errorf("invalid time of a tick (%v)", conf.Clock)
	} else if conf.History < 0 || conf.History > minimax.MaxHistory {
		return fmt.Errorf("invalid number of ticks of the history (%v)", conf.History)
	} else if window.Samples, err = synapse.NewArray[Sample](init.Arena,
		conf.Samples); err != nil {
		return fmt.Errorf("failed to create window: %w", err)
	}
	window.Span, window.Every = int64(conf.Length.Microsecond()/1000), conf.Ticks
	window.Clock = conf.Clock == ClockTime && conf.Ticks > 0
	self.timeframe, self.least = timeframe, float64(conf.Least)/100
	if self.journal, self.replay = init.Settings.Journal, init.Replay; self.journal == nil {
		self.journal = robot.NilJournal{}
	}
	if self.replay == nil {
		self.replay = &self.idle
	}
	if chart := init.Settings.Chart; chart != nil {
		self.zone = chart.Area(robot.Plot{Key: init.Name, Title: "Window"})
	}
	return nil
}

func (self *Samples) Run() error {
	window, tick := &self.Out.Window, self.In.Tick
	microsecond := tick.Time.Microsecond()
	window.Stamp = int64(microsecond / 1000)
	if price := float64(tick.Price.Bid); self.Conf.Ticks > 0 {
		if self.count++; self.count >= self.Conf.Ticks {
			self.count = 0
			self.add(price)
		}
	} else if seconds := int64(microsecond / quote.MaxMicrosecond); self.barOpen &&
		seconds-seconds%self.timeframe == self.barStart {
		self.barClose = price
	} else {
		if self.barOpen {
			self.add(self.barClose)
		}
		self.barStart, self.barClose, self.barOpen = seconds-seconds%self.timeframe, price, true
	}
	if window.Reach = self.reach(); !*self.replay {
		self.zone.Set(window.Stamp, window.Stamp-window.Reach)
	}
	return nil
}

func (self *Samples) Free() {
	self.Out.Window, self.journal, self.zone = Window{}, robot.NilJournal{}, robot.NilArea{}
	self.replay, self.idle, self.least, self.timeframe = nil, false, 0, 0
	self.origin, self.before, self.held, self.count = 0, 0, 0, 0
	self.barStart, self.barClose, self.barOpen = 0, 0, false
}

// NOTE: History asks for as many ticks as the window needs, for bars as many as the configuration
// NOTE: allows, and for none once the window has been whole.
func (self *Samples) History() int {
	if conf := &self.Conf; self.Out.Window.Begun || conf.History <= 0 {
		return 0
	} else if conf.Ticks > 0 {
		return min(conf.History, conf.Samples*conf.Ticks)
	} else {
		return conf.History
	}
}

func (self *Samples) Primed(copied int) {
	if window := &self.Out.Window; window.Span > 0 {
		self.journal.Record(robot.LevelInfo, fmt.Sprintf("%v ticks of the history taken: the "+
			"window covers %v of %v s, %v samples", copied, window.Reach/1000, window.Span/1000,
			window.Samples.Length()))
	} else {
		self.journal.Record(robot.LevelInfo, fmt.Sprintf("%v ticks of the history taken: %v of "+
			"%v samples of the window are there", copied, window.Samples.Length(),
			window.Samples.Capacity()))
	}
}

func (self *Samples) add(sample float64) {
	window, moment := &self.Out.Window, 0.0
	window.Held, window.Elapsed, self.held = self.held, 1, sample
	if window.Clock {
		if self.origin == 0 {
			self.origin = window.Stamp
		}
		moment = float64(window.Stamp-self.origin) / 1000
		window.Elapsed, self.before = moment-self.before, moment
	}
	window.Samples.Push(Sample{Stamp: window.Stamp, Moment: moment, Price: sample})
	window.Taken++
	self.take()
	window.Whole = self.whole()
	window.Begun = window.Begun || window.Whole
}

// NOTE: take lets go of the samples that have left the window. A window that is full of samples
// NOTE: before its time is shorter than asked for: the journal tells it once.
func (self *Samples) take() {
	window := &self.Out.Window
	samples := &window.Samples
	for edge := window.Stamp - window.Span; window.Span > 0 && samples.Length() > 1 &&
		samples.Get(1).Stamp <= edge; {
		samples.Drop(1)
	}
	if reach := self.reach(); samples.Length() == samples.Capacity() && reach < window.Span &&
		!window.Short {
		window.Short = true
		self.journal.Record(robot.LevelWarning, fmt.Sprintf("%v samples cover %v s of the window "+
			"of %v s: more samples or more ticks per sample make it whole", samples.Capacity(),
			reach/1000, window.Span/1000))
	}
}

func (self *Samples) whole() bool {
	window := &self.Out.Window
	length := window.Samples.Length()
	return length == window.Samples.Capacity() || window.Span > 0 &&
		length >= minimax.SpectrumLeast && float64(self.reach()) >= float64(window.Span)*self.least
}

// NOTE: reach is the time the window covers now, milliseconds: not more than it was asked for.
func (self *Samples) reach() int64 {
	window := &self.Out.Window
	if window.Samples.Length() == 0 {
		return 0
	}
	result := window.Stamp - window.Samples.Get(0).Stamp
	if window.Span > 0 {
		result = min(result, window.Span)
	}
	return result
}

func (self *Samples) Description() string {
	return "Minimax as it is: the window of samples of the bid, by ticks or by bars, filled from " +
		"the history."
}
