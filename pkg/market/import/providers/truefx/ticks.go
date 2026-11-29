package truefx

import (
	"fmt"
	"strings"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/import/decode"
	"orion.io/tools/metabox/pkg/market/quote"
)

type Importer struct{}

type decoder struct {
	decode.Decoder
}

var (
	_ imports.TickImporter = Importer{}
	_ imports.Decoder      = &decoder{}
)

func (self Importer) Info() imports.Info {
	return imports.Info{Format: quote.FormatTrueFX, Version: quote.VersionV1,
		ProviderID: "truefx",
		Title:      "TrueFX historical tick data", Provider: "TrueFX (Integral)",
		Website: "https://www.truefx.com", Markets: "FX, about 15 major pairs since 2009",
		Kinds: []quote.Kind{quote.KindQuotes}, Delimiter: ",", Header: false,
		TimeFormat: "yyyyMMdd HH:mm:ss.SSS", TimeZone: "UTC (GMT)",
		Description: "Free top-of-book quotes from the Integral FX network, monthly ZIP " +
			"files per pair. Free registration is required.",
		Sample: "03_truefx_EURUSD-2024-10.csv",
		Documents: []string{
			"https://questdb.com/blog/exploring-high-resolution-fx-data/",
			"https://forexsb.com/wiki/fsb/manual/truefx_data",
		}}
}

func (self Importer) NewDecoder(source imports.Source) imports.Decoder {
	return &decoder{Decoder: decode.MakeDecoder(decode.ZoneUTC)}
}

func (self *decoder) Decode(line string, target *quote.Tick) (bool, error) {
	fields := self.Split(line, ',')
	if err := self.Expect(fields, 4); err != nil {
		return false, err
	} else if !strings.Contains(fields[0], "/") {
		return false, fmt.Errorf("invalid pair %q", fields[0])
	}
	micro, err := self.ParseTime(fields[1], "yyyyMMdd HH:mm:ss.SSS")
	if err != nil {
		return false, err
	} else if target.Price.Bid, err = decode.ParsePrice(fields[2]); err != nil {
		return false, fmt.Errorf("failed to parse bid: %w", err)
	} else if target.Price.Ask, err = decode.ParsePrice(fields[3]); err != nil {
		return false, fmt.Errorf("failed to parse ask: %w", err)
	}
	self.SetSymbol(fields[0])
	target.Time = decode.MakeTime(micro)
	return true, nil
}
