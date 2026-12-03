package standard

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	samples "orion.io/tools/metabox/docs/scheme_samples"
	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Info tells about a scheme that comes with the program: Key names it in robot ids and Robot
// is the id of the robot written in Go that the scheme repeats ("" when there is none). Group is
// GroupTest for the test schemes: the scheme files of docs/scheme_samples, named after the file.
type Info struct {
	Name        string `json:"name"`
	Key         string `json:"key"`
	Robot       string `json:"robot"`
	Description string `json:"description"`
	Blocks      int    `json:"blocks"`
	Group       string `json:"group"`
}

const (
	GroupStandard = "standard"
	GroupTest     = "test"
	SamplesFolder = "docs/scheme_samples"
)

//go:embed schemes/*.json
var files embed.FS

var catalog = []Info{{Name: "MA Cross", Key: "ma-cross", Robot: "ma-cross", Group: GroupStandard,
	Description: "MA Cross robot built of blocks: bars of the bid, two simple moving averages, " +
		"their cross, a trade with a stop loss and a take profit and a trailing stop."},
	{Name: "Minimax", Key: "minimax", Robot: "minimax", Group: GroupStandard,
		Description: "Minimax robot built of blocks: the window of samples, the first dip of its " +
			"spectrum, the low-pass filter at that period, the band of the noise around the " +
			"filtered line and the trade of the band with stops by the noise."}}

func List() ([]Info, error) {
	result, err := internalList()
	if err != nil {
		return nil, fmt.Errorf("standard.List failed: %w", err)
	}
	return result, nil
}

func Find(key string) (Info, bool) {
	if list, err := internalList(); err == nil {
		if index := slices.IndexFunc(list, func(info Info) bool {
			return info.Key == key
		}); index >= 0 {
			return list[index], true
		}
	}
	return Info{}, false
}

func Read(name string) (synapse.Scheme, error) {
	if list, err := entries(); err != nil {
		return synapse.Scheme{}, fmt.Errorf("standard.Read failed: %w", err)
	} else if index := slices.IndexFunc(list, func(info Info) bool {
		return info.Name == name
	}); index < 0 {
		return synapse.Scheme{}, fmt.Errorf("standard.Read failed: unknown scheme '%v'", name)
	} else if result, err := read(list[index]); err != nil {
		return synapse.Scheme{}, fmt.Errorf("standard.Read failed: %w", err)
	} else {
		return result, nil
	}
}

func internalList() ([]Info, error) {
	list, err := entries()
	if err != nil {
		return nil, err
	}
	result := make([]Info, 0, len(list))
	for _, info := range list {
		scheme, err := read(info)
		if err != nil {
			return nil, err
		}
		info.Blocks = len(scheme.Blocks)
		if info.Description == "" {
			info.Description = describe(info, scheme)
		}
		result = append(result, info)
	}
	return result, nil
}

// NOTE: The standard schemes come first, then the test ones in the order of their files.
func entries() ([]Info, error) {
	result := slices.Clone(catalog)
	items, err := fs.ReadDir(samples.Files, ".")
	if err != nil {
		return nil, fmt.Errorf("failed to read test schemes '%v': %w", SamplesFolder, err)
	}
	for _, item := range items {
		if key, ok := strings.CutSuffix(item.Name(), synapse.SchemeFileExtension); !ok ||
			item.IsDir() || synapse.CheckSchemeName(key) != nil {
			continue
		} else if name := title(key); name != "" {
			result = append(result, Info{Name: name, Key: key, Group: GroupTest})
		}
	}
	return result, nil
}

func read(info Info) (synapse.Scheme, error) {
	var result synapse.Scheme
	source, path := fs.FS(files), "schemes/"+info.Key+synapse.SchemeExtension
	if info.Group == GroupTest {
		source, path = samples.Files, info.Key+synapse.SchemeFileExtension
	}
	if data, err := fs.ReadFile(source, path); err != nil {
		return result, fmt.Errorf("failed to read scheme '%v': %w", info.Name, err)
	} else if err = json.Unmarshal(data, &result); err != nil {
		return result, fmt.Errorf("failed to parse scheme '%v': %w", info.Name, err)
	} else if err = result.Check(); err != nil {
		return result, fmt.Errorf("failed to check scheme '%v': %w", info.Name, err)
	}
	return result, nil
}

func title(key string) string {
	words := strings.FieldsFunc(key, func(letter rune) bool {
		return letter == '-' || letter == '_' || letter == ' '
	})
	for index, word := range words {
		words[index] = strings.ToUpper(word[:1]) + word[1:]
	}
	return strings.Join(words, " ")
}

// NOTE: A test scheme has no words of its own: it is told by its blocks and its file.
func describe(info Info, scheme synapse.Scheme) string {
	names := make([]string, 0, len(scheme.Blocks))
	for _, block := range scheme.Blocks {
		if name := block.Block[strings.LastIndex(block.Block, ".")+1:]; !slices.Contains(names,
			name) {
			names = append(names, name)
		}
	}
	file := fmt.Sprintf("File %v/%v%v.", SamplesFolder, info.Key, synapse.SchemeFileExtension)
	if len(names) == 0 {
		return file
	}
	return fmt.Sprintf("Blocks: %v. %v", strings.Join(names, ", "), file)
}
