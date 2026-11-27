package providers

import (
	"errors"
	"fmt"
	"strings"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/quote"
)

type moexOrderLogImporter struct{}

type moexOrderLogDecoder struct {
	decoder
	midnight int64
	filter   string
	trade    int64
}

const MoexActionTrade = "2"

var (
	_ imports.TickImporter = moexOrderLogImporter{}
	_ imports.Decoder      = &moexOrderLogDecoder{}
)

func (self moexOrderLogImporter) Info() imports.Info {
	return imports.Info{Format: quote.FormatMoexOrderLog, Version: quote.VersionV1,
		ProviderID: "moex",
		Title:      "MOEX Full Orders Log (type A)", Provider: "Moscow Exchange (Московская биржа)",
		Website: "https://www.moex.com", Markets: "MOEX stocks, bonds, FX",
		Kinds: []quote.Kind{quote.KindOrders, quote.KindTrades}, Delimiter: ",", Header: true,
		TimeFormat: "HHMMSSZZZ[XXX], date in the file name", TimeZone: "Europe/Moscow",
		Description: "Historical register of all orders and trades of the main session. " +
			"Trade rows (ACTION=2) of the imported security are taken once per TRADENO.",
		Sample: "18_moex_orderlog_typeA.txt",
		Documents: []string{
			"https://www.moex.com/a1680",
			"https://www.moex.com/a2869",
		}}
}

func (self moexOrderLogImporter) NewDecoder(source imports.Source) imports.Decoder {
	result := &moexOrderLogDecoder{decoder: makeDecoder(ZoneMoscow), filter: source.Symbol}
	if date, ok := fileDate(source.Name); !ok {
		result.err = errors.Join(result.err, fmt.Errorf("date does not exist in file name '%v'",
			source.Name))
	} else {
		result.midnight = date.micro(result.location)
	}
	return result
}

func (self *moexOrderLogDecoder) Decode(line string, target *quote.Tick) (bool, error) {
	fields := self.split(line, ',')
	if self.first() {
		if !matchHeader(fields, "no", "seccode", "buysell", "time", "orderno", "action", "price",
			"volume", "tradeno", "tradeprice") {
			return false, errors.New("header does not exist")
		}
		return false, nil
	} else if err := self.expect(fields, 10); err != nil {
		return false, err
	} else if fields[2] != "B" && fields[2] != "S" {
		return false, fmt.Errorf("invalid side %q", fields[2])
	} else if fields[5] != "0" && fields[5] != "1" && fields[5] != MoexActionTrade {
		return false, fmt.Errorf("invalid action %q", fields[5])
	}
	micro, err := self.clock(fields[3])
	if err != nil {
		return false, err
	} else if self.filter == "" {
		self.filter = strings.Clone(fields[1])
		self.setSymbol(fields[1])
	}
	if fields[5] != MoexActionTrade || !strings.EqualFold(fields[1], self.filter) {
		return false, nil
	}
	trade, ok := parseNumber(fields[8])
	if !ok {
		return false, fmt.Errorf("cannot parse %q as trade number", fields[8])
	} else if trade <= self.trade {
		return false, nil
	}
	price, err := parsePrice(fields[9])
	if err != nil {
		return false, fmt.Errorf("failed to parse trade price: %w", err)
	}
	self.trade = trade
	setPrice(target, price)
	target.Time = makeTime(self.midnight + micro)
	return true, nil
}

func (self *moexOrderLogDecoder) clock(text string) (int64, error) {
	value, ok := parseNumber(text)
	if !ok || len(text) > 12 {
		return 0, fmt.Errorf("cannot parse %q as time", text)
	}
	fraction := int64(1000)
	if len(text) > 9 {
		fraction = 1000000
	}
	hour, minute := value/fraction/10000, value/fraction/100%100
	second, part := value/fraction%100, value%fraction
	if hour > 23 || minute > 59 || second > 59 {
		return 0, fmt.Errorf("cannot parse %q as time", text)
	} else if fraction == 1000 {
		part *= 1000
	}
	return ((hour*60+minute)*60+second)*1000000 + part, nil
}
