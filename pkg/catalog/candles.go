package catalog

import (
	"fmt"

	"orion.io/tools/metabox/pkg/database/sequence"
	"orion.io/tools/metabox/pkg/market/bars"
	"orion.io/tools/metabox/pkg/market/imports"
	"orion.io/tools/metabox/pkg/market/quote"
)

const (
	CandleChunk      = 8192
	CandleWorkLimit  = 1 << 24
	MaxCandleSeconds = 1 << 40
	MicrosecondUnit  = 1000000
)

func (self *Catalog) ReadCandles(kind, provider, symbol, timeframe string, from uint64,
	target []quote.MqlRate) (int, error) {
	database, err := self.open(kind, provider, symbol)
	if err != nil {
		return 0, fmt.Errorf("catalog.ReadCandles failed: %w", err)
	}
	_, name, _ := self.symbolPath(kind, provider, symbol)
	if count, err := readCandles(database, name, timeframe, from, target); err != nil {
		return count, fmt.Errorf("catalog.ReadCandles failed to read '%v': %w", name, err)
	} else {
		return count, nil
	}
}

func readInfo(database sequence.Database, name string) (SymbolInfo, error) {
	result := SymbolInfo{Name: name, Data: quote.DataTicks, Count: database.Count()}
	switch size := database.Config().RecordSize; size {
	case TickSize:
		var ticks [1]quote.Tick
		if count, err := database.Read(0, sequence.MakeSlice(ticks[:])); err != nil {
			return SymbolInfo{}, fmt.Errorf("failed to read '%v': %w", name, err)
		} else if result.Intervals = bars.Timeframes(); count != 0 {
			result.First = QuoteKey(&ticks[0])
		}
	case RateSize:
		rates := make([]quote.MqlRate, imports.ProbeRates)
		if count, err := database.Read(0, sequence.MakeSlice(rates)); err != nil {
			return SymbolInfo{}, fmt.Errorf("failed to read '%v': %w", name, err)
		} else if result.Data = quote.DataCandles; count != 0 {
			result.First = imports.RateKey(&rates[0])
			result.Timeframe = imports.Timeframe(rates[:count])
		}
		if result.Intervals = []string{}; result.Timeframe != "" {
			result.Intervals = append(result.Intervals, result.Timeframe)
		}
	default:
		return SymbolInfo{}, fmt.Errorf("unexpected record size (%v)", size)
	}
	return result, nil
}

func readCandles(database sequence.Database, name, timeframe string, from uint64,
	target []quote.MqlRate) (int, error) {
	info, err := readInfo(database, name)
	if err != nil {
		return 0, err
	} else if info.Data == quote.DataCandles {
		if timeframe != "" && timeframe != info.Timeframe {
			return 0, fmt.Errorf("%w: candles '%v' have only timeframe '%v'", ErrInvalidName,
				name, info.Timeframe)
		}
		return database.Read(from, sequence.MakeSlice(target))
	} else if timeframe == "" {
		return 0, fmt.Errorf("%w: timeframe is required for ticks", ErrInvalidName)
	}
	seconds, err := bars.Parse(timeframe)
	if err != nil {
		return 0, fmt.Errorf("%w: %w", ErrInvalidName, err)
	}
	start := bars.Aligned(int64(min(from, MaxCandleSeconds)), seconds)
	return aggregate(database, uint64(start)*MicrosecondUnit, make([]quote.Tick, CandleChunk),
		bars.NewBuilder(seconds), target)
}

func aggregate(database sequence.Database, key uint64, source []quote.Tick,
	builder bars.Builder, target []quote.MqlRate) (int, error) {
	result, work := 0, 0
	for result < len(target) {
		count, err := database.Read(key, sequence.MakeSlice(source))
		if err != nil {
			return result, fmt.Errorf("failed to read ticks after %v: %w", key, err)
		} else if count == 0 {
			break
		}
		for index := range count {
			if bar, ok := addTick(&builder, &source[index]); !ok {
				continue
			} else if target[result] = bar; result+1 == len(target) || work+index >= CandleWorkLimit {
				return result + 1, nil
			}
			result++
		}
		work += count
		key = QuoteKey(&source[count-1]) + 1
	}
	if bar, ok := builder.Flush(); ok && result < len(target) {
		target[result] = bar
		result++
	}
	return result, nil
}

func addTick(builder *bars.Builder, tick *quote.Tick) (quote.MqlRate, bool) {
	price := tick.Price.Bid
	if price == 0 {
		price = tick.Price.Ask
	}
	return builder.AddTick(int64(QuoteKey(tick)/MicrosecondUnit), price)
}
