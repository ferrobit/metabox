package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"unsafe"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/import/providers"
	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/market/synthetic"
)

type sample struct {
	name       string
	recordSize int
	records    []byte
}

const (
	Chunk          = 8192
	SyntheticTicks = 2000000
)

func readSample(path string) (sample, error) {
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
	matches := providers.NewFactory().Detect(path, head[:count])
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
		filepath.Base(path))}
	switch data := stream.Data(); data {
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
		return sample{}, fmt.Errorf("unexpected data '%v' of '%v'", data, path)
	}
	if len(result.records) == 0 {
		return sample{}, fmt.Errorf("no records in '%v'", path)
	} else if result.recordSize%FieldSize != 0 {
		return sample{}, fmt.Errorf("records of %v bytes are not of %v-byte fields",
			result.recordSize, FieldSize)
	}
	return result, nil
}

func syntheticSample() (sample, error) {
	generator, err := synthetic.NewGenerator(synthetic.DefaultOptions())
	if err != nil {
		return sample{}, fmt.Errorf("failed to make generator: %w", err)
	}
	ticks := make([]quote.Tick, SyntheticTicks)
	for index := range ticks {
		generator.Next(&ticks[index])
	}
	return sample{name: fmt.Sprintf("synthetic EURUSD %v", quote.DataTicks),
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

// NOTE: Pages hold whole records as the pages of the database do; with more pages than the
// limit takes, the pages are taken evenly from the whole file.
func (self sample) pages(pageSize, limit int) [][]byte {
	size := pageSize / self.recordSize * self.recordSize
	total := (len(self.records) + size - 1) / size
	count := min(total, max(1, (limit*Megabyte+size-1)/size))
	result := make([][]byte, 0, count)
	for index := range count {
		offset := index * total / count * size
		result = append(result, self.records[offset:min(offset+size, len(self.records))])
	}
	return result
}
