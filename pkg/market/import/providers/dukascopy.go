package providers

import (
	"errors"
	"fmt"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/quote"
)

type dukascopyImporter struct{}

type dukascopyDecoder struct {
	decoder
}

var (
	_ imports.TickImporter = dukascopyImporter{}
	_ imports.Decoder      = &dukascopyDecoder{}
)

func (self dukascopyImporter) Info() imports.Info {
	return imports.Info{Format: quote.FormatDukascopy, Version: quote.VersionV1,
		ProviderID: "dukascopy",
		Title:      "Dukascopy historical tick data", Provider: "Dukascopy Bank SA",
		Website: "https://www.dukascopy.com", Markets: "FX, metals, CFDs, crypto",
		Kinds: []quote.Kind{quote.KindQuotes}, Delimiter: ",", Header: true,
		TimeFormat: "dd.MM.yyyy HH:mm:ss.SSS", TimeZone: "GMT",
		Description: "Swiss bank and ECN broker. Free tick history from the Historical " +
			"Data Feed page and JForex: best ask and bid with available liquidity.",
		Sample: "01_dukascopy_EURUSD_Ticks.csv",
		Documents: []string{
			"https://www.dukascopy.com/swiss/english/marketwatch/historical/",
			"https://www.dukascopy.com/swiss/english/forex/jforex/forum/viewtopic.php?p=64530",
		}}
}

func (self dukascopyImporter) NewDecoder(source imports.Source) imports.Decoder {
	result := &dukascopyDecoder{decoder: makeDecoder(ZoneUTC)}
	result.symbol = fileSymbol(source.Name, `(?i)^([a-z0-9.]+)_ticks`)
	return result
}

func (self *dukascopyDecoder) Decode(line string, target *quote.Tick) (bool, error) {
	fields := self.split(line, ',')
	if self.first() {
		if !matchHeader(fields, "time", "ask", "bid", "askvolume", "bidvolume") &&
			!matchHeader(fields, "gmttime", "ask", "bid", "askvolume", "bidvolume") &&
			!matchHeader(fields, "localtime", "ask", "bid", "askvolume", "bidvolume") {
			return false, errors.New("header does not exist")
		}
		return false, nil
	} else if err := self.expect(fields, 5); err != nil {
		return false, err
	}
	micro, err := self.parseTime(fields[0], "dd.MM.yyyy HH:mm:ss.SSS", "yyyy-MM-dd HH:mm:ss.SSS",
		"yyyy.MM.dd HH:mm:ss.SSS")
	if err != nil {
		return false, err
	} else if target.Price.Ask, err = parsePrice(fields[1]); err != nil {
		return false, fmt.Errorf("failed to parse ask: %w", err)
	} else if target.Price.Bid, err = parsePrice(fields[2]); err != nil {
		return false, fmt.Errorf("failed to parse bid: %w", err)
	} else if err = parseDecimal(fields[3]); err != nil {
		return false, fmt.Errorf("failed to parse ask volume: %w", err)
	} else if err = parseDecimal(fields[4]); err != nil {
		return false, fmt.Errorf("failed to parse bid volume: %w", err)
	}
	target.Time = makeTime(micro)
	return true, nil
}
