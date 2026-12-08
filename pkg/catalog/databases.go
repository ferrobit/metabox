package catalog

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/ferrobit/go-series"
	"orion.io/tools/metabox/pkg/app"
	"orion.io/tools/metabox/pkg/market/quote"
)

// NOTE: A folder with 'series.toml' is a database written by the program, here or on another
// computer. An import reads its records through the database library and writes them into the
// catalog like the records of a file: a symbol that exists gets them added, unless the import
// asks for a separate database.
type sourceDatabase struct {
	path       string
	name       string
	provider   string
	symbol     string
	instrument string
	timeframe  string
	data       quote.Data
	recordSize int
	version    int
	size       int64
	reason     string
}

const (
	DatabaseFormat quote.Format = "series"
	DatabaseTitle               = app.Name + " database"
	DatabaseDepth               = 6
)

func IsDatabase(path string) bool {
	info, err := os.Stat(filepath.Join(path, series.ConfigName))
	return err == nil && info.Mode().IsRegular()
}

func isDatabaseConfig(path string) bool {
	return filepath.Base(path) == series.ConfigName && IsDatabase(filepath.Dir(path))
}

// NOTE: A database chosen by itself is named by its folder, the others by their path in the
// chosen folder: the names of a plan find the same databases when the import runs.
func sourceName(base, path string) string {
	if relative, err := filepath.Rel(base, path); err == nil && relative != "." {
		return filepath.ToSlash(relative)
	}
	return filepath.Base(path)
}

func realPath(path string) string {
	if path == "" {
		return ""
	} else if result, err := filepath.Abs(path); err != nil {
		return filepath.Clean(path)
	} else if resolved, err := filepath.EvalSymlinks(result); err == nil {
		return resolved
	} else {
		return result
	}
}

func insidePath(path, root string) bool {
	return root != "" && (path == root || strings.HasPrefix(path, root+string(filepath.Separator)))
}

func folderSize(path string) int64 {
	entries, err := os.ReadDir(path)
	if err != nil {
		return 0
	}
	result := int64(0)
	for _, entry := range entries {
		if info, err := entry.Info(); err == nil && info.Mode().IsRegular() {
			result += info.Size()
		}
	}
	return result
}

// NOTE: A database of format 5 names no data type; its record size tells it.
func configData(config series.Config) (quote.Data, error) {
	if data, ok := recordData(config.RecordSize); !ok {
		return "", fmt.Errorf("records of %v bytes are neither ticks nor candles",
			config.RecordSize)
	} else if config.Type != "" && config.Type != string(data) {
		return "", fmt.Errorf("data type '%v' does not fit records of %v bytes", config.Type,
			config.RecordSize)
	} else {
		return data, nil
	}
}

func recordData(recordSize int) (quote.Data, bool) {
	switch recordSize {
	case TickSize:
		return quote.DataTicks, true
	case RateSize:
		return quote.DataCandles, true
	default:
		return "", false
	}
}

// NOTE: The provider is the one the database was written for; an older database without it is
// filed under the name of its parent folder, the provider folder of the catalog layout.
func sourceProvider(config series.Config, path string) string {
	if name, err := NormalizeName(config.Provider); err == nil {
		return name
	} else if name, err = NormalizeName(filepath.Base(filepath.Dir(path))); err != nil {
		return ""
	} else if checkKind(name) == nil || name == RemovedFolder {
		return ""
	} else {
		return name
	}
}

// NOTE: The folder of a database is its name in the catalog: '<symbol>[@<date>][.<timeframe>]'.
// A folder renamed by hand gives way to the symbol 'series.toml' was written for.
func sourceSymbol(config series.Config, path string, data quote.Data) (string, string, error) {
	name := strings.ToLower(filepath.Base(path))
	symbol, variant, timeframe := splitSymbol(name)
	if instrument, err := NormalizeSymbol(config.Symbol); err == nil &&
		!strings.EqualFold(instrument, symbol) {
		name = strings.ToLower(instrument) + variant + timeframe
	}
	if !storedPattern.MatchString(name) {
		return "", "", fmt.Errorf("name of the database '%v' is not known", filepath.Base(path))
	} else if symbol, variant, timeframe = splitSymbol(name); data != quote.DataCandles {
		return name, "", nil
	} else if timeframe == "" {
		return "", "", errors.New("timeframe of the candles is not known")
	} else {
		return symbol + variant, timeframe[1:], nil
	}
}

func baseSymbol(name string) string {
	result, _, _ := splitSymbol(name)
	return result
}

func (self *Catalog) findDatabases(ctx context.Context, root string) ([]sourceDatabase, error) {
	base, own := sourceBase(root), realPath(self.Root())
	if info, err := os.Stat(root); err != nil {
		return nil, fmt.Errorf("failed to stat '%v': %w", root, err)
	} else if !info.IsDir() && isDatabaseConfig(root) {
		return []sourceDatabase{describeSource(base, base, own)}, nil
	} else if !info.IsDir() {
		return []sourceDatabase{}, nil
	}
	result := []sourceDatabase{}
	if err := filepath.WalkDir(root, func(current string, entry fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("failed to read '%v': %w", current, err)
		} else if err = ctx.Err(); err != nil {
			return err
		} else if !entry.IsDir() {
			return nil
		} else if current != root && (strings.HasPrefix(entry.Name(), ".") ||
			entry.Name() == RemovedFolder) {
			return filepath.SkipDir
		} else if IsDatabase(current) {
			result = append(result, describeSource(base, current, own))
			return filepath.SkipDir
		} else if relative, err := filepath.Rel(root, current); err != nil {
			return fmt.Errorf("failed to resolve '%v': %w", current, err)
		} else if strings.Count(relative, string(filepath.Separator)) >= DatabaseDepth-1 {
			return filepath.SkipDir
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return result, nil
}

// NOTE: Only 'series.toml' is read here: the database is opened, and locked, when it is imported.
func describeSource(base, path, own string) sourceDatabase {
	result := sourceDatabase{path: path, name: sourceName(base, path), size: folderSize(path)}
	var config series.Config
	if insidePath(realPath(path), own) {
		result.reason = "it is a database of this data folder"
	} else if _, err := toml.DecodeFile(filepath.Join(path, series.ConfigName),
		&config); err != nil {
		result.reason = fmt.Sprintf("failed to read %v: %v", series.ConfigName, err)
	} else if result.version = config.Version; config.Version < series.OldestVersion ||
		config.Version > series.CurrentVersion {
		result.reason = fmt.Sprintf("format %v, %v reads formats %v to %v", config.Version,
			app.Name, series.OldestVersion, series.CurrentVersion)
	} else if data, err := configData(config); err != nil {
		result.reason = err.Error()
	} else if symbol, timeframe, err := sourceSymbol(config, path, data); err != nil {
		result.reason = err.Error()
	} else {
		result.data, result.recordSize, result.symbol, result.timeframe = data, config.RecordSize,
			symbol, timeframe
		result.provider, result.instrument = sourceProvider(config, path),
			strings.TrimSpace(config.Symbol)
	}
	return result
}

func (self *Catalog) openSource(path string) (series.Database, series.FreeFunc, error) {
	settings := self.Database().Open()
	settings.Log = self.log
	database, freeFunc, err := openSeries(path, series.ModeReadOnly, settings)
	if err != nil {
		return nil, freeFunc, fmt.Errorf("failed to open database '%v': %w", path, err)
	}
	return database, freeFunc, nil
}

func (self *planBuilder) addDatabase(source sourceDatabase) {
	self.plan.Databases, self.plan.Size = self.plan.Databases+1, self.plan.Size+source.size
	provider := self.plan.Provider
	if source.reason != "" {
		self.skip(source.name, source.size, source.reason)
		return
	} else if provider == "" {
		if provider = source.provider; provider == "" {
			self.skip(source.name, source.size, "provider of the database is not known")
			return
		}
	}
	key := "\x00" + string(DatabaseFormat) + "\x00" + provider + "\x00" + source.symbol + "\x00" +
		source.timeframe
	index, ok := self.groups[key]
	if !ok {
		index = len(self.plan.Groups)
		self.groups[key] = index
		group := PlanGroup{Provider: provider, Symbol: SpellSymbol(self.words, source.symbol),
			Score: DecoderScore, Format: DatabaseFormat, Title: DatabaseTitle, Data: source.data,
			Version: quote.Version(fmt.Sprintf("v%v", source.version)), Files: []PlanFile{},
			Timeframe: source.timeframe}
		if self.words != nil {
			if found := self.words.Classify(baseSymbol(source.symbol)); len(found) != 0 {
				group.Category = found[0].Category
			}
		}
		if target, err := self.target(group.Symbol, group); err == nil {
			group.Target, group.Exists = MatchSymbol(self.stored(provider),
				SpellSymbol(self.words, strings.ToLower(target)))
		}
		self.plan.Groups = append(self.plan.Groups, group)
	}
	group := &self.plan.Groups[index]
	group.Files = append(group.Files, PlanFile{Path: source.name, Size: source.size})
	group.Size += source.size
}

// NOTE: An automatic import takes every database it finds; an import of a plan takes the
// databases of its groups, under the names the user has left or typed.
func (self *importRun) copyDatabases(ctx context.Context, root string) error {
	if !self.auto && !self.databases {
		return nil
	}
	sources, err := self.catalog.findDatabases(ctx, root)
	if err != nil {
		return fmt.Errorf("failed to find databases: %w", err)
	}
	slices.SortStableFunc(sources, func(left, right sourceDatabase) int {
		return compareSymbolOrder(self.databaseSymbol(left), self.databaseSymbol(right))
	})
	for _, source := range sources {
		task, ok := self.tasks[source.name]
		if err := ctx.Err(); err != nil {
			return err
		} else if self.auto {
			task = importTask{symbol: source.symbol, database: true}
		} else if !ok || !task.database {
			continue
		}
		self.job.begin(source.name, self.auto)
		if source.reason != "" {
			self.job.skip(source.name, source.reason)
			continue
		} else if task.provider == "" {
			task.provider = self.provider
		}
		if task.provider == "" {
			if task.provider = source.provider; task.provider == "" {
				self.job.skip(source.name, "provider of the database is not known")
				continue
			}
		}
		self.job.enterDatabase(task.provider, self.catalog.SymbolName(task.symbol), source.data)
		symbol, count, err := self.importDatabase(ctx, task, source)
		if errors.Is(err, context.Canceled) {
			return err
		}
		self.job.finish(source.name, task.provider, symbol, source.data, count, err)
	}
	return nil
}

// NOTE: Databases are imported in the order of their symbols, like files; a database that cannot
// be read stands at the name of its folder.
func (self *importRun) databaseSymbol(source sourceDatabase) string {
	result := source.symbol
	if task, ok := self.tasks[source.name]; ok {
		result = task.symbol
	} else if result == "" {
		return filepath.Base(source.path)
	}
	if source.timeframe == "" {
		return result
	}
	return result + "." + source.timeframe
}

// NOTE: The symbol a database is written for stays, unless the user has typed another one.
func (self *importRun) importDatabase(ctx context.Context, task importTask,
	source sourceDatabase) (string, int, error) {
	name, instrument := task.symbol, source.instrument
	if !strings.EqualFold(baseSymbol(name), baseSymbol(source.symbol)) || instrument == "" {
		instrument = self.catalog.SymbolName(baseSymbol(name))
	}
	var err error
	if source.data == quote.DataCandles {
		if name, err = RatesName(name, source.timeframe); err != nil {
			return task.symbol, 0, fmt.Errorf("failed to name candles of '%v': %w", name, err)
		}
	}
	if name, err = self.target(task.provider, name); err != nil {
		return task.symbol, 0, err
	}
	database, freeFunc, err := self.catalog.openSource(source.path)
	defer freeFunc()
	if err != nil {
		return name, 0, err
	}
	self.job.enterDatabase(task.provider, name, source.data)
	key, result := uint64(0), 0
	for {
		if err := ctx.Err(); err != nil {
			return name, result, err
		}
		buffer, err := self.ring.take(ctx)
		if err != nil {
			return name, result, err
		}
		target := buffer.records(source.recordSize, ImportBatch)
		count, err := database.Read(key, target)
		if err != nil || count == 0 {
			self.ring.release(buffer)
		}
		if err != nil {
			return name, result, fmt.Errorf("failed to read records after %v: %w", result, err)
		} else if count == 0 {
			break
		}
		data := target.Data()[:count*source.recordSize]
		key = binary.NativeEndian.Uint64(data[(count-1)*source.recordSize:]) + 1
		if err = self.send(task.provider, name, instrument, source.recordSize, buffer,
			buffer.records(source.recordSize, count)); err != nil {
			return name, result, fmt.Errorf("failed to write records after %v: %w", result, err)
		}
		self.job.advance(count)
		self.job.addBytes(len(data))
		if result += count; count < target.Count() {
			break
		}
	}
	if result == 0 {
		return name, 0, errors.New("database has no records")
	}
	return name, result, nil
}
