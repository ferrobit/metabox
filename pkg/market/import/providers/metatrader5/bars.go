package metatrader5

import (
	"errors"
	"fmt"
	"strings"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/import/decode"
	"orion.io/tools/metabox/pkg/market/quote"
)

type BarsImporter struct{}

type barsDecoder struct {
	decode.HeaderDecoder
}

var (
	_ imports.RateImporter = BarsImporter{}
	_ imports.RateDecoder  = &barsDecoder{}
)

func (self BarsImporter) Info() imports.Info {
	return imports.Info{Format: quote.FormatMetaTrader5Bars, Version: quote.VersionV1,
		ProviderID: "metatrader5",
		Title:      "MetaTrader 5 bar export", Provider: "MetaQuotes Ltd.",
		Website: "https://www.metatrader5.com", Markets: "any broker symbol: FX, CFDs, exchanges",
		Kinds: []quote.Kind{quote.KindQuotes}, Delimiter: "TAB", Header: true,
		TimeFormat: "yyyy.MM.dd + HH:mm[:ss]", TimeZone: "broker server time",
		Data: quote.DataCandles,
		Description: "Bars exported from the MetaTrader 5 terminal (View, Symbols, Bars, " +
			"Export Bars): open, high, low, close, tick volume, volume and spread.",
		Sample: "01_metatrader5_EURUSD_M1_202401020000_202401020004.csv",
		Documents: []string{
			"https://www.metatrader5.com/en/terminal/help/trading/market_watch",
			"https://www.mql5.com/en/docs/constants/structures/mqlrates",
		}}
}

func (self BarsImporter) NewRateDecoder(source imports.Source) imports.RateDecoder {
	result := &barsDecoder{HeaderDecoder: decode.HeaderDecoder{
		Decoder: decode.MakeDecoder(decode.ZoneUTC), Separator: '\t'}}
	result.Ticker = decode.FileSymbol(source.Name, `(?i)^([a-z0-9.]+)_(?:m|h|d|w|mn)[0-9]+_`)
	return result
}

func (self *barsDecoder) Decode(line string, target *quote.MqlRate) (bool, error) {
	if self.First() {
		return false, self.header(line)
	}
	fields := self.Split(line, self.Separator)
	if len(fields) != self.Count {
		return false, fmt.Errorf("invalid number of fields (%v)", len(fields))
	}
	date, clockTime := fields[self.Columns[decode.ColumnDate]], "00:00:00"
	if column := self.Columns[decode.ColumnTime]; column >= 0 {
		clockTime = fields[column]
	} else if head, tail, found := strings.Cut(date, " "); found {
		date, clockTime = head, tail
	}
	micro, err := self.ParseDateTime(date, clockTime, "yyyy.MM.dd", "HH:mm:ss", "HH:mm")
	if err != nil {
		return false, err
	} else if err = self.SetRate(target, micro, fields); err != nil {
		return false, err
	} else if err = self.Volumes(fields, target); err != nil {
		return false, err
	}
	return true, nil
}

func (self *barsDecoder) header(line string) error {
	if !strings.HasPrefix(line, "<") {
		return errors.New("header does not exist")
	} else if !strings.Contains(line, "\t") {
		self.Separator = ','
	}
	fields := self.Split(line, self.Separator)
	if decode.FindColumn(fields, "bid") >= 0 || decode.FindColumn(fields, "ticker") >= 0 ||
		decode.FindColumn(fields, "per") >= 0 {
		return errors.New("header is not a bar header")
	} else if column := decode.FindColumn(fields, "datetime"); column >= 0 {
		if err := self.MapColumns(fields); err != nil {
			return fmt.Errorf("failed to parse header: %w", err)
		}
		self.Columns[decode.ColumnDate], self.Columns[decode.ColumnTime] = column, -1
		return nil
	}
	return self.MapDated(fields)
}
