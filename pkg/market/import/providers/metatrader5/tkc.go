package metatrader5

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"math"
	"slices"

	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/quote"
)

type TKCImporter struct{}

type tkcReader struct {
	data     []byte
	symbol   string
	blocks   []fileBlock
	block    int
	count    int
	index    int
	times    []byte
	bids     []byte
	asks     []byte
	source   bytes.Reader
	inflater io.ReadCloser
	extra    [1]byte
}

const (
	tkcVersion      = 509
	tkcTitle        = "Ticks"
	tkcHeaderSize   = 0x45DC
	tkcIndexSize    = 31
	tkcEntrySize    = 48
	tkcCountOffset  = 0x6B4
	tkcBlockVersion = 115
	tkcBlockSize    = 115
	tkcTableHead    = 52
	tkcColumnSize   = 36
	tkcMaxColumns   = 64
	tkcValueSize    = 8
	tkcColumnTime   = 0x01
	tkcColumnBid    = 0x02
	tkcColumnAsk    = 0x04
	zlibHeadSize    = 2
	zlibTailSize    = 4
	zlibDeflate     = 8
	zlibDictionary  = 0x20
)

var (
	_ imports.BinaryImporter = TKCImporter{}
	_ imports.BinaryReader   = &tkcReader{}
)

func (self TKCImporter) Info() imports.Info {
	return imports.Info{Format: quote.FormatMetaTrader5TKC, Version: quote.VersionV1,
		ProviderID: "metatrader5",
		Title:      "MetaTrader 5 tick file (tkc)", Provider: "MetaQuotes Ltd.",
		Website: "https://www.metatrader5.com", Markets: "any broker symbol: FX, CFDs, exchanges",
		Kinds: []quote.Kind{quote.KindQuotes}, Delimiter: "none, binary", Header: true,
		TimeFormat: "Unix milliseconds, int64 deltas", TimeZone: "broker server time",
		Data: quote.DataTicks,
		Description: "Ticks of one month from the tick base of the MetaTrader 5 terminal: " +
			"Bases/<server>/ticks/<symbol>/<yyyymm>.tkc. A binary file: a header of 17884 bytes " +
			"with an index of days (the newest day first), then one block per day: a table of " +
			"columns and a zlib stream per column (time, bid, ask, last, volume, flags), each " +
			"checked by CRC32. Bid and ask are imported. The file name has no symbol: it is read " +
			"from the file header; a file without one takes the name of its folder. Import the " +
			"ticks folder of a server to take all its symbols at once.",
		Sample: "20_metatrader5_EURUSD_201707.tkc",
		Documents: []string{
			"https://www.metatrader5.com/en/terminal/help/start_advanced/structure",
			"https://www.mql5.com/en/docs/constants/structures/mqltick",
		}}
}

func (self TKCImporter) Probe(name string, head []byte) (imports.Match, bool) {
	if !probeHeader(head, tkcVersion, tkcTitle) {
		return imports.Match{}, false
	}
	return imports.Match{Importer: self,
		Symbol: fileSymbol(name, headerSymbol(head))}, true
}

func (self TKCImporter) NewReader(source imports.Source,
	reader io.Reader) (imports.BinaryReader, error) {
	data, err := readFile(reader, tkcHeaderSize)
	if err != nil {
		return nil, err
	} else if !probeHeader(data, tkcVersion, tkcTitle) {
		return nil, fmt.Errorf("unsupported tick file (version %v)",
			binary.LittleEndian.Uint32(data))
	}
	result := &tkcReader{data: data, symbol: source.Symbol}
	if result.symbol == "" {
		result.symbol = fileSymbol(source.Name, headerSymbol(data))
	}
	if err = result.parseIndex(); err != nil {
		return nil, fmt.Errorf("failed to read index of days: %w", err)
	}
	return result, nil
}

func (self *tkcReader) Symbol() string {
	return self.symbol
}

func (self *tkcReader) Read(target []quote.Tick) (int, error) {
	result := 0
	for result < len(target) {
		if self.index == self.count && self.block == len(self.blocks) {
			break
		} else if self.index == self.count {
			if err := self.next(); err != nil {
				return result, err
			}
			continue
		}
		offset := self.index * tkcValueSize
		time := int64(binary.LittleEndian.Uint64(self.times[offset:]))
		self.index++
		bid := math.Float64frombits(binary.LittleEndian.Uint64(self.bids[offset:]))
		ask := math.Float64frombits(binary.LittleEndian.Uint64(self.asks[offset:]))
		if bid == 0 || ask == 0 || time <= 0 {
			continue
		}
		target[result] = quote.Tick{Time: quote.NewTime(uint64(time)*1000, 0),
			Price: quote.Price{Ask: quote.Double(ask), Bid: quote.Double(bid)}}
		result++
	}
	if result == 0 && self.index == self.count && self.block == len(self.blocks) {
		return 0, io.EOF
	}
	return result, nil
}

func (self *tkcReader) ReadRates(target []quote.MqlRate) (int, error) {
	return 0, errors.New("tick file has ticks, not candles")
}

func (self *tkcReader) parseIndex() error {
	count := int(binary.LittleEndian.Uint32(self.data[tkcCountOffset:]))
	if count > tkcIndexSize {
		return fmt.Errorf("invalid number of days (%v)", count)
	}
	self.blocks = make([]fileBlock, 0, count)
	for index := range count {
		entry := self.data[indexOffset+index*tkcEntrySize:]
		block := fileBlock{date: binary.LittleEndian.Uint16(entry),
			size:   int(binary.LittleEndian.Uint32(entry[8:])),
			offset: int(binary.LittleEndian.Uint32(entry[12:])),
			count:  int(binary.LittleEndian.Uint32(entry[24:]))}
		if block.count == 0 {
			continue
		} else if block.size < tkcBlockSize+tkcTableHead {
			return fmt.Errorf("invalid size (%v) of day %v", block.size, packedDate(block.date))
		}
		self.blocks = append(self.blocks, block)
	}
	return sortBlocks(self.blocks, len(self.data))
}

func (self *tkcReader) next() error {
	block := self.blocks[self.block]
	data := self.data[block.offset : block.offset+block.size]
	self.block, self.index, self.count = self.block+1, 0, 0
	table := data[tkcBlockSize:]
	columns := int(binary.LittleEndian.Uint32(table[tkcTableHead-4:]))
	size := int(binary.LittleEndian.Uint32(table))
	if version := binary.LittleEndian.Uint16(data); version != tkcBlockVersion {
		return fmt.Errorf("unsupported version (%v) of day %v", version, packedDate(block.date))
	} else if int(binary.LittleEndian.Uint32(data[82:])) != block.count ||
		int(binary.LittleEndian.Uint32(table[8:])) != block.count {
		return fmt.Errorf("header of day %v does not match the index", packedDate(block.date))
	} else if columns > tkcMaxColumns || size != tkcTableHead+columns*tkcColumnSize ||
		tkcBlockSize+size > len(data) {
		return fmt.Errorf("invalid column table (%v columns) of day %v", columns,
			packedDate(block.date))
	}
	packed, found := data[tkcBlockSize+size:], uint32(0)
	for index := range columns {
		column := table[tkcTableHead+index*tkcColumnSize:]
		id := binary.LittleEndian.Uint32(column[12:])
		var target *[]byte
		switch id {
		case tkcColumnTime:
			target = &self.times
		case tkcColumnBid:
			target = &self.bids
		case tkcColumnAsk:
			target = &self.asks
		default:
			continue
		}
		offset, length := int(binary.LittleEndian.Uint32(column)),
			int(binary.LittleEndian.Uint32(column[4:]))
		if raw := int(binary.LittleEndian.Uint32(column[8:])); raw != block.count*tkcValueSize ||
			offset+length > len(packed) {
			return fmt.Errorf("invalid column %v of day %v", index, packedDate(block.date))
		} else if err := self.inflate(packed[offset:offset+length], target, raw); err != nil {
			return fmt.Errorf("failed to unpack column %v of day %v: %w", index,
				packedDate(block.date), err)
		} else if !checkColumn(id, *target, binary.LittleEndian.Uint32(column[16:])) {
			return fmt.Errorf("column %v of day %v failed CRC32 check", index,
				packedDate(block.date))
		}
		found |= id
	}
	if found != tkcColumnTime|tkcColumnBid|tkcColumnAsk {
		return fmt.Errorf("day %v has no time, bid or ask column", packedDate(block.date))
	}
	self.count = block.count
	return nil
}

// NOTE: Columns are zlib streams: the CRC32 of every column replaces their Adler-32, so the flate
// reader is reset for each column without new allocations.
func (self *tkcReader) inflate(packed []byte, target *[]byte, size int) error {
	if len(packed) < zlibHeadSize+zlibTailSize || packed[0]&0x0F != zlibDeflate ||
		packed[1]&zlibDictionary != 0 || (uint16(packed[0])<<8|uint16(packed[1]))%31 != 0 {
		return errors.New("invalid zlib header")
	}
	self.source.Reset(packed[zlibHeadSize : len(packed)-zlibTailSize])
	if self.inflater == nil {
		self.inflater = flate.NewReader(&self.source)
	} else if err := self.inflater.(flate.Resetter).Reset(&self.source, nil); err != nil {
		return err
	}
	*target = slices.Grow((*target)[:0], size)[:size]
	if _, err := io.ReadFull(self.inflater, *target); err != nil {
		return err
	} else if count, err := self.inflater.Read(self.extra[:]); count != 0 {
		return fmt.Errorf("column is longer than %v bytes", size)
	} else if !errors.Is(err, io.EOF) {
		return fmt.Errorf("failed to finish column: %w", err)
	}
	return nil
}

// NOTE: A column keeps the CRC32 of its stored bytes, but some files keep the CRC32 of the time
// column over the absolute times, before they became deltas. The times are summed up in place.
func checkColumn(id uint32, column []byte, checksum uint32) bool {
	matched := crc32.ChecksumIEEE(column) == checksum
	if id != tkcColumnTime {
		return matched
	}
	time := int64(0)
	for offset := 0; offset+tkcValueSize <= len(column); offset += tkcValueSize {
		time += int64(binary.LittleEndian.Uint64(column[offset:]))
		binary.LittleEndian.PutUint64(column[offset:], uint64(time))
	}
	return matched || crc32.ChecksumIEEE(column) == checksum
}
