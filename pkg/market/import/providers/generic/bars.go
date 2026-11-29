package generic

import (
	"errors"
	"fmt"
	"strings"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/import/decode"
	"orion.io/tools/metabox/pkg/market/quote"
)

type Importer struct{}

type decoder struct {
	decode.HeaderDecoder
}

var (
	_ imports.RateImporter = Importer{}
	_ imports.RateDecoder  = &decoder{}
)

var layouts = []string{"yyyy-MM-dd HH:mm:ss.SSS", "yyyy-MM-ddTHH:mm:ss.SSS",
	"yyyy-MM-dd HH:mm:ss", "yyyy-MM-ddTHH:mm:ss", "yyyy-MM-dd HH:mm", "yyyy-MM-ddTHH:mm",
	"yyyy-MM-dd", "yyyy.MM.dd HH:mm:ss", "yyyy.MM.dd HH:mm", "yyyy.MM.dd", "yyyyMMdd HHmmss",
	"yyyyMMdd", "dd.MM.yyyy HH:mm:ss", "dd.MM.yyyy HH:mm", "dd.MM.yyyy", "MM/dd/yyyy HH:mm:ss",
	"MM/dd/yyyy HH:mm", "MM/dd/yyyy"}

var timeLayouts = []string{"HH:mm:ss.SSS", "HH:mm:ss", "HH:mm", "HHmmss", "HHmm"}

func (self Importer) Info() imports.Info {
	return imports.Info{Format: quote.FormatOHLC, Version: quote.VersionV1,
		ProviderID: "generic",
		Title:      "OHLC CSV with header (Yahoo Finance, Stooq and others)", Provider: "generic",
		Website: "https://stooq.com", Markets: "any", Kinds: []quote.Kind{quote.KindTrades},
		Delimiter: ", or ;", Header: true, TimeFormat: "ISO 8601, yyyy-MM-dd, epoch and others",
		TimeZone: "UTC", Data: quote.DataCandles,
		Description: "Any comma or semicolon separated file whose header names the date " +
			"(or date and time), open, high, low and close columns; volume is optional.",
		Sample:    "08_ohlc_spy.us_d.csv",
		Documents: []string{"https://stooq.com/db/h/"}}
}

func (self Importer) NewRateDecoder(source imports.Source) imports.RateDecoder {
	return &decoder{HeaderDecoder: decode.HeaderDecoder{Decoder: decode.MakeDecoder(decode.ZoneUTC)}}
}

func (self *decoder) Decode(line string, target *quote.MqlRate) (bool, error) {
	if self.First() {
		return false, self.header(line)
	}
	fields := self.Split(line, self.Separator)
	if len(fields) != self.Count {
		return false, fmt.Errorf("invalid number of fields (%v)", len(fields))
	}
	micro, err := self.moment(fields)
	if err != nil {
		return false, err
	} else if err = self.SetRate(target, micro, fields); err != nil {
		return false, err
	} else if err = self.Volumes(fields, target); err != nil {
		return false, err
	} else if column := self.Optional[decode.OptionalTicker]; column >= 0 {
		self.SetSymbol(fields[column])
	}
	return true, nil
}

func (self *decoder) header(line string) error {
	if strings.ContainsAny(line, "<>") {
		return errors.New("header has angle brackets")
	} else if strings.Contains(line, ",") {
		self.Separator = ','
	} else if strings.Contains(line, ";") {
		self.Separator = ';'
	} else {
		return errors.New("header does not exist")
	}
	fields := self.Split(line, self.Separator)
	if err := self.MapColumns(fields); err != nil {
		return fmt.Errorf("failed to parse header: %w", err)
	} else if self.Columns[decode.ColumnDate] >= 0 {
		return nil
	}
	for _, name := range []string{"datetime", "timestamp", "time"} {
		if column := decode.FindColumn(fields, name); column >= 0 {
			self.Columns[decode.ColumnDate], self.Columns[decode.ColumnTime] = column, -1
			return nil
		}
	}
	return errors.New("column 'date' does not exist")
}

func (self *decoder) moment(fields []string) (int64, error) {
	text := fields[self.Columns[decode.ColumnDate]]
	if column := self.Columns[decode.ColumnTime]; column >= 0 {
		for _, layout := range layouts {
			var moment decode.Clock
			if !moment.Parse(text, layout) {
				continue
			}
			for _, timeLayout := range timeLayouts {
				if result := moment; result.Parse(fields[column], timeLayout) {
					return result.Micro(self.Location), nil
				}
			}
		}
		return 0, fmt.Errorf("cannot parse %q and %q as time", text, fields[column])
	} else if isEpoch(text) {
		return decode.ParseEpoch(text)
	}
	text, offset, err := decode.TrimZone(text)
	if err != nil {
		return 0, err
	}
	for _, layout := range layouts {
		var moment decode.Clock
		if moment.Parse(text, layout) {
			return moment.Micro(self.Location) - int64(offset)*1e6, nil
		}
	}
	return 0, fmt.Errorf("cannot parse %q as time", text)
}

func isEpoch(text string) bool {
	whole, _, _ := strings.Cut(text, ".")
	if len(whole) < 10 {
		return false
	}
	_, ok := decode.ParseNumber(whole)
	return ok
}
