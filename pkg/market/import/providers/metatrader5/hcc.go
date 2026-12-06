package metatrader5

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/quote"
)

type HCCImporter struct{}

type hccReader struct {
	data   []byte
	symbol string
	blocks []fileBlock
	block  int
	bars   []byte
}

const (
	hccVersion      = 502
	hccTitle        = "History"
	hccHeaderSize   = 0x3B28
	hccIndexSize    = 366
	hccEntrySize    = 18
	hccCountOffset  = 0x1AA0
	hccBlockVersion = 129
	hccBlockSize    = 189
	hccRateSize     = 60
)

var (
	_ imports.BinaryImporter = HCCImporter{}
	_ imports.BinaryReader   = &hccReader{}
)

func (self HCCImporter) Info() imports.Info {
	return imports.Info{Format: quote.FormatMetaTrader5HCC, Version: quote.VersionV1,
		ProviderID: "metatrader5",
		Title:      "MetaTrader 5 history file (hcc)", Provider: "MetaQuotes Ltd.",
		Website: "https://www.metatrader5.com", Markets: "any broker symbol: FX, CFDs, exchanges",
		Kinds: []quote.Kind{quote.KindQuotes}, Delimiter: "none, binary", Header: true,
		TimeFormat: "Unix seconds, int64", TimeZone: "broker server time",
		Data: quote.DataCandles,
		Description: "M1 bars of one year from the history of the MetaTrader 5 terminal: " +
			"Bases/<server>/history/<symbol>/<year>.hcc. A binary file: a header of 15144 bytes " +
			"with an index of days, then one block per day with 60-byte MqlRates records (open, " +
			"high, low, close, tick volume, spread, volume). The file name has no symbol: it is " +
			"read from the file header; a file without one takes the name of its folder. Import " +
			"the history folder of a server to take all its symbols at once.",
		Sample: "09_metatrader5_EURUSD_2024.hcc",
		Documents: []string{
			"https://www.metatrader5.com/en/terminal/help/start_advanced/structure",
			"https://www.mql5.com/en/book/applications/timeseries/timeseries_storage_tech",
			"https://www.mql5.com/en/docs/constants/structures/mqlrates",
		}}
}

func (self HCCImporter) Probe(name string, head []byte) (imports.Match, bool) {
	if !probeHeader(head, hccVersion, hccTitle) {
		return imports.Match{}, false
	}
	return imports.Match{Importer: self, Symbol: fileSymbol(name, headerSymbol(head)),
		Timeframe: imports.TimeframeName(imports.MinuteSeconds)}, true
}

func (self HCCImporter) NewReader(source imports.Source,
	reader io.Reader) (imports.BinaryReader, error) {
	data, err := readFile(reader, hccHeaderSize)
	if err != nil {
		return nil, err
	} else if !probeHeader(data, hccVersion, hccTitle) {
		return nil, fmt.Errorf("unsupported history file (version %v)",
			binary.LittleEndian.Uint32(data))
	}
	result := &hccReader{data: data, symbol: source.Symbol}
	if result.symbol == "" {
		result.symbol = fileSymbol(source.Name, headerSymbol(data))
	}
	if err = result.parseIndex(); err != nil {
		return nil, fmt.Errorf("failed to read index of days: %w", err)
	}
	return result, nil
}

func (self *hccReader) Symbol() string {
	return self.symbol
}

func (self *hccReader) Read(target []quote.Tick) (int, error) {
	return 0, errors.New("history file has candles, not ticks")
}

func (self *hccReader) ReadRates(target []quote.MqlRate) (int, error) {
	result := 0
	for result < len(target) {
		if len(self.bars) != 0 {
			rate := &target[result]
			decodeRate(self.bars, rate)
			if self.bars = self.bars[hccRateSize:]; rate.Time <= 0 {
				return result, fmt.Errorf("invalid bar time (%v) in day %v", rate.Time,
					packedDate(self.blocks[self.block-1].date))
			}
			result++
		} else if self.block == len(self.blocks) {
			break
		} else if err := self.next(); err != nil {
			return result, err
		}
	}
	if result == 0 && len(self.bars) == 0 && self.block == len(self.blocks) {
		return 0, io.EOF
	}
	return result, nil
}

func (self *hccReader) parseIndex() error {
	count := int(binary.LittleEndian.Uint32(self.data[hccCountOffset:]))
	if count > hccIndexSize {
		return fmt.Errorf("invalid number of days (%v)", count)
	}
	self.blocks = make([]fileBlock, 0, count)
	for index := range count {
		entry := self.data[indexOffset+index*hccEntrySize:]
		block := fileBlock{date: binary.LittleEndian.Uint16(entry),
			count:  int(binary.LittleEndian.Uint16(entry[2:])),
			size:   int(binary.LittleEndian.Uint32(entry[10:])),
			offset: int(binary.LittleEndian.Uint32(entry[14:]))}
		if block.count == 0 {
			continue
		} else if block.size != block.count*hccRateSize+hccBlockSize {
			return fmt.Errorf("invalid size (%v) of day %v with %v bars", block.size,
				packedDate(block.date), block.count)
		}
		self.blocks = append(self.blocks, block)
	}
	return sortBlocks(self.blocks, len(self.data))
}

func (self *hccReader) next() error {
	block := self.blocks[self.block]
	head := self.data[block.offset:]
	if self.block++; binary.LittleEndian.Uint16(head) != hccBlockVersion {
		return fmt.Errorf("unsupported version (%v) of day %v", binary.LittleEndian.Uint16(head),
			packedDate(block.date))
	} else if size := binary.LittleEndian.Uint32(head[72:]); size !=
		binary.LittleEndian.Uint32(head[76:]) {
		return fmt.Errorf("packed day %v is not supported", packedDate(block.date))
	} else if int(size) != block.count*hccRateSize ||
		int(binary.LittleEndian.Uint32(head[84:])) != block.count {
		return fmt.Errorf("header of day %v does not match the index", packedDate(block.date))
	}
	self.bars = self.data[block.offset+hccBlockSize : block.offset+block.size]
	return nil
}

func decodeRate(data []byte, target *quote.MqlRate) {
	target.Time = quote.Datetime(binary.LittleEndian.Uint64(data))
	target.Open = quote.Double(math.Float64frombits(binary.LittleEndian.Uint64(data[8:])))
	target.High = quote.Double(math.Float64frombits(binary.LittleEndian.Uint64(data[16:])))
	target.Low = quote.Double(math.Float64frombits(binary.LittleEndian.Uint64(data[24:])))
	target.Close = quote.Double(math.Float64frombits(binary.LittleEndian.Uint64(data[32:])))
	target.TickVol = quote.Long(binary.LittleEndian.Uint64(data[40:]))
	target.Spread = quote.Int(binary.LittleEndian.Uint32(data[48:]))
	target.Vol = quote.Long(binary.LittleEndian.Uint64(data[52:]))
}
