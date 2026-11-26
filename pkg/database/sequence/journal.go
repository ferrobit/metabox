package sequence

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io/fs"
	"os"
	"path/filepath"
)

type journal struct {
	handle *os.File
	buffer []byte
	moved  []byte
	size   int64
}

const (
	DefaultJournalSize = 64 << 20
	JournalBlockSize   = 3 * 4
	JournalMagic       = uint32(0x6c6e726a) // NOTE: Bytes "jrnl" on little-endian.
	JournalName        = "sequence.journal"
	JournalNone        = "none"
	JournalSync        = "sync"
)

var journalTable = crc32.MakeTable(crc32.Castagnoli)

func (self *database) appendJournal(data []byte) error {
	if self.journal == nil || len(data) == 0 {
		return nil
	}
	journal := self.journal
	block := journal.buffer[:0]
	block = binary.LittleEndian.AppendUint32(block, JournalMagic)
	block = binary.LittleEndian.AppendUint32(block, uint32(len(data)))
	block = binary.LittleEndian.AppendUint32(block, crc32.Checksum(data, journalTable))
	block = append(block, data...)
	journal.buffer = block
	if _, err := journal.handle.Write(block); err != nil {
		return fmt.Errorf("failed to write journal block: %w", err)
	} else if err = syncFile(journal.handle); err != nil {
		return fmt.Errorf("failed to sync journal: %w", err)
	}
	journal.size += int64(len(block))
	return nil
}

func (self *database) appendMoved(source, data []byte) error {
	if self.journal == nil || len(source) == 0 {
		return nil
	}
	recordSize := self.config.RecordSize
	count, moved := len(data)/recordSize, self.journal.moved[:0]
	// NOTE: Keys of the current write are journaled already with newer values.
	for offset := 0; offset < len(source); offset += recordSize {
		key := self.recordKey(source[offset:], 0)
		if position := self.searchRecord(data, count, key); position == count ||
			self.recordKey(data, position) != key {
			moved = append(moved, source[offset:offset+recordSize]...)
		}
	}
	self.journal.moved = moved
	if err := self.appendJournal(moved); err != nil {
		return fmt.Errorf("failed to journal moved records: %w", err)
	}
	return nil
}

func (self *database) checkpoint() error {
	if self.journal == nil {
		return nil
	} else if err := self.sync(); err != nil {
		return fmt.Errorf("failed to sync data files: %w", err)
	} else if err = self.journal.handle.Truncate(0); err != nil {
		return fmt.Errorf("failed to truncate journal: %w", err)
	} else if err = syncFile(self.journal.handle); err != nil {
		return fmt.Errorf("failed to sync journal: %w", err)
	}
	self.journal.size = 0
	return nil
}

func (self *database) closeJournal() {
	if self.journal != nil {
		_ = self.journal.handle.Close()
		self.journal = nil
	}
}

func (self *database) journalPath() string {
	return filepath.Join(self.path, JournalName)
}

func (self *database) openJournal() error {
	if self.config.Journal != JournalSync {
		if err := os.Remove(self.journalPath()); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("failed to remove journal: %w", err)
		}
		return nil
	}
	path := self.journalPath()
	handle, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND|os.O_TRUNC, 0o644)
	if err != nil {
		return fmt.Errorf("failed to open journal '%v': %w", path, err)
	} else if err = syncFile(handle); err != nil {
		_ = handle.Close()
		return fmt.Errorf("failed to sync journal: %w", err)
	} else if err = syncPath(self.path); err != nil {
		_ = handle.Close()
		return fmt.Errorf("failed to sync directory: %w", err)
	}
	self.journal = &journal{handle: handle}
	return nil
}

func (self *database) pendingJournal() ([]byte, error) {
	data, err := os.ReadFile(self.journalPath())
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, fmt.Errorf("failed to read journal: %w", err)
	}
	return data, nil
}

func (self *database) replayJournal(data []byte) (int, error) {
	recordSize, result := self.config.RecordSize, 0
	for offset := 0; offset+JournalBlockSize <= len(data); {
		header := data[offset : offset+JournalBlockSize]
		length := int(binary.LittleEndian.Uint32(header[4:]))
		end := offset + JournalBlockSize + length
		if binary.LittleEndian.Uint32(header) != JournalMagic || length%recordSize != 0 ||
			end > len(data) {
			break
		}
		block := data[offset+JournalBlockSize : end]
		if crc32.Checksum(block, journalTable) != binary.LittleEndian.Uint32(header[8:]) {
			break
		} else if err := self.write(Slice{data: block, size: recordSize,
			count: length / recordSize}); err != nil {
			return result, fmt.Errorf("failed to replay journal block at %v: %w", offset, err)
		}
		result += length / recordSize
		offset = end
	}
	return result, nil
}

func (self *database) recoverJournal(data []byte) error {
	if !self.writable() {
		return nil
	} else if len(data) != 0 {
		if _, err := self.replayJournal(data); err != nil {
			return fmt.Errorf("failed to replay journal: %w", err)
		} else if err = self.sync(); err != nil {
			return fmt.Errorf("failed to sync recovered data files: %w", err)
		}
	}
	self.recovering = false
	return self.openJournal()
}

func (self *database) scanEnd(data []byte, count int) int {
	previous := uint64(0)
	for index := range count {
		key := self.recordKey(data, index)
		if key <= previous {
			return index
		}
		previous = key
	}
	return count
}

func syncFile(handle *os.File) error {
	if err := handle.Sync(); err != nil {
		return fmt.Errorf("failed to sync '%v': %w", handle.Name(), err)
	}
	return nil
}
