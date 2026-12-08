package catalog

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ferrobit/go-series"
	"orion.io/tools/metabox/pkg/config"
	"orion.io/tools/metabox/pkg/log"
	"orion.io/tools/metabox/pkg/market/bars"
	"orion.io/tools/metabox/pkg/market/import/symbols"
	"orion.io/tools/metabox/pkg/market/quote"
)

type Catalog struct {
	mutex          sync.Mutex
	running        sync.WaitGroup
	root           string
	directory      string
	log            log.Logger
	settings       config.Database
	dictionary     *symbols.Database
	databases      map[string]*openDatabase
	idle           time.Duration
	sweeper        *time.Timer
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
	Name      string       `json:"name"`
	Data      quote.Data   `json:"data"`
	Timeframe string       `json:"timeframe"`
	First     uint64       `json:"first"`
	Count     int64        `json:"count"`
	Intervals []string     `json:"intervals"`
	Database  DatabaseInfo `json:"database"`
}

// NOTE: The numbers come from the headers of the data files and are approximate while the
// database is written.
type DatabaseInfo struct {
	Path             string    `json:"path"`
	UUID             string    `json:"uuid"`
	Version          int       `json:"version"`
	Type             string    `json:"type"`
	Filter           int       `json:"filter"`
	Compression      string    `json:"compression"`
	CompressionLevel string    `json:"compressionLevel"`
	RecordSize       int       `json:"recordSize"`
	Files            int       `json:"files"`
	Packed           int       `json:"packed"`
	Records          int64     `json:"records"`
	DataSize         int64     `json:"dataSize"`
	FileSize         int64     `json:"fileSize"`
	DiskSize         int64     `json:"diskSize"`
	Modified         time.Time `json:"modified"`
}

// NOTE: `users` counts the reads that run now; `keep` tells that a chart reads the database, so it
// stays open until nobody has read it for `idle`. A dropped database is closed by its last user;
// `closed` tells a writer that waits for its lock.
type openDatabase struct {
	database series.Database
	freeFunc series.FreeFunc
	closed   chan struct{}
	users    int
	keep     bool
	dropped  bool
	used     time.Time
}

const (
	KindRealtime = "realtime"
	KindTest     = "test"
)

// NOTE: A database is named '<symbol>[@<import date>[-<number>]][.<timeframe>]'.
const (
	VariantSeparator = "@"
	VariantFormat    = "20060102"
	MaxVariants      = 999
	symbolExpression = `[a-z0-9][a-z0-9._-]{0,63}(@[0-9]{8}(-[0-9]{1,3})?(\.[a-z0-9]{1,8})?)?`
)

var ErrInvalidName = errors.New("invalid name")

var namePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)
var storedPattern = regexp.MustCompile(`^` + symbolExpression + `$`)
var symbolPattern = regexp.MustCompile(`(?i)^` + symbolExpression + `$`)

// NOTE: The memory limit of go-series is one for the whole process: the catalog sets it, since it
// opens the databases.
func NewCatalog(root string) *Catalog {
	series.SetMemoryLimit(config.DefaultDatabaseMemory())
	return &Catalog{root: root, log: log.NilLogger{}, settings: config.DefaultDatabase(),
		databases: make(map[string]*openDatabase), idle: config.DefaultDatabaseIdle(),
		jobs: make(map[int]*Job)}
}

func NormalizeName(name string) (string, error) {
	result := strings.ToLower(strings.TrimSpace(name))
	if !namePattern.MatchString(result) {
		return "", fmt.Errorf("%w '%v'", ErrInvalidName, name)
	}
	return result, nil
}

// NOTE: A symbol keeps the letters the symbol dictionary spells it with. Only the path of its
// database is written in lower case.
func NormalizeSymbol(name string) (string, error) {
	result := strings.TrimSpace(name)
	if !symbolPattern.MatchString(result) {
		return "", fmt.Errorf("%w '%v'", ErrInvalidName, name)
	}
	return result, nil
}

func MatchSymbol(names []string, name string) (string, bool) {
	if slices.Contains(names, name) {
		return name, true
	}
	for _, other := range names {
		if strings.EqualFold(other, name) {
			return other, true
		}
	}
	return name, false
}

// NOTE: The import date ('EURUSD@20261127') and the timeframe of candles ('EURUSD.m1') are not
// parts of the dictionary symbol. A symbol the dictionary does not know is written in upper
// case, as tickers usually are.
func SpellSymbol(dictionary *symbols.Database, name string) string {
	if dictionary == nil {
		return name
	}
	base, variant, timeframe := splitSymbol(name)
	if spelled, ok := dictionary.Spell(base); ok {
		return spelled + variant + strings.ToLower(timeframe)
	} else {
		return strings.ToUpper(base) + variant + strings.ToLower(timeframe)
	}
}

// NOTE: A separate database of a symbol is marked by the date of its import; the second one of
// the same day gets a number.
func VariantName(name string, moment time.Time, number int) string {
	base, _, timeframe := splitSymbol(name)
	if result := base + VariantSeparator + moment.Format(VariantFormat); number > 1 {
		return fmt.Sprintf("%v-%v%v", result, number, timeframe)
	} else {
		return result + timeframe
	}
}

func splitSymbol(name string) (string, string, string) {
	timeframe := ""
	if index := strings.LastIndexByte(name, '.'); index > 0 {
		if _, err := bars.Parse(strings.ToLower(name[index+1:])); err == nil {
			name, timeframe = name[:index], name[index:]
		}
	}
	if index := strings.Index(name, VariantSeparator); index > 0 {
		return name[:index], name[index:], timeframe
	}
	return name, "", timeframe
}

// NOTE: Symbols are listed in alphabetical order without regard to case. The databases of one
// symbol go together: the default one first, then the separate ones by the date of the import;
// ticks go before candles, candles by the length of the timeframe.
func CompareSymbols(left, right string) int {
	leftBase, leftVariant, leftTimeframe := splitSymbol(left)
	rightBase, rightVariant, rightTimeframe := splitSymbol(right)
	leftDate, leftNumber := splitVariant(leftVariant)
	rightDate, rightNumber := splitVariant(rightVariant)
	if result := compareText(leftBase, rightBase); result != 0 {
		return result
	} else if result = compareText(leftDate, rightDate); result != 0 {
		return result
	} else if result = cmp.Compare(leftNumber, rightNumber); result != 0 {
		return result
	} else if result = cmp.Compare(timeframeLength(leftTimeframe),
		timeframeLength(rightTimeframe)); result != 0 {
		return result
	}
	return strings.Compare(left, right)
}

// NOTE: A file, a group or a database without a symbol goes after all symbols.
func compareSymbolOrder(left, right string) int {
	if left != "" && right == "" {
		return -1
	} else if left == "" && right != "" {
		return 1
	}
	return CompareSymbols(left, right)
}

func splitVariant(variant string) (string, int) {
	if index := strings.LastIndexByte(variant, '-'); index > 0 {
		if number, err := strconv.Atoi(variant[index+1:]); err == nil {
			return variant[:index], number
		}
	}
	return variant, 1
}

func timeframeLength(timeframe string) int64 {
	if result, err := bars.Parse(strings.ToLower(strings.TrimPrefix(timeframe, "."))); err == nil {
		return result
	}
	return 0
}

func compareText(left, right string) int {
	for index := range min(len(left), len(right)) {
		if result := cmp.Compare(upperByte(left[index]), upperByte(right[index])); result != 0 {
			return result
		}
	}
	return cmp.Compare(len(left), len(right))
}

func upperByte(value byte) byte {
	if value >= 'a' && value <= 'z' {
		return value - 'a' + 'A'
	}
	return value
}

func makeDatabaseInfo(config series.Config, status series.Status) DatabaseInfo {
	return DatabaseInfo{Path: status.Path, UUID: config.UUID, Version: config.Version,
		Type: config.Type, Filter: config.Filter, Compression: config.Compression,
		CompressionLevel: config.CompressionLevel, RecordSize: config.RecordSize,
		Files: status.Files, Packed: status.Packed,
		Records: status.Records, DataSize: status.DataSize, FileSize: status.FileSize,
		DiskSize: status.DiskSize, Modified: status.Modified}
}

func checkKind(kind string) error {
	if kind != KindTest && kind != KindRealtime {
		return fmt.Errorf("%w: unknown kind '%v'", ErrInvalidName, kind)
	}
	return nil
}

func listDirectories(path string, pattern *regexp.Regexp) ([]string, error) {
	entries, err := os.ReadDir(path)
	if errors.Is(err, os.ErrNotExist) {
		return []string{}, nil
	} else if err != nil {
		return nil, fmt.Errorf("failed to read directory '%v': %w", path, err)
	}
	result := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() && pattern.MatchString(entry.Name()) {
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
	if self.sweeper != nil {
		self.sweeper.Stop()
		self.sweeper = nil
	}
	for path, opened := range self.databases {
		self.dropDatabase(path, opened)
	}
}

func (self *Catalog) Root() string {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	return self.root
}

func (self *Catalog) Directory() string {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	return self.directory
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
	for path, opened := range self.databases {
		self.dropDatabase(path, opened)
	}
	self.root = root
	return nil
}

func (self *Catalog) SetDictionary(dictionary *symbols.Database) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.dictionary = dictionary
}

// NOTE: A database lives in a lower case folder; its symbol is spelled by the dictionary.
func (self *Catalog) SymbolName(name string) string {
	self.mutex.Lock()
	dictionary := self.dictionary
	self.mutex.Unlock()
	return SpellSymbol(dictionary, strings.ToLower(name))
}

func (self *Catalog) symbolNames(path string) ([]string, error) {
	result, err := listDirectories(path, storedPattern)
	if err != nil {
		return nil, err
	}
	for index, name := range result {
		result[index] = self.SymbolName(name)
	}
	slices.SortFunc(result, CompareSymbols)
	return result, nil
}

func (self *Catalog) Database() config.Database {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	return self.settings.Clone()
}

func (self *Catalog) SetDatabase(directory string, database config.Database) error {
	if err := database.Validate(); err != nil {
		return fmt.Errorf("catalog.SetDatabase failed: %w: %w", ErrInvalidName, err)
	}
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.directory, self.settings = directory, database.Clone()
	return nil
}

func (self *Catalog) SetLog(logger log.Logger) {
	// NOTE: Call it before the catalog is used: databases take the logger without the mutex.
	if self.log = logger; logger == nil {
		self.log = log.NilLogger{}
	}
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
	self.settings = database.Clone()
	return nil
}

func (self *Catalog) Providers(kind string) ([]Provider, error) {
	if err := checkKind(kind); err != nil {
		return nil, fmt.Errorf("catalog.Providers failed: %w", err)
	}
	root := self.Root()
	names, err := listDirectories(filepath.Join(root, kind), namePattern)
	if err != nil {
		return nil, fmt.Errorf("catalog.Providers failed to list providers: %w", err)
	}
	result := make([]Provider, 0, len(names))
	for _, name := range names {
		if symbols, err := self.symbolNames(filepath.Join(root, kind, name)); err != nil {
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
	database, freeFunc, err := self.open(kind, provider, symbol, true)
	defer freeFunc()
	if err != nil {
		return 0, fmt.Errorf("catalog.ReadQuotes failed: %w", err)
	}
	count, err := database.Read(from, series.MakeSlice(target))
	if err != nil {
		return count, fmt.Errorf("catalog.ReadQuotes failed to read '%v': %w", symbol, err)
	}
	return count, nil
}

func (self *Catalog) ReadRates(kind, provider, symbol string, from uint64,
	target []quote.MqlRate) (int, error) {
	database, freeFunc, err := self.open(kind, provider, symbol, true)
	defer freeFunc()
	if err != nil {
		return 0, fmt.Errorf("catalog.ReadRates failed: %w", err)
	}
	count, err := database.Read(from, series.MakeSlice(target))
	if err != nil {
		return count, fmt.Errorf("catalog.ReadRates failed to read '%v': %w", symbol, err)
	}
	return count, nil
}

func (self *Catalog) SymbolInfo(kind, provider, symbol string) (SymbolInfo, error) {
	database, freeFunc, err := self.open(kind, provider, symbol, false)
	defer freeFunc()
	if err != nil {
		return SymbolInfo{}, fmt.Errorf("catalog.SymbolInfo failed: %w", err)
	}
	_, name, _ := self.symbolPath(kind, provider, symbol)
	if result, err := readInfo(database, self.SymbolName(name)); err != nil {
		return SymbolInfo{}, fmt.Errorf("catalog.SymbolInfo failed: %w", err)
	} else if status, err := database.Status(); err != nil {
		return SymbolInfo{}, fmt.Errorf("catalog.SymbolInfo failed to read status of '%v': %w",
			name, err)
	} else {
		result.Count, result.Database = status.Records, makeDatabaseInfo(database.Config(), status)
		return result, nil
	}
}

func (self *Catalog) SymbolFolder(kind, provider, symbol string) (string, error) {
	if path, _, err := self.symbolPath(kind, provider, symbol); err != nil {
		return "", fmt.Errorf("catalog.SymbolFolder failed: %w", err)
	} else if info, err := os.Stat(path); err != nil {
		return "", fmt.Errorf("catalog.SymbolFolder failed to find '%v': %w", path, err)
	} else if !info.IsDir() {
		return "", fmt.Errorf("catalog.SymbolFolder failed: %w: path '%v' is not a directory",
			ErrInvalidName, path)
	} else {
		return path, nil
	}
}

// NOTE: The returned FreeFunc ends the read. A database read for a chart (`keep`) stays open
// for the next reads and is closed when nobody has read it for `idle`; any other database is
// closed by its last reader at once.
func (self *Catalog) open(kind, provider, symbol string, keep bool) (series.Database,
	series.FreeFunc, error) {
	path, _, err := self.symbolPath(kind, provider, symbol)
	if err != nil {
		return nil, series.NilFreeFunc, fmt.Errorf("failed to resolve symbol path: %w", err)
	}
	self.mutex.Lock()
	defer self.mutex.Unlock()
	opened, ok := self.databases[path]
	if !ok {
		if version, old := obsolete(path); old {
			return nil, series.NilFreeFunc, fmt.Errorf("symbol '%v': %w (%v), import its files again",
				symbol, ErrObsolete, version)
		}
		database, freeFunc, err := openSeries(path, series.ModeReadOnly,
			self.describe(self.settings.Open(), provider, symbol))
		if err != nil {
			freeFunc()
			return nil, series.NilFreeFunc, fmt.Errorf("failed to open symbol '%v': %w", path, err)
		} else if _, err = configData(database.Config()); err != nil {
			freeFunc()
			return nil, series.NilFreeFunc, fmt.Errorf("failed to check symbol '%v': %w", path, err)
		}
		opened = &openDatabase{database: database, freeFunc: freeFunc,
			closed: make(chan struct{})}
		self.databases[path] = opened
	}
	opened.users++
	opened.keep = opened.keep || keep
	return opened.database, func() { self.leaveDatabase(path, opened) }, nil
}

func (self *Catalog) leaveDatabase(path string, opened *openDatabase) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if opened.users--; opened.users > 0 {
		return
	} else if opened.used = time.Now(); opened.dropped {
		opened.close()
	} else if !opened.keep {
		self.dropDatabase(path, opened)
	} else {
		self.planSweep()
	}
}

// NOTE: The mutex is held. A database that is read now is closed by its last reader.
func (self *Catalog) dropDatabase(path string, opened *openDatabase) {
	if self.databases[path] == opened {
		delete(self.databases, path)
	}
	if opened.dropped = true; opened.users == 0 {
		opened.close()
	}
}

// NOTE: The mutex is held.
func (self *Catalog) planSweep() {
	if self.sweeper == nil && len(self.databases) != 0 {
		self.sweeper = time.AfterFunc(self.idle, self.sweepDatabases)
	}
}

func (self *Catalog) sweepDatabases() {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.sweeper = nil
	now := time.Now()
	for path, opened := range self.databases {
		if opened.users == 0 && now.Sub(opened.used) >= self.idle {
			self.dropDatabase(path, opened)
		}
	}
	self.planSweep()
}

func (self *openDatabase) close() {
	self.freeFunc()
	close(self.closed)
}

func (self *Catalog) describe(settings series.Config, provider, symbol string) series.Config {
	if name, err := NormalizeName(provider); err == nil {
		provider = name
	}
	// NOTE: The symbol keeps the letter case it was recognized with; only the folder is lowercase.
	settings.Provider, settings.Symbol, settings.Log = provider, strings.TrimSpace(symbol), self.log
	return settings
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
	} else if name, err := NormalizeSymbol(symbol); err != nil {
		return "", "", err
	} else {
		name = strings.ToLower(name)
		return filepath.Join(path, name), name, nil
	}
}

// NOTE: Data of an existing symbol is merged into its database, unless the import asks for a
// separate one.
func (self *Catalog) targetName(kind, provider, name string, separate bool,
	moment time.Time) (string, error) {
	path, name, err := self.symbolPath(kind, provider, name)
	if err != nil {
		return "", err
	} else if _, err = os.Stat(path); !separate || errors.Is(err, os.ErrNotExist) {
		return name, nil
	}
	for index := range MaxVariants {
		result := VariantName(name, moment, index+1)
		if path, _, err = self.symbolPath(kind, provider, result); err != nil {
			return "", err
		} else if _, err = os.Stat(path); errors.Is(err, os.ErrNotExist) {
			return result, nil
		}
	}
	return "", fmt.Errorf("too many separate databases of '%v' (%v)", name, MaxVariants)
}
