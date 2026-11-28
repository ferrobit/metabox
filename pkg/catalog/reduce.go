package catalog

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"

	"orion.io/tools/metabox/pkg/database/series"
	"orion.io/tools/metabox/pkg/market/quote"
)

type QuoteRange struct {
	First uint64 `json:"first"`
	Last  uint64 `json:"last"`
}

type tickBucket struct {
	index uint64
	count int
	marks [bucketMarks]quote.Tick
}

const (
	ReduceChunk      = 8192
	MaxReduceBuckets = 4096
)

// NOTE: A bucket keeps the ticks that a line through all of its ticks would touch: the first one,
// the last one, the lowest and the highest bid and ask.
const (
	markFirst = iota
	markLast
	markLowBid
	markHighBid
	markLowAsk
	markHighAsk
	bucketMarks
)

func (self *Catalog) QuoteRange(kind, provider, symbol string) (QuoteRange, error) {
	database, err := self.open(kind, provider, symbol)
	if err != nil {
		return QuoteRange{}, fmt.Errorf("catalog.QuoteRange failed: %w", err)
	} else if size := database.Config().RecordSize; size != TickSize {
		return QuoteRange{}, fmt.Errorf("catalog.QuoteRange failed: %w: '%v' holds no ticks",
			ErrInvalidName, symbol)
	}
	result, err := readRange(database)
	if err != nil {
		return QuoteRange{}, fmt.Errorf("catalog.QuoteRange failed to read '%v': %w", symbol, err)
	}
	return result, nil
}

// NOTE: The ticks of the half-open range of keys [from, to) are cut into buckets of `step` keys,
// counted from key 0, and every bucket gives at most six of its ticks. The second result is the
// number of ticks that were read.
func (self *Catalog) ReduceQuotes(ctx context.Context, kind, provider, symbol string, from, to,
	step uint64, target []quote.Tick) ([]quote.Tick, int64, error) {
	database, err := self.open(kind, provider, symbol)
	if err != nil {
		return target, 0, fmt.Errorf("catalog.ReduceQuotes failed: %w", err)
	} else if size := database.Config().RecordSize; size != TickSize {
		return target, 0, fmt.Errorf("catalog.ReduceQuotes failed: %w: '%v' holds no ticks",
			ErrInvalidName, symbol)
	} else if step == 0 || to <= from || (to-1)/step-from/step >= MaxReduceBuckets {
		return target, 0, fmt.Errorf("catalog.ReduceQuotes failed: %w: range %v..%v with step %v",
			ErrInvalidName, from, to, step)
	}
	result, scanned, err := reduceTicks(ctx, database, from, to, step, target)
	if err != nil {
		return result, scanned, fmt.Errorf("catalog.ReduceQuotes failed to read '%v': %w", symbol,
			err)
	}
	return result, scanned, nil
}

func readRange(database series.Database) (QuoteRange, error) {
	var ticks [1]quote.Tick
	target := series.MakeSlice(ticks[:])
	count, err := database.Read(0, target)
	if err != nil {
		return QuoteRange{}, fmt.Errorf("failed to read the first tick: %w", err)
	} else if count == 0 {
		return QuoteRange{}, nil
	}
	// NOTE: A tick with the key `low` exists and no tick has a key above `high`.
	low, high := QuoteKey(&ticks[0]), uint64(math.MaxUint64)
	result := QuoteRange{First: low}
	for low < high {
		middle := high - (high-low)/2
		if count, err = database.Read(middle, target); err != nil {
			return QuoteRange{}, fmt.Errorf("failed to read ticks after %v: %w", middle, err)
		} else if count == 0 {
			high = middle - 1
		} else {
			low = QuoteKey(&ticks[0])
		}
	}
	result.Last = low
	return result, nil
}

func reduceTicks(ctx context.Context, database series.Database, from, to, step uint64,
	target []quote.Tick) ([]quote.Tick, int64, error) {
	source := make([]quote.Tick, ReduceChunk)
	bucket, scanned, key := tickBucket{}, int64(0), from
	for key < to {
		if err := ctx.Err(); err != nil {
			return target, scanned, fmt.Errorf("failed to finish the range: %w", err)
		}
		count, err := database.Read(key, series.MakeSlice(source))
		if err != nil {
			return target, scanned, fmt.Errorf("failed to read ticks after %v: %w", key, err)
		} else if count == 0 {
			break
		}
		for index := range count {
			tick := &source[index]
			if key = QuoteKey(tick); key >= to {
				return bucket.flush(target), scanned, nil
			} else if position := key / step; position != bucket.index {
				target = bucket.flush(target)
				bucket.index = position
			}
			bucket.add(tick)
			scanned++
		}
		key++
	}
	return bucket.flush(target), scanned, nil
}

func (self *tickBucket) add(tick *quote.Tick) {
	if self.count++; self.count == 1 {
		for index := range self.marks {
			self.marks[index] = *tick
		}
		return
	}
	self.marks[markLast] = *tick
	if tick.Price.Bid < self.marks[markLowBid].Price.Bid {
		self.marks[markLowBid] = *tick
	}
	if tick.Price.Bid > self.marks[markHighBid].Price.Bid {
		self.marks[markHighBid] = *tick
	}
	if tick.Price.Ask < self.marks[markLowAsk].Price.Ask {
		self.marks[markLowAsk] = *tick
	}
	if tick.Price.Ask > self.marks[markHighAsk].Price.Ask {
		self.marks[markHighAsk] = *tick
	}
}

func (self *tickBucket) flush(target []quote.Tick) []quote.Tick {
	if self.count == 0 {
		return target
	}
	marks := self.marks
	slices.SortFunc(marks[:], func(left, right quote.Tick) int {
		return cmp.Compare(QuoteKey(&left), QuoteKey(&right))
	})
	for index := range marks {
		if index == 0 || QuoteKey(&marks[index]) != QuoteKey(&marks[index-1]) {
			target = append(target, marks[index])
		}
	}
	self.count = 0
	return target
}
