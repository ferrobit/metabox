package sequence

import (
	"errors"
	"fmt"
	"unsafe"
)

type Slice struct {
	data  []byte
	size  int
	count int
	err   error
}

func MakeSlice[T any](items []T) Slice {
	var item T
	size, count := int(unsafe.Sizeof(item)), len(items)
	if size == 0 {
		return Slice{count: count, err: errors.New("element size is zero")}
	}
	data := unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(items))), size*count)
	return Slice{data: data, size: size, count: count}
}

func (self *fileDatabase) checkSlice(slice Slice) error {
	if slice.err != nil {
		return fmt.Errorf("invalid slice: %w", slice.err)
	} else if slice.size != self.config.RecordSize {
		return fmt.Errorf("element size (%v) does not match record size (%v)",
			slice.size, self.config.RecordSize)
	}
	return nil
}
