package finam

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
	decode.Decoder
	separator byte
	columns   []int
	ticker    int
	count     int
}

var (
	_ imports.TickImporter = Importer{}
	_ imports.Decoder      = &decoder{}
)

func (self Importer) Info() imports.Info {
	return imports.Info{Format: quote.FormatFinam, Version: quote.VersionV1,
		ProviderID: "finam",
		Title:      "Finam quote export: ticks", Provider: "Finam (АО «Финам»)",
		Website: "https://www.finam.ru", Markets: "MOEX stocks, futures, FX, indices",
		Kinds: []quote.Kind{quote.KindTrades}, Delimiter: ", ; TAB or space", Header: true,
		TimeFormat: "yyyyMMdd, HHmmss", TimeZone: "Europe/Moscow",
		Description: "Free daily trade export from the «Экспорт котировок» page; columns " +
			"are mapped by the <TICKER>, <DATE>, <TIME>, <LAST> header.",
		Sample: "15_finam_SBER_ticks_default.txt",
		Documents: []string{
			"https://www.finam.ru/profile/moex-akcii/sberbank/export/",
			"https://smart-lab.ru/blog/993785.php",
		}}
}

func (self Importer) NewDecoder(source imports.Source) imports.Decoder {
	return &decoder{Decoder: decode.MakeDecoder(decode.ZoneMoscow), ticker: -1}
}

func (self *decoder) Decode(line string, target *quote.Tick) (bool, error) {
	if self.First() {
		return false, self.header(line)
	}
	fields := self.Split(line, self.separator)
	if len(fields) != self.count {
		return false, fmt.Errorf("invalid number of fields (%v)", len(fields))
	}
	micro, err := self.ParseDateTime(fields[self.columns[0]], fields[self.columns[1]],
		self.dateLayout(fields[self.columns[0]]), "HHmmss", "HH:mm:ss", "HHmm", "HH:mm")
	if err != nil {
		return false, err
	}
	price, err := decode.ParsePrice(fields[self.columns[2]])
	if err != nil {
		return false, fmt.Errorf("failed to parse last price: %w", err)
	} else if self.ticker >= 0 {
		self.SetSymbol(fields[self.ticker])
	}
	decode.SetPrice(target, price)
	target.Time = decode.MakeTime(micro)
	return true, nil
}

func (self *decoder) header(line string) error {
	if !strings.HasPrefix(line, "<") {
		return errors.New("header does not exist")
	} else if offset := strings.IndexByte(line, '>'); offset < 0 || offset+1 >= len(line) {
		return errors.New("header does not exist")
	} else {
		self.separator = line[offset+1]
	}
	switch self.separator {
	case ',', ';', '\t', ' ':
	default:
		return fmt.Errorf("unsupported separator %q", self.separator)
	}
	fields := self.Split(line, self.separator)
	if decode.FindColumn(fields, "bid") >= 0 || decode.FindColumn(fields, "flags") >= 0 {
		return errors.New("header has quote columns")
	} else if columns, err := decode.FindColumns(fields, "date", "time", "last"); err != nil {
		return fmt.Errorf("failed to parse header: %w", err)
	} else {
		self.columns, self.ticker, self.count = columns, decode.FindColumn(fields, "ticker"), len(fields)
	}
	return nil
}

func (self *decoder) dateLayout(text string) string {
	switch {
	case len(text) == 8 && strings.Contains(text, "/"):
		return "dd/MM/yy"
	case len(text) == 6:
		return "yyMMdd"
	default:
		return "yyyyMMdd"
	}
}
