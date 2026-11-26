package sequence

import "orion.io/tools/metabox/pkg/market/quote"

type Database interface {
	Config() Config
	Count() int
	Free()
	Read(key uint64, buffer []byte) (int, error)
	ReadQuotes(key uint64, quotes []quote.Tick) (int, error)
	Write(data []byte) error
	WriteQuotes(quotes []quote.Tick) error
}
