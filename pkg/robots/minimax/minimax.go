package minimax

import (
	"fmt"
	"math"

	"orion.io/tools/metabox/pkg/expert"
	"orion.io/tools/metabox/pkg/market/providers/mt5"
	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
	"orion.io/tools/metabox/pkg/robots/robot"
)

type holding struct {
	ticket types.Ulong
	volume types.Double
	buy    bool
}

// NOTE: Minimax trades the turns of the price filtered at the first dip of its Fourier spectrum.
// NOTE: A sample of the price is every N-th tick, or the close of a bar when N is 0. Every few
// NOTE: samples it looks at the spectrum of the last samples (the Fourier spectrum of the window,
// NOTE: or the running wavelets of the Scalogram), blends it into the average of the recent
// NOTE: spectra and finds the first dip of the average from the long waves. The period of the
// NOTE: low-pass filter of the chosen family and order glides to that dip (or stays at the period
// NOTE: given by hand): the filter is one, its line has no jumps. The robot buys when the line
// NOTE: turns up, sells when it turns down. One position, stop loss.
// NOTE: Ticks do not come evenly. With the clock on, a sample of ticks stands at its real time:
// NOTE: the spectrum, the filter and every period are in seconds, a pause is a pause. With the
// NOTE: clock off (and for bars, which are even) a sample is a step of 1 and periods are samples.
// NOTE: The window does not wait for the ticks to come: at the start the robot asks the terminal
// NOTE: for the last ticks of the history and takes them as if they had come one by one, so the
// NOTE: filter stands before the first tick of the trading. No turn of the past is traded.
type minimax struct {
	expert.NilHandler
	symbol    string
	timeframe int64
	magic     types.Ulong
	journal   robot.Journal
	traced    robot.Line
	picture   robot.Spectrum
	curve     robot.Curve
	stamp     int64
	origin    int64
	family    Family
	order     int
	harmonics int
	refit     int
	every     int
	count     int
	method    int
	clock     bool
	restore   bool
	cycles    float64
	depth     float64
	change    float64
	pace      float64
	manual    float64
	target    float64
	share     float64
	held      float64
	before    float64
	stamps    []int64
	lots      types.Double
	stop      types.Double
	closes    []float64
	moments   []float64
	window    []float64
	times     []float64
	restored  []float64
	next      int
	filled    int
	spectrum  Spectrum
	running   Spectrum
	scalogram Scalogram
	filter    Filter
	line      float64
	slope     int
	elapsed   int
	silent    bool
	volume    types.Double
	point     types.Double
	scale     float64
	digits    int
	level     types.Double
	filling   types.EnumOrderTypeFilling
	barStart  int64
	barClose  types.Double
	barOpen   bool
	ready     bool
	history   int
	attempts  int
	past      []types.MqlTick
	tick      types.MqlTick
	request   types.MqlTradeRequest
	result    types.MqlTradeResult
}

const (
	ID            = "minimax"
	MinWindow     = 32
	MaxWindow     = 1 << 16
	MaxTicks      = 1 << 20
	MaxPeriod     = 1e7
	MaxMemory     = 1000
	MaxDepth      = 60
	MaxHistory    = 1 << 20
	Attempts      = 3
	CurvePoints   = 160
	CommentPrefix = "minimax"
)

const (
	MethodFourier = iota
	MethodWavelets
)

// NOTE: Nothing of the method is a constant: every number of it is an input, to be tuned by hand.
// NOTE: The spectrum is averaged over about `memory` windows. A dip of `depth` dB counts. The
// NOTE: wanted period follows a dip that moved by more than `change` percent of it, the period of
// NOTE: the filter goes to the wanted one by `glide` percent of itself per sample at most.
var Program = robot.Program{ID: ID, Name: "Minimax", Version: "2.0.0", Style: "Cycles",
	Description: "Finds the first dip of the spectrum of the last samples of the price (the " +
		"Fourier spectrum of the window as the chart indicator FT shows it, or running wavelets " +
		"that are kept up with every tick), averaged over the recent windows, moves a low-pass " +
		"filter to that period and trades the turns of the filtered price: buys when it turns " +
		"up, sells when it turns down. The period may be given by hand instead. A sample is " +
		"every N-th tick, or the close of a bar of the timeframe when N is 0. Ticks do not come " +
		"evenly: with the clock on, samples of ticks stand at their real time and periods are " +
		"seconds. The filter runs forward only, so the line lags by about a fifth of the " +
		"period; the restored price on the chart is the window without the waves shorter than " +
		"the period, drawn with hindsight. At the start the window is filled with the last " +
		"ticks of the history, so the robot does not wait for it to fill. Filter: 0 Bessel, " +
		"1 Butterworth, 2 Chebyshev.",
	Inputs: []robot.Input{{Key: "window", Title: "Spectrum window, samples", Value: 512},
		{Key: "ticks", Title: "Ticks per sample (0: bars)", Value: 1},
		{Key: "clock", Title: "Time of a tick (0: its number, 1: the clock)", Value: 1},
		{Key: "method", Title: "Spectrum (0: Fourier of the window, 1: running wavelets)",
			Value: 0},
		{Key: "cycles", Title: "Wavelet length, periods", Value: 4},
		{Key: "harmonics", Title: "Waves", Value: 64},
		{Key: "memory", Title: "Spectrum averaging, windows (0: none)", Value: 2},
		{Key: "depth", Title: "Dip depth, dB", Value: 0},
		{Key: "change", Title: "Period dead band, %", Value: 20},
		{Key: "glide", Title: "Period glide, % per sample (0: at once)", Value: 2},
		{Key: "family", Title: "Filter", Value: 0},
		{Key: "order", Title: "Filter order", Value: 2},
		{Key: "refit", Title: "Refit every N samples", Value: 16},
		{Key: "period", Title: "Filter period, s or samples (0: first dip)", Value: 0},
		{Key: "restore", Title: "Restored price on the chart (0: off, 1: on)", Value: 1},
		{Key: "history", Title: "Ticks of the history at the start, at most (0: none)",
			Value: 100000},
		{Key: "lots", Title: "Volume, lots", Value: 1},
		{Key: "stop", Title: "Stop loss, points", Value: 300}}}

var paneNames = []string{"Fourier spectrum", "Wavelet spectrum"}

var (
	_ mt5.Handler   = &minimax{}
	_ expert.Binder = &minimax{}
)

func New(settings robot.Settings) (mt5.Handler, error) {
	inputs := settings.Inputs
	window, harmonics := int(inputs["window"]), int(inputs["harmonics"])
	family, order, refit := Family(inputs["family"]), int(inputs["order"]), int(inputs["refit"])
	every, manual, method := int(inputs["ticks"]), inputs["period"], int(inputs["method"])
	memory, share := inputs["memory"], 1.0
	if window < MinWindow || window > MaxWindow {
		return nil, fmt.Errorf("invalid window (%v)", inputs["window"])
	} else if every < 0 || every > MaxTicks || float64(every) != inputs["ticks"] {
		return nil, fmt.Errorf("invalid number of ticks per sample (%v)", inputs["ticks"])
	} else if harmonics < 2 || harmonics > window/2 {
		return nil, fmt.Errorf("invalid number of waves (%v)", inputs["harmonics"])
	} else if family < FamilyBessel || family > FamilyChebyshev ||
		float64(family) != inputs["family"] {
		return nil, fmt.Errorf("invalid filter (%v)", inputs["family"])
	} else if order < 1 || order > MaxOrder {
		return nil, fmt.Errorf("invalid filter order (%v)", inputs["order"])
	} else if refit < 1 {
		return nil, fmt.Errorf("invalid refit (%v)", inputs["refit"])
	} else if manual != 0 && !(manual > 2 && manual <= MaxPeriod) {
		return nil, fmt.Errorf("invalid filter period (%v)", inputs["period"])
	} else if inputs["clock"] != 0 && inputs["clock"] != 1 {
		return nil, fmt.Errorf("invalid time of a tick (%v)", inputs["clock"])
	} else if (method != MethodFourier && method != MethodWavelets) ||
		float64(method) != inputs["method"] {
		return nil, fmt.Errorf("invalid spectrum (%v)", inputs["method"])
	} else if !(inputs["cycles"] >= MinCycles && inputs["cycles"] <= MaxCycles) {
		return nil, fmt.Errorf("invalid wavelet length (%v)", inputs["cycles"])
	} else if !(memory >= 0 && memory <= MaxMemory) {
		return nil, fmt.Errorf("invalid spectrum averaging (%v)", inputs["memory"])
	} else if !(inputs["depth"] >= 0 && inputs["depth"] <= MaxDepth) {
		return nil, fmt.Errorf("invalid dip depth (%v)", inputs["depth"])
	} else if !(inputs["change"] >= 0 && inputs["change"] <= 100) {
		return nil, fmt.Errorf("invalid period dead band (%v)", inputs["change"])
	} else if !(inputs["glide"] >= 0 && inputs["glide"] <= 100) {
		return nil, fmt.Errorf("invalid period glide (%v)", inputs["glide"])
	} else if inputs["restore"] != 0 && inputs["restore"] != 1 {
		return nil, fmt.Errorf("invalid restored price (%v)", inputs["restore"])
	} else if !(inputs["history"] >= 0 && inputs["history"] <= MaxHistory) ||
		inputs["history"] != math.Trunc(inputs["history"]) {
		return nil, fmt.Errorf("invalid number of ticks of the history (%v)", inputs["history"])
	} else if inputs["lots"] <= 0 {
		return nil, fmt.Errorf("invalid volume (%v)", inputs["lots"])
	} else if inputs["stop"] < 0 {
		return nil, fmt.Errorf("invalid stop loss (%v)", inputs["stop"])
	}
	journal, chart := settings.Journal, settings.Chart
	if journal == nil {
		journal = robot.NilJournal{}
	}
	if chart == nil {
		chart = robot.NilChart{}
	}
	if memory > 0 {
		share = min(1, float64(refit)/(float64(window)*memory))
	}
	result := &minimax{symbol: settings.Symbol, timeframe: max(settings.Timeframe, 1),
		magic: settings.Magic, journal: journal, family: family, order: order,
		traced: chart.Line(robot.Plot{Key: "line", Title: "Filtered price",
			Format: robot.FormatPrice}),
		picture: chart.Spectrum(robot.Plot{Key: "spectrum", Title: "Amplitude",
			Pane: paneNames[method], Unit: unit(every)}),
		curve:     robot.NilCurve{},
		harmonics: harmonics, refit: refit, every: every, manual: manual, method: method,
		clock: inputs["clock"] == 1 && every > 0, restore: inputs["restore"] == 1,
		cycles: inputs["cycles"], depth: inputs["depth"], change: inputs["change"] / 100,
		pace: inputs["glide"] / 100, share: share, history: int(inputs["history"]),
		lots: types.Double(inputs["lots"]), stop: types.Double(inputs["stop"]),
		closes: make([]float64, window), stamps: make([]int64, window),
		window: make([]float64, window), spectrum: MakeSpectrum(window)}
	if result.clock {
		result.moments, result.times = make([]float64, window), make([]float64, window)
	}
	if result.restore {
		result.restored = make([]float64, CurvePoints)
		result.curve = chart.Curve(robot.Plot{Key: "restored", Title: "Restored price",
			Format: robot.FormatPrice})
	}
	if method == MethodWavelets {
		result.running, result.scalogram = MakeSpectrum(window), MakeScalogram()
	}
	return result, nil
}

func (self *minimax) OnInit() types.Int {
	self.point = self.SymbolInfoDouble(self.symbol, types.SymbolPoint)
	self.digits = int(self.SymbolInfoInteger(self.symbol, types.SymbolDigits))
	self.scale = math.Pow10(self.digits)
	self.level = types.Double(self.SymbolInfoInteger(self.symbol, types.SymbolTradeStopsLevel))
	minimum := self.SymbolInfoDouble(self.symbol, types.SymbolVolumeMin)
	maximum := self.SymbolInfoDouble(self.symbol, types.SymbolVolumeMax)
	step := self.SymbolInfoDouble(self.symbol, types.SymbolVolumeStep)
	modes := types.EnumSymbolFillingFlags(self.SymbolInfoInteger(self.symbol,
		types.SymbolFillingMode))
	if self.point <= 0 || step <= 0 || minimum <= 0 || maximum < minimum {
		self.journal.Record(robot.LevelError, fmt.Sprintf("symbol %v is not available", self.symbol))
		return types.Int(types.InitFailed)
	}
	self.volume = types.Double(math.Round(float64(self.lots/step))) * step
	self.volume = min(max(self.volume, minimum), maximum)
	switch {
	case modes&types.SymbolFillingFok != 0:
		self.filling = types.OrderFillingFok
	case modes&types.SymbolFillingIoc != 0:
		self.filling = types.OrderFillingIoc
	default:
		self.filling = types.OrderFillingReturn
	}
	self.ready = true
	self.journal.Record(robot.LevelInfo, fmt.Sprintf("started on %v: window %v samples (%v), "+
		"%v, %v waves, filter %v order %v, periods in %v, volume %.2f", self.symbol,
		len(self.closes), self.sampling(), paneNames[self.method], self.harmonics,
		FamilyName(self.family), self.order, self.measure(), float64(self.volume)))
	if self.attempts = 0; self.history > 0 && !self.prime() {
		self.attempts = Attempts
		self.journal.Record(robot.LevelWarning, fmt.Sprintf("the terminal gave no ticks of the "+
			"history (error %v): the window fills with the ticks to come", self.GetLastError()))
	}
	return types.Int(types.InitSucceeded)
}

func (self *minimax) OnDeinit(reason types.Int) {
	self.ready = false
	self.journal.Record(robot.LevelInfo, fmt.Sprintf("stopped (reason %v)", reason))
}

func (self *minimax) OnTick() {
	if !self.ready || !self.SymbolInfoTick(self.symbol, &self.tick) {
		return
	} else if self.attempts > 0 && self.retry() {
		return
	}
	self.stamp = int64(self.tick.TimeMsc)
	signal := self.update(int64(self.tick.Time), self.tick.Bid)
	if signal == 0 {
		return
	}
	current, found := self.position()
	if found && current.buy != (signal > 0) {
		found = !self.close(&current)
	}
	if !found {
		self.open(signal > 0)
	}
}

// NOTE: prime fills the window with the last ticks of the history: as many as the window needs,
// NOTE: for bars as many as the input allows. It is false when the terminal has refused, the
// NOTE: history of a real terminal may still be loading then.
func (self *minimax) prime() bool {
	need := self.history
	if self.every > 0 {
		need = min(need, len(self.closes)*self.every)
	}
	copied := int(self.CopyTicks(self.symbol, &self.past, types.Uint(types.CopyTicksInfo), 0,
		types.Uint(need)))
	if copied < 0 {
		return false
	}
	for index := range self.past[:min(copied, len(self.past))] {
		if tick := &self.past[index]; tick.Bid > 0 {
			self.stamp = int64(tick.TimeMsc)
			self.update(int64(tick.Time), tick.Bid)
		}
	}
	self.past = nil
	self.journal.Record(robot.LevelInfo, fmt.Sprintf("%v ticks of the history taken: %v of %v "+
		"samples of the window are there", copied, self.filled, len(self.closes)))
	return true
}

// NOTE: retry asks for the history once more on a tick. The history ends with that very tick
// NOTE: then, so it is true when the tick has been taken already.
func (self *minimax) retry() bool {
	if self.attempts--; self.filled == len(self.closes) || !self.prime() {
		return false
	}
	self.attempts = 0
	return self.stamp >= int64(self.tick.TimeMsc)
}

func unit(every int) string {
	if every == 0 {
		return "bars"
	} else if every == 1 {
		return "ticks"
	}
	return "samples"
}

// NOTE: measure names the unit of the periods: seconds with the clock, samples without it.
func (self *minimax) measure() string {
	if self.clock {
		return "s"
	}
	return "samples"
}

func (self *minimax) sampling() string {
	if self.every == 0 {
		return fmt.Sprintf("closes of bars of %v s", self.timeframe)
	} else if self.every == 1 {
		return "every tick"
	}
	return fmt.Sprintf("every %v ticks", self.every)
}

// NOTE: update takes a tick and returns the signal of the sample it completes, 0 when it completes
// NOTE: none. A sample of ticks is acted on at once, a bar only when the first tick of the next
// NOTE: bar shows that it is closed.
func (self *minimax) update(seconds int64, price types.Double) int {
	if self.every > 0 {
		if self.count++; self.count < self.every {
			return 0
		}
		self.count = 0
		return self.add(float64(price))
	}
	start := seconds - seconds%self.timeframe
	if self.barOpen && start == self.barStart {
		self.barClose = price
		return 0
	}
	result := 0
	if self.barOpen {
		result = self.add(float64(self.barClose))
	}
	self.barStart, self.barClose, self.barOpen = start, price, true
	return result
}

// NOTE: add takes a sample and returns +1 when the filtered line turns up, -1 when it turns down
// NOTE: and 0 otherwise. The line goes to the chart.
func (self *minimax) add(sample float64) int {
	result := self.advance(sample)
	if self.filter.Ready() {
		self.traced.Add(self.stamp, self.line)
	}
	return result
}

func (self *minimax) advance(sample float64) int {
	held, elapsed := self.held, 1.0
	if self.held = sample; self.clock {
		if self.origin == 0 {
			self.origin = self.stamp
		}
		moment := float64(self.stamp-self.origin) / 1000
		elapsed, self.before, self.moments[self.next] = moment-self.before, moment, moment
	}
	self.closes[self.next], self.stamps[self.next] = sample, self.stamp
	if self.next++; self.next == len(self.closes) {
		self.next = 0
	}
	if self.filled = min(self.filled+1, len(self.closes)); self.filled < len(self.closes) {
		return 0
	}
	previous := self.slope
	if self.filter.Ready() {
		self.glide()
		line := self.step(sample, held, elapsed)
		self.slope, self.line = direction(line-self.line, self.slope), line
	}
	if self.scalogram.Ready() {
		self.scalogram.Add(sample, elapsed)
	}
	if self.elapsed++; !self.filter.Ready() || self.elapsed >= self.refit {
		self.elapsed = 0
		self.fit()
	}
	if self.filter.Ready() && previous != 0 && self.slope != previous {
		return self.slope
	}
	return 0
}

// NOTE: step moves the line to the new sample. By the clock the price stood at the sample before
// NOTE: for the whole time since it, so the filter runs over that time with that price. By the
// NOTE: number a sample is one even step.
func (self *minimax) step(sample, held, elapsed float64) float64 {
	if self.clock {
		return self.filter.Advance(held, elapsed)
	}
	return self.filter.Step(sample)
}

// NOTE: glide moves the period of the filter a step towards the wanted one. The filter keeps its
// NOTE: state, so the line bends to the new period, it does not jump.
func (self *minimax) glide() {
	if period := self.filter.Period(); period == self.target || !(self.target > 2) {
		return
	} else if self.pace > 0 {
		self.filter.Tune(period * min(max(self.target/period, 1/(1+self.pace)), 1+self.pace))
	} else {
		self.filter.Tune(self.target)
	}
}

// NOTE: fit looks at the spectrum again and shows it on the chart with the period the filter has
// NOTE: now, 0 while there is none, and the time the window of the spectrum covers. The restored
// NOTE: price is the window without the waves shorter than that period.
func (self *minimax) fit() {
	shown := self.choose()
	picked, span := 0.0, self.stamp-self.stamps[self.next]
	if shown.Span > 0 && self.filter.Ready() {
		picked = self.filter.Period() * float64(shown.Length) / shown.Span
	}
	if self.clock && shown.Span > 0 {
		span = int64(shown.Span * 1000)
	}
	self.picture.Set(self.stamp, shown.Level, float64(shown.Top), float64(shown.Length), picked,
		span)
	if self.restore && self.filter.Ready() && self.spectrum.Span > 0 &&
		self.spectrum.Restore(self.spectrum.Span/self.filter.Period(), self.restored) {
		self.curve.Draw(self.stamp, self.stamp-self.stamps[self.next], self.restored)
	}
}

// NOTE: choose finds the period the filter is wanted at: the first dip of the averaged spectrum,
// NOTE: or the period given by hand. A dip that moved less than the dead band keeps the period.
// NOTE: The first filter runs over the whole window so that its line starts settled, later the
// NOTE: same filter glides to the new period. The result is the spectrum that was looked at.
func (self *minimax) choose() *Spectrum {
	count := copy(self.window, self.closes[self.next:])
	copy(self.window[count:], self.closes[:self.next])
	if self.clock {
		copy(self.times[copy(self.times, self.moments[self.next:]):], self.moments[:self.next])
	}
	shown, computed := &self.spectrum, false
	if self.method == MethodFourier || self.restore {
		computed = self.spectrum.Compute(self.times, self.window, self.harmonics)
	}
	if self.method == MethodWavelets {
		if shown = &self.running; !self.scalogram.Ready() {
			self.warm()
		}
		computed = self.scalogram.Fill(shown, len(self.window)-1)
	}
	period, point, found := 0.0, -1, false
	if computed {
		shown.Average(self.share)
		period, point, found = shown.FirstDip(self.depth)
	}
	if self.manual > 0 {
		period, found = self.manual, true
	}
	if !found || !(period > 2) {
		if !self.silent && !self.filter.Ready() {
			self.silent = true
			self.journal.Record(robot.LevelWarning, "the spectrum has no dip: no filter, no trades")
		}
		return shown
	}
	if self.silent = false; self.target > 0 &&
		math.Abs(period-self.target) <= self.target*self.change {
		return shown
	}
	if self.target = period; !self.filter.Ready() {
		if !self.filter.Design(self.family, self.order, period) {
			return shown
		}
		self.start()
	}
	if self.manual > 0 {
		self.journal.Record(robot.LevelInfo, fmt.Sprintf("%v filter of order %v at the period of "+
			"%.1f %v, given by hand", FamilyName(self.family), self.order, period, self.measure()))
	} else {
		self.journal.Record(robot.LevelInfo, fmt.Sprintf("first dip at %.1f waves per window: "+
			"%v filter of order %v goes to the period of %.1f %v", shown.Frequency(point),
			FamilyName(self.family), self.order, period, self.measure()))
	}
	return shown
}

// NOTE: warm starts the wavelets from the window: their longest wave is as long as the window is
// NOTE: now, and they take its samples one by one as if they had been there.
func (self *minimax) warm() {
	span := float64(len(self.window) - 1)
	if self.clock {
		span = self.times[len(self.times)-1] - self.times[0]
	}
	if !self.scalogram.Design(span, self.harmonics, self.cycles) {
		return
	}
	for index, value := range self.window {
		if elapsed := 1.0; index > 0 && self.clock {
			self.scalogram.Add(value, self.times[index]-self.times[index-1])
		} else {
			self.scalogram.Add(value, elapsed)
		}
	}
}

// NOTE: start runs the new filter over the window: the line begins where a filter that has
// NOTE: always been there would be.
func (self *minimax) start() {
	self.filter.Reset(self.window[0])
	previous, line := self.window[0], self.window[0]
	for index, value := range self.window {
		if previous = line; !self.clock {
			line = self.filter.Step(value)
		} else if index > 0 {
			line = self.filter.Advance(self.window[index-1], self.times[index]-self.times[index-1])
		}
	}
	self.slope, self.line = direction(line-previous, self.slope), line
}

func direction(change float64, fallback int) int {
	if change > 0 {
		return 1
	} else if change < 0 {
		return -1
	}
	return fallback
}

func (self *minimax) position() (holding, bool) {
	for index := range self.PositionsTotal() {
		ticket := self.PositionGetTicket(index)
		if ticket == 0 || self.PositionGetString(types.PositionSymbol) != self.symbol ||
			types.Ulong(self.PositionGetInteger(types.PositionMagic)) != self.magic {
			continue
		}
		return holding{ticket: ticket, volume: self.PositionGetDouble(types.PositionVolume),
			buy: types.EnumPositionType(self.PositionGetInteger(types.PositionType)) ==
				types.PositionTypeBuy}, true
	}
	return holding{}, false
}

func (self *minimax) open(buy bool) bool {
	price, base, side, direction := self.tick.Ask, self.tick.Bid, "buy", types.Double(1)
	kind := types.OrderTypeBuy
	if !buy {
		price, base, side, direction, kind = self.tick.Bid, self.tick.Ask, "sell", -1,
			types.OrderTypeSell
	}
	self.request = types.MqlTradeRequest{Action: types.TradeActionDeal, Magic: self.magic,
		Symbol: self.symbol, Volume: self.volume, Type: kind, TypeFilling: self.filling,
		Comment: CommentPrefix + " " + side}
	if self.stop > 0 {
		self.request.Sl = self.normalize(base - direction*max(self.stop, self.level)*self.point)
	}
	if !self.send() {
		return false
	}
	self.journal.Record(robot.LevelInfo, fmt.Sprintf("%v %.2f %v at %v, sl %v, filter period "+
		"%.1f %v, order #%v", side, float64(self.result.Volume), self.symbol,
		self.format(self.pick(self.result.Price, price)), self.format(self.request.Sl),
		self.filter.Period(), self.measure(), self.result.Order))
	return true
}

func (self *minimax) close(current *holding) bool {
	kind, price := types.OrderTypeSell, self.tick.Bid
	if !current.buy {
		kind, price = types.OrderTypeBuy, self.tick.Ask
	}
	self.request = types.MqlTradeRequest{Action: types.TradeActionDeal, Magic: self.magic,
		Symbol: self.symbol, Volume: current.volume, Type: kind, TypeFilling: self.filling,
		Position: current.ticket, Comment: CommentPrefix + " turn"}
	if !self.send() {
		return false
	}
	self.journal.Record(robot.LevelInfo, fmt.Sprintf("position #%v closed at %v by the turn of "+
		"the filtered price", current.ticket, self.format(self.pick(self.result.Price, price))))
	return true
}

func (self *minimax) send() bool {
	self.result = types.MqlTradeResult{}
	if self.OrderSend(&self.request, &self.result) &&
		(self.result.Retcode == types.Uint(types.TradeRetcodeDone) ||
			self.result.Retcode == types.Uint(types.TradeRetcodeDonePartial) ||
			self.result.Retcode == types.Uint(types.TradeRetcodePlaced)) {
		return true
	}
	self.journal.Record(robot.LevelError, fmt.Sprintf("order rejected: %v (retcode %v, error %v)",
		self.result.Comment, self.result.Retcode, self.GetLastError()))
	return false
}

func (self *minimax) normalize(price types.Double) types.Double {
	return types.Double(math.Round(float64(price)*self.scale) / self.scale)
}

func (self *minimax) pick(price, fallback types.Double) types.Double {
	if price > 0 {
		return price
	}
	return fallback
}

func (self *minimax) format(price types.Double) string {
	return fmt.Sprintf("%.*f", self.digits, float64(price))
}
