package catalog

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
	"unsafe"

	"orion.io/tools/metabox/pkg/config"
	"orion.io/tools/metabox/pkg/database/series"
	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/utils"
)

type ImportOptions struct {
	Database config.Database
	Separate bool
}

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
	return self.ImportSymbolWith(kind, provider, symbol, file,
		ImportOptions{Database: self.Database()}, importer, reader)
}

func (self *Catalog) ImportSymbolWith(kind, provider, symbol, file string, options ImportOptions,
	importer imports.Importer, reader io.Reader) (string, int, error) {
	name, count, err := self.internalImportSymbol(kind, provider, symbol, file, options, importer,
		reader)
	if err != nil {
		return "", 0, fmt.Errorf("catalog.ImportSymbol failed: %w", err)
	}
	return self.SymbolName(name), count, nil
}

func (self *Catalog) internalImportSymbol(kind, provider, symbol, file string,
	options ImportOptions, importer imports.Importer, reader io.Reader) (string, int, error) {
	_, name, err := self.symbolPath(kind, provider, symbol)
	if err != nil {
		return "", 0, err
	} else if err = options.Database.Validate(); err != nil {
		return "", 0, fmt.Errorf("%w: %w", ErrInvalidName, err)
	}
	providerPath, _, _ := self.providerPath(kind, provider)
	if _, err = os.Stat(providerPath); err != nil {
		return "", 0, fmt.Errorf("failed to find provider '%v': %w", provider, err)
	}
	stream, err := imports.Open(importer, imports.Source{Name: file, Symbol: symbol}, reader)
	if err != nil {
		return "", 0, fmt.Errorf("failed to open '%v': %w", file, err)
	} else if stream.Data() == quote.DataCandles {
		return self.importRates(kind, provider, name, symbol, stream, options)
	} else if name, err = self.targetName(kind, provider, name, options.Separate,
		time.Now()); err != nil {
		return "", 0, fmt.Errorf("failed to name database of '%v': %w", symbol, err)
	}
	count, err := self.importTicks(kind, provider, name, symbol, stream, options.Database)
	if err != nil {
		return "", 0, fmt.Errorf("failed to import '%v': %w", name, err)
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
	name, err := NormalizeSymbol(symbol)
	if err != nil {
		return "", err
	} else if suffix := "." + timeframe; len(name) > len(suffix) &&
		strings.EqualFold(name[len(name)-len(suffix):], suffix) {
		return name[:len(name)-len(suffix)] + suffix, nil
	} else {
		return NormalizeSymbol(name + suffix)
	}
}

func openSeries(path string, mode series.Mode, settings series.Config) (series.Database,
	series.FreeFunc, error) {
	return series.New(path, mode, settings)
}

// NOTE: A failed import removes only the database it has created itself.
func (self *Catalog) openTarget(kind, provider, name, instrument string, recordSize int,
	database config.Database) (series.Database, series.FreeFunc, func(), error) {
	path, _, err := self.symbolPath(kind, provider, name)
	if err != nil {
		return nil, series.NilFreeFunc, func() {}, err
	}
	discard := func() {}
	if _, err = self.retire(kind, provider, name); err != nil {
		return nil, series.NilFreeFunc, discard, err
	} else if _, err = os.Stat(path); errors.Is(err, os.ErrNotExist) {
		discard = func() { _ = os.RemoveAll(path) }
	}
	result, freeFunc, err := self.openWriter(kind, provider, name, instrument, recordSize,
		database)
	return result, freeFunc, discard, err
}

func (self *Catalog) importTicks(kind, provider, name, instrument string,
	stream *imports.Stream, settings config.Database) (int, error) {
	database, freeFunc, discard, err := self.openTarget(kind, provider, name, instrument,
		TickSize, settings)
	dispose := true
	defer func() {
		if dispose {
			discard()
		}
	}()
	defer freeFunc()
	if err != nil {
		return 0, err
	}
	batch, result := make([]quote.Tick, ImportBatch), 0
	for {
		count, err := stream.Read(batch)
		if errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return result, fmt.Errorf("failed to read ticks: %w", err)
		} else if err = database.Write(series.MakeSlice(batch[:count])); err != nil {
			return result, fmt.Errorf("failed to write ticks after %v: %w", result, err)
		}
		result += count
	}
	if result == 0 {
		return 0, errors.New("file has no quotes")
	}
	dispose = false
	return result, nil
}

func (self *Catalog) importRates(kind, provider, symbol, instrument string,
	stream *imports.Stream, options ImportOptions) (string, int, error) {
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
	} else if name, err = self.targetName(kind, provider, name, options.Separate,
		time.Now()); err != nil {
		return "", 0, fmt.Errorf("failed to name database of '%v': %w", symbol, err)
	}
	database, freeFunc, discard, err := self.openTarget(kind, provider, name, instrument,
		RateSize, options.Database)
	dispose := true
	defer func() {
		if dispose {
			discard()
		}
	}()
	defer freeFunc()
	if err != nil {
		return "", 0, fmt.Errorf("failed to import '%v': %w", name, err)
	} else if count, err = writeRates(database, stream, batch, count); err != nil {
		return "", 0, fmt.Errorf("failed to import '%v': %w", name, err)
	}
	dispose = false
	return name, count, nil
}

func writeRates(database series.Database, stream *imports.Stream, batch []quote.MqlRate,
	count int) (int, error) {
	result := 0
	var err error
	for {
		if err = database.Write(series.MakeSlice(batch[:count])); err != nil {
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
