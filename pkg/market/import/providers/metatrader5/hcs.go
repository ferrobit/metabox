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

type HCSImporter struct{}

type hcsReader struct {
	data   []byte
	symbol string
	blocks []fileBlock
	block  int
	rates  []quote.MqlRate
	offset int
	last   quote.Datetime
}

type hcsStream struct {
	data   []byte
	offset int
	limit  int
	broken bool
}

const (
	hcsVersion      = 501
	hcsBlockVersion = 129
	hcsBlockSize    = 129
	hcsDayBars      = 1440
	hcsMaxDigits    = 10
	hcsMaxLength    = 28
	hcsMinute       = 60
)

var (
	_ imports.BinaryImporter = HCSImporter{}
	_ imports.BinaryReader   = &hcsReader{}
)

func (self HCSImporter) Info() imports.Info {
	return imports.Info{Format: quote.FormatMetaTrader5HCS, Version: quote.VersionV1,
		ProviderID: "metatrader5",
		Title:      "MetaTrader 5 packed history file (hcs)", Provider: "MetaQuotes Ltd.",
		Website: "https://www.metatrader5.com", Markets: "any broker symbol: FX, CFDs, exchanges",
		Kinds: []quote.Kind{quote.KindQuotes}, Delimiter: "none, binary", Header: true,
		TimeFormat: "Unix seconds in a bit stream", TimeZone: "broker server time",
		Data: quote.DataCandles,
		Description: "M1 bars of one year from the history of the MetaTrader 5 terminal in the " +
			"packed form: Bases/<server>/history/<symbol>/<year>.hcs. The header and the index of " +
			"days are those of the hcc file; every day is a bit stream of short numbers in points: " +
			"open from the previous close, high and low from the open, close, tick volume and " +
			"spread. Real volume is not stored. The file name has no symbol: it is read from the " +
			"file header; a file without one takes the name of its folder.",
		Sample: "10_metatrader5_EURUSD_2024.hcs",
		Documents: []string{
			"https://www.metatrader5.com/en/terminal/help/start_advanced/structure",
			"https://www.mql5.com/en/book/applications/timeseries/timeseries_storage_tech",
			"https://www.mql5.com/en/docs/constants/structures/mqlrates",
		}}
}

func (self HCSImporter) Probe(name string, head []byte) (imports.Match, bool) {
	if !probeHeader(head, hcsVersion, hccTitle) {
		return imports.Match{}, false
	}
	return imports.Match{Importer: self, Symbol: fileSymbol(name, headerSymbol(head)),
		Timeframe: imports.TimeframeName(imports.MinuteSeconds)}, true
}

func (self HCSImporter) NewReader(source imports.Source,
	reader io.Reader) (imports.BinaryReader, error) {
	data, err := readFile(reader, hccHeaderSize)
	if err != nil {
		return nil, err
	} else if !probeHeader(data, hcsVersion, hccTitle) {
		return nil, fmt.Errorf("unsupported packed history file (version %v)",
			binary.LittleEndian.Uint32(data))
	}
	result := &hcsReader{data: data, symbol: source.Symbol,
		rates: make([]quote.MqlRate, 0, hcsDayBars)}
	if result.symbol == "" {
		result.symbol = fileSymbol(source.Name, headerSymbol(data))
	}
	if err = result.parseIndex(); err != nil {
		return nil, fmt.Errorf("failed to read index of days: %w", err)
	}
	return result, nil
}

func (self *hcsReader) Symbol() string {
	return self.symbol
}

func (self *hcsReader) Read(target []quote.Tick) (int, error) {
	return 0, errors.New("packed history file has candles, not ticks")
}

func (self *hcsReader) ReadRates(target []quote.MqlRate) (int, error) {
	result := 0
	for result < len(target) {
		if self.offset < len(self.rates) {
			count := copy(target[result:], self.rates[self.offset:])
			self.offset += count
			result += count
		} else if self.block == len(self.blocks) {
			break
		} else if err := self.next(); err != nil {
			return result, err
		}
	}
	if result == 0 && self.offset == len(self.rates) && self.block == len(self.blocks) {
		return 0, io.EOF
	}
	return result, nil
}

func (self *hcsReader) parseIndex() error {
	count := int(binary.LittleEndian.Uint32(self.data[hccCountOffset:]))
	if count > hccIndexSize {
		return fmt.Errorf("invalid number of days (%v)", count)
	}
	self.blocks = make([]fileBlock, 0, count)
	for index := range count {
		entry := self.data[indexOffset+index*hccEntrySize:]
		block := fileBlock{date: binary.LittleEndian.Uint16(entry),
			size:   int(binary.LittleEndian.Uint32(entry[10:])),
			offset: int(binary.LittleEndian.Uint32(entry[14:]))}
		if block.size == 0 {
			continue
		} else if block.size < hcsBlockSize {
			return fmt.Errorf("invalid size (%v) of day %v", block.size, packedDate(block.date))
		}
		self.blocks = append(self.blocks, block)
	}
	return sortBlocks(self.blocks, len(self.data))
}

func (self *hcsReader) next() error {
	block := self.blocks[self.block]
	head := self.data[block.offset:]
	size := int(binary.LittleEndian.Uint32(head[72:]))
	self.rates, self.offset = self.rates[:0], 0
	if self.block++; binary.LittleEndian.Uint16(head) != hcsBlockVersion {
		return fmt.Errorf("unsupported version (%v) of day %v", binary.LittleEndian.Uint16(head),
			packedDate(block.date))
	} else if size != int(binary.LittleEndian.Uint32(head[76:])) ||
		size+hcsBlockSize != block.size {
		return fmt.Errorf("header of day %v does not match the index", packedDate(block.date))
	} else if bits := int(binary.LittleEndian.Uint32(head[80:])); bits > size*8 {
		return fmt.Errorf("invalid number of bits (%v) in day %v", bits, packedDate(block.date))
	} else if count := int(binary.LittleEndian.Uint32(head[84:])); count > hcsDayBars {
		return fmt.Errorf("invalid number of bars (%v) in day %v", count, packedDate(block.date))
	} else if digits := int(binary.LittleEndian.Uint16(head[93:])); digits > hcsMaxDigits {
		return fmt.Errorf("invalid number of digits (%v) in day %v", digits,
			packedDate(block.date))
	} else if err := self.decode(&hcsStream{data: head[hcsBlockSize:block.size], limit: bits},
		math.Pow10(digits)); err != nil {
		return fmt.Errorf("failed to decode day %v: %w", packedDate(block.date), err)
	} else if len(self.rates) != count {
		return fmt.Errorf("number of bars (%v) in day %v does not match the header (%v)",
			len(self.rates), packedDate(block.date), count)
	}
	return nil
}

// NOTE: A day is a list of commands: 0 sets the time of the next bars, 1 goes on with the next
// minutes, 2 skips minutes without bars. A bar holds open from the previous close, high and low
// from the open, close from the open, tick volume and spread, all in points.
func (self *hcsReader) decode(stream *hcsStream, scale float64) error {
	minute, previous, started := int64(0), int64(0), false
	for stream.offset < stream.limit {
		command, length := stream.number(false), stream.number(false)
		if command == 0 {
			minute, started = stream.number(false), true
		}
		if stream.broken {
			return fmt.Errorf("bit stream breaks after bar %v", len(self.rates))
		} else if command > 2 {
			return fmt.Errorf("unknown command (%v) after bar %v", command, len(self.rates))
		} else if !started {
			return fmt.Errorf("command %v comes before the time of the first bar", command)
		} else if length > int64(cap(self.rates)-len(self.rates)) {
			return fmt.Errorf("too many bars (%v) after bar %v", length, len(self.rates))
		} else if command == 2 {
			minute += length * hcsMinute
			continue
		}
		for range length {
			opening := previous + stream.number(true)
			highest := opening + stream.number(false)
			lowest := opening - stream.number(false)
			closing := opening + stream.number(true)
			volume, spread := stream.number(false), stream.number(true)
			time := quote.Datetime(minute)
			if stream.broken {
				return fmt.Errorf("bit stream breaks in bar %v", len(self.rates))
			} else if time <= 0 {
				return fmt.Errorf("invalid time (%v) of bar %v", time, len(self.rates))
			} else if time <= self.last {
				return fmt.Errorf("time (%v) of bar %v is not after %v", time, len(self.rates),
					self.last)
			} else {
				self.rates = append(self.rates, quote.MqlRate{Time: time,
					Open:  quote.Double(float64(opening) / scale),
					High:  quote.Double(float64(highest) / scale),
					Low:   quote.Double(float64(lowest) / scale),
					Close: quote.Double(float64(closing) / scale), TickVol: quote.Long(volume),
					Spread: quote.Int(spread)})
				self.last = time
			}
			previous, minute = closing, minute+hcsMinute
		}
	}
	return nil
}

func (self *hcsStream) read(count int) uint64 {
	if self.offset+count > self.limit {
		self.broken = true
		return 0
	}
	index, shift := self.offset>>3, self.offset&7
	word := uint64(0)
	if index+8 <= len(self.data) {
		word = binary.LittleEndian.Uint64(self.data[index:])
	} else {
		for position, value := range self.data[index:] {
			word |= uint64(value) << (8 * position)
		}
	}
	self.offset += count
	return word >> shift & (1<<count - 1)
}

// NOTE: A number is a length in 2-bit groups (3 means one more group), a sign bit when the field
// is signed, then 2 bits for every unit of the length, the lowest bit first.
func (self *hcsStream) number(signed bool) int64 {
	length := 0
	for {
		group := int(self.read(2))
		if length += group; group != 3 || self.broken {
			break
		}
	}
	if length > hcsMaxLength {
		self.broken = true
		return 0
	}
	negative := signed && self.read(1) == 1
	if value := int64(self.read(2 * length)); negative {
		return -value
	} else {
		return value
	}
}
