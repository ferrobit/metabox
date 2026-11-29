package histdata

import (
	"time"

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
	return imports.Info{Format: quote.FormatHistDataBars, Version: quote.VersionV1,
		ProviderID: "histdata",
		Title:      "HistData.com Generic ASCII M1 bars (also NinjaTrader minute bars)",
		Provider:   "HistData.com", Website: "https://www.histdata.com",
		Markets: "FX, metals, some indices", Kinds: []quote.Kind{quote.KindQuotes},
		Delimiter: ";", Header: false, TimeFormat: "yyyyMMdd HHmmss",
		TimeZone: "EST without DST (UTC-05:00)", Data: quote.DataCandles,
		Description: "Free one-minute bid bars in yearly or monthly ZIP files per pair: " +
			"open, high, low, close and volume.",
		Sample: "03_histdata_DAT_ASCII_EURUSD_M1_2024.csv",
		Documents: []string{
			"https://www.histdata.com/f-a-q/data-files-detailed-specification/",
		}}
}

func (self BarsImporter) NewRateDecoder(source imports.Source) imports.RateDecoder {
	result := &barsDecoder{Decoder: decode.MakeDecoder(decode.ZoneUTC)}
	result.Location = time.FixedZone("EST", Offset)
	result.Ticker = decode.FileSymbol(source.Name, `(?i)DAT_ASCII_([a-z0-9]+)_M1`)
	return result
}

func (self *barsDecoder) Decode(line string, target *quote.MqlRate) (bool, error) {
	fields := self.Split(line, ';')
	if err := self.Expect(fields, 6); err != nil {
		return false, err
	}
	micro, err := self.ParseTime(fields[0], "yyyyMMdd HHmmss", "yyyyMMdd")
	if err != nil {
		return false, err
	} else if err = decode.SetRate(target, micro, fields, 1, 2, 3, 4); err != nil {
		return false, err
	} else if target.Vol, err = decode.ParseVolume(fields[5]); err != nil {
		return false, err
	}
	return true, nil
}
