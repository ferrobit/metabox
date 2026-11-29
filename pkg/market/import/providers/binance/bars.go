package binance

import (
	"fmt"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/import/decode"
	"orion.io/tools/metabox/pkg/market/quote"
)

type KlinesImporter struct{}

type klinesDecoder struct {
	decode.Decoder
}

var (
	_ imports.RateImporter = KlinesImporter{}
	_ imports.RateDecoder  = &klinesDecoder{}
)

func (self KlinesImporter) Info() imports.Info {
	return imports.Info{Format: quote.FormatBinanceKlines, Version: quote.VersionV1,
		ProviderID: "binance",
		Title:      "Binance public data: klines", Provider: "Binance",
		Website: "https://data.binance.vision", Markets: "crypto spot, USD-M and COIN-M futures",
		Kinds: []quote.Kind{quote.KindTrades}, Delimiter: ",", Header: false,
		TimeFormat: "Unix epoch ms (spot from 2025-01-01: µs)", TimeZone: "UTC",
		Data: quote.DataCandles,
		Description: "Free daily and monthly ZIP archives of candles: open time, open, high, " +
			"low, close, volume, close time, quote volume, trade count and taker volumes.",
		Sample: "06_binance_BTCUSDT-1m-2025-01-01.csv",
		Documents: []string{
			"https://github.com/binance/binance-public-data",
		}}
}

func (self KlinesImporter) NewRateDecoder(source imports.Source) imports.RateDecoder {
	result := &klinesDecoder{Decoder: decode.MakeDecoder(decode.ZoneUTC)}
	result.Ticker = decode.FileSymbol(source.Name, `(?i)^([a-z0-9]+)-[0-9]+[smhdwM]o?-`)
	return result
}

func (self *klinesDecoder) Decode(line string, target *quote.MqlRate) (bool, error) {
	fields := self.Split(line, ',')
	if err := self.Expect(fields, 12); err != nil {
		return false, err
	} else if self.First() && decode.SameName(fields[0], "opentime") {
		return false, nil
	}
	micro, err := decode.ParseEpoch(fields[0])
	if err != nil {
		return false, err
	} else if err = decode.SetRate(target, micro, fields, 1, 2, 3, 4); err != nil {
		return false, err
	} else if target.Vol, err = decode.ParseVolume(fields[5]); err != nil {
		return false, err
	} else if count, ok := decode.ParseNumber(fields[8]); !ok {
		return false, fmt.Errorf("cannot parse %q as trade count", fields[8])
	} else {
		target.TickVol = quote.Long(count)
	}
	return true, nil
}
