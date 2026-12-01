package synapse

import (
	"errors"
	"fmt"
	"reflect"
	"unsafe"

	"orion.io/tools/metabox/pkg/utils"
)

func NewArray[T any](arena *Arena, capacity int) (Array[T], error) {
	var zero T
	class := reflect.TypeFor[T]()
	if capacity <= 0 {
		return Array[T]{}, fmt.Errorf("invalid array capacity (%v)", capacity)
	} else if unsafe.Sizeof(zero) == 0 {
		return Array[T]{}, errors.New("unexpected zero-sized array element")
	} else if hasPointers(class) {
		return Array[T]{}, fmt.Errorf("unexpected pointers in array element '%v'", class)
	} else if buffer, err := arena.Alloc(int(unsafe.Sizeof(zero)) * capacity); err != nil {
		return Array[T]{}, fmt.Errorf("failed to allocate array of %v '%v': %w", capacity, class,
			err)
	} else {
		return Array[T]{capacity: capacity, buffer: buffer}, nil
	}
}

func hasPointers(class reflect.Type) bool {
	switch kind := class.Kind(); {
	case kind >= reflect.Bool && kind <= reflect.Complex128:
		return false
	case kind == reflect.Array:
		return class.Len() != 0 && hasPointers(class.Elem())
	case kind == reflect.Struct:
		for index := range class.NumField() {
			if hasPointers(class.Field(index).Type) {
				return true
			}
		}
		return false
	default:
		return true
	}
}

func (self *Array[T]) Capacity() int {
	return self.capacity
}

func (self *Array[T]) Length() int {
	return self.length
}

// NOTE: Pushed counts the values pushed since the array was made or reset, also the ones the ring
// has dropped: a block that reads the array finds the new values by it.
func (self *Array[T]) Pushed() uint64 {
	return self.pushed
}

// NOTE: Version counts every change of the array (a push, a drop, a reset) and is never reset: a
// block that keeps it knows whether the array changed since it looked last.
func (self *Array[T]) Version() uint64 {
	return self.version
}

func (self *Array[T]) Get(index int) T {
	return *self.pointer().Index(self.position(index))
}

func (self *Array[T]) Last() T {
	return *self.pointer().Index(self.position(self.length - 1))
}

func (self *Array[T]) Copy(target []T) int {
	count := min(len(target), self.length)
	pointer := self.pointer()
	for index := range count {
		target[index] = *pointer.Index(self.position(index))
	}
	return count
}

func (self *Array[T]) First() ArrayIterator[T] {
	return ArrayIterator[T]{pointer: self.pointer(), index: self.offset, capacity: self.capacity,
		count: self.length}
}

func (self *Array[T]) Push(value T) {
	*self.pointer().Index(self.position(self.length)) = value
	self.version++
	if self.pushed++; self.length < self.capacity {
		self.length++
	} else if self.offset++; self.offset == self.capacity {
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
	if self.offset += count; self.offset >= self.capacity {
		self.offset -= self.capacity
	}
}

func (self *Array[T]) Reset() {
	self.offset, self.length, self.pushed = 0, 0, 0
	self.version++
}

func (self *Array[T]) position(index int) int {
	if index += self.offset; index >= self.capacity {
		index -= self.capacity
	}
	return index
}

func (self *Array[T]) pointer() utils.Pointer[T] {
	return utils.NewPointer[T](self.buffer)
}

func (self *ArrayIterator[T]) Valid() bool {
	return self.count > 0
}

func (self *ArrayIterator[T]) Count() int {
	return self.count
}

func (self *ArrayIterator[T]) Get() *T {
	return self.pointer.Index(self.index)
}

func (self *ArrayIterator[T]) Next() {
	if self.index++; self.index == self.capacity {
		self.index = 0
	}
	self.count--
}
