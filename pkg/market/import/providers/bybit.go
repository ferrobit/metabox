package providers

import (
	"errors"
	"fmt"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/quote"
)

type bybitImporter struct{}

type bybitDecoder struct {
	decoder
}

var (
	_ imports.TickImporter = bybitImporter{}
	_ imports.Decoder      = &bybitDecoder{}
)

func (self bybitImporter) Info() imports.Info {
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

func (self bybitImporter) NewDecoder(source imports.Source) imports.Decoder {
	return &bybitDecoder{decoder: makeDecoder(ZoneUTC)}
}

func (self *bybitDecoder) Decode(line string, target *quote.Tick) (bool, error) {
	fields := self.split(line, ',')
	if self.first() {
		if !matchHeader(fields, "timestamp", "symbol", "side", "size", "price",
			"tickdirection") {
			return false, errors.New("header does not exist")
		}
		return false, nil
	} else if len(fields) < 6 {
		return false, fmt.Errorf("invalid number of fields (%v)", len(fields))
	}
	micro, err := parseEpoch(fields[0])
	if err != nil {
		return false, err
	} else if fields[2] != "Buy" && fields[2] != "Sell" {
		return false, fmt.Errorf("invalid side %q", fields[2])
	} else if err = parseDecimal(fields[3]); err != nil {
		return false, fmt.Errorf("failed to parse size: %w", err)
	}
	price, err := parsePrice(fields[4])
	if err != nil {
		return false, fmt.Errorf("failed to parse price: %w", err)
	}
	self.setSymbol(fields[1])
	setPrice(target, price)
	target.Time = makeTime(micro)
	return true, nil
}
