package catalog

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/ferrobit/go-series"
	"orion.io/tools/metabox/pkg/app"
	"orion.io/tools/metabox/pkg/config"
	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/import/symbols"
	"orion.io/tools/metabox/pkg/market/import/walker"
	"orion.io/tools/metabox/pkg/market/quote"
)

type ImportGroup struct {
	Provider string        `json:"provider"`
	Symbol   string        `json:"symbol"`
	Format   quote.Format  `json:"format"`
	Version  quote.Version `json:"version"`
	Files    []string      `json:"files"`
}

type ImportRequest struct {
	Kind     string           `json:"kind"`
	Provider string           `json:"provider"`
	Root     string           `json:"root"`
	Auto     bool             `json:"auto"`
	Separate bool             `json:"separate"`
	Groups   []ImportGroup    `json:"groups"`
	Database *config.Database `json:"database"`
}

// NOTE: What an import has filed into one database: the provider and the symbol it has decided on,
// the format it has recognized and the numbers of files and records.
type JobEntry struct {
	Provider string       `json:"provider"`
	Symbol   string       `json:"symbol"`
	Format   quote.Format `json:"format"`
	Title    string       `json:"title"`
	Data     quote.Data   `json:"data"`
	Files    int          `json:"files"`
	Failed   int          `json:"failed"`
	Records  int64        `json:"records"`
}

// NOTE: `Active` is the entry of the file that is read now: its records are those of this file so
// far, its symbol is empty between two files.
type JobStatus struct {
	ID        int             `json:"id"`
	State     string          `json:"state"`
	Kind      string          `json:"kind"`
	Provider  string          `json:"provider"`
	Files     int             `json:"files"`
	Done      int             `json:"done"`
	Failed    int             `json:"failed"`
	Skipped   int             `json:"skipped"`
	Bytes     int64           `json:"bytes"`
	Ticks     int64           `json:"ticks"`
	Candles   int64           `json:"candles"`
	Current   string          `json:"current"`
	Active    JobEntry        `json:"active"`
	Entries   []JobEntry      `json:"entries"`
	Providers []string        `json:"providers"`
	Symbols   []string        `json:"symbols"`
	Errors    []string        `json:"errors"`
	Ignored   []string        `json:"ignored"`
	Replaced  []string        `json:"replaced"`
	Download  *DownloadStatus `json:"download,omitempty"`
	Error     string          `json:"error,omitempty"`
	Started   time.Time       `json:"started"`
	Finished  time.Time       `json:"finished"`
}

type Job struct {
	mutex  sync.Mutex
	status JobStatus
	cancel context.CancelFunc
}

type importTask struct {
	provider   string
	symbol     string
	instrument string
	importer   imports.Importer
	database   bool
}

type importRun struct {
	catalog    *Catalog
	job        *Job
	kind       string
	provider   string
	auto       bool
	separate   bool
	started    time.Time
	targets    map[string]string
	factory    *imports.Factory
	dictionary *symbols.Database
	tasks      map[string]importTask
	databases  bool
	database   config.Database
	ring       *importRing
	pipe       *importPipe
	acceptFunc func(path string) bool
	symbol     string
}

type countingReader struct {
	reader io.Reader
	job    *Job
}

const (
	JobRunning    = "running"
	JobDone       = "done"
	JobFailed     = "failed"
	JobCancelled  = "cancelled"
	MaxJobErrors  = 100
	MaxJobEntries = 500
)

var ErrBusy = errors.New("import is already running")

func (self *Catalog) StartImport(request ImportRequest, factory *imports.Factory,
	dictionary *symbols.Database) (JobStatus, error) {
	result, err := self.internalStartImport(request, factory, dictionary)
	if err != nil {
		return JobStatus{}, fmt.Errorf("catalog.StartImport failed: %w", err)
	}
	return result, nil
}

func (self *Catalog) internalStartImport(request ImportRequest, factory *imports.Factory,
	dictionary *symbols.Database) (JobStatus, error) {
	provider, err := self.importProvider(request.Kind, request.Provider)
	if err != nil {
		return JobStatus{}, err
	} else if !filepath.IsAbs(request.Root) {
		return JobStatus{}, fmt.Errorf("%w: path '%v' is not absolute", ErrInvalidName,
			request.Root)
	}
	tasks, database := map[string]importTask{}, self.Database()
	if request.Database != nil {
		database = *request.Database
		if err = database.Validate(); err != nil {
			return JobStatus{}, fmt.Errorf("%w: %w", ErrInvalidName, err)
		}
	}
	if request.Auto && len(request.Groups) != 0 {
		return JobStatus{}, fmt.Errorf("%w: automatic import takes no groups", ErrInvalidName)
	} else if !request.Auto {
		if tasks, err = makeTasks(request.Groups, factory); err != nil {
			return JobStatus{}, err
		}
	}
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if self.benchmark != nil && self.benchmark.Status().State == JobRunning {
		return JobStatus{}, ErrBenchmarkBusy
	}
	for _, job := range self.jobs {
		if job.Status().State == JobRunning {
			return JobStatus{}, ErrBusy
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	self.jobIndex++
	job := &Job{cancel: cancel, status: JobStatus{ID: self.jobIndex, State: JobRunning,
		Kind: request.Kind, Provider: provider, Files: len(tasks), Providers: []string{},
		Symbols: []string{}, Errors: []string{}, Ignored: []string{}, Replaced: []string{},
		Entries: []JobEntry{}, Started: time.Now().UTC()}}
	self.jobs[job.status.ID] = job
	run := &importRun{catalog: self, job: job, kind: request.Kind, provider: provider,
		auto: request.Auto, separate: request.Separate, started: time.Now(),
		targets: make(map[string]string), factory: factory, dictionary: dictionary, tasks: tasks,
		databases: hasDatabases(tasks), database: database, ring: makeImportRing()}
	self.running.Add(1)
	go func() {
		defer self.running.Done()
		run.run(ctx, filepath.Clean(request.Root))
	}()
	return job.Status(), nil
}

func (self *Catalog) JobStatus(id int) (JobStatus, error) {
	self.mutex.Lock()
	job, ok := self.jobs[id]
	self.mutex.Unlock()
	if !ok {
		return JobStatus{}, fmt.Errorf("catalog.JobStatus failed: job %v %w", id, os.ErrNotExist)
	}
	return job.Status(), nil
}

func (self *Catalog) CancelJob(id int) (JobStatus, error) {
	self.mutex.Lock()
	job, ok := self.jobs[id]
	self.mutex.Unlock()
	if !ok {
		return JobStatus{}, fmt.Errorf("catalog.CancelJob failed: job %v %w", id, os.ErrNotExist)
	}
	job.cancel()
	return job.Status(), nil
}

func (self *Catalog) cancelJobs() {
	self.mutex.Lock()
	for _, job := range self.jobs {
		job.cancel()
	}
	if self.benchmark != nil {
		self.benchmark.cancel()
	}
	self.mutex.Unlock()
	self.running.Wait()
}

// NOTE: An import without a provider files every symbol under the provider of its file format.
func (self *Catalog) importProvider(kind, provider string) (string, error) {
	if provider == "" {
		return "", checkKind(kind)
	}
	_, name, err := self.providerSymbols(kind, provider)
	return name, err
}

func (self *Catalog) openWriter(kind, provider, symbol, instrument string, recordSize int,
	database config.Database) (series.Database, series.FreeFunc, error) {
	path, _, err := self.symbolPath(kind, provider, symbol)
	if err != nil {
		return nil, series.NilFreeFunc, fmt.Errorf("failed to resolve symbol path: %w", err)
	}
	// NOTE: A reader holds the lock of the database: the writer waits until its read ends.
	self.mutex.Lock()
	opened, ok := self.databases[path]
	if ok {
		self.dropDatabase(path, opened)
	}
	self.mutex.Unlock()
	if ok {
		<-opened.closed
	}
	mode, settings := series.ModeReadWrite, database.Open()
	if _, err = os.Stat(path); errors.Is(err, os.ErrNotExist) {
		data, _ := recordData(recordSize)
		mode, settings = mode|series.ModeCreate|series.ModeExclusive, database.Create(data,
			recordSize)
		if err = os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, series.NilFreeFunc, fmt.Errorf("failed to create provider of '%v': %w",
				path, err)
		}
	}
	result, freeFunc, err := openSeries(path, mode, self.describe(settings, provider, instrument))
	if err != nil {
		return nil, freeFunc, fmt.Errorf("failed to open symbol '%v': %w", path, err)
	} else if _, err = configData(result.Config()); err != nil {
		return nil, freeFunc, fmt.Errorf("failed to check symbol '%v': %w", path, err)
	}
	return result, freeFunc, nil
}

func makeTasks(groups []ImportGroup, factory *imports.Factory) (map[string]importTask, error) {
	result := make(map[string]importTask)
	for index, group := range groups {
		symbol, err := NormalizeSymbol(group.Symbol)
		if err != nil {
			return nil, fmt.Errorf("failed to check group %v: %w", index+1, err)
		}
		provider := ""
		if group.Provider != "" {
			if provider, err = NormalizeName(group.Provider); err != nil {
				return nil, fmt.Errorf("failed to check provider of group %v: %w", index+1, err)
			}
		}
		var importer imports.Importer
		if group.Format != DatabaseFormat {
			if importer, err = factory.Find(group.Format, group.Version); err != nil {
				return nil, fmt.Errorf("failed to find importer of group %v: %w: %w", index+1,
					ErrInvalidName, err)
			}
		}
		for _, file := range group.Files {
			if _, ok := result[file]; ok {
				return nil, fmt.Errorf("%w: file '%v' is in several groups", ErrInvalidName, file)
			}
			result[file] = importTask{provider: provider, symbol: symbol,
				instrument: group.Symbol, importer: importer, database: importer == nil}
		}
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("%w: nothing to import", ErrInvalidName)
	}
	return result, nil
}

func hasDatabases(tasks map[string]importTask) bool {
	for _, task := range tasks {
		if task.database {
			return true
		}
	}
	return false
}

func (self *Job) Status() JobStatus {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	result := self.status
	result.Symbols, result.Errors = slices.Clone(result.Symbols), slices.Clone(result.Errors)
	result.Ignored, result.Providers = slices.Clone(result.Ignored), slices.Clone(result.Providers)
	result.Entries, result.Replaced = slices.Clone(result.Entries), slices.Clone(result.Replaced)
	if result.Download != nil {
		status := *result.Download
		status.Active = slices.Clone(status.Active)
		status.measure(time.Now())
		result.Download = &status
	}
	return result
}

func (self *Job) begin(name string, auto bool) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if self.status.Current = name; auto {
		self.status.Files++
	}
}

func (self *Job) enter(provider, symbol string, importer imports.Importer) {
	info := importer.Info()
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.status.Active = JobEntry{Provider: provider, Symbol: symbol, Format: info.Format,
		Title: info.Title, Data: imports.DataOf(importer)}
}

func (self *Job) enterDatabase(provider, symbol string, data quote.Data) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.status.Active = JobEntry{Provider: provider, Symbol: symbol, Format: DatabaseFormat,
		Title: DatabaseTitle, Data: data}
}

func (self *Job) advance(count int) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.status.Active.Records += int64(count)
}

func (self *Job) replace(provider, name, moved string) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if len(self.status.Replaced) < MaxJobErrors {
		self.status.Replaced = append(self.status.Replaced,
			fmt.Sprintf("%v of %v: old database moved to %v", name, provider, moved))
	}
}

func (self *Job) skip(name, reason string) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.status.Done++
	if self.status.Skipped++; len(self.status.Ignored) < MaxJobErrors {
		self.status.Ignored = append(self.status.Ignored, fmt.Sprintf("%v: %v", name, reason))
	}
}

func (self *Job) addBytes(count int) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.status.Bytes += int64(count)
}

func (self *Job) finish(name, provider, symbol string, data quote.Data, count int, err error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if self.status.Done++; data == quote.DataCandles {
		self.status.Candles += int64(count)
	} else {
		self.status.Ticks += int64(count)
	}
	if count != 0 && !slices.Contains(self.status.Symbols, symbol) {
		self.status.Symbols = append(self.status.Symbols, symbol)
	}
	if count != 0 && !slices.Contains(self.status.Providers, provider) {
		self.status.Providers = append(self.status.Providers, provider)
	}
	entry := self.status.Active
	entry.Provider, entry.Symbol, entry.Records, self.status.Active = provider, symbol, 0, JobEntry{}
	index := slices.IndexFunc(self.status.Entries, func(item JobEntry) bool {
		return item.Provider == entry.Provider && item.Symbol == entry.Symbol &&
			item.Format == entry.Format
	})
	if index < 0 && len(self.status.Entries) < MaxJobEntries {
		index, self.status.Entries = len(self.status.Entries), append(self.status.Entries, entry)
	}
	if index >= 0 {
		self.status.Entries[index].Files++
		self.status.Entries[index].Records += int64(count)
	}
	if index >= 0 && err != nil {
		self.status.Entries[index].Failed++
	}
	if err != nil {
		if self.status.Failed++; len(self.status.Errors) < MaxJobErrors {
			self.status.Errors = append(self.status.Errors, fmt.Sprintf("%v: %v", name, err))
		}
	}
}

func (self *Job) fail(name string, err error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if self.status.Failed++; len(self.status.Errors) < MaxJobErrors {
		self.status.Errors = append(self.status.Errors, fmt.Sprintf("%v: %v", name, err))
	}
}

func (self *Job) end(err error) {
	app.ReleaseMemory()
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.status.Current, self.status.Finished = "", time.Now().UTC()
	self.status.Active = JobEntry{}
	if errors.Is(err, context.Canceled) {
		self.status.State = JobCancelled
	} else if err != nil {
		self.status.State, self.status.Error = JobFailed, err.Error()
	} else {
		self.status.State = JobDone
	}
}

func (self *importRun) run(ctx context.Context, root string) {
	err := self.copyDatabases(ctx, root)
	if err == nil && !isDatabaseConfig(root) {
		err = self.walk(ctx, root)
	}
	self.closePipe()
	self.job.end(err)
}

// NOTE: The files of a database are read through the database library, never as files.
func (self *importRun) walk(ctx context.Context, root string) error {
	base := sourceBase(root)
	return walker.WalkOrdered(root, func(file *walker.File) error {
		if err := ctx.Err(); err != nil {
			return err
		} else if self.acceptFunc != nil && !self.acceptFunc(file.Path) {
			return nil
		}
		task, ok := self.tasks[file.Path]
		if self.auto {
			self.job.begin(file.Path, true)
			if task, ok = self.detect(file, sourcePath(base, file.Path)); !ok {
				return nil
			}
		} else if !ok || task.database {
			return nil
		} else {
			self.job.begin(file.Path, false)
		}
		if provider, err := self.providerOf(task); err != nil {
			self.job.skip(file.Path, err.Error())
			return nil
		} else {
			task.provider = provider
		}
		self.job.enter(task.provider, self.catalog.SymbolName(task.symbol), task.importer)
		symbol, count, err := self.importFile(ctx, task, file, sourcePath(base, file.Path))
		if errors.Is(err, context.Canceled) {
			return err
		}
		self.job.finish(file.Path, task.provider, symbol, imports.DataOf(task.importer), count,
			err)
		return nil
	}, IsDatabase, self.order(ctx, base))
}

// NOTE: The files of a folder are imported in the order of their symbols, the files of one symbol
// in the order of their names. An archive is read in its own order: it stands at the first symbol
// the plan has in it, in an automatic import at the symbol of its name.
func (self *importRun) order(ctx context.Context, base string) walker.OrderFunc {
	return func(names []string) []string {
		keys := self.planSymbols(names)
		if self.auto {
			head := make([]byte, max(imports.HeadSize, walker.MagicSize))
			for _, name := range names {
				if ctx.Err() != nil {
					break
				}
				keys[name] = self.guess(name, sourcePath(base, name), head)
			}
		}
		slices.SortStableFunc(names, func(left, right string) int {
			return compareSymbolOrder(keys[left], keys[right])
		})
		return names
	}
}

func (self *importRun) planSymbols(names []string) map[string]string {
	result, known := make(map[string]string, len(names)), make(map[string]bool, len(names))
	for _, name := range names {
		known[name] = true
	}
	for path, task := range self.tasks {
		for offset := len(path); offset > 0; offset = strings.LastIndexByte(path[:offset], '/') {
			if name := path[:offset]; known[name] {
				if symbol, ok := result[name]; !ok || CompareSymbols(task.symbol, symbol) < 0 {
					result[name] = task.symbol
				}
				break
			}
		}
	}
	return result
}

func (self *importRun) guess(name, source string, buffer []byte) string {
	if self.symbol != "" {
		return self.symbol
	} else if head, err := readHead(source, buffer); err != nil {
		return ""
	} else if walker.Detect(head) != walker.KindFile {
		return guessSymbol(self.dictionary, "", name).symbol
	} else if matches := self.factory.Detect(source, head); len(matches) == 0 {
		return ""
	} else {
		return guessSymbol(self.dictionary, matches[0].Symbol, name).symbol
	}
}

func readHead(path string, buffer []byte) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open '%v': %w", path, err)
	}
	defer func() { _ = file.Close() }()
	if count, err := io.ReadFull(file, buffer); err == nil || errors.Is(err, io.EOF) ||
		errors.Is(err, io.ErrUnexpectedEOF) {
		return buffer[:count], nil
	} else {
		return nil, fmt.Errorf("failed to read '%v': %w", path, err)
	}
}

func (self *importRun) detect(file *walker.File, source string) (importTask, bool) {
	head, err := file.Reader.Peek(imports.HeadSize)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, bufio.ErrBufferFull) {
		self.job.skip(file.Path, fmt.Sprintf("failed to read file head: %v", err))
		return importTask{}, false
	}
	matches := self.factory.Detect(source, head)
	if len(matches) == 0 {
		self.job.skip(file.Path, "unknown file format")
		return importTask{}, false
	}
	guess := guessSymbol(self.dictionary, matches[0].Symbol, file.Path)
	if self.symbol != "" {
		guess.symbol = self.symbol
	}
	if symbol, err := NormalizeSymbol(guess.symbol); err != nil {
		self.job.skip(file.Path, "symbol is not recognized")
		return importTask{}, false
	} else {
		return importTask{symbol: symbol, instrument: guess.symbol,
			importer: matches[0].Importer}, true
	}
}

func (self *importRun) providerOf(task importTask) (string, error) {
	if task.provider != "" {
		return task.provider, nil
	} else if self.provider != "" {
		return self.provider, nil
	} else if result, err := NormalizeName(task.importer.Info().ProviderID); err != nil {
		return "", fmt.Errorf("provider of format '%v' is not known",
			task.importer.Info().Format)
	} else {
		return result, nil
	}
}

// NOTE: Every file of one import goes into the same database of its symbol.
func (self *importRun) target(provider, name string) (string, error) {
	key := provider + "/" + strings.ToLower(name)
	if result, ok := self.targets[key]; ok {
		return result, nil
	}
	result, err := self.catalog.targetName(self.kind, provider, name, self.separate,
		self.started)
	if err != nil {
		return "", fmt.Errorf("failed to name database of '%v': %w", name, err)
	}
	result = self.catalog.SymbolName(result)
	self.targets[key] = result
	return result, nil
}

func (self *importRun) importFile(ctx context.Context, task importTask, file *walker.File,
	source string) (string, int, error) {
	task.symbol = self.catalog.SymbolName(task.symbol)
	stream, err := imports.Open(task.importer, imports.Source{Name: source, Symbol: task.symbol},
		&countingReader{reader: file.Reader, job: self.job})
	if err != nil {
		return task.symbol, 0, fmt.Errorf("failed to open stream: %w", err)
	} else if stream.Data() == quote.DataCandles {
		return self.importRates(ctx, task, stream)
	}
	name, err := self.target(task.provider, task.symbol)
	if err != nil {
		return task.symbol, 0, err
	}
	self.job.enter(task.provider, name, task.importer)
	result := 0
	for {
		if err := ctx.Err(); err != nil {
			return name, result, err
		}
		buffer, err := self.ring.take(ctx)
		if err != nil {
			return name, result, err
		}
		count, err := stream.Read(buffer.ticks)
		if err != nil {
			self.ring.release(buffer)
		}
		if errors.Is(err, io.EOF) && result == 0 {
			return name, 0, errors.New("file has no quotes")
		} else if errors.Is(err, io.EOF) {
			return name, result, nil
		} else if err != nil {
			return name, result, fmt.Errorf("failed to read ticks after %v: %w", result, err)
		} else if err = self.send(task.provider, name, task.instrument, TickSize, buffer,
			series.MakeSlice(buffer.ticks[:count])); err != nil {
			return name, result, fmt.Errorf("failed to write ticks after %v: %w", result, err)
		}
		self.job.advance(count)
		result += count
	}
}

func (self *importRun) importRates(ctx context.Context, task importTask,
	stream *imports.Stream) (string, int, error) {
	name, result := task.symbol, 0
	for {
		if err := ctx.Err(); err != nil {
			return name, result, err
		}
		buffer, err := self.ring.take(ctx)
		if err != nil {
			return name, result, err
		}
		count, err := stream.ReadRates(buffer.rates)
		if err != nil {
			self.ring.release(buffer)
		}
		if errors.Is(err, io.EOF) && result == 0 {
			return name, 0, errors.New("file has no candles")
		} else if errors.Is(err, io.EOF) {
			return name, result, nil
		} else if err != nil {
			return name, result, fmt.Errorf("failed to read candles after %v: %w", result, err)
		} else if result == 0 {
			if name, err = self.ratesTarget(task, buffer.rates[:count]); err != nil {
				self.ring.release(buffer)
				return task.symbol, 0, err
			}
			self.job.enter(task.provider, name, task.importer)
		}
		if err = self.send(task.provider, name, task.instrument, RateSize, buffer,
			series.MakeSlice(buffer.rates[:count])); err != nil {
			return name, result, fmt.Errorf("failed to write candles after %v: %w", result, err)
		}
		self.job.advance(count)
		result += count
	}
}

func (self *importRun) ratesTarget(task importTask, rates []quote.MqlRate) (string, error) {
	name, err := RatesName(task.symbol, imports.Timeframe(rates))
	if err != nil {
		return "", err
	}
	return self.target(task.provider, name)
}

func (self *importRun) send(provider, name, symbol string, recordSize int, buffer *importBuffer,
	slice series.Slice) error {
	key := provider + "/" + name
	if self.pipe == nil || self.pipe.name != key || self.pipe.err() != nil {
		self.closePipe()
		if moved, err := self.catalog.retire(self.kind, provider, name); err != nil {
			self.ring.release(buffer)
			return err
		} else if moved != "" {
			self.job.replace(provider, name, moved)
		}
		database, freeFunc, err := self.catalog.openWriter(self.kind, provider, name, symbol,
			recordSize, self.database)
		if err != nil {
			freeFunc()
			self.ring.release(buffer)
			return err
		}
		self.pipe = startImportPipe(self.ring, key, database, freeFunc)
	}
	if err := self.pipe.send(buffer, slice); err != nil {
		self.pipe.reported = true
		return err
	}
	return nil
}

func (self *importRun) closePipe() {
	if pipe := self.pipe; pipe == nil {
		return
	} else if self.pipe = nil; pipe.close() != nil && !pipe.reported {
		self.job.fail(pipe.name, pipe.err())
	}
}

func (self *countingReader) Read(target []byte) (int, error) {
	count, err := self.reader.Read(target)
	self.job.addBytes(count)
	return count, err
}
