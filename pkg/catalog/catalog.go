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
	"orion.io/tools/metabox/pkg/market/base/quote"
)

type Catalog struct {
	mutex     sync.Mutex
	root      string
	databases map[string]openDatabase
}

type Provider struct {
	Name    string   `json:"name"`
	Symbols []string `json:"symbols"`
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
	return &Catalog{root: root, databases: make(map[string]openDatabase)}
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

func (catalog *Catalog) Free() {
	catalog.mutex.Lock()
	defer catalog.mutex.Unlock()
	for path, database := range catalog.databases {
		database.freeFunc()
		delete(catalog.databases, path)
	}
}

func (catalog *Catalog) Providers(kind string) ([]Provider, error) {
	if err := checkKind(kind); err != nil {
		return nil, fmt.Errorf("catalog.Providers failed: %w", err)
	}
	names, err := listDirectories(filepath.Join(catalog.root, kind))
	if err != nil {
		return nil, fmt.Errorf("catalog.Providers failed to list providers: %w", err)
	}
	result := make([]Provider, 0, len(names))
	for _, name := range names {
		if symbols, err := listDirectories(filepath.Join(catalog.root, kind, name)); err != nil {
			return nil, fmt.Errorf("catalog.Providers failed to list symbols of '%v': %w", name,
				err)
		} else {
			result = append(result, Provider{Name: name, Symbols: symbols})
		}
	}
	return result, nil
}

func (catalog *Catalog) CreateProvider(kind, name string) (string, error) {
	path, name, err := catalog.providerPath(kind, name)
	if err != nil {
		return "", fmt.Errorf("catalog.CreateProvider failed: %w", err)
	} else if err = os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", fmt.Errorf("catalog.CreateProvider failed to create '%v': %w", kind, err)
	} else if err = os.Mkdir(path, 0o755); err != nil {
		return "", fmt.Errorf("catalog.CreateProvider failed to create '%v': %w", name, err)
	}
	return name, nil
}

func (catalog *Catalog) ReadQuotes(kind, provider, symbol string, from uint64,
	target []quote.Quote) (int, error) {
	database, err := catalog.open(kind, provider, symbol)
	if err != nil {
		return 0, fmt.Errorf("catalog.ReadQuotes failed: %w", err)
	}
	count, err := database.ReadQuotes(from, target)
	if err != nil {
		return count, fmt.Errorf("catalog.ReadQuotes failed to read '%v': %w", symbol, err)
	}
	return count, nil
}

func (catalog *Catalog) open(kind, provider, symbol string) (sequence.Database, error) {
	path, _, err := catalog.symbolPath(kind, provider, symbol)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve symbol path: %w", err)
	}
	catalog.mutex.Lock()
	defer catalog.mutex.Unlock()
	if opened, ok := catalog.databases[path]; ok {
		return opened.database, nil
	}
	database, freeFunc, err := sequence.Open(path)
	if err != nil {
		freeFunc()
		return nil, fmt.Errorf("failed to open symbol '%v': %w", path, err)
	}
	catalog.databases[path] = openDatabase{database: database, freeFunc: freeFunc}
	return database, nil
}

func (catalog *Catalog) providerPath(kind, provider string) (string, string, error) {
	if err := checkKind(kind); err != nil {
		return "", "", err
	} else if name, err := NormalizeName(provider); err != nil {
		return "", "", err
	} else {
		return filepath.Join(catalog.root, kind, name), name, nil
	}
}

func (catalog *Catalog) symbolPath(kind, provider, symbol string) (string, string, error) {
	path, _, err := catalog.providerPath(kind, provider)
	if err != nil {
		return "", "", err
	} else if name, err := NormalizeName(symbol); err != nil {
		return "", "", err
	} else {
		return filepath.Join(path, name), name, nil
	}
}
