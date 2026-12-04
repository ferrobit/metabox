package synapse

import (
	"fmt"
)

func NewArray[T any](capacity int) (Array[T], error) {
	if capacity <= 0 {
		return Array[T]{}, fmt.Errorf("invalid array capacity (%v)", capacity)
	}
	return Array[T]{buffer: make([]T, capacity)}, nil
}

func (self *Array[T]) Capacity() int {
	return len(self.buffer)
}

func (self *Array[T]) Length() int {
	return self.length
}

// NOTE: Pushed counts the values pushed since the array was made or reset, also the ones the ring
// has dropped: a block that reads the array finds the new values by it (Added).
func (self *Array[T]) Pushed() uint64 {
	return self.pushed
}

// NOTE: Version counts every change of the array (a push, a drop, a reset) and is never reset: a
// block that keeps it knows whether the array changed since it looked last.
func (self *Array[T]) Version() uint64 {
	return self.version
}

func (self *Array[T]) Info() ArrayInfo {
	return self.info
}

func (self *Array[T]) SetInfo(info ArrayInfo) {
	self.info = info
}

func (self *Array[T]) Mark() ArrayMark {
	return ArrayMark{pushed: self.pushed, resets: self.resets}
}

// NOTE: Added tells a reader how many values were pushed since its mark: they are the newest ones.
// It is false when the array was reset since then, so that the reader takes it again as a whole.
func (self *Array[T]) Added(mark ArrayMark) (int, bool) {
	if mark.resets != self.resets || self.pushed < mark.pushed {
		return 0, false
	}
	return int(self.pushed - mark.pushed), true
}

func (self *Array[T]) Get(index int) T {
	return self.buffer[self.position(index)]
}

func (self *Array[T]) Last() T {
	return self.buffer[self.position(self.length-1)]
}

func (self *Array[T]) Copy(target []T) int {
	count := min(len(target), self.length)
	for index := range count {
		target[index] = self.buffer[self.position(index)]
	}
	return count
}

func (self *Array[T]) First() ArrayIterator[T] {
	return ArrayIterator[T]{buffer: self.buffer, index: self.offset, count: self.length}
}

func (self *Array[T]) Push(value T) {
	self.buffer[self.position(self.length)] = value
	self.version++
	if self.pushed++; self.length < len(self.buffer) {
		self.length++
	} else if self.offset++; self.offset == len(self.buffer) {
		self.offset = 0
	}
}

// NOTE: Drop lets go of the oldest values: the array keeps the newest Length() - count of them.
func (self *Array[T]) Drop(count int) {
	count = min(max(count, 0), self.length)
	if count == 0 {
		return
	}
	self.length -= count
	self.version++
	if self.offset += count; self.offset >= len(self.buffer) {
		self.offset -= len(self.buffer)
	}
}

func (self *Array[T]) Reset() {
	self.offset, self.length, self.pushed = 0, 0, 0
	self.resets++
	self.version++
}

// NOTE: Grow moves the values into a new room of the capacity given: a capacity under the length
// keeps the newest values. The blocks that point at the array see the new room; Pushed stays,
// Version counts the move.
func (self *Array[T]) Grow(capacity int) error {
	if capacity <= 0 {
		return fmt.Errorf("invalid array capacity (%v)", capacity)
	}
	self.grow(capacity)
	return nil
}

// NOTE: Reserve grows the room to hold capacity values when it holds less: a block that sizes its
// output by its input calls it when the input has grown.
func (self *Array[T]) Reserve(capacity int) {
	if capacity > len(self.buffer) {
		self.grow(capacity)
	}
}

func (self *Array[T]) grow(capacity int) {
	buffer, keep := make([]T, capacity), min(self.length, capacity)
	for index := range keep {
		buffer[index] = self.Get(self.length - keep + index)
	}
	self.buffer, self.offset, self.length = buffer, 0, keep
	self.version++
}

func (self *Array[T]) position(index int) int {
	if index += self.offset; index >= len(self.buffer) {
		index -= len(self.buffer)
	}
	return index
}

func (self *Array[T]) summary() (int, int, uint64, any, any) {
	if self.length == 0 {
		return 0, len(self.buffer), self.pushed, nil, nil
	}
	return self.length, len(self.buffer), self.pushed, self.Get(0), self.Last()
}

func (self *ArrayIterator[T]) Valid() bool {
	return self.count > 0
}

func (self *ArrayIterator[T]) Count() int {
	return self.count
}

func (self *ArrayIterator[T]) Get() *T {
	return &self.buffer[self.index]
}

func (self *ArrayIterator[T]) Next() {
	if self.index++; self.index == len(self.buffer) {
		self.index = 0
	}
	self.count--
}
