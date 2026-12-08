package robots

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"

	"orion.io/tools/metabox/pkg/defaults"
	"orion.io/tools/metabox/pkg/market/providers/mt5"
	"orion.io/tools/metabox/pkg/robots/minimax"
	"orion.io/tools/metabox/pkg/robots/scheme"
	"orion.io/tools/metabox/pkg/synapse"
	"orion.io/tools/metabox/pkg/synapse/standard"
)

type Factory func(settings Settings) (mt5.Handler, error)

type entry struct {
	program Program
	factory Factory
}

const (
	SchemePrefix   = "scheme:"
	StandardPrefix = "standard:"
	SchemeStyle    = "Scheme"
	SchemeVersion  = "1.0.0"
)

// NOTE: The groups of the list of robots, in its order: robots written in Go, the schemes of the
// user, the standard schemes and the test schemes. Names are in alphabetical order in a group.
const (
	GroupRobot    = "robot"
	GroupScheme   = "scheme"
	GroupStandard = standard.GroupStandard
	GroupTest     = standard.GroupTest
)

var registry = []entry{{program: maCrossProgram, factory: makeMaCross},
	{program: minimax.Program, factory: minimax.New}}

// NOTE: The schemes of the scheme editor are robots too ("scheme:<name>"): the server tells where
// they are kept when it starts.
var schemeFolder atomic.Pointer[string]

func SetSchemeFolder(folder string) {
	if folder == "" {
		schemeFolder.Store(nil)
	} else {
		schemeFolder.Store(&folder)
	}
}

func Catalog() []Program {
	result := make([]Program, 0, len(registry))
	for _, item := range registry {
		result = append(result, robotProgram(item.program))
	}
	if list, err := standard.List(); err == nil {
		for _, info := range list {
			result = append(result, standardProgram(info))
		}
	}
	if folder := schemeFolder.Load(); folder != nil {
		if list, err := synapse.ReadSchemes(*folder); err == nil {
			for _, info := range list {
				result = append(result, schemeProgram(info.Name, info.Blocks))
			}
		}
	}
	slices.SortStableFunc(result, comparePrograms)
	return result
}

// NOTE: DefaultTimeframe is the bar of a robot in seconds when its settings give none
// NOTE: (robots.timeframe of defaults.json); 0 when the file lacks it.
func DefaultTimeframe() int64 {
	var result int64
	if err := defaults.Decode(&result, "robots", "timeframe"); err == nil {
		return result
	}
	return 0
}

func Find(id string) (Program, bool) {
	for _, item := range registry {
		if item.program.ID == id {
			return robotProgram(item.program), true
		}
	}
	if program, _, err := findScheme(id); err == nil {
		return program, true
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

// NOTE: State gives what the outputs of the blocks of a scheme robot hold after its last tick;
// other robots have no blocks.
func State(handler mt5.Handler) (SchemeState, bool) {
	if robot, ok := handler.(*scheme.Robot); ok {
		return robot.State(), true
	}
	return SchemeState{}, false
}

func internalNew(id string, settings Settings) (mt5.Handler, error) {
	if settings.Symbol == "" {
		return nil, fmt.Errorf("robot '%v' has no symbol", id)
	} else if settings.Timeframe < 0 {
		return nil, fmt.Errorf("invalid timeframe (%v)", settings.Timeframe)
	}
	if settings.Timeframe == 0 {
		settings.Timeframe = DefaultTimeframe()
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
	if strings.HasPrefix(id, SchemePrefix) || strings.HasPrefix(id, StandardPrefix) {
		return newScheme(id, settings)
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

func newScheme(id string, settings Settings) (mt5.Handler, error) {
	program, source, err := findScheme(id)
	if err != nil {
		return nil, err
	}
	for key := range settings.Inputs {
		return nil, fmt.Errorf("robot '%v' has no input '%v'", id, key)
	}
	if result, err := scheme.New(program.Name, source, settings); err != nil {
		return nil, fmt.Errorf("failed to create robot '%v': %w", id, err)
	} else {
		return result, nil
	}
}

func findScheme(id string) (Program, synapse.Scheme, error) {
	if key, ok := strings.CutPrefix(id, StandardPrefix); ok {
		if info, ok := standard.Find(key); !ok {
			return Program{}, synapse.Scheme{}, fmt.Errorf("unknown robot '%v'", id)
		} else if source, err := standard.Read(info.Name); err != nil {
			return Program{}, synapse.Scheme{}, fmt.Errorf("failed to read robot '%v': %w", id, err)
		} else {
			info.Blocks = len(source.Blocks)
			return standardProgram(info), source, nil
		}
	} else if name, ok := strings.CutPrefix(id, SchemePrefix); !ok {
		return Program{}, synapse.Scheme{}, fmt.Errorf("unknown robot '%v'", id)
	} else if folder := schemeFolder.Load(); folder == nil {
		return Program{}, synapse.Scheme{}, fmt.Errorf("unknown robot '%v'", id)
	} else if source, err := synapse.ReadScheme(*folder, name); err != nil {
		return Program{}, synapse.Scheme{}, fmt.Errorf("failed to read robot '%v': %w", id, err)
	} else {
		return schemeProgram(name, len(source.Blocks)), source, nil
	}
}

func robotProgram(program Program) Program {
	program.Inputs = slices.Clone(program.Inputs)
	program.Group = GroupRobot
	return program
}

func standardProgram(info standard.Info) Program {
	return Program{ID: StandardPrefix + info.Key, Name: info.Name + " Scheme",
		Version: SchemeVersion, Style: SchemeStyle, Description: info.Description,
		Group: info.Group, Inputs: []Input{}}
}

func schemeProgram(name string, blocks int) Program {
	return Program{ID: SchemePrefix + name, Name: name, Version: SchemeVersion, Style: SchemeStyle,
		Description: fmt.Sprintf("Scheme of %v blocks; the blocks are set in the scheme editor.",
			blocks), Group: GroupScheme, Inputs: []Input{}}
}

func comparePrograms(left, right Program) int {
	order := []string{GroupRobot, GroupScheme, GroupStandard, GroupTest}
	return cmp.Or(cmp.Compare(slices.Index(order, left.Group), slices.Index(order, right.Group)),
		strings.Compare(strings.ToUpper(left.Name), strings.ToUpper(right.Name)),
		strings.Compare(left.Name, right.Name))
}
