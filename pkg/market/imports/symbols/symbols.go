package symbols

import (
	"bytes"
	"cmp"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/BurntSushi/toml"
)

type Category string
type Origin string

type Entry struct {
	Symbol   string   `toml:"symbol" json:"symbol"`
	Name     string   `toml:"name" json:"name,omitempty"`
	Exchange string   `toml:"exchange" json:"exchange,omitempty"`
	Aliases  []string `toml:"aliases" json:"aliases,omitempty"`
	Quote    bool     `toml:"quote" json:"quote,omitempty"`
	Origin   Origin   `toml:"origin" json:"origin"`
}

type Rules struct {
	Extensions []string `toml:"extensions" json:"extensions"`
	Months     string   `toml:"months" json:"months"`
	Stopwords  []string `toml:"stopwords" json:"stopwords"`
	Suffixes   []string `toml:"suffixes" json:"suffixes"`
}

type File struct {
	Version int                  `toml:"version"`
	Rules   Rules                `toml:"rules"`
	Sources map[string][]string  `toml:"sources"`
	Updated map[string]time.Time `toml:"updated"`
	Symbols map[string][]Entry   `toml:"symbols"`
}

type Summary struct {
	Category     Category  `json:"category"`
	Count        int       `json:"count"`
	Downloadable bool      `json:"downloadable"`
	Sources      []string  `json:"sources"`
	Updated      time.Time `json:"updated"`
}

type Database struct {
	lock  sync.RWMutex
	path  string
	file  File
	index lookup
}

const (
	CategoryCurrency Category = "currency"
	CategoryMetal    Category = "metal"
	CategoryCrypto   Category = "crypto"
	CategoryFuture   Category = "future"
	CategoryCFD      Category = "cfd"
	CategoryStock    Category = "stock"
)

const (
	OriginBuiltin  Origin = "builtin"
	OriginDownload Origin = "download"
	OriginUser     Origin = "user"
)

const (
	DirectoryName = "metabox"
	FileName      = "symbols.toml"
	Version       = 1
)

var ErrInvalidCategory = errors.New("invalid symbol category")

//go:embed defaults.toml
var defaults []byte

func Categories() []Category {
	return []Category{CategoryCurrency, CategoryMetal, CategoryCrypto, CategoryFuture, CategoryCFD,
		CategoryStock}
}

func Load() (*Database, error) {
	directory, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("symbols.Load failed to find user config directory: %w", err)
	}
	result, err := internalLoad(filepath.Join(directory, DirectoryName))
	if err != nil {
		return nil, fmt.Errorf("symbols.Load failed: %w", err)
	}
	return result, nil
}

func LoadFrom(directory string) (*Database, error) {
	result, err := internalLoad(directory)
	if err != nil {
		return nil, fmt.Errorf("symbols.LoadFrom failed: %w", err)
	}
	return result, nil
}

func Defaults() (*Database, error) {
	result := &Database{}
	if err := result.reload(); err != nil {
		return nil, fmt.Errorf("symbols.Defaults failed: %w", err)
	}
	return result, nil
}

func internalLoad(directory string) (*Database, error) {
	result := &Database{path: filepath.Join(directory, FileName)}
	if err := result.reload(); err != nil {
		return nil, err
	}
	return result, nil
}

func decodeFile(data []byte) (File, error) {
	var result File
	if meta, err := toml.NewDecoder(bytes.NewReader(data)).Decode(&result); err != nil {
		return File{}, err
	} else if undecoded := meta.Undecoded(); len(undecoded) != 0 {
		return File{}, fmt.Errorf("unknown key '%v'", undecoded[0])
	}
	for name, entries := range result.Symbols {
		if !validCategory(Category(name)) {
			return File{}, fmt.Errorf("%w '%v'", ErrInvalidCategory, name)
		}
		for index, entry := range entries {
			if normalize(entry.Symbol) == "" {
				return File{}, fmt.Errorf("empty symbol in entry %v of '%v'", index+1, name)
			}
		}
	}
	if result.Sources == nil {
		result.Sources = make(map[string][]string)
	}
	if result.Updated == nil {
		result.Updated = make(map[string]time.Time)
	}
	if result.Symbols == nil {
		result.Symbols = make(map[string][]Entry)
	}
	return result, nil
}

func decodeDefaults() (File, error) {
	result, err := decodeFile(defaults)
	if err != nil {
		return File{}, fmt.Errorf("failed to parse default symbols: %w", err)
	}
	for _, entries := range result.Symbols {
		for index := range entries {
			entries[index].Origin = OriginBuiltin
		}
		sortEntries(entries)
	}
	result.Version = Version
	return result, nil
}

func validCategory(category Category) bool {
	return slices.Contains(Categories(), category)
}

func sortEntries(entries []Entry) {
	slices.SortStableFunc(entries, func(left, right Entry) int {
		return cmp.Compare(normalize(left.Symbol), normalize(right.Symbol))
	})
}

func normalize(text string) string {
	result := make([]byte, 0, len(text))
	for index := range len(text) {
		if char := text[index]; char >= 'a' && char <= 'z' {
			result = append(result, char-'a'+'A')
		} else if char >= 'A' && char <= 'Z' || char >= '0' && char <= '9' {
			result = append(result, char)
		}
	}
	return string(result)
}

func sourceKey(category Category) Category {
	switch category {
	case CategoryCurrency, CategoryMetal:
		return CategoryCurrency
	case CategoryCrypto, CategoryStock:
		return category
	}
	return ""
}

func (self *File) merge(user *File) {
	if user.Rules.Extensions != nil {
		self.Rules.Extensions = user.Rules.Extensions
	}
	if user.Rules.Months != "" {
		self.Rules.Months = user.Rules.Months
	}
	if user.Rules.Stopwords != nil {
		self.Rules.Stopwords = user.Rules.Stopwords
	}
	if user.Rules.Suffixes != nil {
		self.Rules.Suffixes = user.Rules.Suffixes
	}
	for name, sources := range user.Sources {
		self.Sources[name] = sources
	}
	for name, updated := range user.Updated {
		self.Updated[name] = updated
	}
	for name, entries := range user.Symbols {
		result, present := []Entry{}, make(map[string]bool)
		for _, entry := range entries {
			if entry.Origin == OriginBuiltin {
				continue
			} else if entry.Origin == "" {
				entry.Origin = OriginUser
			}
			if key := normalize(entry.Symbol); !present[key] {
				present[key] = true
				result = append(result, entry)
			}
		}
		for _, entry := range self.Symbols[name] {
			if !present[normalize(entry.Symbol)] {
				result = append(result, entry)
			}
		}
		sortEntries(result)
		self.Symbols[name] = result
	}
}

func (self *File) replace(category Category, downloaded []Entry) (int, int) {
	name := string(category)
	result, previous, present := []Entry{}, make(map[string]bool), make(map[string]bool)
	for _, entry := range self.Symbols[name] {
		if key := normalize(entry.Symbol); entry.Origin == OriginDownload {
			previous[key] = true
		} else {
			present[key] = true
			result = append(result, entry)
		}
	}
	added, fresh := 0, make(map[string]bool)
	for _, entry := range downloaded {
		if key := normalize(entry.Symbol); key != "" && !present[key] && !fresh[key] {
			fresh[key] = true
			entry.Origin = OriginDownload
			result = append(result, entry)
			if !previous[key] {
				added++
			}
		}
	}
	removed := 0
	for key := range previous {
		if !fresh[key] && !present[key] {
			removed++
		}
	}
	sortEntries(result)
	self.Symbols[name] = result
	return added, removed
}

func (self *Database) Path() string {
	return self.path
}

func (self *Database) Reload() error {
	self.lock.Lock()
	defer self.lock.Unlock()
	if err := self.reload(); err != nil {
		return fmt.Errorf("symbols.Reload failed: %w", err)
	}
	return nil
}

func (self *Database) Rules() Rules {
	self.lock.RLock()
	defer self.lock.RUnlock()
	return self.file.Rules
}

func (self *Database) Summary() []Summary {
	self.lock.RLock()
	defer self.lock.RUnlock()
	result := []Summary{}
	for _, category := range Categories() {
		name, key := string(category), sourceKey(category)
		sources := slices.Clone(self.file.Sources[string(key)])
		result = append(result, Summary{Category: category, Count: len(self.file.Symbols[name]),
			Downloadable: key != "" && len(sources) != 0, Sources: sources,
			Updated: self.file.Updated[name]})
	}
	return result
}

func (self *Database) Entries(category Category) ([]Entry, error) {
	if !validCategory(category) {
		return nil, fmt.Errorf("symbols.Entries failed: %w '%v'", ErrInvalidCategory, category)
	}
	self.lock.RLock()
	defer self.lock.RUnlock()
	return slices.Clone(self.file.Symbols[string(category)]), nil
}

func (self *Database) SetSources(category Category, sources []string) error {
	key := sourceKey(category)
	if key == "" {
		return fmt.Errorf("symbols.SetSources failed: %w '%v' cannot be downloaded",
			ErrInvalidCategory, category)
	}
	self.lock.Lock()
	defer self.lock.Unlock()
	self.file.Sources[string(key)] = slices.Clone(sources)
	if err := self.save(); err != nil {
		return fmt.Errorf("symbols.SetSources failed: %w", err)
	}
	return nil
}

func (self *Database) reload() error {
	file, err := decodeDefaults()
	if err != nil {
		return err
	} else if self.path == "" {
		self.apply(file)
		return nil
	}
	if data, err := os.ReadFile(self.path); errors.Is(err, os.ErrNotExist) {
		self.apply(file)
		if err = self.save(); err != nil {
			return fmt.Errorf("failed to create symbols '%v': %w", self.path, err)
		}
		return nil
	} else if err != nil {
		return fmt.Errorf("failed to read symbols '%v': %w", self.path, err)
	} else if user, err := decodeFile(data); err != nil {
		return fmt.Errorf("failed to parse symbols '%v': %w", self.path, err)
	} else {
		file.merge(&user)
	}
	self.apply(file)
	return nil
}

func (self *Database) apply(file File) {
	self.file = file
	self.index = makeLookup(&self.file)
}

func (self *Database) save() error {
	if self.path == "" {
		return nil
	}
	temporary := self.path + ".tmp"
	if err := os.MkdirAll(filepath.Dir(self.path), 0o755); err != nil {
		return fmt.Errorf("failed to create directory '%v': %w", filepath.Dir(self.path), err)
	} else if err = os.WriteFile(temporary, encodeFile(&self.file), 0o644); err != nil {
		return fmt.Errorf("failed to write file '%v': %w", temporary, err)
	} else if err = os.Rename(temporary, self.path); err != nil {
		return fmt.Errorf("failed to rename '%v' to '%v': %w", temporary, self.path, err)
	}
	return nil
}
