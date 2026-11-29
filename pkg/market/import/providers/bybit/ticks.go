package bybit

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
	return imports.Info{Format: quote.FormatBybit, Version: quote.VersionV1,
		ProviderID: "bybit",
		Title:      "Bybit public trading history", Provider: "Bybit",
		Website: "https://public.bybit.com", Markets: "crypto derivatives",
		Kinds: []quote.Kind{quote.KindTrades}, Delimiter: ",", Header: true,
		TimeFormat: "Unix epoch seconds with µs fraction", TimeZone: "UTC",
		Description: "Free daily gzipped CSV files of derivatives trades; the layout is " +
			"inherited from BitMEX public dumps.",
		Sample: "08_bybit_BTCUSD2021-01-01.csv",
		Documents: []string{
			"https://public.bybit.com/trading/",
			"https://bybit-exchange.github.io/docs/v5/enum",
		}}
}

func (self Importer) NewDecoder(source imports.Source) imports.Decoder {
	return &decoder{Decoder: decode.MakeDecoder(decode.ZoneUTC)}
}

func (self *decoder) Decode(line string, target *quote.Tick) (bool, error) {
	fields := self.Split(line, ',')
	if self.First() {
		if !decode.MatchHeader(fields, "timestamp", "symbol", "side", "size", "price",
			"tickdirection") {
			return false, errors.New("header does not exist")
		}
		return false, nil
	} else if len(fields) < 6 {
		return false, fmt.Errorf("invalid number of fields (%v)", len(fields))
	}
	micro, err := decode.ParseEpoch(fields[0])
	if err != nil {
		return false, err
	} else if fields[2] != "Buy" && fields[2] != "Sell" {
		return false, fmt.Errorf("invalid side %q", fields[2])
	} else if err = decode.ParseDecimal(fields[3]); err != nil {
		return false, fmt.Errorf("failed to parse size: %w", err)
	}
	price, err := decode.ParsePrice(fields[4])
	if err != nil {
		return false, fmt.Errorf("failed to parse price: %w", err)
	}
	self.SetSymbol(fields[1])
	decode.SetPrice(target, price)
	target.Time = decode.MakeTime(micro)
	return true, nil
}
