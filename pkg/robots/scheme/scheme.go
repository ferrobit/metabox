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
	tick     types.MqlTick
	ready    bool
}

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
	} else if err := self.engine.Run(Convert(&self.tick)); err != nil {
		self.ready = false
		self.settings.Journal.Record(robot.LevelError, fmt.Sprintf("scheme '%v' stopped: %v",
			self.name, err))
	}
}

func (self *Robot) Engine() *synapse.Engine {
	return self.engine
}
