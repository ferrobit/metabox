package catalog

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"

	"orion.io/tools/metabox/pkg/database/sequence"
	"orion.io/tools/metabox/pkg/market/imports"
	"orion.io/tools/metabox/pkg/market/quote"
)

type Catalog struct {
	mutex     sync.Mutex
	running   sync.WaitGroup
	root      string
	databases map[string]openDatabase
	jobs      map[int]*Job
	jobIndex  int
}

type Provider struct {
	Name    string   `json:"name"`
	Symbols []string `json:"symbols"`
}

type SymbolInfo struct {
	Name      string     `json:"name"`
	Data      quote.Data `json:"data"`
	Timeframe string     `json:"timeframe"`
	Count     int        `json:"count"`
	First     uint64     `json:"first"`
}

type openDatabase struct {
	database sequence.Database
	freeFunc sequence.FreeFunc
}

const (
	KindRealtime = "realtime"
	KindTest     = "test"
)

var ErrInvalidName = errors.New("invalid name")

var namePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)

func NewCatalog(root string) *Catalog {
	return &Catalog{root: root, databases: make(map[string]openDatabase), jobs: make(map[int]*Job)}
}

func NormalizeName(name string) (string, error) {
	result := strings.ToLower(strings.TrimSpace(name))
	if !namePattern.MatchString(result) {
		return "", fmt.Errorf("%w '%v'", ErrInvalidName, name)
	}
	return result, nil
}

func checkKind(kind string) error {
	if kind != KindTest && kind != KindRealtime {
		return fmt.Errorf("%w: unknown kind '%v'", ErrInvalidName, kind)
	}
	return nil
}

func listDirectories(path string) ([]string, error) {
	entries, err := os.ReadDir(path)
	if errors.Is(err, os.ErrNotExist) {
		return []string{}, nil
	} else if err != nil {
		return nil, fmt.Errorf("failed to read directory '%v': %w", path, err)
	}
	result := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() && namePattern.MatchString(entry.Name()) {
			result = append(result, entry.Name())
		}
	}
	slices.Sort(result)
	return result, nil
}

func (self *Catalog) Free() {
	self.cancelJobs()
	self.mutex.Lock()
	defer self.mutex.Unlock()
	for path, database := range self.databases {
		database.freeFunc()
		delete(self.databases, path)
	}
}

func (self *Catalog) Providers(kind string) ([]Provider, error) {
	if err := checkKind(kind); err != nil {
		return nil, fmt.Errorf("catalog.Providers failed: %w", err)
	}
	names, err := listDirectories(filepath.Join(self.root, kind))
	if err != nil {
		return nil, fmt.Errorf("catalog.Providers failed to list providers: %w", err)
	}
	result := make([]Provider, 0, len(names))
	for _, name := range names {
		if symbols, err := listDirectories(filepath.Join(self.root, kind, name)); err != nil {
			return nil, fmt.Errorf("catalog.Providers failed to list symbols of '%v': %w", name,
				err)
		} else {
			result = append(result, Provider{Name: name, Symbols: symbols})
		}
	}
	return result, nil
}

func (self *Catalog) CreateProvider(kind, name string) (string, error) {
	path, name, err := self.providerPath(kind, name)
	if err != nil {
		return "", fmt.Errorf("catalog.CreateProvider failed: %w", err)
	} else if err = os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", fmt.Errorf("catalog.CreateProvider failed to create '%v': %w", kind, err)
	} else if err = os.Mkdir(path, 0o755); err != nil {
		return "", fmt.Errorf("catalog.CreateProvider failed to create '%v': %w", name, err)
	}
	return name, nil
}

func (self *Catalog) ReadQuotes(kind, provider, symbol string, from uint64,
	target []quote.Tick) (int, error) {
	database, err := self.open(kind, provider, symbol)
	if err != nil {
		return 0, fmt.Errorf("catalog.ReadQuotes failed: %w", err)
	}
	count, err := database.Read(from, sequence.MakeSlice(target))
	if err != nil {
		return count, fmt.Errorf("catalog.ReadQuotes failed to read '%v': %w", symbol, err)
	}
	return count, nil
}

func (self *Catalog) ReadRates(kind, provider, symbol string, from uint64,
	target []quote.MqlRate) (int, error) {
	database, err := self.open(kind, provider, symbol)
	if err != nil {
		return 0, fmt.Errorf("catalog.ReadRates failed: %w", err)
	}
	count, err := database.Read(from, sequence.MakeSlice(target))
	if err != nil {
		return count, fmt.Errorf("catalog.ReadRates failed to read '%v': %w", symbol, err)
	}
	return count, nil
}

func (self *Catalog) SymbolInfo(kind, provider, symbol string) (SymbolInfo, error) {
	database, err := self.open(kind, provider, symbol)
	if err != nil {
		return SymbolInfo{}, fmt.Errorf("catalog.SymbolInfo failed: %w", err)
	}
	_, name, _ := self.symbolPath(kind, provider, symbol)
	result := SymbolInfo{Name: name, Data: quote.DataTicks, Count: database.Count()}
	switch size := database.Config().RecordSize; size {
	case TickSize:
		var ticks [1]quote.Tick
		if count, err := database.Read(0, sequence.MakeSlice(ticks[:])); err != nil {
			return SymbolInfo{}, fmt.Errorf("catalog.SymbolInfo failed to read '%v': %w", name,
				err)
		} else if count != 0 {
			result.First = QuoteKey(&ticks[0])
		}
	case RateSize:
		rates := make([]quote.MqlRate, imports.ProbeRates)
		if count, err := database.Read(0, sequence.MakeSlice(rates)); err != nil {
			return SymbolInfo{}, fmt.Errorf("catalog.SymbolInfo failed to read '%v': %w", name,
				err)
		} else if result.Data = quote.DataCandles; count != 0 {
			result.First = imports.RateKey(&rates[0])
			result.Timeframe = imports.Timeframe(rates[:count])
		}
	default:
		return SymbolInfo{}, fmt.Errorf("catalog.SymbolInfo failed: unexpected record size (%v)",
			size)
	}
	return result, nil
}

func (self *Catalog) open(kind, provider, symbol string) (sequence.Database, error) {
	path, _, err := self.symbolPath(kind, provider, symbol)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve symbol path: %w", err)
	}
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if opened, ok := self.databases[path]; ok {
		return opened.database, nil
	}
	database, freeFunc, err := openSequence(path, sequence.ModeReadOnly, 0)
	if err != nil {
		freeFunc()
		return nil, fmt.Errorf("failed to open symbol '%v': %w", path, err)
	}
	self.databases[path] = openDatabase{database: database, freeFunc: freeFunc}
	return database, nil
}

func (self *Catalog) providerPath(kind, provider string) (string, string, error) {
	if err := checkKind(kind); err != nil {
		return "", "", err
	} else if name, err := NormalizeName(provider); err != nil {
		return "", "", err
	} else {
		return filepath.Join(self.root, kind, name), name, nil
	}
}

func (self *Catalog) symbolPath(kind, provider, symbol string) (string, string, error) {
	path, _, err := self.providerPath(kind, provider)
	if err != nil {
		return "", "", err
	} else if name, err := NormalizeName(symbol); err != nil {
		return "", "", err
	} else {
		return filepath.Join(path, name), name, nil
	}
}
