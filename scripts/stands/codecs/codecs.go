package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/ferrobit/go-series"
)

type options struct {
	work     string
	out      string
	lzbench  string
	cCodecs  string
	cTimes   string
	goCodecs []string
	filters  []string
	zstd     string
	pageSize int
	limit    int
	passes   int
}

type stand struct {
	options  options
	report   strings.Builder
	failures int
}

const (
	Megabyte = 1e6
	Reserve  = 64 // NOTE: Bytes a page keeps free for the header of a filter (decimal scales).
)

const DefaultCCodecs = "memcpy/lz4/lz4hc,9,12/lizard,19,29,39,49/zstd,1,3,9,15,19,22/" +
	"ucl_nrv2b,9/ucl_nrv2d,9/ucl_nrv2e,9/libdeflate,6,12/brotli,5,9,11/gobrrr,9/xz,9/lzma,9/" +
	"fastlzma2,10/lzham,4/kanzi,2,5/lzav,2/zxc/misa77,6/misa77ec,13/lzfse/snappy/" +
	"openzl_le_u64/openzl_le_i64/openzl_serial,7/bzip3,5/ppmd8,6"

func main() {
	start := time.Now()
	options, files, err := parseOptions()
	if err != nil {
		fmt.Fprintf(os.Stderr, "codecs: %v\n", err)
		os.Exit(2)
	}
	stand := &stand{options: options}
	if err = stand.run(files); err != nil {
		fmt.Fprintf(os.Stderr, "codecs: %v\n", err)
		os.Exit(2)
	}
	fmt.Printf("done in %.1f s, %v failed\n", time.Since(start).Seconds(), stand.failures)
	if stand.failures != 0 {
		os.Exit(1)
	}
}

func parseOptions() (options, []string, error) {
	result := options{}
	goCodecs, filters := "", ""
	work := filepath.Join(os.TempDir(), "metabox-codecs")
	flag.StringVar(&result.work, "work", work, "work folder for the filtered pages")
	flag.StringVar(&result.out, "out", filepath.Join(work, "report.md"), "Markdown report")
	flag.StringVar(&result.lzbench, "lzbench", "", "lzbench binary for the C codecs, none: skip")
	flag.StringVar(&result.cCodecs, "c", DefaultCCodecs, "lzbench codecs (its -e)")
	flag.StringVar(&result.cTimes, "ctimes", "-t0,1 -i1,3", "lzbench loops (its -t and -i)")
	flag.StringVar(&goCodecs, "go", strings.Join(goCodecNames(), ","), "Go codecs, all: every one")
	flag.StringVar(&filters, "filters", strings.Join(filterNames(), ","), "filters")
	flag.StringVar(&result.zstd, "zstd", "zstd", "zstd program for zstd-c levels 19 and 22")
	flag.IntVar(&result.pageSize, "page", series.DefaultFileSize, "page (file) size in bytes")
	flag.IntVar(&result.limit, "limit", 16, "MB of pages per sample, spread over the file")
	flag.IntVar(&result.passes, "passes", 3, "decompression passes of the Go codecs, best wins")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "usage: codecs [options] [file...]\n"+
			"Cuts every file (ticks or candles of any import format) into database pages,\n"+
			"filters them and packs every page with Go codecs and with the C codecs of lzbench.\n"+
			"Prints ratio, compression and decompression speed, sorted by decompression speed.\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	if goCodecs == "all" {
		goCodecs = strings.Join(goCodecNames(), ",")
	}
	for _, name := range splitList(goCodecs) {
		if _, ok := findGoCodec(name); !ok {
			return options{}, nil, fmt.Errorf("unknown Go codec '%v'", name)
		}
		result.goCodecs = append(result.goCodecs, name)
	}
	for _, name := range splitList(filters) {
		if _, ok := findFilter(name); !ok {
			return options{}, nil, fmt.Errorf("unknown filter '%v'", name)
		}
		result.filters = append(result.filters, name)
	}
	if result.limit <= 0 || result.passes <= 0 || result.pageSize <= Reserve {
		return options{}, nil, errors.New("limit, passes and page size must be positive")
	} else if result.pageSize%1024 != 0 {
		return options{}, nil, fmt.Errorf("page size (%v) is not a multiple of 1024 (lzbench)",
			result.pageSize)
	}
	return result, flag.Args(), nil
}

func splitList(text string) []string {
	result := []string{}
	for _, item := range strings.Split(text, ",") {
		if item = strings.TrimSpace(item); item != "" {
			result = append(result, item)
		}
	}
	return result
}

func (self *stand) run(files []string) error {
	var samples []sample
	if len(files) == 0 {
		if result, err := syntheticSample(); err != nil {
			return fmt.Errorf("failed to make synthetic ticks: %w", err)
		} else {
			samples = append(samples, result)
		}
	}
	for _, path := range files {
		start := time.Now()
		result, err := readSample(path)
		if err != nil {
			return fmt.Errorf("failed to read sample: %w", err)
		}
		fmt.Printf("read %v in %.1f s\n", result.name, time.Since(start).Seconds())
		samples = append(samples, result)
	}
	if err := os.MkdirAll(self.options.work, 0o755); err != nil {
		return fmt.Errorf("failed to create work folder '%v': %w", self.options.work, err)
	}
	self.reportHeader()
	for index, item := range samples {
		if err := self.measure(index, item); err != nil {
			return fmt.Errorf("failed to measure '%v': %w", item.name, err)
		}
	}
	if err := os.WriteFile(self.options.out, []byte(self.report.String()), 0o644); err != nil {
		return fmt.Errorf("failed to write report '%v': %w", self.options.out, err)
	}
	fmt.Printf("report: %v\n", self.options.out)
	return nil
}

func (self *stand) measure(index int, item sample) error {
	pages := item.pages(self.options.pageSize-Reserve, self.options.limit)
	size := 0
	for _, page := range pages {
		size += len(page)
	}
	title := fmt.Sprintf("%v: %v records of %v bytes, %.1f MB; %v pages of %v KB = %.1f MB",
		item.name, len(item.records)/item.recordSize, item.recordSize,
		float64(len(item.records))/Megabyte, len(pages), self.options.pageSize>>10,
		float64(size)/Megabyte)
	fmt.Printf("\n%v\n", title)
	var results []result
	var notes []string
	for _, name := range self.options.filters {
		filter, _ := findFilter(name)
		start := time.Now()
		filtered, speed, err := self.filterPages(filter, item, pages)
		if err != nil {
			self.failures++
			notes = append(notes, fmt.Sprintf("%v: FAIL: %v", filter.name, err))
			fmt.Printf("filter %v: FAIL: %v\n", filter.name, err)
			continue
		}
		notes = append(notes, fmt.Sprintf("%v decode %.0f MB/s", filter.name, speed))
		fmt.Printf("filter %v: decode %.0f MB/s, %.1f s\n", filter.name, speed,
			time.Since(start).Seconds())
		for _, name := range self.options.goCodecs {
			spec, _ := findGoCodec(name)
			if _, err := exec.LookPath(self.options.zstd); spec.program && err != nil {
				fmt.Printf("  Go %-16v %-6v skipped: no program '%v'\n", name, filter.name,
					self.options.zstd)
				continue
			}
			start := time.Now()
			current := self.measureGo(spec, filter.name, filtered)
			current.filterSpeed = speed
			if current.failed != "" {
				self.failures++
			}
			fmt.Printf("  Go %-16v %-6v %6.2fx %8.1f s  %v\n", current.codec, filter.name,
				current.ratio(), time.Since(start).Seconds(), current.check())
			results = append(results, current)
		}
		if self.options.lzbench == "" || self.options.lzbench == "none" {
			continue
		}
		path := filepath.Join(self.options.work, fmt.Sprintf("%v-%v.pages", index, filter.name))
		start = time.Now()
		cResults, err := self.measureC(path, filter.name, filtered)
		if err != nil {
			self.failures++
			fmt.Printf("  C  lzbench %v: FAIL: %v\n", filter.name, err)
			continue
		}
		for row := range cResults {
			cResults[row].filterSpeed = speed
		}
		fmt.Printf("  C  lzbench %-7v %v codecs %8.1f s\n", filter.name, len(cResults),
			time.Since(start).Seconds())
		results = append(results, cResults...)
	}
	self.printTable(title, notes, results)
	return nil
}
