package catalog

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/ferrobit/go-series"
	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/import/download"
	"orion.io/tools/metabox/pkg/market/import/symbols"
	"orion.io/tools/metabox/pkg/market/quote"
)

// NOTE: `From` is the first year to download, 0 takes the whole history of the source. `Folder`
// receives the archives; they stay there only when `Keep` is set.
type DownloadRequest struct {
	Kind    string     `json:"kind"`
	Data    quote.Data `json:"data"`
	Symbols []string   `json:"symbols"`
	From    int        `json:"from"`
	Keep    bool       `json:"keep"`
	Folder  string     `json:"-"`
}

// NOTE: `Archives` counts the archives the job has to import, `Present` those that are in the
// database already, `Reused` those that were taken from the folder without a download and
// `Missing` the periods the source lists but has no archive for.
type DownloadStatus struct {
	Source   string `json:"source"`
	Folder   string `json:"folder"`
	Keep     bool   `json:"keep"`
	Stage    string `json:"stage"`
	Symbol   string `json:"symbol"`
	Archive  string `json:"archive"`
	Archives int    `json:"archives"`
	Finished int    `json:"finished"`
	Fetched  int    `json:"fetched"`
	Reused   int    `json:"reused"`
	Present  int    `json:"present"`
	Missing  int    `json:"missing"`
	Received int64  `json:"received"`
	Loaded   int64  `json:"loaded"`
	Size     int64  `json:"size"`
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
// itself and its format version stay as they are.
type DownloadMark struct {
	Source     string    `toml:"source" json:"source"`
	Archive    string    `toml:"archive" json:"archive"`
	From       time.Time `toml:"from" json:"from"`
	To         time.Time `toml:"to" json:"to"`
	Downloaded time.Time `toml:"downloaded" json:"downloaded"`
	Records    int64     `toml:"records" json:"records"`
}

type downloadMarks struct {
	Archives []DownloadMark `toml:"archives"`
}

// NOTE: `missing` holds the names of the archives the source did not have; the list is kept in
// the folder of the downloads, so that an update does not ask for them again.
type downloadRun struct {
	run     *importRun
	source  download.Source
	request DownloadRequest
	folder  string
	started time.Time
	missing map[string]bool
}

// NOTE: The records of a local database as the download sees them: `unit` is the number of keys
// in a second.
type coverage struct {
	database series.Database
	freeFunc series.FreeFunc
	unit     uint64
	last     uint64
}

const (
	StageListing     = "listing"
	StageDownloading = "downloading"
	StageImporting   = "importing"
	PartSuffix       = ".part"
	MissingName      = "missing.txt"
	DownloadsName    = "downloads.toml"
	MissingAge       = 45 * 24 * time.Hour
	MaxDownloadFails = 3
	MinDownloadYear  = 1970
	MaxDownloadYear  = 9999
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
	}
	request.Symbols = slices.Clone(request.Symbols)
	for index, symbol := range request.Symbols {
		if _, err = downloadName(symbol, request.Data, info.Timeframe); err != nil {
			return JobStatus{}, err
		}
		request.Symbols[index] = strings.ToUpper(symbol)
	}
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
		Download: &DownloadStatus{Source: info.ID, Folder: folder, Keep: request.Keep},
		Started:  time.Now().UTC()}}
	self.jobs[job.status.ID] = job
	run := &downloadRun{source: source, request: request, folder: folder, started: time.Now(),
		missing: make(map[string]bool),
		run: &importRun{catalog: self, job: job, kind: request.Kind, provider: provider,
			auto: true, started: time.Now(), targets: make(map[string]string),
			factory: factory, dictionary: dictionary, tasks: map[string]importTask{},
			database: self.settings, ring: makeImportRing(), acceptFunc: acceptQuotes}}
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
		result.database, result.last = database, state.Last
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
	if self.database == nil {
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
	return self.database != nil && self.last >= self.key(from) && self.last < self.key(to)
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

func (self *Job) loaded(received, size int64) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	status := self.status.Download
	status.Received += received - status.Loaded
	status.Loaded, status.Size = received, size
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
	self.run.job.stage("", "", "")
	self.run.job.end(err)
}

func (self *downloadRun) internalStart(ctx context.Context) error {
	if err := os.MkdirAll(self.folder, 0o755); err != nil {
		return fmt.Errorf("failed to create folder '%v': %w", self.folder, err)
	} else if err = self.load(); err != nil {
		return fmt.Errorf("failed to read folder '%v': %w", self.folder, err)
	}
	var items []download.Archive
	for _, symbol := range self.request.Symbols {
		self.run.job.stage(StageListing, symbol, "")
		listed, present, missing, err := self.plan(ctx, symbol)
		if ctx.Err() != nil {
			return ctx.Err()
		} else if err != nil {
			self.run.job.fail(symbol, err)
			continue
		}
		items = append(items, listed...)
		self.run.job.planned(len(listed), present, missing)
	}
	fails := 0
	for _, item := range items {
		if err := ctx.Err(); err != nil {
			return err
		}
		archive := item
		path, fetched, err := self.obtain(ctx, archive)
		if ctx.Err() != nil {
			return ctx.Err()
		} else if errors.Is(err, download.ErrNoArchive) {
			self.run.job.absent()
			self.remember(archive)
			continue
		} else if err != nil {
			self.run.job.fail(archive.Name, err)
			self.run.job.archived(0, 0)
			if fails++; fails >= MaxDownloadFails {
				return fmt.Errorf("download stopped after (%v) failures in a row: %w", fails, err)
			}
			continue
		}
		fails = 0
		self.run.job.stage(StageImporting, archive.Symbol, archive.Name)
		self.run.symbol = archive.Symbol
		failures, records := self.run.job.failures()
		err = self.run.walk(ctx, path)
		self.run.closePipe()
		moment := time.Now()
		if info, err := os.Stat(path); err == nil && !fetched {
			moment = info.ModTime()
		}
		if fetched && !self.request.Keep {
			_ = os.Remove(path)
		}
		if errors.Is(err, context.Canceled) {
			return err
		} else if err != nil {
			self.run.job.fail(archive.Name, err)
		} else if failed, count := self.run.job.failures(); failed == failures {
			if err = self.mark(archive, moment, count-records); err != nil {
				self.run.job.fail(archive.Name, err)
			}
		}
		if fetched {
			self.run.job.archived(1, 0)
		} else {
			self.run.job.archived(0, 1)
		}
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
func (self *downloadRun) mark(archive download.Archive, moment time.Time, records int64) error {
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
		Records: records})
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

// NOTE: Only an archive that was downloaded after its period was over is complete: the source
// adds no records to it later.
func completeMarks(marks downloadMarks, source string) map[string]bool {
	result := make(map[string]bool)
	for _, mark := range marks.Archives {
		if mark.Source == source && !mark.Downloaded.Before(mark.To) {
			result[mark.Archive] = true
		}
	}
	return result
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
	if archive.To.Add(MissingAge).After(self.started) || self.missing[archive.Name] {
		return
	}
	self.missing[archive.Name] = true
	self.append(MissingName, archive.Name)
}

// NOTE: An archive that was downloaded in full is not taken again while the database holds its
// records, even when the database ends inside it.
func (self *downloadRun) plan(ctx context.Context, symbol string) ([]download.Archive, int, int,
	error) {
	info := self.source.Info()
	name, err := downloadName(symbol, self.request.Data, info.Timeframe)
	if err != nil {
		return nil, 0, 0, err
	}
	state := self.run.catalog.coverage(self.run.kind, self.run.provider, name)
	defer state.freeFunc()
	complete := map[string]bool{}
	if path, err := self.databasePath(symbol); err == nil {
		complete = completeMarks(readMarks(path), info.ID)
	}
	listed, err := self.source.Archives(ctx, self.request.Data, symbol, func(year int) bool {
		return year >= self.request.From && self.needs(state, year)
	})
	if err != nil {
		return nil, 0, 0, err
	}
	var result []download.Archive
	present, missing := 0, 0
	for _, archive := range listed {
		if archive.Year < self.request.From {
			continue
		} else if self.missing[archive.Name] {
			missing++
		} else if !state.wants(archive.From, archive.To, self.started) ||
			complete[archive.Name] && state.has(archive.From, archive.To) {
			present++
		} else {
			result = append(result, archive)
		}
	}
	return result, present, missing, nil
}

func (self *downloadRun) needs(state coverage, year int) bool {
	for month := 1; month <= 12; month++ {
		if from, to := self.source.Period(year, month); state.wants(from, to, self.started) {
			return true
		}
	}
	return false
}

// NOTE: A kept archive is used again only when it was downloaded after its period was over and
// passes the check; any other file of that name is removed. A download goes to a `.part` file
// that gets the name of the archive only after the check. The second result tells that the file
// is a new download.
func (self *downloadRun) obtain(ctx context.Context, archive download.Archive) (string, bool,
	error) {
	path, part := filepath.Join(self.folder, archive.Name), filepath.Join(self.folder,
		archive.Name+PartSuffix)
	if info, err := os.Stat(path); err != nil {
	} else if !info.ModTime().Before(archive.To) && download.CheckZip(path) == nil {
		return path, false, nil
	} else if err = os.Remove(path); err != nil {
		return "", false, fmt.Errorf("failed to remove file '%v': %w", path, err)
	}
	self.run.job.stage(StageDownloading, archive.Symbol, archive.Name)
	file, err := os.Create(part)
	if err != nil {
		return "", false, fmt.Errorf("failed to create file '%v': %w", part, err)
	}
	err = self.source.Fetch(ctx, archive, file, self.run.job.loaded)
	if closeErr := file.Close(); err == nil && closeErr != nil {
		err = fmt.Errorf("failed to close file '%v': %w", part, closeErr)
	}
	if err == nil {
		if err = download.CheckZip(part); err != nil {
			err = fmt.Errorf("downloaded archive is broken: %w", err)
		} else if err = os.Rename(part, path); err == nil {
			return path, true, nil
		} else {
			err = fmt.Errorf("failed to rename file '%v': %w", part, err)
		}
	}
	_ = os.Remove(part)
	return "", false, err
}
