package order

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"unsafe"

	"orion.io/tools/metabox/pkg/database/sequence"
)

type FreeFunc func() // NOTE: Always call returned FreeFunc with defer.

type Header struct {
	Ticket Ulong
	Sync   Ulong
	Deal   Ulong
	Count  Ulong
}

type SyncEntry struct {
	Sync       Ulong
	Time       Long
	Order      Ulong
	Deal       Ulong
	Position   Ulong
	Volume     Double
	Price      Double
	StopLoss   Double
	TakeProfit Double
	Action     EnumTradeRequestActions
	Type       EnumOrderType
	Retcode    Uint
	_          [4]byte
	Symbol     [TextSize]byte
}

type Storage interface {
	Load() (Header, []Record, error)
	Save(header Header, records []Record) error
	Archive(closing *Closing) error
	Log(entry *SyncEntry) error
}

type MemoryStorage struct {
	Header   Header
	Records  []Record
	Closings []Closing
	Entries  []SyncEntry
}

type FileStorage struct {
	path    string
	durable bool
	archive sequence.Database
	syncs   sequence.Database
	buffer  []byte
}

const (
	SnapshotName  = "positions.dat"
	ArchiveName   = "archive"
	SyncsName     = "syncs"
	SnapshotMagic = "mbxorder"
)

var (
	_ Storage = &MemoryStorage{}
	_ Storage = &FileStorage{}
)

func NilFreeFunc() {
}

func NewFileStorage(path string, durable bool) (*FileStorage, FreeFunc, error) {
	result := &FileStorage{path: path, durable: durable}
	if err := result.open(); err != nil {
		result.Free()
		return nil, NilFreeFunc, fmt.Errorf("order.NewFileStorage failed: %w", err)
	}
	return result, result.Free, nil
}

func bytesOf[T any](items []T) []byte {
	var item T
	return unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(items))),
		len(items)*int(unsafe.Sizeof(item)))
}

func openSequence(path string, size int, durable bool) (sequence.Database, error) {
	config := sequence.DefaultConfig()
	config.RecordSize, config.Compression = size, sequence.CompressionNone
	if durable {
		config.Journal = sequence.JournalSync
	}
	database, _, err := sequence.New(path, sequence.ModeReadWrite|sequence.ModeCreate, config)
	if err != nil {
		return nil, fmt.Errorf("failed to open database '%v': %w", path, err)
	}
	return database, nil
}

func (self *MemoryStorage) Load() (Header, []Record, error) {
	return self.Header, slices.Clone(self.Records), nil
}

func (self *MemoryStorage) Save(header Header, records []Record) error {
	self.Header, self.Records = header, append(self.Records[:0], records...)
	return nil
}

func (self *MemoryStorage) Archive(closing *Closing) error {
	self.Closings = append(self.Closings, *closing)
	return nil
}

func (self *MemoryStorage) Log(entry *SyncEntry) error {
	if count := len(self.Entries); count != 0 && self.Entries[count-1].Sync == entry.Sync {
		self.Entries[count-1] = *entry
	} else {
		self.Entries = append(self.Entries, *entry)
	}
	return nil
}

func (self *FileStorage) Free() {
	if self.archive != nil {
		self.archive.Free()
		self.archive = nil
	}
	if self.syncs != nil {
		self.syncs.Free()
		self.syncs = nil
	}
}

func (self *FileStorage) Load() (Header, []Record, error) {
	var header Header
	data, err := os.ReadFile(filepath.Join(self.path, SnapshotName))
	if errors.Is(err, os.ErrNotExist) {
		return header, nil, nil
	} else if err != nil {
		return header, nil, fmt.Errorf("failed to read snapshot: %w", err)
	}
	headerSize, recordSize := int(unsafe.Sizeof(header)), int(unsafe.Sizeof(Record{}))
	if len(data) < len(SnapshotMagic)+headerSize || string(data[:len(SnapshotMagic)]) !=
		SnapshotMagic {
		return header, nil, errors.New("invalid snapshot header")
	}
	headers := make([]Header, 1)
	copy(bytesOf(headers), data[len(SnapshotMagic):])
	header = headers[0]
	body := data[len(SnapshotMagic)+headerSize:]
	if len(body) != int(header.Count)*recordSize {
		return header, nil, fmt.Errorf("invalid snapshot size (%v)", len(data))
	}
	records := make([]Record, header.Count)
	copy(bytesOf(records), body)
	return header, records, nil
}

func (self *FileStorage) Save(header Header, records []Record) error {
	self.buffer = append(self.buffer[:0], SnapshotMagic...)
	self.buffer = append(self.buffer, bytesOf([]Header{header})...)
	self.buffer = append(self.buffer, bytesOf(records)...)
	target := filepath.Join(self.path, SnapshotName)
	if err := writeFile(target+".tmp", self.buffer, self.durable); err != nil {
		return fmt.Errorf("failed to write snapshot: %w", err)
	} else if err = os.Rename(target+".tmp", target); err != nil {
		return fmt.Errorf("failed to rename snapshot: %w", err)
	} else if !self.durable {
		return nil
	} else if err = syncDirectory(self.path); err != nil {
		return fmt.Errorf("failed to sync '%v': %w", self.path, err)
	}
	return nil
}

func (self *FileStorage) Archive(closing *Closing) error {
	if err := self.archive.Write(sequence.MakeSlice([]Closing{*closing})); err != nil {
		return fmt.Errorf("failed to write closing '%v': %w", closing.Deal, err)
	}
	return nil
}

func (self *FileStorage) Log(entry *SyncEntry) error {
	if err := self.syncs.Write(sequence.MakeSlice([]SyncEntry{*entry})); err != nil {
		return fmt.Errorf("failed to write sync '%v': %w", entry.Sync, err)
	}
	return nil
}

func (self *FileStorage) ReadArchive(deal Ulong, target []Closing) (int, error) {
	count, err := self.archive.Read(uint64(deal), sequence.MakeSlice(target))
	if err != nil {
		return count, fmt.Errorf("failed to read archive from '%v': %w", deal, err)
	}
	return count, nil
}

func (self *FileStorage) ReadSyncs(sync Ulong, target []SyncEntry) (int, error) {
	count, err := self.syncs.Read(uint64(sync), sequence.MakeSlice(target))
	if err != nil {
		return count, fmt.Errorf("failed to read syncs from '%v': %w", sync, err)
	}
	return count, nil
}

func (self *FileStorage) open() error {
	var err error
	if err = os.MkdirAll(self.path, 0o755); err != nil {
		return fmt.Errorf("failed to create '%v': %w", self.path, err)
	} else if self.archive, err = openSequence(filepath.Join(self.path, ArchiveName),
		int(unsafe.Sizeof(Closing{})), self.durable); err != nil {
		return fmt.Errorf("failed to open archive: %w", err)
	} else if self.syncs, err = openSequence(filepath.Join(self.path, SyncsName),
		int(unsafe.Sizeof(SyncEntry{})), self.durable); err != nil {
		return fmt.Errorf("failed to open syncs: %w", err)
	}
	return nil
}

func writeFile(path string, data []byte, durable bool) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return fmt.Errorf("failed to create '%v': %w", path, err)
	}
	if _, err = file.Write(data); err == nil && durable {
		err = file.Sync()
	}
	if closeErr := file.Close(); err == nil && closeErr != nil {
		err = closeErr
	}
	if err != nil {
		return fmt.Errorf("failed to write '%v': %w", path, err)
	}
	return nil
}

func syncDirectory(path string) error {
	directory, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("failed to open '%v': %w", path, err)
	}
	defer directory.Close()
	if err = directory.Sync(); err != nil {
		return fmt.Errorf("failed to sync '%v': %w", path, err)
	}
	return nil
}
