package sequence

import (
	"encoding/binary"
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
		if err := self.checkLoaded(file); err != nil {
			return fmt.Errorf("failed to check data file %v '%v': %w", index, file.name, err)
		} else if index != 0 && file.start <= previous {
			return fmt.Errorf("data file %v start '%v' is not greater than '%v'",
				index, file.start, previous)
		}
		previous = self.lastKey(file)
	}
	if length := len(self.files); length != 0 && self.last != previous {
		return fmt.Errorf("last key '%v' does not match '%v'", self.last, previous)
	}
	return nil
}

func (self *database) checkLoaded(file *dataFile) error {
	if !file.packed {
		return self.checkFile(file)
	}
	self.cache.Lock()
	defer self.cache.Unlock()
	if err := self.loadFile(file); err != nil {
		return fmt.Errorf("failed to load packed data file: %w", err)
	} else if err = self.checkFile(file); err != nil {
		return err
	}
	return self.trimCache()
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
	} else if key = self.recordKey(records, file.count-1); key != file.last {
		return fmt.Errorf("last '%v' does not match last key '%v'", file.last, key)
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
	size, end := HeaderSize+self.config.FileSize, file.offset+file.count*recordSize
	if self.config.Version < CurrentVersion {
		size = end
	} else if end+KeySize <= size && binary.NativeEndian.Uint64(file.data[end:]) != 0 {
		return fmt.Errorf("record %v after the last one is not empty", file.count)
	}
	if file.packed {
		return nil
	} else if info, err := os.Stat(self.dataPath(file.name)); err != nil {
		return fmt.Errorf("failed to stat data file: %w", err)
	} else if actual := int(info.Size()); actual != size && (self.writable() || actual < end) {
		return fmt.Errorf("file size (%v) does not match expected size (%v)", actual, size)
	}
	return nil
}
