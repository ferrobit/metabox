package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/import/providers"
	"orion.io/tools/metabox/pkg/market/quote"
)

const Chunk = 8192

// NOTE: readTicks reads the bid of every tick of a file of any import format.
func readTicks(path string) ([]tick, string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, "", fmt.Errorf("failed to open '%v': %w", path, err)
	}
	defer func() { _ = file.Close() }()
	head := make([]byte, imports.HeadSize)
	count, err := io.ReadFull(file, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, "", fmt.Errorf("failed to read head of '%v': %w", path, err)
	}
	matches := providers.NewFactory().Detect(path, head[:count])
	if len(matches) == 0 {
		return nil, "", fmt.Errorf("unknown format of '%v'", path)
	} else if _, err = file.Seek(0, io.SeekStart); err != nil {
		return nil, "", fmt.Errorf("failed to rewind '%v': %w", path, err)
	}
	match := matches[0]
	stream, err := imports.Open(match.Importer, imports.Source{Name: path, Symbol: match.Symbol},
		file)
	if err != nil {
		return nil, "", fmt.Errorf("failed to open stream of '%v': %w", path, err)
	} else if stream.Data() != quote.DataTicks {
		return nil, "", fmt.Errorf("unexpected data '%v' of '%v', expected ticks", stream.Data(),
			path)
	}
	result, buffer := []tick{}, make([]quote.Tick, Chunk)
	for {
		count, err := stream.Read(buffer)
		for index := range count {
			result = append(result, tick{microsecond: buffer[index].Time.Microsecond(),
				bid: float64(buffer[index].Price.Bid)})
		}
		if errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, "", fmt.Errorf("failed to read ticks of '%v': %w", path, err)
		}
	}
	if len(result) < 1000 {
		return nil, "", fmt.Errorf("too few ticks (%v) in '%v'", len(result), path)
	}
	return result, fmt.Sprintf("%v (%v)", stream.Symbol(), filepath.Base(path)), nil
}

func parsePeriod(text string) (float64, error) {
	period, err := quote.ParsePeriod(text)
	if err != nil {
		return 0, err
	}
	return period.Seconds(), nil
}
