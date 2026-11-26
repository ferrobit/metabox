package sequence

import (
	"sync"

	"orion.io/tools/metabox/pkg/market/base/quote"
)

type Database interface {
	Config() Config
	Count() int
	Locker() *sync.RWMutex
	Read(key uint64, buffer []byte) (int, error)
	ReadQuotes(key uint64, quotes []quote.Quote) (int, error)
	Write(data []byte) error
	WriteQuotes(quotes []quote.Quote) error
}
