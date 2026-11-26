package sequence

import (
	"encoding/binary"
	"fmt"
	"os"
	"slices"
)

func (self *database) Write(source Slice) error {
	self.locker.Lock()
	defer self.locker.Unlock()
	if err := self.write(source); err != nil {
		return fmt.Errorf("sequence.Write failed: %w", err)
	}
	select {
	case self.kick <- struct{}{}:
	default:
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
	} else if len(data) < recordSize {
		return nil
	}
	self.changes++
	if len(self.files) == 0 || self.recordKey(data, 0) > self.last {
		if err := self.appendRecords(data); err != nil {
			return fmt.Errorf("failed to append records: %w", err)
		}
	} else if err := self.insertRecords(data); err != nil {
		return fmt.Errorf("failed to insert records: %w", err)
	}
	return nil
}

func (self *database) appendFile(index int, data []byte) error {
	file := &self.files[index]
	count := file.count
	if err := self.resizeFile(index, count+len(data)/self.config.RecordSize); err != nil {
		return fmt.Errorf("failed to grow data file: %w", err)
	}
	copy(file.data[file.offset+count*self.config.RecordSize:], data)
	return nil
}

func (self *database) appendRecords(data []byte) error {
	recordSize := self.config.RecordSize
	for offset := 0; offset < len(data); {
		length := len(self.files)
		if length == 0 || self.room(length-1) == 0 {
			if err := self.createFile(length, self.recordKey(data[offset:], 0)); err != nil {
				return fmt.Errorf("failed to add data file: %w", err)
			}
			length++
		}
		file := &self.files[length-1]
		count := min(self.room(length-1), (len(data)-offset)/recordSize)
		position := file.offset + file.count*recordSize
		size := position + count*recordSize
		if err := self.writer.Truncate(int64(size)); err != nil {
			return fmt.Errorf("failed to resize data file '%v': %w", self.writer.Name(), err)
		}
		copy(file.data[position:size], data[offset:offset+count*recordSize])
		file.count += count
		offset += count * recordSize
	}
	self.last = self.recordKey(data[len(data)-recordSize:], 0)
	return nil
}

func (self *database) checkOrder(data []byte) error {
	count := len(data) / self.config.RecordSize
	for index := 1; index < count; index++ {
		if key, previous := self.recordKey(data, index), self.recordKey(data, index-1); key <= previous {
			return fmt.Errorf("record %v key '%v' is not greater than '%v'", index, key, previous)
		}
	}
	return nil
}

func (self *database) createFile(index int, name uint64) error {
	path := self.dataPath(name)
	handle, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return fmt.Errorf("failed to create data file '%v': %w", path, err)
	}
	file := dataFile{name: name, start: name, offset: HeaderSize, freeFunc: NilFreeFunc}
	if err = handle.Truncate(int64(HeaderSize)); err != nil {
		_ = handle.Close()
		return fmt.Errorf("failed to resize data file '%v': %w", path, err)
	} else if file.data, file.freeFunc, err = mapFile(handle, HeaderSize+self.config.FileSize,
		true); err != nil {
		_ = handle.Close()
		return fmt.Errorf("failed to map data file '%v': %w", path, err)
	}
	self.writeHeader(&file)
	self.files = slices.Insert(self.files, index, file)
	if index != len(self.files)-1 {
		return handle.Close()
	}
	self.closeWriter()
	self.writer = handle
	return nil
}

func (self *database) findFile(key uint64) int {
	index, _ := slices.BinarySearchFunc(self.files, key, func(file dataFile, key uint64) int {
		return compareKeys(self.lastKey(&file), key)
	})
	return index
}

func (self *database) insertRecords(data []byte) error {
	recordSize := self.config.RecordSize
	count, target := len(data)/recordSize, self.findFile(self.recordKey(data, 0))-1
	for index := 0; index < count; {
		key, next := self.recordKey(data, index), target+1
		if next < len(self.files) && self.files[next].start == key {
			copy(self.records(&self.files[next]), data[index*recordSize:(index+1)*recordSize])
			index++
		} else if next < len(self.files) && self.files[next].start < key {
			file := &self.files[next]
			if position := self.searchRecord(self.records(file), file.count,
				key); position <= self.room(target) {
				if err := self.moveRecords(target, position); err != nil {
					return fmt.Errorf("failed to move %v records to data file %v: %w",
						position, target, err)
				}
			} else if position == file.count {
				target = next
			} else if err := self.splitFile(next, position); err != nil {
				return fmt.Errorf("failed to split data file %v at %v: %w", next, position, err)
			} else {
				target = next
			}
		} else {
			if self.room(target) == 0 {
				if err := self.createFile(target+1, key); err != nil {
					return fmt.Errorf("failed to add data file %v: %w", target+1, err)
				}
				target++
			}
			limit := count
			if next = target + 1; next < len(self.files) {
				limit = index + self.searchRecord(data[index*recordSize:], count-index,
					self.files[next].start)
			}
			length := min(limit-index, self.room(target))
			if err := self.appendFile(target,
				data[index*recordSize:(index+length)*recordSize]); err != nil {
				return fmt.Errorf("failed to append %v records to data file %v: %w",
					length, target, err)
			}
			index += length
		}
	}
	self.last = self.lastKey(&self.files[len(self.files)-1])
	if err := self.openWriter(); err != nil {
		return fmt.Errorf("failed to open writer: %w", err)
	}
	return nil
}

func (self *database) moveRecords(target, count int) error {
	source := &self.files[target+1]
	if err := self.appendFile(target,
		self.records(source)[:count*self.config.RecordSize]); err != nil {
		return fmt.Errorf("failed to append records: %w", err)
	} else if err = self.trimFile(target+1, count); err != nil {
		return fmt.Errorf("failed to trim data file: %w", err)
	}
	return nil
}

func (self *database) resizeFile(index, count int) error {
	file := &self.files[index]
	path := self.dataPath(file.name)
	if err := os.Truncate(path, int64(file.offset+count*self.config.RecordSize)); err != nil {
		return fmt.Errorf("failed to resize data file '%v': %w", path, err)
	}
	file.count = count
	return nil
}

func (self *database) splitFile(index, position int) error {
	tail := self.records(&self.files[index])[position*self.config.RecordSize:]
	if err := self.createFile(index+1, self.recordKey(tail, 0)); err != nil {
		return fmt.Errorf("failed to create tail data file: %w", err)
	} else if err = self.appendFile(index+1, tail); err != nil {
		return fmt.Errorf("failed to copy tail records: %w", err)
	} else if err = self.resizeFile(index, position); err != nil {
		return fmt.Errorf("failed to cut data file: %w", err)
	}
	return nil
}

func (self *database) trimFile(index, count int) error {
	file := &self.files[index]
	file.offset += count * self.config.RecordSize
	file.count -= count
	if file.count == 0 {
		removed := *file
		self.files = slices.Delete(self.files, index, index+1)
		return self.dropFile(&removed)
	}
	file.start = binary.NativeEndian.Uint64(self.records(file))
	self.writeHeader(file)
	if err := self.renameFile(file); err != nil {
		return fmt.Errorf("failed to rename data file: %w", err)
	}
	return nil
}
