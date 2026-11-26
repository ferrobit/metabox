package sequence

import (
	"fmt"
	"slices"
)

func (self *database) Read(key uint64, target Slice) (int, error) {
	self.locker.RLock()
	defer self.locker.RUnlock()
	count, err := self.read(key, target)
	if err != nil {
		return count, fmt.Errorf("sequence.Read failed: %w", err)
	}
	return count, nil
}

func (self *database) read(key uint64, target Slice) (int, error) {
	if err := self.checkAccess(ModeWriteOnly); err != nil {
		return 0, fmt.Errorf("failed to check access: %w", err)
	} else if err := self.checkSlice(target); err != nil {
		return 0, fmt.Errorf("failed to check target slice: %w", err)
	}
	recordSize, buffer := self.config.RecordSize, target.data
	limit, result := target.count, 0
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

func (self *database) readFile(file *dataFile, key uint64, buffer []byte) int {
	recordSize, records := self.config.RecordSize, self.records(file)
	position := 0
	if key > file.start {
		position = self.searchRecord(records, file.count, key)
	}
	count := min(file.count-position, len(buffer)/recordSize)
	copy(buffer, records[position*recordSize:(position+count)*recordSize])
	return count
}

func (self *database) searchRecord(data []byte, count int, key uint64) int {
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

func (self *database) searchEnd(data []byte, count int) int {
	offset, length := 0, count
	for offset < length {
		middle := int(uint(offset+length) >> 1)
		if self.recordKey(data, middle) != 0 {
			offset = middle + 1
		} else {
			length = middle
		}
	}
	return offset
}
