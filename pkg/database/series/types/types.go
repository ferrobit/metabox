package types

import (
	"syscall"
	"time"

	"orion.io/tools/metabox/pkg/log"
)

type FreeFunc func() // NOTE: Always call returned FreeFunc with defer.
type Mode int

type Config struct {
	Version          int           `toml:"version"`
	UUID             string        `toml:"uuid"`
	Provider         string        `toml:"provider"`
	Symbol           string        `toml:"symbol"`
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
	Prefetch         int           `toml:"-"` // NOTE: Runtime option, 0 is off, -1 is auto.
	Log              log.Logger    `toml:"-"` // NOTE: Runtime option, <nil> discards messages.
}

type Status struct {
	Path     string
	Files    int
	Packed   int
	Skipped  int
	Records  int64
	DataSize int64 // NOTE: Size of the records before compression.
	FileSize int64 // NOTE: Sum of file sizes; raw files are sparse, DiskSize is the real one.
	DiskSize int64
	Modified time.Time
}

const (
	ConfigName         = "series.toml"
	ModeReadOnly  Mode = syscall.O_RDONLY
	ModeWriteOnly Mode = syscall.O_WRONLY
	ModeReadWrite Mode = syscall.O_RDWR
	ModeCreate    Mode = syscall.O_CREAT
	ModeExclusive Mode = syscall.O_EXCL
	ModeTruncate  Mode = syscall.O_TRUNC
	ModeAccess    Mode = ModeReadOnly | ModeWriteOnly | ModeReadWrite
)

func NilFreeFunc() {
}
