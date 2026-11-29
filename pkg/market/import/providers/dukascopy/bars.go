package dukascopy

import (
	"errors"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/import/decode"
	"orion.io/tools/metabox/pkg/market/quote"
)

type BarsImporter struct{}

type barsDecoder struct {
	decode.Decoder
}

var (
	_ imports.RateImporter = BarsImporter{}
	_ imports.RateDecoder  = &barsDecoder{}
)

func (self BarsImporter) Info() imports.Info {
	return imports.Info{Format: quote.FormatDukascopyBars, Version: quote.VersionV1,
		ProviderID: "dukascopy",
		Title:      "Dukascopy historical candles", Provider: "Dukascopy Bank SA",
		Website: "https://www.dukascopy.com", Markets: "FX, metals, CFDs, crypto",
		Kinds: []quote.Kind{quote.KindQuotes}, Delimiter: ",", Header: true,
		TimeFormat: "dd.MM.yyyy HH:mm:ss.SSS[ GMT+hhmm]", TimeZone: "GMT or local with offset",
		Data: quote.DataCandles,
		Description: "Candles from the Historical Data Feed page and JForex: open, high, " +
			"low, close and volume of the bid or ask side.",
		Sample: "05_dukascopy_EURUSD_Candlestick_1_Hour_BID_02.01.2024-02.01.2024.csv",
		Documents: []string{
			"https://www.dukascopy.com/swiss/english/marketwatch/historical/",
		}}
}

func (self BarsImporter) NewRateDecoder(source imports.Source) imports.RateDecoder {
	result := &barsDecoder{Decoder: decode.MakeDecoder(decode.ZoneUTC)}
	result.Ticker = decode.FileSymbol(source.Name, `(?i)^([a-z0-9.]+)_candlestick`)
	return result
}

func (self *barsDecoder) Decode(line string, target *quote.MqlRate) (bool, error) {
	fields := self.Split(line, ',')
	if self.First() {
		if !decode.MatchHeader(fields, "gmttime", "open", "high", "low", "close", "volume") &&
			!decode.MatchHeader(fields, "localtime", "open", "high", "low", "close", "volume") &&
			!decode.MatchHeader(fields, "time(utc)", "open", "high", "low", "close", "volume") {
			return false, errors.New("header does not exist")
		}
		return false, nil
	} else if err := self.Expect(fields, 6); err != nil {
		return false, err
	}
	text, offset, err := decode.ParseOffset(fields[0])
	if err != nil {
		return false, err
	}
	micro, err := self.ParseTime(text, "dd.MM.yyyy HH:mm:ss.SSS", "dd.MM.yyyy HH:mm:ss",
		"yyyy-MM-dd HH:mm:ss.SSS", "yyyy-MM-dd HH:mm:ss", "yyyy.MM.dd HH:mm:ss.SSS")
	if err != nil {
		return false, err
	} else if err = decode.SetRate(target, micro-int64(offset)*1e6, fields, 1, 2, 3, 4); err != nil {
		return false, err
	} else if target.Vol, err = decode.ParseVolume(fields[5]); err != nil {
		return false, err
	}
	return true, nil
}
