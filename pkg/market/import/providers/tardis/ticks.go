package tardis

import (
	"errors"
	"fmt"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/import/decode"
	"orion.io/tools/metabox/pkg/market/quote"
)

type TradesImporter struct{}

type QuotesImporter struct{}

type decoder struct {
	decode.Decoder
	quotes bool
}

var (
	_ imports.TickImporter = TradesImporter{}
	_ imports.TickImporter = QuotesImporter{}
	_ imports.Decoder      = &decoder{}
)

func (self TradesImporter) Info() imports.Info {
	return imports.Info{Format: quote.FormatTardisTrades, Version: quote.VersionV1,
		ProviderID: "tardis",
		Title:      "Tardis.dev downloadable CSV: trades", Provider: "Tardis.dev",
		Website: "https://tardis.dev", Markets: "crypto, 40+ exchanges",
		Kinds: []quote.Kind{quote.KindTrades}, Delimiter: ",", Header: true,
		TimeFormat: "Unix epoch µs", TimeZone: "UTC",
		Description: "Normalized trades recorded from exchange WebSocket feeds; the first " +
			"day of each month is free.",
		Sample: "10_tardis_trades.csv",
		Documents: []string{
			"https://docs.tardis.dev/downloadable-csv-files/data-types",
			"https://docs.tardis.dev/downloadable-csv-files/overview",
		}}
}

func (self TradesImporter) NewDecoder(source imports.Source) imports.Decoder {
	return &decoder{Decoder: decode.MakeDecoder(decode.ZoneUTC)}
}

func (self QuotesImporter) Info() imports.Info {
	return imports.Info{Format: quote.FormatTardisQuotes, Version: quote.VersionV1,
		ProviderID: "tardis",
		Title:      "Tardis.dev downloadable CSV: quotes", Provider: "Tardis.dev",
		Website: "https://tardis.dev", Markets: "crypto, 40+ exchanges",
		Kinds: []quote.Kind{quote.KindQuotes}, Delimiter: ",", Header: true,
		TimeFormat: "Unix epoch µs", TimeZone: "UTC",
		Description: "Normalized top of book (best bid and ask); rows with an empty side " +
			"are skipped.",
		Sample:    "11_tardis_quotes.csv",
		Documents: []string{"https://docs.tardis.dev/downloadable-csv-files/data-types"}}
}

func (self QuotesImporter) NewDecoder(source imports.Source) imports.Decoder {
	return &decoder{Decoder: decode.MakeDecoder(decode.ZoneUTC), quotes: true}
}

func (self *decoder) Decode(line string, target *quote.Tick) (bool, error) {
	fields := self.Split(line, ',')
	if self.First() {
		return false, self.header(fields)
	} else if err := self.Expect(fields, 8); err != nil {
		return false, err
	}
	stamp := fields[2]
	if stamp == "" {
		stamp = fields[3]
	}
	micro, err := decode.ParseEpoch(stamp)
	if err != nil {
		return false, err
	}
	self.SetSymbol(fields[1])
	target.Time = decode.MakeTime(micro)
	if !self.quotes {
		if fields[5] != "buy" && fields[5] != "sell" && fields[5] != "unknown" {
			return false, fmt.Errorf("invalid side %q", fields[5])
		} else if price, err := decode.ParsePrice(fields[6]); err != nil {
			return false, fmt.Errorf("failed to parse price: %w", err)
		} else {
			decode.SetPrice(target, price)
			return true, nil
		}
	} else if fields[5] == "" || fields[6] == "" {
		return false, nil
	} else if target.Price.Ask, err = decode.ParsePrice(fields[5]); err != nil {
		return false, fmt.Errorf("failed to parse ask: %w", err)
	} else if target.Price.Bid, err = decode.ParsePrice(fields[6]); err != nil {
		return false, fmt.Errorf("failed to parse bid: %w", err)
	}
	return true, nil
}

func (self *decoder) header(fields []string) error {
	if self.quotes && decode.MatchHeader(fields, "exchange", "symbol", "timestamp", "localtimestamp",
		"askamount", "askprice", "bidprice", "bidamount") {
		return nil
	} else if !self.quotes && decode.MatchHeader(fields, "exchange", "symbol", "timestamp",
		"localtimestamp", "id", "side", "price", "amount") {
		return nil
	}
	return errors.New("header does not exist")
}
