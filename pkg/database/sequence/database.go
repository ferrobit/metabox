package sequence

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"syscall"
	"unsafe"

	"github.com/BurntSushi/toml"
	"orion.io/tools/metabox/pkg/market/quote"
)

type FreeFunc func() // NOTE: Always call returned FreeFunc with defer.

type Config struct {
	FileSize   int `toml:"file_size"`
	RecordSize int `toml:"record_size"`
}

type Mode int

const (
	ModeReadOnly  Mode = syscall.O_RDONLY
	ModeWriteOnly Mode = syscall.O_WRONLY
	ModeReadWrite Mode = syscall.O_RDWR
	ModeCreate    Mode = syscall.O_CREAT
	ModeExclusive Mode = syscall.O_EXCL
	ModeTruncate  Mode = syscall.O_TRUNC
	ModeAccess    Mode = ModeReadOnly | ModeWriteOnly | ModeReadWrite
)

type database struct {
	locker sync.RWMutex
	path   string
	mode   Mode
	config Config
	files  []dataFile
	writer *os.File
	lock   *os.File
	last   uint64
}

type dataFile struct {
	start    uint64
	count    int
	data     []byte
	freeFunc FreeFunc
}

const (
	ConfigName      = "sequence.toml"
	DefaultFileSize = 2 << 20
	KeySize         = int(unsafe.Sizeof(uint64(0)))
	LockAttempts    = 3
	LockName        = "sequence.lock"
	NameLength      = 20
	QuoteSize       = int(unsafe.Sizeof(quote.Tick{}))
)

var _ Database = &database{}

func NilFreeFunc() {
}

func New(path string, mode Mode, config Config) (Database, FreeFunc, error) {
	result := &database{}
	if err := result.internalNew(path, mode, config); err != nil {
		return nil, NilFreeFunc, fmt.Errorf("sequence.New failed: %w", err)
	}
	return result, result.Free, nil
}

func compareKeys(first, second uint64) int {
	if first < second {
		return -1
	} else if first > second {
		return 1
	}
	return 0
}

func makeFileName(key uint64) string {
	return fmt.Sprintf("%0*d", NameLength, key)
}

func parseFileName(name string) (uint64, bool) {
	if len(name) != NameLength {
		return 0, false
	} else if key, err := strconv.ParseUint(name, 10, 64); err == nil {
		return key, true
	} else {
		return 0, false
	}
}

func mapFile(file *os.File, size int, writable bool) ([]byte, FreeFunc, error) {
	protection := syscall.PROT_READ
	if writable {
		protection |= syscall.PROT_WRITE
	}
	data, err := syscall.Mmap(int(file.Fd()), 0, size, protection, syscall.MAP_SHARED)
	if err != nil {
		return nil, NilFreeFunc, fmt.Errorf("failed to map file '%v': %w", file.Name(), err)
	}
	return data, func() { _ = syscall.Munmap(data) }, nil
}

func sameFile(file *os.File, path string) (bool, error) {
	if opened, err := file.Stat(); err != nil {
		return false, fmt.Errorf("failed to stat lock file: %w", err)
	} else if current, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return false, nil
	} else if err != nil {
		return false, fmt.Errorf("failed to stat '%v': %w", path, err)
	} else {
		return os.SameFile(opened, current), nil
	}
}

func (self *database) Config() Config {
	return self.config
}

func (self *database) Count() int {
	self.locker.RLock()
	defer self.locker.RUnlock()
	result := 0
	for _, file := range self.files {
		result += file.count
	}
	return result
}

func (self *database) Free() {
	self.locker.Lock()
	defer self.locker.Unlock()
	for index := range self.files {
		self.files[index].freeFunc()
	}
	self.files = nil
	self.closeWriter()
	self.unlockDatabase()
}

func (self *database) checkAccess(denied Mode) error {
	if self.mode&ModeAccess != denied {
		return nil
	} else if denied == ModeReadOnly {
		return errors.New("database is opened read-only")
	} else {
		return errors.New("database is opened write-only")
	}
}

func (self *database) closeWriter() {
	if self.writer != nil {
		_ = self.writer.Close()
		self.writer = nil
	}
}

func (self *database) createConfig(configPath string, config Config) error {
	config.FileSize = max(config.FileSize, 0)
	if config.FileSize == 0 {
		config.FileSize = DefaultFileSize
	}
	if config.RecordSize == 0 {
		config.RecordSize = QuoteSize
	}
	if config.RecordSize < KeySize {
		return fmt.Errorf("record size is less than key size (%v)", config.RecordSize)
	} else if config.FileSize < config.RecordSize {
		return fmt.Errorf("file size is less than record size (%v)", config.FileSize)
	}
	file, err := os.OpenFile(configPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return fmt.Errorf("failed to create config '%v': %w", configPath, err)
	}
	defer file.Close()
	if err = toml.NewEncoder(file).Encode(config); err != nil {
		return fmt.Errorf("failed to write config '%v': %w", configPath, err)
	} else if err = file.Close(); err != nil {
		return fmt.Errorf("failed to close config '%v': %w", configPath, err)
	}
	self.config = config
	return nil
}

func (self *database) filePath(file *dataFile) string {
	return filepath.Join(self.path, makeFileName(file.start))
}

func (self *database) internalNew(path string, mode Mode, config Config) error {
	if mode&^(ModeAccess|ModeCreate|ModeExclusive|ModeTruncate) != 0 {
		return fmt.Errorf("unsupported mode (%#x)", mode)
	} else if access := mode & ModeAccess; access == ModeAccess {
		return fmt.Errorf("invalid access mode (%#x)", access)
	} else if access == ModeReadOnly && mode&(ModeCreate|ModeTruncate) != 0 {
		return errors.New("read-only database cannot be created or truncated")
	} else if mode&ModeExclusive != 0 && mode&ModeCreate == 0 {
		return errors.New("exclusive mode requires create mode")
	}
	self.path, self.mode = path, mode
	configPath := filepath.Join(path, ConfigName)
	_, err := os.Stat(configPath)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("failed to stat config '%v': %w", configPath, err)
	}
	exists := err == nil
	if exists && mode&ModeExclusive != 0 {
		return fmt.Errorf("database '%v' already exists: %w", path, os.ErrExist)
	} else if !exists && mode&ModeCreate == 0 {
		return fmt.Errorf("database '%v' does not exist: %w", path, os.ErrNotExist)
	} else if err = os.MkdirAll(path, 0o755); err != nil {
		return fmt.Errorf("failed to create directory '%v': %w", path, err)
	} else if err = self.lockDatabase(); err != nil {
		return fmt.Errorf("failed to lock database '%v': %w", path, err)
	}
	dispose := true
	defer func() {
		if dispose {
			self.Free()
		}
	}()
	if !exists {
		err = self.createConfig(configPath, config)
	} else if err = self.readConfig(configPath, config); err == nil && mode&ModeTruncate != 0 {
		err = self.truncate()
	}
	if err != nil {
		return fmt.Errorf("failed to prepare database '%v': %w", path, err)
	} else if err = self.scan(); err != nil {
		return fmt.Errorf("failed to scan directory '%v': %w", path, err)
	}
	dispose = false
	return nil
}

func (self *database) lockDatabase() error {
	path := filepath.Join(self.path, LockName)
	for range LockAttempts {
		file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
		if err != nil {
			return fmt.Errorf("failed to open lock file '%v': %w", path, err)
		} else if err = syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
			_ = file.Close()
			return fmt.Errorf("database is locked by another owner: %w", err)
		} else if same, err := sameFile(file, path); err != nil {
			_ = file.Close()
			return fmt.Errorf("failed to check lock file '%v': %w", path, err)
		} else if same {
			self.lock = file
			return nil
		}
		_ = file.Close()
	}
	return fmt.Errorf("lock file '%v' keeps changing", path)
}

func (self *database) openFile(file *dataFile, flags int) error {
	path := self.filePath(file)
	handle, err := os.OpenFile(path, flags, 0o644)
	if err != nil {
		return fmt.Errorf("failed to open data file '%v': %w", path, err)
	}
	writable := flags&os.O_RDWR != 0
	if file.data, file.freeFunc, err = mapFile(handle, self.config.FileSize,
		writable); err != nil {
		_ = handle.Close()
		return fmt.Errorf("failed to map data file '%v': %w", path, err)
	} else if !writable {
		return handle.Close()
	}
	self.closeWriter()
	self.writer = handle
	return nil
}

func (self *database) readConfig(configPath string, config Config) error {
	if _, err := toml.DecodeFile(configPath, &self.config); err != nil {
		return fmt.Errorf("failed to read config '%v': %w", configPath, err)
	} else if self.config.RecordSize < KeySize || self.config.FileSize < self.config.RecordSize {
		return fmt.Errorf("invalid config '%v'", configPath)
	} else if (config.FileSize != 0 && config.FileSize != self.config.FileSize) ||
		(config.RecordSize != 0 && config.RecordSize != self.config.RecordSize) {
		return fmt.Errorf("config does not match '%v'", configPath)
	}
	return nil
}

func (self *database) recordKey(data []byte, index int) uint64 {
	offset := index * self.config.RecordSize
	return binary.NativeEndian.Uint64(data[offset : offset+KeySize])
}

func (self *database) scan() error {
	entries, err := os.ReadDir(self.path)
	if err != nil {
		return fmt.Errorf("failed to read directory '%v': %w", self.path, err)
	}
	for _, entry := range entries {
		start, ok := parseFileName(entry.Name())
		if !ok || !entry.Type().IsRegular() {
			continue
		}
		if info, err := entry.Info(); err != nil {
			return fmt.Errorf("failed to stat file '%v': %w", entry.Name(), err)
		} else {
			count := int(info.Size()) / self.config.RecordSize
			self.files = append(self.files,
				dataFile{start: start, count: count, freeFunc: NilFreeFunc})
		}
	}
	slices.SortFunc(self.files, func(first, second dataFile) int {
		return compareKeys(first.start, second.start)
	})
	for index := range self.files {
		file := &self.files[index]
		flags := os.O_RDONLY
		if index == len(self.files)-1 && self.mode&ModeAccess != ModeReadOnly {
			flags = os.O_RDWR
		}
		if err = self.openFile(file, flags); err != nil {
			return fmt.Errorf("failed to open data file %v: %w", index, err)
		} else if file.count != 0 {
			self.last = self.recordKey(file.data, file.count-1)
		}
	}
	return nil
}

func (self *database) truncate() error {
	entries, err := os.ReadDir(self.path)
	if err != nil {
		return fmt.Errorf("failed to read directory '%v': %w", self.path, err)
	}
	for _, entry := range entries {
		if _, ok := parseFileName(entry.Name()); !ok || !entry.Type().IsRegular() {
			continue
		}
		path := filepath.Join(self.path, entry.Name())
		if err = os.Remove(path); err != nil {
			return fmt.Errorf("failed to remove data file '%v': %w", path, err)
		}
	}
	return nil
}

func (self *database) unlockDatabase() {
	if self.lock != nil {
		_ = os.Remove(self.lock.Name())
		_ = self.lock.Close()
		self.lock = nil
	}
}
