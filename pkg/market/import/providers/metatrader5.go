package providers

import (
	"errors"
	"fmt"
	"strings"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/quote"
)

type metaTrader5Importer struct{}

type metaTrader5Decoder struct {
	decoder
	separator byte
	columns   []int
	price     quote.Price
}

var (
	_ imports.TickImporter = metaTrader5Importer{}
	_ imports.Decoder      = &metaTrader5Decoder{}
)

func (self metaTrader5Importer) Info() imports.Info {
	return imports.Info{Format: quote.FormatMetaTrader5, Version: quote.VersionV1,
		ProviderID: "metatrader5",
		Title:      "MetaTrader 5 tick export", Provider: "MetaQuotes Ltd.",
		Website: "https://www.metatrader5.com", Markets: "any broker symbol: FX, CFDs, exchanges",
		Kinds: []quote.Kind{quote.KindQuotes, quote.KindTrades}, Delimiter: "TAB",
		Header: true, TimeFormat: "yyyy.MM.dd + HH:mm:ss.SSS", TimeZone: "broker server time",
		Description: "Ticks exported from the MetaTrader 5 terminal (View, Symbols, Ticks, " +
			"Export Ticks). An empty cell means the value did not change.",
		Sample: "04_metatrader5_EURUSD_ticks.csv",
		Documents: []string{
			"https://www.mql5.com/en/articles/3540",
			"https://www.mql5.com/en/docs/constants/structures/mqltick",
		}}
}

func (self metaTrader5Importer) NewDecoder(source imports.Source) imports.Decoder {
	result := &metaTrader5Decoder{decoder: makeDecoder(ZoneUTC), separator: '\t'}
	result.symbol = fileSymbol(source.Name, `(?i)^([a-z0-9.]+)_ticks`)
	return result
}

func (self *metaTrader5Decoder) Decode(line string, target *quote.Tick) (bool, error) {
	if self.first() {
		return false, self.header(line)
	}
	fields := self.split(line, self.separator)
	micro, err := self.parseDateTime(self.field(fields, 0), self.field(fields, 1), "yyyy.MM.dd",
		"HH:mm:ss.SSS", "HH:mm:ss")
	if err != nil {
		return false, err
	} else if err = self.update(self.field(fields, 2), &self.price.Bid); err != nil {
		return false, fmt.Errorf("failed to parse bid: %w", err)
	} else if err = self.update(self.field(fields, 3), &self.price.Ask); err != nil {
		return false, fmt.Errorf("failed to parse ask: %w", err)
	}
	target.Time, target.Price = makeTime(micro), self.price
	return self.price.Bid != 0 && self.price.Ask != 0, nil
}

func (self *metaTrader5Decoder) header(line string) error {
	if !strings.HasPrefix(line, "<") {
		return errors.New("header does not exist")
	} else if !strings.Contains(line, "\t") {
		self.separator = ','
	}
	fields := self.split(line, self.separator)
	if columns, err := findColumns(fields, "date", "time", "bid", "ask"); err != nil {
		return fmt.Errorf("failed to parse header: %w", err)
	} else {
		self.columns = columns
	}
	return nil
}

func (self *metaTrader5Decoder) field(fields []string, index int) string {
	if column := self.columns[index]; column < len(fields) {
		return fields[column]
	}
	return ""
}

func (self *metaTrader5Decoder) update(text string, target *quote.Double) error {
	if text == "" {
		return nil
	} else if value, err := parsePrice(text); err != nil {
		return err
	} else {
		*target = value
		return nil
	}
}
