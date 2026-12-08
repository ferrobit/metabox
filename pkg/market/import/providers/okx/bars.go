package okx

import (
	"errors"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/import/decode"
	"orion.io/tools/metabox/pkg/market/quote"
)

type CandlesImporter struct{}

type candlesDecoder struct {
	decode.Decoder
}

var (
	_ imports.RateImporter = CandlesImporter{}
	_ imports.RateDecoder  = &candlesDecoder{}
)

func (self CandlesImporter) Info() imports.Info {
	return imports.Info{Format: quote.FormatOKXCandles, Version: quote.VersionV1,
		ProviderID: "okx",
		Title:      "OKX historical market data: candles", Provider: "OKX",
		Website: "https://www.okx.com", Markets: "crypto spot, perpetual swaps and futures",
		Kinds: []quote.Kind{quote.KindTrades}, Delimiter: ",", Header: true,
		TimeFormat: "Unix epoch ms", TimeZone: "UTC",
		Data: quote.DataCandles,
		Description: "Free daily and monthly ZIP archives of one-minute candles: open, high, " +
			"low, close, volume in the base and the quote currency, open time and a flag of a " +
			"closed candle.",
		Sample: "11_okx_BTC-USDT-candlesticks-2025-12-01.csv",
		Documents: []string{
			"https://www.okx.com/docs-v5/en/",
		}}
}

func (self CandlesImporter) NewRateDecoder(source imports.Source) imports.RateDecoder {
	return &candlesDecoder{Decoder: decode.MakeDecoder(decode.ZoneUTC)}
}

func (self *candlesDecoder) Decode(line string, target *quote.MqlRate) (bool, error) {
	fields := self.Split(line, ',')
	if self.First() {
		if !decode.MatchHeader(fields, "instrumentname", "open", "high", "low", "close", "vol",
			"volccy", "volquote", "opentime") {
			return false, errors.New("header does not exist")
		}
		return false, nil
	} else if err := self.Expect(fields, 9, 10); err != nil {
		return false, err
	}
	micro, err := decode.ParseEpoch(fields[8])
	if err != nil {
		return false, err
	} else if err = decode.SetRate(target, micro, fields, 1, 2, 3, 4); err != nil {
		return false, err
	} else if target.Vol, err = decode.ParseVolume(fields[5]); err != nil {
		return false, err
	}
	self.SetSymbol(fields[0])
	return true, nil
}
