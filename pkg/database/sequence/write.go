package sequence

import (
	"fmt"
	"os"
)

func (self *database) Write(source Slice) error {
	self.locker.Lock()
	defer self.locker.Unlock()
	if err := self.write(source); err != nil {
		return fmt.Errorf("sequence.Write failed: %w", err)
	}
	return nil
}

func (self *database) write(source Slice) error {
	recordSize, data := self.config.RecordSize, source.data
	if err := self.checkAccess(ModeReadOnly); err != nil {
		return fmt.Errorf("failed to check access: %w", err)
	} else if err := self.checkSlice(source); err != nil {
		return fmt.Errorf("failed to check source slice: %w", err)
	} else if err := self.checkOrder(data); err != nil {
		return fmt.Errorf("failed to check record order: %w", err)
	}
	capacity := self.config.FileSize / recordSize
	for offset := 0; offset < len(data); {
		length := len(self.files)
		if length == 0 || self.files[length-1].count == capacity {
			if err := self.addFile(self.recordKey(data[offset:], 0)); err != nil {
				return fmt.Errorf("failed to add data file: %w", err)
			}
			length++
		}
		file := &self.files[length-1]
		count := min(capacity-file.count, (len(data)-offset)/recordSize)
		position, size := file.count*recordSize, (file.count+count)*recordSize
		if err := self.writer.Truncate(int64(size)); err != nil {
			return fmt.Errorf("failed to resize data file '%v': %w", self.writer.Name(), err)
		}
		copy(file.data[position:size], data[offset:offset+count*recordSize])
		file.count += count
		offset += count * recordSize
		self.last = self.recordKey(data[offset-recordSize:], 0)
	}
	return nil
}

func (self *database) addFile(start uint64) error {
	file := dataFile{start: start, freeFunc: NilFreeFunc}
	if err := self.openFile(&file, os.O_RDWR|os.O_CREATE|os.O_EXCL); err != nil {
		return fmt.Errorf("failed to create data file %v: %w", start, err)
	}
	self.files = append(self.files, file)
	return nil
}

func (self *database) checkOrder(data []byte) error {
	count := len(data) / self.config.RecordSize
	previous, hasPrevious := self.last, len(self.files) != 0
	for index := range count {
		key := self.recordKey(data, index)
		if hasPrevious && key <= previous {
			return fmt.Errorf("record %v key '%v' is not greater than '%v'", index, key, previous)
		}
		previous, hasPrevious = key, true
	}
	return nil
}
