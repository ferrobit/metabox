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
// NOTE: samples it computes the spectrum of the last samples, blends it into the average of the
// NOTE: recent spectra and finds the first dip of the average from the long waves. The period of
// NOTE: the low-pass filter of the chosen family and order glides to that dip (or stays at the
// NOTE: period given by hand): the filter is one, its line has no jumps. The robot buys when the
// NOTE: line turns up, sells when it turns down. One position, stop loss.
type minimax struct {
	expert.NilHandler
	symbol    string
	timeframe int64
	magic     types.Ulong
	journal   robot.Journal
	traced    robot.Line
	picture   robot.Spectrum
	stamp     int64
	family    Family
	order     int
	harmonics int
	refit     int
	every     int
	count     int
	manual    float64
	target    float64
	share     float64
	stamps    []int64
	lots      types.Double
	stop      types.Double
	closes    []float64
	window    []float64
	next      int
	filled    int
	spectrum  Spectrum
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
	tick      types.MqlTick
	request   types.MqlTradeRequest
	result    types.MqlTradeResult
}

const (
	ID            = "minimax"
	MinWindow     = 32
	MaxWindow     = 1 << 16
	MaxTicks      = 1 << 20
	CommentPrefix = "minimax"
)

// NOTE: The spectrum is averaged over about SpectrumMemory windows. A dip of DipDepth dB counts.
// NOTE: The wanted period follows a dip that moved by more than PeriodChange of it, the period of
// NOTE: the filter goes to the wanted one by PeriodGlide of itself per sample at most.
const (
	SpectrumMemory = 2.0
	DipDepth       = 0.0
	PeriodChange   = 0.2
	PeriodGlide    = 0.02
)

var Program = robot.Program{ID: ID, Name: "Minimax", Version: "1.2.0", Style: "Cycles",
	Description: "Finds the first dip of the Fourier spectrum of the last samples of the price " +
		"(the spectrum of the chart indicator FT, averaged over the recent windows), moves a " +
		"low-pass filter to that period and trades the turns of the filtered price: buys when " +
		"it turns up, sells when it turns down. The period may be given by hand instead. A " +
		"sample is every N-th tick, or the close of a bar of the timeframe when N is 0. The " +
		"filter runs forward only, so the line lags by about a fifth of the period. Filter: " +
		"0 Bessel, 1 Butterworth, 2 Chebyshev.",
	Inputs: []robot.Input{{Key: "window", Title: "Spectrum window, samples", Value: 512},
		{Key: "ticks", Title: "Ticks per sample (0: bars)", Value: 1},
		{Key: "harmonics", Title: "Waves", Value: 64},
		{Key: "family", Title: "Filter", Value: 0},
		{Key: "order", Title: "Filter order", Value: 2},
		{Key: "refit", Title: "Refit every N samples", Value: 16},
		{Key: "period", Title: "Filter period, samples (0: first dip)", Value: 0},
		{Key: "lots", Title: "Volume, lots", Value: 1},
		{Key: "stop", Title: "Stop loss, points", Value: 300}}}

var (
	_ mt5.Handler   = &minimax{}
	_ expert.Binder = &minimax{}
)

func New(settings robot.Settings) (mt5.Handler, error) {
	inputs := settings.Inputs
	window, harmonics := int(inputs["window"]), int(inputs["harmonics"])
	family, order, refit := Family(inputs["family"]), int(inputs["order"]), int(inputs["refit"])
	every, manual := int(inputs["ticks"]), inputs["period"]
	if window < MinWindow || window > MaxWindow {
		return nil, fmt.Errorf("invalid window (%v)", inputs["window"])
	} else if every < 0 || every > MaxTicks || float64(every) != inputs["ticks"] {
		return nil, fmt.Errorf("invalid number of ticks per sample (%v)", inputs["ticks"])
	} else if harmonics < 2 || harmonics > window/2 {
		return nil, fmt.Errorf("invalid number of waves (%v)", inputs["harmonics"])
	} else if family < FamilyBessel || family > FamilyChebyshev || float64(family) != inputs["family"] {
		return nil, fmt.Errorf("invalid filter (%v)", inputs["family"])
	} else if order < 1 || order > MaxOrder {
		return nil, fmt.Errorf("invalid filter order (%v)", inputs["order"])
	} else if refit < 1 {
		return nil, fmt.Errorf("invalid refit (%v)", inputs["refit"])
	} else if manual != 0 && !(manual > 2 && manual <= MaxWindow) {
		return nil, fmt.Errorf("invalid filter period (%v)", inputs["period"])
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
	return &minimax{symbol: settings.Symbol, timeframe: max(settings.Timeframe, 1),
		magic: settings.Magic, journal: journal, family: family, order: order,
		traced: chart.Line(robot.Plot{Key: "line", Title: "Filtered price",
			Format: robot.FormatPrice}),
		picture: chart.Spectrum(robot.Plot{Key: "spectrum", Title: "Amplitude",
			Pane: "Fourier spectrum", Unit: unit(every)}),
		harmonics: harmonics, refit: refit, every: every, manual: manual,
		share: min(1, float64(refit)/(float64(window)*SpectrumMemory)),
		lots:  types.Double(inputs["lots"]), stop: types.Double(inputs["stop"]),
		closes: make([]float64, window), stamps: make([]int64, window),
		window: make([]float64, window), spectrum: MakeSpectrum(window)}, nil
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
		"%v waves, filter %v order %v, volume %.2f", self.symbol, len(self.closes), self.sampling(),
		self.harmonics, FamilyName(self.family), self.order, float64(self.volume)))
	return types.Int(types.InitSucceeded)
}

func (self *minimax) OnDeinit(reason types.Int) {
	self.ready = false
	self.journal.Record(robot.LevelInfo, fmt.Sprintf("stopped (reason %v)", reason))
}

func (self *minimax) OnTick() {
	if !self.ready || !self.SymbolInfoTick(self.symbol, &self.tick) {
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

func unit(every int) string {
	if every == 0 {
		return "bars"
	} else if every == 1 {
		return "ticks"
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
		line := self.filter.Step(sample)
		self.slope, self.line = direction(line-self.line, self.slope), line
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

// NOTE: glide moves the period of the filter a step towards the wanted one. The filter keeps its
// NOTE: state, so the line bends to the new period, it does not jump.
func (self *minimax) glide() {
	if period := self.filter.Period(); period != self.target && self.target > 2 {
		self.filter.Tune(period * min(max(self.target/period, 1/(1+PeriodGlide)), 1+PeriodGlide))
	}
}

// NOTE: fit looks at the spectrum again and shows it on the chart with the period the filter has
// NOTE: now, 0 while there is none, and the time the window of the spectrum covers.
func (self *minimax) fit() {
	self.choose()
	picked := 0.0
	if self.filter.Ready() {
		picked = self.filter.Period()
	}
	self.picture.Set(self.stamp, self.spectrum.Level, float64(self.spectrum.Top),
		float64(self.spectrum.Length), picked, self.stamp-self.stamps[self.next])
}

// NOTE: choose finds the period the filter is wanted at: the first dip of the averaged spectrum,
// NOTE: or the period given by hand. A dip that moved less than PeriodChange keeps the period.
// NOTE: The first filter runs over the whole window so that its line starts settled, later the
// NOTE: same filter glides to the new period.
func (self *minimax) choose() {
	count := copy(self.window, self.closes[self.next:])
	copy(self.window[count:], self.closes[:self.next])
	period, point, found := 0.0, -1, false
	if self.spectrum.Compute(self.window, self.harmonics) {
		self.spectrum.Average(self.share)
		period, point, found = self.spectrum.FirstDip(DipDepth)
	}
	if self.manual > 0 {
		period, found = self.manual, true
	}
	if !found || !(period > 2) {
		if !self.silent && !self.filter.Ready() {
			self.silent = true
			self.journal.Record(robot.LevelWarning, "the spectrum has no dip: no filter, no trades")
		}
		return
	}
	if self.silent = false; self.target > 0 &&
		math.Abs(period-self.target) <= self.target*PeriodChange {
		return
	}
	if self.target = period; !self.filter.Ready() {
		if !self.filter.Design(self.family, self.order, period) {
			return
		}
		self.start()
	}
	if self.manual > 0 {
		self.journal.Record(robot.LevelInfo, fmt.Sprintf("%v filter of order %v at the period of "+
			"%.1f samples, given by hand", FamilyName(self.family), self.order, period))
	} else {
		self.journal.Record(robot.LevelInfo, fmt.Sprintf("first dip at %.1f waves per window: "+
			"%v filter of order %v goes to the period of %.1f samples",
			self.spectrum.Frequency(point), FamilyName(self.family), self.order, period))
	}
}

// NOTE: start runs the new filter over the window: the line begins where a filter that has
// NOTE: always been there would be.
func (self *minimax) start() {
	self.filter.Reset(self.window[0])
	previous, line := self.window[0], self.window[0]
	for _, value := range self.window {
		previous, line = line, self.filter.Step(value)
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
		"%.1f samples, order #%v", side, float64(self.result.Volume), self.symbol,
		self.format(self.pick(self.result.Price, price)), self.format(self.request.Sl),
		self.filter.Period(), self.result.Order))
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
