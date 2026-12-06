package imports

import (
	"io"

	"orion.io/tools/metabox/pkg/market/quote"
)

type Importer interface {
	Info() Info
}

type TickImporter interface {
	Importer
	NewDecoder(source Source) Decoder
}

type RateImporter interface {
	Importer
	NewRateDecoder(source Source) RateDecoder
}

type BinaryImporter interface {
	Importer
	Probe(name string, head []byte) (Match, bool)
	NewReader(source Source, reader io.Reader) (BinaryReader, error)
}

type Decoder interface {
	Decode(line string, target *quote.Tick) (bool, error)
	Symbol() string
	Validate() error
}

type RateDecoder interface {
	Decode(line string, target *quote.MqlRate) (bool, error)
	Symbol() string
	Validate() error
}

type BinaryReader interface {
	Symbol() string
	Read(target []quote.Tick) (int, error)
	ReadRates(target []quote.MqlRate) (int, error)
}
