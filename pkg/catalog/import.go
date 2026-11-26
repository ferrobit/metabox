package catalog

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"

	"orion.io/tools/metabox/pkg/database/sequence"
	"orion.io/tools/metabox/pkg/market/imports"
	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/utils"
)

const ImportBatch = 4096

func (self *Catalog) ImportSymbol(kind, provider, symbol, file string, importer imports.Importer,
	reader io.Reader) (string, int, error) {
	path, name, err := self.symbolPath(kind, provider, symbol)
	if err != nil {
		return "", 0, fmt.Errorf("catalog.ImportSymbol failed: %w", err)
	}
	providerPath, _, _ := self.providerPath(kind, provider)
	if _, err = os.Stat(providerPath); err != nil {
		return "", 0, fmt.Errorf("catalog.ImportSymbol failed to find provider '%v': %w",
			provider, err)
	} else if _, err = os.Stat(path); err == nil {
		return "", 0, fmt.Errorf("catalog.ImportSymbol failed: symbol '%v' %w", name,
			os.ErrExist)
	}
	stream, err := imports.Open(importer, imports.Source{Name: file, Symbol: symbol}, reader)
	if err != nil {
		return "", 0, fmt.Errorf("catalog.ImportSymbol failed to open '%v': %w", file, err)
	}
	count, err := importTicks(path, stream)
	if err != nil {
		_ = os.RemoveAll(path)
		return "", 0, fmt.Errorf("catalog.ImportSymbol failed to import '%v': %w", name, err)
	}
	return name, count, nil
}

func importTicks(path string, stream *imports.Stream) (int, error) {
	database, freeFunc, err := sequence.New(path,
		sequence.ModeReadWrite|sequence.ModeCreate|sequence.ModeExclusive, sequence.Config{})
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

func QuoteKey(record *quote.Tick) uint64 {
	return binary.NativeEndian.Uint64(utils.MakeSlice(&record.Time))
}
