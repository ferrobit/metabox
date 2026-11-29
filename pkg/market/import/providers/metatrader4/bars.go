package metatrader4

import (
	"time"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/import/decode"
	"orion.io/tools/metabox/pkg/market/import/providers/histdata"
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
	return imports.Info{Format: quote.FormatMetaTrader4Bars, Version: quote.VersionV1,
		ProviderID: "metatrader4",
		Title:      "MetaTrader 4 history CSV (also HistData MetaTrader M1)",
		Provider:   "MetaQuotes Ltd., HistData.com", Website: "https://www.histdata.com",
		Markets: "FX, metals, CFDs", Kinds: []quote.Kind{quote.KindQuotes}, Delimiter: ",",
		Header: false, TimeFormat: "yyyy.MM.dd, HH:mm",
		TimeZone: "server time; HistData files: EST without DST (UTC-05:00)",
		Data:     quote.DataCandles,
		Description: "Bars from the MetaTrader 4 History Center export and HistData.com " +
			"MetaTrader files: date, time, open, high, low, close, volume.",
		Sample: "02_metatrader4_DAT_MT_EURUSD_M1_2024.csv",
		Documents: []string{
			"https://www.histdata.com/f-a-q/data-files-detailed-specification/",
		}}
}

func (self BarsImporter) NewRateDecoder(source imports.Source) imports.RateDecoder {
	result := &barsDecoder{Decoder: decode.MakeDecoder(decode.ZoneUTC)}
	if result.Ticker = decode.FileSymbol(source.Name, `(?i)DAT_MT_([a-z0-9]+)_M1_`); result.Ticker !=
		"" {
		result.Location = time.FixedZone("EST", histdata.Offset)
	}
	return result
}

func (self *barsDecoder) Decode(line string, target *quote.MqlRate) (bool, error) {
	fields := self.Split(line, ',')
	if err := self.Expect(fields, 7); err != nil {
		return false, err
	}
	micro, err := self.ParseDateTime(fields[0], fields[1], "yyyy.MM.dd", "HH:mm", "HH:mm:ss")
	if err != nil {
		return false, err
	} else if err = decode.SetRate(target, micro, fields, 2, 3, 4, 5); err != nil {
		return false, err
	} else if target.TickVol, err = decode.ParseVolume(fields[6]); err != nil {
		return false, err
	}
	return true, nil
}
