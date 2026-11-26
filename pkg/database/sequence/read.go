package sequence

import (
	"fmt"
	"slices"

	"orion.io/tools/metabox/pkg/market/base/quote"
)

func (database *fileDatabase) Read(key uint64, buffer []byte) (int, error) {
	count, err := database.read(key, buffer)
	if err != nil {
		return count, fmt.Errorf("sequence.Read failed: %w", err)
	}
	return count, nil
}

func (database *fileDatabase) ReadQuotes(key uint64, quotes []quote.Quote) (int, error) {
	if database.config.RecordSize != QuoteSize {
		return 0, fmt.Errorf("sequence.ReadQuotes failed: record size is not quote size (%v)",
			database.config.RecordSize)
	}
	return database.Read(key, quoteBytes(quotes))
}

func (database *fileDatabase) read(key uint64, buffer []byte) (int, error) {
	recordSize := database.config.RecordSize
	if len(buffer)%recordSize != 0 {
		return 0, fmt.Errorf("buffer size is not a multiple of record size (%v)", len(buffer))
	}
	limit, result := len(buffer)/recordSize, 0
	fileIdx, found := slices.BinarySearchFunc(database.files, key,
		func(file dataFile, key uint64) int {
			return compareKeys(file.start, key)
		})
	if !found {
		fileIdx = max(fileIdx-1, 0)
	}
	for ; fileIdx < len(database.files) && result < limit; fileIdx++ {
		file := database.files[fileIdx]
		path := database.filePath(file)
		if count, err := database.readFile(file, key, buffer[result*recordSize:]); err != nil {
			return result, fmt.Errorf("failed to read data file '%v': %w", path, err)
		} else {
			result += count
		}
	}
	return result, nil
}

func (database *fileDatabase) readFile(file dataFile, key uint64, buffer []byte) (int, error) {
	recordSize := database.config.RecordSize
	path := database.filePath(file)
	source, freeFunc, err := mapFile(path, file.count*recordSize, false)
	defer freeFunc()
	if err != nil {
		return 0, fmt.Errorf("failed to map data file '%v': %w", path, err)
	}
	position := 0
	if key > file.start {
		position = database.searchRecord(source, file.count, key)
	}
	count := min(file.count-position, len(buffer)/recordSize)
	copy(buffer, source[position*recordSize:(position+count)*recordSize])
	return count, nil
}

func (database *fileDatabase) searchRecord(data []byte, count int, key uint64) int {
	offset, length := 0, count
	for offset < length {
		middle := int(uint(offset+length) >> 1)
		if database.recordKey(data, middle) < key {
			offset = middle + 1
		} else {
			length = middle
		}
	}
	return offset
}
