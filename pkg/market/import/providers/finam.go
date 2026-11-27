package providers

import (
	"errors"
	"fmt"
	"strings"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/quote"
)

type finamImporter struct{}

type finamDecoder struct {
	decoder
	separator byte
	columns   []int
	ticker    int
	count     int
}

var (
	_ imports.TickImporter = finamImporter{}
	_ imports.Decoder      = &finamDecoder{}
)

func (self finamImporter) Info() imports.Info {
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

func (self finamImporter) NewDecoder(source imports.Source) imports.Decoder {
	return &finamDecoder{decoder: makeDecoder(ZoneMoscow), ticker: -1}
}

func (self *finamDecoder) Decode(line string, target *quote.Tick) (bool, error) {
	if self.first() {
		return false, self.header(line)
	}
	fields := self.split(line, self.separator)
	if len(fields) != self.count {
		return false, fmt.Errorf("invalid number of fields (%v)", len(fields))
	}
	micro, err := self.parseDateTime(fields[self.columns[0]], fields[self.columns[1]],
		self.dateLayout(fields[self.columns[0]]), "HHmmss", "HH:mm:ss", "HHmm", "HH:mm")
	if err != nil {
		return false, err
	}
	price, err := parsePrice(fields[self.columns[2]])
	if err != nil {
		return false, fmt.Errorf("failed to parse last price: %w", err)
	} else if self.ticker >= 0 {
		self.setSymbol(fields[self.ticker])
	}
	setPrice(target, price)
	target.Time = makeTime(micro)
	return true, nil
}

func (self *finamDecoder) header(line string) error {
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
	fields := self.split(line, self.separator)
	if findColumn(fields, "bid") >= 0 || findColumn(fields, "flags") >= 0 {
		return errors.New("header has quote columns")
	} else if columns, err := findColumns(fields, "date", "time", "last"); err != nil {
		return fmt.Errorf("failed to parse header: %w", err)
	} else {
		self.columns, self.ticker, self.count = columns, findColumn(fields, "ticker"), len(fields)
	}
	return nil
}

func (self *finamDecoder) dateLayout(text string) string {
	switch {
	case len(text) == 8 && strings.Contains(text, "/"):
		return "dd/MM/yy"
	case len(text) == 6:
		return "yyMMdd"
	default:
		return "yyyyMMdd"
	}
}
