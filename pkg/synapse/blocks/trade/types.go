package trade

import (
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
