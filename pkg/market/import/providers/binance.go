package providers

import (
	"fmt"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/quote"
)

type binanceImporter struct{}

type binanceDecoder struct {
	decoder
}

var (
	_ imports.TickImporter = binanceImporter{}
	_ imports.Decoder      = &binanceDecoder{}
)

func (self binanceImporter) Info() imports.Info {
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

func (self binanceImporter) NewDecoder(source imports.Source) imports.Decoder {
	result := &binanceDecoder{decoder: makeDecoder(ZoneUTC)}
	result.symbol = fileSymbol(source.Name, `^([A-Za-z0-9]+)-trades-`)
	return result
}

func (self *binanceDecoder) Decode(line string, target *quote.Tick) (bool, error) {
	fields := self.split(line, ',')
	if err := self.expect(fields, 6, 7); err != nil {
		return false, err
	} else if self.first() && matchHeader(fields, "id", "price", "qty") {
		return false, nil
	} else if err = parseInteger(fields[0]); err != nil {
		return false, fmt.Errorf("failed to parse trade id: %w", err)
	}
	price, err := parsePrice(fields[1])
	if err != nil {
		return false, fmt.Errorf("failed to parse price: %w", err)
	} else if err = parseDecimal(fields[2]); err != nil {
		return false, fmt.Errorf("failed to parse quantity: %w", err)
	} else if err = parseDecimal(fields[3]); err != nil {
		return false, fmt.Errorf("failed to parse quote quantity: %w", err)
	}
	micro, err := parseEpoch(fields[4])
	if err != nil {
		return false, err
	} else if err = parseBool(fields[5]); err != nil {
		return false, fmt.Errorf("failed to parse buyer maker flag: %w", err)
	} else if len(fields) == 7 {
		if err = parseBool(fields[6]); err != nil {
			return false, fmt.Errorf("failed to parse best match flag: %w", err)
		}
	}
	setPrice(target, price)
	target.Time = makeTime(micro)
	return true, nil
}
