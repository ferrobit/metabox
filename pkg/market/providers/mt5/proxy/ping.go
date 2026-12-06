package proxy

import (
	"encoding/binary"
	"math"
	"time"
)

// NOTE: A ping is a packet of one empty record. The server sends it with KindPing and a sequence
// NOTE: number, the expert sends the same bytes back with KindPong and in Status of the record the
// NOTE: milliseconds it is in its current event (0: between events). Neither side checks the hash
// NOTE: or the version: a connector of another version answers too, so the server can tell it.
const (
	PingSize       = HeaderSize + RecordSize
	KindOffset     = 22
	SequenceOffset = HeaderSize + 8
	BusyOffset     = HeaderSize + 12
)

func MakePing(buffer []byte, kind Kind, sequence uint32) []byte {
	result := buffer[:PingSize]
	clear(result)
	binary.LittleEndian.PutUint64(result, Hash)
	binary.LittleEndian.PutUint32(result[8:], Magic)
	binary.LittleEndian.PutUint32(result[12:], PingSize)
	binary.LittleEndian.PutUint32(result[16:], 1)
	binary.LittleEndian.PutUint16(result[20:], Version)
	binary.LittleEndian.PutUint16(result[KindOffset:], uint16(kind))
	binary.LittleEndian.PutUint32(result[HeaderSize:], uint32(FunctionReturn))
	binary.LittleEndian.PutUint32(result[HeaderSize+4:], RecordSize)
	binary.LittleEndian.PutUint32(result[SequenceOffset:], sequence)
	return result
}

func ReadPing(packet []byte) (Kind, uint32, bool) {
	if len(packet) != PingSize || binary.LittleEndian.Uint32(packet[8:]) != Magic ||
		binary.LittleEndian.Uint32(packet[12:]) != PingSize {
		return 0, 0, false
	} else if kind := Kind(binary.LittleEndian.Uint16(packet[KindOffset:])); kind != KindPing &&
		kind != KindPong {
		return 0, 0, false
	} else {
		return kind, binary.LittleEndian.Uint32(packet[SequenceOffset:]), true
	}
}

func SetKind(packet []byte, kind Kind) {
	binary.LittleEndian.PutUint16(packet[KindOffset:], uint16(kind))
}

func SetBusy(packet []byte, busy time.Duration) {
	binary.LittleEndian.PutUint32(packet[BusyOffset:], uint32(min(max(busy.Milliseconds(), 0),
		math.MaxInt32)))
}

func ReadBusy(packet []byte) time.Duration {
	return time.Duration(max(int32(binary.LittleEndian.Uint32(packet[BusyOffset:])), 0)) *
		time.Millisecond
}
