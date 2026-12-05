package desk

import (
	"fmt"
	"hash/fnv"
	"math"
	"slices"
	"sort"
	"sync"
	"time"

	"orion.io/tools/metabox/pkg/catalog"
	"orion.io/tools/metabox/pkg/market/bars"
	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/market/synthetic"
)

// NOTE: DemoSymbol is a symbol a demo terminal makes ticks for: its price at the origin, its
// NOTE: digits and its usual spread in points.
type DemoSymbol struct {
	Name   string
	Price  float64
	Digits int
	Spread int
}

// NOTE: generated is the library of a demo terminal: its ticks are not read from test data but
// NOTE: made by the generator of synthetic ticks from the origin of the terminal on, the same
// NOTE: ticks every time. Every symbol keeps marks of the generator on its way, so a read from
// NOTE: any moment starts near it, and a few readers, so the replay and a chart do not push
// NOTE: each other back to a mark.
type generated struct {
	mutex   sync.Mutex
	origin  int64
	sources []*generatedSource
}

type generatedSource struct {
	name    string
	marks   []generatedMark
	readers [GeneratedReaders]generatedReader
	clock   uint64
}

type generatedMark struct {
	last      uint64
	count     uint64
	generator *synthetic.Generator
}

type generatedReader struct {
	last      uint64
	count     uint64
	used      uint64
	generator *synthetic.Generator
}

const (
	DemoProvider      = "demo"
	DemoHistory       = 24 * 60 * 60 * MillisecondsInUnit
	DemoHorizon       = 7 * 24 * 60 * 60 * MillisecondsInUnit
	DemoRate          = 3
	DemoPull          = 0.01
	DemoVolatility    = 1.0 / 192000
	MinDemoVolatility = 0.3
	MaxDemoVolatility = 12
	GeneratedReaders  = 4
	GeneratedMarks    = 1 << 16
)

var demoSymbols = []DemoSymbol{{Name: "EURUSD", Price: 1.08412, Digits: 5, Spread: 8},
	{Name: "GBPUSD", Price: 1.26735, Digits: 5, Spread: 11},
	{Name: "USDJPY", Price: 151.284, Digits: 3, Spread: 9},
	{Name: "AUDUSD", Price: 0.6512, Digits: 5, Spread: 9},
	{Name: "USDCHF", Price: 0.88245, Digits: 5, Spread: 12},
	{Name: "USDCAD", Price: 1.3987, Digits: 5, Spread: 13},
	{Name: "EURJPY", Price: 164.015, Digits: 3, Spread: 14},
	{Name: "GBPJPY", Price: 191.73, Digits: 3, Spread: 19},
	{Name: "XAUUSD", Price: 2643.85, Digits: 2, Spread: 22},
	{Name: "XAGUSD", Price: 30.412, Digits: 3, Spread: 25},
	{Name: "US500", Price: 5987.4, Digits: 1, Spread: 5},
	{Name: "GER40", Price: 19312.5, Digits: 1, Spread: 12},
	{Name: "BRENT", Price: 72.84, Digits: 3, Spread: 30}}

// NOTE: The terminals of the demo mode: the desk gets them when the demo mode is switched on. They
// NOTE: keep the ids of the MetaTrader terminals of the demo of the web page.
var demoTerminals = []Settings{{ID: "mt5-main", Kind: KindDemo, Name: "MT5 Main",
	Balance: 25000, Currency: "USD", Leverage: 100, Sources: []Source{{Provider: DemoProvider,
		Symbols: []string{"EURUSD", "GBPUSD", "USDJPY", "AUDUSD", "USDCHF", "USDCAD", "XAUUSD",
			"XAGUSD", "US500", "GER40"}}},
	Robots: []Robot{{Program: "ma-cross", Symbol: "EURUSD", Timeframe: "M1"},
		{Program: "minimax", Symbol: "GBPUSD", Timeframe: "M1"}}},
	{ID: "mt5-hedge", Kind: KindDemo, Name: "MT5 Hedge", Balance: 12400, Currency: "USD", Leverage: 30,
		Hedging: true, Sources: []Source{{Provider: DemoProvider,
			Symbols: []string{"EURUSD", "USDJPY", "EURJPY", "GBPJPY", "XAUUSD", "BRENT"}}},
		Robots: []Robot{{Program: "standard:ma-cross", Symbol: "EURJPY", Timeframe: "M1"}}}}

var _ Library = &generated{}

func DemoSymbols() []DemoSymbol {
	return slices.Clone(demoSymbols)
}

func demoNames() []string {
	result := make([]string, len(demoSymbols))
	for index, symbol := range demoSymbols {
		result[index] = symbol.Name
	}
	return result
}

func makeGenerated(origin int64) *generated {
	return &generated{origin: origin}
}

// NOTE: demoOptions gives the generator of a symbol: about two ticks a second, fewer at night, a
// NOTE: day moves the price by about 0.7 percent, the pull to the first price keeps it within a few
// NOTE: percent for weeks, no pause at the weekend. The seed comes from the origin and the name,
// NOTE: so another demo terminal gets another market.
func demoOptions(symbol DemoSymbol, origin int64) synthetic.Options {
	hash := fnv.New64a()
	_, _ = hash.Write([]byte(symbol.Name))
	result := synthetic.DefaultOptions()
	result.Seed, result.Start = hash.Sum64()^uint64(origin), time.UnixMilli(origin).UTC()
	result.Price, result.Digits, result.Rate, result.Nonstop = symbol.Price, symbol.Digits,
		DemoRate, true
	result.Pull = DemoPull
	result.Volatility = min(max(symbol.Price*math.Pow10(symbol.Digits)*DemoVolatility,
		MinDemoVolatility), MaxDemoVolatility)
	result.Spread, result.Rollover, result.MaxSpread = symbol.Spread, 2*symbol.Spread,
		4*symbol.Spread
	return result
}

func (self *generated) Providers(kind string) ([]catalog.Provider, error) {
	if kind != catalog.KindTest {
		return nil, fmt.Errorf("%w: demo data is not '%v' data", ErrInvalid, kind)
	}
	return []catalog.Provider{{Name: DemoProvider, Symbols: demoNames()}}, nil
}

func (self *generated) SymbolInfo(kind, provider, symbol string) (catalog.SymbolInfo, error) {
	if _, err := self.source(kind, provider, symbol); err != nil {
		return catalog.SymbolInfo{}, err
	}
	return catalog.SymbolInfo{Name: symbol, Data: quote.DataTicks, Intervals: bars.Timeframes(),
		First: uint64(self.origin) * MicrosecondsInUnit}, nil
}

// NOTE: ReadQuotes never runs out of ticks: only a moment further than DemoHorizon from now
// NOTE: has none, so nobody can make the generator work through years.
func (self *generated) ReadQuotes(kind, provider, symbol string, from uint64,
	target []quote.Tick) (int, error) {
	source, err := self.source(kind, provider, symbol)
	if err != nil {
		return 0, err
	}
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if from > uint64(max(time.Now().UnixMilli()+DemoHorizon, self.origin))*MicrosecondsInUnit {
		return 0, nil
	}
	reader, result := source.reader(from), 0
	for result < len(target) {
		if tick := &target[result]; reader.next(source, tick) >= from {
			result++
		}
	}
	return result, nil
}

func (self *generated) ReadRates(kind, provider, symbol string, from uint64,
	target []quote.MqlRate) (int, error) {
	return 0, fmt.Errorf("%w: demo symbol '%v' has ticks, not candles", ErrInvalid, symbol)
}

func (self *generated) source(kind, provider, symbol string) (*generatedSource, error) {
	if kind != catalog.KindTest || provider != DemoProvider {
		return nil, fmt.Errorf("%w: unknown test data provider '%v'", ErrInvalid, provider)
	}
	index := slices.IndexFunc(demoSymbols, func(other DemoSymbol) bool {
		return other.Name == symbol
	})
	if index < 0 {
		return nil, fmt.Errorf("%w: demo data has no symbol '%v'", ErrInvalid, symbol)
	}
	self.mutex.Lock()
	defer self.mutex.Unlock()
	for _, source := range self.sources {
		if source.name == symbol {
			return source, nil
		}
	}
	generator, err := synthetic.NewGenerator(demoOptions(demoSymbols[index], self.origin))
	if err != nil {
		return nil, fmt.Errorf("failed to make ticks of '%v': %w", symbol, err)
	}
	result := &generatedSource{name: symbol, marks: []generatedMark{{generator: generator}}}
	self.sources = append(self.sources, result)
	return result, nil
}

// NOTE: reader gives the reader that stands nearest before `from`: a reader that is there
// NOTE: already, or the reader used least long ago put at the last mark before `from`.
func (self *generatedSource) reader(from uint64) *generatedReader {
	best, oldest := -1, 0
	for index := range self.readers {
		reader := &self.readers[index]
		if reader.generator != nil && reader.last < from &&
			(best < 0 || reader.last > self.readers[best].last) {
			best = index
		}
		if reader.used < self.readers[oldest].used {
			oldest = index
		}
	}
	mark := &self.marks[max(sort.Search(len(self.marks), func(index int) bool {
		return self.marks[index].last >= from
	})-1, 0)]
	if best < 0 || self.readers[best].last < mark.last {
		best = oldest
		self.readers[best] = generatedReader{last: mark.last, count: mark.count,
			generator: mark.generator.Clone()}
	}
	self.clock++
	self.readers[best].used = self.clock
	return &self.readers[best]
}

func (self *generatedReader) next(source *generatedSource, tick *quote.Tick) uint64 {
	if self.count == uint64(len(source.marks))*GeneratedMarks {
		source.marks = append(source.marks, generatedMark{last: self.last, count: self.count,
			generator: self.generator.Clone()})
	}
	self.generator.Next(tick)
	self.last, self.count = catalog.QuoteKey(tick), self.count+1
	return self.last
}
