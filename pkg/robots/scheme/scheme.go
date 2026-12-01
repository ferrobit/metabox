package scheme

import (
	"fmt"

	"orion.io/tools/metabox/pkg/expert"
	"orion.io/tools/metabox/pkg/market/providers/mt5"
	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/robots/robot"
	"orion.io/tools/metabox/pkg/synapse"
	"orion.io/tools/metabox/pkg/synapse/blocks"
)

// NOTE: Robot runs a scheme of synapse blocks: the scheme is built when the robot is created, its
// blocks get the terminal and the settings of the robot in OnInit and the whole scheme runs on
// every tick of the symbol.
type Robot struct {
	expert.NilHandler
	engine   *synapse.Engine
	settings robot.Settings
	name     string
	past     []types.MqlTick
	tick     types.MqlTick
	stamp    int64
	attempts int
	ready    bool
}

// NOTE: A terminal that gives no ticks of the history at the start (a real one may be loading it)
// NOTE: is asked again on the next ticks, Attempts times.
const Attempts = 3

var (
	_ mt5.Handler   = &Robot{}
	_ expert.Binder = &Robot{}
)

func New(name string, scheme synapse.Scheme, settings robot.Settings) (*Robot, error) {
	result, err := internalNew(name, scheme, settings)
	if err != nil {
		return nil, fmt.Errorf("scheme.New failed: %w", err)
	}
	return result, nil
}

func internalNew(name string, scheme synapse.Scheme, settings robot.Settings) (*Robot, error) {
	if len(scheme.Blocks) == 0 {
		return nil, fmt.Errorf("scheme '%v' has no blocks", name)
	} else if registry, err := blocks.NewRegistry(); err != nil {
		return nil, fmt.Errorf("failed to create block registry: %w", err)
	} else if engine, err := synapse.NewEngine(registry, scheme); err != nil {
		return nil, fmt.Errorf("failed to build scheme '%v': %w", name, err)
	} else {
		if settings.Journal == nil {
			settings.Journal = robot.NilJournal{}
		}
		return &Robot{engine: engine, settings: settings, name: name}, nil
	}
}

func Convert(source *types.MqlTick) synapse.Tick {
	microsecond := uint64(source.TimeMsc) * 1000
	if source.TimeMsc == 0 {
		microsecond = uint64(source.Time) * quote.MaxMicrosecond
	}
	return synapse.Tick{Time: quote.NewTime(microsecond, 0),
		Price: synapse.Price{Ask: source.Ask, Bid: source.Bid}}
}

func (self *Robot) OnInit() types.Int {
	if self.API == nil {
		self.settings.Journal.Record(robot.LevelError, fmt.Sprintf(
			"scheme '%v' has no terminal", self.name))
		return types.Int(types.InitFailed)
	} else if err := self.engine.Init(synapse.Init{API: self.API,
		Settings: self.settings}); err != nil {
		self.settings.Journal.Record(robot.LevelError, fmt.Sprintf("failed to start scheme '%v': %v",
			self.name, err))
		return types.Int(types.InitFailed)
	}
	self.ready = true
	self.settings.Journal.Record(robot.LevelInfo, fmt.Sprintf("started on %v: scheme '%v', %v blocks",
		self.settings.Symbol, self.name, len(self.engine.Names())))
	if self.attempts = 0; self.engine.History() > 0 && !self.prime() {
		self.attempts = Attempts
		self.settings.Journal.Record(robot.LevelWarning, fmt.Sprintf("the terminal gave no ticks of "+
			"the history (error %v): the window fills with the ticks to come", self.GetLastError()))
	}
	return types.Int(types.InitSucceeded)
}

func (self *Robot) OnDeinit(reason types.Int) {
	self.ready = false
	self.engine.Free()
	self.settings.Journal.Record(robot.LevelInfo, fmt.Sprintf("stopped (reason %v)", reason))
}

func (self *Robot) OnTick() {
	if !self.ready || !self.SymbolInfoTick(self.settings.Symbol, &self.tick) {
		return
	} else if self.attempts > 0 && self.retry() {
		return
	} else if err := self.engine.Run(Convert(&self.tick)); err != nil {
		self.ready = false
		self.settings.Journal.Record(robot.LevelError, fmt.Sprintf("scheme '%v' stopped: %v",
			self.name, err))
	}
}

// NOTE: prime runs the last ticks of the history through the scheme, as many as its blocks want:
// NOTE: they take them as if they had come one by one, but do not trade. It is false when the
// NOTE: terminal has refused.
func (self *Robot) prime() bool {
	copied := int(self.CopyTicks(self.settings.Symbol, &self.past, types.Uint(types.CopyTicksInfo),
		0, types.Uint(self.engine.History())))
	if copied < 0 {
		return false
	}
	for index := range self.past[:min(copied, len(self.past))] {
		if tick := &self.past[index]; tick.Bid > 0 {
			self.stamp = int64(tick.TimeMsc)
			if err := self.engine.Replay(Convert(tick)); err != nil {
				self.ready = false
				self.settings.Journal.Record(robot.LevelError, fmt.Sprintf("scheme '%v' stopped: %v",
					self.name, err))
				break
			}
		}
	}
	self.past = nil
	self.engine.Primed(copied)
	return true
}

// NOTE: retry asks for the history once more on a tick. The history ends with that very tick then,
// NOTE: so it is true when the tick has been taken already.
func (self *Robot) retry() bool {
	if self.attempts--; self.engine.History() == 0 || !self.prime() {
		return false
	}
	self.attempts = 0
	return !self.ready || self.stamp >= int64(self.tick.TimeMsc)
}

func (self *Robot) Engine() *synapse.Engine {
	return self.engine
}

func (self *Robot) State() synapse.EngineState {
	return self.engine.State()
}
