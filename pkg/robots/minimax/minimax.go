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
	open   types.Double
	stop   types.Double
	buy    bool
}

// NOTE: Minimax trades the turns of the price filtered at the first dip of its Fourier spectrum.
// NOTE: A sample of the price is every N-th tick, or the close of a bar when N is 0. Every few
// NOTE: samples it looks at the spectrum of its window (the Fourier spectrum of the window,
// NOTE: or the running wavelets of the Scalogram), blends it into the average of the recent
// NOTE: spectra and finds the first dip of the average from the long waves. The period of the
// NOTE: low-pass filter of the chosen family and order glides to that dip (or stays at the period
// NOTE: given by hand): the filter is one, its line has no jumps. The robot buys when the line
// NOTE: turns up, sells when it turns down. One position, stop loss.
// NOTE: Ticks do not come evenly. With the clock on, a sample of ticks stands at its real time:
// NOTE: the spectrum, the filter and every period are in seconds, a pause is a pause. With the
// NOTE: clock off (and for bars, which are even) a sample is a step of 1 and periods are samples.
// NOTE: The window of the spectrum is a span of time: the samples of the last `window` seconds,
// NOTE: `samples` of them at most. The oldest sample stays in it until the next one is as old
// NOTE: as the window is long, so the window knows the price that stood at its far edge. With
// NOTE: the window of 0 it is the last `samples` samples, whatever time they cover.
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
	top       robot.Line
	bottom    robot.Line
	picture   robot.Spectrum
	curve     robot.Curve
	samples   robot.Curve
	zone      robot.Area
	status    robot.Status
	waits     string
	turned    bool
	stamp     int64
	origin    int64
	family    Family
	plain     bool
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
	memory    float64
	least     float64
	span      int64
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
	shown     []float64
	next      int
	length    int
	short     bool
	begun     bool
	looked    bool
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
	band      float64
	above     float64
	below     float64
	gated     bool
	entered   bool
	rebuild   bool
	entry     int
	side      int
	rise      float64
	fall      float64
	stops     int
	guard     float64
	profit    float64
	takes     int
	again     int
	back      float64
	ticket    types.Ulong
	goal      types.Double
	armed     bool
	past      []types.MqlTick
	tick      types.MqlTick
	request   types.MqlTradeRequest
	result    types.MqlTradeResult
}

const (
	ID            = "minimax"
	MinWindow     = 32
	MaxWindow     = 1 << 16
	MaxSpan       = 366 * 86400
	CellsPerWave  = 8
	MaxTicks      = 1 << 20
	MaxPeriod     = 1e7
	MaxMemory     = 1000
	MaxDepth      = 60
	MaxBand       = 100
	TrailShare    = 10
	MaxHistory    = 1 << 20
	Attempts      = 3
	CurvePoints   = 160
	WindowPoints  = 512
	CommentPrefix = "minimax"
)

// NOTE: What the robot waits for before its first trade, told to the terminal (see waiting).
const (
	WaitWindow = "its window to fill"
	WaitDip    = "a dip in the spectrum"
	WaitTurn   = "a turn of the filtered price"
	WaitPrice  = "a turn of the price"
	WaitBand   = "the price to leave the noise band"
)

const (
	GroupWindow     = "Window"
	GroupSpectrum   = "Spectrum"
	GroupSmoothing  = "Smoothing"
	GroupTrading    = "Trading"
	GroupProtection = "Protection"
)

const (
	MethodFourier = iota
	MethodWavelets
)

// NOTE: What the robot does when the price leaves the band of the noise: goes with the price or
// NOTE: against it.
const (
	EntryBreakout = iota
	EntryReturn
)

// NOTE: What the stop loss of a position does: there is none, it stays where it was put, or it
// NOTE: follows the price.
const (
	StopNone = iota
	StopFixed
	StopTrailing
)

// NOTE: What the robot does at the target of the profit: there is no target, the position is
// NOTE: closed there, or the stop begins to follow the price at the distance of the pullback.
const (
	TakeNone = iota
	TakeFixed
	TakeTrailing
)

// NOTE: When the robot trades again after its position was closed by a stop: after the price has
// NOTE: come back inside the band, only on the other side of the band, or at once.
const (
	AgainInside = iota
	AgainOpposite
	AgainNow
)

// NOTE: Nothing of the method is a constant: every number of it is an input, to be tuned by hand.
// NOTE: The spectrum is averaged over about `memory` windows. A dip of `depth` dB counts. The
// NOTE: wanted period follows a dip that moved by more than `change` percent of it, the period of
// NOTE: the filter goes to the wanted one by `glide` percent of itself per sample at most.
var Program = robot.Program{ID: ID, Name: "Minimax", Version: "2.3.0", Style: "Cycles",
	Description: "Filters the price at the first dip of its spectrum (Fourier or wavelets). " +
		"Trades when the price leaves the band of the noise around the filtered line; without " +
		"the band, at the turns of the line.",
	Inputs: []robot.Input{
		{Key: "window", Title: "Length, seconds (0: by samples)", Value: 600, Group: GroupWindow},
		{Key: "samples", Title: "Samples, at most", Value: 4096, Group: GroupWindow},
		{Key: "least", Title: "Filled before trading, %", Value: 100, Group: GroupWindow},
		{Key: "ticks", Title: "Ticks per sample (0: bars)", Value: 1, Group: GroupWindow},
		{Key: "clock", Title: "Time of a tick (0: its number, 1: the clock)", Value: 1,
			Group: GroupWindow},
		{Key: "history", Title: "Ticks of the history at the start, at most (0: none)",
			Value: 100000, Group: GroupWindow},
		{Key: "method", Title: "Transform (0: Fourier of the window, 1: running wavelets)",
			Value: 0, Group: GroupSpectrum},
		{Key: "harmonics", Title: "Waves", Value: 64, Group: GroupSpectrum},
		{Key: "cycles", Title: "Wavelet length, periods", Value: 4, Group: GroupSpectrum},
		{Key: "memory", Title: "Averaging, windows (0: none)", Value: 2, Group: GroupSpectrum},
		{Key: "refit", Title: "Look again every N samples", Value: 16, Group: GroupSpectrum},
		{Key: "family", Title: "Filter (0: Bessel, 1: Butterworth, 2: Chebyshev, 3: none)",
			Value: 0, Group: GroupSmoothing},
		{Key: "order", Title: "Filter order", Value: 2, Group: GroupSmoothing},
		{Key: "period", Title: "Filter period, s or samples (0: first dip)", Value: 0,
			Group: GroupSmoothing},
		{Key: "depth", Title: "Dip depth, dB", Value: 0, Group: GroupSmoothing},
		{Key: "change", Title: "Period dead band, %", Value: 20, Group: GroupSmoothing},
		{Key: "glide", Title: "Period glide, % per sample (0: at once)", Value: 2,
			Group: GroupSmoothing},
		{Key: "restore", Title: "Restored price on the chart (0: off, 1: on)", Value: 1,
			Group: GroupSmoothing},
		{Key: "band", Title: "Noise band, multiplier (0: off)", Value: 1.2, Group: GroupTrading},
		{Key: "entry", Title: "Beyond the band (0: follow the breakout, 1: trade the return)",
			Value: 0, Group: GroupTrading},
		{Key: "lots", Title: "Volume, lots", Value: 1, Group: GroupTrading},
		{Key: "stops", Title: "Stop loss (0: none, 1: fixed, 2: trailing)", Value: StopTrailing,
			Group: GroupProtection},
		{Key: "guard", Title: "Stop, noise multiplier", Value: 0.5, Group: GroupProtection},
		{Key: "stop", Title: "Stop, points", Value: 300, Group: GroupProtection},
		{Key: "takes", Title: "Take profit (0: none, 1: fixed, 2: trailing)", Value: TakeTrailing,
			Group: GroupProtection},
		{Key: "take", Title: "Target, noise multiplier", Value: 2, Group: GroupProtection},
		{Key: "back", Title: "Pullback, noise multiplier", Value: 0.25, Group: GroupProtection},
		{Key: "again", Title: "After a stop (0: back inside the band, 1: the other side only, " +
			"2: at once)", Value: AgainInside, Group: GroupProtection}}}

var paneNames = []string{"Fourier spectrum", "Wavelet spectrum"}

var (
	_ mt5.Handler   = &minimax{}
	_ expert.Binder = &minimax{}
)

func New(settings robot.Settings) (mt5.Handler, error) {
	inputs := settings.Inputs
	window, harmonics := int(inputs["samples"]), int(inputs["harmonics"])
	family, order, refit := Family(inputs["family"]), int(inputs["order"]), int(inputs["refit"])
	every, manual, method := int(inputs["ticks"]), inputs["period"], int(inputs["method"])
	memory, span, timeframe := inputs["memory"], inputs["window"], max(settings.Timeframe, 1)
	if window < MinWindow || window > MaxWindow || float64(window) != inputs["samples"] {
		return nil, fmt.Errorf("invalid number of samples (%v)", inputs["samples"])
	} else if !(span >= 0 && span <= MaxSpan) {
		return nil, fmt.Errorf("invalid window (%v)", span)
	} else if every == 0 && span > 0 && span < float64(MinWindow*timeframe) {
		return nil, fmt.Errorf("window of %v s holds less than %v bars of %v s", span, MinWindow,
			timeframe)
	} else if !(inputs["least"] >= 1 && inputs["least"] <= 100) {
		return nil, fmt.Errorf("invalid share of the window (%v)", inputs["least"])
	} else if every < 0 || every > MaxTicks || float64(every) != inputs["ticks"] {
		return nil, fmt.Errorf("invalid number of ticks per sample (%v)", inputs["ticks"])
	} else if harmonics < 2 || harmonics > window/2 {
		return nil, fmt.Errorf("invalid number of waves (%v)", inputs["harmonics"])
	} else if family < FamilyBessel || family > FamilyNone ||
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
	} else if !(inputs["band"] >= 0 && inputs["band"] <= MaxBand) {
		return nil, fmt.Errorf("invalid noise multiplier (%v)", inputs["band"])
	} else if inputs["entry"] != EntryBreakout && inputs["entry"] != EntryReturn {
		return nil, fmt.Errorf("invalid entry beyond the band (%v)", inputs["entry"])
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
	} else if inputs["stops"] != StopNone && inputs["stops"] != StopFixed &&
		inputs["stops"] != StopTrailing {
		return nil, fmt.Errorf("invalid kind of the stop loss (%v)", inputs["stops"])
	} else if !(inputs["guard"] >= 0 && inputs["guard"] <= MaxBand) {
		return nil, fmt.Errorf("invalid stop multiplier (%v)", inputs["guard"])
	} else if inputs["takes"] != TakeNone && inputs["takes"] != TakeFixed &&
		inputs["takes"] != TakeTrailing {
		return nil, fmt.Errorf("invalid kind of the take profit (%v)", inputs["takes"])
	} else if inputs["again"] != AgainInside && inputs["again"] != AgainOpposite &&
		inputs["again"] != AgainNow {
		return nil, fmt.Errorf("invalid entry after a stop (%v)", inputs["again"])
	} else if !(inputs["take"] >= 0 && inputs["take"] <= MaxBand) {
		return nil, fmt.Errorf("invalid target multiplier (%v)", inputs["take"])
	} else if !(inputs["back"] >= 0 && inputs["back"] <= MaxBand) {
		return nil, fmt.Errorf("invalid pullback multiplier (%v)", inputs["back"])
	}
	journal, chart := settings.Journal, settings.Chart
	if journal == nil {
		journal = robot.NilJournal{}
	}
	if chart == nil {
		chart = robot.NilChart{}
	}
	status := settings.Status
	if status == nil {
		status = robot.NilStatus{}
	}
	result := &minimax{symbol: settings.Symbol, timeframe: timeframe,
		magic: settings.Magic, journal: journal, family: family, order: order,
		plain: family == FamilyNone,
		traced: chart.Line(robot.Plot{Key: "line", Title: "Filtered price",
			Format: robot.FormatPrice}),
		picture: chart.Spectrum(robot.Plot{Key: "spectrum", Title: "Amplitude",
			Pane: paneNames[method], Unit: unit(every)}),
		curve: robot.NilCurve{}, top: robot.NilLine{}, bottom: robot.NilLine{},
		stops: int(inputs["stops"]), guard: inputs["guard"],
		samples: chart.Curve(robot.Plot{Key: "window", Title: "Price in the window",
			Pane: paneNames[method], Format: robot.FormatPrice}),
		zone:      chart.Area(robot.Plot{Key: "zone", Title: "Window"}),
		status:    status,
		shown:     make([]float64, min(window, WindowPoints)),
		harmonics: harmonics, refit: refit, every: every, manual: manual, method: method,
		clock:   inputs["clock"] == 1 && every > 0,
		restore: inputs["restore"] == 1 && family != FamilyNone,
		cycles:  inputs["cycles"], depth: inputs["depth"], change: inputs["change"] / 100,
		pace: inputs["glide"] / 100, memory: memory, history: int(inputs["history"]),
		span: int64(span * 1000), least: inputs["least"] / 100,
		lots: types.Double(inputs["lots"]), stop: types.Double(inputs["stop"]),
		closes: make([]float64, window), stamps: make([]int64, window),
		window:   make([]float64, window),
		spectrum: MakeSpectrum(min(window, CellsPerWave*harmonics+1))}
	if result.clock {
		result.moments, result.times = make([]float64, window), make([]float64, window)
	}
	if !result.plain {
		result.band, result.entry = inputs["band"], int(inputs["entry"])
	}
	if result.rebuild = result.restore || result.band > 0; result.rebuild {
		result.restored = make([]float64, CurvePoints)
	}
	if result.restore {
		result.curve = chart.Curve(robot.Plot{Key: "restored", Title: "Restored price",
			Format: robot.FormatPrice})
	}
	if result.band > 0 {
		result.takes, result.again = int(inputs["takes"]), int(inputs["again"])
		if result.back = inputs["back"]; result.takes != TakeNone {
			result.profit = inputs["take"]
		}
		result.top = chart.Line(robot.Plot{Key: "upper", Title: "Upper level",
			Format: robot.FormatPrice, Fill: "lower"})
		result.bottom = chart.Line(robot.Plot{Key: "lower", Title: "Lower level",
			Format: robot.FormatPrice})
	}
	if method == MethodWavelets {
		result.running = MakeSpectrum(min(window, CellsPerWave*harmonics+1))
		result.scalogram = MakeScalogram()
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
	self.journal.Record(robot.LevelInfo, fmt.Sprintf("started on %v: window %v (%v), "+
		"%v, %v waves, %v, periods in %v, volume %.2f", self.symbol,
		self.extent(), self.sampling(), paneNames[self.method], self.harmonics,
		self.smoothing(), self.measure(), float64(self.volume)))
	if self.attempts = 0; self.history > 0 && !self.prime() {
		self.attempts = Attempts
		self.journal.Record(robot.LevelWarning, fmt.Sprintf("the terminal gave no ticks of the "+
			"history (error %v): the window fills with the ticks to come", self.GetLastError()))
	}
	self.waits = self.waiting()
	self.status.Wait(self.waits)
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
	self.zone.Set(self.stamp, self.stamp-self.reach())
	current, found := self.position()
	if found {
		found = self.protect(&current)
	}
	if self.gated {
		self.trigger(&current, found)
	} else if signal != 0 && self.band == 0 {
		self.turned = true
		self.enter(&current, found, signal > 0, self.turn())
	}
	if self.waits != "" {
		self.tell()
	}
}

// NOTE: trigger is a Schmitt trigger over the band of the noise around the line: it switches up
// NOTE: when the price has risen over the upper level and down when it has fallen under the lower
// NOTE: one, and stays as it is in between. A switch is a trade: with the breakout up is a buy,
// NOTE: with the return up is a sell. The price held against a level is the one the trade is made
// NOTE: at: the ask for a buy, the bid for a sell. A robot whose position was closed by its stop
// NOTE: or at its target trades again as the input `again` tells: after the price has come back
// NOTE: inside the band (it is switched off there), only on the other side, or at once.
func (self *minimax) trigger(current *holding, found bool) {
	upper, lower := self.line+self.above, self.line-self.below
	rise, fall := self.tick.Ask, self.tick.Bid
	if self.entry == EntryReturn {
		rise, fall = fall, rise
	}
	if !found && self.again == AgainNow {
		self.side = 0
	}
	side := self.side
	if float64(rise) > upper {
		side = 1
	} else if float64(fall) < lower {
		side = -1
	} else if !found && self.again == AgainInside {
		side = 0
	}
	if side == self.side {
		return
	} else if self.side = side; side == 0 {
		return
	}
	self.entered = true
	reason := fmt.Sprintf("the price over the noise band (%v)", self.format(types.Double(upper)))
	if side < 0 {
		reason = fmt.Sprintf("the price under the noise band (%v)", self.format(types.Double(lower)))
	}
	self.enter(current, found, (side > 0) == (self.entry == EntryBreakout), reason)
}

// NOTE: enter turns the robot to a side: a position of the other side is closed, a new one is
// NOTE: opened unless the robot holds one of that side already.
func (self *minimax) enter(current *holding, found bool, buy bool, reason string) {
	if found && current.buy != buy {
		found = !self.close(current, reason)
	}
	if !found {
		self.open(buy)
	}
}

// NOTE: noise is the largest move of the window against a position of that side (the fall for a
// NOTE: buy) or with it, times a multiplier: the distance of a stop or of a target. 0 while the
// NOTE: robot has no band of the noise.
func (self *minimax) noise(buy bool, against bool, factor float64) types.Double {
	if buy == against {
		return types.Double(self.fall * factor)
	}
	return types.Double(self.rise * factor)
}

// NOTE: reserve is the distance of the stop loss of a position: the noise against it times the
// NOTE: multiplier, or the points of the input when the robot trades without the band. Never
// NOTE: closer than the terminal lets a stop stand, 0 without a stop.
func (self *minimax) reserve(buy bool) types.Double {
	if self.stops == StopNone {
		return 0
	} else if self.gated {
		return max(self.noise(buy, true, self.guard), self.level*self.point)
	} else if self.stop > 0 {
		return max(self.stop, self.level) * self.point
	}
	return 0
}

// NOTE: protect looks after the position on every tick. The trailing stop follows the price at
// NOTE: its distance and only towards the profit. The target of the profit is the noise with the
// NOTE: position, times its multiplier, from the open price: once the price has reached it the
// NOTE: stop follows the price at the distance of the pullback (a trailing take profit), a fixed
// NOTE: take profit closes the position at the target. It is false when the position is closed
// NOTE: here.
func (self *minimax) protect(current *holding) bool {
	price, direction := self.tick.Bid, types.Double(1)
	if !current.buy {
		price, direction = self.tick.Ask, -1
	}
	if current.ticket != self.ticket {
		self.ticket, self.armed, self.goal = current.ticket, false, 0
		if reach := self.noise(current.buy, false, self.profit); reach > 0 {
			self.goal = current.open + direction*reach
		}
	}
	if self.goal != 0 && !self.armed && (price-self.goal)*direction >= 0 {
		if self.armed = true; self.takes == TakeFixed || self.back == 0 {
			return !self.close(current, "the target of the profit")
		}
		self.journal.Record(robot.LevelInfo, fmt.Sprintf("position #%v reached its target %v: "+
			"the stop follows the price", current.ticket, self.format(self.goal)))
	}
	distance := types.Double(0)
	if self.armed {
		distance = max(self.noise(current.buy, true, self.back), self.level*self.point)
	} else if self.stops == StopTrailing {
		distance = self.reserve(current.buy)
	}
	wanted := self.normalize(price - direction*distance)
	if distance <= 0 || current.stop != 0 &&
		(wanted-current.stop)*direction < distance/TrailShare {
		return true
	}
	self.request = types.MqlTradeRequest{Action: types.TradeActionSltp, Magic: self.magic,
		Symbol: self.symbol, Position: current.ticket, Sl: wanted}
	self.send()
	return true
}

// NOTE: waiting names what the robot waits for before its first trade: its window, then a dip of
// NOTE: the spectrum to put the filter at, then the price beyond the band of the noise or, without
// NOTE: the band, the first turn of the line.
func (self *minimax) waiting() string {
	if !self.begun && !self.plain {
		return WaitWindow
	} else if !self.drawn() {
		return WaitDip
	} else if self.band > 0 && !self.entered {
		return WaitBand
	} else if self.band > 0 || self.turned {
		return ""
	} else if self.plain {
		return WaitPrice
	}
	return WaitTurn
}

// NOTE: tell lets the terminal know what the robot waits for, only when that has changed.
func (self *minimax) tell() {
	if waits := self.waiting(); waits != self.waits {
		self.waits = waits
		self.status.Wait(waits)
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
	if self.past = nil; self.span > 0 {
		self.journal.Record(robot.LevelInfo, fmt.Sprintf("%v ticks of the history taken: the "+
			"window covers %v of %v s, %v samples", copied, self.reach()/1000, self.span/1000,
			self.length))
	} else {
		self.journal.Record(robot.LevelInfo, fmt.Sprintf("%v ticks of the history taken: %v of "+
			"%v samples of the window are there", copied, self.length, len(self.closes)))
	}
	return true
}

// NOTE: retry asks for the history once more on a tick. The history ends with that very tick
// NOTE: then, so it is true when the tick has been taken already.
func (self *minimax) retry() bool {
	if self.attempts--; self.covered() || !self.prime() {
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

// NOTE: drawn tells whether the robot has the line it trades the turns of: the filtered price,
// NOTE: or the price itself when the smoothing is off.
func (self *minimax) drawn() bool {
	return self.plain || self.filter.Ready()
}

func (self *minimax) turn() string {
	if self.plain {
		return "the turn of the price"
	}
	return "the turn of the filtered price"
}

func (self *minimax) smoothing() string {
	if self.plain {
		return "no smoothing"
	}
	return fmt.Sprintf("filter %v order %v", FamilyName(self.family), self.order)
}

// NOTE: measure names the unit of the periods: seconds with the clock, samples without it.
func (self *minimax) measure() string {
	if self.clock {
		return "s"
	}
	return "samples"
}

// NOTE: extent names the window as it was asked for.
func (self *minimax) extent() string {
	if self.span > 0 {
		return fmt.Sprintf("%v s, %v samples at most", float64(self.span)/1000, len(self.closes))
	}
	return fmt.Sprintf("%v samples", len(self.closes))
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
	if self.drawn() {
		self.traced.Add(self.stamp, self.line)
	}
	if self.gated {
		self.top.Add(self.stamp, self.line+self.above)
		self.bottom.Add(self.stamp, self.line-self.below)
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
	if self.take(); !self.covered() {
		return 0
	}
	previous := self.slope
	if self.plain {
		if self.length > 1 {
			self.slope = direction(sample-self.line, self.slope)
		}
		self.line = sample
	} else if self.filter.Ready() {
		self.glide()
		line := self.step(sample, held, elapsed)
		self.slope, self.line = direction(line-self.line, self.slope), line
	}
	if self.scalogram.Ready() {
		self.scalogram.Add(sample, elapsed)
	}
	if self.elapsed++; (!self.looked || self.elapsed >= self.refit) && self.whole() {
		self.elapsed, self.looked = 0, true
		self.fit()
	}
	if self.drawn() && previous != 0 && self.slope != previous {
		return self.slope
	}
	return 0
}

// NOTE: take counts the new sample into the window and lets go of the samples that have left it.
// NOTE: The oldest one stays while the next one is not yet as old as the window is long: it is
// NOTE: the price that stood at the far edge of the window. A window that is full of samples
// NOTE: before its time is shorter than asked for: the journal tells it once.
func (self *minimax) take() {
	size := len(self.closes)
	self.length = min(self.length+1, size)
	for edge := self.stamp - self.span; self.span > 0 && self.length > 1 &&
		self.stamps[(self.next+size-self.length+1)%size] <= edge; {
		self.length--
	}
	if reach := self.reach(); self.length == size && reach < self.span && !self.short {
		self.short = true
		self.journal.Record(robot.LevelWarning, fmt.Sprintf("%v samples cover %v s of the window "+
			"of %v s: more samples or more ticks per sample make it whole", size, reach/1000,
			self.span/1000))
	}
}

// NOTE: whole tells whether the window holds enough to look at its spectrum: the wanted share of
// NOTE: its time, or all the samples it can.
func (self *minimax) whole() bool {
	return self.length == len(self.closes) || self.span > 0 && self.length >= SpectrumLeast &&
		float64(self.reach()) >= float64(self.span)*self.least
}

// NOTE: covered tells whether the robot works: it begins with the first whole window and goes on
// NOTE: from there. After a pause of the market the window is not whole for a few samples: the
// NOTE: filter keeps its period and runs on, the spectrum is looked at again when there is one.
func (self *minimax) covered() bool {
	self.begun = self.begun || self.plain || self.whole()
	return self.begun
}

// NOTE: reach is the time the window covers now, milliseconds: not more than it was asked for.
func (self *minimax) reach() int64 {
	size := len(self.closes)
	if self.length == 0 {
		return 0
	}
	result := self.stamp - self.stamps[(self.next+size-self.length)%size]
	if self.span > 0 {
		result = min(result, self.span)
	}
	return result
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
// NOTE: now, 0 while there is none, and the time the window of the spectrum covers. The prices
// NOTE: of the window go into the same pane: the chart shows what the spectrum was computed from.
// NOTE: The restored price is the window without the waves shorter than that period.
func (self *minimax) fit() {
	shown := self.choose()
	picked, span := 0.0, self.reach()
	if shown.Span > 0 && self.filter.Ready() {
		picked = self.filter.Period() * float64(shown.Length) / shown.Span
	}
	if self.clock && shown.Span > 0 {
		span = int64(shown.Span * 1000)
	}
	self.picture.Set(self.stamp, shown.Level, float64(shown.Top), float64(shown.Length), picked,
		span)
	self.samples.Draw(self.stamp, self.reach(), self.thin())
	if !self.rebuild || !self.filter.Ready() || !(self.spectrum.Span > 0) ||
		!self.spectrum.Restore(self.spectrum.Span/self.filter.Period(), self.restored) {
		return
	}
	if self.restore {
		self.curve.Draw(self.stamp, self.reach(), self.restored)
	}
	if self.band > 0 {
		self.gauge()
	}
}

// NOTE: gauge takes the noise of the window: what is left of its prices without the restored
// NOTE: price (the window without its short waves). The largest rise over the restored price and
// NOTE: the largest fall under it, times the multiplier, are the levels over and under the line
// NOTE: that the price has to pass before a position is opened.
func (self *minimax) gauge() {
	last, points := len(self.window)-1, len(self.restored)-1
	up, down, span := 0.0, 0.0, 0.0
	if self.clock {
		span = self.times[last] - self.times[0]
	}
	for index, value := range self.window {
		place := float64(index) / float64(max(last, 1)) * float64(points)
		if span > 0 {
			place = (self.times[index] - self.times[0]) / span * float64(points)
		}
		lower := min(int(place), points-1)
		smooth := self.restored[lower] +
			(self.restored[lower+1]-self.restored[lower])*(place-float64(lower))
		up, down = max(up, value-smooth), max(down, smooth-value)
	}
	self.rise, self.fall = up, down
	self.above, self.below, self.gated = up*self.band, down*self.band, true
}

// NOTE: thin lays the window the spectrum was computed from over the points of its picture: evenly
// NOTE: over its time by the clock (a price stands until the next sample), evenly over its samples
// NOTE: otherwise. The chart draws it in the pane of the spectrum.
func (self *minimax) thin() []float64 {
	last, place := len(self.window)-1, 0
	self.shown = self.shown[:min(len(self.window), cap(self.shown))]
	for index := range self.shown {
		share := float64(index) / float64(max(len(self.shown)-1, 1))
		if self.clock {
			moment := self.times[last] - (self.times[last]-self.times[0])*(1-share)
			for place < last && self.times[place+1] <= moment {
				place++
			}
		} else {
			place = int(math.Round(share * float64(last)))
		}
		self.shown[index] = self.window[place]
	}
	return self.shown
}

// NOTE: choose finds the period the filter is wanted at: the first dip of the averaged spectrum,
// NOTE: or the period given by hand. A dip that moved less than the dead band keeps the period.
// NOTE: The first filter runs over the whole window so that its line starts settled, later the
// NOTE: same filter glides to the new period. The result is the spectrum that was looked at.
func (self *minimax) choose() *Spectrum {
	size, share := len(self.closes), 1.0
	first := (self.next + size - self.length) % size
	self.window = self.window[:self.length]
	copy(self.window[copy(self.window, self.closes[first:]):], self.closes)
	if self.clock {
		self.times = self.times[:self.length]
		copy(self.times[copy(self.times, self.moments[first:]):], self.moments)
		if last := self.times[self.length-1]; self.span > 0 {
			self.times[0] = max(self.times[0], last-float64(self.span)/1000)
		}
	}
	if self.memory > 0 {
		share = min(1, float64(self.refit)/(float64(self.length)*self.memory))
	}
	shown, computed := &self.spectrum, false
	if self.method == MethodFourier || self.rebuild {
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
		shown.Average(share)
		period, point, found = shown.FirstDip(self.depth)
	}
	if self.plain {
		return shown
	} else if self.manual > 0 {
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

// NOTE: warm starts the wavelets from the window: their longest wave is as long as the window was
// NOTE: asked for (as long as it is now when it is counted in samples or cut by their number), and
// NOTE: they take its samples one by one as if they had been there.
func (self *minimax) warm() {
	span := float64(len(self.window) - 1)
	if self.clock {
		span = self.times[len(self.times)-1] - self.times[0]
	}
	if self.clock && !self.short {
		span = max(span, float64(self.span)/1000)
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
			open: self.PositionGetDouble(types.PositionPriceOpen),
			stop: self.PositionGetDouble(types.PositionSl),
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
	if distance := self.reserve(buy); distance > 0 {
		self.request.Sl = self.normalize(base - direction*distance)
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

func (self *minimax) close(current *holding, reason string) bool {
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
	self.journal.Record(robot.LevelInfo, fmt.Sprintf("position #%v closed at %v by %v",
		current.ticket, self.format(self.pick(self.result.Price, price)), reason))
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
