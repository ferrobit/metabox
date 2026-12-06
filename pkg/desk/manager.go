package desk

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/BurntSushi/toml"
	"orion.io/tools/metabox/pkg/config"
	"orion.io/tools/metabox/pkg/log"
	"orion.io/tools/metabox/pkg/robots"
)

// NOTE: Manager owns the emulated terminals of the trading desk and keeps their settings
// NOTE: in terminals.toml and their state in replay.toml: how far every terminal has played and
// NOTE: what was done to it on the way. A restarted terminal replays its data up to that tick.
type Manager struct {
	mutex      sync.Mutex
	library    Library
	path       string
	directory  string
	metatrader config.MetaTrader
	entries    []*entry
	counter    uint64
	magic      uint64
	done       chan struct{}
	keeping    sync.WaitGroup
	log        log.Logger
	notices    []string
	output     OutputFunc
}

// NOTE: OutputFunc writes a line to the Output of the window: the level, who says it, the text.
type OutputFunc func(level, title, text string)

type entry struct {
	settings Settings
	emulator *Emulator
	live     *MetaTrader
	failure  string
	replay   Replay
	ticks    uint64
	events   int
}

type storedDesk struct {
	Counter   uint64     `toml:"counter"`
	Magic     uint64     `toml:"magic"`
	Terminals []Settings `toml:"terminal"`
}

type storedReplay struct {
	Terminals []Replay `toml:"terminal"`
}

const (
	StoreName      = "terminals.toml"
	ReplayName     = "replay.toml"
	KeepPeriod     = 5 * time.Second
	TerminalPrefix = "emu-"
	RobotPrefix    = "bot-"
	FirstMagic     = 5000
)

func NewManager(library Library, directory string) (*Manager, error) {
	if library == nil {
		return nil, errors.New("desk.NewManager failed: unexpected <nil> library")
	}
	result := &Manager{library: library, magic: FirstMagic, log: log.NilLogger{},
		directory: directory, metatrader: config.DefaultMetaTrader(), output: NilOutputFunc}
	if directory == "" {
		return result, nil
	}
	if metatrader, err := config.LoadMetaTrader(directory); err != nil {
		result.notices = append(result.notices, fmt.Sprintf("MetaTrader settings are the "+
			"default ones: %v", err))
	} else {
		result.metatrader = metatrader
	}
	result.path = filepath.Join(directory, StoreName)
	if err := result.load(); err != nil {
		return nil, fmt.Errorf("desk.NewManager failed: %w", err)
	}
	result.done = make(chan struct{})
	result.keeping.Add(1)
	go result.keep(result.done)
	return result, nil
}

func NilOutputFunc(level, title, text string) {
}

// NOTE: SetOutput sends the journal lines of the MetaTrader terminals and the details of their
// NOTE: starts to Output.
func (self *Manager) SetOutput(output OutputFunc) {
	if output == nil {
		output = NilOutputFunc
	}
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.output = output
	for _, entry := range self.entries {
		if entry.live != nil {
			entry.live.setOutput(output)
		}
	}
}

// NOTE: SetLog also writes what went wrong while the saved terminals were loaded.
func (self *Manager) SetLog(logger log.Logger) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if logger == nil {
		logger = log.NilLogger{}
	}
	for _, notice := range self.notices {
		logger.Warn("%v", notice)
	}
	self.log, self.notices = logger, nil
}

// NOTE: Close stops the terminals and saves how far they have played. It may be called twice.
func (self *Manager) Close() error {
	self.mutex.Lock()
	done := self.done
	self.done = nil
	self.mutex.Unlock()
	if done != nil {
		close(done)
	}
	self.keeping.Wait()
	self.mutex.Lock()
	defer self.mutex.Unlock()
	for _, item := range self.entries {
		if item.emulator != nil {
			item.emulator.Close()
		} else if item.live != nil {
			item.live.Close()
		}
	}
	if done == nil {
		return nil
	} else if err := self.saveReplay(); err != nil {
		return fmt.Errorf("desk.Close failed: %w", err)
	}
	return nil
}

func (self *Manager) Terminals() []Snapshot {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	result := make([]Snapshot, 0, len(self.entries))
	for _, item := range self.entries {
		result = append(result, item.snapshot())
	}
	return result
}

func (self *Manager) Terminal(id string) (Snapshot, error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if item, err := self.find(id); err != nil {
		return Snapshot{}, fmt.Errorf("desk.Terminal failed: %w", err)
	} else {
		return item.snapshot(), nil
	}
}

func (self *Manager) Add(settings Settings) (Snapshot, error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	settings.ID = ""
	if item, err := self.add(settings); err != nil {
		return Snapshot{}, fmt.Errorf("desk.Add failed: %w", err)
	} else if err = self.save(); err != nil {
		return Snapshot{}, fmt.Errorf("desk.Add failed: %w", err)
	} else {
		return item.snapshot(), nil
	}
}

// NOTE: Demo gives the demo terminals of the desk. A desk without them gets the terminals of the
// NOTE: demo mode first, with their robots, so removed demo terminals come back only all at once.
func (self *Manager) Demo() ([]Snapshot, error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if !slices.ContainsFunc(self.entries, isDemo) {
		for _, template := range demoTerminals {
			item, err := self.add(cloneSettings(template))
			if err != nil {
				return nil, fmt.Errorf("desk.Demo failed to add terminal '%v': %w", template.Name,
					err)
			}
			for _, robot := range template.Robots {
				if err = self.attach(item, robot); err != nil {
					return nil, fmt.Errorf("desk.Demo failed to attach robot '%v' to '%v': %w",
						robot.Program, template.Name, err)
				}
			}
		}
		if err := self.save(); err != nil {
			return nil, fmt.Errorf("desk.Demo failed: %w", err)
		}
	}
	result := make([]Snapshot, 0, len(demoTerminals))
	for _, item := range self.entries {
		if isDemo(item) {
			result = append(result, item.snapshot())
		}
	}
	return result, nil
}

// NOTE: A new name, speed or pause is applied on the fly, anything else restarts the terminal.
func (self *Manager) Update(id string, settings Settings) (Snapshot, error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	item, err := self.find(id)
	if err != nil {
		return Snapshot{}, fmt.Errorf("desk.Update failed: %w", err)
	} else if item.live != nil {
		if err = self.updateLive(item, settings); err != nil {
			return Snapshot{}, fmt.Errorf("desk.Update failed: %w", err)
		}
		return item.snapshot(), nil
	}
	current := item.current()
	settings.ID, settings.Kind, settings.Robots = current.ID, current.Kind, current.Robots
	if settings.Breaks = current.Breaks; settings.Kind == KindDemo {
		settings.From, settings.Start, settings.Origin = current.From, current.Start, current.Origin
	}
	normalized, err := normalizeSettings(settings)
	if err != nil {
		return Snapshot{}, fmt.Errorf("desk.Update failed: %w", err)
	}
	if item.emulator != nil && sameAccount(current, normalized) {
		if err = item.emulator.Rename(normalized.Name); err != nil {
			return Snapshot{}, fmt.Errorf("desk.Update failed: %w", err)
		} else if err = item.emulator.SetSpeed(normalized.Speed); err != nil {
			return Snapshot{}, fmt.Errorf("desk.Update failed: %w", err)
		}
	} else {
		if normalized.Kind == KindDemo {
			normalized.Start = time.Now().UnixMilli()
			normalized.Origin = max(normalized.Start-DemoHistory, 0)
		}
		emulator, err := NewEmulator(self.library, normalized)
		if err != nil {
			return Snapshot{}, fmt.Errorf("desk.Update failed: %w", err)
		}
		if item.emulator != nil {
			item.emulator.Close()
		}
		item.emulator, item.failure = emulator, ""
	}
	if normalized.Paused {
		item.emulator.Pause()
	} else {
		item.emulator.Start()
	}
	if err = self.save(); err != nil {
		return Snapshot{}, fmt.Errorf("desk.Update failed: %w", err)
	}
	return item.snapshot(), nil
}

func (self *Manager) Remove(id string) error {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	item, err := self.find(id)
	if err != nil {
		return fmt.Errorf("desk.Remove failed: %w", err)
	}
	if item.emulator != nil {
		item.emulator.Close()
	} else if item.live != nil {
		item.live.Close()
	}
	self.entries = slices.DeleteFunc(self.entries, func(other *entry) bool {
		return other == item
	})
	if err = self.save(); err != nil {
		return fmt.Errorf("desk.Remove failed: %w", err)
	}
	return nil
}

func (self *Manager) SetActive(id string, active bool) (Snapshot, error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if item, err := self.find(id); err == nil && item.live != nil {
		if !active {
			item.live.Stop()
		} else if err = item.live.Start(true); err != nil {
			return Snapshot{}, fmt.Errorf("desk.SetActive failed: %w: %w", ErrInvalid, err)
		}
		if err = self.save(); err != nil {
			return Snapshot{}, fmt.Errorf("desk.SetActive failed: %w", err)
		}
		return item.snapshot(), nil
	}
	item, err := self.ready(id)
	if err != nil {
		return Snapshot{}, fmt.Errorf("desk.SetActive failed: %w", err)
	}
	if active {
		item.emulator.Start()
	} else {
		item.emulator.Pause()
	}
	if err = self.save(); err != nil {
		return Snapshot{}, fmt.Errorf("desk.SetActive failed: %w", err)
	}
	return item.snapshot(), nil
}

// NOTE: SetBreaks sets the breakpoints of a terminal: the moments its replay stops at.
func (self *Manager) SetBreaks(id string, breaks []int64) (Snapshot, error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	item, err := self.ready(id)
	if err != nil {
		return Snapshot{}, fmt.Errorf("desk.SetBreaks failed: %w", err)
	} else if err = item.emulator.SetBreaks(breaks); err != nil {
		return Snapshot{}, err
	} else if err = self.save(); err != nil {
		return Snapshot{}, fmt.Errorf("desk.SetBreaks failed: %w", err)
	}
	return item.snapshot(), nil
}

// NOTE: Step pauses the replay of a terminal and plays `count` ticks of it at once.
func (self *Manager) Step(id string, count int) (Snapshot, error) {
	if count < 1 || count > MaxStep {
		return Snapshot{}, fmt.Errorf("desk.Step failed: %w: invalid number of ticks (%v)",
			ErrInvalid, count)
	}
	self.mutex.Lock()
	defer self.mutex.Unlock()
	item, err := self.ready(id)
	if err != nil {
		return Snapshot{}, fmt.Errorf("desk.Step failed: %w", err)
	}
	item.emulator.Pause()
	if _, err = item.emulator.Advance(count); err != nil {
		return Snapshot{}, fmt.Errorf("desk.Step failed: %w", err)
	} else if err = self.save(); err != nil {
		return Snapshot{}, fmt.Errorf("desk.Step failed: %w", err)
	}
	return item.snapshot(), nil
}

func (self *Manager) Restart(id string) (Snapshot, error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	item, err := self.find(id)
	if err != nil {
		return Snapshot{}, fmt.Errorf("desk.Restart failed: %w", err)
	} else if item.live != nil {
		if err = item.live.Restart(); err != nil {
			err = fmt.Errorf("%w: %w", ErrInvalid, err)
		}
	} else if item.emulator != nil {
		err = item.emulator.Restart()
	} else if item.emulator, err = NewEmulator(self.library, item.settings); err == nil {
		if item.failure = ""; !item.settings.Paused {
			item.emulator.Start()
		}
	}
	if err != nil {
		return Snapshot{}, fmt.Errorf("desk.Restart failed: %w", err)
	} else if err = self.save(); err != nil {
		return Snapshot{}, fmt.Errorf("desk.Restart failed: %w", err)
	}
	return item.snapshot(), nil
}

func (self *Manager) AttachRobot(id string, robot Robot) (Snapshot, error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	item, err := self.ready(id)
	if err != nil {
		return Snapshot{}, fmt.Errorf("desk.AttachRobot failed: %w", err)
	} else if err = self.attach(item, robot); err != nil {
		return Snapshot{}, err
	} else if err = self.save(); err != nil {
		return Snapshot{}, fmt.Errorf("desk.AttachRobot failed: %w", err)
	}
	return item.snapshot(), nil
}

func (self *Manager) RemoveRobot(id, robot string) (Snapshot, error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	item, err := self.ready(id)
	if err != nil {
		return Snapshot{}, fmt.Errorf("desk.RemoveRobot failed: %w", err)
	} else if err = item.emulator.RemoveRobot(robot); err != nil {
		return Snapshot{}, err
	} else if err = self.save(); err != nil {
		return Snapshot{}, fmt.Errorf("desk.RemoveRobot failed: %w", err)
	}
	return item.snapshot(), nil
}

func (self *Manager) SetRobotInputs(id, robot string, inputs map[string]float64) (Snapshot,
	error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	item, err := self.ready(id)
	if err != nil {
		return Snapshot{}, fmt.Errorf("desk.SetRobotInputs failed: %w", err)
	} else if err = item.emulator.SetRobotInputs(robot, inputs); err != nil {
		return Snapshot{}, err
	} else if err = self.save(); err != nil {
		return Snapshot{}, fmt.Errorf("desk.SetRobotInputs failed: %w", err)
	}
	return item.snapshot(), nil
}

func (self *Manager) SetRobotActive(id, robot string, active bool) (Snapshot, error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	item, err := self.ready(id)
	if err != nil {
		return Snapshot{}, fmt.Errorf("desk.SetRobotActive failed: %w", err)
	} else if err = item.emulator.SetRobotActive(robot, active); err != nil {
		return Snapshot{}, err
	} else if err = self.save(); err != nil {
		return Snapshot{}, fmt.Errorf("desk.SetRobotActive failed: %w", err)
	}
	return item.snapshot(), nil
}

func (self *Manager) Plots(id string, epoch uint64, after int64) (Plots, error) {
	self.mutex.Lock()
	item, err := self.find(id)
	self.mutex.Unlock()
	if err != nil {
		return Plots{}, fmt.Errorf("desk.Plots failed: %w", err)
	} else if item.emulator == nil {
		return Plots{Robots: []RobotPlots{}}, nil
	}
	return item.emulator.Plots(epoch, after), nil
}

func (self *Manager) Spectra(id string, moment int64) (Plots, error) {
	self.mutex.Lock()
	item, err := self.find(id)
	self.mutex.Unlock()
	if err != nil {
		return Plots{}, fmt.Errorf("desk.Spectra failed: %w", err)
	} else if item.emulator == nil {
		return Plots{Robots: []RobotPlots{}}, nil
	}
	return item.emulator.Spectra(moment), nil
}

// NOTE: State gives what the outputs of the blocks of a scheme robot of an emulator hold now.
func (self *Manager) State(id, robot string) (robots.SchemeState, error) {
	self.mutex.Lock()
	item, err := self.find(id)
	self.mutex.Unlock()
	if err != nil {
		return robots.SchemeState{}, fmt.Errorf("desk.State failed: %w", err)
	} else if item.emulator == nil {
		return robots.SchemeState{}, fmt.Errorf("desk.State failed: robot '%v' %w", robot,
			ErrNotFound)
	} else if state, err := item.emulator.State(robot); err != nil {
		return robots.SchemeState{}, fmt.Errorf("desk.State failed: %w", err)
	} else {
		return state, nil
	}
}

func (self *Manager) Trade(id string, request TradeRequest) (TradeResult, error) {
	self.mutex.Lock()
	item, err := self.ready(id)
	self.mutex.Unlock()
	if err != nil {
		return TradeResult{}, fmt.Errorf("desk.Trade failed: %w", err)
	}
	return item.emulator.Trade(request)
}

func isDemo(item *entry) bool {
	return item.settings.Kind == KindDemo
}

func sameAccount(left, right Settings) bool {
	return left.Balance == right.Balance && left.Currency == right.Currency &&
		left.Leverage == right.Leverage && left.Hedging == right.Hedging &&
		left.From == right.From && left.Start == right.Start &&
		slices.EqualFunc(left.Sources, right.Sources, func(first, second Source) bool {
			return first.Provider == second.Provider && slices.Equal(first.Symbols, second.Symbols)
		})
}

func (self *Manager) find(id string) (*entry, error) {
	for _, item := range self.entries {
		if item.settings.ID == id {
			return item, nil
		}
	}
	return nil, fmt.Errorf("terminal '%v' %w", id, ErrNotFound)
}

// NOTE: add gives a terminal the next number unless it has its own id, as a demo terminal has.
func (self *Manager) add(settings Settings) (*entry, error) {
	if settings.Kind == KindMetaTrader {
		return self.addLive(settings)
	}
	counter := self.counter
	if settings.Robots = nil; settings.ID == "" {
		counter++
		settings.ID = TerminalPrefix + strconv.FormatUint(counter, 10)
	}
	emulator, err := NewEmulator(self.library, settings)
	if err != nil {
		return nil, err
	}
	self.counter = counter
	item := &entry{settings: emulator.Settings(), emulator: emulator}
	if self.entries = append(self.entries, item); !item.settings.Paused {
		emulator.Start()
	}
	return item, nil
}

func (self *Manager) attach(item *entry, robot Robot) error {
	magic := self.magic + 1
	if robot.ID = RobotPrefix + strconv.FormatUint(magic, 10); robot.Magic == 0 {
		robot.Magic = magic
	}
	if err := item.emulator.AttachRobot(robot); err != nil {
		return err
	}
	self.magic = max(magic, robot.Magic)
	return nil
}

func (self *Manager) ready(id string) (*entry, error) {
	item, err := self.find(id)
	if err != nil {
		return nil, err
	} else if item.live != nil {
		return nil, fmt.Errorf("%w: MetaTrader terminal '%v' does not support it yet", ErrInvalid,
			id)
	} else if item.emulator == nil {
		return nil, fmt.Errorf("%w: terminal '%v' is broken: %v", ErrInvalid, id, item.failure)
	}
	return item, nil
}

func (self *Manager) load() error {
	var stored storedDesk
	if _, err := toml.DecodeFile(self.path, &stored); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return fmt.Errorf("failed to read terminals '%v': %w", self.path, err)
	}
	var replays storedReplay
	if _, err := toml.DecodeFile(self.replayPath(), &replays); err != nil {
		if replays.Terminals = nil; !errors.Is(err, os.ErrNotExist) {
			self.notices = append(self.notices, fmt.Sprintf("failed to read saved state of "+
				"terminals '%v', they start from the beginning: %v", self.replayPath(), err))
		}
	}
	self.counter, self.magic = stored.Counter, max(stored.Magic, FirstMagic)
	for _, settings := range stored.Terminals {
		if settings.Kind == KindMetaTrader {
			self.entries = append(self.entries, self.loadLive(settings))
			continue
		}
		item := &entry{settings: settings}
		if index := slices.IndexFunc(replays.Terminals, func(replay Replay) bool {
			return replay.ID == settings.ID
		}); index >= 0 {
			item.replay = replays.Terminals[index]
		}
		if emulator, err := NewEmulator(self.library, settings); err != nil {
			item.failure = err.Error()
		} else if item.emulator = emulator; item.replay.ID == "" {
			self.start(item)
		} else if err = emulator.Resume(item.replay); err != nil {
			self.notices = append(self.notices, fmt.Sprintf("terminal '%v' starts from the "+
				"beginning: %v", settings.ID, err))
			self.start(item)
		} else {
			item.ticks, item.events = emulator.Progress()
		}
		self.entries = append(self.entries, item)
	}
	return nil
}

func (self *Manager) start(item *entry) {
	if !item.settings.Paused {
		item.emulator.Start()
	}
}

func (self *Manager) replayPath() string {
	return filepath.Join(filepath.Dir(self.path), ReplayName)
}

// NOTE: keep saves the state of the terminals while they play, so a crash loses a few seconds.
func (self *Manager) keep(done chan struct{}) {
	defer self.keeping.Done()
	ticker := time.NewTicker(KeepPeriod)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			return
		case <-ticker.C:
			self.mutex.Lock()
			if self.changed() {
				if err := self.saveReplay(); err != nil {
					self.log.Warn("failed to save state of terminals: %v", err)
				}
			}
			self.mutex.Unlock()
		}
	}
}

func (self *Manager) changed() bool {
	for _, item := range self.entries {
		if item.emulator == nil {
			continue
		} else if ticks, events := item.emulator.Progress(); ticks != item.ticks ||
			events != item.events {
			return true
		}
	}
	return false
}

func (self *Manager) saveReplay() error {
	if self.path == "" {
		return nil
	}
	stored := storedReplay{Terminals: make([]Replay, 0, len(self.entries))}
	for _, item := range self.entries {
		if item.emulator != nil {
			item.replay = item.emulator.Replay()
			item.ticks, item.events = item.replay.Ticks, len(item.replay.Events)
		}
		if item.replay.ID == item.settings.ID {
			stored.Terminals = append(stored.Terminals, item.replay)
		}
	}
	return writeStore(self.replayPath(), stored)
}

func (self *Manager) save() error {
	stored := storedDesk{Counter: self.counter, Magic: self.magic,
		Terminals: make([]Settings, 0, len(self.entries))}
	for _, item := range self.entries {
		item.settings = item.current()
		stored.Terminals = append(stored.Terminals, item.settings)
	}
	if self.path == "" {
		return nil
	} else if err := writeStore(self.path, stored); err != nil {
		return err
	}
	return self.saveReplay()
}

func writeStore(path string, stored any) error {
	directory, name := filepath.Split(path)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return fmt.Errorf("failed to create directory '%v': %w", directory, err)
	}
	file, err := os.CreateTemp(directory, name+".*")
	if err != nil {
		return fmt.Errorf("failed to create temporary file in '%v': %w", directory, err)
	}
	defer func() { _ = os.Remove(file.Name()) }()
	if err = toml.NewEncoder(file).Encode(stored); err != nil {
		_ = file.Close()
		return fmt.Errorf("failed to encode '%v': %w", name, err)
	} else if err = file.Close(); err != nil {
		return fmt.Errorf("failed to write file '%v': %w", file.Name(), err)
	} else if err = os.Rename(file.Name(), path); err != nil {
		return fmt.Errorf("failed to replace file '%v': %w", path, err)
	}
	return nil
}

func (self *entry) current() Settings {
	if self.emulator != nil {
		return self.emulator.Settings()
	} else if self.live != nil {
		return self.live.Settings()
	}
	return cloneSettings(self.settings)
}

func (self *entry) snapshot() Snapshot {
	if self.emulator != nil {
		return self.emulator.Snapshot()
	} else if self.live != nil {
		return self.live.Snapshot()
	}
	return Snapshot{Settings: cloneSettings(self.settings), State: StateError, Error: self.failure,
		Symbols: []SymbolRecord{}, Positions: []PositionRecord{}, Orders: []OrderRecord{},
		Deals: []DealRecord{}, Instances: []RobotRecord{}, Journal: []JournalRecord{}}
}
