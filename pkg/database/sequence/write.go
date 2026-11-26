package sequence

import (
	"fmt"
	"os"
	"slices"

	"orion.io/tools/metabox/pkg/market/base/quote"
)

func (database *fileDatabase) Write(data []byte) error {
	if err := database.write(data); err != nil {
		return fmt.Errorf("sequence.Write failed: %w", err)
	}
	return nil
}

func (database *fileDatabase) WriteQuotes(quotes []quote.Quote) error {
	if database.config.RecordSize != QuoteSize {
		return fmt.Errorf("sequence.WriteQuotes failed: record size is not quote size (%v)",
			database.config.RecordSize)
	}
	return database.Write(quoteBytes(quotes))
}

func (database *fileDatabase) write(data []byte) error {
	recordSize := database.config.RecordSize
	if len(data)%recordSize != 0 {
		return fmt.Errorf("data size is not a multiple of record size (%v)", len(data))
	} else if err := database.checkOrder(data); err != nil {
		return fmt.Errorf("failed to check record order: %w", err)
	}
	capacity := database.config.FileSize / recordSize
	for offset := 0; offset < len(data); {
		length := len(database.files)
		if length == 0 || database.files[length-1].count == capacity {
			start := database.recordKey(data[offset:], 0)
			database.files = append(database.files, dataFile{start: start})
			length++
		}
		file := &database.files[length-1]
		count := min(capacity-file.count, (len(data)-offset)/recordSize)
		if err := database.append(*file, data[offset:offset+count*recordSize]); err != nil {
			database.files = slices.DeleteFunc(database.files, func(file dataFile) bool {
				return file.count == 0
			})
			return fmt.Errorf("failed to append %v records: %w", count, err)
		}
		file.count += count
		offset += count * recordSize
		database.last = database.recordKey(data[offset-recordSize:], 0)
	}
	return nil
}

func (database *fileDatabase) append(file dataFile, data []byte) error {
	path := database.filePath(file)
	if file.count == 0 {
		if created, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o644); err != nil {
			return fmt.Errorf("failed to create data file '%v': %w", path, err)
		} else if err = created.Close(); err != nil {
			return fmt.Errorf("failed to close data file '%v': %w", path, err)
		}
	}
	offset := file.count * database.config.RecordSize
	target, freeFunc, err := mapFile(path, offset+len(data), true)
	defer freeFunc()
	if err != nil {
		return fmt.Errorf("failed to map data file '%v': %w", path, err)
	}
	copy(target[offset:], data)
	return nil
}

func (database *fileDatabase) checkOrder(data []byte) error {
	count := len(data) / database.config.RecordSize
	previous, hasPrevious := database.last, len(database.files) != 0
	for index := range count {
		key := database.recordKey(data, index)
		if hasPrevious && key <= previous {
			return fmt.Errorf("record %v key '%v' is not greater than '%v'", index, key, previous)
		}
		previous, hasPrevious = key, true
	}
	return nil
}
