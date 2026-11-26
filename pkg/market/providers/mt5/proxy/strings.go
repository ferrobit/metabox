package proxy

import (
	"unsafe"

	"orion.io/tools/metabox/pkg/memory"
)

type Allocator interface {
	String(pointer unsafe.Pointer, length int) (string, error)
}

type Strings struct {
	values map[string]string
	limit  int
}

const InternLength = 64

var (
	_ Allocator = &Strings{}
	_ Allocator = &memory.Pool{}
)

func NewStrings(limit int) *Strings {
	return &Strings{values: make(map[string]string, limit), limit: limit}
}

func (self *Strings) String(pointer unsafe.Pointer, length int) (string, error) {
	if length == 0 {
		return "", nil
	}
	data := unsafe.Slice((*byte)(pointer), length)
	if value, ok := self.values[string(data)]; ok {
		return value, nil
	}
	value := string(data)
	if len(value) <= InternLength && len(self.values) < self.limit {
		self.values[value] = value
	}
	return value, nil
}
