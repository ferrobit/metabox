package catalog

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"orion.io/tools/metabox/pkg/config"
	"orion.io/tools/metabox/pkg/database/sequence"
	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/import/symbols"
	"orion.io/tools/metabox/pkg/market/import/walker"
	"orion.io/tools/metabox/pkg/market/quote"
)

type ImportGroup struct {
	Symbol  string        `json:"symbol"`
	Format  quote.Format  `json:"format"`
	Version quote.Version `json:"version"`
	Files   []string      `json:"files"`
}

type ImportRequest struct {
	Kind     string           `json:"kind"`
	Provider string           `json:"provider"`
	Root     string           `json:"root"`
	Auto     bool             `json:"auto"`
	Groups   []ImportGroup    `json:"groups"`
	Database *config.Database `json:"database"`
}

type JobStatus struct {
	ID       int       `json:"id"`
	State    string    `json:"state"`
	Kind     string    `json:"kind"`
	Provider string    `json:"provider"`
	Files    int       `json:"files"`
	Done     int       `json:"done"`
	Failed   int       `json:"failed"`
	Skipped  int       `json:"skipped"`
	Bytes    int64     `json:"bytes"`
	Ticks    int64     `json:"ticks"`
	Candles  int64     `json:"candles"`
	Current  string    `json:"current"`
	Symbols  []string  `json:"symbols"`
	Errors   []string  `json:"errors"`
	Ignored  []string  `json:"ignored"`
	Error    string    `json:"error,omitempty"`
	Started  time.Time `json:"started"`
	Finished time.Time `json:"finished"`
}

type Job struct {
	mutex  sync.Mutex
	status JobStatus
	cancel context.CancelFunc
}

type importTask struct {
	symbol   string
	importer imports.Importer
}

type importRun struct {
	catalog    *Catalog
	job        *Job
	kind       string
	provider   string
	auto       bool
	factory    *imports.Factory
	dictionary *symbols.Database
	tasks      map[string]importTask
	database   config.Database
	ring       *importRing
	pipe       *importPipe
}

type countingReader struct {
	reader io.Reader
	job    *Job
}

const (
	JobRunning   = "running"
	JobDone      = "done"
	JobFailed    = "failed"
	JobCancelled = "cancelled"
	MaxJobErrors = 100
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
	_, provider, err := self.providerSymbols(request.Kind, request.Provider)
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
		Kind: request.Kind, Provider: provider, Files: len(tasks), Symbols: []string{},
		Errors: []string{}, Ignored: []string{}, Started: time.Now().UTC()}}
	self.jobs[job.status.ID] = job
	run := &importRun{catalog: self, job: job, kind: request.Kind, provider: provider,
		auto: request.Auto, factory: factory, dictionary: dictionary, tasks: tasks,
		database: database, ring: makeImportRing()}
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

func (self *Catalog) openWriter(kind, provider, symbol string, recordSize int,
	database config.Database) (sequence.Database, sequence.FreeFunc, error) {
	path, _, err := self.symbolPath(kind, provider, symbol)
	if err != nil {
		return nil, sequence.NilFreeFunc, fmt.Errorf("failed to resolve symbol path: %w", err)
	}
	self.mutex.Lock()
	if opened, ok := self.databases[path]; ok {
		opened.freeFunc()
		delete(self.databases, path)
	}
	self.mutex.Unlock()
	mode, settings := sequence.ModeReadWrite, database.Open()
	if _, err = os.Stat(path); errors.Is(err, os.ErrNotExist) {
		mode, settings = mode|sequence.ModeCreate|sequence.ModeExclusive, database.Create(recordSize)
	}
	result, freeFunc, err := openSequence(path, mode, settings)
	if err != nil {
		return nil, freeFunc, fmt.Errorf("failed to open symbol '%v': %w", path, err)
	}
	return result, freeFunc, nil
}

func makeTasks(groups []ImportGroup, factory *imports.Factory) (map[string]importTask, error) {
	result := make(map[string]importTask)
	for index, group := range groups {
		symbol, err := NormalizeName(group.Symbol)
		if err != nil {
			return nil, fmt.Errorf("failed to check group %v: %w", index+1, err)
		}
		importer, err := factory.Find(group.Format, group.Version)
		if err != nil {
			return nil, fmt.Errorf("failed to find importer of group %v: %w: %w", index+1,
				ErrInvalidName, err)
		}
		for _, file := range group.Files {
			if _, ok := result[file]; ok {
				return nil, fmt.Errorf("%w: file '%v' is in several groups", ErrInvalidName, file)
			}
			result[file] = importTask{symbol: symbol, importer: importer}
		}
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("%w: nothing to import", ErrInvalidName)
	}
	return result, nil
}

func (self *Job) Status() JobStatus {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	result := self.status
	result.Symbols, result.Errors = slices.Clone(result.Symbols), slices.Clone(result.Errors)
	result.Ignored = slices.Clone(result.Ignored)
	return result
}

func (self *Job) begin(name string, auto bool) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if self.status.Current = name; auto {
		self.status.Files++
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

func (self *Job) finish(name, symbol string, data quote.Data, count int, err error) {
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
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.status.Current, self.status.Finished = "", time.Now().UTC()
	if errors.Is(err, context.Canceled) {
		self.status.State = JobCancelled
	} else if err != nil {
		self.status.State, self.status.Error = JobFailed, err.Error()
	} else {
		self.status.State = JobDone
	}
}

func (self *importRun) run(ctx context.Context, root string) {
	err := walker.Walk(root, func(file *walker.File) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		task, ok := self.tasks[file.Path]
		if self.auto {
			self.job.begin(file.Path, true)
			if task, ok = self.detect(file); !ok {
				return nil
			}
		} else if !ok {
			return nil
		} else {
			self.job.begin(file.Path, false)
		}
		symbol, count, err := self.importFile(ctx, task, file)
		if errors.Is(err, context.Canceled) {
			return err
		}
		self.job.finish(file.Path, symbol, imports.DataOf(task.importer), count, err)
		return nil
	})
	self.closePipe()
	self.job.end(err)
}

func (self *importRun) detect(file *walker.File) (importTask, bool) {
	head, err := file.Reader.Peek(imports.HeadSize)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, bufio.ErrBufferFull) {
		self.job.skip(file.Path, fmt.Sprintf("failed to read file head: %v", err))
		return importTask{}, false
	}
	matches := self.factory.Detect(path.Base(file.Path), head)
	if len(matches) == 0 {
		self.job.skip(file.Path, "unknown file format")
		return importTask{}, false
	}
	guess := guessSymbol(self.dictionary, matches[0].Symbol, file.Path)
	if symbol, err := NormalizeName(guess.symbol); err != nil {
		self.job.skip(file.Path, "symbol is not recognized")
		return importTask{}, false
	} else {
		return importTask{symbol: symbol, importer: matches[0].Importer}, true
	}
}

func (self *importRun) importFile(ctx context.Context, task importTask,
	file *walker.File) (string, int, error) {
	stream, err := imports.Open(task.importer, imports.Source{Name: path.Base(file.Path),
		Symbol: task.symbol}, &countingReader{reader: file.Reader, job: self.job})
	if err != nil {
		return task.symbol, 0, fmt.Errorf("failed to open stream: %w", err)
	} else if stream.Data() == quote.DataCandles {
		return self.importRates(ctx, task.symbol, stream)
	}
	result := 0
	for {
		if err := ctx.Err(); err != nil {
			return task.symbol, result, err
		}
		buffer, err := self.ring.take(ctx)
		if err != nil {
			return task.symbol, result, err
		}
		count, err := stream.Read(buffer.ticks)
		if err != nil {
			self.ring.release(buffer)
		}
		if errors.Is(err, io.EOF) && result == 0 {
			return task.symbol, 0, errors.New("file has no quotes")
		} else if errors.Is(err, io.EOF) {
			return task.symbol, result, nil
		} else if err != nil {
			return task.symbol, result, fmt.Errorf("failed to read ticks after %v: %w", result,
				err)
		} else if err = self.send(task.symbol, TickSize, buffer,
			sequence.MakeSlice(buffer.ticks[:count])); err != nil {
			return task.symbol, result, fmt.Errorf("failed to write ticks after %v: %w", result,
				err)
		}
		result += count
	}
}

func (self *importRun) importRates(ctx context.Context, symbol string,
	stream *imports.Stream) (string, int, error) {
	name, result := symbol, 0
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
			if name, err = RatesName(symbol, imports.Timeframe(buffer.rates[:count])); err != nil {
				self.ring.release(buffer)
				return symbol, 0, err
			}
		}
		if err = self.send(name, RateSize, buffer,
			sequence.MakeSlice(buffer.rates[:count])); err != nil {
			return name, result, fmt.Errorf("failed to write candles after %v: %w", result, err)
		}
		result += count
	}
}

func (self *importRun) send(name string, recordSize int, buffer *importBuffer,
	slice sequence.Slice) error {
	if self.pipe == nil || self.pipe.name != name || self.pipe.err() != nil {
		self.closePipe()
		database, freeFunc, err := self.catalog.openWriter(self.kind, self.provider, name,
			recordSize, self.database)
		if err != nil {
			freeFunc()
			self.ring.release(buffer)
			return err
		}
		self.pipe = startImportPipe(self.ring, name, database, freeFunc)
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
