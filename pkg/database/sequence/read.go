package sequence

import (
	"fmt"
)

func (self *database) Read(key uint64, target Slice) (int, error) {
	return self.ReadBatch(nil, key, target)
}

func (self *database) ReadBatch(batch Batch, key uint64, target Slice) (int, error) {
	count, err := self.internalReadBatch(batch, key, target)
	if err != nil {
		return count, fmt.Errorf("sequence.ReadBatch failed: %w", err)
	}
	return count, nil
}

func (self *database) internalReadBatch(batch Batch, key uint64, target Slice) (int, error) {
	if buffer, err := self.ownBatch(batch); err != nil {
		return 0, fmt.Errorf("failed to check batch: %w", err)
	} else if buffer != nil {
		buffer.locker.Lock()
		err = buffer.flush()
		buffer.locker.Unlock()
		if err != nil {
			return 0, fmt.Errorf("failed to flush batch: %w", err)
		}
	}
	self.locker.RLock()
	defer self.locker.RUnlock()
	return self.read(key, target)
}

func (self *database) read(key uint64, target Slice) (int, error) {
	if err := self.checkAccess(ModeWriteOnly); err != nil {
		return 0, fmt.Errorf("failed to check access: %w", err)
	} else if err := self.checkSlice(target); err != nil {
		return 0, fmt.Errorf("failed to check target slice: %w", err)
	}
	recordSize, buffer := self.config.RecordSize, target.data
	limit, result := target.count, 0
	fileIdx, found := self.searchFile(key)
	if !found {
		fileIdx = max(fileIdx-1, 0)
	}
	for ; fileIdx < len(self.files) && result < limit; fileIdx++ {
		if count, err := self.readFile(&self.files[fileIdx], key,
			buffer[result*recordSize:]); err != nil {
			return result, fmt.Errorf("failed to read data file %v: %w", fileIdx, err)
		} else {
			result += count
		}
	}
	self.prefetchNext(fileIdx - 1)
	return result, nil
}

func (self *database) readFile(file *dataFile, key uint64, buffer []byte) (int, error) {
	if file.packed {
		self.cache.Lock()
		defer self.cache.Unlock()
		if err := self.loadFile(file); err != nil {
			return 0, fmt.Errorf("failed to load data file: %w", err)
		}
		defer func() { _ = self.trimCache() }()
	}
	recordSize, records := self.config.RecordSize, self.records(file)
	position := 0
	if key > file.start {
		position = self.searchRecord(records, file.count, key)
	}
	count := min(file.count-position, len(buffer)/recordSize)
	copy(buffer, records[position*recordSize:(position+count)*recordSize])
	return count, nil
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
