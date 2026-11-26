package sequence

type Database interface {
	Check() error
	Compact() error
	Config() Config
	Count() int
	Free()
	Read(key uint64, target Slice) (int, error)
	Sync() error
	Write(source Slice) error
}
