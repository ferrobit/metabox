package kibot

import (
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
	return imports.Info{Format: quote.FormatKibotBars, Version: quote.VersionV1,
		ProviderID: "kibot",
		Title:      "Kibot intraday and daily bars", Provider: "Kibot",
		Website: "http://www.kibot.com", Markets: "US stocks, ETFs, futures, FX",
		Kinds: []quote.Kind{quote.KindTrades}, Delimiter: ",", Header: false,
		TimeFormat: "MM/dd/yyyy[, HH:mm]", TimeZone: "US Eastern", Data: quote.DataCandles,
		Description: "Historical bars: date, time, open, high, low, close, volume; daily " +
			"files have no time column.",
		Sample:    "07_kibot_IBM_1min.txt",
		Documents: []string{"http://www.kibot.com/support.aspx"}}
}

func (self BarsImporter) NewRateDecoder(source imports.Source) imports.RateDecoder {
	result := &barsDecoder{Decoder: decode.MakeDecoder(decode.ZoneNewYork)}
	result.Ticker = decode.FileSymbol(source.Name, `(?i)^([a-z0-9.]+)(_|\.)`)
	return result
}

func (self *barsDecoder) Decode(line string, target *quote.MqlRate) (bool, error) {
	fields := self.Split(line, ',')
	if err := self.Expect(fields, 6, 7); err != nil {
		return false, err
	}
	var micro int64
	var err error
	offset := len(fields) - 6
	if offset == 0 {
		micro, err = self.ParseTime(fields[0], "MM/dd/yyyy")
	} else {
		micro, err = self.ParseDateTime(fields[0], fields[1], "MM/dd/yyyy", "HH:mm")
	}
	if err != nil {
		return false, err
	} else if err = decode.SetRate(target, micro, fields, offset+1, offset+2, offset+3,
		offset+4); err != nil {
		return false, err
	} else if target.Vol, err = decode.ParseVolume(fields[offset+5]); err != nil {
		return false, err
	}
	return true, nil
}
