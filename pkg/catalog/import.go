package catalog

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unsafe"

	"orion.io/tools/metabox/pkg/config"
	"orion.io/tools/metabox/pkg/database/sequence"
	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/utils"
)

const (
	ImportBatch   = 4096
	ImportBuffers = 4
)

const (
	TickSize = int(unsafe.Sizeof(quote.Tick{}))
	RateSize = int(unsafe.Sizeof(quote.MqlRate{}))
)

func (self *Catalog) ImportSymbol(kind, provider, symbol, file string, importer imports.Importer,
	reader io.Reader) (string, int, error) {
	return self.ImportSymbolWith(kind, provider, symbol, file, self.Database(), importer, reader)
}

func (self *Catalog) ImportSymbolWith(kind, provider, symbol, file string, database config.Database,
	importer imports.Importer, reader io.Reader) (string, int, error) {
	path, name, err := self.symbolPath(kind, provider, symbol)
	if err != nil {
		return "", 0, fmt.Errorf("catalog.ImportSymbol failed: %w", err)
	} else if err = database.Validate(); err != nil {
		return "", 0, fmt.Errorf("catalog.ImportSymbol failed: %w: %w", ErrInvalidName, err)
	}
	providerPath, _, _ := self.providerPath(kind, provider)
	if _, err = os.Stat(providerPath); err != nil {
		return "", 0, fmt.Errorf("catalog.ImportSymbol failed to find provider '%v': %w",
			provider, err)
	}
	stream, err := imports.Open(importer, imports.Source{Name: file, Symbol: symbol}, reader)
	if err != nil {
		return "", 0, fmt.Errorf("catalog.ImportSymbol failed to open '%v': %w", file, err)
	} else if stream.Data() == quote.DataCandles {
		if name, count, err := self.importRates(kind, provider, name, stream,
			database.Create(RateSize)); err != nil {
			return "", 0, fmt.Errorf("catalog.ImportSymbol failed: %w", err)
		} else {
			return name, count, nil
		}
	} else if _, err = os.Stat(path); err == nil {
		return "", 0, fmt.Errorf("catalog.ImportSymbol failed: symbol '%v' %w", name,
			os.ErrExist)
	}
	count, err := importTicks(path, stream, database.Create(TickSize))
	if err != nil {
		_ = os.RemoveAll(path)
		return "", 0, fmt.Errorf("catalog.ImportSymbol failed to import '%v': %w", name, err)
	}
	return name, count, nil
}

func QuoteKey(record *quote.Tick) uint64 {
	return binary.NativeEndian.Uint64(utils.MakeSlice(&record.Time))
}

func RatesName(symbol, timeframe string) (string, error) {
	if timeframe == "" {
		return "", fmt.Errorf("%w: timeframe of '%v' is not detected", ErrInvalidName, symbol)
	}
	name, err := NormalizeName(symbol)
	if err != nil {
		return "", err
	} else if suffix := "." + timeframe; strings.HasSuffix(name, suffix) {
		return name, nil
	} else {
		return NormalizeName(name + suffix)
	}
}

func openSequence(path string, mode sequence.Mode, settings sequence.Config) (sequence.Database,
	sequence.FreeFunc, error) {
	return sequence.New(path, mode, settings)
}

func importTicks(path string, stream *imports.Stream, settings sequence.Config) (int, error) {
	database, freeFunc, err := openSequence(path,
		sequence.ModeReadWrite|sequence.ModeCreate|sequence.ModeExclusive, settings)
	defer freeFunc()
	if err != nil {
		return 0, fmt.Errorf("failed to create database '%v': %w", path, err)
	}
	batch, result := make([]quote.Tick, ImportBatch), 0
	for {
		count, err := stream.Read(batch)
		if errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return result, fmt.Errorf("failed to read ticks: %w", err)
		} else if err = database.Write(sequence.MakeSlice(batch[:count])); err != nil {
			return result, fmt.Errorf("failed to write ticks after %v: %w", result, err)
		}
		result += count
	}
	if result == 0 {
		return 0, errors.New("file has no quotes")
	}
	return result, nil
}

func (self *Catalog) importRates(kind, provider, symbol string, stream *imports.Stream,
	settings sequence.Config) (string, int, error) {
	batch := make([]quote.MqlRate, ImportBatch)
	count, err := stream.ReadRates(batch)
	if errors.Is(err, io.EOF) {
		return "", 0, errors.New("file has no candles")
	} else if err != nil {
		return "", 0, fmt.Errorf("failed to read candles: %w", err)
	}
	name, err := RatesName(symbol, imports.Timeframe(batch[:count]))
	if err != nil {
		return "", 0, fmt.Errorf("failed to name candles of '%v': %w", symbol, err)
	}
	path, name, err := self.symbolPath(kind, provider, name)
	if err != nil {
		return "", 0, fmt.Errorf("failed to resolve symbol path: %w", err)
	} else if _, err = os.Stat(path); err == nil {
		return "", 0, fmt.Errorf("symbol '%v' %w", name, os.ErrExist)
	} else if count, err = writeRates(path, stream, batch, count, settings); err != nil {
		_ = os.RemoveAll(path)
		return "", 0, fmt.Errorf("failed to import '%v': %w", name, err)
	}
	return name, count, nil
}

func writeRates(path string, stream *imports.Stream, batch []quote.MqlRate, count int,
	settings sequence.Config) (int, error) {
	database, freeFunc, err := openSequence(path,
		sequence.ModeReadWrite|sequence.ModeCreate|sequence.ModeExclusive, settings)
	defer freeFunc()
	if err != nil {
		return 0, fmt.Errorf("failed to create database '%v': %w", path, err)
	}
	result := 0
	for {
		if err = database.Write(sequence.MakeSlice(batch[:count])); err != nil {
			return result, fmt.Errorf("failed to write candles after %v: %w", result, err)
		}
		result += count
		if count, err = stream.ReadRates(batch); errors.Is(err, io.EOF) {
			return result, nil
		} else if err != nil {
			return result, fmt.Errorf("failed to read candles after %v: %w", result, err)
		}
	}
}
