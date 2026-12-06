package desk

import (
	"fmt"
	"sort"
	"strings"

	"orion.io/tools/metabox/pkg/catalog"
	"orion.io/tools/metabox/pkg/market/bars"
	"orion.io/tools/metabox/pkg/market/quote"
)

// NOTE: chartSource is what a chart of a terminal symbol reads: the data of its stream before
// NOTE: `edge`, the key of the first record the replay has not played yet.
type chartSource struct {
	library   Library
	provider  string
	source    string
	data      quote.Data
	timeframe string
	edge      uint64
}

// NOTE: chartReader is what a chart of a terminal reads: the history of an emulator or of a real
// NOTE: MetaTrader terminal.
type chartReader interface {
	SymbolInfo(symbol string) (catalog.SymbolInfo, error)
	ReadQuotes(symbol string, from uint64, target []quote.Tick) (int, error)
	ReadCandles(symbol, timeframe string, from uint64, target []quote.MqlRate) (int, error)
}

const (
	ChartChunk      = 8192
	ChartWorkLimit  = 1 << 24
	MaxChartSeconds = 1 << 40
)

var (
	_ chartReader = &Emulator{}
	_ chartReader = &MetaTrader{}
)

func (self *Manager) SymbolInfo(id, symbol string) (catalog.SymbolInfo, error) {
	if reader, err := self.chart(id); err != nil {
		return catalog.SymbolInfo{}, fmt.Errorf("desk.SymbolInfo failed: %w", err)
	} else if result, err := reader.SymbolInfo(symbol); err != nil {
		return catalog.SymbolInfo{}, fmt.Errorf("desk.SymbolInfo failed: %w", err)
	} else {
		return result, nil
	}
}

func (self *Manager) ReadQuotes(id, symbol string, from uint64, target []quote.Tick) (int,
	error) {
	if reader, err := self.chart(id); err != nil {
		return 0, fmt.Errorf("desk.ReadQuotes failed: %w", err)
	} else if count, err := reader.ReadQuotes(symbol, from, target); err != nil {
		return 0, fmt.Errorf("desk.ReadQuotes failed: %w", err)
	} else {
		return count, nil
	}
}

func (self *Manager) ReadCandles(id, symbol, timeframe string, from uint64,
	target []quote.MqlRate) (int, error) {
	if reader, err := self.chart(id); err != nil {
		return 0, fmt.Errorf("desk.ReadCandles failed: %w", err)
	} else if count, err := reader.ReadCandles(symbol, timeframe, from, target); err != nil {
		return 0, fmt.Errorf("desk.ReadCandles failed: %w", err)
	} else {
		return count, nil
	}
}

func (self *Manager) chart(id string) (chartReader, error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if item, err := self.find(id); err == nil && item.live != nil {
		return item.live, nil
	} else if item, err = self.ready(id); err != nil {
		return nil, err
	} else {
		return item.emulator, nil
	}
}

// NOTE: SymbolInfo describes a symbol of the terminal by the data it plays, under the name the
// NOTE: terminal gives it.
func (self *Emulator) SymbolInfo(symbol string) (catalog.SymbolInfo, error) {
	source, err := self.chartSource(symbol)
	if err != nil {
		return catalog.SymbolInfo{}, err
	}
	result, err := source.library.SymbolInfo(catalog.KindTest, source.provider, source.source)
	if err != nil {
		return catalog.SymbolInfo{}, fmt.Errorf("failed to read symbol '%v': %w", symbol, err)
	}
	result.Name = symbol
	return result, nil
}

// NOTE: ReadQuotes reads the ticks of a symbol from `from` (microseconds) up to the place of the
// NOTE: replay: a chart never looks into the future of the terminal.
func (self *Emulator) ReadQuotes(symbol string, from uint64, target []quote.Tick) (int, error) {
	source, err := self.chartSource(symbol)
	if err != nil {
		return 0, err
	} else if source.data == quote.DataCandles {
		return 0, fmt.Errorf("%w: symbol '%v' has candles, not ticks", ErrInvalid, symbol)
	} else if from >= source.edge || len(target) == 0 {
		return 0, nil
	}
	count, err := source.library.ReadQuotes(catalog.KindTest, source.provider, source.source,
		from, target)
	if err != nil {
		return 0, fmt.Errorf("failed to read ticks of '%v': %w", symbol, err)
	}
	return sort.Search(count, func(index int) bool {
		return catalog.QuoteKey(&target[index]) >= source.edge
	}), nil
}

// NOTE: ReadCandles gives the candles of a symbol from `from` (seconds) on. Ticks are put
// NOTE: together into candles of the timeframe up to the place of the replay, so the last candle
// NOTE: may be still open. Candles of the test data are given whole, in their own timeframe only.
func (self *Emulator) ReadCandles(symbol, timeframe string, from uint64,
	target []quote.MqlRate) (int, error) {
	source, err := self.chartSource(symbol)
	if err != nil {
		return 0, err
	} else if len(target) == 0 {
		return 0, nil
	} else if source.data == quote.DataCandles {
		return source.readRates(symbol, timeframe, from, target)
	}
	seconds, err := bars.Parse(strings.ToLower(timeframe))
	if err != nil {
		return 0, fmt.Errorf("%w: invalid timeframe '%v'", ErrInvalid, timeframe)
	}
	builder, ticks := bars.NewBuilder(seconds), make([]quote.Tick, ChartChunk)
	key := uint64(bars.Aligned(int64(min(from, MaxChartSeconds)), seconds)) *
		MillisecondsInUnit * MicrosecondsInUnit
	result, work := 0, 0
	for result < len(target) && key < source.edge && work < ChartWorkLimit {
		count, err := source.library.ReadQuotes(catalog.KindTest, source.provider, source.source,
			key, ticks)
		if err != nil {
			return 0, fmt.Errorf("failed to read ticks of '%v': %w", symbol, err)
		} else if count == 0 {
			break
		}
		for index := range count {
			tick := &ticks[index]
			if key = catalog.QuoteKey(tick) + 1; key > source.edge {
				break
			}
			price := tick.Price.Bid
			if price == 0 {
				price = tick.Price.Ask
			}
			if bar, ok := builder.AddTick(int64(key-1)/(MillisecondsInUnit*MicrosecondsInUnit),
				price); ok {
				if target[result] = bar; result+1 == len(target) {
					return result + 1, nil
				}
				result++
			}
		}
		work += count
	}
	if bar, ok := builder.Flush(); ok && result < len(target) {
		target[result] = bar
		result++
	}
	return result, nil
}

func (self *Emulator) chartSource(symbol string) (chartSource, error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	index := self.feed.find(symbol)
	if index < 0 {
		return chartSource{}, fmt.Errorf("symbol '%v' %w", symbol, ErrNotFound)
	}
	source := &self.feed.streams[index]
	return chartSource{library: source.library, provider: source.provider, source: source.source,
		data: source.data, timeframe: source.timeframe, edge: source.edge}, nil
}

func (self chartSource) readRates(symbol, timeframe string, from uint64,
	target []quote.MqlRate) (int, error) {
	if timeframe != "" && !strings.EqualFold(timeframe, self.timeframe) {
		return 0, fmt.Errorf("%w: candles of '%v' have only timeframe '%v'", ErrInvalid, symbol,
			self.timeframe)
	} else if from >= self.edge {
		return 0, nil
	}
	count, err := self.library.ReadRates(catalog.KindTest, self.provider, self.source, from,
		target)
	if err != nil {
		return 0, fmt.Errorf("failed to read candles of '%v': %w", symbol, err)
	}
	return sort.Search(count, func(index int) bool {
		return uint64(target[index].Time) >= self.edge
	}), nil
}
