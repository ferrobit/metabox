package proxy

import (
	"fmt"
	"unsafe"

	"orion.io/tools/metabox/pkg/market/providers/metatrader5"
)

type OrderCalcMarginRequest struct {
	Symbol Text
	Volume Double
	Price  Double
	Action metatrader5.EnumOrderType
	_      [4]byte
}

type OrderCalcMarginResponse struct {
	Margin   Double
	Returned bool
	_        [7]byte
}

type OrderCalcMarginResult struct {
	Deferred
}

type OrderCalcProfitRequest struct {
	Symbol     Text
	Volume     Double
	OpenPrice  Double
	ClosePrice Double
	Action     metatrader5.EnumOrderType
	_          [4]byte
}

type OrderCalcProfitResponse struct {
	Profit   Double
	Returned bool
	_        [7]byte
}

type OrderCalcProfitResult struct {
	Deferred
}

type OrderCheckRequest struct {
	Request TradeRequest
}

type OrderCheckResponse struct {
	Result   TradeCheckResult
	Returned bool
	_        [7]byte
}

type OrderCheckResult struct {
	Deferred
}

type OrderSendRequest struct {
	Request TradeRequest
}

type OrderSendResponse struct {
	Result   TradeResult
	Returned bool
	_        [7]byte
}

type OrderSendResult struct {
	Deferred
}

type OrderSendAsyncRequest struct {
	Request TradeRequest
}

type OrderSendAsyncResponse struct {
	Result   TradeResult
	Returned bool
	_        [7]byte
}

type OrderSendAsyncResult struct {
	Deferred
}

type OrdersTotalResponse struct {
	Returned Int
	_        [4]byte
}

type OrdersTotalResult struct {
	Deferred
}

type OrderGetTicketRequest struct {
	Index Uint
	_     [4]byte
}

type OrderGetTicketResponse struct {
	Returned Ulong
}

type OrderGetTicketResult struct {
	Deferred
}

type OrderSelectRequest struct {
	Ticket Ulong
}

type OrderSelectResponse struct {
	Returned bool
	_        [7]byte
}

type OrderSelectResult struct {
	Deferred
}

type OrderGetIntegerRequest struct {
	Property metatrader5.EnumOrderPropertyInteger
	_        [4]byte
}

type OrderGetIntegerResponse struct {
	Returned Long
}

type OrderGetIntegerResult struct {
	Deferred
}

type OrderGetIntegerValueRequest struct {
	Property metatrader5.EnumOrderPropertyInteger
	_        [4]byte
}

type OrderGetIntegerValueResponse struct {
	Value    Long
	Returned bool
	_        [7]byte
}

type OrderGetIntegerValueResult struct {
	Deferred
}

type OrderGetDoubleRequest struct {
	Property metatrader5.EnumOrderPropertyDouble
	_        [4]byte
}

type OrderGetDoubleResponse struct {
	Returned Double
}

type OrderGetDoubleResult struct {
	Deferred
}

type OrderGetDoubleValueRequest struct {
	Property metatrader5.EnumOrderPropertyDouble
	_        [4]byte
}

type OrderGetDoubleValueResponse struct {
	Value    Double
	Returned bool
	_        [7]byte
}

type OrderGetDoubleValueResult struct {
	Deferred
}

type OrderGetStringRequest struct {
	Property metatrader5.EnumOrderPropertyString
	_        [4]byte
}

type OrderGetStringResponse struct {
	Returned Text
}

type OrderGetStringResult struct {
	Deferred
}

type OrderGetStringValueRequest struct {
	Property metatrader5.EnumOrderPropertyString
	_        [4]byte
}

type OrderGetStringValueResponse struct {
	Value    Text
	Returned bool
	_        [7]byte
}

type OrderGetStringValueResult struct {
	Deferred
}

type PositionsTotalResponse struct {
	Returned Int
	_        [4]byte
}

type PositionsTotalResult struct {
	Deferred
}

type PositionGetSymbolRequest struct {
	Index Int
	_     [4]byte
}

type PositionGetSymbolResponse struct {
	Returned Text
}

type PositionGetSymbolResult struct {
	Deferred
}

type PositionGetTicketRequest struct {
	Index Int
	_     [4]byte
}

type PositionGetTicketResponse struct {
	Returned Ulong
}

type PositionGetTicketResult struct {
	Deferred
}

type PositionSelectRequest struct {
	Symbol Text
}

type PositionSelectResponse struct {
	Returned bool
	_        [7]byte
}

type PositionSelectResult struct {
	Deferred
}

type PositionSelectByTicketRequest struct {
	Ticket Ulong
}

type PositionSelectByTicketResponse struct {
	Returned bool
	_        [7]byte
}

type PositionSelectByTicketResult struct {
	Deferred
}

type PositionGetIntegerRequest struct {
	Property metatrader5.EnumPositionPropertyInteger
	_        [4]byte
}

type PositionGetIntegerResponse struct {
	Returned Long
}

type PositionGetIntegerResult struct {
	Deferred
}

type PositionGetIntegerValueRequest struct {
	Property metatrader5.EnumPositionPropertyInteger
	_        [4]byte
}

type PositionGetIntegerValueResponse struct {
	Value    Long
	Returned bool
	_        [7]byte
}

type PositionGetIntegerValueResult struct {
	Deferred
}

type PositionGetDoubleRequest struct {
	Property metatrader5.EnumPositionPropertyDouble
	_        [4]byte
}

type PositionGetDoubleResponse struct {
	Returned Double
}

type PositionGetDoubleResult struct {
	Deferred
}

type PositionGetDoubleValueRequest struct {
	Property metatrader5.EnumPositionPropertyDouble
	_        [4]byte
}

type PositionGetDoubleValueResponse struct {
	Value    Double
	Returned bool
	_        [7]byte
}

type PositionGetDoubleValueResult struct {
	Deferred
}

type PositionGetStringRequest struct {
	Property metatrader5.EnumPositionPropertyString
	_        [4]byte
}

type PositionGetStringResponse struct {
	Returned Text
}

type PositionGetStringResult struct {
	Deferred
}

type PositionGetStringValueRequest struct {
	Property metatrader5.EnumPositionPropertyString
	_        [4]byte
}

type PositionGetStringValueResponse struct {
	Value    Text
	Returned bool
	_        [7]byte
}

type PositionGetStringValueResult struct {
	Deferred
}

type HistorySelectRequest struct {
	From Datetime
	To   Datetime
}

type HistorySelectResponse struct {
	Returned bool
	_        [7]byte
}

type HistorySelectResult struct {
	Deferred
}

type HistorySelectByPositionRequest struct {
	PositionID Ulong
}

type HistorySelectByPositionResponse struct {
	Returned bool
	_        [7]byte
}

type HistorySelectByPositionResult struct {
	Deferred
}

type HistoryOrderSelectRequest struct {
	Ticket Ulong
}

type HistoryOrderSelectResponse struct {
	Returned bool
	_        [7]byte
}

type HistoryOrderSelectResult struct {
	Deferred
}

type HistoryDealSelectRequest struct {
	Ticket Ulong
}

type HistoryDealSelectResponse struct {
	Returned bool
	_        [7]byte
}

type HistoryDealSelectResult struct {
	Deferred
}

type HistoryOrdersTotalResponse struct {
	Returned Int
	_        [4]byte
}

type HistoryOrdersTotalResult struct {
	Deferred
}

type HistoryOrderGetTicketRequest struct {
	Index Int
	_     [4]byte
}

type HistoryOrderGetTicketResponse struct {
	Returned Ulong
}

type HistoryOrderGetTicketResult struct {
	Deferred
}

type HistoryDealsTotalResponse struct {
	Returned Int
	_        [4]byte
}

type HistoryDealsTotalResult struct {
	Deferred
}

type HistoryDealGetTicketRequest struct {
	Index Int
	_     [4]byte
}

type HistoryDealGetTicketResponse struct {
	Returned Ulong
}

type HistoryDealGetTicketResult struct {
	Deferred
}

type HistoryOrderGetIntegerRequest struct {
	Ticket   Ulong
	Property metatrader5.EnumOrderPropertyInteger
	_        [4]byte
}

type HistoryOrderGetIntegerResponse struct {
	Returned Long
}

type HistoryOrderGetIntegerResult struct {
	Deferred
}

type HistoryOrderGetIntegerValueRequest struct {
	Ticket   Ulong
	Property metatrader5.EnumOrderPropertyInteger
	_        [4]byte
}

type HistoryOrderGetIntegerValueResponse struct {
	Value    Long
	Returned bool
	_        [7]byte
}

type HistoryOrderGetIntegerValueResult struct {
	Deferred
}

type HistoryOrderGetDoubleRequest struct {
	Ticket   Ulong
	Property metatrader5.EnumOrderPropertyDouble
	_        [4]byte
}

type HistoryOrderGetDoubleResponse struct {
	Returned Double
}

type HistoryOrderGetDoubleResult struct {
	Deferred
}

type HistoryOrderGetDoubleValueRequest struct {
	Ticket   Ulong
	Property metatrader5.EnumOrderPropertyDouble
	_        [4]byte
}

type HistoryOrderGetDoubleValueResponse struct {
	Value    Double
	Returned bool
	_        [7]byte
}

type HistoryOrderGetDoubleValueResult struct {
	Deferred
}

type HistoryOrderGetStringRequest struct {
	Ticket   Ulong
	Property metatrader5.EnumOrderPropertyString
	_        [4]byte
}

type HistoryOrderGetStringResponse struct {
	Returned Text
}

type HistoryOrderGetStringResult struct {
	Deferred
}

type HistoryOrderGetStringValueRequest struct {
	Ticket   Ulong
	Property metatrader5.EnumOrderPropertyString
	_        [4]byte
}

type HistoryOrderGetStringValueResponse struct {
	Value    Text
	Returned bool
	_        [7]byte
}

type HistoryOrderGetStringValueResult struct {
	Deferred
}

type HistoryDealGetIntegerRequest struct {
	Ticket   Ulong
	Property metatrader5.EnumDealPropertyInteger
	_        [4]byte
}

type HistoryDealGetIntegerResponse struct {
	Returned Long
}

type HistoryDealGetIntegerResult struct {
	Deferred
}

type HistoryDealGetIntegerValueRequest struct {
	Ticket   Ulong
	Property metatrader5.EnumDealPropertyInteger
	_        [4]byte
}

type HistoryDealGetIntegerValueResponse struct {
	Value    Long
	Returned bool
	_        [7]byte
}

type HistoryDealGetIntegerValueResult struct {
	Deferred
}

type HistoryDealGetDoubleRequest struct {
	Ticket   Ulong
	Property metatrader5.EnumDealPropertyDouble
	_        [4]byte
}

type HistoryDealGetDoubleResponse struct {
	Returned Double
}

type HistoryDealGetDoubleResult struct {
	Deferred
}

type HistoryDealGetDoubleValueRequest struct {
	Ticket   Ulong
	Property metatrader5.EnumDealPropertyDouble
	_        [4]byte
}

type HistoryDealGetDoubleValueResponse struct {
	Value    Double
	Returned bool
	_        [7]byte
}

type HistoryDealGetDoubleValueResult struct {
	Deferred
}

type HistoryDealGetStringRequest struct {
	Ticket   Ulong
	Property metatrader5.EnumDealPropertyString
	_        [4]byte
}

type HistoryDealGetStringResponse struct {
	Returned Text
}

type HistoryDealGetStringResult struct {
	Deferred
}

type HistoryDealGetStringValueRequest struct {
	Ticket   Ulong
	Property metatrader5.EnumDealPropertyString
	_        [4]byte
}

type HistoryDealGetStringValueResponse struct {
	Value    Text
	Returned bool
	_        [7]byte
}

type HistoryDealGetStringValueResult struct {
	Deferred
}

const (
	FunctionOrderCalcMargin             Function = 100
	FunctionOrderCalcProfit             Function = 101
	FunctionOrderCheck                  Function = 102
	FunctionOrderSend                   Function = 103
	FunctionOrderSendAsync              Function = 104
	FunctionOrdersTotal                 Function = 105
	FunctionOrderGetTicket              Function = 106
	FunctionOrderSelect                 Function = 107
	FunctionOrderGetInteger             Function = 108
	FunctionOrderGetIntegerValue        Function = 109
	FunctionOrderGetDouble              Function = 110
	FunctionOrderGetDoubleValue         Function = 111
	FunctionOrderGetString              Function = 112
	FunctionOrderGetStringValue         Function = 113
	FunctionPositionsTotal              Function = 114
	FunctionPositionGetSymbol           Function = 115
	FunctionPositionGetTicket           Function = 116
	FunctionPositionSelect              Function = 117
	FunctionPositionSelectByTicket      Function = 118
	FunctionPositionGetInteger          Function = 119
	FunctionPositionGetIntegerValue     Function = 120
	FunctionPositionGetDouble           Function = 121
	FunctionPositionGetDoubleValue      Function = 122
	FunctionPositionGetString           Function = 123
	FunctionPositionGetStringValue      Function = 124
	FunctionHistorySelect               Function = 125
	FunctionHistorySelectByPosition     Function = 126
	FunctionHistoryOrderSelect          Function = 127
	FunctionHistoryDealSelect           Function = 128
	FunctionHistoryOrdersTotal          Function = 129
	FunctionHistoryOrderGetTicket       Function = 130
	FunctionHistoryDealsTotal           Function = 131
	FunctionHistoryDealGetTicket        Function = 132
	FunctionHistoryOrderGetInteger      Function = 133
	FunctionHistoryOrderGetIntegerValue Function = 134
	FunctionHistoryOrderGetDouble       Function = 135
	FunctionHistoryOrderGetDoubleValue  Function = 136
	FunctionHistoryOrderGetString       Function = 137
	FunctionHistoryOrderGetStringValue  Function = 138
	FunctionHistoryDealGetInteger       Function = 139
	FunctionHistoryDealGetIntegerValue  Function = 140
	FunctionHistoryDealGetDouble        Function = 141
	FunctionHistoryDealGetDoubleValue   Function = 142
	FunctionHistoryDealGetString        Function = 143
	FunctionHistoryDealGetStringValue   Function = 144
)

func (self *Proxy) DeferOrderCalcMargin(action metatrader5.EnumOrderType, symbol string, volume,
	price Double) OrderCalcMarginResult {
	pointer, deferred := self.begin(FunctionOrderCalcMargin,
		int(unsafe.Sizeof(OrderCalcMarginRequest{})), len(symbol))
	if pointer != nil {
		call := (*OrderCalcMarginRequest)(pointer)
		call.Action = action
		self.calls.Text(&call.Symbol, symbol)
		call.Volume = volume
		call.Price = price
		self.calls.End()
	}
	return OrderCalcMarginResult{deferred}
}

func (self *Proxy) OrderCalcMargin(action metatrader5.EnumOrderType, symbol string, volume,
	price Double, margin *Double) bool {
	returned, err := self.DeferOrderCalcMargin(action, symbol, volume, price).Get(margin)
	self.check(err)
	return returned
}

func (self OrderCalcMarginResult) Get(margin *Double) (bool, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(OrderCalcMarginResponse{}))); err != nil {
		return false, fmt.Errorf("failed to get OrderCalcMargin result: %w", err)
	} else {
		reply := (*OrderCalcMarginResponse)(pointer)
		if margin != nil {
			*margin = reply.Margin
		}
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferOrderCalcProfit(action metatrader5.EnumOrderType, symbol string, volume,
	openPrice, closePrice Double) OrderCalcProfitResult {
	pointer, deferred := self.begin(FunctionOrderCalcProfit,
		int(unsafe.Sizeof(OrderCalcProfitRequest{})), len(symbol))
	if pointer != nil {
		call := (*OrderCalcProfitRequest)(pointer)
		call.Action = action
		self.calls.Text(&call.Symbol, symbol)
		call.Volume = volume
		call.OpenPrice = openPrice
		call.ClosePrice = closePrice
		self.calls.End()
	}
	return OrderCalcProfitResult{deferred}
}

func (self *Proxy) OrderCalcProfit(action metatrader5.EnumOrderType, symbol string, volume,
	openPrice, closePrice Double, profit *Double) bool {
	returned, err := self.DeferOrderCalcProfit(action, symbol, volume, openPrice,
		closePrice).Get(profit)
	self.check(err)
	return returned
}

func (self OrderCalcProfitResult) Get(profit *Double) (bool, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(OrderCalcProfitResponse{}))); err != nil {
		return false, fmt.Errorf("failed to get OrderCalcProfit result: %w", err)
	} else {
		reply := (*OrderCalcProfitResponse)(pointer)
		if profit != nil {
			*profit = reply.Profit
		}
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferOrderCheck(request *MqlTradeRequest) OrderCheckResult {
	pointer, deferred := self.begin(FunctionOrderCheck, int(unsafe.Sizeof(OrderCheckRequest{})),
		TradeRequestLength(request))
	if pointer != nil {
		call := (*OrderCheckRequest)(pointer)
		call.Request.Store(self.calls, request)
		self.calls.End()
	}
	return OrderCheckResult{deferred}
}

func (self *Proxy) OrderCheck(request *MqlTradeRequest, result *MqlTradeCheckResult) bool {
	returned, err := self.DeferOrderCheck(request).Get(result)
	self.check(err)
	return returned
}

func (self OrderCheckResult) Get(result *MqlTradeCheckResult) (bool, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(OrderCheckResponse{}))); err != nil {
		return false, fmt.Errorf("failed to get OrderCheck result: %w", err)
	} else {
		reply := (*OrderCheckResponse)(pointer)
		if result != nil {
			if err = reply.Result.Load(self.proxy.results, int(self.sequence), result); err != nil {
				return false, fmt.Errorf("failed to get OrderCheck result: %w", err)
			}
		}
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferOrderSend(request *MqlTradeRequest) OrderSendResult {
	pointer, deferred := self.begin(FunctionOrderSend, int(unsafe.Sizeof(OrderSendRequest{})),
		TradeRequestLength(request))
	if pointer != nil {
		call := (*OrderSendRequest)(pointer)
		call.Request.Store(self.calls, request)
		self.calls.End()
	}
	return OrderSendResult{deferred}
}

func (self *Proxy) OrderSend(request *MqlTradeRequest, result *MqlTradeResult) bool {
	returned, err := self.DeferOrderSend(request).Get(result)
	self.check(err)
	return returned
}

func (self OrderSendResult) Get(result *MqlTradeResult) (bool, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(OrderSendResponse{}))); err != nil {
		return false, fmt.Errorf("failed to get OrderSend result: %w", err)
	} else {
		reply := (*OrderSendResponse)(pointer)
		if result != nil {
			if err = reply.Result.Load(self.proxy.results, int(self.sequence), result); err != nil {
				return false, fmt.Errorf("failed to get OrderSend result: %w", err)
			}
		}
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferOrderSendAsync(request *MqlTradeRequest) OrderSendAsyncResult {
	pointer, deferred := self.begin(FunctionOrderSendAsync,
		int(unsafe.Sizeof(OrderSendAsyncRequest{})), TradeRequestLength(request))
	if pointer != nil {
		call := (*OrderSendAsyncRequest)(pointer)
		call.Request.Store(self.calls, request)
		self.calls.End()
	}
	return OrderSendAsyncResult{deferred}
}

func (self *Proxy) OrderSendAsync(request *MqlTradeRequest, result *MqlTradeResult) bool {
	returned, err := self.DeferOrderSendAsync(request).Get(result)
	self.check(err)
	return returned
}

func (self OrderSendAsyncResult) Get(result *MqlTradeResult) (bool, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(OrderSendAsyncResponse{}))); err != nil {
		return false, fmt.Errorf("failed to get OrderSendAsync result: %w", err)
	} else {
		reply := (*OrderSendAsyncResponse)(pointer)
		if result != nil {
			if err = reply.Result.Load(self.proxy.results, int(self.sequence), result); err != nil {
				return false, fmt.Errorf("failed to get OrderSendAsync result: %w", err)
			}
		}
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferOrdersTotal() OrdersTotalResult {
	pointer, deferred := self.begin(FunctionOrdersTotal, 0, 0)
	if pointer != nil {
		self.calls.End()
	}
	return OrdersTotalResult{deferred}
}

func (self *Proxy) OrdersTotal() Int {
	returned, err := self.DeferOrdersTotal().Get()
	self.check(err)
	return returned
}

func (self OrdersTotalResult) Get() (Int, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(OrdersTotalResponse{}))); err != nil {
		return 0, fmt.Errorf("failed to get OrdersTotal result: %w", err)
	} else {
		reply := (*OrdersTotalResponse)(pointer)
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferOrderGetTicket(index Uint) OrderGetTicketResult {
	pointer, deferred := self.begin(FunctionOrderGetTicket,
		int(unsafe.Sizeof(OrderGetTicketRequest{})), 0)
	if pointer != nil {
		call := (*OrderGetTicketRequest)(pointer)
		call.Index = index
		self.calls.End()
	}
	return OrderGetTicketResult{deferred}
}

func (self *Proxy) OrderGetTicket(index Uint) Ulong {
	returned, err := self.DeferOrderGetTicket(index).Get()
	self.check(err)
	return returned
}

func (self OrderGetTicketResult) Get() (Ulong, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(OrderGetTicketResponse{}))); err != nil {
		return 0, fmt.Errorf("failed to get OrderGetTicket result: %w", err)
	} else {
		reply := (*OrderGetTicketResponse)(pointer)
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferOrderSelect(ticket Ulong) OrderSelectResult {
	pointer, deferred := self.begin(FunctionOrderSelect, int(unsafe.Sizeof(OrderSelectRequest{})), 0)
	if pointer != nil {
		call := (*OrderSelectRequest)(pointer)
		call.Ticket = ticket
		self.calls.End()
	}
	return OrderSelectResult{deferred}
}

func (self *Proxy) OrderSelect(ticket Ulong) bool {
	returned, err := self.DeferOrderSelect(ticket).Get()
	self.check(err)
	return returned
}

func (self OrderSelectResult) Get() (bool, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(OrderSelectResponse{}))); err != nil {
		return false, fmt.Errorf("failed to get OrderSelect result: %w", err)
	} else {
		reply := (*OrderSelectResponse)(pointer)
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferOrderGetInteger(
	property metatrader5.EnumOrderPropertyInteger) OrderGetIntegerResult {
	pointer, deferred := self.begin(FunctionOrderGetInteger,
		int(unsafe.Sizeof(OrderGetIntegerRequest{})), 0)
	if pointer != nil {
		call := (*OrderGetIntegerRequest)(pointer)
		call.Property = property
		self.calls.End()
	}
	return OrderGetIntegerResult{deferred}
}

func (self *Proxy) OrderGetInteger(property metatrader5.EnumOrderPropertyInteger) Long {
	returned, err := self.DeferOrderGetInteger(property).Get()
	self.check(err)
	return returned
}

func (self OrderGetIntegerResult) Get() (Long, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(OrderGetIntegerResponse{}))); err != nil {
		return 0, fmt.Errorf("failed to get OrderGetInteger result: %w", err)
	} else {
		reply := (*OrderGetIntegerResponse)(pointer)
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferOrderGetIntegerValue(
	property metatrader5.EnumOrderPropertyInteger) OrderGetIntegerValueResult {
	pointer, deferred := self.begin(FunctionOrderGetIntegerValue,
		int(unsafe.Sizeof(OrderGetIntegerValueRequest{})), 0)
	if pointer != nil {
		call := (*OrderGetIntegerValueRequest)(pointer)
		call.Property = property
		self.calls.End()
	}
	return OrderGetIntegerValueResult{deferred}
}

func (self *Proxy) OrderGetIntegerValue(property metatrader5.EnumOrderPropertyInteger,
	value *Long) bool {
	returned, err := self.DeferOrderGetIntegerValue(property).Get(value)
	self.check(err)
	return returned
}

func (self OrderGetIntegerValueResult) Get(value *Long) (bool, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(OrderGetIntegerValueResponse{}))); err != nil {
		return false, fmt.Errorf("failed to get OrderGetIntegerValue result: %w", err)
	} else {
		reply := (*OrderGetIntegerValueResponse)(pointer)
		if value != nil {
			*value = reply.Value
		}
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferOrderGetDouble(
	property metatrader5.EnumOrderPropertyDouble) OrderGetDoubleResult {
	pointer, deferred := self.begin(FunctionOrderGetDouble,
		int(unsafe.Sizeof(OrderGetDoubleRequest{})), 0)
	if pointer != nil {
		call := (*OrderGetDoubleRequest)(pointer)
		call.Property = property
		self.calls.End()
	}
	return OrderGetDoubleResult{deferred}
}

func (self *Proxy) OrderGetDouble(property metatrader5.EnumOrderPropertyDouble) Double {
	returned, err := self.DeferOrderGetDouble(property).Get()
	self.check(err)
	return returned
}

func (self OrderGetDoubleResult) Get() (Double, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(OrderGetDoubleResponse{}))); err != nil {
		return 0, fmt.Errorf("failed to get OrderGetDouble result: %w", err)
	} else {
		reply := (*OrderGetDoubleResponse)(pointer)
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferOrderGetDoubleValue(
	property metatrader5.EnumOrderPropertyDouble) OrderGetDoubleValueResult {
	pointer, deferred := self.begin(FunctionOrderGetDoubleValue,
		int(unsafe.Sizeof(OrderGetDoubleValueRequest{})), 0)
	if pointer != nil {
		call := (*OrderGetDoubleValueRequest)(pointer)
		call.Property = property
		self.calls.End()
	}
	return OrderGetDoubleValueResult{deferred}
}

func (self *Proxy) OrderGetDoubleValue(property metatrader5.EnumOrderPropertyDouble,
	value *Double) bool {
	returned, err := self.DeferOrderGetDoubleValue(property).Get(value)
	self.check(err)
	return returned
}

func (self OrderGetDoubleValueResult) Get(value *Double) (bool, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(OrderGetDoubleValueResponse{}))); err != nil {
		return false, fmt.Errorf("failed to get OrderGetDoubleValue result: %w", err)
	} else {
		reply := (*OrderGetDoubleValueResponse)(pointer)
		if value != nil {
			*value = reply.Value
		}
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferOrderGetString(
	property metatrader5.EnumOrderPropertyString) OrderGetStringResult {
	pointer, deferred := self.begin(FunctionOrderGetString,
		int(unsafe.Sizeof(OrderGetStringRequest{})), 0)
	if pointer != nil {
		call := (*OrderGetStringRequest)(pointer)
		call.Property = property
		self.calls.End()
	}
	return OrderGetStringResult{deferred}
}

func (self *Proxy) OrderGetString(property metatrader5.EnumOrderPropertyString) string {
	returned, err := self.DeferOrderGetString(property).Get()
	self.check(err)
	return returned
}

func (self OrderGetStringResult) Get() (string, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(OrderGetStringResponse{}))); err != nil {
		return "", fmt.Errorf("failed to get OrderGetString result: %w", err)
	} else {
		reply := (*OrderGetStringResponse)(pointer)
		if returned, err := self.text(reply.Returned); err != nil {
			return "", fmt.Errorf("failed to get OrderGetString result text: %w", err)
		} else {
			return returned, nil
		}
	}
}

func (self *Proxy) DeferOrderGetStringValue(
	property metatrader5.EnumOrderPropertyString) OrderGetStringValueResult {
	pointer, deferred := self.begin(FunctionOrderGetStringValue,
		int(unsafe.Sizeof(OrderGetStringValueRequest{})), 0)
	if pointer != nil {
		call := (*OrderGetStringValueRequest)(pointer)
		call.Property = property
		self.calls.End()
	}
	return OrderGetStringValueResult{deferred}
}

func (self *Proxy) OrderGetStringValue(property metatrader5.EnumOrderPropertyString,
	value *string) bool {
	returned, err := self.DeferOrderGetStringValue(property).Get(value)
	self.check(err)
	return returned
}

func (self OrderGetStringValueResult) Get(value *string) (bool, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(OrderGetStringValueResponse{}))); err != nil {
		return false, fmt.Errorf("failed to get OrderGetStringValue result: %w", err)
	} else {
		reply := (*OrderGetStringValueResponse)(pointer)
		if value != nil {
			if *value, err = self.text(reply.Value); err != nil {
				return false, fmt.Errorf("failed to get OrderGetStringValue value: %w", err)
			}
		}
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferPositionsTotal() PositionsTotalResult {
	pointer, deferred := self.begin(FunctionPositionsTotal, 0, 0)
	if pointer != nil {
		self.calls.End()
	}
	return PositionsTotalResult{deferred}
}

func (self *Proxy) PositionsTotal() Int {
	returned, err := self.DeferPositionsTotal().Get()
	self.check(err)
	return returned
}

func (self PositionsTotalResult) Get() (Int, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(PositionsTotalResponse{}))); err != nil {
		return 0, fmt.Errorf("failed to get PositionsTotal result: %w", err)
	} else {
		reply := (*PositionsTotalResponse)(pointer)
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferPositionGetSymbol(index Int) PositionGetSymbolResult {
	pointer, deferred := self.begin(FunctionPositionGetSymbol,
		int(unsafe.Sizeof(PositionGetSymbolRequest{})), 0)
	if pointer != nil {
		call := (*PositionGetSymbolRequest)(pointer)
		call.Index = index
		self.calls.End()
	}
	return PositionGetSymbolResult{deferred}
}

func (self *Proxy) PositionGetSymbol(index Int) string {
	returned, err := self.DeferPositionGetSymbol(index).Get()
	self.check(err)
	return returned
}

func (self PositionGetSymbolResult) Get() (string, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(PositionGetSymbolResponse{}))); err != nil {
		return "", fmt.Errorf("failed to get PositionGetSymbol result: %w", err)
	} else {
		reply := (*PositionGetSymbolResponse)(pointer)
		if returned, err := self.text(reply.Returned); err != nil {
			return "", fmt.Errorf("failed to get PositionGetSymbol result text: %w", err)
		} else {
			return returned, nil
		}
	}
}

func (self *Proxy) DeferPositionGetTicket(index Int) PositionGetTicketResult {
	pointer, deferred := self.begin(FunctionPositionGetTicket,
		int(unsafe.Sizeof(PositionGetTicketRequest{})), 0)
	if pointer != nil {
		call := (*PositionGetTicketRequest)(pointer)
		call.Index = index
		self.calls.End()
	}
	return PositionGetTicketResult{deferred}
}

func (self *Proxy) PositionGetTicket(index Int) Ulong {
	returned, err := self.DeferPositionGetTicket(index).Get()
	self.check(err)
	return returned
}

func (self PositionGetTicketResult) Get() (Ulong, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(PositionGetTicketResponse{}))); err != nil {
		return 0, fmt.Errorf("failed to get PositionGetTicket result: %w", err)
	} else {
		reply := (*PositionGetTicketResponse)(pointer)
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferPositionSelect(symbol string) PositionSelectResult {
	pointer, deferred := self.begin(FunctionPositionSelect,
		int(unsafe.Sizeof(PositionSelectRequest{})), len(symbol))
	if pointer != nil {
		call := (*PositionSelectRequest)(pointer)
		self.calls.Text(&call.Symbol, symbol)
		self.calls.End()
	}
	return PositionSelectResult{deferred}
}

func (self *Proxy) PositionSelect(symbol string) bool {
	returned, err := self.DeferPositionSelect(symbol).Get()
	self.check(err)
	return returned
}

func (self PositionSelectResult) Get() (bool, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(PositionSelectResponse{}))); err != nil {
		return false, fmt.Errorf("failed to get PositionSelect result: %w", err)
	} else {
		reply := (*PositionSelectResponse)(pointer)
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferPositionSelectByTicket(ticket Ulong) PositionSelectByTicketResult {
	pointer, deferred := self.begin(FunctionPositionSelectByTicket,
		int(unsafe.Sizeof(PositionSelectByTicketRequest{})), 0)
	if pointer != nil {
		call := (*PositionSelectByTicketRequest)(pointer)
		call.Ticket = ticket
		self.calls.End()
	}
	return PositionSelectByTicketResult{deferred}
}

func (self *Proxy) PositionSelectByTicket(ticket Ulong) bool {
	returned, err := self.DeferPositionSelectByTicket(ticket).Get()
	self.check(err)
	return returned
}

func (self PositionSelectByTicketResult) Get() (bool, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(PositionSelectByTicketResponse{}))); err != nil {
		return false, fmt.Errorf("failed to get PositionSelectByTicket result: %w", err)
	} else {
		reply := (*PositionSelectByTicketResponse)(pointer)
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferPositionGetInteger(
	property metatrader5.EnumPositionPropertyInteger) PositionGetIntegerResult {
	pointer, deferred := self.begin(FunctionPositionGetInteger,
		int(unsafe.Sizeof(PositionGetIntegerRequest{})), 0)
	if pointer != nil {
		call := (*PositionGetIntegerRequest)(pointer)
		call.Property = property
		self.calls.End()
	}
	return PositionGetIntegerResult{deferred}
}

func (self *Proxy) PositionGetInteger(property metatrader5.EnumPositionPropertyInteger) Long {
	returned, err := self.DeferPositionGetInteger(property).Get()
	self.check(err)
	return returned
}

func (self PositionGetIntegerResult) Get() (Long, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(PositionGetIntegerResponse{}))); err != nil {
		return 0, fmt.Errorf("failed to get PositionGetInteger result: %w", err)
	} else {
		reply := (*PositionGetIntegerResponse)(pointer)
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferPositionGetIntegerValue(
	property metatrader5.EnumPositionPropertyInteger) PositionGetIntegerValueResult {
	pointer, deferred := self.begin(FunctionPositionGetIntegerValue,
		int(unsafe.Sizeof(PositionGetIntegerValueRequest{})), 0)
	if pointer != nil {
		call := (*PositionGetIntegerValueRequest)(pointer)
		call.Property = property
		self.calls.End()
	}
	return PositionGetIntegerValueResult{deferred}
}

func (self *Proxy) PositionGetIntegerValue(property metatrader5.EnumPositionPropertyInteger,
	value *Long) bool {
	returned, err := self.DeferPositionGetIntegerValue(property).Get(value)
	self.check(err)
	return returned
}

func (self PositionGetIntegerValueResult) Get(value *Long) (bool, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(PositionGetIntegerValueResponse{}))); err != nil {
		return false, fmt.Errorf("failed to get PositionGetIntegerValue result: %w", err)
	} else {
		reply := (*PositionGetIntegerValueResponse)(pointer)
		if value != nil {
			*value = reply.Value
		}
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferPositionGetDouble(
	property metatrader5.EnumPositionPropertyDouble) PositionGetDoubleResult {
	pointer, deferred := self.begin(FunctionPositionGetDouble,
		int(unsafe.Sizeof(PositionGetDoubleRequest{})), 0)
	if pointer != nil {
		call := (*PositionGetDoubleRequest)(pointer)
		call.Property = property
		self.calls.End()
	}
	return PositionGetDoubleResult{deferred}
}

func (self *Proxy) PositionGetDouble(property metatrader5.EnumPositionPropertyDouble) Double {
	returned, err := self.DeferPositionGetDouble(property).Get()
	self.check(err)
	return returned
}

func (self PositionGetDoubleResult) Get() (Double, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(PositionGetDoubleResponse{}))); err != nil {
		return 0, fmt.Errorf("failed to get PositionGetDouble result: %w", err)
	} else {
		reply := (*PositionGetDoubleResponse)(pointer)
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferPositionGetDoubleValue(
	property metatrader5.EnumPositionPropertyDouble) PositionGetDoubleValueResult {
	pointer, deferred := self.begin(FunctionPositionGetDoubleValue,
		int(unsafe.Sizeof(PositionGetDoubleValueRequest{})), 0)
	if pointer != nil {
		call := (*PositionGetDoubleValueRequest)(pointer)
		call.Property = property
		self.calls.End()
	}
	return PositionGetDoubleValueResult{deferred}
}

func (self *Proxy) PositionGetDoubleValue(property metatrader5.EnumPositionPropertyDouble,
	value *Double) bool {
	returned, err := self.DeferPositionGetDoubleValue(property).Get(value)
	self.check(err)
	return returned
}

func (self PositionGetDoubleValueResult) Get(value *Double) (bool, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(PositionGetDoubleValueResponse{}))); err != nil {
		return false, fmt.Errorf("failed to get PositionGetDoubleValue result: %w", err)
	} else {
		reply := (*PositionGetDoubleValueResponse)(pointer)
		if value != nil {
			*value = reply.Value
		}
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferPositionGetString(
	property metatrader5.EnumPositionPropertyString) PositionGetStringResult {
	pointer, deferred := self.begin(FunctionPositionGetString,
		int(unsafe.Sizeof(PositionGetStringRequest{})), 0)
	if pointer != nil {
		call := (*PositionGetStringRequest)(pointer)
		call.Property = property
		self.calls.End()
	}
	return PositionGetStringResult{deferred}
}

func (self *Proxy) PositionGetString(property metatrader5.EnumPositionPropertyString) string {
	returned, err := self.DeferPositionGetString(property).Get()
	self.check(err)
	return returned
}

func (self PositionGetStringResult) Get() (string, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(PositionGetStringResponse{}))); err != nil {
		return "", fmt.Errorf("failed to get PositionGetString result: %w", err)
	} else {
		reply := (*PositionGetStringResponse)(pointer)
		if returned, err := self.text(reply.Returned); err != nil {
			return "", fmt.Errorf("failed to get PositionGetString result text: %w", err)
		} else {
			return returned, nil
		}
	}
}

func (self *Proxy) DeferPositionGetStringValue(
	property metatrader5.EnumPositionPropertyString) PositionGetStringValueResult {
	pointer, deferred := self.begin(FunctionPositionGetStringValue,
		int(unsafe.Sizeof(PositionGetStringValueRequest{})), 0)
	if pointer != nil {
		call := (*PositionGetStringValueRequest)(pointer)
		call.Property = property
		self.calls.End()
	}
	return PositionGetStringValueResult{deferred}
}

func (self *Proxy) PositionGetStringValue(property metatrader5.EnumPositionPropertyString,
	value *string) bool {
	returned, err := self.DeferPositionGetStringValue(property).Get(value)
	self.check(err)
	return returned
}

func (self PositionGetStringValueResult) Get(value *string) (bool, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(PositionGetStringValueResponse{}))); err != nil {
		return false, fmt.Errorf("failed to get PositionGetStringValue result: %w", err)
	} else {
		reply := (*PositionGetStringValueResponse)(pointer)
		if value != nil {
			if *value, err = self.text(reply.Value); err != nil {
				return false, fmt.Errorf("failed to get PositionGetStringValue value: %w", err)
			}
		}
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferHistorySelect(from, to Datetime) HistorySelectResult {
	pointer, deferred := self.begin(FunctionHistorySelect,
		int(unsafe.Sizeof(HistorySelectRequest{})), 0)
	if pointer != nil {
		call := (*HistorySelectRequest)(pointer)
		call.From = from
		call.To = to
		self.calls.End()
	}
	return HistorySelectResult{deferred}
}

func (self *Proxy) HistorySelect(from, to Datetime) bool {
	returned, err := self.DeferHistorySelect(from, to).Get()
	self.check(err)
	return returned
}

func (self HistorySelectResult) Get() (bool, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(HistorySelectResponse{}))); err != nil {
		return false, fmt.Errorf("failed to get HistorySelect result: %w", err)
	} else {
		reply := (*HistorySelectResponse)(pointer)
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferHistorySelectByPosition(positionID Ulong) HistorySelectByPositionResult {
	pointer, deferred := self.begin(FunctionHistorySelectByPosition,
		int(unsafe.Sizeof(HistorySelectByPositionRequest{})), 0)
	if pointer != nil {
		call := (*HistorySelectByPositionRequest)(pointer)
		call.PositionID = positionID
		self.calls.End()
	}
	return HistorySelectByPositionResult{deferred}
}

func (self *Proxy) HistorySelectByPosition(positionID Ulong) bool {
	returned, err := self.DeferHistorySelectByPosition(positionID).Get()
	self.check(err)
	return returned
}

func (self HistorySelectByPositionResult) Get() (bool, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(HistorySelectByPositionResponse{}))); err != nil {
		return false, fmt.Errorf("failed to get HistorySelectByPosition result: %w", err)
	} else {
		reply := (*HistorySelectByPositionResponse)(pointer)
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferHistoryOrderSelect(ticket Ulong) HistoryOrderSelectResult {
	pointer, deferred := self.begin(FunctionHistoryOrderSelect,
		int(unsafe.Sizeof(HistoryOrderSelectRequest{})), 0)
	if pointer != nil {
		call := (*HistoryOrderSelectRequest)(pointer)
		call.Ticket = ticket
		self.calls.End()
	}
	return HistoryOrderSelectResult{deferred}
}

func (self *Proxy) HistoryOrderSelect(ticket Ulong) bool {
	returned, err := self.DeferHistoryOrderSelect(ticket).Get()
	self.check(err)
	return returned
}

func (self HistoryOrderSelectResult) Get() (bool, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(HistoryOrderSelectResponse{}))); err != nil {
		return false, fmt.Errorf("failed to get HistoryOrderSelect result: %w", err)
	} else {
		reply := (*HistoryOrderSelectResponse)(pointer)
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferHistoryDealSelect(ticket Ulong) HistoryDealSelectResult {
	pointer, deferred := self.begin(FunctionHistoryDealSelect,
		int(unsafe.Sizeof(HistoryDealSelectRequest{})), 0)
	if pointer != nil {
		call := (*HistoryDealSelectRequest)(pointer)
		call.Ticket = ticket
		self.calls.End()
	}
	return HistoryDealSelectResult{deferred}
}

func (self *Proxy) HistoryDealSelect(ticket Ulong) bool {
	returned, err := self.DeferHistoryDealSelect(ticket).Get()
	self.check(err)
	return returned
}

func (self HistoryDealSelectResult) Get() (bool, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(HistoryDealSelectResponse{}))); err != nil {
		return false, fmt.Errorf("failed to get HistoryDealSelect result: %w", err)
	} else {
		reply := (*HistoryDealSelectResponse)(pointer)
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferHistoryOrdersTotal() HistoryOrdersTotalResult {
	pointer, deferred := self.begin(FunctionHistoryOrdersTotal, 0, 0)
	if pointer != nil {
		self.calls.End()
	}
	return HistoryOrdersTotalResult{deferred}
}

func (self *Proxy) HistoryOrdersTotal() Int {
	returned, err := self.DeferHistoryOrdersTotal().Get()
	self.check(err)
	return returned
}

func (self HistoryOrdersTotalResult) Get() (Int, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(HistoryOrdersTotalResponse{}))); err != nil {
		return 0, fmt.Errorf("failed to get HistoryOrdersTotal result: %w", err)
	} else {
		reply := (*HistoryOrdersTotalResponse)(pointer)
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferHistoryOrderGetTicket(index Int) HistoryOrderGetTicketResult {
	pointer, deferred := self.begin(FunctionHistoryOrderGetTicket,
		int(unsafe.Sizeof(HistoryOrderGetTicketRequest{})), 0)
	if pointer != nil {
		call := (*HistoryOrderGetTicketRequest)(pointer)
		call.Index = index
		self.calls.End()
	}
	return HistoryOrderGetTicketResult{deferred}
}

func (self *Proxy) HistoryOrderGetTicket(index Int) Ulong {
	returned, err := self.DeferHistoryOrderGetTicket(index).Get()
	self.check(err)
	return returned
}

func (self HistoryOrderGetTicketResult) Get() (Ulong, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(HistoryOrderGetTicketResponse{}))); err != nil {
		return 0, fmt.Errorf("failed to get HistoryOrderGetTicket result: %w", err)
	} else {
		reply := (*HistoryOrderGetTicketResponse)(pointer)
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferHistoryDealsTotal() HistoryDealsTotalResult {
	pointer, deferred := self.begin(FunctionHistoryDealsTotal, 0, 0)
	if pointer != nil {
		self.calls.End()
	}
	return HistoryDealsTotalResult{deferred}
}

func (self *Proxy) HistoryDealsTotal() Int {
	returned, err := self.DeferHistoryDealsTotal().Get()
	self.check(err)
	return returned
}

func (self HistoryDealsTotalResult) Get() (Int, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(HistoryDealsTotalResponse{}))); err != nil {
		return 0, fmt.Errorf("failed to get HistoryDealsTotal result: %w", err)
	} else {
		reply := (*HistoryDealsTotalResponse)(pointer)
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferHistoryDealGetTicket(index Int) HistoryDealGetTicketResult {
	pointer, deferred := self.begin(FunctionHistoryDealGetTicket,
		int(unsafe.Sizeof(HistoryDealGetTicketRequest{})), 0)
	if pointer != nil {
		call := (*HistoryDealGetTicketRequest)(pointer)
		call.Index = index
		self.calls.End()
	}
	return HistoryDealGetTicketResult{deferred}
}

func (self *Proxy) HistoryDealGetTicket(index Int) Ulong {
	returned, err := self.DeferHistoryDealGetTicket(index).Get()
	self.check(err)
	return returned
}

func (self HistoryDealGetTicketResult) Get() (Ulong, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(HistoryDealGetTicketResponse{}))); err != nil {
		return 0, fmt.Errorf("failed to get HistoryDealGetTicket result: %w", err)
	} else {
		reply := (*HistoryDealGetTicketResponse)(pointer)
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferHistoryOrderGetInteger(ticket Ulong,
	property metatrader5.EnumOrderPropertyInteger) HistoryOrderGetIntegerResult {
	pointer, deferred := self.begin(FunctionHistoryOrderGetInteger,
		int(unsafe.Sizeof(HistoryOrderGetIntegerRequest{})), 0)
	if pointer != nil {
		call := (*HistoryOrderGetIntegerRequest)(pointer)
		call.Ticket = ticket
		call.Property = property
		self.calls.End()
	}
	return HistoryOrderGetIntegerResult{deferred}
}

func (self *Proxy) HistoryOrderGetInteger(ticket Ulong,
	property metatrader5.EnumOrderPropertyInteger) Long {
	returned, err := self.DeferHistoryOrderGetInteger(ticket, property).Get()
	self.check(err)
	return returned
}

func (self HistoryOrderGetIntegerResult) Get() (Long, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(HistoryOrderGetIntegerResponse{}))); err != nil {
		return 0, fmt.Errorf("failed to get HistoryOrderGetInteger result: %w", err)
	} else {
		reply := (*HistoryOrderGetIntegerResponse)(pointer)
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferHistoryOrderGetIntegerValue(ticket Ulong,
	property metatrader5.EnumOrderPropertyInteger) HistoryOrderGetIntegerValueResult {
	pointer, deferred := self.begin(FunctionHistoryOrderGetIntegerValue,
		int(unsafe.Sizeof(HistoryOrderGetIntegerValueRequest{})), 0)
	if pointer != nil {
		call := (*HistoryOrderGetIntegerValueRequest)(pointer)
		call.Ticket = ticket
		call.Property = property
		self.calls.End()
	}
	return HistoryOrderGetIntegerValueResult{deferred}
}

func (self *Proxy) HistoryOrderGetIntegerValue(ticket Ulong,
	property metatrader5.EnumOrderPropertyInteger, value *Long) bool {
	returned, err := self.DeferHistoryOrderGetIntegerValue(ticket, property).Get(value)
	self.check(err)
	return returned
}

func (self HistoryOrderGetIntegerValueResult) Get(value *Long) (bool, error) {
	if pointer,
		err := self.fixed(int(unsafe.Sizeof(HistoryOrderGetIntegerValueResponse{}))); err != nil {
		return false, fmt.Errorf("failed to get HistoryOrderGetIntegerValue result: %w", err)
	} else {
		reply := (*HistoryOrderGetIntegerValueResponse)(pointer)
		if value != nil {
			*value = reply.Value
		}
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferHistoryOrderGetDouble(ticket Ulong,
	property metatrader5.EnumOrderPropertyDouble) HistoryOrderGetDoubleResult {
	pointer, deferred := self.begin(FunctionHistoryOrderGetDouble,
		int(unsafe.Sizeof(HistoryOrderGetDoubleRequest{})), 0)
	if pointer != nil {
		call := (*HistoryOrderGetDoubleRequest)(pointer)
		call.Ticket = ticket
		call.Property = property
		self.calls.End()
	}
	return HistoryOrderGetDoubleResult{deferred}
}

func (self *Proxy) HistoryOrderGetDouble(ticket Ulong,
	property metatrader5.EnumOrderPropertyDouble) Double {
	returned, err := self.DeferHistoryOrderGetDouble(ticket, property).Get()
	self.check(err)
	return returned
}

func (self HistoryOrderGetDoubleResult) Get() (Double, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(HistoryOrderGetDoubleResponse{}))); err != nil {
		return 0, fmt.Errorf("failed to get HistoryOrderGetDouble result: %w", err)
	} else {
		reply := (*HistoryOrderGetDoubleResponse)(pointer)
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferHistoryOrderGetDoubleValue(ticket Ulong,
	property metatrader5.EnumOrderPropertyDouble) HistoryOrderGetDoubleValueResult {
	pointer, deferred := self.begin(FunctionHistoryOrderGetDoubleValue,
		int(unsafe.Sizeof(HistoryOrderGetDoubleValueRequest{})), 0)
	if pointer != nil {
		call := (*HistoryOrderGetDoubleValueRequest)(pointer)
		call.Ticket = ticket
		call.Property = property
		self.calls.End()
	}
	return HistoryOrderGetDoubleValueResult{deferred}
}

func (self *Proxy) HistoryOrderGetDoubleValue(ticket Ulong,
	property metatrader5.EnumOrderPropertyDouble, value *Double) bool {
	returned, err := self.DeferHistoryOrderGetDoubleValue(ticket, property).Get(value)
	self.check(err)
	return returned
}

func (self HistoryOrderGetDoubleValueResult) Get(value *Double) (bool, error) {
	if pointer,
		err := self.fixed(int(unsafe.Sizeof(HistoryOrderGetDoubleValueResponse{}))); err != nil {
		return false, fmt.Errorf("failed to get HistoryOrderGetDoubleValue result: %w", err)
	} else {
		reply := (*HistoryOrderGetDoubleValueResponse)(pointer)
		if value != nil {
			*value = reply.Value
		}
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferHistoryOrderGetString(ticket Ulong,
	property metatrader5.EnumOrderPropertyString) HistoryOrderGetStringResult {
	pointer, deferred := self.begin(FunctionHistoryOrderGetString,
		int(unsafe.Sizeof(HistoryOrderGetStringRequest{})), 0)
	if pointer != nil {
		call := (*HistoryOrderGetStringRequest)(pointer)
		call.Ticket = ticket
		call.Property = property
		self.calls.End()
	}
	return HistoryOrderGetStringResult{deferred}
}

func (self *Proxy) HistoryOrderGetString(ticket Ulong,
	property metatrader5.EnumOrderPropertyString) string {
	returned, err := self.DeferHistoryOrderGetString(ticket, property).Get()
	self.check(err)
	return returned
}

func (self HistoryOrderGetStringResult) Get() (string, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(HistoryOrderGetStringResponse{}))); err != nil {
		return "", fmt.Errorf("failed to get HistoryOrderGetString result: %w", err)
	} else {
		reply := (*HistoryOrderGetStringResponse)(pointer)
		if returned, err := self.text(reply.Returned); err != nil {
			return "", fmt.Errorf("failed to get HistoryOrderGetString result text: %w", err)
		} else {
			return returned, nil
		}
	}
}

func (self *Proxy) DeferHistoryOrderGetStringValue(ticket Ulong,
	property metatrader5.EnumOrderPropertyString) HistoryOrderGetStringValueResult {
	pointer, deferred := self.begin(FunctionHistoryOrderGetStringValue,
		int(unsafe.Sizeof(HistoryOrderGetStringValueRequest{})), 0)
	if pointer != nil {
		call := (*HistoryOrderGetStringValueRequest)(pointer)
		call.Ticket = ticket
		call.Property = property
		self.calls.End()
	}
	return HistoryOrderGetStringValueResult{deferred}
}

func (self *Proxy) HistoryOrderGetStringValue(ticket Ulong,
	property metatrader5.EnumOrderPropertyString, value *string) bool {
	returned, err := self.DeferHistoryOrderGetStringValue(ticket, property).Get(value)
	self.check(err)
	return returned
}

func (self HistoryOrderGetStringValueResult) Get(value *string) (bool, error) {
	if pointer,
		err := self.fixed(int(unsafe.Sizeof(HistoryOrderGetStringValueResponse{}))); err != nil {
		return false, fmt.Errorf("failed to get HistoryOrderGetStringValue result: %w", err)
	} else {
		reply := (*HistoryOrderGetStringValueResponse)(pointer)
		if value != nil {
			if *value, err = self.text(reply.Value); err != nil {
				return false, fmt.Errorf("failed to get HistoryOrderGetStringValue value: %w", err)
			}
		}
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferHistoryDealGetInteger(ticket Ulong,
	property metatrader5.EnumDealPropertyInteger) HistoryDealGetIntegerResult {
	pointer, deferred := self.begin(FunctionHistoryDealGetInteger,
		int(unsafe.Sizeof(HistoryDealGetIntegerRequest{})), 0)
	if pointer != nil {
		call := (*HistoryDealGetIntegerRequest)(pointer)
		call.Ticket = ticket
		call.Property = property
		self.calls.End()
	}
	return HistoryDealGetIntegerResult{deferred}
}

func (self *Proxy) HistoryDealGetInteger(ticket Ulong,
	property metatrader5.EnumDealPropertyInteger) Long {
	returned, err := self.DeferHistoryDealGetInteger(ticket, property).Get()
	self.check(err)
	return returned
}

func (self HistoryDealGetIntegerResult) Get() (Long, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(HistoryDealGetIntegerResponse{}))); err != nil {
		return 0, fmt.Errorf("failed to get HistoryDealGetInteger result: %w", err)
	} else {
		reply := (*HistoryDealGetIntegerResponse)(pointer)
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferHistoryDealGetIntegerValue(ticket Ulong,
	property metatrader5.EnumDealPropertyInteger) HistoryDealGetIntegerValueResult {
	pointer, deferred := self.begin(FunctionHistoryDealGetIntegerValue,
		int(unsafe.Sizeof(HistoryDealGetIntegerValueRequest{})), 0)
	if pointer != nil {
		call := (*HistoryDealGetIntegerValueRequest)(pointer)
		call.Ticket = ticket
		call.Property = property
		self.calls.End()
	}
	return HistoryDealGetIntegerValueResult{deferred}
}

func (self *Proxy) HistoryDealGetIntegerValue(ticket Ulong,
	property metatrader5.EnumDealPropertyInteger, value *Long) bool {
	returned, err := self.DeferHistoryDealGetIntegerValue(ticket, property).Get(value)
	self.check(err)
	return returned
}

func (self HistoryDealGetIntegerValueResult) Get(value *Long) (bool, error) {
	if pointer,
		err := self.fixed(int(unsafe.Sizeof(HistoryDealGetIntegerValueResponse{}))); err != nil {
		return false, fmt.Errorf("failed to get HistoryDealGetIntegerValue result: %w", err)
	} else {
		reply := (*HistoryDealGetIntegerValueResponse)(pointer)
		if value != nil {
			*value = reply.Value
		}
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferHistoryDealGetDouble(ticket Ulong,
	property metatrader5.EnumDealPropertyDouble) HistoryDealGetDoubleResult {
	pointer, deferred := self.begin(FunctionHistoryDealGetDouble,
		int(unsafe.Sizeof(HistoryDealGetDoubleRequest{})), 0)
	if pointer != nil {
		call := (*HistoryDealGetDoubleRequest)(pointer)
		call.Ticket = ticket
		call.Property = property
		self.calls.End()
	}
	return HistoryDealGetDoubleResult{deferred}
}

func (self *Proxy) HistoryDealGetDouble(ticket Ulong,
	property metatrader5.EnumDealPropertyDouble) Double {
	returned, err := self.DeferHistoryDealGetDouble(ticket, property).Get()
	self.check(err)
	return returned
}

func (self HistoryDealGetDoubleResult) Get() (Double, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(HistoryDealGetDoubleResponse{}))); err != nil {
		return 0, fmt.Errorf("failed to get HistoryDealGetDouble result: %w", err)
	} else {
		reply := (*HistoryDealGetDoubleResponse)(pointer)
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferHistoryDealGetDoubleValue(ticket Ulong,
	property metatrader5.EnumDealPropertyDouble) HistoryDealGetDoubleValueResult {
	pointer, deferred := self.begin(FunctionHistoryDealGetDoubleValue,
		int(unsafe.Sizeof(HistoryDealGetDoubleValueRequest{})), 0)
	if pointer != nil {
		call := (*HistoryDealGetDoubleValueRequest)(pointer)
		call.Ticket = ticket
		call.Property = property
		self.calls.End()
	}
	return HistoryDealGetDoubleValueResult{deferred}
}

func (self *Proxy) HistoryDealGetDoubleValue(ticket Ulong,
	property metatrader5.EnumDealPropertyDouble, value *Double) bool {
	returned, err := self.DeferHistoryDealGetDoubleValue(ticket, property).Get(value)
	self.check(err)
	return returned
}

func (self HistoryDealGetDoubleValueResult) Get(value *Double) (bool, error) {
	if pointer,
		err := self.fixed(int(unsafe.Sizeof(HistoryDealGetDoubleValueResponse{}))); err != nil {
		return false, fmt.Errorf("failed to get HistoryDealGetDoubleValue result: %w", err)
	} else {
		reply := (*HistoryDealGetDoubleValueResponse)(pointer)
		if value != nil {
			*value = reply.Value
		}
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferHistoryDealGetString(ticket Ulong,
	property metatrader5.EnumDealPropertyString) HistoryDealGetStringResult {
	pointer, deferred := self.begin(FunctionHistoryDealGetString,
		int(unsafe.Sizeof(HistoryDealGetStringRequest{})), 0)
	if pointer != nil {
		call := (*HistoryDealGetStringRequest)(pointer)
		call.Ticket = ticket
		call.Property = property
		self.calls.End()
	}
	return HistoryDealGetStringResult{deferred}
}

func (self *Proxy) HistoryDealGetString(ticket Ulong,
	property metatrader5.EnumDealPropertyString) string {
	returned, err := self.DeferHistoryDealGetString(ticket, property).Get()
	self.check(err)
	return returned
}

func (self HistoryDealGetStringResult) Get() (string, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(HistoryDealGetStringResponse{}))); err != nil {
		return "", fmt.Errorf("failed to get HistoryDealGetString result: %w", err)
	} else {
		reply := (*HistoryDealGetStringResponse)(pointer)
		if returned, err := self.text(reply.Returned); err != nil {
			return "", fmt.Errorf("failed to get HistoryDealGetString result text: %w", err)
		} else {
			return returned, nil
		}
	}
}

func (self *Proxy) DeferHistoryDealGetStringValue(ticket Ulong,
	property metatrader5.EnumDealPropertyString) HistoryDealGetStringValueResult {
	pointer, deferred := self.begin(FunctionHistoryDealGetStringValue,
		int(unsafe.Sizeof(HistoryDealGetStringValueRequest{})), 0)
	if pointer != nil {
		call := (*HistoryDealGetStringValueRequest)(pointer)
		call.Ticket = ticket
		call.Property = property
		self.calls.End()
	}
	return HistoryDealGetStringValueResult{deferred}
}

func (self *Proxy) HistoryDealGetStringValue(ticket Ulong,
	property metatrader5.EnumDealPropertyString, value *string) bool {
	returned, err := self.DeferHistoryDealGetStringValue(ticket, property).Get(value)
	self.check(err)
	return returned
}

func (self HistoryDealGetStringValueResult) Get(value *string) (bool, error) {
	if pointer,
		err := self.fixed(int(unsafe.Sizeof(HistoryDealGetStringValueResponse{}))); err != nil {
		return false, fmt.Errorf("failed to get HistoryDealGetStringValue result: %w", err)
	} else {
		reply := (*HistoryDealGetStringValueResponse)(pointer)
		if value != nil {
			if *value, err = self.text(reply.Value); err != nil {
				return false, fmt.Errorf("failed to get HistoryDealGetStringValue value: %w", err)
			}
		}
		return reply.Returned, nil
	}
}
