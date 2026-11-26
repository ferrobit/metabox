package memory

import (
	"errors"
	"fmt"
	"unsafe"
)

type Pool struct {
	size      int
	blocks    [][]uint64
	index     int
	offset    int
	used      int
	peak      int
	grown     int
	oversized int
}

type Stats struct {
	BlockSize int
	Blocks    int
	Full      int
	Used      int
	Peak      int
	Grown     int
	Oversized int
}

const Alignment = 8

func NewPool(size, count int) (*Pool, error) {
	if size <= 0 || size%Alignment != 0 {
		return nil, fmt.Errorf("memory.NewPool failed: invalid block size (%v)", size)
	} else if count <= 0 {
		return nil, fmt.Errorf("memory.NewPool failed: invalid number of blocks (%v)", count)
	}
	result := &Pool{size: size, blocks: make([][]uint64, count)}
	words := make([]uint64, count*size/Alignment)
	for index := range count {
		offset := index * size / Alignment
		result.blocks[index] = words[offset : offset+size/Alignment : offset+size/Alignment]
	}
	return result, nil
}

func align(length int) int {
	return (length + Alignment - 1) &^ (Alignment - 1)
}

func (self *Pool) Alloc(length int) ([]byte, error) {
	if length < 0 {
		return nil, fmt.Errorf("invalid length (%v)", length)
	} else if length == 0 {
		return nil, nil
	} else if length > self.size {
		self.oversized++
		words := make([]uint64, align(length)/Alignment)
		return unsafe.Slice((*byte)(unsafe.Pointer(&words[0])), length), nil
	} else if self.offset+length > self.size {
		self.next()
	}
	pointer := unsafe.Add(unsafe.Pointer(&self.blocks[self.index][0]), self.offset)
	self.offset, self.used = self.offset+align(length), self.used+align(length)
	return unsafe.Slice((*byte)(pointer), length), nil
}

func (self *Pool) Bytes(pointer unsafe.Pointer, length int) ([]byte, error) {
	if length != 0 && pointer == nil {
		return nil, errors.New("unexpected <nil> pointer")
	}
	result, err := self.Alloc(length)
	if err != nil {
		return nil, fmt.Errorf("failed to allocate %v bytes: %w", length, err)
	}
	copy(result, unsafe.Slice((*byte)(pointer), length))
	return result, nil
}

func (self *Pool) String(pointer unsafe.Pointer, length int) (string, error) {
	if data, err := self.Bytes(pointer, length); err != nil {
		return "", fmt.Errorf("failed to copy string: %w", err)
	} else if len(data) == 0 {
		return "", nil
	} else {
		return unsafe.String(&data[0], len(data)), nil
	}
}

func (self *Pool) Free() {
	if self.peak < self.used {
		self.peak = self.used
	}
	self.index, self.offset, self.used = 0, 0, 0
}

func (self *Pool) Stats() Stats {
	return Stats{BlockSize: self.size, Blocks: len(self.blocks), Full: self.index,
		Used: self.used, Peak: self.peak, Grown: self.grown, Oversized: self.oversized}
}

func (self *Pool) next() {
	if self.index++; self.index == len(self.blocks) {
		self.blocks = append(self.blocks, make([]uint64, self.size/Alignment))
		self.grown++
	}
	self.offset = 0
}
