package sequence

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/BurntSushi/toml"
)

type FreeFunc func() // NOTE: Always call returned FreeFunc with defer.

type Config struct {
	Version          int           `toml:"version"`
	FileSize         int           `toml:"file_size"`
	RecordSize       int           `toml:"record_size"`
	BatchSize        int           `toml:"batch_size"`
	BatchCount       int           `toml:"batch_count"`
	BatchTimeout     time.Duration `toml:"batch_timeout"`
	Compression      string        `toml:"compression"`
	CompressionLevel string        `toml:"compression_level"`
	CompressionDelay time.Duration `toml:"compression_delay"`
	CacheFiles       int           `toml:"cache_files"`
	Journal          string        `toml:"journal"`
	JournalSize      int           `toml:"journal_size"`
	Prefetch         int           `toml:"-"` // NOTE: Runtime option, 0 disables prefetch.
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
	locker      sync.RWMutex
	compactor   sync.Mutex
	cache       sync.Mutex
	packer      *packer
	journal     *journal
	path        string
	mode        Mode
	config      Config
	files       []dataFile
	lock        *os.File
	last        uint64
	changes     uint64
	kick        chan struct{}
	done        chan struct{}
	group       sync.WaitGroup
	recovering  bool
	prefetched  atomic.Uint64
	prefetchers sync.WaitGroup
	loading     []uint64
	loaded      *sync.Cond
}

type dataFile struct {
	name     uint64
	start    uint64
	offset   int
	last     uint64
	count    int
	dirty    bool
	packed   bool
	used     uint64
	data     []byte
	freeFunc FreeFunc
}

const (
	CompactDelay    = 5 * time.Second
	ConfigName      = "sequence.toml"
	CurrentVersion  = 2
	DefaultTimeout  = time.Second
	DefaultFileSize = 2 << 20
	HeaderMagic     = uint64(0x3171657378626f6d) // NOTE: Bytes "mobxseq1" on little-endian.
	HeaderSize      = 2 * KeySize
	KeySize         = int(unsafe.Sizeof(uint64(0)))
	LockAttempts    = 3
	LockName        = "sequence.lock"
	NameLength      = 20
	MergeSuffix     = ".merge" + TempSuffix
	TempSuffix      = ".tmp"
)

var _ Database = &database{}

func NilFreeFunc() {
}

func New(path string, mode Mode, config Config) (Database, FreeFunc, error) {
	result := &database{}
	if err := result.internalNew(path, mode, config); err != nil {
		return nil, NilFreeFunc, fmt.Errorf("sequence.New failed: %w", err)
	} else if result.writable() {
		result.startCompactor(CompactDelay)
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

func applyCompression(target *Config, source Config) error {
	if source.Compression != "" {
		target.Compression = source.Compression
	} else if target.Compression == "" {
		target.Compression = CompressionNone
	}
	if source.CompressionLevel != "" {
		target.CompressionLevel = source.CompressionLevel
	} else if target.CompressionLevel == "" {
		target.CompressionLevel = LevelFastest
	}
	if source.CompressionDelay > 0 {
		target.CompressionDelay = source.CompressionDelay
	} else if target.CompressionDelay <= 0 {
		target.CompressionDelay = DefaultCompressionDelay
	}
	if source.CacheFiles > 0 {
		target.CacheFiles = source.CacheFiles
	} else if target.CacheFiles <= 0 {
		target.CacheFiles = DefaultCacheFiles
	}
	if target.Compression != CompressionNone && target.Compression != CompressionZstd &&
		target.Compression != CompressionS2 {
		return fmt.Errorf("unsupported compression '%v'", target.Compression)
	} else if _, err := encoderLevel(target.CompressionLevel); err != nil {
		return fmt.Errorf("failed to check compression level: %w", err)
	}
	return nil
}

func applyJournal(target *Config, source Config) error {
	if source.Journal != "" {
		target.Journal = source.Journal
	} else if target.Journal == "" {
		target.Journal = JournalNone
	}
	if source.JournalSize > 0 {
		target.JournalSize = source.JournalSize
	} else if target.JournalSize <= 0 {
		target.JournalSize = DefaultJournalSize
	}
	if target.Journal != JournalNone && target.Journal != JournalSync {
		return fmt.Errorf("unsupported journal mode '%v'", target.Journal)
	}
	return nil
}

func writeFile(path string, durable bool, chunks ...[]byte) error {
	temp := path + TempSuffix
	if err := writeChunks(temp, durable, chunks); err != nil {
		return fmt.Errorf("failed to write file '%v': %w", temp, err)
	} else if err = os.Rename(temp, path); err != nil {
		return fmt.Errorf("failed to rename file '%v': %w", temp, err)
	}
	return nil
}

func writeChunks(path string, durable bool, chunks [][]byte) error {
	handle, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer handle.Close()
	for index, chunk := range chunks {
		if _, err = handle.Write(chunk); err != nil {
			return fmt.Errorf("failed to write chunk %v: %w", index, err)
		}
	}
	if durable {
		if err = syncFile(handle); err != nil {
			return fmt.Errorf("failed to sync file: %w", err)
		}
	}
	if err = handle.Close(); err != nil {
		return fmt.Errorf("failed to close file: %w", err)
	}
	return nil
}

func (self *database) Config() Config {
	return self.config
}

func (self *database) Count() int {
	self.locker.RLock()
	defer self.locker.RUnlock()
	result := 0
	for index := range self.files {
		result += self.files[index].count
	}
	return result
}

func (self *database) Free() {
	self.stopCompactor()
	self.lockWrite()
	defer self.locker.Unlock()
	if self.writable() && self.journal != nil {
		// NOTE: Free cannot report errors; call Sync before Free to check them.
		_ = self.checkpoint()
	} else if self.writable() {
		_ = self.flushFiles()
	}
	self.closeJournal()
	for index := range self.files {
		self.releaseFile(&self.files[index])
	}
	self.files = nil
	self.unlockDatabase()
}

func (self *database) capacity() int {
	return self.config.FileSize / self.config.RecordSize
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

func (self *database) createConfig(configPath string, config Config) error {
	config.Version, config.FileSize = CurrentVersion, max(config.FileSize, 0)
	if config.FileSize == 0 {
		config.FileSize = DefaultFileSize
	}
	if config.RecordSize < KeySize {
		return fmt.Errorf("record size is less than key size (%v)", config.RecordSize)
	} else if config.FileSize < config.RecordSize {
		return fmt.Errorf("file size is less than record size (%v)", config.FileSize)
	}
	config.BatchSize, config.BatchCount, config.BatchTimeout = max(config.BatchSize, 0),
		max(config.BatchCount, 0), max(config.BatchTimeout, 0)
	if config.BatchSize == 0 {
		config.BatchSize = config.FileSize
	}
	if config.BatchTimeout == 0 {
		config.BatchTimeout = DefaultTimeout
	}
	if err := applyCompression(&config, Config{}); err != nil {
		return fmt.Errorf("failed to apply compression config: %w", err)
	} else if err = applyJournal(&config, Config{}); err != nil {
		return fmt.Errorf("failed to apply journal config: %w", err)
	}
	config.Prefetch = max(config.Prefetch, 0)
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

func (self *database) dataPath(name uint64) string {
	return filepath.Join(self.path, makeFileName(name))
}

func (self *database) dropFile(file *dataFile) error {
	self.releaseFile(file)
	if !self.writable() {
		return nil
	} else if err := os.Remove(self.dataPath(file.name)); err != nil {
		return fmt.Errorf("failed to remove data file '%v': %w", self.dataPath(file.name), err)
	}
	return nil
}

func (self *database) internalNew(path string, mode Mode, config Config) error {
	self.loaded = sync.NewCond(&self.cache)
	// NOTE: Record size 0 on open takes the stored one; creation requires an explicit size.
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
	if err == nil && self.writable() && self.config.Version < CurrentVersion {
		err = self.upgrade(configPath)
	}
	var pending []byte
	if err != nil {
		return fmt.Errorf("failed to prepare database '%v': %w", path, err)
	} else if pending, err = self.pendingJournal(); err != nil {
		return fmt.Errorf("failed to check journal: %w", err)
	} else if len(pending) != 0 && !self.writable() {
		return errors.New("journal is not empty, open the database for writing to recover it")
	}
	self.recovering = len(pending) != 0
	if err = self.scan(); err != nil {
		return fmt.Errorf("failed to scan directory '%v': %w", path, err)
	} else if err = self.recoverJournal(pending); err != nil {
		return fmt.Errorf("failed to recover journal: %w", err)
	}
	dispose = false
	return nil
}

func (self *database) lastKey(file *dataFile) uint64 {
	return file.last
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

func (self *database) normalize() error {
	result, previous := self.files[:0], -1
	for index := range self.files {
		file := self.files[index]
		position := 0
		if key := uint64(0); previous >= 0 && file.count != 0 &&
			file.start <= self.lastKey(&result[previous]) {
			key = self.lastKey(&result[previous])
			if err := self.loadFile(&file); err != nil {
				return fmt.Errorf("failed to load data file %v: %w", index, err)
			}
			position = self.searchRecord(self.records(&file), file.count, key)
			if position < file.count && self.recordKey(self.records(&file), position) == key {
				position++
			}
		}
		file.offset += position * self.config.RecordSize
		file.count -= position
		if file.count == 0 {
			if err := self.dropFile(&file); err != nil {
				return fmt.Errorf("failed to drop empty data file %v: %w", index, err)
			}
			continue
		}
		if position != 0 {
			file.start = self.recordKey(self.records(&file), 0)
		}
		if self.writable() {
			if position != 0 {
				self.writeHeader(&file)
			}
			if err := self.renameFile(&file); err != nil {
				return fmt.Errorf("failed to rename data file %v: %w", index, err)
			}
		}
		result = append(result, file)
		previous++
	}
	clear(self.files[len(result):])
	self.files = result
	return nil
}

func (self *database) openFile(file *dataFile) error {
	if packed, err := self.packedFile(file); err != nil {
		return fmt.Errorf("failed to detect data file format: %w", err)
	} else if packed && (!self.writable() || self.compressing()) {
		return nil
	} else if packed {
		if err = self.unpackFile(file); err != nil {
			return fmt.Errorf("failed to unpack data file: %w", err)
		}
	}
	if err := self.mapRaw(file); err != nil {
		return fmt.Errorf("failed to map data file: %w", err)
	} else if !self.writable() || !self.compressing() || file.count == 0 {
		return nil
	}
	file.packed, file.dirty = true, true
	err := self.storeFile(file, self.dataPath(file.name))
	file.freeFunc()
	file.freeFunc, file.data, file.offset = NilFreeFunc, nil, HeaderSize
	if err != nil {
		return fmt.Errorf("failed to pack data file: %w", err)
	}
	return nil
}

func (self *database) packedFile(file *dataFile) (bool, error) {
	path := self.dataPath(file.name)
	handle, err := os.Open(path)
	if err != nil {
		return false, fmt.Errorf("failed to open data file '%v': %w", path, err)
	}
	defer handle.Close()
	magic := make([]byte, KeySize)
	if _, err = io.ReadFull(handle, magic); err != nil ||
		!packedMagic(binary.NativeEndian.Uint64(magic)) {
		return false, nil
	} else if _, err = handle.Seek(0, io.SeekStart); err != nil {
		return false, fmt.Errorf("failed to seek data file '%v': %w", path, err)
	} else if err = self.openPacked(file, handle); err != nil {
		return false, fmt.Errorf("failed to open packed data file '%v': %w", path, err)
	}
	return true, nil
}

func (self *database) unpackFile(file *dataFile) error {
	if err := self.loadFile(file); err != nil {
		return fmt.Errorf("failed to load packed data file: %w", err)
	}
	defer self.releaseFile(file)
	file.packed = false
	if err := writeFile(self.dataPath(file.name), false,
		file.data[:HeaderSize+file.count*self.config.RecordSize]); err != nil {
		file.packed = true
		return fmt.Errorf("failed to write raw data file: %w", err)
	}
	file.packed = true
	return nil
}

func (self *database) mapRaw(file *dataFile) error {
	file.packed = false
	path := self.dataPath(file.name)
	flags, writable := os.O_RDONLY, self.writable()
	if writable {
		flags = os.O_RDWR
	}
	handle, err := os.OpenFile(path, flags, 0)
	if err != nil {
		return fmt.Errorf("failed to open data file '%v': %w", path, err)
	}
	defer handle.Close()
	if info, err := handle.Stat(); err != nil {
		return fmt.Errorf("failed to stat data file '%v': %w", path, err)
	} else if file.data, file.freeFunc, err = mapFile(handle, HeaderSize+self.config.FileSize,
		writable); err != nil {
		return fmt.Errorf("failed to map data file '%v': %w", path, err)
	} else if err = self.readHeader(file, int(info.Size())); err != nil {
		return fmt.Errorf("failed to read header of data file '%v': %w", path, err)
	} else if size := int64(HeaderSize + self.config.FileSize); writable && info.Size() < size &&
		self.config.Version >= CurrentVersion {
		if err = handle.Truncate(size); err != nil {
			return fmt.Errorf("failed to extend data file '%v': %w", path, err)
		}
	}
	return nil
}

func (self *database) readConfig(configPath string, config Config) error {
	if _, err := toml.DecodeFile(configPath, &self.config); err != nil {
		return fmt.Errorf("failed to read config '%v': %w", configPath, err)
	} else if self.config.RecordSize < KeySize || self.config.FileSize < self.config.RecordSize {
		return fmt.Errorf("invalid config '%v'", configPath)
	} else if self.config.Version > CurrentVersion {
		return fmt.Errorf("unsupported version (%v) of config '%v'", self.config.Version, configPath)
	} else if (config.FileSize != 0 && config.FileSize != self.config.FileSize) ||
		(config.RecordSize != 0 && config.RecordSize != self.config.RecordSize) {
		return fmt.Errorf("config does not match '%v'", configPath)
	}
	self.config.Version = max(self.config.Version, 1)
	if config.BatchSize > 0 {
		self.config.BatchSize = config.BatchSize
	} else if self.config.BatchSize <= 0 {
		self.config.BatchSize = self.config.FileSize
	}
	if config.BatchCount > 0 {
		self.config.BatchCount = config.BatchCount
	}
	if config.BatchTimeout > 0 {
		self.config.BatchTimeout = config.BatchTimeout
	} else if self.config.BatchTimeout <= 0 {
		self.config.BatchTimeout = DefaultTimeout
	}
	if err := applyCompression(&self.config, config); err != nil {
		return fmt.Errorf("failed to apply compression config: %w", err)
	} else if err = applyJournal(&self.config, config); err != nil {
		return fmt.Errorf("failed to apply journal config: %w", err)
	}
	self.config.Prefetch = max(config.Prefetch, 0)
	return nil
}

func (self *database) readHeader(file *dataFile, size int) error {
	recordSize := self.config.RecordSize
	if size >= HeaderSize && binary.NativeEndian.Uint64(file.data) == HeaderMagic {
		if first := binary.NativeEndian.Uint64(file.data[KeySize:]); first > uint64(self.capacity()) {
			return fmt.Errorf("invalid first record (%v)", first)
		} else {
			file.offset = HeaderSize + int(first)*recordSize
		}
	} else if self.config.Version < CurrentVersion {
		file.offset = 0
	} else if size < HeaderSize {
		file.offset = size
	} else {
		return errors.New("invalid header magic")
	}
	if file.offset > size {
		return fmt.Errorf("file size (%v) is less than data offset (%v)", size, file.offset)
	}
	file.count = (size - file.offset) / recordSize
	if self.recovering && self.config.Version >= CurrentVersion {
		// NOTE: Pages written after the last checkpoint may be lost; the journal restores them.
		file.count = self.scanEnd(file.data[file.offset:], file.count)
		clear(file.data[file.offset+file.count*recordSize : size])
	} else if self.config.Version >= CurrentVersion {
		file.count = self.searchEnd(file.data[file.offset:], file.count)
	}
	if file.count != 0 {
		file.start = self.recordKey(self.records(file), 0)
		file.last = self.recordKey(self.records(file), file.count-1)
	}
	return nil
}

func (self *database) recordKey(data []byte, index int) uint64 {
	offset := index * self.config.RecordSize
	return binary.NativeEndian.Uint64(data[offset : offset+KeySize])
}

func (self *database) records(file *dataFile) []byte {
	return file.data[file.offset : file.offset+file.count*self.config.RecordSize]
}

func (self *database) renameFile(file *dataFile) error {
	if file.name == file.start {
		return nil
	}
	source, target := self.dataPath(file.name), self.dataPath(file.start)
	if err := os.Link(source, target); errors.Is(err, fs.ErrExist) {
		return nil
	} else if err != nil {
		return fmt.Errorf("failed to link data file '%v' to '%v': %w", source, target, err)
	} else if err = os.Remove(source); err != nil {
		return fmt.Errorf("failed to remove data file '%v': %w", source, err)
	}
	file.name = file.start
	return nil
}

func (self *database) room(index int) int {
	if index < 0 {
		return 0
	}
	file := &self.files[index]
	return (HeaderSize+self.config.FileSize-file.offset)/self.config.RecordSize - file.count
}

func (self *database) scan() error {
	entries, err := os.ReadDir(self.path)
	if err != nil {
		return fmt.Errorf("failed to read directory '%v': %w", self.path, err)
	}
	for _, entry := range entries {
		if name := entry.Name(); self.writable() && strings.HasSuffix(name, TempSuffix) {
			if err = os.Remove(filepath.Join(self.path, name)); err != nil {
				return fmt.Errorf("failed to remove temporary file '%v': %w", name, err)
			}
		} else if start, ok := parseFileName(name); ok && entry.Type().IsRegular() {
			self.files = append(self.files, dataFile{name: start, start: start, freeFunc: NilFreeFunc})
		}
	}
	for index := range self.files {
		if err = self.openFile(&self.files[index]); err != nil {
			return fmt.Errorf("failed to open data file %v: %w", index, err)
		}
	}
	slices.SortFunc(self.files, func(first, second dataFile) int {
		if result := compareKeys(first.start, second.start); result != 0 {
			return result
		}
		return compareKeys(first.name, second.name)
	})
	if err = self.normalize(); err != nil {
		return fmt.Errorf("failed to normalize data files: %w", err)
	} else if err = self.trimCache(); err != nil {
		return fmt.Errorf("failed to trim cache: %w", err)
	} else if length := len(self.files); length != 0 {
		self.last = self.lastKey(&self.files[length-1])
	}
	return nil
}

func (self *database) searchFile(key uint64) (int, bool) {
	// NOTE: Files are indexed in place because the cache updates them under RLock.
	result := sort.Search(len(self.files), func(index int) bool {
		return self.files[index].start >= key
	})
	return result, result < len(self.files) && self.files[result].start == key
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
	if err = os.Remove(self.journalPath()); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("failed to remove journal: %w", err)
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

func (self *database) upgrade(configPath string) error {
	entries, err := os.ReadDir(self.path)
	if err != nil {
		return fmt.Errorf("failed to read directory '%v': %w", self.path, err)
	}
	header := make([]byte, HeaderSize)
	binary.NativeEndian.PutUint64(header, HeaderMagic)
	for _, entry := range entries {
		if _, ok := parseFileName(entry.Name()); !ok || !entry.Type().IsRegular() {
			continue
		}
		path := filepath.Join(self.path, entry.Name())
		if data, err := os.ReadFile(path); err != nil {
			return fmt.Errorf("failed to read data file '%v': %w", path, err)
		} else if len(data) >= HeaderSize && binary.NativeEndian.Uint64(data) == HeaderMagic {
			continue
		} else if err = writeFile(path, false, header, data); err != nil {
			return fmt.Errorf("failed to upgrade data file '%v': %w", path, err)
		}
	}
	var buffer bytes.Buffer
	config := self.config
	config.Version = CurrentVersion
	if err = toml.NewEncoder(&buffer).Encode(config); err != nil {
		return fmt.Errorf("failed to encode config: %w", err)
	} else if err = writeFile(configPath, false, buffer.Bytes()); err != nil {
		return fmt.Errorf("failed to write config '%v': %w", configPath, err)
	}
	self.config = config
	return nil
}

func (self *database) writable() bool {
	return self.mode&ModeAccess != ModeReadOnly
}

func (self *database) writeHeader(file *dataFile) {
	first := (file.offset - HeaderSize) / self.config.RecordSize
	file.dirty = true
	binary.NativeEndian.PutUint64(file.data, HeaderMagic)
	binary.NativeEndian.PutUint64(file.data[KeySize:HeaderSize], uint64(first))
}
