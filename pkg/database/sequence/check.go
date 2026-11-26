package sequence

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
)

func (self *database) Check() error {
	self.locker.RLock()
	defer self.locker.RUnlock()
	if err := self.check(); err != nil {
		return fmt.Errorf("sequence.Check failed: %w", err)
	}
	return nil
}

func (self *database) check() error {
	var previous uint64
	for index := range self.files {
		file := &self.files[index]
		if err := self.checkFile(file); err != nil {
			return fmt.Errorf("failed to check data file %v '%v': %w", index, file.name, err)
		} else if index != 0 && file.start <= previous {
			return fmt.Errorf("data file %v start '%v' is not greater than '%v'",
				index, file.start, previous)
		}
		previous = self.lastKey(file)
	}
	if length := len(self.files); length != 0 && self.last != previous {
		return fmt.Errorf("last key '%v' does not match '%v'", self.last, previous)
	} else if length != 0 && self.writable() && self.writer == nil {
		return errors.New("unexpected <nil> writer")
	} else if length != 0 && self.writable() && self.writer.Name() != self.dataPath(
		self.files[length-1].name) {
		return fmt.Errorf("writer '%v' is not the last data file", self.writer.Name())
	}
	return nil
}

func (self *database) checkFile(file *dataFile) error {
	recordSize := self.config.RecordSize
	if file.count <= 0 {
		return fmt.Errorf("invalid record count (%v)", file.count)
	} else if file.offset < 0 || file.offset+file.count*recordSize > len(file.data) {
		return fmt.Errorf("records (%v at %v) exceed mapping", file.count, file.offset)
	}
	records := self.records(file)
	if file.name > file.start {
		return fmt.Errorf("name is greater than start '%v'", file.start)
	} else if key := self.recordKey(records, 0); key != file.start {
		return fmt.Errorf("start '%v' does not match first key '%v'", file.start, key)
	}
	for index := 1; index < file.count; index++ {
		if key, previous := self.recordKey(records, index),
			self.recordKey(records, index-1); key <= previous {
			return fmt.Errorf("record %v key '%v' is not greater than '%v'", index, key, previous)
		}
	}
	if self.config.Version >= CurrentVersion {
		if magic := binary.NativeEndian.Uint64(file.data); magic != HeaderMagic {
			return fmt.Errorf("invalid header magic (%#x)", magic)
		} else if first, offset := int(binary.NativeEndian.Uint64(file.data[KeySize:])),
			file.offset; offset != HeaderSize+first*recordSize && (self.writable() ||
			offset < HeaderSize+first*recordSize) {
			return fmt.Errorf("header first record (%v) does not match offset (%v)",
				first, file.offset)
		} else if file.offset+file.count*recordSize > HeaderSize+self.config.FileSize {
			return fmt.Errorf("data file overflow (%v records)", file.count)
		}
	}
	if info, err := os.Stat(self.dataPath(file.name)); err != nil {
		return fmt.Errorf("failed to stat data file: %w", err)
	} else if size := int(info.Size()); size != file.offset+file.count*recordSize {
		return fmt.Errorf("file size (%v) does not match records (%v)", size,
			file.offset+file.count*recordSize)
	}
	return nil
}
