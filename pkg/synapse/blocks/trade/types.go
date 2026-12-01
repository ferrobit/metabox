package trade

import (
	"encoding"
	"errors"
	"fmt"
	"math"

	"orion.io/tools/metabox/pkg/market/providers/mt5"
	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
	"orion.io/tools/metabox/pkg/robots/robot"
	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Position is the position of the robot on its symbol after the trades of the run: Side is 1
// for a buy, -1 for a sell and 0 when the robot holds nothing.
type Position struct {
	Ticket uint64
	Side   synapse.Int
	Volume synapse.Double
	Open   synapse.Double
	Sl     synapse.Double
	Tp     synapse.Double
}

type Entry int
type Exit int
type Again int

type broker struct {
	api     mt5.API
	journal robot.Journal
	symbol  string
	magic   types.Ulong
	point   types.Double
	scale   float64
	digits  int
	level   types.Double
	request types.MqlTradeRequest
	result  types.MqlTradeResult
}

const (
	Comment        = "synapse"
	TrailStepShare = 10
)

// NOTE: What Swing does when the price leaves the band of the noise: goes with the price or against
// NOTE: it.
const (
	EntryBreakout Entry = iota
	EntryReturn
)

// NOTE: A stop loss or a take profit of Swing: there is none, it stays where it was put, or it
// NOTE: follows the price.
const (
	ExitNone Exit = iota
	ExitFixed
	ExitTrailing
)

// NOTE: When Swing trades again after its position was closed by a stop: after the price has come
// NOTE: back inside the band, only on the other side of the band, or at once.
const (
	AgainInside Again = iota
	AgainOpposite
	AgainNow
)

var (
	_ synapse.Chooser          = EntryBreakout
	_ encoding.TextMarshaler   = EntryBreakout
	_ encoding.TextUnmarshaler = new(Entry)
	_ synapse.Chooser          = ExitNone
	_ encoding.TextMarshaler   = ExitNone
	_ encoding.TextUnmarshaler = new(Exit)
	_ synapse.Chooser          = AgainInside
	_ encoding.TextMarshaler   = AgainInside
	_ encoding.TextUnmarshaler = new(Again)
)

func makeBroker(init *synapse.Init) (broker, error) {
	if init == nil || init.API == nil {
		return broker{}, errors.New("unexpected <nil> terminal")
	}
	result := broker{api: init.API, journal: init.Settings.Journal, symbol: init.Settings.Symbol,
		magic: init.Settings.Magic}
	if result.journal == nil {
		result.journal = robot.NilJournal{}
	}
	result.point = result.api.SymbolInfoDouble(result.symbol, types.SymbolPoint)
	result.digits = int(result.api.SymbolInfoInteger(result.symbol, types.SymbolDigits))
	result.scale = math.Pow10(result.digits)
	result.level = types.Double(result.api.SymbolInfoInteger(result.symbol,
		types.SymbolTradeStopsLevel))
	if result.point <= 0 {
		return broker{}, fmt.Errorf("symbol %v is not available", result.symbol)
	}
	return result, nil
}

// NOTE: sizing rounds the lots to the volume step of the symbol within its limits and picks the
// NOTE: filling of the orders that the symbol allows.
func (self *broker) sizing(lots types.Double) (types.Double, types.EnumOrderTypeFilling, error) {
	api, symbol := self.api, self.symbol
	minimum := api.SymbolInfoDouble(symbol, types.SymbolVolumeMin)
	maximum := api.SymbolInfoDouble(symbol, types.SymbolVolumeMax)
	step := api.SymbolInfoDouble(symbol, types.SymbolVolumeStep)
	modes := types.EnumSymbolFillingFlags(api.SymbolInfoInteger(symbol, types.SymbolFillingMode))
	if step <= 0 || minimum <= 0 || maximum < minimum {
		return 0, 0, fmt.Errorf("symbol %v is not available", symbol)
	}
	volume := types.Double(math.Round(float64(lots/step))) * step
	volume = min(max(volume, minimum), maximum)
	switch {
	case modes&types.SymbolFillingFok != 0:
		return volume, types.OrderFillingFok, nil
	case modes&types.SymbolFillingIoc != 0:
		return volume, types.OrderFillingIoc, nil
	}
	return volume, types.OrderFillingReturn, nil
}

func (self *broker) position() (Position, bool) {
	for index := range self.api.PositionsTotal() {
		ticket := self.api.PositionGetTicket(index)
		if ticket == 0 || self.api.PositionGetString(types.PositionSymbol) != self.symbol ||
			types.Ulong(self.api.PositionGetInteger(types.PositionMagic)) != self.magic {
			continue
		}
		result := Position{Ticket: uint64(ticket), Side: -1,
			Volume: self.api.PositionGetDouble(types.PositionVolume),
			Open:   self.api.PositionGetDouble(types.PositionPriceOpen),
			Sl:     self.api.PositionGetDouble(types.PositionSl),
			Tp:     self.api.PositionGetDouble(types.PositionTp)}
		if types.EnumPositionType(self.api.PositionGetInteger(types.PositionType)) ==
			types.PositionTypeBuy {
			result.Side = 1
		}
		return result, true
	}
	return Position{}, false
}

func (self *broker) send() bool {
	self.result = types.MqlTradeResult{}
	if self.api.OrderSend(&self.request, &self.result) &&
		(self.result.Retcode == types.Uint(types.TradeRetcodeDone) ||
			self.result.Retcode == types.Uint(types.TradeRetcodeDonePartial) ||
			self.result.Retcode == types.Uint(types.TradeRetcodePlaced)) {
		return true
	}
	self.journal.Record(robot.LevelError, fmt.Sprintf("order rejected: %v (retcode %v, error %v)",
		self.result.Comment, self.result.Retcode, self.api.GetLastError()))
	return false
}

func (self *broker) normalize(price types.Double) types.Double {
	return types.Double(math.Round(float64(price)*self.scale) / self.scale)
}

func (self *broker) pick(price, fallback types.Double) types.Double {
	if price > 0 {
		return price
	}
	return fallback
}

func (self *broker) format(price types.Double) string {
	return fmt.Sprintf("%.*f", self.digits, float64(price))
}

func (self Entry) Choices() []string {
	return []string{"breakout", "return"}
}

func (self Entry) MarshalText() ([]byte, error) {
	if data, err := synapse.MarshalChoice(self.Choices(), int(self)); err != nil {
		return nil, fmt.Errorf("failed to encode entry: %w", err)
	} else {
		return data, nil
	}
}

func (self *Entry) UnmarshalText(text []byte) error {
	if index, err := synapse.UnmarshalChoice(self.Choices(), text); err != nil {
		return fmt.Errorf("failed to decode entry: %w", err)
	} else {
		*self = Entry(index)
		return nil
	}
}

func (self Exit) Choices() []string {
	return []string{"none", "fixed", "trailing"}
}

func (self Exit) MarshalText() ([]byte, error) {
	if data, err := synapse.MarshalChoice(self.Choices(), int(self)); err != nil {
		return nil, fmt.Errorf("failed to encode exit: %w", err)
	} else {
		return data, nil
	}
}

func (self *Exit) UnmarshalText(text []byte) error {
	if index, err := synapse.UnmarshalChoice(self.Choices(), text); err != nil {
		return fmt.Errorf("failed to decode exit: %w", err)
	} else {
		*self = Exit(index)
		return nil
	}
}

func (self Again) Choices() []string {
	return []string{"inside", "opposite", "now"}
}

func (self Again) MarshalText() ([]byte, error) {
	if data, err := synapse.MarshalChoice(self.Choices(), int(self)); err != nil {
		return nil, fmt.Errorf("failed to encode entry after a stop: %w", err)
	} else {
		return data, nil
	}
}

func (self *Again) UnmarshalText(text []byte) error {
	if index, err := synapse.UnmarshalChoice(self.Choices(), text); err != nil {
		return fmt.Errorf("failed to decode entry after a stop: %w", err)
	} else {
		*self = Again(index)
		return nil
	}
}
