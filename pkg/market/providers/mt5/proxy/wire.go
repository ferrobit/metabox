package proxy

type Kind uint16
type Function uint32

type Header struct {
	Hash    uint64
	Magic   uint32
	Size    uint32
	Count   uint32
	Version uint16
	Kind    Kind
}

type Record struct {
	Function Function
	Size     uint32
	Sequence uint32
	Status   Int
}

type Text struct {
	Offset uint32
	Length uint32
}

type Return struct {
	Real    Double
	Integer Long
}

const (
	KindEvent   Kind = 1
	KindCalls   Kind = 2
	KindResults Kind = 3
	KindDone    Kind = 4
	KindPing    Kind = 5
	KindPong    Kind = 6
)

const (
	Magic      = 0x3558424D
	Version    = 2
	Alignment  = 8
	HeaderSize = 24
	RecordSize = 16
)

const FunctionReturn Function = 1

func align(size uint32) uint32 {
	return (size + Alignment - 1) &^ (Alignment - 1)
}
