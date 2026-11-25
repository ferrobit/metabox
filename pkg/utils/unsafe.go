package utils

import "unsafe"

const MaxInt = int(^uint(0) >> 1)
const MaxSlice = MaxInt

func MakeSlice[P *T, T any](pointer P) []byte {
	size := unsafe.Sizeof(*pointer)
	return (*[MaxSlice]byte)(unsafe.Pointer(pointer))[0:size:size]
}
