package synapse

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"orion.io/tools/metabox/pkg/robots/robot"
)

type Engine struct {
	blocks []engineBlock
	tick   Tick
	replay bool
	ready  bool
}

// NOTE: sources names the output every linked input of the block takes its value from, by the
// name of the input ("In": "history.Out.Out"): the state of the engine tells it.
type engineBlock struct {
	name    string
	class   string
	block   Block
	sources map[string]string
}

type freer interface {
	Free()
}

func NewEngine(registry *Registry, scheme Scheme) (*Engine, error) {
	result, err := internalNewEngine(registry, scheme)
	if err != nil {
		return nil, fmt.Errorf("synapse.NewEngine failed: %w", err)
	}
	return result, nil
}

func internalNewEngine(registry *Registry, scheme Scheme) (*Engine, error) {
	if registry == nil {
		return nil, errors.New("unexpected <nil> registry")
	} else if err := scheme.Check(); err != nil {
		return nil, fmt.Errorf("failed to check scheme: %w", err)
	}
	blocks := make(map[string]Block, len(scheme.Blocks))
	for _, record := range scheme.Blocks {
		if block, err := createBlock(registry, record); err != nil {
			return nil, fmt.Errorf("failed to create block '%v': %w", record.ID, err)
		} else {
			blocks[record.ID] = block
		}
	}
	for _, link := range scheme.Links {
		if err := connect(blocks, link); err != nil {
			return nil, fmt.Errorf("failed to link '%v' to '%v': %w", link.From, link.To, err)
		}
	}
	for _, record := range scheme.Blocks {
		if err := checkBlock(reflect.ValueOf(blocks[record.ID])); err != nil {
			return nil, fmt.Errorf("failed to check block '%v': %w", record.ID, err)
		}
	}
	order, err := runOrder(scheme)
	if err != nil {
		return nil, err
	}
	classes := make(map[string]string, len(scheme.Blocks))
	for _, record := range scheme.Blocks {
		classes[record.ID] = record.Type
	}
	result := &Engine{blocks: make([]engineBlock, 0, len(order))}
	for _, name := range order {
		entry := engineBlock{name: name, class: classes[name], block: blocks[name],
			sources: map[string]string{}}
		for _, link := range scheme.Links {
			if port, ok := strings.CutPrefix(link.To, name+".In."); ok {
				entry.sources[port] = link.From
			}
		}
		result.blocks = append(result.blocks, entry)
	}
	return result, nil
}

func createBlock(registry *Registry, record SchemeBlock) (Block, error) {
	if record.Type == "" {
		return nil, errors.New("block has no type: link it first")
	}
	block, err := registry.Create(record.Type)
	if err != nil {
		return nil, err
	}
	value := reflect.ValueOf(block)
	if conf := value.Elem().FieldByName("Conf"); !conf.IsValid() || len(record.Conf) == 0 ||
		string(record.Conf) == "null" {
		return block, nil
	} else if err = json.Unmarshal(record.Conf, conf.Addr().Interface()); err != nil {
		return nil, fmt.Errorf("failed to decode configuration: %w", err)
	}
	return block, nil
}

func connect(blocks map[string]Block, link SchemeLink) error {
	source, err := portOf(blocks, link.From)
	if err != nil {
		return err
	}
	target, err := portOf(blocks, link.To)
	if err != nil {
		return err
	}
	if target.Type() != reflect.PointerTo(source.Type()) {
		return fmt.Errorf("input '%v' does not take '%v'", BlockName(target.Type()),
			BlockName(source.Type()))
	}
	target.Set(source.Addr())
	return nil
}

func portOf(blocks map[string]Block, end string) (reflect.Value, error) {
	parts := strings.Split(end, ".")
	group := reflect.ValueOf(blocks[parts[0]]).Elem().FieldByName(parts[1])
	if !group.IsValid() || group.Kind() != reflect.Struct {
		return reflect.Value{}, fmt.Errorf("block '%v' has no ports '%v'", parts[0], parts[1])
	} else if field, ok := group.Type().FieldByName(parts[2]); !ok || !field.IsExported() {
		return reflect.Value{}, fmt.Errorf("block '%v' has no port '%v'", parts[0], end)
	}
	return group.FieldByName(parts[2]), nil
}

// NOTE: A block runs after every block it takes an input from; blocks that do not depend on each
// other keep the order of the scheme. A loop has no order and is refused.
func runOrder(scheme Scheme) ([]string, error) {
	result := make([]string, 0, len(scheme.Blocks))
	waits := make(map[string]int, len(scheme.Blocks))
	for _, link := range scheme.Links {
		waits[blockOf(link.To)]++
	}
	done := make(map[string]bool, len(scheme.Blocks))
	for len(result) < len(scheme.Blocks) {
		index := slices.IndexFunc(scheme.Blocks, func(block SchemeBlock) bool {
			return !done[block.ID] && waits[block.ID] == 0
		})
		if index < 0 {
			for _, block := range scheme.Blocks {
				if !done[block.ID] {
					return nil, fmt.Errorf("scheme has a loop through block '%v'", block.ID)
				}
			}
		}
		name := scheme.Blocks[index].ID
		done[name] = true
		result = append(result, name)
		for _, link := range scheme.Links {
			if blockOf(link.From) == name {
				waits[blockOf(link.To)]--
			}
		}
	}
	return result, nil
}

func blockOf(end string) string {
	name, _, _ := strings.Cut(end, ".")
	return name
}

func (self *Engine) Init(init Init) error {
	self.Free()
	for _, entry := range self.blocks {
		local := init
		local.Tick, local.Replay, local.Name = &self.tick, &self.replay, entry.name
		if err := entry.block.Init(&local); err != nil {
			self.Free()
			return fmt.Errorf("synapse.Engine.Init failed to init block '%v': %w", entry.name, err)
		}
	}
	self.ready = true
	return nil
}

func (self *Engine) Run(tick Tick) error {
	if !self.ready {
		return errors.New("synapse.Engine.Run failed: engine is not initialized")
	}
	self.tick = tick
	for _, entry := range self.blocks {
		if err := entry.block.Run(); err != nil {
			return fmt.Errorf("synapse.Engine.Run failed to run block '%v': %w", entry.name, err)
		}
	}
	return nil
}

// NOTE: History is the number of ticks of the past the blocks want before the first tick: the
// most any of them asks for.
func (self *Engine) History() int {
	result := 0
	for _, entry := range self.blocks {
		if historian, ok := entry.block.(Historian); ok {
			result = max(result, historian.History())
		}
	}
	return result
}

// NOTE: Lookback is the stretch of the past the blocks want before the first tick: the longest
// stretch any of them asks for.
func (self *Engine) Lookback() Period {
	result := Period{}
	for _, entry := range self.blocks {
		if lookback, ok := entry.block.(Lookback); ok &&
			lookback.Lookback().Microsecond() > result.Microsecond() {
			result = lookback.Lookback()
		}
	}
	return result
}

// NOTE: Replay runs a tick of the history: the blocks take it as a tick that has come, but they
// do not trade.
func (self *Engine) Replay(tick Tick) error {
	self.replay = true
	defer func() {
		self.replay = false
	}()
	if err := self.Run(tick); err != nil {
		return fmt.Errorf("synapse.Engine.Replay failed: %w", err)
	}
	return nil
}

func (self *Engine) Primed(copied int) {
	for _, entry := range self.blocks {
		if historian, ok := entry.block.(Historian); ok {
			historian.Primed(copied)
		}
	}
}

func (self *Engine) Free() {
	for index := len(self.blocks) - 1; index >= 0; index-- {
		if block, ok := self.blocks[index].block.(freer); ok {
			block.Free()
		}
	}
	self.ready = false
}

func (self *Engine) Find(name string) (Block, bool) {
	for _, entry := range self.blocks {
		if entry.name == name {
			return entry.block, true
		}
	}
	return nil, false
}

func (self *Engine) Names() []string {
	result := make([]string, 0, len(self.blocks))
	for _, entry := range self.blocks {
		result = append(result, entry.name)
	}
	return result
}

func (self *Init) Journal() robot.Journal {
	if self.Settings.Journal == nil {
		return robot.NilJournal{}
	}
	return self.Settings.Journal
}

func (self *Init) Chart() robot.Chart {
	if self.Settings.Chart == nil {
		return robot.NilChart{}
	}
	return self.Settings.Chart
}

func (self *Init) Status() robot.Status {
	if self.Settings.Status == nil {
		return robot.NilStatus{}
	}
	return self.Settings.Status
}
