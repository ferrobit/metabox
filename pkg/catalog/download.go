package catalog

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/ferrobit/go-series"
	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/import/download"
	"orion.io/tools/metabox/pkg/market/import/symbols"
	"orion.io/tools/metabox/pkg/market/quote"
)

// NOTE: `From` is the first year to download, 0 takes the whole history of the source. `Folder`
// receives the archives; they stay there only when `Keep` is set. `Threads` is the number of
// connections to the site at once, 0 is one. An archive that fails is downloaded again up to
// `Retries` times; then it counts as failed, and the job stops only with `StopOnError`.
type DownloadRequest struct {
	Kind        string     `json:"kind"`
	Data        quote.Data `json:"data"`
	Symbols     []string   `json:"symbols"`
	From        int        `json:"from"`
	Keep        bool       `json:"keep"`
	Threads     int        `json:"threads"`
	Retries     int        `json:"retries"`
	StopOnError bool       `json:"stopOnError"`
	Folder      string     `json:"-"`
}

// NOTE: `Archives` counts the archives the job has to import, `Present` those that are in the
// database already, `Reused` those that were taken from the folder without a download and
// `Missing` the periods the source lists but has no archive for. The counts grow while `Listing`
// names the symbol whose archives are read from the site; it is empty once the list is over.
// `Active` holds a row for each of the `Slots` archives that are downloaded at once, in the order
// of the import; `Queued` counts the archives that wait for the import. `Loaded` and `Size` are
// those of `Archive`.
type DownloadStatus struct {
	Source   string         `json:"source"`
	Folder   string         `json:"folder"`
	Keep     bool           `json:"keep"`
	Data     quote.Data     `json:"data"`
	Threads  int            `json:"threads"`
	Retries  int            `json:"retries"`
	Slots    int            `json:"slots"`
	Active   []DownloadFile `json:"active"`
	Queued   int            `json:"queued"`
	Stage    string         `json:"stage"`
	Listing  string         `json:"listing"`
	Symbol   string         `json:"symbol"`
	Archive  string         `json:"archive"`
	Archives int            `json:"archives"`
	Finished int            `json:"finished"`
	Fetched  int            `json:"fetched"`
	Reused   int            `json:"reused"`
	Present  int            `json:"present"`
	Missing  int            `json:"missing"`
	Received int64          `json:"received"`
	Loaded   int64          `json:"loaded"`
	Size     int64          `json:"size"`
	Speed    int64          `json:"speed"`
	busy     time.Duration
	since    time.Time
}

// NOTE: One archive of the table of downloads; `Size` is 0 while the site has not told it. `State`
// is one of the `File*` names: a downloaded archive keeps its row until another one needs it.
// `Attempt` counts the retries of the download.
type DownloadFile struct {
	Symbol  string `json:"symbol"`
	Archive string `json:"archive"`
	State   string `json:"state"`
	Attempt int    `json:"attempt"`
	Loaded  int64  `json:"loaded"`
	Size    int64  `json:"size"`
	Speed   int64  `json:"speed"`
	order   int
	started time.Time
}

// NOTE: `Last` is the time of the last record of the local database in seconds, 0 without one.
type DownloadSymbol struct {
	download.Symbol
	Local bool  `json:"local"`
	Last  int64 `json:"last"`
}

// NOTE: An archive that was downloaded and imported in full leaves a mark in the folder of its
// database, in the file `DownloadsName` next to the files of the series. The marks tell which
// archives and periods the database holds, so an update does not download them again. The series
// itself and its format version stay as they are. `Made` is the time the site made the archive,
// the newest time of its files: zero when the archive has none.
type DownloadMark struct {
	Source     string    `toml:"source" json:"source"`
	Archive    string    `toml:"archive" json:"archive"`
	From       time.Time `toml:"from" json:"from"`
	To         time.Time `toml:"to" json:"to"`
	Downloaded time.Time `toml:"downloaded" json:"downloaded"`
	Made       time.Time `toml:"made" json:"made"`
	Records    int64     `toml:"records" json:"records"`
}

type downloadMarks struct {
	Archives []DownloadMark `toml:"archives"`
}

// NOTE: `missing` holds the names of the archives the source did not have; the list is kept in
// the folder of the downloads, so that an update does not ask for them again. The list of
// archives and the import read it at once, so it goes under `mutex`.
type downloadRun struct {
	run     *importRun
	source  download.Source
	request DownloadRequest
	folder  string
	started time.Time
	mutex   sync.Mutex
	missing map[string]bool
}

// NOTE: What the download of one archive has left: the path of the file and whether it is a new
// download.
type fetchResult struct {
	path    string
	fetched bool
	err     error
}

// NOTE: The list of archives grows while the site is read. A thread or the import that is ahead
// of the list waits on `changed`: it is closed and replaced by every new archive and stays closed
// once the list is over.
type archiveQueue struct {
	mutex   sync.Mutex
	items   []download.Archive
	results []chan fetchResult
	changed chan struct{}
	closed  bool
}

// NOTE: The records of a local database as the download sees them: `unit` is the number of keys
// in a second. `known` holds the answers of `has` for periods that were read before the database
// was closed.
type coverage struct {
	database series.Database
	freeFunc series.FreeFunc
	unit     uint64
	first    uint64
	last     uint64
	known    map[[2]int64]bool
}

const (
	StageListing       = "listing"
	StageDownloading   = "downloading"
	StageImporting     = "importing"
	FileLoading        = "loading"
	FileQueued         = "queued"
	FileImporting      = "importing"
	FileImported       = "imported"
	FileFailed         = "failed"
	FileMissing        = "missing"
	PartSuffix         = ".part"
	MissingName        = "missing.txt"
	DownloadsName      = "downloads.toml"
	MissingAge         = 45 * 24 * time.Hour
	MaxDownloadRetries = 10
	DownloadRetryDelay = 500 * time.Millisecond
	MinDownloadYear    = 1970
	MaxDownloadYear    = 9999
	MinDownloadThreads = 1
	MaxDownloadThreads = 16
	CompleteDelay      = 24 * time.Hour
)

func (self *Catalog) DownloadSymbols(ctx context.Context, kind string, source download.Source,
	data quote.Data) ([]DownloadSymbol, error) {
	if err := checkKind(kind); err != nil {
		return nil, fmt.Errorf("catalog.DownloadSymbols failed: %w", err)
	}
	listed, err := source.Symbols(ctx, data)
	if err != nil {
		return nil, fmt.Errorf("catalog.DownloadSymbols failed: %w", err)
	}
	info := source.Info()
	result := make([]DownloadSymbol, len(listed))
	for index, symbol := range listed {
		result[index] = DownloadSymbol{Symbol: symbol}
		if name, err := downloadName(symbol.Name, data, info.Timeframe); err != nil {
			continue
		} else if path, _, err := self.symbolPath(kind, info.ProviderID, name); err != nil {
			continue
		} else if _, err = os.Stat(path); err == nil {
			state := self.coverage(kind, info.ProviderID, name)
			state.freeFunc()
			result[index].Local, result[index].Last = true, int64(state.last/state.unit)
		}
	}
	slices.SortFunc(result, func(left, right DownloadSymbol) int {
		return CompareSymbols(left.Name, right.Name)
	})
	return result, nil
}

func (self *Catalog) StartDownload(request DownloadRequest, source download.Source,
	factory *imports.Factory, dictionary *symbols.Database) (JobStatus, error) {
	result, err := self.internalStartDownload(request, source, factory, dictionary)
	if err != nil {
		return JobStatus{}, fmt.Errorf("catalog.StartDownload failed: %w", err)
	}
	return result, nil
}

func (self *Catalog) internalStartDownload(request DownloadRequest, source download.Source,
	factory *imports.Factory, dictionary *symbols.Database) (JobStatus, error) {
	info := source.Info()
	provider, err := NormalizeName(info.ProviderID)
	if err != nil {
		return JobStatus{}, err
	} else if err = checkKind(request.Kind); err != nil {
		return JobStatus{}, err
	} else if !slices.Contains(info.Data, request.Data) {
		return JobStatus{}, fmt.Errorf("%w: '%v' has no '%v'", ErrInvalidName, info.Title,
			request.Data)
	} else if len(request.Symbols) == 0 {
		return JobStatus{}, fmt.Errorf("%w: no symbols to download", ErrInvalidName)
	} else if !filepath.IsAbs(request.Folder) {
		return JobStatus{}, fmt.Errorf("%w: path '%v' is not absolute", ErrInvalidName,
			request.Folder)
	} else if request.From != 0 && (request.From < MinDownloadYear ||
		request.From > MaxDownloadYear) {
		return JobStatus{}, fmt.Errorf("%w: unexpected first year (%v)", ErrInvalidName,
			request.From)
	} else if request.Threads != 0 && (request.Threads < MinDownloadThreads ||
		request.Threads > MaxDownloadThreads) {
		return JobStatus{}, fmt.Errorf("%w: unexpected number of threads (%v)", ErrInvalidName,
			request.Threads)
	}
	if request.Retries < 0 || request.Retries > MaxDownloadRetries {
		return JobStatus{}, fmt.Errorf("%w: unexpected number of retries (%v)", ErrInvalidName,
			request.Retries)
	}
	request.Threads = max(request.Threads, MinDownloadThreads)
	request.Symbols = slices.Clone(request.Symbols)
	for index, symbol := range request.Symbols {
		if _, err = downloadName(symbol, request.Data, info.Timeframe); err != nil {
			return JobStatus{}, err
		}
		request.Symbols[index] = strings.ToUpper(symbol)
	}
	slices.SortFunc(request.Symbols, CompareSymbols)
	request.Symbols = slices.Compact(request.Symbols)
	folder := filepath.Join(filepath.Clean(request.Folder), provider)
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
		Kind: request.Kind, Provider: provider, Providers: []string{}, Symbols: []string{},
		Errors: []string{}, Ignored: []string{}, Replaced: []string{}, Entries: []JobEntry{},
		Download: &DownloadStatus{Source: info.ID, Folder: folder, Keep: request.Keep,
			Data: request.Data, Threads: request.Threads, Retries: request.Retries,
			Active: []DownloadFile{}},
		Started: time.Now().UTC()}}
	self.jobs[job.status.ID] = job
	run := &downloadRun{source: source, request: request, folder: folder, started: time.Now(),
		missing: make(map[string]bool),
		run: &importRun{catalog: self, job: job, kind: request.Kind, provider: provider,
			auto: true, started: time.Now(), targets: make(map[string]string),
			factory: factory, dictionary: dictionary, tasks: map[string]importTask{},
			database: self.settings, ring: makeImportRing(), acceptFunc: acceptQuotes}}
	job.status.Download.Slots, _ = run.threads()
	self.running.Add(1)
	go func() {
		defer self.running.Done()
		run.start(ctx)
	}()
	return job.Status(), nil
}

func downloadName(symbol string, data quote.Data, timeframe string) (string, error) {
	if data == quote.DataCandles {
		return RatesName(symbol, timeframe)
	}
	return NormalizeSymbol(symbol)
}

// NOTE: An archive of quotes also carries a report in a text file: it is no data.
func acceptQuotes(path string) bool {
	return strings.EqualFold(filepath.Ext(path), ".csv")
}

func makeCoverage[T any](database series.Database, keyFunc func(record *T) uint64,
	unit uint64) coverage {
	result := coverage{freeFunc: series.NilFreeFunc, unit: unit}
	if state, err := readRange(database, keyFunc); err == nil && state.Last != 0 {
		result.database, result.first, result.last = database, state.First, state.Last
	}
	return result
}

func readKey[T any](database series.Database, keyFunc func(record *T) uint64,
	from uint64) (uint64, bool) {
	var records [1]T
	if count, err := database.Read(from, series.MakeSlice(records[:])); err != nil || count == 0 {
		return 0, false
	}
	return keyFunc(&records[0]), true
}

// NOTE: A database that is missing, empty or unreadable covers nothing: its archives are
// downloaded again. The returned coverage keeps the database open until its FreeFunc.
func (self *Catalog) coverage(kind, provider, name string) coverage {
	if path, _, err := self.symbolPath(kind, provider, name); err != nil {
		return coverage{freeFunc: series.NilFreeFunc, unit: 1}
	} else if _, err = os.Stat(path); err != nil {
		return coverage{freeFunc: series.NilFreeFunc, unit: 1}
	}
	database, freeFunc, err := self.open(kind, provider, name, false)
	result := coverage{freeFunc: series.NilFreeFunc, unit: 1}
	if err != nil {
		freeFunc()
		return result
	} else if database.Config().RecordSize == RateSize {
		result = makeCoverage(database, imports.RateKey, 1)
	} else {
		result = makeCoverage(database, QuoteKey, MicrosecondUnit)
	}
	result.freeFunc = freeFunc
	return result
}

func (self coverage) key(moment time.Time) uint64 {
	return uint64(max(moment.Unix(), 0)) * self.unit
}

func (self coverage) has(from, to time.Time) bool {
	if found, ok := self.known[[2]int64{from.Unix(), to.Unix()}]; ok {
		return found
	} else if self.database == nil {
		return false
	}
	found, ok := uint64(0), false
	if self.unit == 1 {
		found, ok = readKey(self.database, imports.RateKey, self.key(from))
	} else {
		found, ok = readKey(self.database, QuoteKey, self.key(from))
	}
	return ok && found < self.key(to)
}

func (self coverage) ends(from, to time.Time) bool {
	return self.last != 0 && self.last >= self.key(from) && self.last < self.key(to)
}

// NOTE: An archive is taken again when the database has none of its records, when the database
// ends inside it or when its period is not over yet: such an archive grows on the site.
func (self coverage) wants(from, to, now time.Time) bool {
	return !self.has(from, to) || self.ends(from, to) || to.After(now)
}

func (self *Job) stage(stage, symbol, archive string) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	status := self.status.Download
	status.Stage, status.Symbol, status.Archive = stage, symbol, archive
	status.Loaded, status.Size = 0, 0
}

func (self *Job) planned(archives, present, missing int) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.status.Download.Archives += archives
	self.status.Download.Present += present
	self.status.Download.Missing += missing
}

func (self *Job) listing(symbol string) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.status.Download.Listing = symbol
}

func (self *Job) absent() {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.status.Download.Finished++
	self.status.Download.Missing++
}

func (self *Job) failures() (int, int64) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	return self.status.Failed, self.status.Ticks + self.status.Candles
}

// NOTE: Every download reports its own bytes; the job shows the size of the archive it waits for.
func (self *Job) progress(archive string) download.ProgressFunc {
	last := int64(0)
	return func(received, size int64) {
		self.mutex.Lock()
		defer self.mutex.Unlock()
		status := self.status.Download
		status.Received, last = status.Received+received-last, received
		if status.Archive == archive {
			status.Loaded, status.Size = received, size
		}
		for index := range status.Active {
			if item := &status.Active[index]; item.Archive == archive {
				item.Loaded, item.Size = received, size
			}
		}
	}
}

// NOTE: The table of downloads does not shrink: a new archive takes the row of the first archive
// that is downloaded already, the rows below it move up and the new one comes at the bottom. The
// rows stay in the order of the import, whichever thread started first.
func (self *Job) addFetch(archive download.Archive, order int) {
	now := time.Now()
	self.mutex.Lock()
	defer self.mutex.Unlock()
	status := self.status.Download
	if status.loading() == 0 {
		status.since = now
	}
	if len(status.Active) >= status.Slots {
		if index := slices.IndexFunc(status.Active, func(item DownloadFile) bool {
			return item.State != FileLoading
		}); index >= 0 {
			status.Active = slices.Delete(status.Active, index, index+1)
		}
	}
	place, _ := slices.BinarySearchFunc(status.Active, order, func(item DownloadFile,
		order int) int {
		return item.order - order
	})
	status.Active = slices.Insert(status.Active, place, DownloadFile{Symbol: archive.Symbol,
		Archive: archive.Name, State: FileLoading, order: order, started: now})
}

// NOTE: A downloaded archive keeps the average speed of its download.
func (self *Job) dropFetch(archive download.Archive, err error) {
	now := time.Now()
	self.mutex.Lock()
	defer self.mutex.Unlock()
	status := self.status.Download
	for index := range status.Active {
		item := &status.Active[index]
		if item.Archive != archive.Name {
			continue
		} else if err == nil {
			item.State, item.Size = FileQueued, item.Loaded
		} else if errors.Is(err, download.ErrNoArchive) {
			item.State = FileMissing
		} else {
			item.State = FileFailed
		}
		if now.After(item.started) {
			item.Speed = int64(float64(item.Loaded) / now.Sub(item.started).Seconds())
		}
	}
	if status.loading() == 0 {
		status.busy += now.Sub(status.since)
	}
}

func (self *Job) retryFetch(archive download.Archive, attempt int) {
	now := time.Now()
	self.mutex.Lock()
	defer self.mutex.Unlock()
	for index := range self.status.Download.Active {
		if item := &self.status.Download.Active[index]; item.Archive == archive.Name {
			item.Attempt, item.Loaded, item.Size, item.started = attempt, 0, 0, now
		}
	}
}

func (self *Job) fileState(archive download.Archive, state string) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	for index := range self.status.Download.Active {
		if item := &self.status.Download.Active[index]; item.Archive == archive.Name {
			item.State = state
		}
	}
}

func (self *Job) queued(count int) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.status.Download.Queued += count
}

// NOTE: The table of downloads is empty when the job is over.
func (self *Job) endFetch() {
	now := time.Now()
	self.mutex.Lock()
	defer self.mutex.Unlock()
	status := self.status.Download
	if status.loading() > 0 {
		status.busy += now.Sub(status.since)
	}
	status.Active, status.Queued = []DownloadFile{}, 0
}

// NOTE: The average speed counts only the time when at least one archive was downloaded: the
// listing of the site and the import of the last archive do not lower it.
func (self *DownloadStatus) measure(now time.Time) {
	busy := self.busy
	if self.loading() > 0 {
		busy += now.Sub(self.since)
	}
	if busy > 0 {
		self.Speed = int64(float64(self.Received) / busy.Seconds())
	}
	for index := range self.Active {
		if item := &self.Active[index]; item.State == FileLoading && now.After(item.started) {
			item.Speed = int64(float64(item.Loaded) / now.Sub(item.started).Seconds())
		}
	}
}

func (self *DownloadStatus) loading() int {
	result := 0
	for _, item := range self.Active {
		if item.State == FileLoading {
			result++
		}
	}
	return result
}

func (self *Job) archived(fetched, reused int) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	status := self.status.Download
	status.Finished, status.Fetched, status.Reused = status.Finished+1, status.Fetched+fetched,
		status.Reused+reused
}

func (self *downloadRun) start(ctx context.Context) {
	err := self.internalStart(ctx)
	self.run.closePipe()
	self.run.job.endFetch()
	self.run.job.stage("", "", "")
	self.run.job.end(err)
}

func (self *downloadRun) internalStart(ctx context.Context) error {
	if err := os.MkdirAll(self.folder, 0o755); err != nil {
		return fmt.Errorf("failed to create folder '%v': %w", self.folder, err)
	} else if err = self.load(); err != nil {
		return fmt.Errorf("failed to read folder '%v': %w", self.folder, err)
	}
	return self.process(ctx)
}

// NOTE: The list of archives is read by a thread of its own, so the download of the archives that
// are listed already does not wait for the rest of the list. Up to `archives` archives are
// downloaded at once, ahead of the import, and the import takes them one by one in the order of
// the list: by symbol, then by date. A thread does not wait for the import: it takes the next
// archive while the archives that are downloaded, imported or wait for the import are fewer than
// twice `archives`, so no more of them take the disk.
func (self *downloadRun) process(ctx context.Context) error {
	archives, _ := self.threads()
	queue, places, next := makeArchiveQueue(), make(chan struct{}, 2*archives), atomic.Int64{}
	fetchCtx, cancel := context.WithCancel(ctx)
	var group sync.WaitGroup
	defer func() {
		cancel()
		group.Wait()
		queue.drain(self.discard)
	}()
	group.Go(func() {
		defer queue.close()
		self.list(fetchCtx, queue)
	})
	for range archives {
		group.Go(func() {
			for {
				select {
				case places <- struct{}{}:
				case <-fetchCtx.Done():
					return
				}
				index := int(next.Add(1) - 1)
				archive, results, ok := queue.get(fetchCtx, index)
				if !ok {
					return
				}
				var result fetchResult
				result.path, result.fetched, result.err = self.obtain(fetchCtx, archive, index)
				if result.err == nil {
					self.run.job.queued(1)
				}
				results <- result
			}
		})
	}
	for index := 0; ; index++ {
		archive, results, err := self.next(ctx, queue, index)
		if err != nil {
			return err
		} else if results == nil {
			return nil
		} else if index != 0 {
			select {
			case <-places:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		result, err := self.wait(ctx, archive, results)
		if err != nil {
			return err
		} else if result.err == nil {
			self.run.job.queued(-1)
		}
		if errors.Is(result.err, download.ErrNoArchive) {
			self.run.job.absent()
			self.remember(archive)
			continue
		} else if result.err != nil {
			self.run.job.fail(archive.Name, result.err)
			self.run.job.archived(0, 0)
			if self.request.StopOnError {
				return fmt.Errorf("download stopped on error: %w", result.err)
			}
			continue
		}
		if err = self.take(ctx, archive, result); err != nil {
			return err
		}
	}
}

// NOTE: The symbols are listed one by one in the order of the import; a symbol that fails to list
// is an error of its own, the list goes on with the next one.
func (self *downloadRun) list(ctx context.Context, queue *archiveQueue) {
	defer self.run.job.listing("")
	for _, symbol := range self.request.Symbols {
		self.run.job.listing(symbol)
		if err := self.plan(ctx, symbol, queue); ctx.Err() != nil {
			return
		} else if err != nil {
			self.run.job.fail(symbol, err)
		}
	}
}

// NOTE: The import that is ahead of the list waits for it and tells so. No archive and no error
// means that the list is over.
func (self *downloadRun) next(ctx context.Context, queue *archiveQueue, index int) (
	download.Archive, chan fetchResult, error) {
	if archive, results, changed := queue.peek(index); changed == nil {
		return archive, results, nil
	}
	self.run.job.stage(StageListing, "", "")
	if archive, results, ok := queue.get(ctx, index); ok {
		return archive, results, nil
	}
	return download.Archive{}, nil, ctx.Err()
}

// NOTE: A source that puts an archive together from many files gets all threads for one archive;
// any other source downloads as many archives at once.
func (self *downloadRun) threads() (int, int) {
	if _, ok := self.source.(download.PartsSource); ok {
		return 1, self.request.Threads
	}
	return self.request.Threads, 1
}

func (self *downloadRun) wait(ctx context.Context, archive download.Archive,
	results chan fetchResult) (fetchResult, error) {
	select {
	case result := <-results:
		return result, self.check(ctx, result)
	default:
	}
	self.run.job.stage(StageDownloading, archive.Symbol, archive.Name)
	select {
	case result := <-results:
		return result, self.check(ctx, result)
	case <-ctx.Done():
		return fetchResult{}, ctx.Err()
	}
}

func (self *downloadRun) check(ctx context.Context, result fetchResult) error {
	if err := ctx.Err(); err != nil {
		self.discard(result)
		return err
	}
	return nil
}

// NOTE: A downloaded archive that is not imported is not kept unless the request keeps them all.
func (self *downloadRun) discard(result fetchResult) {
	if result.err == nil && result.fetched && !self.request.Keep {
		_ = os.Remove(result.path)
	}
}

func (self *downloadRun) take(ctx context.Context, archive download.Archive,
	result fetchResult) error {
	self.run.job.stage(StageImporting, archive.Symbol, archive.Name)
	self.run.job.fileState(archive, FileImporting)
	self.run.symbol = archive.Symbol
	failures, records := self.run.job.failures()
	err := self.run.walk(ctx, result.path)
	self.run.closePipe()
	moment, made := time.Now(), time.Time{}
	if info, err := os.Stat(result.path); err == nil && !result.fetched {
		moment = info.ModTime()
	}
	if date, err := download.Made(result.path); err == nil {
		made = date
	}
	self.discard(result)
	if errors.Is(err, context.Canceled) {
		return err
	} else if err != nil {
		self.run.job.fail(archive.Name, err)
	} else if failed, count := self.run.job.failures(); failed == failures {
		if err = self.mark(archive, moment, made, count-records); err != nil {
			self.run.job.fail(archive.Name, err)
		}
	}
	if err != nil {
		self.run.job.fileState(archive, FileFailed)
	} else {
		self.run.job.fileState(archive, FileImported)
	}
	if result.fetched {
		self.run.job.archived(1, 0)
	} else {
		self.run.job.archived(0, 1)
	}
	return nil
}

// NOTE: A `.part` file is a download that was cut off: it is never kept.
func (self *downloadRun) load() error {
	parts, err := filepath.Glob(filepath.Join(self.folder, "*"+PartSuffix))
	if err != nil {
		return fmt.Errorf("failed to list downloads: %w", err)
	}
	for _, part := range parts {
		if err = os.Remove(part); err != nil {
			return fmt.Errorf("failed to remove file '%v': %w", part, err)
		}
	}
	if data, err := os.ReadFile(filepath.Join(self.folder, MissingName)); err == nil {
		for _, name := range strings.Fields(string(data)) {
			self.missing[name] = true
		}
	}
	return nil
}

func (self *downloadRun) databasePath(symbol string) (string, error) {
	name, err := downloadName(symbol, self.request.Data, self.source.Info().Timeframe)
	if err != nil {
		return "", err
	}
	path, _, err := self.run.catalog.symbolPath(self.run.kind, self.run.provider, name)
	return path, err
}

// NOTE: The mark of an archive replaces an older one of the same archive. The file is written
// next to the final one and renamed, so a crash leaves either the old marks or the new ones.
func (self *downloadRun) mark(archive download.Archive, moment, made time.Time,
	records int64) error {
	path, err := self.databasePath(archive.Symbol)
	if err != nil {
		return fmt.Errorf("failed to find database of '%v': %w", archive.Symbol, err)
	} else if _, err = os.Stat(path); err != nil {
		return fmt.Errorf("failed to find database of '%v': %w", archive.Symbol, err)
	}
	info := self.source.Info()
	marks := readMarks(path)
	marks.Archives = slices.DeleteFunc(marks.Archives, func(mark DownloadMark) bool {
		return mark.Source == info.ID && mark.Archive == archive.Name
	})
	marks.Archives = append(marks.Archives, DownloadMark{Source: info.ID, Archive: archive.Name,
		From: archive.From.UTC(), To: archive.To.UTC(), Downloaded: moment.UTC().Truncate(time.Second),
		Made: made.UTC().Truncate(time.Second), Records: records})
	slices.SortFunc(marks.Archives, func(left, right DownloadMark) int {
		if result := left.From.Compare(right.From); result != 0 {
			return result
		}
		return strings.Compare(left.Source+left.Archive, right.Source+right.Archive)
	})
	var buffer bytes.Buffer
	name := filepath.Join(path, DownloadsName)
	if err = toml.NewEncoder(&buffer).Encode(marks); err != nil {
		return fmt.Errorf("failed to encode marks of '%v': %w", path, err)
	} else if err = os.WriteFile(name+PartSuffix, buffer.Bytes(), 0o644); err != nil {
		return fmt.Errorf("failed to write marks '%v': %w", name+PartSuffix, err)
	} else if err = os.Rename(name+PartSuffix, name); err != nil {
		_ = os.Remove(name + PartSuffix)
		return fmt.Errorf("failed to rename marks '%v': %w", name+PartSuffix, err)
	}
	return nil
}

// NOTE: Only an archive that the site made after its period was over is complete: the site adds
// no records to it later. The time of the download tells nothing: HistData lists a month that is
// over with the records of its first weeks and fills it up later.
func completeMarks(marks downloadMarks, source string) map[string]bool {
	result := make(map[string]bool)
	for _, mark := range marks.Archives {
		if mark.Source == source && complete(mark.Made, mark.To) {
			result[mark.Archive] = true
		}
	}
	return result
}

// NOTE: A site may add the records of the last hours of a period a little later: the feed of
// Dukascopy publishes an hour after it is over. So an archive is complete only when the site made
// it a day after the end of its period.
func complete(made, to time.Time) bool {
	return !made.Before(to.Add(CompleteDelay))
}

func readMarks(path string) downloadMarks {
	var result downloadMarks
	if _, err := toml.DecodeFile(filepath.Join(path, DownloadsName), &result); err != nil {
		return downloadMarks{}
	}
	return result
}

func (self *downloadRun) append(name, line string) {
	file, err := os.OpenFile(filepath.Join(self.folder, name),
		os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer func() { _ = file.Close() }()
	_, _ = fmt.Fprintln(file, line)
}

// NOTE: A period that is over only for a short time may get its archive later, so it is asked
// for again by the next update.
func (self *downloadRun) remember(archive download.Archive) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if archive.To.Add(MissingAge).After(self.started) || self.missing[archive.Name] {
		return
	}
	self.missing[archive.Name] = true
	self.append(MissingName, archive.Name)
}

func (self *downloadRun) absent(name string) bool {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	return self.missing[name]
}

// NOTE: A complete archive is not taken again while the database holds its records, even when
// the database ends inside it. The archives of a symbol go to the queue in the order of their
// dates, each one as soon as the source tells it: a source that streams its list must keep that
// order, the import writes the database in it.
func (self *downloadRun) plan(ctx context.Context, symbol string, queue *archiveQueue) error {
	info := self.source.Info()
	name, err := downloadName(symbol, self.request.Data, info.Timeframe)
	if err != nil {
		return err
	}
	source, streams := self.source.(download.StreamSource)
	state := self.run.catalog.coverage(self.run.kind, self.run.provider, name)
	if streams {
		state = self.freeze(state)
	}
	defer state.freeFunc()
	complete := map[string]bool{}
	if path, err := self.databasePath(symbol); err == nil {
		complete = completeMarks(readMarks(path), info.ID)
	}
	need := func(year int) bool {
		return year >= self.request.From && self.needs(state, year)
	}
	var last time.Time
	found := func(archive download.Archive) error {
		if archive.From.Before(last) {
			return fmt.Errorf("archive '%v' breaks the order of dates", archive.Name)
		}
		last = archive.From
		if archive.Year < self.request.From {
			return nil
		} else if self.absent(archive.Name) {
			self.run.job.planned(0, 0, 1)
		} else if !state.wants(archive.From, archive.To, self.started) ||
			complete[archive.Name] && state.has(archive.From, archive.To) {
			self.run.job.planned(0, 1, 0)
		} else {
			self.run.job.planned(1, 0, 0)
			queue.push(archive)
		}
		return nil
	}
	if streams {
		return source.Stream(ctx, self.request.Data, symbol, need, found)
	}
	listed, err := self.source.Archives(ctx, self.request.Data, symbol, need)
	if err != nil {
		return err
	}
	slices.SortStableFunc(listed, func(left, right download.Archive) int {
		return left.From.Compare(right.From)
	})
	for _, archive := range listed {
		if err = found(archive); err != nil {
			return err
		}
	}
	return nil
}

// NOTE: The import may write a database while its list is streamed, and a database is open for one
// user at a time. So every period of the source around the records is read before the list, and
// the database is closed: a period that was not read has no records.
func (self *downloadRun) freeze(state coverage) coverage {
	result := coverage{freeFunc: series.NilFreeFunc, unit: state.unit, first: state.first,
		last: state.last, known: make(map[[2]int64]bool)}
	if state.database != nil {
		first, last := time.Unix(int64(state.first/state.unit), 0).UTC().Year()-1,
			time.Unix(int64(state.last/state.unit), 0).UTC().Year()+1
		for year := max(first, self.request.From); year <= last; year++ {
			for month := range 13 {
				from, to := self.source.Period(year, month)
				result.known[[2]int64{from.Unix(), to.Unix()}] = state.has(from, to)
			}
		}
	}
	state.freeFunc()
	return result
}

func (self *downloadRun) needs(state coverage, year int) bool {
	for month := 1; month <= 12; month++ {
		if from, to := self.source.Period(year, month); state.wants(from, to, self.started) {
			return true
		}
	}
	return false
}

// NOTE: A kept archive is used again only when it is complete and passes the check; any other
// file of that name is removed. A download goes to a `.part` file that gets the name of the
// archive only after the check. The second result tells that the file is a new download.
func (self *downloadRun) obtain(ctx context.Context, archive download.Archive,
	order int) (string, bool, error) {
	path, part := filepath.Join(self.folder, archive.Name), filepath.Join(self.folder,
		archive.Name+PartSuffix)
	if _, err := os.Stat(path); err != nil {
	} else if made, err := download.Made(path); err == nil && complete(made, archive.To) &&
		download.CheckZip(path) == nil {
		return path, false, nil
	} else if err = os.Remove(path); err != nil {
		return "", false, fmt.Errorf("failed to remove file '%v': %w", path, err)
	}
	self.run.job.addFetch(archive, order)
	err := self.save(ctx, archive, path, part)
	for attempt := 1; attempt <= self.request.Retries && retryable(err); attempt++ {
		if err = self.pause(ctx, archive, attempt); err == nil {
			err = self.save(ctx, archive, path, part)
		}
	}
	if self.run.job.dropFetch(archive, err); err != nil {
		return "", false, err
	}
	return path, true, nil
}

// NOTE: Every retry waits a little longer than the one before it.
func (self *downloadRun) pause(ctx context.Context, archive download.Archive,
	attempt int) error {
	self.run.job.retryFetch(archive, attempt)
	select {
	case <-time.After(time.Duration(attempt) * DownloadRetryDelay):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// NOTE: A period without an archive and a stopped job are no reason to download again.
func retryable(err error) bool {
	return err != nil && !errors.Is(err, download.ErrNoArchive) &&
		!errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded)
}

func (self *downloadRun) save(ctx context.Context, archive download.Archive, path,
	part string) error {
	file, err := os.Create(part)
	if err != nil {
		return fmt.Errorf("failed to create file '%v': %w", part, err)
	}
	err = self.fetch(ctx, archive, file)
	if closeErr := file.Close(); err == nil && closeErr != nil {
		err = fmt.Errorf("failed to close file '%v': %w", part, closeErr)
	}
	if err == nil {
		if err = download.CheckZip(part); err != nil {
			err = fmt.Errorf("downloaded archive is broken: %w", err)
		} else if err = os.Rename(part, path); err == nil {
			return nil
		} else {
			err = fmt.Errorf("failed to rename file '%v': %w", part, err)
		}
	}
	_ = os.Remove(part)
	return err
}

func (self *downloadRun) fetch(ctx context.Context, archive download.Archive,
	target io.Writer) error {
	progress := self.run.job.progress(archive.Name)
	if source, ok := self.source.(download.PartsSource); ok {
		_, workers := self.threads()
		return source.FetchParts(ctx, archive, target, progress, workers)
	}
	return self.source.Fetch(ctx, archive, target, progress)
}

func makeArchiveQueue() *archiveQueue {
	return &archiveQueue{changed: make(chan struct{})}
}

func (self *archiveQueue) push(archive download.Archive) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.items, self.results = append(self.items, archive), append(self.results,
		make(chan fetchResult, 1))
	close(self.changed)
	self.changed = make(chan struct{})
}

func (self *archiveQueue) close() {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if !self.closed {
		self.closed = true
		close(self.changed)
	}
}

// NOTE: The third result is the channel to wait on while the archive is not listed yet; it is nil
// when the archive is there or when the list is over without it.
func (self *archiveQueue) peek(index int) (download.Archive, chan fetchResult, chan struct{}) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if index < len(self.items) {
		return self.items[index], self.results[index], nil
	} else if self.closed {
		return download.Archive{}, nil, nil
	}
	return download.Archive{}, nil, self.changed
}

func (self *archiveQueue) get(ctx context.Context, index int) (download.Archive,
	chan fetchResult, bool) {
	for {
		archive, results, changed := self.peek(index)
		if changed == nil {
			return archive, results, results != nil
		}
		select {
		case <-changed:
		case <-ctx.Done():
			return download.Archive{}, nil, false
		}
	}
}

// NOTE: Only for the end of the job, when no thread is left: an archive that was downloaded and
// not imported is not kept.
func (self *archiveQueue) drain(discardFunc func(result fetchResult)) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	for _, results := range self.results {
		select {
		case result := <-results:
			discardFunc(result)
		default:
		}
	}
}
