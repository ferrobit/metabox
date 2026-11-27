package providers

import (
	"fmt"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/quote"
)

type ninjaTraderImporter struct{}

type ninjaTraderDecoder struct {
	decoder
}

var (
	_ imports.TickImporter = ninjaTraderImporter{}
	_ imports.Decoder      = &ninjaTraderDecoder{}
)

func (self ninjaTraderImporter) Info() imports.Info {
	return imports.Info{Format: quote.FormatNinjaTrader, Version: quote.VersionV1,
		ProviderID: "ninjatrader",
		Title:      "NinjaTrader 8 tick export", Provider: "NinjaTrader Group LLC",
		Website: "https://ninjatrader.com", Markets: "futures, FX, stocks",
		Kinds: []quote.Kind{quote.KindTrades, quote.KindQuotes}, Delimiter: ";",
		Header: false, TimeFormat: "yyyyMMdd HHmmss fffffff",
		TimeZone: "chosen at export (treated as UTC)",
		Description: "Tools, Historical Data export. Tick (price, volume) and Tick Replay " +
			"(last, bid, ask, volume) layouts; the instrument comes from the file name.",
		Sample: "05_ninjatrader_ES 12-25.Last.txt",
		Documents: []string{
			"https://ninjatrader.com/support/helpGuides/nt8/importing.htm",
			"https://forum.ninjatrader.com/forum/ninjatrader-8/platform-technical-support-aa/" +
				"94196-historical-data-export-formats",
		}}
}

func (self ninjaTraderImporter) NewDecoder(source imports.Source) imports.Decoder {
	result := &ninjaTraderDecoder{decoder: makeDecoder(ZoneUTC)}
	result.symbol = fileSymbol(source.Name, `(?i)^(.+)\.(last|bid|ask)\.txt$`)
	return result
}

func (self *ninjaTraderDecoder) Decode(line string, target *quote.Tick) (bool, error) {
	fields := self.split(line, ';')
	if err := self.expect(fields, 3, 5); err != nil {
		return false, err
	}
	micro, err := self.parseTime(fields[0], "yyyyMMdd HHmmss fffffff", "yyyyMMdd HHmmss")
	if err != nil {
		return false, err
	}
	price, err := parsePrice(fields[1])
	if err != nil {
		return false, fmt.Errorf("failed to parse price: %w", err)
	} else if setPrice(target, price); len(fields) == 3 {
		if err = parseInteger(fields[2]); err != nil {
			return false, fmt.Errorf("failed to parse volume: %w", err)
		}
	} else if target.Price.Bid, err = parsePrice(fields[2]); err != nil {
		return false, fmt.Errorf("failed to parse bid: %w", err)
	} else if target.Price.Ask, err = parsePrice(fields[3]); err != nil {
		return false, fmt.Errorf("failed to parse ask: %w", err)
	} else if err = parseInteger(fields[4]); err != nil {
		return false, fmt.Errorf("failed to parse volume: %w", err)
	}
	target.Time = makeTime(micro)
	return true, nil
}
