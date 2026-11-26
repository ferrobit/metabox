package sequence

type Database interface {
	Config() Config
	Count() int
	Free()
	Read(key uint64, target Slice) (int, error)
	Write(source Slice) error
}
