package terminal

import (
	"errors"
	"fmt"
	"unsafe"

	"orion.io/tools/metabox/pkg/market/providers/metatrader5/proxy"
)

func (self *Terminal) orderCalcMargin(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.OrderCalcMarginRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read OrderCalcMargin request: %w", err)
	}
	call := (*proxy.OrderCalcMarginRequest)(pointer)
	var symbol string
	if symbol, err = self.inbox.String(index, call.Symbol); err != nil {
		return fmt.Errorf("failed to read OrderCalcMargin symbol: %w", err)
	}
	self.real = 0
	returned := self.target.OrderCalcMargin(call.Action, symbol, call.Volume, call.Price, &self.real)
	size := int(unsafe.Sizeof(proxy.OrderCalcMarginResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("OrderCalcMargin response does not fit")
	}
	reply := (*proxy.OrderCalcMarginResponse)(self.outbox.Begin(proxy.FunctionOrderCalcMargin,
		sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	reply.Margin = self.real
	self.outbox.End()
	return nil
}

func (self *Terminal) orderCalcProfit(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.OrderCalcProfitRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read OrderCalcProfit request: %w", err)
	}
	call := (*proxy.OrderCalcProfitRequest)(pointer)
	var symbol string
	if symbol, err = self.inbox.String(index, call.Symbol); err != nil {
		return fmt.Errorf("failed to read OrderCalcProfit symbol: %w", err)
	}
	self.real = 0
	returned := self.target.OrderCalcProfit(call.Action, symbol, call.Volume, call.OpenPrice,
		call.ClosePrice, &self.real)
	size := int(unsafe.Sizeof(proxy.OrderCalcProfitResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("OrderCalcProfit response does not fit")
	}
	reply := (*proxy.OrderCalcProfitResponse)(self.outbox.Begin(proxy.FunctionOrderCalcProfit,
		sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	reply.Profit = self.real
	self.outbox.End()
	return nil
}

func (self *Terminal) orderCheck(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.OrderCheckRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read OrderCheck request: %w", err)
	}
	call := (*proxy.OrderCheckRequest)(pointer)
	if err = call.Request.Load(self.inbox, index, &self.request); err != nil {
		return fmt.Errorf("failed to read OrderCheck request: %w", err)
	}
	self.check = MqlTradeCheckResult{}
	returned := self.target.OrderCheck(&self.request, &self.check)
	size := int(unsafe.Sizeof(proxy.OrderCheckResponse{}))
	if !self.outbox.Fits(size, proxy.TradeCheckResultLength(&self.check)) {
		return errors.New("OrderCheck response does not fit")
	}
	reply := (*proxy.OrderCheckResponse)(self.outbox.Begin(proxy.FunctionOrderCheck, sequence,
		self.target.GetLastError(), size))
	reply.Returned = returned
	reply.Result.Store(self.outbox, &self.check)
	self.outbox.End()
	return nil
}

func (self *Terminal) orderSend(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.OrderSendRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read OrderSend request: %w", err)
	}
	call := (*proxy.OrderSendRequest)(pointer)
	if err = call.Request.Load(self.inbox, index, &self.request); err != nil {
		return fmt.Errorf("failed to read OrderSend request: %w", err)
	}
	self.result = MqlTradeResult{}
	returned := self.target.OrderSend(&self.request, &self.result)
	size := int(unsafe.Sizeof(proxy.OrderSendResponse{}))
	if !self.outbox.Fits(size, proxy.TradeResultLength(&self.result)) {
		return errors.New("OrderSend response does not fit")
	}
	reply := (*proxy.OrderSendResponse)(self.outbox.Begin(proxy.FunctionOrderSend, sequence,
		self.target.GetLastError(), size))
	reply.Returned = returned
	reply.Result.Store(self.outbox, &self.result)
	self.outbox.End()
	return nil
}

func (self *Terminal) orderSendAsync(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.OrderSendAsyncRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read OrderSendAsync request: %w", err)
	}
	call := (*proxy.OrderSendAsyncRequest)(pointer)
	if err = call.Request.Load(self.inbox, index, &self.request); err != nil {
		return fmt.Errorf("failed to read OrderSendAsync request: %w", err)
	}
	self.result = MqlTradeResult{}
	returned := self.target.OrderSendAsync(&self.request, &self.result)
	size := int(unsafe.Sizeof(proxy.OrderSendAsyncResponse{}))
	if !self.outbox.Fits(size, proxy.TradeResultLength(&self.result)) {
		return errors.New("OrderSendAsync response does not fit")
	}
	reply := (*proxy.OrderSendAsyncResponse)(self.outbox.Begin(proxy.FunctionOrderSendAsync,
		sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	reply.Result.Store(self.outbox, &self.result)
	self.outbox.End()
	return nil
}

func (self *Terminal) ordersTotal(index int, sequence uint32) error {
	returned := self.target.OrdersTotal()
	size := int(unsafe.Sizeof(proxy.OrdersTotalResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("OrdersTotal response does not fit")
	}
	reply := (*proxy.OrdersTotalResponse)(self.outbox.Begin(proxy.FunctionOrdersTotal, sequence,
		self.target.GetLastError(), size))
	reply.Returned = returned
	self.outbox.End()
	return nil
}

func (self *Terminal) orderGetTicket(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.OrderGetTicketRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read OrderGetTicket request: %w", err)
	}
	call := (*proxy.OrderGetTicketRequest)(pointer)
	returned := self.target.OrderGetTicket(call.Index)
	size := int(unsafe.Sizeof(proxy.OrderGetTicketResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("OrderGetTicket response does not fit")
	}
	reply := (*proxy.OrderGetTicketResponse)(self.outbox.Begin(proxy.FunctionOrderGetTicket,
		sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	self.outbox.End()
	return nil
}

func (self *Terminal) orderSelect(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.OrderSelectRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read OrderSelect request: %w", err)
	}
	call := (*proxy.OrderSelectRequest)(pointer)
	returned := self.target.OrderSelect(call.Ticket)
	size := int(unsafe.Sizeof(proxy.OrderSelectResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("OrderSelect response does not fit")
	}
	reply := (*proxy.OrderSelectResponse)(self.outbox.Begin(proxy.FunctionOrderSelect, sequence,
		self.target.GetLastError(), size))
	reply.Returned = returned
	self.outbox.End()
	return nil
}

func (self *Terminal) orderGetInteger(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.OrderGetIntegerRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read OrderGetInteger request: %w", err)
	}
	call := (*proxy.OrderGetIntegerRequest)(pointer)
	returned := self.target.OrderGetInteger(call.Property)
	size := int(unsafe.Sizeof(proxy.OrderGetIntegerResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("OrderGetInteger response does not fit")
	}
	reply := (*proxy.OrderGetIntegerResponse)(self.outbox.Begin(proxy.FunctionOrderGetInteger,
		sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	self.outbox.End()
	return nil
}

func (self *Terminal) orderGetIntegerValue(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.OrderGetIntegerValueRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read OrderGetIntegerValue request: %w", err)
	}
	call := (*proxy.OrderGetIntegerValueRequest)(pointer)
	self.integer = 0
	returned := self.target.OrderGetIntegerValue(call.Property, &self.integer)
	size := int(unsafe.Sizeof(proxy.OrderGetIntegerValueResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("OrderGetIntegerValue response does not fit")
	}
	reply :=
		(*proxy.OrderGetIntegerValueResponse)(self.outbox.Begin(proxy.FunctionOrderGetIntegerValue,
			sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	reply.Value = self.integer
	self.outbox.End()
	return nil
}

func (self *Terminal) orderGetDouble(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.OrderGetDoubleRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read OrderGetDouble request: %w", err)
	}
	call := (*proxy.OrderGetDoubleRequest)(pointer)
	returned := self.target.OrderGetDouble(call.Property)
	size := int(unsafe.Sizeof(proxy.OrderGetDoubleResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("OrderGetDouble response does not fit")
	}
	reply := (*proxy.OrderGetDoubleResponse)(self.outbox.Begin(proxy.FunctionOrderGetDouble,
		sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	self.outbox.End()
	return nil
}

func (self *Terminal) orderGetDoubleValue(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.OrderGetDoubleValueRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read OrderGetDoubleValue request: %w", err)
	}
	call := (*proxy.OrderGetDoubleValueRequest)(pointer)
	self.real = 0
	returned := self.target.OrderGetDoubleValue(call.Property, &self.real)
	size := int(unsafe.Sizeof(proxy.OrderGetDoubleValueResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("OrderGetDoubleValue response does not fit")
	}
	reply := (*proxy.OrderGetDoubleValueResponse)(self.outbox.Begin(proxy.FunctionOrderGetDoubleValue,
		sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	reply.Value = self.real
	self.outbox.End()
	return nil
}

func (self *Terminal) orderGetString(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.OrderGetStringRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read OrderGetString request: %w", err)
	}
	call := (*proxy.OrderGetStringRequest)(pointer)
	returned := self.target.OrderGetString(call.Property)
	size := int(unsafe.Sizeof(proxy.OrderGetStringResponse{}))
	if !self.outbox.Fits(size, len(returned)) {
		return errors.New("OrderGetString response does not fit")
	}
	reply := (*proxy.OrderGetStringResponse)(self.outbox.Begin(proxy.FunctionOrderGetString,
		sequence, self.target.GetLastError(), size))
	self.outbox.Text(&reply.Returned, returned)
	self.outbox.End()
	return nil
}

func (self *Terminal) orderGetStringValue(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.OrderGetStringValueRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read OrderGetStringValue request: %w", err)
	}
	call := (*proxy.OrderGetStringValueRequest)(pointer)
	self.text = ""
	returned := self.target.OrderGetStringValue(call.Property, &self.text)
	size := int(unsafe.Sizeof(proxy.OrderGetStringValueResponse{}))
	if !self.outbox.Fits(size, len(self.text)) {
		return errors.New("OrderGetStringValue response does not fit")
	}
	reply := (*proxy.OrderGetStringValueResponse)(self.outbox.Begin(proxy.FunctionOrderGetStringValue,
		sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	self.outbox.Text(&reply.Value, self.text)
	self.outbox.End()
	return nil
}

func (self *Terminal) positionsTotal(index int, sequence uint32) error {
	returned := self.target.PositionsTotal()
	size := int(unsafe.Sizeof(proxy.PositionsTotalResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("PositionsTotal response does not fit")
	}
	reply := (*proxy.PositionsTotalResponse)(self.outbox.Begin(proxy.FunctionPositionsTotal,
		sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	self.outbox.End()
	return nil
}

func (self *Terminal) positionGetSymbol(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.PositionGetSymbolRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read PositionGetSymbol request: %w", err)
	}
	call := (*proxy.PositionGetSymbolRequest)(pointer)
	returned := self.target.PositionGetSymbol(call.Index)
	size := int(unsafe.Sizeof(proxy.PositionGetSymbolResponse{}))
	if !self.outbox.Fits(size, len(returned)) {
		return errors.New("PositionGetSymbol response does not fit")
	}
	reply := (*proxy.PositionGetSymbolResponse)(self.outbox.Begin(proxy.FunctionPositionGetSymbol,
		sequence, self.target.GetLastError(), size))
	self.outbox.Text(&reply.Returned, returned)
	self.outbox.End()
	return nil
}

func (self *Terminal) positionGetTicket(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.PositionGetTicketRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read PositionGetTicket request: %w", err)
	}
	call := (*proxy.PositionGetTicketRequest)(pointer)
	returned := self.target.PositionGetTicket(call.Index)
	size := int(unsafe.Sizeof(proxy.PositionGetTicketResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("PositionGetTicket response does not fit")
	}
	reply := (*proxy.PositionGetTicketResponse)(self.outbox.Begin(proxy.FunctionPositionGetTicket,
		sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	self.outbox.End()
	return nil
}

func (self *Terminal) positionSelect(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.PositionSelectRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read PositionSelect request: %w", err)
	}
	call := (*proxy.PositionSelectRequest)(pointer)
	var symbol string
	if symbol, err = self.inbox.String(index, call.Symbol); err != nil {
		return fmt.Errorf("failed to read PositionSelect symbol: %w", err)
	}
	returned := self.target.PositionSelect(symbol)
	size := int(unsafe.Sizeof(proxy.PositionSelectResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("PositionSelect response does not fit")
	}
	reply := (*proxy.PositionSelectResponse)(self.outbox.Begin(proxy.FunctionPositionSelect,
		sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	self.outbox.End()
	return nil
}

func (self *Terminal) positionSelectByTicket(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.PositionSelectByTicketRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read PositionSelectByTicket request: %w", err)
	}
	call := (*proxy.PositionSelectByTicketRequest)(pointer)
	returned := self.target.PositionSelectByTicket(call.Ticket)
	size := int(unsafe.Sizeof(proxy.PositionSelectByTicketResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("PositionSelectByTicket response does not fit")
	}
	reply :=
		(*proxy.PositionSelectByTicketResponse)(self.outbox.Begin(proxy.FunctionPositionSelectByTicket,
			sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	self.outbox.End()
	return nil
}

func (self *Terminal) positionGetInteger(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.PositionGetIntegerRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read PositionGetInteger request: %w", err)
	}
	call := (*proxy.PositionGetIntegerRequest)(pointer)
	returned := self.target.PositionGetInteger(call.Property)
	size := int(unsafe.Sizeof(proxy.PositionGetIntegerResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("PositionGetInteger response does not fit")
	}
	reply := (*proxy.PositionGetIntegerResponse)(self.outbox.Begin(proxy.FunctionPositionGetInteger,
		sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	self.outbox.End()
	return nil
}

func (self *Terminal) positionGetIntegerValue(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.PositionGetIntegerValueRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read PositionGetIntegerValue request: %w", err)
	}
	call := (*proxy.PositionGetIntegerValueRequest)(pointer)
	self.integer = 0
	returned := self.target.PositionGetIntegerValue(call.Property, &self.integer)
	size := int(unsafe.Sizeof(proxy.PositionGetIntegerValueResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("PositionGetIntegerValue response does not fit")
	}
	reply :=
		(*proxy.PositionGetIntegerValueResponse)(self.outbox.Begin(proxy.FunctionPositionGetIntegerValue,
			sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	reply.Value = self.integer
	self.outbox.End()
	return nil
}

func (self *Terminal) positionGetDouble(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.PositionGetDoubleRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read PositionGetDouble request: %w", err)
	}
	call := (*proxy.PositionGetDoubleRequest)(pointer)
	returned := self.target.PositionGetDouble(call.Property)
	size := int(unsafe.Sizeof(proxy.PositionGetDoubleResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("PositionGetDouble response does not fit")
	}
	reply := (*proxy.PositionGetDoubleResponse)(self.outbox.Begin(proxy.FunctionPositionGetDouble,
		sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	self.outbox.End()
	return nil
}

func (self *Terminal) positionGetDoubleValue(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.PositionGetDoubleValueRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read PositionGetDoubleValue request: %w", err)
	}
	call := (*proxy.PositionGetDoubleValueRequest)(pointer)
	self.real = 0
	returned := self.target.PositionGetDoubleValue(call.Property, &self.real)
	size := int(unsafe.Sizeof(proxy.PositionGetDoubleValueResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("PositionGetDoubleValue response does not fit")
	}
	reply :=
		(*proxy.PositionGetDoubleValueResponse)(self.outbox.Begin(proxy.FunctionPositionGetDoubleValue,
			sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	reply.Value = self.real
	self.outbox.End()
	return nil
}

func (self *Terminal) positionGetString(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.PositionGetStringRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read PositionGetString request: %w", err)
	}
	call := (*proxy.PositionGetStringRequest)(pointer)
	returned := self.target.PositionGetString(call.Property)
	size := int(unsafe.Sizeof(proxy.PositionGetStringResponse{}))
	if !self.outbox.Fits(size, len(returned)) {
		return errors.New("PositionGetString response does not fit")
	}
	reply := (*proxy.PositionGetStringResponse)(self.outbox.Begin(proxy.FunctionPositionGetString,
		sequence, self.target.GetLastError(), size))
	self.outbox.Text(&reply.Returned, returned)
	self.outbox.End()
	return nil
}

func (self *Terminal) positionGetStringValue(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.PositionGetStringValueRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read PositionGetStringValue request: %w", err)
	}
	call := (*proxy.PositionGetStringValueRequest)(pointer)
	self.text = ""
	returned := self.target.PositionGetStringValue(call.Property, &self.text)
	size := int(unsafe.Sizeof(proxy.PositionGetStringValueResponse{}))
	if !self.outbox.Fits(size, len(self.text)) {
		return errors.New("PositionGetStringValue response does not fit")
	}
	reply :=
		(*proxy.PositionGetStringValueResponse)(self.outbox.Begin(proxy.FunctionPositionGetStringValue,
			sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	self.outbox.Text(&reply.Value, self.text)
	self.outbox.End()
	return nil
}

func (self *Terminal) historySelect(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.HistorySelectRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read HistorySelect request: %w", err)
	}
	call := (*proxy.HistorySelectRequest)(pointer)
	returned := self.target.HistorySelect(call.From, call.To)
	size := int(unsafe.Sizeof(proxy.HistorySelectResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("HistorySelect response does not fit")
	}
	reply := (*proxy.HistorySelectResponse)(self.outbox.Begin(proxy.FunctionHistorySelect, sequence,
		self.target.GetLastError(), size))
	reply.Returned = returned
	self.outbox.End()
	return nil
}

func (self *Terminal) historySelectByPosition(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.HistorySelectByPositionRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read HistorySelectByPosition request: %w", err)
	}
	call := (*proxy.HistorySelectByPositionRequest)(pointer)
	returned := self.target.HistorySelectByPosition(call.PositionID)
	size := int(unsafe.Sizeof(proxy.HistorySelectByPositionResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("HistorySelectByPosition response does not fit")
	}
	reply :=
		(*proxy.HistorySelectByPositionResponse)(self.outbox.Begin(proxy.FunctionHistorySelectByPosition,
			sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	self.outbox.End()
	return nil
}

func (self *Terminal) historyOrderSelect(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.HistoryOrderSelectRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read HistoryOrderSelect request: %w", err)
	}
	call := (*proxy.HistoryOrderSelectRequest)(pointer)
	returned := self.target.HistoryOrderSelect(call.Ticket)
	size := int(unsafe.Sizeof(proxy.HistoryOrderSelectResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("HistoryOrderSelect response does not fit")
	}
	reply := (*proxy.HistoryOrderSelectResponse)(self.outbox.Begin(proxy.FunctionHistoryOrderSelect,
		sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	self.outbox.End()
	return nil
}

func (self *Terminal) historyDealSelect(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.HistoryDealSelectRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read HistoryDealSelect request: %w", err)
	}
	call := (*proxy.HistoryDealSelectRequest)(pointer)
	returned := self.target.HistoryDealSelect(call.Ticket)
	size := int(unsafe.Sizeof(proxy.HistoryDealSelectResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("HistoryDealSelect response does not fit")
	}
	reply := (*proxy.HistoryDealSelectResponse)(self.outbox.Begin(proxy.FunctionHistoryDealSelect,
		sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	self.outbox.End()
	return nil
}

func (self *Terminal) historyOrdersTotal(index int, sequence uint32) error {
	returned := self.target.HistoryOrdersTotal()
	size := int(unsafe.Sizeof(proxy.HistoryOrdersTotalResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("HistoryOrdersTotal response does not fit")
	}
	reply := (*proxy.HistoryOrdersTotalResponse)(self.outbox.Begin(proxy.FunctionHistoryOrdersTotal,
		sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	self.outbox.End()
	return nil
}

func (self *Terminal) historyOrderGetTicket(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.HistoryOrderGetTicketRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read HistoryOrderGetTicket request: %w", err)
	}
	call := (*proxy.HistoryOrderGetTicketRequest)(pointer)
	returned := self.target.HistoryOrderGetTicket(call.Index)
	size := int(unsafe.Sizeof(proxy.HistoryOrderGetTicketResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("HistoryOrderGetTicket response does not fit")
	}
	reply :=
		(*proxy.HistoryOrderGetTicketResponse)(self.outbox.Begin(proxy.FunctionHistoryOrderGetTicket,
			sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	self.outbox.End()
	return nil
}

func (self *Terminal) historyDealsTotal(index int, sequence uint32) error {
	returned := self.target.HistoryDealsTotal()
	size := int(unsafe.Sizeof(proxy.HistoryDealsTotalResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("HistoryDealsTotal response does not fit")
	}
	reply := (*proxy.HistoryDealsTotalResponse)(self.outbox.Begin(proxy.FunctionHistoryDealsTotal,
		sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	self.outbox.End()
	return nil
}

func (self *Terminal) historyDealGetTicket(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.HistoryDealGetTicketRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read HistoryDealGetTicket request: %w", err)
	}
	call := (*proxy.HistoryDealGetTicketRequest)(pointer)
	returned := self.target.HistoryDealGetTicket(call.Index)
	size := int(unsafe.Sizeof(proxy.HistoryDealGetTicketResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("HistoryDealGetTicket response does not fit")
	}
	reply :=
		(*proxy.HistoryDealGetTicketResponse)(self.outbox.Begin(proxy.FunctionHistoryDealGetTicket,
			sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	self.outbox.End()
	return nil
}

func (self *Terminal) historyOrderGetInteger(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.HistoryOrderGetIntegerRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read HistoryOrderGetInteger request: %w", err)
	}
	call := (*proxy.HistoryOrderGetIntegerRequest)(pointer)
	returned := self.target.HistoryOrderGetInteger(call.Ticket, call.Property)
	size := int(unsafe.Sizeof(proxy.HistoryOrderGetIntegerResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("HistoryOrderGetInteger response does not fit")
	}
	reply :=
		(*proxy.HistoryOrderGetIntegerResponse)(self.outbox.Begin(proxy.FunctionHistoryOrderGetInteger,
			sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	self.outbox.End()
	return nil
}

func (self *Terminal) historyOrderGetIntegerValue(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index,
		int(unsafe.Sizeof(proxy.HistoryOrderGetIntegerValueRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read HistoryOrderGetIntegerValue request: %w", err)
	}
	call := (*proxy.HistoryOrderGetIntegerValueRequest)(pointer)
	self.integer = 0
	returned := self.target.HistoryOrderGetIntegerValue(call.Ticket, call.Property, &self.integer)
	size := int(unsafe.Sizeof(proxy.HistoryOrderGetIntegerValueResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("HistoryOrderGetIntegerValue response does not fit")
	}
	fixed := self.outbox.Begin(proxy.FunctionHistoryOrderGetIntegerValue, sequence,
		self.target.GetLastError(), size)
	reply := (*proxy.HistoryOrderGetIntegerValueResponse)(fixed)
	reply.Returned = returned
	reply.Value = self.integer
	self.outbox.End()
	return nil
}

func (self *Terminal) historyOrderGetDouble(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.HistoryOrderGetDoubleRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read HistoryOrderGetDouble request: %w", err)
	}
	call := (*proxy.HistoryOrderGetDoubleRequest)(pointer)
	returned := self.target.HistoryOrderGetDouble(call.Ticket, call.Property)
	size := int(unsafe.Sizeof(proxy.HistoryOrderGetDoubleResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("HistoryOrderGetDouble response does not fit")
	}
	reply :=
		(*proxy.HistoryOrderGetDoubleResponse)(self.outbox.Begin(proxy.FunctionHistoryOrderGetDouble,
			sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	self.outbox.End()
	return nil
}

func (self *Terminal) historyOrderGetDoubleValue(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index,
		int(unsafe.Sizeof(proxy.HistoryOrderGetDoubleValueRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read HistoryOrderGetDoubleValue request: %w", err)
	}
	call := (*proxy.HistoryOrderGetDoubleValueRequest)(pointer)
	self.real = 0
	returned := self.target.HistoryOrderGetDoubleValue(call.Ticket, call.Property, &self.real)
	size := int(unsafe.Sizeof(proxy.HistoryOrderGetDoubleValueResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("HistoryOrderGetDoubleValue response does not fit")
	}
	fixed := self.outbox.Begin(proxy.FunctionHistoryOrderGetDoubleValue, sequence,
		self.target.GetLastError(), size)
	reply := (*proxy.HistoryOrderGetDoubleValueResponse)(fixed)
	reply.Returned = returned
	reply.Value = self.real
	self.outbox.End()
	return nil
}

func (self *Terminal) historyOrderGetString(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.HistoryOrderGetStringRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read HistoryOrderGetString request: %w", err)
	}
	call := (*proxy.HistoryOrderGetStringRequest)(pointer)
	returned := self.target.HistoryOrderGetString(call.Ticket, call.Property)
	size := int(unsafe.Sizeof(proxy.HistoryOrderGetStringResponse{}))
	if !self.outbox.Fits(size, len(returned)) {
		return errors.New("HistoryOrderGetString response does not fit")
	}
	reply :=
		(*proxy.HistoryOrderGetStringResponse)(self.outbox.Begin(proxy.FunctionHistoryOrderGetString,
			sequence, self.target.GetLastError(), size))
	self.outbox.Text(&reply.Returned, returned)
	self.outbox.End()
	return nil
}

func (self *Terminal) historyOrderGetStringValue(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index,
		int(unsafe.Sizeof(proxy.HistoryOrderGetStringValueRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read HistoryOrderGetStringValue request: %w", err)
	}
	call := (*proxy.HistoryOrderGetStringValueRequest)(pointer)
	self.text = ""
	returned := self.target.HistoryOrderGetStringValue(call.Ticket, call.Property, &self.text)
	size := int(unsafe.Sizeof(proxy.HistoryOrderGetStringValueResponse{}))
	if !self.outbox.Fits(size, len(self.text)) {
		return errors.New("HistoryOrderGetStringValue response does not fit")
	}
	fixed := self.outbox.Begin(proxy.FunctionHistoryOrderGetStringValue, sequence,
		self.target.GetLastError(), size)
	reply := (*proxy.HistoryOrderGetStringValueResponse)(fixed)
	reply.Returned = returned
	self.outbox.Text(&reply.Value, self.text)
	self.outbox.End()
	return nil
}

func (self *Terminal) historyDealGetInteger(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.HistoryDealGetIntegerRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read HistoryDealGetInteger request: %w", err)
	}
	call := (*proxy.HistoryDealGetIntegerRequest)(pointer)
	returned := self.target.HistoryDealGetInteger(call.Ticket, call.Property)
	size := int(unsafe.Sizeof(proxy.HistoryDealGetIntegerResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("HistoryDealGetInteger response does not fit")
	}
	reply :=
		(*proxy.HistoryDealGetIntegerResponse)(self.outbox.Begin(proxy.FunctionHistoryDealGetInteger,
			sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	self.outbox.End()
	return nil
}

func (self *Terminal) historyDealGetIntegerValue(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index,
		int(unsafe.Sizeof(proxy.HistoryDealGetIntegerValueRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read HistoryDealGetIntegerValue request: %w", err)
	}
	call := (*proxy.HistoryDealGetIntegerValueRequest)(pointer)
	self.integer = 0
	returned := self.target.HistoryDealGetIntegerValue(call.Ticket, call.Property, &self.integer)
	size := int(unsafe.Sizeof(proxy.HistoryDealGetIntegerValueResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("HistoryDealGetIntegerValue response does not fit")
	}
	fixed := self.outbox.Begin(proxy.FunctionHistoryDealGetIntegerValue, sequence,
		self.target.GetLastError(), size)
	reply := (*proxy.HistoryDealGetIntegerValueResponse)(fixed)
	reply.Returned = returned
	reply.Value = self.integer
	self.outbox.End()
	return nil
}

func (self *Terminal) historyDealGetDouble(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.HistoryDealGetDoubleRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read HistoryDealGetDouble request: %w", err)
	}
	call := (*proxy.HistoryDealGetDoubleRequest)(pointer)
	returned := self.target.HistoryDealGetDouble(call.Ticket, call.Property)
	size := int(unsafe.Sizeof(proxy.HistoryDealGetDoubleResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("HistoryDealGetDouble response does not fit")
	}
	reply :=
		(*proxy.HistoryDealGetDoubleResponse)(self.outbox.Begin(proxy.FunctionHistoryDealGetDouble,
			sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	self.outbox.End()
	return nil
}

func (self *Terminal) historyDealGetDoubleValue(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index,
		int(unsafe.Sizeof(proxy.HistoryDealGetDoubleValueRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read HistoryDealGetDoubleValue request: %w", err)
	}
	call := (*proxy.HistoryDealGetDoubleValueRequest)(pointer)
	self.real = 0
	returned := self.target.HistoryDealGetDoubleValue(call.Ticket, call.Property, &self.real)
	size := int(unsafe.Sizeof(proxy.HistoryDealGetDoubleValueResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("HistoryDealGetDoubleValue response does not fit")
	}
	fixed := self.outbox.Begin(proxy.FunctionHistoryDealGetDoubleValue, sequence,
		self.target.GetLastError(), size)
	reply := (*proxy.HistoryDealGetDoubleValueResponse)(fixed)
	reply.Returned = returned
	reply.Value = self.real
	self.outbox.End()
	return nil
}

func (self *Terminal) historyDealGetString(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.HistoryDealGetStringRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read HistoryDealGetString request: %w", err)
	}
	call := (*proxy.HistoryDealGetStringRequest)(pointer)
	returned := self.target.HistoryDealGetString(call.Ticket, call.Property)
	size := int(unsafe.Sizeof(proxy.HistoryDealGetStringResponse{}))
	if !self.outbox.Fits(size, len(returned)) {
		return errors.New("HistoryDealGetString response does not fit")
	}
	reply :=
		(*proxy.HistoryDealGetStringResponse)(self.outbox.Begin(proxy.FunctionHistoryDealGetString,
			sequence, self.target.GetLastError(), size))
	self.outbox.Text(&reply.Returned, returned)
	self.outbox.End()
	return nil
}

func (self *Terminal) historyDealGetStringValue(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index,
		int(unsafe.Sizeof(proxy.HistoryDealGetStringValueRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read HistoryDealGetStringValue request: %w", err)
	}
	call := (*proxy.HistoryDealGetStringValueRequest)(pointer)
	self.text = ""
	returned := self.target.HistoryDealGetStringValue(call.Ticket, call.Property, &self.text)
	size := int(unsafe.Sizeof(proxy.HistoryDealGetStringValueResponse{}))
	if !self.outbox.Fits(size, len(self.text)) {
		return errors.New("HistoryDealGetStringValue response does not fit")
	}
	fixed := self.outbox.Begin(proxy.FunctionHistoryDealGetStringValue, sequence,
		self.target.GetLastError(), size)
	reply := (*proxy.HistoryDealGetStringValueResponse)(fixed)
	reply.Returned = returned
	self.outbox.Text(&reply.Value, self.text)
	self.outbox.End()
	return nil
}
