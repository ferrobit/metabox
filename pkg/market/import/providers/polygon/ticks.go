package polygon

import (
	"errors"
	"fmt"
	"strings"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/import/decode"
	"orion.io/tools/metabox/pkg/market/quote"
)

type TradesImporter struct{}

type QuotesImporter struct{}

type decoder struct {
	decode.Decoder
	quotes  bool
	filter  string
	columns []int
	count   int
}

var (
	_ imports.TickImporter = TradesImporter{}
	_ imports.TickImporter = QuotesImporter{}
	_ imports.Decoder      = &decoder{}
)

func (self TradesImporter) Info() imports.Info {
	return imports.Info{Format: quote.FormatPolygonTrades, Version: quote.VersionV1,
		ProviderID: "polygon",
		Title:      "Polygon.io / Massive flat files: stocks trades", Provider: "Massive (Polygon.io)",
		Website: "https://massive.com", Markets: "US stocks (all exchanges and the SIP)",
		Kinds: []quote.Kind{quote.KindTrades}, Delimiter: ",", Header: true,
		TimeFormat: "Unix epoch nanoseconds", TimeZone: "UTC",
		Description: "Daily gzipped CSV files with all tickers in one file; only rows of the " +
			"imported symbol are taken (the first ticker by default).",
		Sample: "13_polygon_massive_us_stocks_trades.csv",
		Documents: []string{
			"https://massive.com/docs/flat-files/stocks/trades.md",
			"https://massive.com/blog/insights-from-trade-level-data",
		}}
}

func (self TradesImporter) NewDecoder(source imports.Source) imports.Decoder {
	return &decoder{Decoder: decode.MakeDecoder(decode.ZoneUTC), filter: source.Symbol}
}

func (self QuotesImporter) Info() imports.Info {
	return imports.Info{Format: quote.FormatPolygonQuotes, Version: quote.VersionV1,
		ProviderID: "polygon",
		Title:      "Polygon.io / Massive flat files: stocks quotes", Provider: "Massive (Polygon.io)",
		Website: "https://massive.com", Markets: "US stocks, NBBO quotes",
		Kinds: []quote.Kind{quote.KindQuotes}, Delimiter: ",", Header: true,
		TimeFormat: "Unix epoch nanoseconds", TimeZone: "UTC",
		Description: "Daily gzipped CSV files of NBBO quotes for all tickers; rows without " +
			"bid or ask are skipped.",
		Sample:    "14_polygon_massive_us_stocks_quotes.csv",
		Documents: []string{"https://massive.com/docs/flat-files/stocks/quotes.md"}}
}

func (self QuotesImporter) NewDecoder(source imports.Source) imports.Decoder {
	return &decoder{Decoder: decode.MakeDecoder(decode.ZoneUTC), quotes: true, filter: source.Symbol}
}

func (self *decoder) Decode(line string, target *quote.Tick) (bool, error) {
	fields := self.Split(line, ',')
	if self.First() {
		return false, self.header(fields)
	} else if len(fields) != self.count {
		return false, fmt.Errorf("invalid number of fields (%v)", len(fields))
	}
	ticker := fields[self.columns[0]]
	stamp, ok := decode.ParseNumber(fields[self.columns[1]])
	if ticker == "" {
		return false, errors.New("ticker does not exist")
	} else if !ok {
		return false, fmt.Errorf("cannot parse %q as timestamp", fields[self.columns[1]])
	}
	if !self.quotes {
		if price, err := decode.ParsePrice(fields[self.columns[2]]); err != nil {
			return false, fmt.Errorf("failed to parse price: %w", err)
		} else {
			decode.SetPrice(target, price)
		}
	} else if ask, err := decode.ParsePrice(fields[self.columns[2]]); err != nil {
		return false, fmt.Errorf("failed to parse ask: %w", err)
	} else if bid, err := decode.ParsePrice(fields[self.columns[3]]); err != nil {
		return false, fmt.Errorf("failed to parse bid: %w", err)
	} else {
		target.Price = quote.Price{Ask: ask, Bid: bid}
	}
	if self.filter == "" {
		self.filter = strings.Clone(ticker)
		self.SetSymbol(ticker)
	}
	target.Time = decode.MakeTime(stamp / 1000)
	return strings.EqualFold(ticker, self.filter) && target.Price.Ask != 0 &&
		target.Price.Bid != 0, nil
}

func (self *decoder) header(fields []string) error {
	var names []string
	if self.quotes {
		if !decode.MatchHeader(fields, "ticker", "askexchange", "askprice") {
			return errors.New("header does not exist")
		}
		names = []string{"ticker", "siptimestamp", "askprice", "bidprice"}
	} else if !decode.MatchHeader(fields, "ticker", "conditions", "correction") {
		return errors.New("header does not exist")
	} else {
		names = []string{"ticker", "siptimestamp", "price"}
	}
	columns, err := decode.FindColumns(fields, names...)
	if err != nil {
		return fmt.Errorf("failed to parse header: %w", err)
	}
	self.columns, self.count = columns, len(fields)
	return nil
}
