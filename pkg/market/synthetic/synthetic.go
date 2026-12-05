package synthetic

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"time"

	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/utils"
)

type Options struct {
	Seed       uint64
	Start      time.Time
	Price      float64
	Digits     int
	Rate       float64
	Branching  float64
	Decay      float64
	Volatility float64
	Spread     int
	MaxSpread  int
	Rollover   int
	Pull       float64
	Nonstop    bool
}

type Generator struct {
	options    Options
	source     *rand.PCG
	random     *rand.Rand
	scale      float64
	base       float64
	jump       float64
	time       float64
	last       uint64
	excitation float64
	anchor     int64
	bid        int64
	spread     int64
	level      float64
	sigma      float64
	move       int64
	hour       int
	tick       quote.Tick
}

const (
	MicrosecondsPerSecond = 1e6
	SecondsPerHour        = 3600
	SecondsPerDay         = 24 * SecondsPerHour
	SecondsPerWeek        = 7 * SecondsPerDay
	WeekClose             = 5*SecondsPerDay + 21*SecondsPerHour + 58*60
	WeekOpen              = 7*SecondsPerDay + 21*SecondsPerHour + 5*60
	MondayOffset          = 3 * SecondsPerDay
	BidShare              = 0.45
	AskShare              = 0.9
	BounceShare           = 0.35
	VolatilityMemory      = 0.9995
	VolatilityNoise       = 0.04
	MinVolatility         = 0.2
	MaxVolatility         = 12
	SpreadReturn          = 0.3
	SpreadBand            = 4
	AnchorPull            = 0.02
	MaxDigits             = 8
)

var activity = [24]float64{0.35, 0.35, 0.4, 0.4, 0.35, 0.35, 0.45, 0.8, 1.1, 1.0, 0.9, 0.85,
	0.95, 1.25, 1.4, 1.2, 1.0, 0.7, 0.5, 0.45, 0.35, 0.15, 0.2, 0.3}

func DefaultOptions() Options {
	return Options{Seed: 20240102, Start: time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC),
		Price: 1.1, Digits: 5, Rate: 3, Branching: 0.85, Decay: 2, Volatility: 1, Spread: 2,
		MaxSpread: 40, Rollover: 15}
}

func NewGenerator(options Options) (*Generator, error) {
	result, err := makeGenerator(options)
	if err != nil {
		return nil, fmt.Errorf("synthetic.NewGenerator failed: %w", err)
	}
	return result, nil
}

func makeGenerator(options Options) (*Generator, error) {
	switch {
	case options.Digits < 0 || options.Digits > MaxDigits:
		return nil, fmt.Errorf("digits (%v) are out of range", options.Digits)
	case options.Price <= 0:
		return nil, fmt.Errorf("price (%v) is not positive", options.Price)
	case options.Rate <= 0 || options.Decay <= 0:
		return nil, errors.New("rate and decay must be positive")
	case options.Branching < 0 || options.Branching >= 1:
		return nil, fmt.Errorf("branching (%v) is out of range", options.Branching)
	case options.Volatility <= 0:
		return nil, fmt.Errorf("volatility (%v) is not positive", options.Volatility)
	case options.Pull < 0:
		return nil, fmt.Errorf("pull (%v) is negative", options.Pull)
	case options.Spread < 0 || options.MaxSpread < options.Spread ||
		options.Rollover < options.Spread || options.Rollover > options.MaxSpread:
		return nil, errors.New("spreads must satisfy 0 <= spread <= rollover <= max spread")
	}
	source := rand.NewPCG(options.Seed, options.Seed)
	result := &Generator{options: options, source: source, random: rand.New(source),
		scale: math.Pow10(options.Digits)}
	result.base = options.Rate * (1 - options.Branching)
	result.jump = options.Branching * options.Decay
	result.Reset()
	return result, nil
}

// NOTE: Clone gives a generator that goes on from the same place as this one on its own.
func (self *Generator) Clone() *Generator {
	source := *self.source
	result := *self
	result.source, result.random = &source, rand.New(&source)
	return &result
}

func (self *Generator) Reset() {
	self.source.Seed(self.options.Seed, self.options.Seed)
	self.time = float64(self.options.Start.UnixMicro()) / MicrosecondsPerSecond
	self.last, self.excitation, self.move = 0, 0, 0
	self.anchor = int64(math.Round(self.options.Price * self.scale))
	self.bid, self.spread = self.anchor, int64(self.options.Spread)
	self.level, self.sigma = math.Log(self.options.Volatility), self.options.Volatility
	self.skipWeekend()
}

func (self *Generator) Next(tick *quote.Tick) {
	self.advance()
	key := uint64(self.time*1000) * 1000
	if key <= self.last {
		key = self.last + 1
	}
	self.last = key
	self.step()
	tick.Time = quote.NewTime(key, 0)
	tick.Price.Bid = quote.Double(float64(self.bid) / self.scale)
	tick.Price.Ask = quote.Double(float64(self.bid+self.spread) / self.scale)
}

func (self *Generator) Fill(index int, record []byte) {
	if index == 0 {
		self.Reset()
	}
	self.Next(&self.tick)
	copy(record, utils.MakeSlice(&self.tick))
}

func (self *Generator) advance() {
	for {
		hour := int(int64(self.time) % SecondsPerDay / SecondsPerHour)
		bound := self.base*max(activity[hour], activity[(hour+1)%24]) + self.excitation
		delta := self.random.ExpFloat64() / bound
		self.time += delta
		self.excitation *= math.Exp(-self.options.Decay * delta)
		if self.skipWeekend() {
			continue
		}
		self.hour = int(int64(self.time) % SecondsPerDay / SecondsPerHour)
		intensity := self.base*activity[self.hour] + self.excitation
		if self.random.Float64()*bound <= intensity {
			self.excitation += self.jump
			return
		}
	}
}

func (self *Generator) skipWeekend() bool {
	week := (int64(self.time) - MondayOffset) % SecondsPerWeek
	if self.options.Nonstop || week < WeekClose {
		return false
	}
	self.time += float64(WeekOpen - week)
	self.excitation = 0
	return true
}

func (self *Generator) step() {
	self.level = VolatilityMemory*self.level + (1-VolatilityMemory)*math.Log(self.options.Volatility) +
		VolatilityNoise*self.random.NormFloat64()
	self.sigma = min(max(math.Exp(self.level), MinVolatility), MaxVolatility)
	size := int64(math.Floor(self.random.ExpFloat64() * self.sigma))
	if size == 0 {
		size = 1
	}
	direction := int64(1)
	if self.move != 0 && self.random.Float64() < BounceShare {
		direction = -sign(self.move)
	} else if pull := self.pull(); self.random.Float64() < 0.5+min(max(pull, -0.25), 0.25) {
		direction = -1
	}
	move := direction * size
	switch choice := self.random.Float64(); {
	case choice < BidShare:
		self.bid += move
		self.spread -= move
	case choice < AskShare:
		self.spread += move
	default:
		self.bid += move
	}
	self.move = move
	self.settleSpread()
}

// NOTE: pull leans a move back to the first price: by default it grows with the distance in
// NOTE: points, with Pull it grows with the share of the price, the same for any digits.
func (self *Generator) pull() float64 {
	if self.options.Pull > 0 {
		return self.options.Pull * float64(self.bid-self.anchor) / float64(self.anchor)
	}
	return AnchorPull * float64(self.bid-self.anchor) / float64(self.anchor) * self.scale
}

func (self *Generator) settleSpread() {
	target := int64(self.options.Spread)
	if self.hour == 21 {
		target = int64(self.options.Rollover)
	}
	if self.spread != target && self.random.Float64() < SpreadReturn {
		if self.spread > target {
			self.spread--
		} else {
			self.spread++
		}
	}
	self.spread = min(max(self.spread, 0), target+SpreadBand, int64(self.options.MaxSpread))
}

func sign(value int64) int64 {
	if value < 0 {
		return -1
	}
	return 1
}
