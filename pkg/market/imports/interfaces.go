package imports

import "orion.io/tools/metabox/pkg/market/quote"

type Importer interface {
	Info() Info
	NewDecoder(source Source) Decoder
}

type Decoder interface {
	Decode(line string, target *quote.Tick) (bool, error)
	Symbol() string
	Validate() error
}
