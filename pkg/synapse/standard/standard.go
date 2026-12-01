package standard

import (
	"embed"
	"encoding/json"
	"fmt"
	"slices"

	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Info tells about a scheme that comes with the program: Key names it in robot ids and Robot
// is the id of the robot written in Go that the scheme repeats ("" when there is none).
type Info struct {
	Name        string `json:"name"`
	Key         string `json:"key"`
	Robot       string `json:"robot"`
	Description string `json:"description"`
	Blocks      int    `json:"blocks"`
}

//go:embed schemes/*.json
var files embed.FS

var catalog = []Info{{Name: "MA Cross", Key: "ma-cross", Robot: "ma-cross",
	Description: "MA Cross robot built of blocks: bars of the bid, two simple moving averages, " +
		"their cross, a trade with a stop loss and a take profit and a trailing stop."},
	{Name: "Minimax", Key: "minimax", Robot: "minimax",
		Description: "Minimax robot built of blocks: the window of samples, the first dip of its " +
			"spectrum, the low-pass filter at that period, the band of the noise around the " +
			"filtered line and the trade of the band with stops by the noise."}}

func List() ([]Info, error) {
	result := make([]Info, 0, len(catalog))
	for _, info := range catalog {
		if scheme, err := read(info); err != nil {
			return nil, fmt.Errorf("standard.List failed: %w", err)
		} else {
			info.Blocks = len(scheme.Blocks)
			result = append(result, info)
		}
	}
	return result, nil
}

func Find(key string) (Info, bool) {
	if index := slices.IndexFunc(catalog, func(info Info) bool {
		return info.Key == key
	}); index >= 0 {
		return catalog[index], true
	}
	return Info{}, false
}

func Read(name string) (synapse.Scheme, error) {
	if index := slices.IndexFunc(catalog, func(info Info) bool {
		return info.Name == name
	}); index < 0 {
		return synapse.Scheme{}, fmt.Errorf("standard.Read failed: unknown scheme '%v'", name)
	} else if result, err := read(catalog[index]); err != nil {
		return synapse.Scheme{}, fmt.Errorf("standard.Read failed: %w", err)
	} else {
		return result, nil
	}
}

func read(info Info) (synapse.Scheme, error) {
	var result synapse.Scheme
	if data, err := files.ReadFile("schemes/" + info.Key + synapse.SchemeExtension); err != nil {
		return result, fmt.Errorf("failed to read scheme '%v': %w", info.Name, err)
	} else if err = json.Unmarshal(data, &result); err != nil {
		return result, fmt.Errorf("failed to parse scheme '%v': %w", info.Name, err)
	} else if err = result.Check(); err != nil {
		return result, fmt.Errorf("failed to check scheme '%v': %w", info.Name, err)
	}
	return result, nil
}
