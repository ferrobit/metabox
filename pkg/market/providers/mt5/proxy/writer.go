package proxy

import "unsafe"

type Writer struct {
	words  []uint64
	data   []byte
	limit  uint32
	size   uint32
	count  uint32
	record uint32
}

func NewWriter(capacity, records int) *Writer {
	words := make([]uint64, (max(capacity, HeaderSize)+Alignment-1)/Alignment)
	data := unsafe.Slice((*byte)(unsafe.Pointer(&words[0])), len(words)*Alignment)
	return &Writer{words: words, data: data, limit: uint32(records), size: HeaderSize}
}

func (self *Writer) Reset() {
	self.size, self.count, self.record = HeaderSize, 0, 0
}

func (self *Writer) Count() uint32 {
	return self.count
}

func (self *Writer) Empty() bool {
	return self.count == 0
}

func (self *Writer) Fits(fixed, dynamic int) bool {
	need := uint64(align(RecordSize + uint32(fixed) + uint32(dynamic)))
	return self.count < self.limit && uint64(self.size)+need <= uint64(len(self.data))
}

func (self *Writer) Begin(function Function, sequence uint32, status Int,
	fixed int) unsafe.Pointer {
	self.record = self.size
	end := self.record + RecordSize + uint32(fixed)
	clear(self.data[self.record:end])
	record := (*Record)(unsafe.Pointer(&self.data[self.record]))
	record.Function, record.Sequence, record.Status = function, sequence, status
	self.size = end
	return unsafe.Pointer(&self.data[self.record+RecordSize])
}

func (self *Writer) Text(field *Text, value string) {
	field.Offset, field.Length = self.size-self.record, uint32(len(value))
	self.size += uint32(copy(self.data[self.size:], value))
}

// NOTE: Room is the size of the text and blocks that a record of `fixed` bytes may still take.
func (self *Writer) Room(fixed int) int {
	if self.count >= self.limit {
		return 0
	}
	return max(len(self.data)-int(self.size)-RecordSize-fixed, 0)
}

// NOTE: Ticks takes a block of `count` ticks at the end of the record for the caller to fill.
func (self *Writer) Ticks(field *Text, count int) []Tick {
	field.Offset, field.Length = self.size-self.record, uint32(count*TickSize)
	if count == 0 {
		return nil
	}
	start := self.size
	self.size += field.Length
	clear(self.data[start:self.size])
	return unsafe.Slice((*Tick)(unsafe.Pointer(&self.data[start])), count)
}

func (self *Writer) End() {
	end := align(self.size)
	clear(self.data[self.size:end])
	(*Record)(unsafe.Pointer(&self.data[self.record])).Size = end - self.record
	self.size, self.count = end, self.count+1
}

func (self *Writer) Finish(kind Kind) []byte {
	*(*Header)(unsafe.Pointer(&self.data[0])) = Header{Hash: Hash, Magic: Magic, Size: self.size,
		Count: self.count, Version: Version, Kind: kind}
	return self.data[:self.size]
}
