package sequence

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"slices"
)

func (self *database) Write(source Slice) error {
	return self.WriteBatch(nil, source)
}

func (self *database) WriteBatch(batch Batch, source Slice) error {
	if err := self.internalWriteBatch(batch, source); err != nil {
		return fmt.Errorf("sequence.WriteBatch failed: %w", err)
	}
	return nil
}

func (self *database) internalWriteBatch(batch Batch, source Slice) error {
	if buffer, err := self.ownBatch(batch); err != nil {
		return fmt.Errorf("failed to check batch: %w", err)
	} else if buffer != nil {
		buffer.locker.Lock()
		defer buffer.locker.Unlock()
		return buffer.write(source)
	}
	return self.writeRecords(source)
}

func (self *database) writeRecords(source Slice) error {
	self.locker.Lock()
	defer self.locker.Unlock()
	if err := self.write(source); err != nil {
		return err
	} else if err = self.trimCache(); err != nil {
		return fmt.Errorf("failed to trim cache: %w", err)
	} else if self.journal != nil && self.journal.size > int64(self.config.JournalSize) {
		if err = self.checkpoint(); err != nil {
			return fmt.Errorf("failed to checkpoint journal: %w", err)
		}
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
	if err := self.appendJournal(data); err != nil {
		return fmt.Errorf("failed to journal records: %w", err)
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
	copy(file.data[file.offset+count*self.config.RecordSize:], data)
	self.resizeFile(index, count+len(data)/self.config.RecordSize)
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
		if err := self.loadFile(file); err != nil {
			return fmt.Errorf("failed to load last data file: %w", err)
		}
		count := min(self.room(length-1), (len(data)-offset)/recordSize)
		position := file.offset + file.count*recordSize
		copy(file.data[position:position+count*recordSize], data[offset:offset+count*recordSize])
		file.count += count
		file.last, file.dirty = self.recordKey(data[offset:], count-1), true
		offset += count * recordSize
	}
	self.last = self.recordKey(data[len(data)-recordSize:], 0)
	return nil
}

func (self *database) checkOrder(data []byte) error {
	count := len(data) / self.config.RecordSize
	if count != 0 && self.recordKey(data, 0) == 0 {
		return errors.New("record 0 key is zero")
	}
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
	defer handle.Close()
	if self.compressing() {
		file.packed, file.data = true, self.getBuffer()
		self.writeHeader(&file)
		self.files = slices.Insert(self.files, index, file)
		return self.loadFile(&self.files[index])
	}
	if err = handle.Truncate(int64(HeaderSize + self.config.FileSize)); err != nil {
		return fmt.Errorf("failed to resize data file '%v': %w", path, err)
	} else if file.data, file.freeFunc, err = mapFile(handle, HeaderSize+self.config.FileSize,
		true); err != nil {
		return fmt.Errorf("failed to map data file '%v': %w", path, err)
	}
	self.writeHeader(&file)
	self.files = slices.Insert(self.files, index, file)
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
		if err := self.loadFiles(target, next); err != nil {
			return fmt.Errorf("failed to load data files %v-%v: %w", target, next, err)
		}
		if next < len(self.files) && self.files[next].start == key {
			copy(self.records(&self.files[next]), data[index*recordSize:(index+1)*recordSize])
			self.files[next].dirty = true
			index++
		} else if next < len(self.files) && self.files[next].start < key {
			file := &self.files[next]
			if room := self.room(target); room != 0 {
				if err := self.appendMoved(self.records(file)[:min(room, file.count)*recordSize],
					data); err != nil {
					return fmt.Errorf("failed to journal data file %v head: %w", next, err)
				} else if taken, err := self.mergeRecords(target, data[index*recordSize:]); err != nil {
					return fmt.Errorf("failed to merge records into data file %v: %w", target, err)
				} else {
					index += taken
				}
			} else if position := self.searchRecord(self.records(file), file.count,
				key); position == file.count {
				target = next
			} else if err := self.appendMoved(self.records(file)[position*recordSize:],
				data); err != nil {
				return fmt.Errorf("failed to journal data file %v tail: %w", next, err)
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
	for index := range self.files {
		if err := self.renameFile(&self.files[index]); err != nil {
			return fmt.Errorf("failed to rename data file %v: %w", index, err)
		}
	}
	self.last = self.lastKey(&self.files[len(self.files)-1])
	return nil
}

func (self *database) loadFiles(first, last int) error {
	for index := max(first, 0); index <= last && index < len(self.files); index++ {
		if err := self.loadFile(&self.files[index]); err != nil {
			return fmt.Errorf("failed to load data file %v: %w", index, err)
		}
	}
	return nil
}

func (self *database) mergeRecords(target int, data []byte) (int, error) {
	recordSize, file, source := self.config.RecordSize, &self.files[target], &self.files[target+1]
	count, limit := len(data)/recordSize, ^uint64(0)
	if target+2 < len(self.files) {
		limit = self.files[target+2].start
	}
	start, room := file.count, self.room(target)
	records := self.records(source)
	output := file.data[file.offset+start*recordSize : file.offset+(start+room)*recordSize]
	taken, consumed, written := 0, 0, 0
	for ; written < room && taken < count; written++ {
		key, offset := self.recordKey(data, taken), written*recordSize
		if consumed < source.count && self.recordKey(records, consumed) < key {
			copy(output[offset:offset+recordSize], records[consumed*recordSize:])
			consumed++
			continue
		} else if consumed < source.count && self.recordKey(records, consumed) == key {
			consumed++
		} else if consumed == source.count && key >= limit {
			break
		}
		copy(output[offset:offset+recordSize], data[taken*recordSize:])
		taken++
	}
	self.resizeFile(target, start+written)
	if err := self.trimFile(target+1, consumed); err != nil {
		return 0, fmt.Errorf("failed to trim data file: %w", err)
	}
	return taken, nil
}

func (self *database) resizeFile(index, count int) {
	file, recordSize := &self.files[index], self.config.RecordSize
	if count < file.count {
		clear(file.data[file.offset+count*recordSize : file.offset+file.count*recordSize])
	}
	file.count, file.dirty = count, true
	if count != 0 {
		file.last = self.recordKey(self.records(file), count-1)
	}
}

func (self *database) splitFile(index, position int) error {
	tail := self.records(&self.files[index])[position*self.config.RecordSize:]
	if err := self.createFile(index+1, self.recordKey(tail, 0)); err != nil {
		return fmt.Errorf("failed to create tail data file: %w", err)
	} else if err = self.appendFile(index+1, tail); err != nil {
		return fmt.Errorf("failed to copy tail records: %w", err)
	}
	self.resizeFile(index, position)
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
	return nil
}
