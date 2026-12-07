package desk

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"orion.io/tools/metabox/pkg/catalog"
	"orion.io/tools/metabox/pkg/expert"
	"orion.io/tools/metabox/pkg/market/bars"
	"orion.io/tools/metabox/pkg/market/providers/mt5"
	"orion.io/tools/metabox/pkg/market/providers/mt5/proxy"
	"orion.io/tools/metabox/pkg/market/providers/mt5/terminal"
	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
	"orion.io/tools/metabox/pkg/market/providers/mt5/virtual"
	"orion.io/tools/metabox/pkg/robots"
)

// NOTE: Emulator is one emulated terminal: a virtual trade server fed with test data.
// NOTE: Every robot runs as an expert behind its own bridge (terminal emulator, packets, proxy),
// NOTE: exactly as it would run against a real MetaTrader 5 terminal.
type Emulator struct {
	mutex       sync.Mutex
	running     sync.WaitGroup
	library     Library
	settings    Settings
	virtual     *virtual.Virtual
	feed        feed
	archive     archive
	hub         hub
	workers     []*worker
	journal     []JournalRecord
	note        uint64
	epoch       uint64
	deals       []DealRecord
	history     []AccountPoint
	sampleStep  int64
	sampleNext  int64
	events      []Event
	applied     int
	resume      uint64
	kept        []Robot
	state       State
	failure     string
	short       bool
	broke       string
	reached     int64
	stood       uint64
	ticks       uint64
	clock       int64
	stop        chan struct{}
	anchored    bool
	anchorReal  time.Time
	anchorModel int64
	request     types.MqlTradeRequest
	result      types.MqlTradeResult
}

type hub struct {
	mt5.HandlerStub
	owner *Emulator
}

type worker struct {
	owner    *Emulator
	config   Robot
	program  robots.Program
	title    string
	stream   int
	terminal *terminal.Terminal
	api      *proxy.Proxy
	robot    mt5.Handler
	state    State
	failure  string
	started  int64
	trades   int
	first    int64
	wins     int
	profit   float64
	peak     float64
	drawdown float64
	curve    []float64
	traces   []*trace
	pictures []*picture
	wait     string
}

const (
	JournalLimit   = 500
	DealLimit      = 500
	CurvePoints    = 160
	HistoryLimit   = 600
	HistoryStep    = 60000
	BatchTicks     = 512
	MaxWait        = time.Second
	MinWait        = time.Millisecond
	ServerName     = "metabox emulator"
	WorkerCapacity = 64 << 10
	WorkerRecords  = 256
	WorkerStrings  = 64
	WorkerBlock    = 16 << 10
	WorkerBlocks   = 4
)

var errRestoring = fmt.Errorf("%w: the terminal is restoring its state", ErrInvalid)

var (
	_ mt5.Handler    = &hub{}
	_ robots.Journal = &worker{}
	_ robots.Chart   = &worker{}
	_ robots.Status  = &worker{}
)

func NewEmulator(library Library, settings Settings) (*Emulator, error) {
	if library == nil {
		return nil, errors.New("desk.NewEmulator failed: unexpected <nil> library")
	}
	normalized, err := normalizeSettings(settings)
	if err != nil {
		return nil, fmt.Errorf("desk.NewEmulator failed: %w", err)
	}
	result := &Emulator{library: library, settings: normalized,
		epoch: uint64(time.Now().UnixMilli())}
	if err = result.build(); err != nil {
		return nil, fmt.Errorf("desk.NewEmulator failed: %w", err)
	}
	return result, nil
}

func workerConfig() proxy.Config {
	return proxy.Config{Capacity: WorkerCapacity, Records: WorkerRecords, Strings: WorkerStrings,
		Block: WorkerBlock, Blocks: WorkerBlocks}
}

func sideName(buy bool) string {
	if buy {
		return SideBuy
	}
	return SideSell
}

func entryName(entry types.EnumDealEntry) string {
	switch entry {
	case types.DealEntryIn:
		return "in"
	case types.DealEntryInout:
		return "inout"
	}
	return "out"
}

func orderName(kind types.EnumOrderType) (string, string) {
	switch kind {
	case types.OrderTypeBuy:
		return SideBuy, SideBuy
	case types.OrderTypeSell:
		return SideSell, SideSell
	case types.OrderTypeBuyLimit:
		return SideBuy, "buy limit"
	case types.OrderTypeSellLimit:
		return SideSell, "sell limit"
	case types.OrderTypeBuyStop:
		return SideBuy, "buy stop"
	case types.OrderTypeSellStop:
		return SideSell, "sell stop"
	case types.OrderTypeBuyStopLimit:
		return SideBuy, "buy stop limit"
	case types.OrderTypeSellStopLimit:
		return SideSell, "sell stop limit"
	}
	return SideBuy, "close by"
}

// NOTE: live is the wait of a demo terminal for a tick: its ticks are played by the clock of the
// NOTE: computer, so a terminal that was stopped for a while first plays what it missed at once.
func live(model int64) time.Duration {
	return min(time.Until(time.UnixMilli(model)), MaxWait)
}

func (self *Emulator) ID() string {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	return self.settings.ID
}

func (self *Emulator) Settings() Settings {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	return self.current()
}

// NOTE: Replay is what brings the terminal back after a restart of metabox: see Resume.
func (self *Emulator) Replay() Replay {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	return Replay{ID: self.settings.ID, Ticks: max(self.ticks, self.resume),
		Events: cloneEvents(self.events)}
}

// NOTE: Progress changes whenever the saved state of the terminal does.
func (self *Emulator) Progress() (uint64, int) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	return max(self.ticks, self.resume), len(self.events)
}

// NOTE: Resume brings a saved terminal back: it plays the test data again in the background, as
// NOTE: fast as possible, and repeats every saved event at its tick. The replay is exact, so the
// NOTE: account, the deals and the robots come out as they were. Until the saved tick is reached
// NOTE: the terminal is restoring and takes no trades and no changes of its robots.
func (self *Emulator) Resume(replay Replay) error {
	for index, event := range replay.Events {
		if event.Ticks > replay.Ticks || index > 0 && event.Ticks < replay.Events[index-1].Ticks {
			return fmt.Errorf("desk.Resume failed: %w: event %v is out of order", ErrInvalid, index)
		}
	}
	self.halt(false)
	self.mutex.Lock()
	defer self.mutex.Unlock()
	kept := self.current().Robots
	for _, target := range self.workers {
		self.stopWorker(target)
	}
	self.settings.Robots = nil
	if err := self.build(); err != nil {
		self.settings.Robots = kept
		return fmt.Errorf("desk.Resume failed: %w", err)
	}
	self.events, self.applied, self.resume = cloneEvents(replay.Events), 0, replay.Ticks
	self.kept, self.state, self.stop = kept, StateRestoring, make(chan struct{})
	self.repeat(0)
	self.running.Add(1)
	go self.run(self.stop)
	return nil
}

// NOTE: Start plays the test data in the background, Pause stops the clock and keeps the account.
func (self *Emulator) Start() {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if self.settings.Paused = false; self.state != StatePaused || self.stop != nil {
		return
	}
	self.broke, self.reached = "", 0
	self.state, self.anchored, self.stop = StateRunning, false, make(chan struct{})
	self.running.Add(1)
	go self.run(self.stop)
}

func (self *Emulator) Pause() {
	self.mutex.Lock()
	restoring := self.state == StateRestoring
	if restoring {
		self.settings.Paused = true
	}
	self.mutex.Unlock()
	if !restoring {
		self.halt(true)
	}
}

func (self *Emulator) Close() {
	self.halt(false)
	self.mutex.Lock()
	defer self.mutex.Unlock()
	for _, target := range self.workers {
		self.stopWorker(target)
	}
}

// NOTE: Restart drops the account and replays the test data from the beginning. A demo terminal
// NOTE: starts anew from now with a new market.
func (self *Emulator) Restart() error {
	self.halt(false)
	self.mutex.Lock()
	paused := self.settings.Paused
	for _, target := range self.workers {
		self.stopWorker(target)
	}
	if self.settings.Robots = self.current().Robots; self.settings.Kind == KindDemo {
		self.settings.Start = time.Now().UnixMilli()
		self.settings.Origin = max(self.settings.Start-DemoHistory, 0)
	}
	err := self.build()
	self.mutex.Unlock()
	if err != nil {
		return fmt.Errorf("desk.Restart failed: %w", err)
	} else if !paused {
		self.Start()
	}
	return nil
}

func (self *Emulator) SetSpeed(speed float64) error {
	if speed == 0 {
		speed = DefaultEmulator().Speed
	}
	if speed != SpeedMax && (speed < 0 || speed > MaxSpeed || speed != speed) {
		return fmt.Errorf("desk.SetSpeed failed: %w: invalid speed (%v)", ErrInvalid, speed)
	}
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.settings.Speed, self.anchored = speed, false
	return nil
}

func (self *Emulator) Rename(name string) error {
	if name = strings.TrimSpace(name); name == "" || len(name) > MaxNameLength {
		return fmt.Errorf("desk.Rename failed: %w: invalid terminal name '%v'", ErrInvalid, name)
	}
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.settings.Name = name
	return nil
}

// NOTE: SetBreaks sets the moments the replay stops at (breakpoints). The account and the place
// NOTE: of the replay stay as they are.
func (self *Emulator) SetBreaks(breaks []int64) error {
	normalized, err := normalizeBreaks(breaks)
	if err != nil {
		return fmt.Errorf("desk.SetBreaks failed: %w", err)
	}
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.settings.Breaks = normalized
	return nil
}

// NOTE: Advance plays up to count ticks at once, without waiting for the model clock and without
// NOTE: a stop at a breakpoint: it is the step of a paused replay.
func (self *Emulator) Advance(count int) (int, error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if self.state == StateRestoring {
		return 0, fmt.Errorf("desk.Advance failed: %w", errRestoring)
	}
	self.broke, self.reached = "", 0
	for index := range count {
		if played, err := self.step(); err != nil {
			self.fail(err)
			return index, fmt.Errorf("desk.Advance failed: %w", err)
		} else if !played {
			return index, nil
		} else if self.broke != "" {
			return index + 1, nil
		}
	}
	return count, nil
}

func (self *Emulator) AttachRobot(config Robot) error {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	config.Inputs = cloneInputs(config.Inputs)
	if self.state == StateRestoring {
		return fmt.Errorf("desk.AttachRobot failed: %w", errRestoring)
	} else if config.ID == "" || self.findWorker(config.ID) >= 0 {
		return fmt.Errorf("desk.AttachRobot failed: %w: invalid robot id '%v'", ErrInvalid, config.ID)
	} else if len(self.workers) >= MaxRobots {
		return fmt.Errorf("desk.AttachRobot failed: %w: too many robots", ErrInvalid)
	}
	target, err := self.makeWorker(config)
	if err != nil {
		return fmt.Errorf("desk.AttachRobot failed: %w: %w", ErrInvalid, err)
	}
	self.adopt(target)
	self.log(Event{Action: EventAttach, Robot: &target.config})
	return nil
}

func (self *Emulator) RemoveRobot(id string) error {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if self.state == StateRestoring {
		return fmt.Errorf("desk.RemoveRobot failed: %w", errRestoring)
	} else if err := self.removeRobot(id); err != nil {
		return fmt.Errorf("desk.RemoveRobot failed: %w", err)
	}
	self.log(Event{Action: EventRemove, ID: id})
	return nil
}

// NOTE: SetRobotInputs gives a robot other inputs: the robot is made again in its place, with
// NOTE: its magic number and so with its positions, and its lines start again. Inputs that are
// NOTE: not given take their default values.
func (self *Emulator) SetRobotInputs(id string, inputs map[string]float64) error {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if self.state == StateRestoring {
		return fmt.Errorf("desk.SetRobotInputs failed: %w", errRestoring)
	} else if err := self.setRobotInputs(id, inputs); err != nil {
		return fmt.Errorf("desk.SetRobotInputs failed: %w", err)
	}
	self.log(Event{Action: EventInputs, Robot: &self.workers[self.findWorker(id)].config})
	return nil
}

func (self *Emulator) SetRobotActive(id string, active bool) error {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if self.state == StateRestoring {
		return fmt.Errorf("desk.SetRobotActive failed: %w", errRestoring)
	} else if err := self.setRobotActive(id, active); err != nil {
		return fmt.Errorf("desk.SetRobotActive failed: %w", err)
	}
	action := EventStop
	if active {
		action = EventStart
	}
	self.log(Event{Action: action, ID: id})
	return nil
}

func (self *Emulator) Trade(request TradeRequest) (TradeResult, error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if self.state == StateRestoring {
		return TradeResult{}, fmt.Errorf("desk.Trade failed: %w", errRestoring)
	}
	saved := request
	result, err := self.trade(&request)
	if err != nil {
		return result, fmt.Errorf("desk.Trade failed: %w", err)
	}
	self.log(Event{Action: EventTrade, Trade: &saved})
	return result, nil
}

func (self *Emulator) Snapshot() Snapshot {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	target := self.virtual
	result := Snapshot{Settings: self.current(), State: self.state,
		Error: self.failure, Halt: self.broke, Break: self.reached, Time: self.now(), Ticks: self.ticks,
		Resume: self.resume,
		Deals:  append([]DealRecord{}, self.deals...), Journal: append([]JournalRecord{}, self.journal...),
		History:   append([]AccountPoint{}, self.history...),
		Symbols:   make([]SymbolRecord, 0, len(self.feed.streams)),
		Positions: make([]PositionRecord, 0, int(target.PositionsTotal())),
		Orders:    make([]OrderRecord, 0, int(target.OrdersTotal())),
		Instances: make([]RobotRecord, 0, len(self.workers))}
	result.Account = Account{Balance: float64(target.AccountInfoDouble(types.AccountBalance)),
		Equity:   float64(target.AccountInfoDouble(types.AccountEquity)),
		Profit:   float64(target.AccountInfoDouble(types.AccountProfit)),
		Margin:   float64(target.AccountInfoDouble(types.AccountMargin)),
		Free:     float64(target.AccountInfoDouble(types.AccountMarginFree)),
		Level:    float64(target.AccountInfoDouble(types.AccountMarginLevel)),
		Currency: self.settings.Currency, Leverage: self.settings.Leverage,
		Hedging: self.settings.Hedging}
	for index := range self.feed.streams {
		result.Symbols = append(result.Symbols, self.symbolRecord(&self.feed.streams[index]))
	}
	for index := range target.PositionsTotal() {
		if ticket := target.PositionGetTicket(index); ticket != 0 {
			result.Positions = append(result.Positions, self.positionRecord(ticket))
		}
	}
	for index := range target.OrdersTotal() {
		if ticket := target.OrderGetTicket(index); ticket != 0 {
			result.Orders = append(result.Orders, self.orderRecord(ticket))
		}
	}
	for _, source := range self.workers {
		result.Instances = append(result.Instances, RobotRecord{Robot: source.config,
			Name: source.program.Name, State: source.state, Error: source.failure,
			Started: source.started, First: source.first, Trades: source.trades, Wins: source.wins,
			Profit: source.profit, Drawdown: source.drawdown,
			Curve: append([]float64{}, source.curve...), Plots: source.plots()})
		result.Instances[len(result.Instances)-1].Inputs = cloneInputs(source.config.Inputs)
		if source.state == StateRunning {
			result.Instances[len(result.Instances)-1].Wait = source.wait
		}
	}
	return result
}

// NOTE: Plots gives the points of the lines of the robots that are not older than the moment
// NOTE: after (milliseconds). A reader that has another epoch gets every point.
func (self *Emulator) Plots(epoch uint64, after int64) Plots {
	return self.read(epoch, after, math.MaxInt64, true)
}

// NOTE: Spectra gives the spectra the robots had at the moment (milliseconds), without the lines.
func (self *Emulator) Spectra(moment int64) Plots {
	return self.read(0, 0, moment, false)
}

// NOTE: State gives what the outputs of the blocks of a scheme robot hold after its last tick.
// The robots run under the mutex, so the blocks are read between two ticks.
func (self *Emulator) State(id string) (robots.SchemeState, error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if index := self.findWorker(id); index < 0 {
		return robots.SchemeState{}, fmt.Errorf("robot '%v' %w", id, ErrNotFound)
	} else if state, ok := robots.State(self.workers[index].robot); !ok {
		return robots.SchemeState{}, fmt.Errorf("%w: robot '%v' has no blocks", ErrInvalid, id)
	} else {
		return state, nil
	}
}

func (self *Emulator) read(epoch uint64, after, moment int64, lines bool) Plots {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if epoch != self.epoch {
		after = math.MinInt64
	}
	result := Plots{Epoch: self.epoch, Time: self.now(),
		Robots: make([]RobotPlots, 0, len(self.workers))}
	for _, source := range self.workers {
		if len(source.traces)+len(source.pictures) == 0 {
			continue
		}
		record := RobotPlots{Robot: source.config.ID, Program: source.config.Program,
			Name: source.program.Name, Symbol: source.config.Symbol,
			Plots:   make([]PlotRecord, 0, len(source.traces)),
			Spectra: make([]SpectrumRecord, 0, len(source.pictures))}
		for _, line := range source.traces {
			if lines {
				record.Plots = append(record.Plots, line.read(after))
			}
		}
		for _, shown := range source.pictures {
			if spectrum, found := shown.at(moment); found || lines {
				record.Spectra = append(record.Spectra, spectrum)
			}
		}
		if !lines && len(record.Spectra) == 0 {
			continue
		}
		result.Robots = append(result.Robots, record)
	}
	return result
}

func (self *Emulator) build() error {
	if self.settings.Kind == KindDemo {
		self.library = makeGenerated(self.settings.Origin)
	}
	from, _ := parseFrom(self.settings.From)
	if from *= MillisecondsInUnit; self.settings.Start > 0 {
		from = self.settings.Start
	}
	mode := types.AccountMarginModeRetailNetting
	if self.settings.Hedging {
		mode = types.AccountMarginModeRetailHedging
	}
	target, err := virtual.New(virtual.Config{Name: self.settings.Name, Server: ServerName,
		Company: ServerName, Currency: self.settings.Currency,
		Balance:  types.Double(self.settings.Balance),
		Leverage: types.Long(self.settings.Leverage), MarginMode: mode})
	if err != nil {
		return fmt.Errorf("failed to create virtual trade server: %w", err)
	}
	streams, err := self.open(from)
	if err != nil {
		return err
	}
	specs := make([]virtual.Symbol, len(streams))
	for index := range streams {
		digits := streams[index].digits()
		streams[index].point = math.Pow10(-digits)
		specs[index] = makeSpec(streams[index].name, digits)
	}
	warnings := resolveCurrencies(specs, self.settings.Currency)
	for _, spec := range specs {
		if err = target.AddSymbol(spec); err != nil {
			return fmt.Errorf("failed to add symbol '%v': %w", spec.Name, err)
		}
	}
	self.virtual, self.feed, self.hub = target, feed{streams: streams}, hub{owner: self}
	self.archive.owner = self
	target.SetHistory(&self.archive)
	self.deals, self.ticks, self.state, self.failure = self.deals[:0], 0, StatePaused, ""
	if self.history = self.history[:0]; cap(self.history) < 2*HistoryLimit {
		self.history = make([]AccountPoint, 0, 2*HistoryLimit)
	}
	self.sampleStep, self.sampleNext = HistoryStep, 0
	self.workers, self.anchored, self.clock = self.workers[:0], false, 0
	self.short, self.broke, self.journal = false, "", self.journal[:0]
	self.reached, self.stood = 0, 0
	self.epoch++
	self.events, self.applied, self.resume, self.kept = nil, 0, 0, nil
	configs := self.settings.Robots
	self.settings.Robots = make([]Robot, 0, len(configs))
	if index, err := self.feed.peek(); err != nil {
		return err
	} else if index >= 0 {
		self.clock = self.feed.streams[index].time
	}
	target.SetHandler(&self.hub)
	if self.settings.Kind == KindDemo {
		self.record(self.settings.Name, robots.LevelInfo, fmt.Sprintf("demo terminal is ready: "+
			"%v symbols with generated ticks, balance %.2f %v", len(streams),
			self.settings.Balance, self.settings.Currency))
	} else {
		self.record(self.settings.Name, robots.LevelInfo, fmt.Sprintf("terminal emulator is "+
			"ready: %v symbols of %v providers, balance %.2f %v", len(streams),
			len(self.settings.Sources), self.settings.Balance, self.settings.Currency))
	}
	for _, warning := range warnings {
		self.record(self.settings.Name, robots.LevelWarning, warning)
	}
	for index := range streams {
		if streams[index].finished {
			self.record(self.settings.Name, robots.LevelWarning, fmt.Sprintf("%v: no test data "+
				"in '%v/%v'", streams[index].name, streams[index].provider, streams[index].source))
		}
	}
	for _, config := range configs {
		self.log(Event{Action: EventAttach, Robot: self.place(config)})
	}
	return nil
}

// NOTE: place puts a saved robot on the terminal. A robot that cannot be created (its program or
// NOTE: its symbol is gone) stays in the list with its error instead of vanishing.
func (self *Emulator) place(config Robot) *Robot {
	config.Inputs = cloneInputs(config.Inputs)
	created, err := self.makeWorker(config)
	if err != nil {
		created = &worker{owner: self, config: config, title: config.Program + " · " +
			config.Symbol, stream: -1, state: StateError, failure: err.Error()}
		self.workers = append(self.workers, created)
		self.settings.Robots = append(self.settings.Robots, created.config)
		self.report(created, robots.LevelError, err.Error())
	} else {
		self.adopt(created)
	}
	return &created.config
}

func (self *Emulator) adopt(target *worker) {
	self.workers = append(self.workers, target)
	self.settings.Robots = append(self.settings.Robots, target.config)
	self.report(target, robots.LevelInfo, fmt.Sprintf("robot attached to %v %v, magic %v",
		target.config.Symbol, target.config.Timeframe, target.config.Magic))
	if !target.config.Stopped {
		self.startWorker(target)
	}
}

func (self *Emulator) removeRobot(id string) error {
	index := self.findWorker(id)
	if index < 0 {
		return fmt.Errorf("robot '%v' %w", id, ErrNotFound)
	}
	target := self.workers[index]
	self.stopWorker(target)
	self.workers = slices.Delete(self.workers, index, index+1)
	self.settings.Robots = slices.Delete(self.settings.Robots, index, index+1)
	self.report(target, robots.LevelInfo, "robot removed")
	return nil
}

func (self *Emulator) setRobotInputs(id string, inputs map[string]float64) error {
	index := self.findWorker(id)
	if index < 0 {
		return fmt.Errorf("robot '%v' %w", id, ErrNotFound)
	}
	config := self.workers[index].config
	config.Inputs = cloneInputs(inputs)
	created, err := self.remake(index, config)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	self.report(created, robots.LevelInfo, "robot started again with other inputs")
	if !created.config.Stopped {
		self.startWorker(created)
	}
	return nil
}

// NOTE: A robot that could not be created (see place) is created again when it is started: its
// NOTE: program may be there now. If it is still not, the robot keeps its place with the new error.
func (self *Emulator) setRobotActive(id string, active bool) error {
	index := self.findWorker(id)
	if index < 0 {
		return fmt.Errorf("robot '%v' %w", id, ErrNotFound)
	}
	target := self.workers[index]
	if active && target.stream < 0 {
		if created, err := self.remake(index, target.config); err != nil {
			target.failure = err.Error()
			self.report(target, robots.LevelError, err.Error())
			return fmt.Errorf("%w: %w", ErrInvalid, err)
		} else {
			target = created
			self.report(target, robots.LevelInfo, "robot created again")
		}
	}
	target.config.Stopped, self.settings.Robots[index].Stopped = !active, !active
	if active && target.state != StateRunning {
		self.startWorker(target)
	} else if !active {
		self.stopWorker(target)
	}
	return nil
}

// NOTE: remake puts a new robot made of config in the place of the robot at index; the old one
// NOTE: stays when the new one cannot be made.
func (self *Emulator) remake(index int, config Robot) (*worker, error) {
	previous := self.workers[index]
	self.workers = slices.Delete(self.workers, index, index+1)
	created, err := self.makeWorker(config)
	if err != nil {
		self.workers = slices.Insert(self.workers, index, previous)
		return nil, err
	}
	self.stopWorker(previous)
	self.workers = slices.Insert(self.workers, index, created)
	self.settings.Robots[index] = created.config
	return created, nil
}

func (self *Emulator) trade(request *TradeRequest) (TradeResult, error) {
	if err := self.fillRequest(request); err != nil {
		return TradeResult{}, fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	self.result = types.MqlTradeResult{}
	sent := self.virtual.OrderSend(&self.request, &self.result)
	self.virtual.Dispatch()
	result := TradeResult{Retcode: uint32(self.result.Retcode), Comment: self.result.Comment,
		Order: uint64(self.result.Order), Deal: uint64(self.result.Deal),
		Price: float64(self.result.Price), Volume: float64(self.result.Volume)}
	if !sent {
		self.record(self.settings.Name, robots.LevelError, fmt.Sprintf("%v %v rejected: %v "+
			"(retcode %v)", request.Action, request.Symbol, result.Comment, result.Retcode))
		return result, fmt.Errorf("%w: %v (retcode %v)", ErrRejected, result.Comment,
			result.Retcode)
	}
	self.record(self.settings.Name, robots.LevelInfo, self.describe(request, &result))
	return result, nil
}

// NOTE: log keeps an event with the tick it happened after, a copy of everything it points to.
func (self *Emulator) log(event Event) {
	event.Ticks = self.ticks
	self.events = append(self.events, cloneEvents([]Event{event})...)
	self.applied = len(self.events)
}

func (self *Emulator) apply(event *Event) {
	var err error
	switch {
	case event.Action == EventAttach && event.Robot != nil:
		self.place(*event.Robot)
	case event.Action == EventRemove:
		err = self.removeRobot(event.ID)
	case event.Action == EventStart:
		err = self.setRobotActive(event.ID, true)
	case event.Action == EventStop:
		err = self.setRobotActive(event.ID, false)
	case event.Action == EventInputs && event.Robot != nil:
		err = self.setRobotInputs(event.Robot.ID, event.Robot.Inputs)
	case event.Action == EventTrade && event.Trade != nil:
		request := *event.Trade
		_, err = self.trade(&request)
	}
	if err != nil {
		self.record(self.settings.Name, robots.LevelWarning, fmt.Sprintf("saved action '%v' "+
			"was not repeated: %v", event.Action, err))
	}
}

// NOTE: repeat applies the saved events that happened before the tick after limit.
func (self *Emulator) repeat(limit uint64) {
	for self.applied < len(self.events) && self.events[self.applied].Ticks <= limit {
		self.applied++
		self.apply(&self.events[self.applied-1])
	}
}

// NOTE: current is the settings with the robots the terminal will have when it is restored.
func (self *Emulator) current() Settings {
	result := cloneSettings(self.settings)
	if self.state == StateRestoring {
		result.Robots = cloneSettings(Settings{Robots: self.kept}).Robots
	}
	return result
}

// NOTE: catchUp plays a batch of the saved replay: the events of a tick come before the next tick.
func (self *Emulator) catchUp() (time.Duration, bool) {
	for range BatchTicks {
		self.repeat(self.ticks)
		played := self.ticks < self.resume
		if played {
			var err error
			if played, err = self.step(); err != nil {
				self.resume, self.kept = 0, nil
				self.fail(err)
				return 0, false
			} else if self.ticks < self.resume {
				self.broke = ""
			}
		}
		if !played {
			self.repeat(math.MaxUint64)
			self.resume, self.kept, self.anchored = 0, nil, false
			if self.broke != "" {
				self.settings.Paused = true
			}
			if self.state = StateRunning; self.settings.Paused {
				self.state, self.stop = StatePaused, nil
			}
			return 0, !self.settings.Paused
		}
	}
	return 0, true
}

func (self *Emulator) open(from int64) ([]stream, error) {
	providers, err := self.library.Providers(catalog.KindTest)
	if err != nil {
		return nil, fmt.Errorf("failed to list test data providers: %w", err)
	}
	var result []stream
	for _, source := range self.settings.Sources {
		index := slices.IndexFunc(providers, func(provider catalog.Provider) bool {
			return provider.Name == source.Provider
		})
		if index < 0 {
			return nil, fmt.Errorf("%w: unknown test data provider '%v'", ErrInvalid,
				source.Provider)
		}
		symbols := source.Symbols
		if len(symbols) == 0 {
			symbols = providers[index].Symbols
		}
		for _, symbol := range symbols {
			symbol, ok := catalog.MatchSymbol(providers[index].Symbols, symbol)
			if !ok {
				return nil, fmt.Errorf("%w: provider '%v' has no symbol '%v'", ErrInvalid,
					source.Provider, symbol)
			}
			info, err := self.library.SymbolInfo(catalog.KindTest, source.Provider, symbol)
			if err != nil {
				return nil, fmt.Errorf("failed to read symbol '%v/%v': %w", source.Provider, symbol,
					err)
			}
			created, err := makeStream(self.library, source.Provider, symbol, info, from)
			if err != nil {
				return nil, err
			}
			for _, name := range terminalNames(symbol, source.Provider, info.Data, info.Timeframe) {
				if !slices.ContainsFunc(result, func(other stream) bool {
					return other.name == name
				}) {
					created.name = name
					break
				}
			}
			if created.name == "" {
				return nil, fmt.Errorf("%w: symbol '%v/%v' is listed twice", ErrInvalid,
					source.Provider, symbol)
			}
			result = append(result, created)
		}
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("%w: the chosen providers have no symbols", ErrInvalid)
	} else if len(result) > MaxSymbols {
		return nil, fmt.Errorf("%w: too many symbols (%v)", ErrInvalid, len(result))
	}
	return result, nil
}

func (self *Emulator) run(stop chan struct{}) {
	defer self.running.Done()
	timer := time.NewTimer(time.Hour)
	defer timer.Stop()
	for {
		select {
		case <-stop:
			return
		default:
		}
		self.mutex.Lock()
		wait, active := self.pace()
		self.mutex.Unlock()
		if !active {
			return
		} else if wait <= 0 {
			continue
		}
		timer.Reset(wait)
		select {
		case <-stop:
			return
		case <-timer.C:
		}
	}
}

func (self *Emulator) pace() (time.Duration, bool) {
	if self.state == StateRestoring {
		return self.catchUp()
	} else if self.state != StateRunning {
		return 0, false
	}
	for range BatchTicks {
		index, err := self.feed.peek()
		if err != nil {
			self.fail(err)
			return 0, false
		} else if index < 0 {
			self.state = StateFinished
			self.record(self.settings.Name, robots.LevelInfo, "test data is over")
			return 0, false
		}
		if self.reached = self.crossed(self.feed.streams[index].time); self.reached != 0 {
			self.stood = self.ticks + 1
			self.state, self.stop, self.settings.Paused = StatePaused, nil, true
			self.record(self.settings.Name, robots.LevelInfo, "replay paused at a breakpoint")
			return 0, false
		}
		if self.settings.Kind == KindDemo {
			if wait := live(self.feed.streams[index].time); wait > MinWait {
				return wait, true
			}
		} else if speed := self.settings.Speed; speed > 0 {
			if wait := self.due(self.feed.streams[index].time, speed); wait > MinWait {
				return wait, true
			}
		}
		if _, err = self.step(); err != nil {
			self.fail(err)
			return 0, false
		} else if self.broke != "" {
			self.state, self.stop, self.settings.Paused = StatePaused, nil, true
			return 0, false
		}
	}
	return 0, true
}

// NOTE: crossed gives the breakpoint the next tick would step over: a moment after the clock and
// NOTE: not after that tick. A replay that goes on from a breakpoint does not stop at it again.
func (self *Emulator) crossed(next int64) int64 {
	if self.stood == self.ticks+1 {
		return 0
	}
	for _, moment := range self.settings.Breaks {
		if moment > next {
			return 0
		} else if moment > self.clock {
			return moment
		}
	}
	return 0
}

func (self *Emulator) due(model int64, speed float64) time.Duration {
	current := time.Now()
	if !self.anchored {
		self.anchored, self.anchorReal, self.anchorModel = true, current, model
	}
	shift := float64(model-self.anchorModel) / speed * float64(time.Millisecond)
	wait := self.anchorReal.Add(time.Duration(min(shift, float64(time.Hour)))).Sub(current)
	if wait > MaxWait {
		wait, self.anchorReal, self.anchorModel = MaxWait, current.Add(MaxWait), model
	} else if wait < -MaxWait {
		self.anchorReal, self.anchorModel = current, model
	}
	return wait
}

func (self *Emulator) step() (bool, error) {
	index, err := self.feed.peek()
	if err != nil || index < 0 {
		return false, err
	}
	stream := &self.feed.streams[index]
	if err = self.virtual.Tick(stream.name, &stream.current); err != nil {
		return false, fmt.Errorf("failed to play tick of '%v': %w", stream.name, err)
	}
	stream.consume()
	self.ticks, self.clock = self.ticks+1, max(self.clock, stream.time)
	self.virtual.Dispatch()
	for _, target := range self.workers {
		if target.state == StateRunning && target.stream == index {
			target.terminal.OnTick()
			target.check()
		}
	}
	self.virtual.Dispatch()
	if self.clock >= self.sampleNext {
		self.sample()
	}
	self.audit()
	return true, nil
}

// NOTE: audit ends the replay when the money is over: the server refused an order of a robot for
// NOTE: lack of money, or the equity is gone. The terminal is paused with the reason, Start plays on.
func (self *Emulator) audit() {
	short, account := self.short, self.virtual
	equity := float64(account.AccountInfoDouble(types.AccountEquity))
	if self.short = false; !short && equity > 0 {
		return
	}
	self.broke = fmt.Sprintf("not enough money: balance %.2f, equity %.2f, free margin %.2f %v",
		float64(account.AccountInfoDouble(types.AccountBalance)), equity,
		float64(account.AccountInfoDouble(types.AccountMarginFree)), self.settings.Currency)
	self.record(self.settings.Name, robots.LevelError, "replay paused: "+self.broke)
}

// NOTE: refuse notes an order of a robot the server had no money for: see audit. An order sent by
// NOTE: hand has no magic number and ends nothing.
func (self *Emulator) refuse(request *types.MqlTradeRequest) {
	if self.owner(uint64(request.Magic)) != nil {
		self.short = true
	}
}

// NOTE: sample keeps the balance and the equity once in sampleStep of model time. A full history
// NOTE: drops every second point and samples twice as rarely, so the whole replay always fits.
func (self *Emulator) sample() {
	if len(self.history) >= 2*HistoryLimit {
		for index := range HistoryLimit {
			self.history[index] = self.history[2*index+1]
		}
		self.history, self.sampleStep = self.history[:HistoryLimit], 2*self.sampleStep
	}
	self.history = append(self.history, AccountPoint{Time: self.clock,
		Balance: float64(self.virtual.AccountInfoDouble(types.AccountBalance)),
		Equity:  float64(self.virtual.AccountInfoDouble(types.AccountEquity))})
	self.sampleNext = self.clock - self.clock%self.sampleStep + self.sampleStep
}

func (self *Emulator) halt(paused bool) {
	self.mutex.Lock()
	stop := self.stop
	if self.stop = nil; self.state == StateRunning {
		self.state = StatePaused
	}
	if paused {
		self.settings.Paused = true
	}
	self.mutex.Unlock()
	if stop != nil {
		close(stop)
	}
	self.running.Wait()
}

func (self *Emulator) fail(err error) {
	self.state, self.failure = StateError, err.Error()
	self.record(self.settings.Name, robots.LevelError, err.Error())
}

func (self *Emulator) now() int64 {
	return self.clock
}

func (self *Emulator) record(source string, level robots.Level, text string) {
	self.write(source, "", level, text)
}

func (self *Emulator) report(target *worker, level robots.Level, text string) {
	self.write(target.title, target.config.ID, level, text)
}

func (self *Emulator) write(source, robot string, level robots.Level, text string) {
	if len(self.journal) >= 2*JournalLimit {
		self.journal = self.journal[:copy(self.journal, self.journal[JournalLimit:])]
	}
	self.note++
	self.journal = append(self.journal, JournalRecord{ID: self.note, Time: self.now(),
		Source: source, Robot: robot, Level: string(level), Text: text})
}

func (self *Emulator) findWorker(id string) int {
	return slices.IndexFunc(self.workers, func(target *worker) bool {
		return target.config.ID == id
	})
}

func (self *Emulator) owner(magic uint64) *worker {
	for _, target := range self.workers {
		if magic != 0 && target.config.Magic == magic {
			return target
		}
	}
	return nil
}

func (self *Emulator) robotID(magic uint64) string {
	if target := self.owner(magic); target != nil {
		return target.config.ID
	}
	return ""
}

func (self *Emulator) makeWorker(config Robot) (*worker, error) {
	program, ok := robots.Find(config.Program)
	if !ok {
		return nil, fmt.Errorf("unknown robot '%v'", config.Program)
	}
	index := self.feed.find(config.Symbol)
	if index < 0 {
		return nil, fmt.Errorf("terminal '%v' has no symbol '%v'", self.settings.Name,
			config.Symbol)
	} else if config.Magic == 0 {
		return nil, errors.New("robot has no magic number")
	} else if other := self.owner(config.Magic); other != nil {
		return nil, fmt.Errorf("magic number (%v) is taken by '%v'", config.Magic, other.title)
	} else if config.Timeframe != "" {
		if _, err := bars.Parse(strings.ToLower(config.Timeframe)); err != nil {
			return nil, fmt.Errorf("invalid timeframe '%v'", config.Timeframe)
		}
	}
	inputs := make(map[string]float64, len(program.Inputs))
	for _, input := range program.Inputs {
		inputs[input.Key] = input.Value
	}
	for key, value := range config.Inputs {
		inputs[key] = value
	}
	config.Inputs = inputs
	result := &worker{owner: self, config: config, program: program,
		title: program.Name + " · " + config.Symbol, stream: index, state: StateStopped,
		curve: make([]float64, 0, CurvePoints)}
	if _, err := result.handler(); err != nil {
		return nil, err
	}
	self.epoch++
	return result, nil
}

func (self *Emulator) startWorker(target *worker) {
	if target.stream < 0 {
		return
	} else if err := target.prepare(); err != nil {
		target.fail(err)
		return
	}
	status := target.terminal.OnInit()
	if target.check(); target.state == StateError {
		return
	} else if status != types.Int(types.InitSucceeded) {
		target.terminal.OnDeinit(types.Int(types.ReasonInitfailed))
		target.fail(fmt.Errorf("OnInit returned (%v)", status))
		return
	}
	target.state, target.failure, target.started = StateRunning, "", self.now()
	self.virtual.Dispatch()
}

func (self *Emulator) stopWorker(target *worker) {
	if target.state == StateRunning {
		target.state = StateStopped
		target.cut()
		target.terminal.OnDeinit(types.Int(types.ReasonRemove))
		target.check()
		self.virtual.Dispatch()
	}
}

func (self *Emulator) recordDeal(ticket types.Ulong) {
	target := self.virtual
	if !target.HistoryDealSelect(ticket) {
		return
	}
	kind := types.EnumDealType(target.HistoryDealGetInteger(ticket, types.DealType))
	if kind != types.DealTypeBuy && kind != types.DealTypeSell {
		return
	}
	entry := types.EnumDealEntry(target.HistoryDealGetInteger(ticket, types.DealEntry))
	deal := DealRecord{Ticket: uint64(ticket),
		Order:    uint64(target.HistoryDealGetInteger(ticket, types.DealOrder)),
		Position: uint64(target.HistoryDealGetInteger(ticket, types.DealPositionId)),
		Symbol:   target.HistoryDealGetString(ticket, types.DealSymbol),
		Side:     sideName(kind == types.DealTypeBuy), Entry: entryName(entry),
		Volume:     float64(target.HistoryDealGetDouble(ticket, types.DealVolume)),
		Price:      float64(target.HistoryDealGetDouble(ticket, types.DealPrice)),
		Profit:     float64(target.HistoryDealGetDouble(ticket, types.DealProfit)),
		Swap:       float64(target.HistoryDealGetDouble(ticket, types.DealSwap)),
		Commission: float64(target.HistoryDealGetDouble(ticket, types.DealCommission)),
		Time:       int64(target.HistoryDealGetInteger(ticket, types.DealTimeMsc)),
		Magic:      uint64(target.HistoryDealGetInteger(ticket, types.DealMagic)),
		Comment:    target.HistoryDealGetString(ticket, types.DealComment)}
	source := self.owner(deal.Magic)
	if source != nil {
		deal.Robot = source.config.ID
		if source.first == 0 {
			source.first = deal.Time
		}
	}
	if len(self.deals) >= 2*DealLimit {
		self.deals = self.deals[:copy(self.deals, self.deals[DealLimit:])]
	}
	if self.deals = append(self.deals, deal); source != nil && entry != types.DealEntryIn {
		source.account(deal.Profit+deal.Swap+deal.Commission, self.settings.Balance)
	}
	if text := deal.Comment; entry != types.DealEntryIn && strings.HasPrefix(text, "[") {
		title, robot := self.settings.Name, ""
		if source != nil {
			title, robot = source.title, source.config.ID
		}
		self.write(title, robot, robots.LevelInfo, fmt.Sprintf("position #%v closed at %v %v, "+
			"profit %.2f %v", deal.Position, self.format(deal.Symbol, deal.Price), text, deal.Profit,
			self.settings.Currency))
	}
}

func (self *Emulator) symbolRecord(source *stream) SymbolRecord {
	target, name := self.virtual, source.name
	result := SymbolRecord{Name: name, Provider: source.provider, Source: source.source,
		Data: source.data, Timeframe: source.timeframe,
		Digits:       int(target.SymbolInfoInteger(name, types.SymbolDigits)),
		Point:        float64(target.SymbolInfoDouble(name, types.SymbolPoint)),
		ContractSize: float64(target.SymbolInfoDouble(name, types.SymbolTradeContractSize)),
		Base:         target.SymbolInfoString(name, types.SymbolCurrencyBase),
		Profit:       target.SymbolInfoString(name, types.SymbolCurrencyProfit),
		Open:         source.open, High: source.high, Low: source.low, Ticks: source.received,
		Finished: source.finished && !source.loaded}
	if source.received != 0 {
		result.Bid = float64(target.SymbolInfoDouble(name, types.SymbolBid))
		result.Ask = float64(target.SymbolInfoDouble(name, types.SymbolAsk))
		result.Time = int64(target.SymbolInfoInteger(name, types.SymbolTimeMsc))
	}
	return result
}

func (self *Emulator) positionRecord(ticket types.Ulong) PositionRecord {
	target := self.virtual
	magic := uint64(target.PositionGetInteger(types.PositionMagic))
	return PositionRecord{Ticket: uint64(ticket), Magic: magic, Robot: self.robotID(magic),
		Symbol: target.PositionGetString(types.PositionSymbol),
		Side: sideName(types.EnumPositionType(target.PositionGetInteger(types.PositionType)) ==
			types.PositionTypeBuy),
		Volume:  float64(target.PositionGetDouble(types.PositionVolume)),
		Price:   float64(target.PositionGetDouble(types.PositionPriceOpen)),
		Stop:    float64(target.PositionGetDouble(types.PositionSl)),
		Take:    float64(target.PositionGetDouble(types.PositionTp)),
		Current: float64(target.PositionGetDouble(types.PositionPriceCurrent)),
		Profit:  float64(target.PositionGetDouble(types.PositionProfit)),
		Swap:    float64(target.PositionGetDouble(types.PositionSwap)),
		Time:    int64(target.PositionGetInteger(types.PositionTimeMsc)),
		Comment: target.PositionGetString(types.PositionComment)}
}

func (self *Emulator) orderRecord(ticket types.Ulong) OrderRecord {
	target := self.virtual
	magic := uint64(target.OrderGetInteger(types.OrderMagic))
	side, kind := orderName(types.EnumOrderType(target.OrderGetInteger(types.OrderType)))
	return OrderRecord{Ticket: uint64(ticket), Magic: magic, Robot: self.robotID(magic),
		Symbol: target.OrderGetString(types.OrderSymbol), Side: side, Type: kind,
		Volume:  float64(target.OrderGetDouble(types.OrderVolumeCurrent)),
		Price:   float64(target.OrderGetDouble(types.OrderPriceOpen)),
		Stop:    float64(target.OrderGetDouble(types.OrderSl)),
		Take:    float64(target.OrderGetDouble(types.OrderTp)),
		Time:    int64(target.OrderGetInteger(types.OrderTimeSetupMsc)),
		Comment: target.OrderGetString(types.OrderComment)}
}

func (self *Emulator) fillRequest(source *TradeRequest) error {
	target := self.virtual
	self.request = types.MqlTradeRequest{Symbol: source.Symbol, Comment: source.Comment,
		Volume: types.Double(source.Volume), Price: types.Double(source.Price),
		Sl: types.Double(source.Stop), Tp: types.Double(source.Take),
		TypeFilling: types.OrderFillingFok}
	request := &self.request
	buy := source.Side == SideBuy
	switch source.Action {
	case ActionOpen:
		if source.Side != SideBuy && source.Side != SideSell {
			return fmt.Errorf("unknown side '%v'", source.Side)
		} else if self.feed.find(source.Symbol) < 0 {
			return fmt.Errorf("terminal has no symbol '%v'", source.Symbol)
		}
		switch source.Type {
		case TypeMarket, "":
			request.Action, request.Price = types.TradeActionDeal, 0
			request.Type = types.OrderTypeSell
			if buy {
				request.Type = types.OrderTypeBuy
			}
		case TypeLimit:
			request.Action, request.Type = types.TradeActionPending, types.OrderTypeSellLimit
			if buy {
				request.Type = types.OrderTypeBuyLimit
			}
		case TypeStop:
			request.Action, request.Type = types.TradeActionPending, types.OrderTypeSellStop
			if buy {
				request.Type = types.OrderTypeBuyStop
			}
		default:
			return fmt.Errorf("unknown order type '%v'", source.Type)
		}
		if request.Action == types.TradeActionPending {
			request.TypeFilling = types.OrderFillingReturn
		}
	case ActionClose:
		if !target.PositionSelectByTicket(types.Ulong(source.Ticket)) {
			return fmt.Errorf("position #%v does not exist", source.Ticket)
		}
		request.Action, request.Position = types.TradeActionDeal, types.Ulong(source.Ticket)
		request.Symbol = target.PositionGetString(types.PositionSymbol)
		request.Magic = types.Ulong(target.PositionGetInteger(types.PositionMagic))
		request.Price, request.Sl, request.Tp = 0, 0, 0
		if request.Type = types.OrderTypeBuy; types.EnumPositionType(target.PositionGetInteger(
			types.PositionType)) == types.PositionTypeBuy {
			request.Type = types.OrderTypeSell
		}
		if request.Volume <= 0 {
			request.Volume = target.PositionGetDouble(types.PositionVolume)
		}
		source.Symbol = request.Symbol
	case ActionModify:
		if target.PositionSelectByTicket(types.Ulong(source.Ticket)) {
			request.Action, request.Position = types.TradeActionSltp, types.Ulong(source.Ticket)
			request.Symbol = target.PositionGetString(types.PositionSymbol)
			request.Volume, request.Price = 0, 0
		} else if target.OrderSelect(types.Ulong(source.Ticket)) {
			request.Action, request.Order = types.TradeActionModify, types.Ulong(source.Ticket)
			request.Symbol = target.OrderGetString(types.OrderSymbol)
			if request.Volume = 0; request.Price <= 0 {
				request.Price = target.OrderGetDouble(types.OrderPriceOpen)
			}
		} else {
			return fmt.Errorf("ticket #%v does not exist", source.Ticket)
		}
		source.Symbol = request.Symbol
	case ActionCancel:
		if !target.OrderSelect(types.Ulong(source.Ticket)) {
			return fmt.Errorf("order #%v does not exist", source.Ticket)
		}
		source.Symbol = target.OrderGetString(types.OrderSymbol)
		self.request = types.MqlTradeRequest{Action: types.TradeActionRemove,
			Order: types.Ulong(source.Ticket)}
	default:
		return fmt.Errorf("unknown action '%v'", source.Action)
	}
	return nil
}

func (self *Emulator) describe(request *TradeRequest, result *TradeResult) string {
	switch request.Action {
	case ActionOpen:
		if request.Type == TypeLimit || request.Type == TypeStop {
			return fmt.Sprintf("%v %v %.2f %v at %v, order #%v", request.Side, request.Type,
				request.Volume, request.Symbol, self.format(request.Symbol, request.Price),
				result.Order)
		}
		return fmt.Sprintf("%v %.2f %v at %v, order #%v", request.Side, result.Volume,
			request.Symbol, self.format(request.Symbol, result.Price), result.Order)
	case ActionClose:
		return fmt.Sprintf("%.2f of position #%v closed at %v", result.Volume, request.Ticket,
			self.format(request.Symbol, result.Price))
	case ActionModify:
		if self.request.Action == types.TradeActionModify {
			return fmt.Sprintf("order #%v modified: price %v, sl %v, tp %v", request.Ticket,
				self.format(request.Symbol, float64(self.request.Price)),
				self.format(request.Symbol, request.Stop), self.format(request.Symbol, request.Take))
		}
		return fmt.Sprintf("position #%v modified: sl %v, tp %v", request.Ticket,
			self.format(request.Symbol, request.Stop), self.format(request.Symbol, request.Take))
	}
	return fmt.Sprintf("order #%v cancelled", request.Ticket)
}

func (self *Emulator) format(symbol string, price float64) string {
	digits := int(self.virtual.SymbolInfoInteger(symbol, types.SymbolDigits))
	return strconv.FormatFloat(price, 'f', digits, 64)
}

func (self *hub) OnTrade() {
	for _, target := range self.owner.workers {
		if target.state == StateRunning {
			target.terminal.OnTrade()
			target.check()
		}
	}
}

func (self *hub) OnTradeTransaction(trans *types.MqlTradeTransaction,
	request *types.MqlTradeRequest, result *types.MqlTradeResult) {
	if trans.Type == types.TradeTransactionDealAdd {
		self.owner.recordDeal(trans.Deal)
	} else if trans.Type == types.TradeTransactionRequest &&
		types.EnumTradeRetcodes(result.Retcode) == types.TradeRetcodeNoMoney {
		self.owner.refuse(request)
	}
	for _, target := range self.owner.workers {
		if target.state == StateRunning {
			target.terminal.OnTradeTransaction(trans, request, result)
			target.check()
		}
	}
}

func (self *worker) Record(level robots.Level, text string) {
	self.owner.report(self, level, text)
}

// NOTE: A robot asks for its lines every time it is created: a line it had before goes on.
func (self *worker) Line(plot robots.Plot) robots.Line {
	plot.Kind = robots.KindLine
	for _, line := range self.traces {
		if line.plot.Key == plot.Key {
			line.plot = plot
			return line
		}
	}
	created := makeTrace(plot)
	self.traces = append(self.traces, created)
	return created
}

// NOTE: The spectrum of a robot that is created again goes on in the same picture.
func (self *worker) Spectrum(plot robots.Plot) robots.Spectrum {
	plot.Kind = robots.KindSpectrum
	for _, shown := range self.pictures {
		if shown.plot.Key == plot.Key {
			shown.plot = plot
			return shown
		}
	}
	created := makePicture(plot)
	self.pictures = append(self.pictures, created)
	return created
}

// NOTE: A curve is kept as the spectra are: one picture per moment.
func (self *worker) Curve(plot robots.Plot) robots.Curve {
	plot.Kind = robots.KindCurve
	for _, shown := range self.pictures {
		if shown.plot.Key == plot.Key {
			shown.plot = plot
			return shown
		}
	}
	created := makePicture(plot)
	self.pictures = append(self.pictures, created)
	return created
}

// NOTE: An area is kept as a line: its length at every moment the robot has told it. A mark
// (robots.KindMark) stays a mark.
func (self *worker) Area(plot robots.Plot) robots.Area {
	if plot.Kind != robots.KindMark {
		plot.Kind = robots.KindArea
	}
	for _, line := range self.traces {
		if line.plot.Key == plot.Key {
			line.plot = plot
			return line
		}
	}
	created := makeTrace(plot)
	self.traces = append(self.traces, created)
	return created
}

func (self *worker) Wait(text string) {
	self.wait = text
}

func (self *worker) plots() []robots.Plot {
	result := make([]robots.Plot, 0, len(self.traces)+len(self.pictures))
	for _, line := range self.traces {
		result = append(result, line.plot)
	}
	for _, shown := range self.pictures {
		result = append(result, shown.plot)
	}
	return result
}

func (self *worker) cut() {
	for _, line := range self.traces {
		line.cut(self.owner.now())
	}
}

func (self *worker) handler() (mt5.Handler, error) {
	self.wait = ""
	seconds := robots.DefaultTimeframe()
	if self.config.Timeframe != "" {
		seconds, _ = bars.Parse(strings.ToLower(self.config.Timeframe))
	}
	return robots.New(self.config.Program, robots.Settings{Symbol: self.config.Symbol,
		Timeframe: seconds, Magic: types.Ulong(self.config.Magic), Inputs: self.config.Inputs,
		Journal: self, Chart: self, Status: self})
}

func (self *worker) prepare() error {
	handler, err := self.handler()
	if err != nil {
		return err
	}
	emulator, err := terminal.New(self.owner.virtual, nil, workerConfig())
	if err != nil {
		return fmt.Errorf("failed to create terminal bridge: %w", err)
	}
	api, err := proxy.New(workerConfig(), emulator)
	if err != nil {
		return fmt.Errorf("failed to create proxy: %w", err)
	}
	link, err := terminal.NewLoopbackLink(api)
	if err != nil {
		return fmt.Errorf("failed to create loopback link: %w", err)
	}
	program, err := expert.New(handler)
	if err != nil {
		return fmt.Errorf("failed to create expert: %w", err)
	} else if err = program.Attach(api); err != nil {
		return fmt.Errorf("failed to attach expert: %w", err)
	}
	emulator.SetLink(link)
	self.terminal, self.api, self.robot = emulator, api, handler
	return nil
}

func (self *worker) check() {
	if err := self.terminal.Err(); err != nil {
		self.fail(fmt.Errorf("bridge failed: %w", err))
	} else if err = self.api.Err(); err != nil {
		self.fail(fmt.Errorf("proxy failed: %w", err))
	}
}

func (self *worker) fail(err error) {
	self.state, self.failure = StateError, err.Error()
	self.cut()
	self.owner.report(self, robots.LevelError, "robot stopped: "+err.Error())
}

func (self *worker) account(profit, balance float64) {
	self.trades++
	if profit > 0 {
		self.wins++
	}
	self.profit += profit
	if self.peak = max(self.peak, self.profit); balance+self.peak > 0 {
		self.drawdown = max(self.drawdown, (self.peak-self.profit)/(balance+self.peak)*100)
	}
	if len(self.curve) == CurvePoints {
		self.curve = self.curve[:copy(self.curve, self.curve[1:])]
	}
	self.curve = append(self.curve, self.profit)
}
