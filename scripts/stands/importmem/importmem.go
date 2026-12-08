//go:build linux && cgo

package main

/*
#include <malloc.h>

static void read_malloc(size_t* held, size_t* used) {
	struct mallinfo2 info = mallinfo2();
	*held = info.arena + info.hblkhd;
	*used = info.uordblks + info.hblkhd;
}
*/
import "C"

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"runtime/metrics"
	"runtime/pprof"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ferrobit/go-series"
	"orion.io/tools/metabox/pkg/catalog"
	"orion.io/tools/metabox/pkg/config"
	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/import/providers"
	"orion.io/tools/metabox/pkg/market/import/symbols"
	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/market/synthetic"
)

type options struct {
	work        string
	files       int
	symbols     int
	ticks       int
	rounds      int
	idle        time.Duration
	compression string
	level       string
	readers     int
	reads       int
	heap        string
	memory      int64
	keep        bool
}

// NOTE: Anon is the memory of the process itself (Go and C), File the pages of mapped files that
// the kernel may drop at any time; Go and C split Anon by who has asked for it.
type sample struct {
	threads int64
	rss     int64
	anon    int64
	file    int64
	goHeld  int64
	goLive  int64
	cHeld   int64
	cUsed   int64
}

type sampler struct {
	mutex sync.Mutex
	peak  sample
	stop  chan struct{}
	done  chan struct{}
}

const (
	Megabyte = 1 << 20
	Provider = "histdata"
	Interval = 100 * time.Millisecond
)

// NOTE: The FX pairs of HistData.com that the symbol dictionary knows, one database each.
var symbolNames = []string{"EURUSD", "GBPUSD", "USDJPY", "AUDUSD", "USDCHF", "USDCAD", "NZDUSD",
	"EURGBP", "EURJPY", "GBPJPY", "EURCHF", "AUDJPY", "EURAUD", "EURCAD", "GBPCHF", "CADJPY",
	"AUDCAD", "AUDNZD", "CHFJPY", "NZDJPY", "GBPAUD", "EURNZD", "GBPCAD", "AUDCHF", "CADCHF",
	"GBPNZD", "NZDCAD", "NZDCHF"}

var goMetrics = []metrics.Sample{{Name: "/memory/classes/total:bytes"},
	{Name: "/memory/classes/heap/released:bytes"}, {Name: "/memory/classes/heap/objects:bytes"}}

func main() {
	start := time.Now()
	options := parseOptions()
	if err := run(options); err != nil {
		fmt.Fprintf(os.Stderr, "importmem: %v\n", err)
		os.Exit(2)
	}
	fmt.Printf("done in %.1f s\n", time.Since(start).Seconds())
}

func parseOptions() options {
	result := options{}
	flag.StringVar(&result.work, "work", filepath.Join(os.TempDir(), "metabox-importmem"),
		"work folder for the files and the catalog")
	flag.IntVar(&result.files, "files", 4, "synthetic HistData tick files of a symbol, one month "+
		"each")
	flag.IntVar(&result.symbols, "symbols", 1, fmt.Sprintf("symbols, one database each, "+
		"read at once (1 to %v)", len(symbolNames)))
	flag.IntVar(&result.ticks, "ticks", 3000000, "ticks per file")
	flag.IntVar(&result.rounds, "rounds", 2, "imports of the same files one after another")
	flag.DurationVar(&result.idle, "idle", 10*time.Second, "pause after every import")
	flag.StringVar(&result.compression, "compression", "", "compression of the database, "+
		"default from the settings")
	flag.StringVar(&result.level, "level", "", "compression level, default from the settings")
	flag.IntVar(&result.readers, "readers", runtime.GOMAXPROCS(0), "goroutines that read the "+
		"database at once after the imports, as charts do")
	flag.IntVar(&result.reads, "reads", 2, "passes of every reader over the whole database")
	flag.StringVar(&result.heap, "heap", "", "write the heap profile after the reads to this file")
	flag.Int64Var(&result.memory, "memory", 0, "memory limit of all open databases in MB, "+
		"default from defaults.json")
	flag.BoolVar(&result.keep, "keep", false, "keep the work folder")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "usage: importmem [options]\n"+
			"Imports synthetic tick files into a catalog with the default database settings, as\n"+
			"File, Import from Disk does, and prints the memory of the process: the peak of the\n"+
			"import, after the pause, after a garbage collection, after the free memory is given\n"+
			"back by Go, and after the databases are closed, with what the memory pool of the\n"+
			"databases holds. Set GOMAXPROCS to the cores of the computer to check.\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	return result
}

func run(options options) error {
	files, data := filepath.Join(options.work, "files"), filepath.Join(options.work, "data")
	if options.symbols < 1 || options.symbols > len(symbolNames) {
		return fmt.Errorf("unexpected number of symbols (%v)", options.symbols)
	}
	names := symbolNames[:options.symbols]
	if !options.keep {
		defer func() { _ = os.RemoveAll(options.work) }()
	}
	if err := os.RemoveAll(options.work); err != nil {
		return fmt.Errorf("failed to clean work folder '%v': %w", options.work, err)
	} else if err = writeFiles(files, names, options.files, options.ticks); err != nil {
		return fmt.Errorf("failed to write files: %w", err)
	} else if err = os.MkdirAll(data, 0o755); err != nil {
		return fmt.Errorf("failed to create data folder '%v': %w", data, err)
	}
	dictionary, err := symbols.Defaults()
	if err != nil {
		return fmt.Errorf("failed to load dictionary: %w", err)
	}
	settings := config.DefaultDatabase()
	if options.compression != "" {
		settings.Compression, settings.CompressionLevel = options.compression, options.level
	}
	fmt.Printf("GOMAXPROCS %v, %v symbols x %v files x %v ticks, database %v %v, page %v MB, "+
		"cache %v\n", runtime.GOMAXPROCS(0), len(names), options.files, options.ticks,
		settings.Compression, settings.CompressionLevel, settings.PageSize/Megabyte,
		settings.CachePages)
	fmt.Printf("%-24v %8v %8v %8v %8v %8v %8v %8v %8v\n", "MB", "threads", "rss", "anon", "file",
		"go held", "go live", "c held", "c used")
	report("start", measure())
	target := catalog.NewCatalog(data)
	if options.memory > 0 {
		series.SetMemoryLimit(options.memory * Megabyte)
	}
	target.SetDictionary(dictionary)
	if err = target.SetDatabase("", settings); err != nil {
		return fmt.Errorf("failed to set database settings: %w", err)
	}
	freed := false
	defer func() {
		if !freed {
			target.Free()
		}
	}()
	if _, err = target.CreateProvider(catalog.KindTest, Provider); err != nil {
		return fmt.Errorf("failed to create provider: %w", err)
	}
	factory := providers.NewFactory()
	for round := range options.rounds {
		if err = importFiles(target, factory, dictionary, files, round+1); err != nil {
			return err
		}
		time.Sleep(options.idle)
		report(fmt.Sprintf("%v: after %v", round+1, options.idle), measure())
	}
	records := int64(0)
	for _, name := range names {
		if info, err := target.SymbolInfo(catalog.KindTest, Provider, name); err != nil {
			return fmt.Errorf("failed to read symbol '%v': %w", name, err)
		} else {
			records += info.Count
		}
	}
	fmt.Printf("databases: %v, %v records\n", len(names), records)
	if err = readFiles(target, names, options.readers, options.reads); err != nil {
		return err
	}
	time.Sleep(options.idle)
	report(fmt.Sprintf("read: after %v", options.idle), measure())
	reportPool("read: pool")
	runtime.GC()
	report("gc", measure())
	if options.heap != "" {
		if err = writeHeap(options.heap); err != nil {
			return err
		}
	}
	debug.FreeOSMemory()
	report("go gives back", measure())
	target.Free()
	freed = true
	runtime.GC()
	debug.FreeOSMemory()
	report("databases closed", measure())
	reportPool("closed: pool")
	return nil
}

func importFiles(target *catalog.Catalog, factory *imports.Factory,
	dictionary *symbols.Database, files string, round int) error {
	sampler := startSampler()
	began := time.Now()
	status, err := target.StartImport(catalog.ImportRequest{Kind: catalog.KindTest,
		Provider: Provider, Root: files, Auto: true}, factory, dictionary)
	if err != nil {
		sampler.finish()
		return fmt.Errorf("failed to start import: %w", err)
	}
	for status.State == catalog.JobRunning {
		time.Sleep(Interval)
		if status, err = target.JobStatus(status.ID); err != nil {
			sampler.finish()
			return fmt.Errorf("failed to read job: %w", err)
		}
	}
	peak := sampler.finish()
	if status.State != catalog.JobDone || status.Failed != 0 {
		return fmt.Errorf("import %v: %v files failed: %v", status.State, status.Failed,
			strings.Join(status.Errors, "; "))
	}
	fmt.Printf("import %v: %v files, %v ticks in %.1f s\n", round, status.Done, status.Ticks,
		time.Since(began).Seconds())
	report(fmt.Sprintf("%v: peak", round), peak)
	report(fmt.Sprintf("%v: end", round), measure())
	return nil
}

// NOTE: Every reader goes through a whole database from its first record, so the pages are
// unpacked again and again by many threads, as when many charts are open; the readers share the
// symbols in turn.
func readFiles(target *catalog.Catalog, names []string, readers, reads int) error {
	sampler := startSampler()
	began := time.Now()
	counts, failures := make([]int64, readers), make([]error, readers)
	var group sync.WaitGroup
	for index := range readers {
		group.Go(func() {
			buffer := make([]quote.Tick, 1<<16)
			for range reads {
				from := uint64(0)
				for {
					count, err := target.ReadQuotes(catalog.KindTest, Provider,
						names[index%len(names)], from, buffer)
					if err != nil {
						failures[index] = fmt.Errorf("failed to read from %v: %w", from, err)
						return
					} else if count == 0 {
						break
					}
					counts[index] += int64(count)
					from = catalog.QuoteKey(&buffer[count-1]) + 1
				}
			}
		})
	}
	group.Wait()
	peak := sampler.finish()
	total := int64(0)
	for index := range readers {
		if failures[index] != nil {
			return fmt.Errorf("reader %v: %w", index, failures[index])
		}
		total += counts[index]
	}
	elapsed := time.Since(began).Seconds()
	fmt.Printf("read: %v readers x %v passes, %v ticks in %.1f s, %.0f MB/s of records\n",
		readers, reads, total, elapsed, float64(total*int64(catalog.TickSize))/elapsed/Megabyte)
	report("read: peak", peak)
	report("read: end", measure())
	reportPool("read: end pool")
	return nil
}

func writeHeap(path string) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create heap profile '%v': %w", path, err)
	} else if err = pprof.WriteHeapProfile(file); err != nil {
		_ = file.Close()
		return fmt.Errorf("failed to write heap profile '%v': %w", path, err)
	}
	return file.Close()
}

func writeFiles(folder string, names []string, count, ticks int) error {
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return fmt.Errorf("failed to create '%v': %w", folder, err)
	}
	options := synthetic.DefaultOptions()
	generator, err := synthetic.NewGenerator(options)
	if err != nil {
		return fmt.Errorf("failed to make generator: %w", err)
	}
	zone := time.FixedZone("EST", -5*60*60)
	for _, name := range names {
		for index := range count {
			month := options.Start.AddDate(0, index, 0)
			path := filepath.Join(folder, fmt.Sprintf("DAT_ASCII_%v_T_%v.csv", name,
				month.Format("200601")))
			if err = writeFile(path, generator, ticks, zone); err != nil {
				return fmt.Errorf("failed to write '%v': %w", path, err)
			}
		}
	}
	return nil
}

func writeFile(path string, generator *synthetic.Generator, count int, zone *time.Location) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	writer := bufio.NewWriterSize(file, Megabyte)
	var tick quote.Tick
	line := make([]byte, 0, 64)
	for range count {
		generator.Next(&tick)
		moment := tick.Time.DateTime().In(zone)
		line = moment.AppendFormat(line[:0], "20060102 150405")
		line = fmt.Appendf(line, "%03d,", moment.Nanosecond()/int(time.Millisecond))
		line = strconv.AppendFloat(line, float64(tick.Price.Bid), 'f', 5, 64)
		line = append(line, ',')
		line = strconv.AppendFloat(line, float64(tick.Price.Ask), 'f', 5, 64)
		line = append(line, ",0\n"...)
		if _, err = writer.Write(line); err != nil {
			_ = file.Close()
			return fmt.Errorf("failed to write line: %w", err)
		}
	}
	if err = writer.Flush(); err != nil {
		_ = file.Close()
		return fmt.Errorf("failed to flush: %w", err)
	}
	return file.Close()
}

func startSampler() *sampler {
	result := &sampler{peak: measure(), stop: make(chan struct{}), done: make(chan struct{})}
	go result.loop()
	return result
}

func (self *sampler) loop() {
	defer close(self.done)
	ticker := time.NewTicker(Interval)
	defer ticker.Stop()
	for {
		select {
		case <-self.stop:
			return
		case <-ticker.C:
			current := measure()
			self.mutex.Lock()
			self.peak = self.peak.max(current)
			self.mutex.Unlock()
		}
	}
}

func (self *sampler) finish() sample {
	close(self.stop)
	<-self.done
	self.mutex.Lock()
	defer self.mutex.Unlock()
	return self.peak.max(measure())
}

func (self sample) max(other sample) sample {
	return sample{threads: max(self.threads, other.threads), rss: max(self.rss, other.rss),
		anon: max(self.anon, other.anon), file: max(self.file, other.file),
		goHeld: max(self.goHeld, other.goHeld),
		goLive: max(self.goLive, other.goLive), cHeld: max(self.cHeld, other.cHeld),
		cUsed: max(self.cUsed, other.cUsed)}
}

func measure() sample {
	result := sample{}
	if data, err := os.ReadFile("/proc/self/status"); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			name, value, _ := strings.Cut(line, ":")
			fields := strings.Fields(value)
			if len(fields) == 0 {
				continue
			}
			kilobytes, _ := strconv.ParseInt(fields[0], 10, 64)
			switch name {
			case "VmRSS":
				result.rss = kilobytes << 10
			case "RssAnon":
				result.anon = kilobytes << 10
			case "RssFile":
				result.file = kilobytes << 10
			case "Threads":
				result.threads = kilobytes
			}
		}
	}
	metrics.Read(goMetrics)
	result.goHeld = int64(goMetrics[0].Value.Uint64() - goMetrics[1].Value.Uint64())
	result.goLive = int64(goMetrics[2].Value.Uint64())
	var held, used C.size_t
	C.read_malloc(&held, &used)
	result.cHeld, result.cUsed = int64(held), int64(used)
	return result
}

func reportPool(title string) {
	status := series.Memory()
	fmt.Printf("%-24v limit %v, need %v, cached %v, free %v MB; scratch %v, slots %v, "+
		"databases %v\n", title, status.Limit/Megabyte, status.Need/Megabyte,
		status.Cached/Megabyte, status.Free/Megabyte, status.Scratch, status.Slots,
		status.Databases)
}

func report(title string, value sample) {
	fmt.Printf("%-24v %8v %8v %8v %8v %8v %8v %8v %8v\n", title, value.threads,
		value.rss/Megabyte, value.anon/Megabyte, value.file/Megabyte, value.goHeld/Megabyte,
		value.goLive/Megabyte, value.cHeld/Megabyte, value.cUsed/Megabyte)
}
