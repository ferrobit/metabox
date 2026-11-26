package imports

import "orion.io/tools/metabox/pkg/market/quote"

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
