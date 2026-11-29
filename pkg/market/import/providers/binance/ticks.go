package binance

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
	return imports.Info{Format: quote.FormatBinance, Version: quote.VersionV1,
		ProviderID: "binance",
		Title:      "Binance public data: trades", Provider: "Binance",
		Website: "https://data.binance.vision", Markets: "crypto spot, USD-M and COIN-M futures",
		Kinds: []quote.Kind{quote.KindTrades}, Delimiter: ",", Header: false,
		TimeFormat: "Unix epoch ms (spot from 2025-01-01: µs)", TimeZone: "UTC",
		Description: "Free daily and monthly ZIP archives of every trade, with SHA-256 " +
			"checksums. Spot files have no header; futures files may have one.",
		Sample: "07_binance_BTCUSDT-trades-2025-01-01.csv",
		Documents: []string{
			"https://github.com/binance/binance-public-data",
			"https://www.binance.us/institutions/market-history",
		}}
}

func (self Importer) NewDecoder(source imports.Source) imports.Decoder {
	result := &decoder{Decoder: decode.MakeDecoder(decode.ZoneUTC)}
	result.Ticker = decode.FileSymbol(source.Name, `^([A-Za-z0-9]+)-trades-`)
	return result
}

func (self *decoder) Decode(line string, target *quote.Tick) (bool, error) {
	fields := self.Split(line, ',')
	if err := self.Expect(fields, 6, 7); err != nil {
		return false, err
	} else if self.First() && decode.MatchHeader(fields, "id", "price", "qty") {
		return false, nil
	} else if err = decode.ParseInteger(fields[0]); err != nil {
		return false, fmt.Errorf("failed to parse trade id: %w", err)
	}
	price, err := decode.ParsePrice(fields[1])
	if err != nil {
		return false, fmt.Errorf("failed to parse price: %w", err)
	} else if err = decode.ParseDecimal(fields[2]); err != nil {
		return false, fmt.Errorf("failed to parse quantity: %w", err)
	} else if err = decode.ParseDecimal(fields[3]); err != nil {
		return false, fmt.Errorf("failed to parse quote quantity: %w", err)
	}
	micro, err := decode.ParseEpoch(fields[4])
	if err != nil {
		return false, err
	} else if err = decode.ParseBool(fields[5]); err != nil {
		return false, fmt.Errorf("failed to parse buyer maker flag: %w", err)
	} else if len(fields) == 7 {
		if err = decode.ParseBool(fields[6]); err != nil {
			return false, fmt.Errorf("failed to parse best match flag: %w", err)
		}
	}
	decode.SetPrice(target, price)
	target.Time = decode.MakeTime(micro)
	return true, nil
}
