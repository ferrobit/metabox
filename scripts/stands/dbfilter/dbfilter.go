package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unsafe"

	"github.com/ferrobit/go-series"
	"github.com/ferrobit/go-series/v5"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/import/providers"
	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/market/synthetic"
)

type options struct {
	work     string
	codecs   []codec
	ticks    int
	pageSize int
	passes   int
	keep     bool
}

type codec struct {
	compression string
	level       string
}

type sample struct {
	name       string
	data       quote.Data
	recordSize int
	records    []byte
}

type run struct {
	codec  codec
	filter int
	format int
	ratio  float64
	disk   int64
	write  float64
	read   float64
	failed string
}

type stand struct {
	options  options
	buffer   []byte
	failures int
}

const (
	Chunk        = 8192
	Megabyte     = 1e6
	FormatLatest = series.CurrentVersion
	FormatOld    = series.OldestVersion
)

func main() {
	start := time.Now()
	options, files, err := parseOptions()
	if err != nil {
		fmt.Fprintf(os.Stderr, "dbfilter: %v\n", err)
		os.Exit(2)
	}
	stand := &stand{options: options}
	if err = stand.run(files); err != nil {
		fmt.Fprintf(os.Stderr, "dbfilter: %v\n", err)
		os.Exit(2)
	}
	fmt.Printf("done in %.1f s, %v failed\n", time.Since(start).Seconds(), stand.failures)
	if stand.failures != 0 {
		os.Exit(1)
	}
}

func parseOptions() (options, []string, error) {
	result := options{}
	codecs := ""
	flag.StringVar(&result.work, "work", filepath.Join(os.TempDir(), "metabox-dbfilter"),
		"work folder for the databases")
	flag.StringVar(&codecs, "codecs", "s2:fastest,s2:better,zstd:fastest,zstd:default",
		"compression:level pairs, or all for every level of every codec")
	flag.IntVar(&result.ticks, "ticks", 2000000, "synthetic EURUSD ticks when no file is given")
	flag.IntVar(&result.pageSize, "page", series.DefaultFileSize, "page (file) size in bytes")
	flag.IntVar(&result.passes, "passes", 3, "read passes, the median is printed")
	flag.BoolVar(&result.keep, "keep", false, "keep the databases in the work folder")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "usage: dbfilter [options] [file...]\n"+
			"Writes every file (ticks or candles of any import format, e.g. MetaTrader 5 tkc or hcc)\n"+
			"into databases of format %v (the old one, no filter, only its codecs) and %v with every\n"+
			"filter, then reads them back and prints ratio, write and read speed and the check.\n",
			FormatOld, FormatLatest)
		flag.PrintDefaults()
	}
	flag.Parse()
	for _, item := range strings.Split(expandCodecs(codecs), ",") {
		if compression, level, ok := strings.Cut(strings.TrimSpace(item), ":"); !ok {
			return options{}, nil, fmt.Errorf("invalid codec '%v', expected compression:level", item)
		} else {
			result.codecs = append(result.codecs, codec{compression: compression, level: level})
		}
	}
	if result.ticks <= 0 || result.passes <= 0 {
		return options{}, nil, errors.New("ticks and passes must be positive")
	}
	return result, flag.Args(), nil
}

func readSample(factory *imports.Factory, path string) (sample, error) {
	file, err := os.Open(path)
	if err != nil {
		return sample{}, fmt.Errorf("failed to open '%v': %w", path, err)
	}
	defer func() { _ = file.Close() }()
	head := make([]byte, imports.HeadSize)
	count, err := io.ReadFull(file, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		return sample{}, fmt.Errorf("failed to read head of '%v': %w", path, err)
	}
	matches := factory.Detect(path, head[:count])
	if len(matches) == 0 {
		return sample{}, fmt.Errorf("unknown format of '%v'", path)
	} else if _, err = file.Seek(0, io.SeekStart); err != nil {
		return sample{}, fmt.Errorf("failed to rewind '%v': %w", path, err)
	}
	match := matches[0]
	stream, err := imports.Open(match.Importer, imports.Source{Name: path, Symbol: match.Symbol},
		file)
	if err != nil {
		return sample{}, fmt.Errorf("failed to open stream of '%v': %w", path, err)
	}
	result := sample{name: fmt.Sprintf("%v %v (%v)", stream.Symbol(), stream.Data(),
		filepath.Base(path)), data: stream.Data()}
	switch result.data {
	case quote.DataTicks:
		ticks, err := readAll(stream.Read)
		if err != nil {
			return sample{}, fmt.Errorf("failed to read ticks of '%v': %w", path, err)
		}
		result.recordSize, result.records = int(unsafe.Sizeof(quote.Tick{})), recordBytes(ticks)
	case quote.DataCandles:
		rates, err := readAll(stream.ReadRates)
		if err != nil {
			return sample{}, fmt.Errorf("failed to read candles of '%v': %w", path, err)
		}
		result.recordSize, result.records = int(unsafe.Sizeof(quote.MqlRate{})), recordBytes(rates)
	default:
		return sample{}, fmt.Errorf("unexpected data '%v' of '%v'", result.data, path)
	}
	if len(result.records) == 0 {
		return sample{}, fmt.Errorf("no records in '%v'", path)
	}
	return result, nil
}

func syntheticSample(count int) (sample, error) {
	generator, err := synthetic.NewGenerator(synthetic.DefaultOptions())
	if err != nil {
		return sample{}, fmt.Errorf("failed to make generator: %w", err)
	}
	ticks := make([]quote.Tick, count)
	for index := range ticks {
		generator.Next(&ticks[index])
	}
	return sample{name: fmt.Sprintf("synthetic EURUSD %v", quote.DataTicks), data: quote.DataTicks,
		recordSize: int(unsafe.Sizeof(quote.Tick{})), records: recordBytes(ticks)}, nil
}

func readAll[T any](readFunc func(target []T) (int, error)) ([]T, error) {
	result := make([]T, 0, Chunk)
	for {
		result = slices.Grow(result, Chunk)
		count, err := readFunc(result[len(result):cap(result)])
		result = result[:len(result)+count]
		if errors.Is(err, io.EOF) {
			return result, nil
		} else if err != nil {
			return nil, err
		}
	}
}

func recordBytes[T any](records []T) []byte {
	var record T
	return unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(records))),
		len(records)*int(unsafe.Sizeof(record)))
}

func median(values []float64) float64 {
	sorted := slices.Sorted(slices.Values(values))
	return sorted[len(sorted)/2]
}

func expandCodecs(codecs string) string {
	if codecs != "all" {
		return codecs
	}
	result := []string{}
	for _, compression := range []string{series.CompressionS2, series.CompressionZstd,
		series.CompressionMisa77, series.CompressionMisa77EC} {
		for _, level := range series.Levels(compression) {
			result = append(result, compression+":"+level)
		}
	}
	return strings.Join(result, ",")
}

func (self *stand) run(files []string) error {
	var samples []sample
	if len(files) == 0 {
		if result, err := syntheticSample(self.options.ticks); err != nil {
			return fmt.Errorf("failed to make synthetic ticks: %w", err)
		} else {
			samples = append(samples, result)
		}
	}
	factory := providers.NewFactory()
	for _, path := range files {
		start := time.Now()
		result, err := readSample(factory, path)
		if err != nil {
			return fmt.Errorf("failed to read sample: %w", err)
		}
		fmt.Printf("read %v in %.1f s\n", result.name, time.Since(start).Seconds())
		samples = append(samples, result)
	}
	if err := os.MkdirAll(self.options.work, 0o755); err != nil {
		return fmt.Errorf("failed to create work folder '%v': %w", self.options.work, err)
	}
	for index, item := range samples {
		if err := self.measure(index, item); err != nil {
			return fmt.Errorf("failed to measure '%v': %w", item.name, err)
		}
	}
	return nil
}

func (self *stand) measure(index int, item sample) error {
	count := len(item.records) / item.recordSize
	fmt.Printf("\n%v: %v records of %v bytes, %.1f MB, pages of %v KB\n", item.name, count,
		item.recordSize, float64(len(item.records))/Megabyte, self.options.pageSize>>10)
	fmt.Printf("%-14v %-8v %7v %9v %11v %10v  %v\n", "codec", "format", "ratio", "disk MB",
		"write MB/s", "read MB/s", "check")
	for _, codec := range self.options.codecs {
		runs := []run{}
		if slices.Contains([]string{v5.CompressionNone, v5.CompressionS2, v5.CompressionZstd},
			codec.compression) {
			runs = append(runs, run{codec: codec, format: FormatOld})
		}
		for _, filter := range series.Filters() {
			runs = append(runs, run{codec: codec, filter: filter, format: FormatLatest})
		}
		var old run
		for runIndex := range runs {
			current := &runs[runIndex]
			path := filepath.Join(self.options.work, fmt.Sprintf("%v-%v-%v-v%v-f%v", index,
				codec.compression, codec.level, current.format, current.filter))
			if err := self.measureRun(path, item, current); err != nil {
				current.failed = err.Error()
			}
			if current.failed != "" {
				self.failures++
			}
			self.print(current, old)
			if current.format == FormatOld {
				old = *current
			}
			if !self.options.keep {
				if err := os.RemoveAll(path); err != nil {
					return fmt.Errorf("failed to remove '%v': %w", path, err)
				}
			}
		}
	}
	return nil
}

func (self *stand) measureRun(path string, item sample, target *run) error {
	if err := os.RemoveAll(path); err != nil {
		return fmt.Errorf("failed to clear '%v': %w", path, err)
	}
	config := series.Config{FileSize: self.options.pageSize, RecordSize: item.recordSize,
		Compression: target.codec.compression, CompressionLevel: target.codec.level}
	if target.format == FormatLatest {
		config.Type, config.Filter = string(item.data), target.filter
	}
	start := time.Now()
	if err := self.write(path, item, config, target.format); err != nil {
		return fmt.Errorf("failed to write: %w", err)
	}
	elapsed := time.Since(start)
	target.write = float64(len(item.records)) / elapsed.Seconds() / Megabyte
	reads := make([]float64, 0, self.options.passes)
	for range self.options.passes {
		start := time.Now()
		status, err := self.readBack(path, item)
		if err != nil {
			return fmt.Errorf("failed to read: %w", err)
		}
		reads = append(reads, float64(len(item.records))/time.Since(start).Seconds()/Megabyte)
		target.disk, target.ratio = status.FileSize, float64(len(item.records))/
			float64(max(status.FileSize, 1))
	}
	target.read = median(reads)
	return nil
}

func (self *stand) write(path string, item sample, config series.Config, format int) error {
	newFunc := series.New
	if format == FormatOld {
		newFunc = v5.New
	}
	database, freeFunc, err := newFunc(path, series.ModeReadWrite|series.ModeCreate|
		series.ModeExclusive, config)
	defer freeFunc()
	if err != nil {
		return fmt.Errorf("failed to create database '%v': %w", path, err)
	}
	size := Chunk * item.recordSize
	for offset := 0; offset < len(item.records); offset += size {
		chunk := item.records[offset:min(offset+size, len(item.records))]
		if err = database.Write(series.MakeRawSlice(chunk, item.recordSize)); err != nil {
			return fmt.Errorf("failed to write records at %v: %w", offset/item.recordSize, err)
		}
	}
	if err = database.Sync(); err != nil {
		return fmt.Errorf("failed to sync database '%v': %w", path, err)
	}
	return nil
}

func (self *stand) readBack(path string, item sample) (series.Status, error) {
	database, freeFunc, err := series.New(path, series.ModeReadOnly, series.Config{})
	defer freeFunc()
	if err != nil {
		return series.Status{}, fmt.Errorf("failed to open database '%v': %w", path, err)
	}
	size := Chunk * item.recordSize
	if len(self.buffer) < size {
		self.buffer = make([]byte, size)
	}
	target, offset := series.MakeRawSlice(self.buffer[:size], item.recordSize), 0
	for key := uint64(0); ; {
		count, err := database.Read(key, target)
		if err != nil {
			return series.Status{}, fmt.Errorf("failed to read records from %v: %w", key, err)
		}
		data := self.buffer[:count*item.recordSize]
		if end := offset + len(data); end > len(item.records) {
			return series.Status{}, fmt.Errorf("more records than written (%v)",
				end/item.recordSize)
		} else if !bytes.Equal(data, item.records[offset:end]) {
			return series.Status{}, fmt.Errorf("records from %v differ from the written ones",
				offset/item.recordSize)
		}
		offset += len(data)
		if count < Chunk {
			break
		}
		key = binary.NativeEndian.Uint64(data[(count-1)*item.recordSize:]) + 1
	}
	if offset != len(item.records) {
		return series.Status{}, fmt.Errorf("read %v records of %v", offset/item.recordSize,
			len(item.records)/item.recordSize)
	}
	status, err := database.Status()
	if err != nil {
		return series.Status{}, fmt.Errorf("failed to get status of '%v': %w", path, err)
	}
	return status, nil
}

func (self *stand) print(current *run, old run) {
	name := fmt.Sprintf("%v %v", current.codec.compression, current.codec.level)
	format := fmt.Sprintf("v%v", current.format)
	if current.format == FormatLatest {
		format = fmt.Sprintf("v%v f%v", current.format, current.filter)
	}
	if current.failed != "" {
		fmt.Printf("%-14v %-8v FAIL: %v\n", name, format, current.failed)
		return
	}
	gain := ""
	if current.format == FormatLatest && old.failed == "" && old.ratio > 0 {
		gain = fmt.Sprintf("  %.2fx smaller, read %+.0f%%", current.ratio/old.ratio,
			(current.read/old.read-1)*100)
	}
	fmt.Printf("%-14v %-8v %6.2fx %9.2f %11.0f %10.0f  ok%v\n", name, format, current.ratio,
		float64(current.disk)/Megabyte, current.write, current.read, gain)
}
