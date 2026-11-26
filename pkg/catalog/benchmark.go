package catalog

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"sync"
	"time"

	"orion.io/tools/metabox/pkg/config"
	"orion.io/tools/metabox/pkg/database/sequence"
	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/utils"
)

type BenchmarkRequest struct {
	Database config.Database `json:"database"`
	DataSize int64           `json:"dataSize"`
}

type BenchmarkStatus struct {
	ID          int                      `json:"id"`
	State       string                   `json:"state"`
	Cores       int                      `json:"cores"`
	DataSize    int64                    `json:"dataSize"`
	PageSizes   []int                    `json:"pageSizes"`
	MaxPrefetch int                      `json:"maxPrefetch"`
	Steps       []sequence.BenchmarkStep `json:"steps"`
	Result      *config.Database         `json:"result"`
	Error       string                   `json:"error,omitempty"`
	Started     time.Time                `json:"started"`
	Finished    time.Time                `json:"finished"`
}

type benchmarkJob struct {
	mutex  sync.Mutex
	status BenchmarkStatus
	cancel context.CancelFunc
}

type tickGenerator struct {
	source *rand.PCG
	random *rand.Rand
	tick   quote.Tick
	time   uint64
	price  float64
}

const (
	DefaultBenchmarkData = sequence.DefaultBenchmarkData
	MinBenchmarkData     = 1 << 20
	MaxBenchmarkData     = 4 << 30
	GeneratorSeed        = 20240101
	GeneratorStart       = 1704067200000000
	GeneratorPrice       = 1.1
	GeneratorSpread      = 0.00012
	GeneratorDigits      = 1e5
)

var ErrBenchmarkBusy = errors.New("benchmark is already running")

func BenchmarkPageSizes() []int {
	return []int{sequence.DefaultFileSize, 2 * sequence.DefaultFileSize,
		4 * sequence.DefaultFileSize}
}

func (self *Catalog) StartBenchmark(request BenchmarkRequest) (BenchmarkStatus, error) {
	result, err := self.internalStartBenchmark(request)
	if err != nil {
		return BenchmarkStatus{}, fmt.Errorf("catalog.StartBenchmark failed: %w", err)
	}
	return result, nil
}

func (self *Catalog) internalStartBenchmark(request BenchmarkRequest) (BenchmarkStatus, error) {
	if request.DataSize == 0 {
		request.DataSize = DefaultBenchmarkData
	}
	if err := request.Database.Validate(); err != nil {
		return BenchmarkStatus{}, fmt.Errorf("%w: %w", ErrInvalidName, err)
	} else if request.DataSize < MinBenchmarkData || request.DataSize > MaxBenchmarkData {
		return BenchmarkStatus{}, fmt.Errorf("%w: data size (%v) is out of range",
			ErrInvalidName, request.DataSize)
	}
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if self.benchmark != nil && self.benchmark.Status().State == JobRunning {
		return BenchmarkStatus{}, ErrBenchmarkBusy
	}
	for _, job := range self.jobs {
		if job.Status().State == JobRunning {
			return BenchmarkStatus{}, ErrBusy
		}
	}
	if err := os.MkdirAll(self.root, 0o755); err != nil {
		return BenchmarkStatus{}, fmt.Errorf("failed to create directory '%v': %w", self.root,
			err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	self.benchmarkIndex++
	cores := runtime.NumCPU()
	job := &benchmarkJob{cancel: cancel, status: BenchmarkStatus{ID: self.benchmarkIndex,
		State: JobRunning, Cores: cores, DataSize: request.DataSize,
		PageSizes: BenchmarkPageSizes(), MaxPrefetch: min(2*cores, config.MaxPrefetch),
		Steps: []sequence.BenchmarkStep{}, Started: time.Now().UTC()}}
	self.benchmark = job
	options := sequence.BenchmarkOptions{Config: request.Database.Create(TickSize),
		DataSize: request.DataSize, FileSizes: job.status.PageSizes,
		MaxPrefetch: job.status.MaxPrefetch, Generate: makeTickGenerator().generate}
	self.running.Add(1)
	go func() {
		defer self.running.Done()
		defer cancel()
		job.run(ctx, self.root, request.Database, options)
	}()
	return job.Status(), nil
}

func (self *Catalog) BenchmarkStatus() (BenchmarkStatus, error) {
	self.mutex.Lock()
	job := self.benchmark
	self.mutex.Unlock()
	if job == nil {
		return BenchmarkStatus{}, fmt.Errorf("catalog.BenchmarkStatus failed: benchmark %w",
			os.ErrNotExist)
	}
	return job.Status(), nil
}

func (self *Catalog) CancelBenchmark() (BenchmarkStatus, error) {
	self.mutex.Lock()
	job := self.benchmark
	self.mutex.Unlock()
	if job == nil {
		return BenchmarkStatus{}, fmt.Errorf("catalog.CancelBenchmark failed: benchmark %w",
			os.ErrNotExist)
	}
	job.cancel()
	return job.Status(), nil
}

func (self *benchmarkJob) Status() BenchmarkStatus {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	result := self.status
	result.PageSizes, result.Steps = slices.Clone(result.PageSizes), slices.Clone(result.Steps)
	if result.Result != nil {
		database := *result.Result
		result.Result = &database
	}
	return result
}

func (self *benchmarkJob) run(ctx context.Context, root string, database config.Database,
	options sequence.BenchmarkOptions) {
	settings, err := sequence.Benchmark(ctx, root, options, self.progress)
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.status.Finished = time.Now().UTC()
	if errors.Is(err, context.Canceled) {
		self.status.State = JobCancelled
	} else if err != nil {
		self.status.State, self.status.Error = JobFailed, err.Error()
	} else {
		result := database
		result.PageSize, result.Prefetch = settings.FileSize, settings.Prefetch
		if settings.CacheFiles > 0 {
			result.CachePages = min(settings.CacheFiles, config.MaxCachePages)
		}
		self.status.State, self.status.Result = JobDone, &result
	}
}

func (self *benchmarkJob) progress(step sequence.BenchmarkStep) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.status.Steps = append(self.status.Steps, step)
}

func makeTickGenerator() *tickGenerator {
	source := rand.NewPCG(GeneratorSeed, GeneratorSeed)
	return &tickGenerator{source: source, random: rand.New(source)}
}

func (self *tickGenerator) generate(index int, record []byte) {
	if index == 0 || self.time == 0 {
		self.source.Seed(GeneratorSeed, GeneratorSeed)
		self.time, self.price = GeneratorStart, GeneratorPrice
	}
	self.time += 1000 + self.random.Uint64N(500000)
	self.price += (self.random.Float64() - 0.5) * 0.0002
	self.price += (GeneratorPrice - self.price) * 0.0001
	bid := math.Round(self.price*GeneratorDigits) / GeneratorDigits
	self.tick.Time = quote.NewTime(self.time, 0)
	self.tick.Price.Bid = quote.Double(bid)
	self.tick.Price.Ask = quote.Double(math.Round((bid+GeneratorSpread)*GeneratorDigits) /
		GeneratorDigits)
	copy(record, utils.MakeSlice(&self.tick))
}
