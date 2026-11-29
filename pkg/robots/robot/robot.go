package robot

import (
	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
)

type Level string

type Journal interface {
	Record(level Level, text string)
}

type Input struct {
	Key   string  `json:"key"`
	Title string  `json:"title"`
	Value float64 `json:"value"`
}

type Program struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Version     string  `json:"version"`
	Style       string  `json:"style"`
	Description string  `json:"description"`
	Inputs      []Input `json:"inputs"`
}

type Settings struct {
	Symbol    string
	Timeframe int64
	Magic     types.Ulong
	Inputs    map[string]float64
	Journal   Journal
}

type NilJournal struct{}

const (
	LevelInfo    Level = "info"
	LevelWarning Level = "warning"
	LevelError   Level = "error"
)

var _ Journal = NilJournal{}

func (self NilJournal) Record(level Level, text string) {
}
