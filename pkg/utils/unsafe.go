package utils

import "unsafe"

const MaxInt = int(^uint(0) >> 1)
const MaxSlice = MaxInt

func MakeSlice[P *T, T any](pointer P) []byte {
	return unsafe.Slice((*byte)(unsafe.Pointer(pointer)), unsafe.Sizeof(*pointer))
}
