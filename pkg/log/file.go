package log

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type File struct {
	mutex  sync.Mutex
	file   *os.File
	path   string
	buffer []byte
}

const (
	FileLimit = 16 << 20
	OldSuffix = ".old"
)

var _ io.Writer = &File{}

func NewFile() *File {
	return &File{}
}

// NOTE: Open writes after the end of the file at path; a file over FileLimit becomes path +
// NOTE: OldSuffix first. An empty path stops the writing.
func (self *File) Open(path string) error {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if err := self.close(); err != nil {
		return err
	} else if path == "" {
		return nil
	} else if err = os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("failed to create folder of log file '%v': %w", path, err)
	} else if info, err := os.Stat(path); err == nil && info.Size() > FileLimit {
		if err = os.Rename(path, path+OldSuffix); err != nil {
			return fmt.Errorf("failed to rename log file '%v': %w", path, err)
		}
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("failed to open log file '%v': %w", path, err)
	}
	self.file, self.path = file, path
	return nil
}

func (self *File) Close() error {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	return self.close()
}

func (self *File) Path() string {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	return self.path
}

func (self *File) Write(data []byte) (int, error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if self.file == nil {
		return len(data), nil
	} else if count, err := self.file.Write(data); err != nil {
		return count, fmt.Errorf("failed to write log file '%v': %w", self.path, err)
	} else {
		return count, nil
	}
}

// NOTE: Line writes a line as the loggers do, with the name of who says it in brackets; the next
// NOTE: lines of a text start with a tab.
func (self *File) Line(level, source, text string) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if self.file == nil {
		return
	}
	name := strings.ToUpper(level)
	if name == "WARNING" {
		name = levelNames[LevelWarn]
	}
	buffer := time.Now().AppendFormat(self.buffer[:0], TimeLayout)
	buffer = append(buffer, ' ')
	buffer = append(buffer, name...)
	if source != "" {
		buffer = append(buffer, " ["...)
		buffer = append(buffer, source...)
		buffer = append(buffer, ']')
	}
	buffer = append(buffer, ' ')
	buffer = append(buffer, strings.ReplaceAll(strings.TrimRight(text, "\r\n"), "\n", "\n\t")...)
	buffer = append(buffer, '\n')
	self.buffer = buffer
	// NOTE: A log file has nowhere to report its own write error.
	_, _ = self.file.Write(buffer)
}

func (self *File) close() error {
	if self.file == nil {
		return nil
	}
	file, path := self.file, self.path
	self.file, self.path = nil, ""
	if err := file.Close(); err != nil {
		return fmt.Errorf("failed to close log file '%v': %w", path, err)
	}
	return nil
}
