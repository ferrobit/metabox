package catalog

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"
	"slices"
	"sync"
	"time"

	"github.com/ferrobit/go-series"
	"orion.io/tools/metabox/pkg/app"
	"orion.io/tools/metabox/pkg/config"
	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/market/synthetic"
)

type BenchmarkRequest struct {
	Database config.Database `json:"database"`
	DataSize int64           `json:"dataSize"`
}

type BenchmarkStatus struct {
	ID          int                    `json:"id"`
	State       string                 `json:"state"`
	Cores       int                    `json:"cores"`
	DataSize    int64                  `json:"dataSize"`
	PageSizes   []int                  `json:"pageSizes"`
	MaxPrefetch int                    `json:"maxPrefetch"`
	Steps       []series.BenchmarkStep `json:"steps"`
	Result      *config.Database       `json:"result"`
	Error       string                 `json:"error,omitempty"`
	Started     time.Time              `json:"started"`
	Finished    time.Time              `json:"finished"`
}

type benchmarkJob struct {
	mutex  sync.Mutex
	status BenchmarkStatus
	cancel context.CancelFunc
}

const (
	MinBenchmarkData = 1 << 20
	MaxBenchmarkData = 4 << 30
)

var ErrBenchmarkBusy = errors.New("benchmark is already running")

func BenchmarkPageSizes() []int {
	return append([]int{series.DefaultFileSize / 16, series.DefaultFileSize / 8},
		series.BenchmarkFileSizes()...)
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
		request.DataSize = config.DefaultBenchmarkSize()
	}
	if err := request.Database.Validate(); err != nil {
		return BenchmarkStatus{}, fmt.Errorf("%w: %w", ErrInvalidName, err)
	} else if request.DataSize < MinBenchmarkData || request.DataSize > MaxBenchmarkData {
		return BenchmarkStatus{}, fmt.Errorf("%w: data size (%v) is out of range",
			ErrInvalidName, request.DataSize)
	}
	generator, err := synthetic.NewGenerator(synthetic.DefaultOptions())
	if err != nil {
		return BenchmarkStatus{}, fmt.Errorf("failed to create tick generator: %w", err)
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
	maxPrefetch := min(cores, config.MaxPrefetch)
	job := &benchmarkJob{cancel: cancel, status: BenchmarkStatus{ID: self.benchmarkIndex,
		State: JobRunning, Cores: cores, DataSize: request.DataSize,
		PageSizes: BenchmarkPageSizes(), MaxPrefetch: maxPrefetch,
		Steps: []series.BenchmarkStep{}, Started: time.Now().UTC()}}
	self.benchmark = job
	// NOTE: Extra above MaxPrefetch turns off the early stop, so every page size is measured
	// with every prefetch from 0 to the number of cores.
	options := series.BenchmarkOptions{Config: request.Database.Create(quote.DataTicks, TickSize),
		DataSize: request.DataSize, FileSizes: job.status.PageSizes, MaxPrefetch: maxPrefetch,
		Extra: float64(maxPrefetch + 1), Generate: generator.Fill}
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
	options series.BenchmarkOptions) {
	settings, err := series.Benchmark(ctx, root, options, self.progress)
	app.ReleaseMemory()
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

func (self *benchmarkJob) progress(step series.BenchmarkStep) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.status.Steps = append(self.status.Steps, step)
}
