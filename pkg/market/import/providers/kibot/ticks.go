package kibot

import (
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
	return imports.Info{Format: quote.FormatKibot, Version: quote.VersionV1,
		ProviderID: "kibot",
		Title:      "Kibot tick data", Provider: "Kibot", Website: "http://www.kibot.com",
		Markets: "US stocks, ETFs, futures, FX",
		Kinds:   []quote.Kind{quote.KindTrades, quote.KindQuotes}, Delimiter: ",",
		Header: false, TimeFormat: "MM/dd/yyyy, HH:mm:ss[.SSS]", TimeZone: "US Eastern",
		Description: "Historical intraday data vendor. Tick files (date, time, price, size) " +
			"and tick with bid/ask files (NBBO at the moment of the trade).",
		Sample:    "06_kibot_IBM_tickbidask.txt",
		Documents: []string{"http://www.kibot.com/support.aspx"}}
}

func (self Importer) NewDecoder(source imports.Source) imports.Decoder {
	result := &decoder{Decoder: decode.MakeDecoder(decode.ZoneNewYork)}
	result.Ticker = decode.FileSymbol(source.Name, `(?i)^([a-z0-9.]+)(_|\.)`)
	return result
}

func (self *decoder) Decode(line string, target *quote.Tick) (bool, error) {
	fields := self.Split(line, ',')
	if err := self.Expect(fields, 4, 6); err != nil {
		return false, err
	}
	micro, err := self.ParseDateTime(fields[0], fields[1], "MM/dd/yyyy", "HH:mm:ss.SSS",
		"HH:mm:ss")
	if err != nil {
		return false, err
	}
	price, err := decode.ParsePrice(fields[2])
	if err != nil {
		return false, fmt.Errorf("failed to parse price: %w", err)
	} else if decode.SetPrice(target, price); len(fields) == 4 {
		if err = decode.ParseInteger(fields[3]); err != nil {
			return false, fmt.Errorf("failed to parse size: %w", err)
		}
	} else if target.Price.Bid, err = decode.ParsePrice(fields[3]); err != nil {
		return false, fmt.Errorf("failed to parse bid: %w", err)
	} else if target.Price.Ask, err = decode.ParsePrice(fields[4]); err != nil {
		return false, fmt.Errorf("failed to parse ask: %w", err)
	} else if err = decode.ParseInteger(fields[5]); err != nil {
		return false, fmt.Errorf("failed to parse size: %w", err)
	}
	target.Time = decode.MakeTime(micro)
	return true, nil
}
