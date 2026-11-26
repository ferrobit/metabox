package order

import (
	"errors"
	"fmt"
)

type State Int
type Reason Int

type Record struct {
	Ticket       Ulong
	Magic        Ulong
	Sync         Ulong
	Time         Long
	TimeClose    Long
	Volume       Double
	PriceOpen    Double
	PriceClose   Double
	StopLoss     Double
	TakeProfit   Double
	Profit       Double
	Swap         Double
	Commission   Double
	TrailingStop Double
	TrailingStep Double
	TrailingTake Double
	Extreme      Double
	Type         EnumOrderType
	State        State
	Reason       Reason
	_            [4]byte
	Symbol       [TextSize]byte
	Comment      [TextSize]byte
	Label        [LabelSize]byte
}

type Closing struct {
	Deal Ulong
	Record
}

type Request struct {
	Type         EnumOrderType
	Volume       Double
	StopLoss     Double
	TakeProfit   Double
	TrailingStop Double
	TrailingStep Double
	TrailingTake Double
	Magic        Ulong
	Comment      string
	Label        string
}

type Position struct {
	record  Record
	symbol  string
	comment string
	label   string
	manager *Manager
	book    *book
}

const (
	StatePending State = iota
	StateOpen
	StateClosed
)

const (
	ReasonNone Reason = iota
	ReasonClient
	ReasonStopLoss
	ReasonTakeProfit
	ReasonStopOut
	ReasonServer
)

const (
	TextSize  = 32
	LabelSize = 64
)

func setText(target []byte, source string) error {
	if len(source) >= len(target) {
		return fmt.Errorf("text '%v' is too long (%v)", source, len(source))
	}
	clear(target)
	copy(target, source)
	return nil
}

func getText(source []byte) string {
	length := 0
	for length < len(source) && source[length] != 0 {
		length++
	}
	return string(source[:length])
}

func (self *Position) Ticket() Ulong {
	return self.record.Ticket
}

func (self *Position) Symbol() string {
	return self.symbol
}

func (self *Position) Comment() string {
	return self.comment
}

func (self *Position) Label() string {
	return self.label
}

func (self *Position) Type() EnumOrderType {
	return self.record.Type
}

func (self *Position) State() State {
	return self.record.State
}

func (self *Position) Reason() Reason {
	return self.record.Reason
}

func (self *Position) Magic() Ulong {
	return self.record.Magic
}

func (self *Position) Time() Long {
	return self.record.Time
}

func (self *Position) TimeClose() Long {
	return self.record.TimeClose
}

func (self *Position) Volume() Double {
	return self.record.Volume
}

func (self *Position) PriceOpen() Double {
	return self.record.PriceOpen
}

func (self *Position) PriceClose() Double {
	return self.record.PriceClose
}

func (self *Position) PriceCurrent() Double {
	return self.book.closePrice(self.record.Type)
}

func (self *Position) StopLoss() Double {
	return self.record.StopLoss
}

func (self *Position) TakeProfit() Double {
	return self.record.TakeProfit
}

func (self *Position) Swap() Double {
	return self.record.Swap
}

func (self *Position) Commission() Double {
	return self.record.Commission
}

func (self *Position) Record() Record {
	return self.record
}

func (self *Position) Profit() Double {
	if self.record.State != StateOpen {
		return self.record.Profit
	}
	return self.manager.profit(self, self.PriceCurrent())
}

func (self *Position) Modify(stopLoss, takeProfit Double) error {
	if err := self.check(); err != nil {
		return fmt.Errorf("failed to modify position '%v': %w", self.record.Ticket, err)
	}
	stopLoss, takeProfit = self.book.normalize(stopLoss), self.book.normalize(takeProfit)
	if err := self.book.checkStops(self.record.Type, stopLoss, takeProfit); err != nil {
		return fmt.Errorf("failed to modify position '%v': %w", self.record.Ticket, err)
	}
	self.record.StopLoss, self.record.TakeProfit, self.record.Extreme = stopLoss, takeProfit, 0
	self.manager.dirty = true
	return nil
}

func (self *Position) SetStopLoss(stopLoss Double) error {
	return self.Modify(stopLoss, self.record.TakeProfit)
}

func (self *Position) SetTakeProfit(takeProfit Double) error {
	return self.Modify(self.record.StopLoss, takeProfit)
}

func (self *Position) SetTrailingStop(distance, step Double) error {
	if err := self.check(); err != nil {
		return fmt.Errorf("failed to set trailing stop of '%v': %w", self.record.Ticket, err)
	} else if distance < 0 || step < 0 {
		return fmt.Errorf("invalid trailing stop (%v, %v)", distance, step)
	}
	self.record.TrailingStop, self.record.TrailingStep = distance, step
	self.manager.dirty = true
	return nil
}

func (self *Position) SetTrailingTakeProfit(callback Double) error {
	if err := self.check(); err != nil {
		return fmt.Errorf("failed to set trailing take profit of '%v': %w", self.record.Ticket,
			err)
	} else if callback < 0 {
		return fmt.Errorf("invalid trailing take profit (%v)", callback)
	}
	self.record.TrailingTake, self.record.Extreme = callback, 0
	self.manager.dirty = true
	return nil
}

func (self *Position) Close() error {
	if err := self.check(); err != nil {
		return fmt.Errorf("failed to close position '%v': %w", self.record.Ticket, err)
	}
	return self.manager.close(self, self.record.Volume, self.PriceCurrent(), ReasonClient)
}

func (self *Position) ClosePartial(volume Double) error {
	if err := self.check(); err != nil {
		return fmt.Errorf("failed to close position '%v': %w", self.record.Ticket, err)
	} else if err = self.book.checkVolume(volume); err != nil {
		return fmt.Errorf("failed to close position '%v': %w", self.record.Ticket, err)
	}
	return self.manager.close(self, min(volume, self.record.Volume), self.PriceCurrent(),
		ReasonClient)
}

func (self *Position) check() error {
	if self.record.State == StateClosed {
		return errors.New("position is closed")
	}
	return nil
}

func (self *Position) sign() Double {
	if self.record.Type == OrderTypeBuy {
		return 1
	}
	return -1
}

func (self *Position) track(tick *MqlTick) Reason {
	record, buy := &self.record, self.record.Type == OrderTypeBuy
	price := tick.Bid
	if !buy {
		price = tick.Ask
	}
	if record.TrailingStop > 0 {
		if stop := price - self.sign()*record.TrailingStop; record.StopLoss == 0 ||
			buy && stop >= record.StopLoss+record.TrailingStep ||
			!buy && stop <= record.StopLoss-record.TrailingStep {
			record.StopLoss = self.book.normalize(stop)
			self.manager.dirty = true
		}
	}
	if record.StopLoss != 0 && (buy && price <= record.StopLoss ||
		!buy && price >= record.StopLoss) {
		return ReasonStopLoss
	} else if record.TakeProfit == 0 {
		return ReasonNone
	} else if record.TrailingTake <= 0 {
		if buy && price >= record.TakeProfit || !buy && price <= record.TakeProfit {
			return ReasonTakeProfit
		}
		return ReasonNone
	} else if record.Extreme == 0 && (buy && price >= record.TakeProfit ||
		!buy && price <= record.TakeProfit) {
		record.Extreme = price
		self.manager.dirty = true
	} else if record.Extreme != 0 && (buy && price > record.Extreme ||
		!buy && price < record.Extreme) {
		record.Extreme = price
		self.manager.dirty = true
	} else if record.Extreme != 0 && (buy && price <= record.Extreme-record.TrailingTake ||
		!buy && price >= record.Extreme+record.TrailingTake) {
		return ReasonTakeProfit
	}
	return ReasonNone
}
