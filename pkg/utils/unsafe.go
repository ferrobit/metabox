package utils

import "unsafe"

type Pointer[T any] struct {
	pointer unsafe.Pointer
}

const MaxInt = int(^uint(0) >> 1)
const MaxSlice = MaxInt

func MakeSlice[P *T, T any](pointer P) []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(pointer)), unsafe.Sizeof(*pointer))
}

func NewPointer[T any](pointer unsafe.Pointer) Pointer[T] {
	return Pointer[T]{pointer: pointer}
}

func (self Pointer[T]) Get() *T {
	return (*T)(self.pointer)
}

func (self Pointer[T]) Index(index int) *T {
	var zero T
	return (*T)(unsafe.Add(self.pointer, index*int(unsafe.Sizeof(zero))))
}

func (self Pointer[T]) Offset(offset int) *T {
	return (*T)(unsafe.Add(self.pointer, offset))
}

func (self *Pointer[T]) Inc() {
	var zero T
	self.pointer = unsafe.Add(self.pointer, unsafe.Sizeof(zero))
}

func (self *Pointer[T]) Dec() {
	var zero T
	self.pointer = unsafe.Add(self.pointer, -int(unsafe.Sizeof(zero)))
}
