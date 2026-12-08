package catalog

import (
	"context"
	"fmt"
	"math"
	"slices"

	"github.com/ferrobit/go-series"
	"orion.io/tools/metabox/pkg/market/quote"
)

type QuoteGap struct {
	Start uint64 `json:"start"`
	End   uint64 `json:"end"`
}

const (
	MinGapSpan   = 2
	MaxQuoteGaps = 1 << 14
)

// NOTE: A gap is a pair of neighbour ticks whose keys differ by `least` or more: `Start` is the key
// of the last tick before the pause, `End` the key of the first tick after it. When the history
// holds more than MaxQuoteGaps of them, `least` is doubled until they fit; the second result is the
// `least` of the answer.
func (self *Catalog) QuoteGaps(ctx context.Context, kind, provider, symbol string, least uint64,
	target []QuoteGap) ([]QuoteGap, uint64, error) {
	database, freeFunc, err := self.open(kind, provider, symbol, true)
	defer freeFunc()
	if err != nil {
		return target, least, fmt.Errorf("catalog.QuoteGaps failed: %w", err)
	} else if size := database.Config().RecordSize; size != TickSize {
		return target, least, fmt.Errorf("catalog.QuoteGaps failed: %w: '%v' holds no ticks",
			ErrInvalidName, symbol)
	} else if least < MinGapSpan || least > math.MaxUint64/2 {
		return target, least, fmt.Errorf("catalog.QuoteGaps failed: %w: gap of %v",
			ErrInvalidName, least)
	}
	result, least, err := findGaps(ctx, database, least, target)
	if err != nil {
		return result, least, fmt.Errorf("catalog.QuoteGaps failed to read '%v': %w", symbol, err)
	}
	return result, least, nil
}

// NOTE: The ticks are not read one by one. The time is cut into cells of half a gap: a gap always
// covers a whole cell, so one search per cell that holds ticks finds every empty cell, and only
// there the last tick before it is searched for.
func findGaps(ctx context.Context, database series.Database, least uint64,
	target []QuoteGap) ([]QuoteGap, uint64, error) {
	var ticks [1]quote.Tick
	probe := series.MakeSlice(ticks[:])
	count, err := database.Read(0, probe)
	if err != nil {
		return target, least, fmt.Errorf("failed to read the first tick: %w", err)
	}
	first := len(target)
	for anchor := QuoteKey(&ticks[0]); count != 0; {
		cell := least / 2
		edge := (anchor/cell + 1) * cell
		if err = ctx.Err(); err != nil {
			return target, least, fmt.Errorf("failed to finish the search: %w", err)
		} else if edge <= anchor {
			break
		} else if count, err = database.Read(edge, probe); err != nil {
			return target, least, fmt.Errorf("failed to read ticks after %v: %w", edge, err)
		} else if count == 0 {
			break
		}
		next := QuoteKey(&ticks[0])
		if next-edge >= cell {
			if last, err := readLast(database, QuoteKey, anchor, edge-1); err != nil {
				return target, least, err
			} else if next-last >= least {
				target = append(target, QuoteGap{Start: last, End: next})
			}
			for len(target)-first > MaxQuoteGaps && least <= math.MaxUint64/4 {
				least *= 2
				target = target[:first+len(slices.DeleteFunc(target[first:], func(gap QuoteGap) bool {
					return gap.End-gap.Start < least
				}))]
			}
		}
		anchor = next
	}
	return target, least, nil
}

// NOTE: The greatest key of the range low..high; a record with the key `low` exists.
func readLast[T any](database series.Database, keyFunc func(record *T) uint64, low,
	high uint64) (uint64, error) {
	var records [1]T
	target := series.MakeSlice(records[:])
	for low < high {
		middle := high - (high-low)/2
		if count, err := database.Read(middle, target); err != nil {
			return 0, fmt.Errorf("failed to read records after %v: %w", middle, err)
		} else if key := keyFunc(&records[0]); count == 0 || key > high {
			high = middle - 1
		} else {
			low = key
		}
	}
	return low, nil
}
