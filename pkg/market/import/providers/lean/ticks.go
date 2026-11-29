package lean

import (
	"errors"
	"fmt"
	"strconv"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/import/decode"
	"orion.io/tools/metabox/pkg/market/quote"
)

type Importer struct{}

type decoder struct {
	decode.Decoder
	midnight int64
}

const (
	LeanPriceScale = 10000
	MillisecondDay = 24 * 60 * 60 * 1000
)

var (
	_ imports.TickImporter = Importer{}
	_ imports.Decoder      = &decoder{}
)

func (self Importer) Info() imports.Info {
	return imports.Info{Format: quote.FormatLean, Version: quote.VersionV1,
		ProviderID: "lean",
		Title:      "QuantConnect LEAN US equity trade ticks", Provider: "QuantConnect Corporation",
		Website: "https://www.quantconnect.com", Markets: "US equities",
		Kinds: []quote.Kind{quote.KindTrades}, Delimiter: ",", Header: false,
		TimeFormat: "milliseconds since midnight, date in the file name",
		TimeZone:   "America/New_York",
		Description: "Data files of the open-source LEAN engine: one CSV per day inside " +
			"<date>_trade.zip; prices are integers scaled by 10000.",
		Sample: "17_quantconnect_lean_20140501_spy_Trade_Tick.csv",
		Documents: []string{
			"https://www.quantconnect.com/docs/v2/lean-engine/data-format/us-equity",
			"https://github.com/QuantConnect/Lean",
		}}
}

func (self Importer) NewDecoder(source imports.Source) imports.Decoder {
	result := &decoder{Decoder: decode.MakeDecoder(decode.ZoneNewYork)}
	result.Ticker = decode.FileSymbol(source.Name, `(?i)(?:^|_)\d{8}_([a-z0-9.]+)_trade_tick`)
	if date, ok := decode.FileDate(source.Name); !ok {
		result.Err = errors.Join(result.Err, fmt.Errorf("date does not exist in file name '%v'",
			source.Name))
	} else {
		result.midnight = date.Micro(result.Location)
	}
	return result
}

func (self *decoder) Decode(line string, target *quote.Tick) (bool, error) {
	fields := self.Split(line, ',')
	if err := self.Expect(fields, 6); err != nil {
		return false, err
	}
	milliseconds, ok := decode.ParseNumber(fields[0])
	if !ok || milliseconds >= MillisecondDay {
		return false, fmt.Errorf("cannot parse %q as time of day", fields[0])
	}
	price, ok := decode.ParseNumber(fields[1])
	if !ok {
		return false, fmt.Errorf("cannot parse %q as scaled price", fields[1])
	} else if err := decode.ParseInteger(fields[2]); err != nil {
		return false, fmt.Errorf("failed to parse quantity: %w", err)
	} else if len(fields[3]) != 1 || !decode.IsLetter(fields[3][0]) {
		return false, fmt.Errorf("invalid exchange %q", fields[3])
	} else if _, err = strconv.ParseUint(fields[4], 16, 64); err != nil {
		return false, fmt.Errorf("cannot parse %q as condition: %w", fields[4], err)
	} else if fields[5] != "0" && fields[5] != "1" {
		return false, fmt.Errorf("invalid suspicious flag %q", fields[5])
	}
	decode.SetPrice(target, quote.Double(price)/LeanPriceScale)
	target.Time = decode.MakeTime(self.midnight + milliseconds*1000)
	return true, nil
}
