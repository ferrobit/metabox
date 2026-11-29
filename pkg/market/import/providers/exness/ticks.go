package exness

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
	return imports.Info{Format: quote.FormatExness, Version: quote.VersionV1,
		ProviderID: "exness",
		Title:      "Exness tick history", Provider: "Exness",
		Website: "https://www.exness.com/tick-history/", Markets: "FX, metals, indices, energies",
		Kinds: []quote.Kind{quote.KindQuotes}, Delimiter: ",", Header: true,
		TimeFormat: "yyyy-MM-dd HH:mm:ss.SSSZ", TimeZone: "UTC",
		Description: "Free bid and ask ticks of the broker since August 2015: one ZIP file " +
			"per symbol and month, no registration.",
		Sample: "19_exness_Exness_EURUSD_2024_01.csv",
		Documents: []string{
			"https://www.exness.com/tick-history/",
		}}
}

func (self Importer) NewDecoder(source imports.Source) imports.Decoder {
	return &decoder{Decoder: decode.MakeDecoder(decode.ZoneUTC)}
}

func (self *decoder) Decode(line string, target *quote.Tick) (bool, error) {
	fields := self.Split(line, ',')
	if self.First() {
		if !decode.MatchHeader(fields, "exness", "symbol", "timestamp", "bid", "ask") {
			return false, errors.New("header does not exist")
		}
		return false, nil
	} else if err := self.Expect(fields, 5); err != nil {
		return false, err
	}
	micro, err := self.ParseTime(fields[2], "yyyy-MM-dd HH:mm:ss.SSSZ", "yyyy-MM-dd HH:mm:ssZ")
	if err != nil {
		return false, err
	} else if target.Price.Bid, err = decode.ParsePrice(fields[3]); err != nil {
		return false, fmt.Errorf("failed to parse bid: %w", err)
	} else if target.Price.Ask, err = decode.ParsePrice(fields[4]); err != nil {
		return false, fmt.Errorf("failed to parse ask: %w", err)
	}
	self.SetSymbol(fields[1])
	target.Time = decode.MakeTime(micro)
	return true, nil
}
