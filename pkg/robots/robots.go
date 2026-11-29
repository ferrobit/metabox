package robots

import (
	"fmt"
	"slices"

	"orion.io/tools/metabox/pkg/market/providers/mt5"
	"orion.io/tools/metabox/pkg/robots/minimax"
)

type Factory func(settings Settings) (mt5.Handler, error)

type entry struct {
	program Program
	factory Factory
}

const DefaultTimeframe = 60

var registry = []entry{{program: maCrossProgram, factory: makeMaCross},
	{program: minimax.Program, factory: minimax.New}}

func Catalog() []Program {
	result := make([]Program, 0, len(registry))
	for _, item := range registry {
		program := item.program
		program.Inputs = slices.Clone(program.Inputs)
		result = append(result, program)
	}
	return result
}

func Find(id string) (Program, bool) {
	for _, item := range registry {
		if item.program.ID == id {
			program := item.program
			program.Inputs = slices.Clone(program.Inputs)
			return program, true
		}
	}
	return Program{}, false
}

func New(id string, settings Settings) (mt5.Handler, error) {
	result, err := internalNew(id, settings)
	if err != nil {
		return nil, fmt.Errorf("robots.New failed: %w", err)
	}
	return result, nil
}

func internalNew(id string, settings Settings) (mt5.Handler, error) {
	if settings.Symbol == "" {
		return nil, fmt.Errorf("robot '%v' has no symbol", id)
	} else if settings.Timeframe < 0 {
		return nil, fmt.Errorf("invalid timeframe (%v)", settings.Timeframe)
	}
	if settings.Timeframe == 0 {
		settings.Timeframe = DefaultTimeframe
	}
	if settings.Journal == nil {
		settings.Journal = NilJournal{}
	}
	if settings.Chart == nil {
		settings.Chart = NilChart{}
	}
	if settings.Status == nil {
		settings.Status = NilStatus{}
	}
	for _, item := range registry {
		if item.program.ID != id {
			continue
		}
		inputs := make(map[string]float64, len(item.program.Inputs))
		for _, input := range item.program.Inputs {
			inputs[input.Key] = input.Value
		}
		for key, value := range settings.Inputs {
			if _, ok := inputs[key]; !ok {
				return nil, fmt.Errorf("robot '%v' has no input '%v'", id, key)
			}
			inputs[key] = value
		}
		settings.Inputs = inputs
		if result, err := item.factory(settings); err != nil {
			return nil, fmt.Errorf("failed to create robot '%v': %w", id, err)
		} else {
			return result, nil
		}
	}
	return nil, fmt.Errorf("unknown robot '%v'", id)
}
