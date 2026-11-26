package sequence

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"syscall"
	"unsafe"

	"github.com/BurntSushi/toml"
	"orion.io/tools/metabox/pkg/market/base/quote"
)

type FreeFunc func() // NOTE: Always call returned FreeFunc with defer.

type Config struct {
	FileSize   int `toml:"file_size"`
	RecordSize int `toml:"record_size"`
}

type fileDatabase struct {
	locker sync.RWMutex
	path   string
	config Config
	files  []dataFile
	writer *os.File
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
	NameLength      = 20
	QuoteSize       = int(unsafe.Sizeof(quote.Quote{}))
)

func NilFreeFunc() {
}

func Create(path string, config Config) (Database, FreeFunc, error) {
	database, err := internalCreate(path, config)
	if err != nil {
		return nil, NilFreeFunc, fmt.Errorf("sequence.Create failed: %w", err)
	}
	return database, database.Free, nil
}

func Open(path string) (Database, FreeFunc, error) {
	database, err := internalOpen(path)
	if err != nil {
		return nil, NilFreeFunc, fmt.Errorf("sequence.Open failed: %w", err)
	}
	return database, database.Free, nil
}

func internalCreate(path string, config Config) (*fileDatabase, error) {
	config.FileSize = max(config.FileSize, 0)
	if config.FileSize == 0 {
		config.FileSize = DefaultFileSize
	}
	if config.RecordSize == 0 {
		config.RecordSize = QuoteSize
	}
	if config.RecordSize < KeySize {
		return nil, fmt.Errorf("record size is less than key size (%v)", config.RecordSize)
	} else if config.FileSize < config.RecordSize {
		return nil, fmt.Errorf("file size is less than record size (%v)", config.FileSize)
	} else if err := os.MkdirAll(path, 0o755); err != nil {
		return nil, fmt.Errorf("failed to create directory '%v': %w", path, err)
	}
	configPath := filepath.Join(path, ConfigName)
	file, err := os.OpenFile(configPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return nil, fmt.Errorf("failed to create config '%v': %w", configPath, err)
	}
	defer file.Close()
	if err = toml.NewEncoder(file).Encode(config); err != nil {
		return nil, fmt.Errorf("failed to write config '%v': %w", configPath, err)
	} else if err = file.Close(); err != nil {
		return nil, fmt.Errorf("failed to close config '%v': %w", configPath, err)
	}
	return &fileDatabase{path: path, config: config}, nil
}

func internalOpen(path string) (*fileDatabase, error) {
	database := &fileDatabase{path: path}
	configPath := filepath.Join(path, ConfigName)
	if _, err := toml.DecodeFile(configPath, &database.config); err != nil {
		return nil, fmt.Errorf("failed to read config '%v': %w", configPath, err)
	} else if database.config.RecordSize < KeySize ||
		database.config.FileSize < database.config.RecordSize {
		return nil, fmt.Errorf("invalid config '%v'", configPath)
	} else if err = database.scan(); err != nil {
		database.Free()
		return nil, fmt.Errorf("failed to scan directory '%v': %w", path, err)
	}
	return database, nil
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

func quoteBytes(quotes []quote.Quote) []byte {
	if len(quotes) == 0 {
		return nil
	}
	return unsafe.Slice((*byte)(unsafe.Pointer(&quotes[0])), len(quotes)*QuoteSize)
}

func (database *fileDatabase) Config() Config {
	return database.config
}

func (database *fileDatabase) Count() int {
	database.locker.RLock()
	defer database.locker.RUnlock()
	result := 0
	for _, file := range database.files {
		result += file.count
	}
	return result
}

func (database *fileDatabase) Free() {
	database.locker.Lock()
	defer database.locker.Unlock()
	for index := range database.files {
		database.files[index].freeFunc()
	}
	database.files = nil
	database.closeWriter()
}

func (database *fileDatabase) closeWriter() {
	if database.writer != nil {
		_ = database.writer.Close()
		database.writer = nil
	}
}

func (database *fileDatabase) filePath(file *dataFile) string {
	return filepath.Join(database.path, makeFileName(file.start))
}

func (database *fileDatabase) openFile(file *dataFile, flags int) error {
	path := database.filePath(file)
	handle, err := os.OpenFile(path, flags, 0o644)
	if err != nil {
		return fmt.Errorf("failed to open data file '%v': %w", path, err)
	}
	writable := flags&os.O_RDWR != 0
	if file.data, file.freeFunc, err = mapFile(handle, database.config.FileSize,
		writable); err != nil {
		_ = handle.Close()
		return fmt.Errorf("failed to map data file '%v': %w", path, err)
	} else if !writable {
		return handle.Close()
	}
	database.closeWriter()
	database.writer = handle
	return nil
}

func (database *fileDatabase) recordKey(data []byte, index int) uint64 {
	offset := index * database.config.RecordSize
	return binary.NativeEndian.Uint64(data[offset : offset+KeySize])
}

func (database *fileDatabase) scan() error {
	entries, err := os.ReadDir(database.path)
	if err != nil {
		return fmt.Errorf("failed to read directory '%v': %w", database.path, err)
	}
	for _, entry := range entries {
		start, ok := parseFileName(entry.Name())
		if !ok || !entry.Type().IsRegular() {
			continue
		}
		if info, err := entry.Info(); err != nil {
			return fmt.Errorf("failed to stat file '%v': %w", entry.Name(), err)
		} else {
			count := int(info.Size()) / database.config.RecordSize
			database.files = append(database.files,
				dataFile{start: start, count: count, freeFunc: NilFreeFunc})
		}
	}
	slices.SortFunc(database.files, func(first, second dataFile) int {
		return compareKeys(first.start, second.start)
	})
	for index := range database.files {
		file := &database.files[index]
		flags := os.O_RDONLY
		if index == len(database.files)-1 {
			flags = os.O_RDWR
		}
		if err = database.openFile(file, flags); err != nil {
			return fmt.Errorf("failed to open data file %v: %w", index, err)
		} else if file.count != 0 {
			database.last = database.recordKey(file.data, file.count-1)
		}
	}
	return nil
}
