package sequence

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

func (self *database) Sync() error {
	self.locker.Lock()
	defer self.locker.Unlock()
	if self.journal != nil {
		if err := self.checkpoint(); err != nil {
			return fmt.Errorf("sequence.Sync failed: %w", err)
		}
		return nil
	} else if err := self.sync(); err != nil {
		return fmt.Errorf("sequence.Sync failed: %w", err)
	}
	return nil
}

func (self *database) sync() error {
	if err := self.checkAccess(ModeReadOnly); err != nil {
		return fmt.Errorf("failed to check access: %w", err)
	}
	for index := range self.files {
		if file := &self.files[index]; !file.dirty {
			continue
		} else if file.packed {
			if err := self.storeFile(file, self.dataPath(file.name)); err != nil {
				return fmt.Errorf("failed to store packed data file: %w", err)
			} else if err = syncPath(self.dataPath(file.name)); err != nil {
				return fmt.Errorf("failed to sync packed data file: %w", err)
			}
		} else if err := syncData(file.data[:file.offset+file.count*self.config.RecordSize]); err != nil {
			return fmt.Errorf("failed to sync data file '%v': %w", self.dataPath(file.name), err)
		} else {
			file.dirty = false
		}
	}
	if err := syncPath(self.path); err != nil {
		return fmt.Errorf("failed to sync directory: %w", err)
	}
	return nil
}

func syncPath(path string) error {
	handle, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("failed to open '%v': %w", path, err)
	}
	defer handle.Close()
	if err = handle.Sync(); err != nil {
		return fmt.Errorf("failed to sync '%v': %w", path, err)
	}
	return nil
}

func syncData(data []byte) error {
	if len(data) == 0 {
		return nil
	} else if _, _, errno := syscall.Syscall(syscall.SYS_MSYNC,
		uintptr(unsafe.Pointer(unsafe.SliceData(data))), uintptr(len(data)),
		syscall.MS_SYNC); errno != 0 {
		return fmt.Errorf("failed to msync %v bytes: %w", len(data), errno)
	}
	return nil
}
