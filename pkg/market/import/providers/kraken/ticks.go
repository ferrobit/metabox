package kraken

import (
	"errors"
	"fmt"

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
	return imports.Info{Format: quote.FormatKraken, Version: quote.VersionV1,
		ProviderID: "kraken",
		Title:      "Kraken Time and Sales", Provider: "Kraken (Payward, Inc.)",
		Website: "https://www.kraken.com", Markets: "crypto spot",
		Kinds: []quote.Kind{quote.KindTrades}, Delimiter: ",", Header: true,
		TimeFormat: "Unix epoch seconds with fraction", TimeZone: "UTC",
		Description: "Full trade history of every spot pair in quarterly ZIP archives, " +
			"one file per pair.",
		Sample: "09_kraken_XBTUSD.csv",
		Documents: []string{
			"https://support.kraken.com/hc/en-us/articles/" +
				"360047543791-Downloadable-historical-market-data-time-and-sales-",
		}}
}

func (self Importer) NewDecoder(source imports.Source) imports.Decoder {
	result := &decoder{Decoder: decode.MakeDecoder(decode.ZoneUTC)}
	result.Ticker = decode.FileSymbol(source.Name, `^([A-Za-z0-9]+)\.csv$`)
	return result
}

func (self *decoder) Decode(line string, target *quote.Tick) (bool, error) {
	fields := self.Split(line, ',')
	if self.First() {
		if !decode.MatchHeader(fields, "timestamp", "price", "volume", "type", "ordertype") {
			return false, errors.New("header does not exist")
		}
		return false, nil
	} else if err := self.Expect(fields, 7); err != nil {
		return false, err
	}
	micro, err := decode.ParseEpoch(fields[0])
	if err != nil {
		return false, err
	}
	price, err := decode.ParsePrice(fields[1])
	if err != nil {
		return false, fmt.Errorf("failed to parse price: %w", err)
	} else if err = decode.ParseDecimal(fields[2]); err != nil {
		return false, fmt.Errorf("failed to parse volume: %w", err)
	} else if fields[3] != "b" && fields[3] != "s" {
		return false, fmt.Errorf("invalid side %q", fields[3])
	}
	decode.SetPrice(target, price)
	target.Time = decode.MakeTime(micro)
	return true, nil
}
