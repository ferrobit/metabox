package dukascopy

import (
	"errors"
	"fmt"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/import/decode"
	"orion.io/tools/metabox/pkg/market/quote"
)

type Importer struct{}

type decoder struct {
	decode.Decoder
}

var (
	_ imports.TickImporter = Importer{}
	_ imports.Decoder      = &decoder{}
)

func (self Importer) Info() imports.Info {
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

func (self Importer) NewDecoder(source imports.Source) imports.Decoder {
	result := &decoder{Decoder: decode.MakeDecoder(decode.ZoneUTC)}
	result.Ticker = decode.FileSymbol(source.Name, `(?i)^([a-z0-9.]+)_ticks`)
	return result
}

func (self *decoder) Decode(line string, target *quote.Tick) (bool, error) {
	fields := self.Split(line, ',')
	if self.First() {
		if !decode.MatchHeader(fields, "time", "ask", "bid", "askvolume", "bidvolume") &&
			!decode.MatchHeader(fields, "gmttime", "ask", "bid", "askvolume", "bidvolume") &&
			!decode.MatchHeader(fields, "localtime", "ask", "bid", "askvolume", "bidvolume") {
			return false, errors.New("header does not exist")
		}
		return false, nil
	} else if err := self.Expect(fields, 5); err != nil {
		return false, err
	}
	micro, err := self.ParseTime(fields[0], "dd.MM.yyyy HH:mm:ss.SSS", "yyyy-MM-dd HH:mm:ss.SSS",
		"yyyy.MM.dd HH:mm:ss.SSS")
	if err != nil {
		return false, err
	} else if target.Price.Ask, err = decode.ParsePrice(fields[1]); err != nil {
		return false, fmt.Errorf("failed to parse ask: %w", err)
	} else if target.Price.Bid, err = decode.ParsePrice(fields[2]); err != nil {
		return false, fmt.Errorf("failed to parse bid: %w", err)
	} else if err = decode.ParseDecimal(fields[3]); err != nil {
		return false, fmt.Errorf("failed to parse ask volume: %w", err)
	} else if err = decode.ParseDecimal(fields[4]); err != nil {
		return false, fmt.Errorf("failed to parse bid volume: %w", err)
	}
	target.Time = decode.MakeTime(micro)
	return true, nil
}
