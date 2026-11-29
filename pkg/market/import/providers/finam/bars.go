package finam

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
	return imports.Info{Format: quote.FormatFinamBars, Version: quote.VersionV1,
		ProviderID: "finam",
		Title:      "Finam quote export: bars", Provider: "Finam (АО «Финам»)",
		Website: "https://www.finam.ru", Markets: "MOEX stocks, futures, FX, indices",
		Kinds: []quote.Kind{quote.KindTrades}, Delimiter: ", ; TAB or space", Header: true,
		TimeFormat: "yyyyMMdd, HHmmss", TimeZone: "Europe/Moscow", Data: quote.DataCandles,
		Description: "Bars from the «Экспорт котировок» page; columns are mapped by the " +
			"<TICKER>, <PER>, <DATE>, <TIME>, <OPEN>, <HIGH>, <LOW>, <CLOSE>, <VOL> header.",
		Sample: "04_finam_SBER_240103_240103.txt",
		Documents: []string{
			"https://www.finam.ru/profile/moex-akcii/sberbank/export/",
			"https://smart-lab.ru/blog/993785.php",
		}}
}

func (self BarsImporter) NewRateDecoder(source imports.Source) imports.RateDecoder {
	return &barsDecoder{HeaderDecoder: decode.HeaderDecoder{
		Decoder: decode.MakeDecoder(decode.ZoneMoscow)}}
}

func (self *barsDecoder) Decode(line string, target *quote.MqlRate) (bool, error) {
	if self.First() {
		return false, self.header(line)
	}
	fields := self.Split(line, self.Separator)
	if len(fields) != self.Count {
		return false, fmt.Errorf("invalid number of fields (%v)", len(fields))
	}
	date, clockTime := fields[self.Columns[decode.ColumnDate]], "000000"
	if column := self.Columns[decode.ColumnTime]; column >= 0 {
		clockTime = fields[column]
	}
	micro, err := self.ParseDateTime(date, clockTime, dateLayout(date), "HHmmss",
		"HH:mm:ss", "HHmm", "HH:mm")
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

func (self *barsDecoder) header(line string) error {
	if !strings.HasPrefix(line, "<") {
		return errors.New("header does not exist")
	} else if offset := strings.IndexByte(line, '>'); offset < 0 || offset+1 >= len(line) {
		return errors.New("header does not exist")
	} else {
		self.Separator = line[offset+1]
	}
	switch self.Separator {
	case ',', ';', '\t', ' ':
	default:
		return fmt.Errorf("unsupported separator %q", self.Separator)
	}
	fields := self.Split(line, self.Separator)
	if decode.FindColumn(fields, "last") >= 0 || decode.FindColumn(fields, "tickvol") >= 0 ||
		decode.FindColumn(fields, "spread") >= 0 {
		return errors.New("header is not a Finam bar header")
	}
	return self.MapDated(fields)
}

func dateLayout(text string) string {
	switch {
	case len(text) == 8 && strings.Contains(text, "/"):
		return "dd/MM/yy"
	case len(text) == 6:
		return "yyMMdd"
	default:
		return "yyyyMMdd"
	}
}
