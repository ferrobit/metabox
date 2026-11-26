package proxy

import (
	"errors"
	"fmt"
	"unsafe"
)

type Reader struct {
	words     []uint64
	data      []byte
	records   []uint32
	allocator Allocator
	kind      Kind
}

func NewReader(capacity, records int, allocator Allocator) *Reader {
	words := make([]uint64, (max(capacity, HeaderSize)+Alignment-1)/Alignment)
	data := unsafe.Slice((*byte)(unsafe.Pointer(&words[0])), len(words)*Alignment)
	return &Reader{words: words, data: data, records: make([]uint32, 0, records),
		allocator: allocator}
}

func (self *Reader) Load(packet []byte) error {
	self.records, self.kind = self.records[:0], 0
	if len(packet) < HeaderSize {
		return fmt.Errorf("packet is too short (%v)", len(packet))
	} else if len(packet) > len(self.data) {
		return fmt.Errorf("packet size (%v) exceeds capacity (%v)", len(packet), len(self.data))
	}
	copy(self.data, packet)
	header := (*Header)(unsafe.Pointer(&self.data[0]))
	switch {
	case header.Magic != Magic:
		return fmt.Errorf("unexpected packet magic '%#x'", header.Magic)
	case header.Version != Version:
		return fmt.Errorf("unexpected protocol version (%v)", header.Version)
	case header.Hash != Hash:
		return fmt.Errorf("unexpected protocol hash '%#x'", header.Hash)
	case header.Size != uint32(len(packet)) || header.Size%Alignment != 0:
		return fmt.Errorf("unexpected packet size (%v)", header.Size)
	case int(header.Count) > cap(self.records):
		return fmt.Errorf("too many records (%v)", header.Count)
	}
	offset := uint32(HeaderSize)
	for range header.Count {
		if header.Size-offset < RecordSize {
			return errors.New("truncated record header")
		} else if size := (*Record)(unsafe.Pointer(&self.data[offset])).Size; size < RecordSize ||
			size%Alignment != 0 || size > header.Size-offset {
			return fmt.Errorf("unexpected record size (%v)", size)
		} else {
			self.records = append(self.records, offset)
			offset += size
		}
	}
	if offset != header.Size {
		self.records = self.records[:0]
		return fmt.Errorf("unexpected trailing data (%v)", header.Size-offset)
	}
	self.kind = header.Kind
	return nil
}

func (self *Reader) Kind() Kind {
	return self.kind
}

func (self *Reader) Count() int {
	return len(self.records)
}

func (self *Reader) Record(index int) *Record {
	return (*Record)(unsafe.Pointer(&self.data[self.records[index]]))
}

func (self *Reader) Fixed(index, size int) (unsafe.Pointer, error) {
	offset := self.records[index]
	if record := self.Record(index); int(record.Size) < RecordSize+size {
		return nil, fmt.Errorf("record %v is too short (%v)", index, record.Size)
	}
	return unsafe.Pointer(&self.data[offset+RecordSize]), nil
}

func (self *Reader) Bytes(index int, text Text) ([]byte, error) {
	offset, size := self.records[index], uint64(self.Record(index).Size)
	if uint64(text.Offset)+uint64(text.Length) > size {
		return nil, fmt.Errorf("text (%v, %v) is out of record %v", text.Offset, text.Length, index)
	}
	start := offset + text.Offset
	return self.data[start : start+text.Length], nil
}

func (self *Reader) String(index int, text Text) (string, error) {
	if data, err := self.Bytes(index, text); err != nil {
		return "", err
	} else if len(data) == 0 {
		return "", nil
	} else if result, err := self.allocator.String(unsafe.Pointer(&data[0]), len(data)); err != nil {
		return "", fmt.Errorf("failed to copy text of record %v: %w", index, err)
	} else {
		return result, nil
	}
}
