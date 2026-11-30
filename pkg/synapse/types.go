package synapse

import (
	"unsafe"

	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/utils"
)

type Datetime = quote.Datetime
type Double = quote.Double
type Int = quote.Int
type Long = quote.Long
type Period = quote.Period
type Point = quote.Point
type Price = quote.Price
type Tick = quote.Tick
type Time = quote.Time

type Wave struct {
	Period    Period
	Amplitude Double
}

type Array[T any] struct {
	capacity int
	offset   int
	length   int
	buffer   unsafe.Pointer
}

type ArrayIterator[T any] struct {
	pointer  utils.Pointer[T]
	index    int
	capacity int
	count    int
}

type Block interface {
	Init(init *Init) error
	Run() error
}

type Init struct {
	Arena *Arena
}
