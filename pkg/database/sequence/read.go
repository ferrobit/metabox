package sequence

import (
	"fmt"
	"slices"

	"orion.io/tools/metabox/pkg/market/quote"
)

func (self *fileDatabase) Read(key uint64, buffer []byte) (int, error) {
	self.locker.RLock()
	defer self.locker.RUnlock()
	count, err := self.read(key, buffer)
	if err != nil {
		return count, fmt.Errorf("sequence.Read failed: %w", err)
	}
	return count, nil
}

func (self *fileDatabase) ReadQuotes(key uint64, quotes []quote.Tick) (int, error) {
	if self.config.RecordSize != QuoteSize {
		return 0, fmt.Errorf("sequence.ReadQuotes failed: record size is not quote size (%v)",
			self.config.RecordSize)
	}
	return self.Read(key, quoteBytes(quotes))
}

func (self *fileDatabase) read(key uint64, buffer []byte) (int, error) {
	recordSize := self.config.RecordSize
	if len(buffer)%recordSize != 0 {
		return 0, fmt.Errorf("buffer size is not a multiple of record size (%v)", len(buffer))
	}
	limit, result := len(buffer)/recordSize, 0
	fileIdx, found := slices.BinarySearchFunc(self.files, key,
		func(file dataFile, key uint64) int {
			return compareKeys(file.start, key)
		})
	if !found {
		fileIdx = max(fileIdx-1, 0)
	}
	for ; fileIdx < len(self.files) && result < limit; fileIdx++ {
		result += self.readFile(&self.files[fileIdx], key, buffer[result*recordSize:])
	}
	return result, nil
}

func (self *fileDatabase) readFile(file *dataFile, key uint64, buffer []byte) int {
	recordSize := self.config.RecordSize
	position := 0
	if key > file.start {
		position = self.searchRecord(file.data, file.count, key)
	}
	count := min(file.count-position, len(buffer)/recordSize)
	copy(buffer, file.data[position*recordSize:(position+count)*recordSize])
	return count
}

func (self *fileDatabase) searchRecord(data []byte, count int, key uint64) int {
	offset, length := 0, count
	for offset < length {
		middle := int(uint(offset+length) >> 1)
		if self.recordKey(data, middle) < key {
			offset = middle + 1
		} else {
			length = middle
		}
	}
	return offset
}
