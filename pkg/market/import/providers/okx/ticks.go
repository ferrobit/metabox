package okx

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
	return imports.Info{Format: quote.FormatOKX, Version: quote.VersionV1,
		ProviderID: "okx",
		Title:      "OKX historical market data: trades", Provider: "OKX",
		Website: "https://www.okx.com", Markets: "crypto spot, perpetual swaps and futures",
		Kinds: []quote.Kind{quote.KindTrades}, Delimiter: ",", Header: true,
		TimeFormat: "Unix epoch ms", TimeZone: "UTC",
		Description: "Free daily and monthly ZIP archives of every trade; days and months " +
			"begin at midnight of UTC+8. The size of a swap or futures trade is in contracts.",
		Sample: "21_okx_BTC-USDT-trades-2025-12-03.csv",
		Documents: []string{
			"https://www.okx.com/docs-v5/en/",
		}}
}

func (self Importer) NewDecoder(source imports.Source) imports.Decoder {
	return &decoder{Decoder: decode.MakeDecoder(decode.ZoneUTC)}
}

func (self *decoder) Decode(line string, target *quote.Tick) (bool, error) {
	fields := self.Split(line, ',')
	if self.First() {
		if !decode.MatchHeader(fields, "instrumentname", "tradeid", "side", "price", "size",
			"createdtime") {
			return false, errors.New("header does not exist")
		}
		return false, nil
	} else if err := self.Expect(fields, 6, 7); err != nil {
		return false, err
	} else if err = decode.ParseInteger(fields[1]); err != nil {
		return false, fmt.Errorf("failed to parse trade id: %w", err)
	} else if fields[2] != "buy" && fields[2] != "sell" {
		return false, fmt.Errorf("invalid side %q", fields[2])
	}
	price, err := decode.ParsePrice(fields[3])
	if err != nil {
		return false, fmt.Errorf("failed to parse price: %w", err)
	} else if err = decode.ParseDecimal(fields[4]); err != nil {
		return false, fmt.Errorf("failed to parse size: %w", err)
	}
	micro, err := decode.ParseEpoch(fields[5])
	if err != nil {
		return false, err
	}
	self.SetSymbol(fields[0])
	decode.SetPrice(target, price)
	target.Time = decode.MakeTime(micro)
	return true, nil
}
