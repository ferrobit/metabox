package histdata

import (
	"fmt"
	"time"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/import/decode"
	"orion.io/tools/metabox/pkg/market/quote"
)

type Importer struct{}

type decoder struct {
	decode.Decoder
}

const Offset = -5 * 60 * 60

var (
	_ imports.TickImporter = Importer{}
	_ imports.Decoder      = &decoder{}
)

func (self Importer) Info() imports.Info {
	return imports.Info{Format: quote.FormatHistData, Version: quote.VersionV1,
		ProviderID: "histdata",
		Title:      "HistData.com Generic ASCII ticks", Provider: "HistData.com",
		Website: "https://www.histdata.com", Markets: "FX, metals, some indices",
		Kinds: []quote.Kind{quote.KindQuotes}, Delimiter: ",", Header: false,
		TimeFormat: "yyyyMMdd HHmmssSSS", TimeZone: "EST without DST (UTC-05:00)",
		Description: "Free FX history in monthly ZIP files per pair: bid, ask and an " +
			"always-zero volume.",
		Sample: "02_histdata_DAT_ASCII_EURUSD_T_201202.csv",
		Documents: []string{
			"https://www.histdata.com/f-a-q/data-files-detailed-specification/",
		}}
}

func (self Importer) NewDecoder(source imports.Source) imports.Decoder {
	result := &decoder{Decoder: decode.MakeDecoder(decode.ZoneUTC)}
	result.Location = time.FixedZone("EST", Offset)
	result.Ticker = decode.FileSymbol(source.Name, `(?i)DAT_ASCII_([a-z0-9]+)_T_`)
	return result
}

func (self *decoder) Decode(line string, target *quote.Tick) (bool, error) {
	fields := self.Split(line, ',')
	if err := self.Expect(fields, 4); err != nil {
		return false, err
	}
	micro, err := self.ParseTime(fields[0], "yyyyMMdd HHmmssSSS")
	if err != nil {
		return false, err
	} else if target.Price.Bid, err = decode.ParsePrice(fields[1]); err != nil {
		return false, fmt.Errorf("failed to parse bid: %w", err)
	} else if target.Price.Ask, err = decode.ParsePrice(fields[2]); err != nil {
		return false, fmt.Errorf("failed to parse ask: %w", err)
	} else if err = decode.ParseInteger(fields[3]); err != nil {
		return false, fmt.Errorf("failed to parse volume: %w", err)
	}
	target.Time = decode.MakeTime(micro)
	return true, nil
}
