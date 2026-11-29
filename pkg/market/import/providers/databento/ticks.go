package databento

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/import/decode"
	"orion.io/tools/metabox/pkg/market/quote"
)

type Importer struct{}

type decoder struct {
	decode.Decoder
	columns []int
	count   int
}

const PriceScale = 1e9

var (
	_ imports.TickImporter = Importer{}
	_ imports.Decoder      = &decoder{}
)

func (self Importer) Info() imports.Info {
	return imports.Info{Format: quote.FormatDatabento, Version: quote.VersionV1,
		ProviderID: "databento",
		Title:      "Databento trades schema (CSV)", Provider: "Databento, Inc.",
		Website: "https://databento.com", Markets: "CME Globex, US equities, OPRA, ICE, Eurex",
		Kinds: []quote.Kind{quote.KindTrades}, Delimiter: ",", Header: true,
		TimeFormat: "Unix epoch nanoseconds or ISO 8601", TimeZone: "UTC",
		Description: "Direct exchange feed captures. CSV export of the trades schema; " +
			"prices are fixed-point integers (1e-9) unless decimal prices were chosen.",
		Sample: "12_databento_GLBX_trades.csv",
		Documents: []string{
			"https://databento.com/docs/schemas/trades",
			"https://databento.com/docs/standards-and-conventions/common-fields-enums-types",
		}}
}

func (self Importer) NewDecoder(source imports.Source) imports.Decoder {
	return &decoder{Decoder: decode.MakeDecoder(decode.ZoneUTC)}
}

func (self *decoder) Decode(line string, target *quote.Tick) (bool, error) {
	fields := self.Split(line, ',')
	if self.First() {
		return false, self.header(fields)
	} else if len(fields) != self.count {
		return false, fmt.Errorf("invalid number of fields (%v)", len(fields))
	}
	micro, err := self.stamp(fields[self.columns[0]])
	if err != nil {
		return false, err
	} else if action := fields[self.columns[1]]; action != "T" {
		return false, nil
	}
	price, ok, err := self.price(fields[self.columns[2]])
	if err != nil {
		return false, fmt.Errorf("failed to parse price: %w", err)
	} else if !ok {
		return false, nil
	}
	if column := self.columns[3]; column >= 0 {
		self.SetSymbol(fields[column])
	}
	decode.SetPrice(target, price)
	target.Time = decode.MakeTime(micro)
	return true, nil
}

func (self *decoder) header(fields []string) error {
	if !decode.MatchHeader(fields, "tsrecv", "tsevent", "rtype", "publisherid") {
		return errors.New("header does not exist")
	}
	columns, err := decode.FindColumns(fields, "tsevent", "action", "price")
	if err != nil {
		return fmt.Errorf("failed to parse header: %w", err)
	}
	self.columns, self.count = append(columns, decode.FindColumn(fields, "symbol")), len(fields)
	return nil
}

func (self *decoder) stamp(text string) (int64, error) {
	if value, ok := decode.ParseNumber(text); ok {
		return value / 1000, nil
	} else if value, err := time.Parse(time.RFC3339Nano, text); err != nil {
		return 0, fmt.Errorf("cannot parse %q as timestamp: %w", text, err)
	} else {
		return value.UnixMicro(), nil
	}
}

func (self *decoder) price(text string) (quote.Double, bool, error) {
	if text == "" {
		return 0, false, nil
	} else if strings.Contains(text, ".") {
		price, err := decode.ParsePrice(text)
		return price, err == nil, err
	} else if value, ok := decode.ParseNumber(strings.TrimPrefix(text, "-")); !ok {
		return 0, false, fmt.Errorf("cannot parse %q as fixed-point price", text)
	} else if value == math.MaxInt64 {
		return 0, false, nil
	} else if strings.HasPrefix(text, "-") {
		return -quote.Double(value) / PriceScale, true, nil
	} else {
		return quote.Double(value) / PriceScale, true, nil
	}
}
