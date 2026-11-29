package desk

import (
	"fmt"
	"math"

	"orion.io/tools/metabox/pkg/catalog"
	"orion.io/tools/metabox/pkg/market/bars"
	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
	"orion.io/tools/metabox/pkg/market/quote"
)

// NOTE: A stream replays one symbol of the test data as ticks in time order. Candles are
// NOTE: played as four ticks: open, the two extremes and close, the ask is the bid plus the spread.
// NOTE: The replay starts at the first record not older than `from` (milliseconds).
type stream struct {
	library   Library
	provider  string
	source    string
	name      string
	data      quote.Data
	timeframe string
	period    int64
	point     float64
	ticks     []quote.Tick
	rates     []quote.MqlRate
	count     int
	offset    int
	next      uint64
	phase     int
	bid       float64
	ask       float64
	time      int64
	current   types.MqlTick
	loaded    bool
	finished  bool
	open      float64
	high      float64
	low       float64
	received  uint64
}

type feed struct {
	streams []stream
}

const (
	TickChunk          = 4096
	RateChunk          = 1024
	CandlePhases       = 4
	DefaultSpread      = 10
	MicrosecondsInUnit = 1000
	MillisecondsInUnit = 1000
)

func makeStream(library Library, provider, source string, info catalog.SymbolInfo,
	from int64) (stream, error) {
	result := stream{library: library, provider: provider, source: source, data: info.Data,
		timeframe: info.Timeframe, period: 60}
	if info.Data == quote.DataCandles {
		if seconds, err := bars.Parse(info.Timeframe); err == nil {
			result.period = seconds
		}
		result.rates = make([]quote.MqlRate, RateChunk)
		result.next = uint64((from + MillisecondsInUnit - 1) / MillisecondsInUnit)
	} else {
		result.ticks = make([]quote.Tick, TickChunk)
		result.next = uint64(from) * MicrosecondsInUnit
	}
	if err := result.fill(); err != nil {
		return stream{}, err
	}
	return result, nil
}

func (self *stream) digits() int {
	if self.data == quote.DataCandles {
		return rateDigits(self.rates[:self.count])
	}
	return tickDigits(self.ticks[:self.count])
}

func (self *stream) fill() error {
	var err error
	if self.offset = 0; self.data == quote.DataCandles {
		if self.count, err = self.library.ReadRates(catalog.KindTest, self.provider, self.source,
			self.next, self.rates); self.count != 0 {
			self.next = uint64(self.rates[self.count-1].Time) + 1
		}
	} else if self.count, err = self.library.ReadQuotes(catalog.KindTest, self.provider,
		self.source, self.next, self.ticks); self.count != 0 {
		self.next = catalog.QuoteKey(&self.ticks[self.count-1]) + 1
	}
	if err != nil {
		self.count, self.finished = 0, true
		return fmt.Errorf("failed to read test data '%v/%v': %w", self.provider, self.source, err)
	}
	self.finished = self.count == 0
	return nil
}

func (self *stream) load() error {
	for !self.loaded && !self.finished {
		if self.offset == self.count {
			if err := self.fill(); err != nil {
				return err
			}
		} else if self.data == quote.DataCandles {
			self.loadRate()
		} else {
			self.loadTick()
		}
	}
	return nil
}

func (self *stream) loadTick() {
	tick := &self.ticks[self.offset]
	self.offset++
	bid, ask := float64(tick.Price.Bid), float64(tick.Price.Ask)
	if bid <= 0 {
		bid = self.bid
	}
	if ask <= 0 {
		ask = self.ask
	}
	if bid <= 0 {
		bid = ask
	}
	if ask < bid {
		ask = bid
	}
	if bid <= 0 || math.IsNaN(bid) || math.IsInf(ask, 0) {
		return
	}
	self.set(int64(catalog.QuoteKey(tick)/MicrosecondsInUnit), bid, ask)
}

func (self *stream) loadRate() {
	rate := &self.rates[self.offset]
	phase := self.phase
	if self.phase++; self.phase == CandlePhases {
		self.phase = 0
		self.offset++
	}
	prices := [CandlePhases]quote.Double{rate.Open, rate.High, rate.Low, rate.Close}
	if rate.Close >= rate.Open {
		prices[1], prices[2] = rate.Low, rate.High
	}
	bid := float64(prices[phase])
	if bid <= 0 || math.IsNaN(bid) || math.IsInf(bid, 0) {
		return
	}
	spread := float64(rate.Spread)
	if spread <= 0 {
		spread = DefaultSpread
	}
	shift := self.period * MillisecondsInUnit * int64(phase) / CandlePhases
	if phase == CandlePhases-1 {
		shift = self.period*MillisecondsInUnit - 1
	}
	self.set(int64(rate.Time)*MillisecondsInUnit+shift, bid, bid+spread*self.point)
}

func (self *stream) set(time int64, bid, ask float64) {
	self.bid, self.ask, self.time = bid, ask, max(time, self.time)
	self.current = types.MqlTick{Time: types.Datetime(self.time / MillisecondsInUnit),
		Bid: types.Double(bid), Ask: types.Double(ask), TimeMsc: types.Long(self.time),
		Flags: types.Uint(types.TickFlagBid | types.TickFlagAsk)}
	self.loaded = true
}

func (self *stream) consume() {
	if self.loaded = false; self.received == 0 {
		self.open, self.high, self.low = self.bid, self.bid, self.bid
	}
	self.high, self.low = max(self.high, self.bid), min(self.low, self.bid)
	self.received++
}

func (self *feed) peek() (int, error) {
	result := -1
	for index := range self.streams {
		stream := &self.streams[index]
		if err := stream.load(); err != nil {
			return -1, err
		} else if stream.loaded && (result < 0 || stream.time < self.streams[result].time) {
			result = index
		}
	}
	return result, nil
}

func (self *feed) find(name string) int {
	for index := range self.streams {
		if self.streams[index].name == name {
			return index
		}
	}
	return -1
}
