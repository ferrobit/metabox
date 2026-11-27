package proxy

import (
	"fmt"

	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
)

type TradeRequest struct {
	Magic       Ulong
	Order       Ulong
	Symbol      Text
	Volume      Double
	Price       Double
	Stoplimit   Double
	Sl          Double
	Tp          Double
	Deviation   Ulong
	Expiration  Datetime
	Comment     Text
	Position    Ulong
	PositionBy  Ulong
	Action      types.EnumTradeRequestActions
	Type        types.EnumOrderType
	TypeFilling types.EnumOrderTypeFilling
	TypeTime    types.EnumOrderTypeTime
}

type TradeCheckResult struct {
	Balance     Double
	Equity      Double
	Profit      Double
	Margin      Double
	MarginFree  Double
	MarginLevel Double
	Comment     Text
	Retcode     Uint
	_           [4]byte
}

type TradeResult struct {
	Deal            Ulong
	Order           Ulong
	Volume          Double
	Price           Double
	Bid             Double
	Ask             Double
	Comment         Text
	Retcode         Uint
	RequestId       Uint
	RetcodeExternal Int
	_               [4]byte
}

type TradeTransaction struct {
	Deal           Ulong
	Order          Ulong
	Symbol         Text
	TimeExpiration Datetime
	Price          Double
	PriceTrigger   Double
	PriceSl        Double
	PriceTp        Double
	Volume         Double
	Position       Ulong
	PositionBy     Ulong
	Type           types.EnumTradeTransactionType
	OrderType      types.EnumOrderType
	OrderState     types.EnumOrderState
	DealType       types.EnumDealType
	TimeType       types.EnumOrderTypeTime
	_              [4]byte
}

type Tick struct {
	Time       Datetime
	Bid        Double
	Ask        Double
	Last       Double
	Volume     Ulong
	TimeMsc    Long
	VolumeReal Double
	Flags      Uint
	_          [4]byte
}

func TickLength(source *MqlTick) int {
	return 0
}

func TradeRequestLength(source *MqlTradeRequest) int {
	if source == nil {
		return 0
	}
	return len(source.Symbol) + len(source.Comment)
}

func TradeCheckResultLength(source *MqlTradeCheckResult) int {
	if source == nil {
		return 0
	}
	return len(source.Comment)
}

func TradeResultLength(source *MqlTradeResult) int {
	if source == nil {
		return 0
	}
	return len(source.Comment)
}

func TradeTransactionLength(source *MqlTradeTransaction) int {
	if source == nil {
		return 0
	}
	return len(source.Symbol)
}

func (self *TradeRequest) Store(writer *Writer, source *MqlTradeRequest) {
	if source == nil {
		return
	}
	self.Magic = source.Magic
	self.Order = source.Order
	self.Volume = source.Volume
	self.Price = source.Price
	self.Stoplimit = source.Stoplimit
	self.Sl = source.Sl
	self.Tp = source.Tp
	self.Deviation = source.Deviation
	self.Expiration = source.Expiration
	self.Position = source.Position
	self.PositionBy = source.PositionBy
	self.Action = source.Action
	self.Type = source.Type
	self.TypeFilling = source.TypeFilling
	self.TypeTime = source.TypeTime
	writer.Text(&self.Symbol, source.Symbol)
	writer.Text(&self.Comment, source.Comment)
}

func (self *TradeRequest) Load(reader *Reader, index int, target *MqlTradeRequest) error {
	var err error
	target.Magic = self.Magic
	target.Order = self.Order
	target.Volume = self.Volume
	target.Price = self.Price
	target.Stoplimit = self.Stoplimit
	target.Sl = self.Sl
	target.Tp = self.Tp
	target.Deviation = self.Deviation
	target.Expiration = self.Expiration
	target.Position = self.Position
	target.PositionBy = self.PositionBy
	target.Action = self.Action
	target.Type = self.Type
	target.TypeFilling = self.TypeFilling
	target.TypeTime = self.TypeTime
	if target.Symbol, err = reader.String(index, self.Symbol); err != nil {
		return fmt.Errorf("failed to load TradeRequest symbol: %w", err)
	} else if target.Comment, err = reader.String(index, self.Comment); err != nil {
		return fmt.Errorf("failed to load TradeRequest comment: %w", err)
	}
	return nil
}

func (self *TradeCheckResult) Store(writer *Writer, source *MqlTradeCheckResult) {
	if source == nil {
		return
	}
	self.Balance = source.Balance
	self.Equity = source.Equity
	self.Profit = source.Profit
	self.Margin = source.Margin
	self.MarginFree = source.MarginFree
	self.MarginLevel = source.MarginLevel
	self.Retcode = source.Retcode
	writer.Text(&self.Comment, source.Comment)
}

func (self *TradeCheckResult) Load(reader *Reader, index int, target *MqlTradeCheckResult) error {
	var err error
	target.Balance = self.Balance
	target.Equity = self.Equity
	target.Profit = self.Profit
	target.Margin = self.Margin
	target.MarginFree = self.MarginFree
	target.MarginLevel = self.MarginLevel
	target.Retcode = self.Retcode
	if target.Comment, err = reader.String(index, self.Comment); err != nil {
		return fmt.Errorf("failed to load TradeCheckResult comment: %w", err)
	}
	return nil
}

func (self *TradeResult) Store(writer *Writer, source *MqlTradeResult) {
	if source == nil {
		return
	}
	self.Deal = source.Deal
	self.Order = source.Order
	self.Volume = source.Volume
	self.Price = source.Price
	self.Bid = source.Bid
	self.Ask = source.Ask
	self.Retcode = source.Retcode
	self.RequestId = source.RequestId
	self.RetcodeExternal = source.RetcodeExternal
	writer.Text(&self.Comment, source.Comment)
}

func (self *TradeResult) Load(reader *Reader, index int, target *MqlTradeResult) error {
	var err error
	target.Deal = self.Deal
	target.Order = self.Order
	target.Volume = self.Volume
	target.Price = self.Price
	target.Bid = self.Bid
	target.Ask = self.Ask
	target.Retcode = self.Retcode
	target.RequestId = self.RequestId
	target.RetcodeExternal = self.RetcodeExternal
	if target.Comment, err = reader.String(index, self.Comment); err != nil {
		return fmt.Errorf("failed to load TradeResult comment: %w", err)
	}
	return nil
}

func (self *TradeTransaction) Store(writer *Writer, source *MqlTradeTransaction) {
	if source == nil {
		return
	}
	self.Deal = source.Deal
	self.Order = source.Order
	self.TimeExpiration = source.TimeExpiration
	self.Price = source.Price
	self.PriceTrigger = source.PriceTrigger
	self.PriceSl = source.PriceSl
	self.PriceTp = source.PriceTp
	self.Volume = source.Volume
	self.Position = source.Position
	self.PositionBy = source.PositionBy
	self.Type = source.Type
	self.OrderType = source.OrderType
	self.OrderState = source.OrderState
	self.DealType = source.DealType
	self.TimeType = source.TimeType
	writer.Text(&self.Symbol, source.Symbol)
}

func (self *TradeTransaction) Load(reader *Reader, index int, target *MqlTradeTransaction) error {
	var err error
	target.Deal = self.Deal
	target.Order = self.Order
	target.TimeExpiration = self.TimeExpiration
	target.Price = self.Price
	target.PriceTrigger = self.PriceTrigger
	target.PriceSl = self.PriceSl
	target.PriceTp = self.PriceTp
	target.Volume = self.Volume
	target.Position = self.Position
	target.PositionBy = self.PositionBy
	target.Type = self.Type
	target.OrderType = self.OrderType
	target.OrderState = self.OrderState
	target.DealType = self.DealType
	target.TimeType = self.TimeType
	if target.Symbol, err = reader.String(index, self.Symbol); err != nil {
		return fmt.Errorf("failed to load TradeTransaction symbol: %w", err)
	}
	return nil
}

func (self *Tick) Store(writer *Writer, source *MqlTick) {
	if source == nil {
		return
	}
	self.Time = source.Time
	self.Bid = source.Bid
	self.Ask = source.Ask
	self.Last = source.Last
	self.Volume = source.Volume
	self.TimeMsc = source.TimeMsc
	self.VolumeReal = source.VolumeReal
	self.Flags = source.Flags
}

func (self *Tick) Load(reader *Reader, index int, target *MqlTick) error {
	target.Time = self.Time
	target.Bid = self.Bid
	target.Ask = self.Ask
	target.Last = self.Last
	target.Volume = self.Volume
	target.TimeMsc = self.TimeMsc
	target.VolumeReal = self.VolumeReal
	target.Flags = self.Flags
	return nil
}
