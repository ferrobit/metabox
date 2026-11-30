package synapse

import (
	"fmt"
	"unsafe"
)

type Arena struct {
	size   int
	offset int
	chunks [][]uint64
	large  [][]uint64
}

const (
	ArenaChunkSize = 1 << 20
	arenaAlign     = 8
)

func NewArena(size int) *Arena {
	return &Arena{size: align(max(size, arenaAlign))}
}

func align(size int) int {
	return (size + arenaAlign - 1) &^ (arenaAlign - 1)
}

func (self *Arena) Alloc(size int) (unsafe.Pointer, error) {
	if size <= 0 {
		return nil, fmt.Errorf("invalid allocation size (%v)", size)
	}
	size = align(size)
	if size > self.size {
		chunk := make([]uint64, size/arenaAlign)
		self.large = append(self.large, chunk)
		return unsafe.Pointer(unsafe.SliceData(chunk)), nil
	}
	if len(self.chunks) == 0 || self.offset+size > self.size {
		self.chunks = append(self.chunks, make([]uint64, self.size/arenaAlign))
		self.offset = 0
	}
	chunk := self.chunks[len(self.chunks)-1]
	pointer := unsafe.Add(unsafe.Pointer(unsafe.SliceData(chunk)), self.offset)
	self.offset += size
	return pointer, nil
}

func (self *Arena) Chunks() int {
	return len(self.chunks) + len(self.large)
}

func (self *Arena) Free() {
	self.offset, self.chunks, self.large = 0, nil, nil
}
