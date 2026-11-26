package sequence

import (
	"fmt"
	"os"

	"orion.io/tools/metabox/pkg/market/quote"
)

func (self *fileDatabase) Write(data []byte) error {
	self.locker.Lock()
	defer self.locker.Unlock()
	if err := self.write(data); err != nil {
		return fmt.Errorf("sequence.Write failed: %w", err)
	}
	return nil
}

func (self *fileDatabase) WriteQuotes(quotes []quote.Tick) error {
	if self.config.RecordSize != QuoteSize {
		return fmt.Errorf("sequence.WriteQuotes failed: record size is not quote size (%v)",
			self.config.RecordSize)
	}
	return self.Write(quoteBytes(quotes))
}

func (self *fileDatabase) write(data []byte) error {
	recordSize := self.config.RecordSize
	if len(data)%recordSize != 0 {
		return fmt.Errorf("data size is not a multiple of record size (%v)", len(data))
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

func (self *fileDatabase) addFile(start uint64) error {
	file := dataFile{start: start, freeFunc: NilFreeFunc}
	if err := self.openFile(&file, os.O_RDWR|os.O_CREATE|os.O_EXCL); err != nil {
		return fmt.Errorf("failed to create data file %v: %w", start, err)
	}
	self.files = append(self.files, file)
	return nil
}

func (self *fileDatabase) checkOrder(data []byte) error {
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
