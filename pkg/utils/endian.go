package utils

import "encoding/binary"

type Uint64BE [8]byte

func NewUint64BE(value uint64) Uint64BE {
	var result Uint64BE
	result.Set(value)
	return result
}

func (number Uint64BE) Get() uint64 {
	return binary.BigEndian.Uint64(number[:])
}

func (number *Uint64BE) Set(value uint64) {
	binary.BigEndian.PutUint64(number[:], value)
}

func (number *Uint64BE) Bytes() []byte {
	return number[:]
}
