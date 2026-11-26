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

	"orion.io/tools/metabox/pkg/config"
	"orion.io/tools/metabox/pkg/database/sequence"
	"orion.io/tools/metabox/pkg/market/quote"
)

type Catalog struct {
	mutex          sync.Mutex
	running        sync.WaitGroup
	root           string
	directory      string
	settings       config.Database
	databases      map[string]openDatabase
	jobs           map[int]*Job
	jobIndex       int
	benchmark      *benchmarkJob
	benchmarkIndex int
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
	Intervals []string   `json:"intervals"`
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
	return &Catalog{root: root, settings: config.DefaultDatabase(),
		databases: make(map[string]openDatabase), jobs: make(map[int]*Job)}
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

func (self *Catalog) Root() string {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	return self.root
}

func (self *Catalog) SaveRoot(root string) error {
	if err := self.internalSaveRoot(root); err != nil {
		return fmt.Errorf("catalog.SaveRoot failed: %w", err)
	}
	return nil
}

func (self *Catalog) internalSaveRoot(root string) error {
	if !filepath.IsAbs(root) {
		return fmt.Errorf("%w: path '%v' is not absolute", ErrInvalidName, root)
	}
	root = filepath.Clean(root)
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if root == self.root {
		return nil
	} else if self.benchmark != nil && self.benchmark.Status().State == JobRunning {
		return ErrBenchmarkBusy
	}
	for _, job := range self.jobs {
		if job.Status().State == JobRunning {
			return ErrBusy
		}
	}
	if info, err := os.Stat(root); err != nil {
		return fmt.Errorf("failed to find directory '%v': %w", root, err)
	} else if !info.IsDir() {
		return fmt.Errorf("%w: path '%v' is not a directory", ErrInvalidName, root)
	} else if self.directory != "" {
		if err = config.SaveDataPath(self.directory, root); err != nil {
			return fmt.Errorf("failed to save data path: %w", err)
		}
	}
	for path, database := range self.databases {
		database.freeFunc()
		delete(self.databases, path)
	}
	self.root = root
	return nil
}

func (self *Catalog) Database() config.Database {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	return self.settings
}

func (self *Catalog) SetDatabase(directory string, database config.Database) error {
	if err := database.Validate(); err != nil {
		return fmt.Errorf("catalog.SetDatabase failed: %w: %w", ErrInvalidName, err)
	}
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.directory, self.settings = directory, database
	return nil
}

func (self *Catalog) SaveDatabase(database config.Database) error {
	if err := database.Validate(); err != nil {
		return fmt.Errorf("catalog.SaveDatabase failed: %w: %w", ErrInvalidName, err)
	}
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if self.directory != "" {
		if err := config.SaveDatabase(self.directory, database); err != nil {
			return fmt.Errorf("catalog.SaveDatabase failed: %w", err)
		}
	}
	self.settings = database
	return nil
}

func (self *Catalog) Providers(kind string) ([]Provider, error) {
	if err := checkKind(kind); err != nil {
		return nil, fmt.Errorf("catalog.Providers failed: %w", err)
	}
	root := self.Root()
	names, err := listDirectories(filepath.Join(root, kind))
	if err != nil {
		return nil, fmt.Errorf("catalog.Providers failed to list providers: %w", err)
	}
	result := make([]Provider, 0, len(names))
	for _, name := range names {
		if symbols, err := listDirectories(filepath.Join(root, kind, name)); err != nil {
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
	if result, err := readInfo(database, name); err != nil {
		return SymbolInfo{}, fmt.Errorf("catalog.SymbolInfo failed: %w", err)
	} else {
		return result, nil
	}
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
	database, freeFunc, err := openSequence(path, sequence.ModeReadOnly, self.settings.Open())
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
		return filepath.Join(self.Root(), kind, name), name, nil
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
