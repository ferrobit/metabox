package desk

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"

	"github.com/BurntSushi/toml"
)

// NOTE: Manager owns the emulated terminals of the trading desk and keeps their settings
// NOTE: in terminals.toml. Accounts are not saved: a restarted terminal replays its data again.
type Manager struct {
	mutex   sync.Mutex
	library Library
	path    string
	entries []*entry
	counter uint64
	magic   uint64
}

type entry struct {
	settings Settings
	emulator *Emulator
	failure  string
}

type storedDesk struct {
	Counter   uint64     `toml:"counter"`
	Magic     uint64     `toml:"magic"`
	Terminals []Settings `toml:"terminal"`
}

const (
	StoreName      = "terminals.toml"
	TerminalPrefix = "emu-"
	RobotPrefix    = "bot-"
	FirstMagic     = 5000
)

func NewManager(library Library, directory string) (*Manager, error) {
	if library == nil {
		return nil, errors.New("desk.NewManager failed: unexpected <nil> library")
	}
	result := &Manager{library: library, magic: FirstMagic}
	if directory == "" {
		return result, nil
	}
	result.path = filepath.Join(directory, StoreName)
	if err := result.load(); err != nil {
		return nil, fmt.Errorf("desk.NewManager failed: %w", err)
	}
	return result, nil
}

func (self *Manager) Close() {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	for _, item := range self.entries {
		if item.emulator != nil {
			item.emulator.Close()
		}
	}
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
	settings.ID = TerminalPrefix + strconv.FormatUint(self.counter+1, 10)
	settings.Robots = nil
	emulator, err := NewEmulator(self.library, settings)
	if err != nil {
		return Snapshot{}, fmt.Errorf("desk.Add failed: %w", err)
	}
	self.counter++
	item := &entry{settings: emulator.Settings(), emulator: emulator}
	if self.entries = append(self.entries, item); !item.settings.Paused {
		emulator.Start()
	}
	if err = self.save(); err != nil {
		return Snapshot{}, fmt.Errorf("desk.Add failed: %w", err)
	}
	return item.snapshot(), nil
}

// NOTE: A new name, speed or pause is applied on the fly, anything else restarts the terminal.
func (self *Manager) Update(id string, settings Settings) (Snapshot, error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	item, err := self.find(id)
	if err != nil {
		return Snapshot{}, fmt.Errorf("desk.Update failed: %w", err)
	}
	current := item.current()
	settings.ID, settings.Kind, settings.Robots = current.ID, current.Kind, current.Robots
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

func (self *Manager) Restart(id string) (Snapshot, error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	item, err := self.find(id)
	if err != nil {
		return Snapshot{}, fmt.Errorf("desk.Restart failed: %w", err)
	} else if item.emulator != nil {
		err = item.emulator.Restart()
	} else if item.emulator, err = NewEmulator(self.library, item.settings); err == nil {
		if item.failure = ""; !item.settings.Paused {
			item.emulator.Start()
		}
	}
	if err != nil {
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
	}
	magic := self.magic + 1
	if robot.ID = RobotPrefix + strconv.FormatUint(magic, 10); robot.Magic == 0 {
		robot.Magic = magic
	}
	if err = item.emulator.AttachRobot(robot); err != nil {
		return Snapshot{}, err
	}
	self.magic = max(magic, robot.Magic)
	if err = self.save(); err != nil {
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

func (self *Manager) Trade(id string, request TradeRequest) (TradeResult, error) {
	self.mutex.Lock()
	item, err := self.ready(id)
	self.mutex.Unlock()
	if err != nil {
		return TradeResult{}, fmt.Errorf("desk.Trade failed: %w", err)
	}
	return item.emulator.Trade(request)
}

func sameAccount(left, right Settings) bool {
	return left.Balance == right.Balance && left.Currency == right.Currency &&
		left.Leverage == right.Leverage && left.Hedging == right.Hedging &&
		left.From == right.From && slices.EqualFunc(left.Sources, right.Sources,
		func(first, second Source) bool {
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

func (self *Manager) ready(id string) (*entry, error) {
	item, err := self.find(id)
	if err != nil {
		return nil, err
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
	self.counter, self.magic = stored.Counter, max(stored.Magic, FirstMagic)
	for _, settings := range stored.Terminals {
		item := &entry{settings: settings}
		if emulator, err := NewEmulator(self.library, settings); err != nil {
			item.failure = err.Error()
		} else if item.emulator = emulator; !settings.Paused {
			emulator.Start()
		}
		self.entries = append(self.entries, item)
	}
	return nil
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
	}
	directory := filepath.Dir(self.path)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return fmt.Errorf("failed to create directory '%v': %w", directory, err)
	}
	file, err := os.CreateTemp(directory, StoreName+".*")
	if err != nil {
		return fmt.Errorf("failed to create temporary file in '%v': %w", directory, err)
	}
	defer os.Remove(file.Name())
	if err = toml.NewEncoder(file).Encode(stored); err != nil {
		file.Close()
		return fmt.Errorf("failed to encode terminals: %w", err)
	} else if err = file.Close(); err != nil {
		return fmt.Errorf("failed to write file '%v': %w", file.Name(), err)
	} else if err = os.Rename(file.Name(), self.path); err != nil {
		return fmt.Errorf("failed to replace file '%v': %w", self.path, err)
	}
	return nil
}

func (self *entry) current() Settings {
	if self.emulator != nil {
		return self.emulator.Settings()
	}
	return cloneSettings(self.settings)
}

func (self *entry) snapshot() Snapshot {
	if self.emulator != nil {
		return self.emulator.Snapshot()
	}
	return Snapshot{Settings: cloneSettings(self.settings), State: StateError, Error: self.failure,
		Symbols: []SymbolRecord{}, Positions: []PositionRecord{}, Orders: []OrderRecord{},
		Deals: []DealRecord{}, Instances: []RobotRecord{}, Journal: []JournalRecord{}}
}
