package virtual

import "orion.io/tools/metabox/pkg/market/providers/mt5/types"

var _ types.Trading = &Virtual{}

func success(retcode EnumTradeRetcodes) bool {
	return retcode == types.TradeRetcodeDone || retcode == types.TradeRetcodeDonePartial ||
		retcode == types.TradeRetcodePlaced
}

func comment(retcode EnumTradeRetcodes) string {
	switch retcode {
	case 0, types.TradeRetcodeDone:
		return "Request executed"
	case types.TradeRetcodeDonePartial:
		return "Request executed partially"
	case types.TradeRetcodePlaced:
		return "Order placed"
	case types.TradeRetcodeRequote:
		return "Requote"
	case types.TradeRetcodeReject:
		return "Request rejected"
	case types.TradeRetcodeInvalid:
		return "Invalid request"
	case types.TradeRetcodeInvalidVolume:
		return "Invalid volume"
	case types.TradeRetcodeInvalidPrice:
		return "Invalid price"
	case types.TradeRetcodeInvalidStops:
		return "Invalid stops"
	case types.TradeRetcodeTradeDisabled:
		return "Trade is disabled"
	case types.TradeRetcodeNoMoney:
		return "Not enough money"
	case types.TradeRetcodePriceOff:
		return "No quotes to process the request"
	case types.TradeRetcodeInvalidExpiration:
		return "Invalid expiration"
	case types.TradeRetcodeNoChanges:
		return "No changes in request"
	case types.TradeRetcodeFrozen:
		return "Order or position frozen"
	case types.TradeRetcodeInvalidFill:
		return "Invalid order filling type"
	case types.TradeRetcodeLimitOrders:
		return "Limit of pending orders reached"
	case types.TradeRetcodeLimitVolume:
		return "Volume limit reached"
	case types.TradeRetcodeInvalidOrder:
		return "Invalid or prohibited order type"
	case types.TradeRetcodePositionClosed:
		return "Position already closed"
	case types.TradeRetcodeInvalidCloseVolume:
		return "Close volume exceeds position volume"
	case types.TradeRetcodeLongOnly:
		return "Only long positions are allowed"
	case types.TradeRetcodeShortOnly:
		return "Only short positions are allowed"
	case types.TradeRetcodeCloseOnly:
		return "Only position closing is allowed"
	case types.TradeRetcodeFifoClose:
		return "Position closing is allowed only by FIFO rule"
	}
	return "Unknown error"
}

func (self *Virtual) OrderCalcMargin(action EnumOrderType, symbol string, volume, price Double,
	margin *Double) bool {
	index, ok := self.index[symbol]
	if !ok {
		self.setError(types.ErrMarketUnknownSymbol)
		return false
	} else if margin == nil || action < types.OrderTypeBuy ||
		action > types.OrderTypeSellStopLimit || volume <= 0 {
		self.setError(types.ErrInvalidParameter)
		return false
	}
	kind := orderType((&order{kind: action}).buy())
	if result, ok := self.margin(&self.markets[index], kind, volume, price); ok {
		*margin = result
		return true
	}
	self.setError(types.ErrTradeCalcFailed)
	return false
}

func (self *Virtual) OrderCalcProfit(action EnumOrderType, symbol string, volume, openPrice,
	closePrice Double, profit *Double) bool {
	index, ok := self.index[symbol]
	if !ok {
		self.setError(types.ErrMarketUnknownSymbol)
		return false
	} else if profit == nil || action != types.OrderTypeBuy &&
		action != types.OrderTypeSell {
		self.setError(types.ErrInvalidParameter)
		return false
	}
	buy := action == types.OrderTypeBuy
	if result, ok := self.profit(&self.markets[index], buy, volume, openPrice, closePrice); ok {
		*profit = result
		return true
	}
	self.setError(types.ErrTradeCalcFailed)
	return false
}

func (self *Virtual) OrderCheck(request *MqlTradeRequest, result *MqlTradeCheckResult) bool {
	if request == nil || result == nil {
		self.setError(types.ErrInvalidParameter)
		return false
	}
	var trade MqlTradeResult
	*result = MqlTradeCheckResult{}
	retcode := self.process(request, &trade, result)
	result.Retcode, result.Comment = Uint(retcode), comment(retcode)
	if retcode != 0 {
		self.setError(types.ErrTradeSendFailed)
		return false
	}
	return true
}

func (self *Virtual) OrderSend(request *MqlTradeRequest, result *MqlTradeResult) bool {
	if request == nil || result == nil {
		self.setError(types.ErrInvalidParameter)
		return false
	}
	self.requestID++
	*result = MqlTradeResult{}
	retcode := self.process(request, result, nil)
	result.Retcode, result.Comment, result.RequestId = Uint(retcode), comment(retcode), self.requestID
	self.emitRequest(request, result)
	if !success(retcode) {
		self.setError(types.ErrTradeSendFailed)
		return false
	}
	return true
}

func (self *Virtual) OrderSendAsync(request *MqlTradeRequest, result *MqlTradeResult) bool {
	if !self.OrderSend(request, result) {
		return false
	}
	*result = MqlTradeResult{Retcode: Uint(types.TradeRetcodePlaced),
		Comment: comment(types.TradeRetcodePlaced), RequestId: self.requestID}
	return true
}

func (self *Virtual) OrdersTotal() Int {
	return Int(len(self.orders))
}

func (self *Virtual) OrderGetTicket(index Int) Ulong {
	if index < 0 || int(index) >= len(self.orders) {
		self.selection.orderSelected = false
		self.setError(types.ErrTradeOrderNotFound)
		return 0
	}
	self.selection.order, self.selection.orderSelected = self.orders[index], true
	return self.selection.order.ticket
}

func (self *Virtual) OrderSelect(ticket Ulong) bool {
	if idx := self.findOrder(ticket); idx >= 0 {
		self.selection.order, self.selection.orderSelected = self.orders[idx], true
		return true
	}
	self.selection.orderSelected = false
	self.setError(types.ErrTradeOrderNotFound)
	return false
}

func (self *Virtual) OrderGetInteger(property types.EnumOrderPropertyInteger) Long {
	var result Long
	self.OrderGetIntegerValue(property, &result)
	return result
}

func (self *Virtual) OrderGetIntegerValue(property types.EnumOrderPropertyInteger,
	value *Long) bool {
	if !self.selection.orderSelected {
		self.setError(types.ErrTradeOrderNotFound)
		return false
	}
	return self.orderInteger(&self.selection.order, property, value)
}

func (self *Virtual) OrderGetDouble(property types.EnumOrderPropertyDouble) Double {
	var result Double
	self.OrderGetDoubleValue(property, &result)
	return result
}

func (self *Virtual) OrderGetDoubleValue(property types.EnumOrderPropertyDouble,
	value *Double) bool {
	if !self.selection.orderSelected {
		self.setError(types.ErrTradeOrderNotFound)
		return false
	}
	return self.orderDouble(&self.selection.order, property, value)
}

func (self *Virtual) OrderGetString(property types.EnumOrderPropertyString) string {
	var result string
	self.OrderGetStringValue(property, &result)
	return result
}

func (self *Virtual) OrderGetStringValue(property types.EnumOrderPropertyString,
	value *string) bool {
	if !self.selection.orderSelected {
		self.setError(types.ErrTradeOrderNotFound)
		return false
	}
	return self.orderString(&self.selection.order, property, value)
}

func (self *Virtual) PositionsTotal() Int {
	return Int(len(self.positions))
}

func (self *Virtual) PositionGetSymbol(index Int) string {
	if self.PositionGetTicket(index) == 0 {
		return ""
	}
	return self.selection.position.name
}

func (self *Virtual) PositionGetTicket(index Int) Ulong {
	if index < 0 || int(index) >= len(self.positions) {
		self.selection.positionSelected = false
		self.setError(types.ErrTradePositionNotFound)
		return 0
	}
	self.selection.position, self.selection.positionSelected = self.positions[index], true
	return self.selection.position.ticket
}

func (self *Virtual) PositionSelect(symbol string) bool {
	if index, ok := self.index[symbol]; ok {
		if idx := self.symbolPosition(index); idx >= 0 {
			self.selection.position, self.selection.positionSelected = self.positions[idx], true
			return true
		}
	}
	self.selection.positionSelected = false
	self.setError(types.ErrTradePositionNotFound)
	return false
}

func (self *Virtual) PositionSelectByTicket(ticket Ulong) bool {
	if idx := self.findPosition(ticket); idx >= 0 {
		self.selection.position, self.selection.positionSelected = self.positions[idx], true
		return true
	}
	self.selection.positionSelected = false
	self.setError(types.ErrTradePositionNotFound)
	return false
}

func (self *Virtual) PositionGetInteger(property types.EnumPositionPropertyInteger) Long {
	var result Long
	self.PositionGetIntegerValue(property, &result)
	return result
}

func (self *Virtual) PositionGetIntegerValue(property types.EnumPositionPropertyInteger,
	value *Long) bool {
	if !self.selection.positionSelected {
		self.setError(types.ErrTradePositionNotFound)
		return false
	}
	position := &self.selection.position
	switch property {
	case types.PositionTicket:
		*value = Long(position.ticket)
	case types.PositionTime:
		*value = Long(position.time)
	case types.PositionTimeMsc:
		*value = position.timeMsc
	case types.PositionTimeUpdate:
		*value = Long(position.timeUpdate)
	case types.PositionTimeUpdateMsc:
		*value = position.updateMsc
	case types.PositionType:
		*value = Long(position.kind())
	case types.PositionMagic:
		*value = Long(position.magic)
	case types.PositionIdentifier:
		*value = Long(position.identifier)
	case types.PositionReason:
		*value = Long(position.reason)
	default:
		self.setError(types.ErrTradeWrongProperty)
		return false
	}
	return true
}

func (self *Virtual) PositionGetDouble(property types.EnumPositionPropertyDouble) Double {
	var result Double
	self.PositionGetDoubleValue(property, &result)
	return result
}

func (self *Virtual) PositionGetDoubleValue(property types.EnumPositionPropertyDouble,
	value *Double) bool {
	if !self.selection.positionSelected {
		self.setError(types.ErrTradePositionNotFound)
		return false
	}
	position := &self.selection.position
	switch property {
	case types.PositionVolume:
		*value = position.volume
	case types.PositionPriceOpen:
		*value = position.priceOpen
	case types.PositionSl:
		*value = position.sl
	case types.PositionTp:
		*value = position.tp
	case types.PositionPriceCurrent:
		*value = position.price
	case types.PositionSwap:
		*value = position.swap
	case types.PositionProfit:
		*value = position.profit
	case types.PositionCommission:
		*value = 0
	default:
		self.setError(types.ErrTradeWrongProperty)
		return false
	}
	return true
}

func (self *Virtual) PositionGetString(property types.EnumPositionPropertyString) string {
	var result string
	self.PositionGetStringValue(property, &result)
	return result
}

func (self *Virtual) PositionGetStringValue(property types.EnumPositionPropertyString,
	value *string) bool {
	if !self.selection.positionSelected {
		self.setError(types.ErrTradePositionNotFound)
		return false
	}
	switch property {
	case types.PositionSymbol:
		*value = self.selection.position.name
	case types.PositionComment:
		*value = self.selection.position.comment
	case types.PositionExternalId:
		*value = ""
	default:
		self.setError(types.ErrTradeWrongProperty)
		return false
	}
	return true
}

func (self *Virtual) HistorySelect(from, to Datetime) bool {
	if from > to {
		self.setError(types.ErrInvalidParameter)
		return false
	}
	selection := &self.selection
	selection.ordersMark, selection.dealsMark = selection.ordersMark+1, selection.dealsMark+1
	selection.orders, selection.deals = selection.orders[:0], selection.deals[:0]
	for index := range self.history {
		if item := &self.history[index]; item.timeSetup >= from && item.timeSetup <= to {
			item.mark = selection.ordersMark
			selection.orders = append(selection.orders, index)
		}
	}
	for index := range self.deals {
		if item := &self.deals[index]; item.time >= from && item.time <= to {
			item.mark = selection.dealsMark
			selection.deals = append(selection.deals, index)
		}
	}
	return true
}

func (self *Virtual) HistorySelectByPosition(positionID Ulong) bool {
	selection := &self.selection
	selection.ordersMark, selection.dealsMark = selection.ordersMark+1, selection.dealsMark+1
	selection.orders, selection.deals = selection.orders[:0], selection.deals[:0]
	for index := range self.history {
		if item := &self.history[index]; item.positionID == positionID ||
			item.positionByID == positionID {
			item.mark = selection.ordersMark
			selection.orders = append(selection.orders, index)
		}
	}
	for index := range self.deals {
		if item := &self.deals[index]; item.positionID == positionID {
			item.mark = selection.dealsMark
			selection.deals = append(selection.deals, index)
		}
	}
	return true
}

func (self *Virtual) HistoryOrderSelect(ticket Ulong) bool {
	selection := &self.selection
	selection.ordersMark++
	selection.orders = selection.orders[:0]
	if idx, ok := self.orderIdx[ticket]; ok {
		self.history[idx].mark = selection.ordersMark
		selection.orders = append(selection.orders, idx)
		return true
	}
	self.setError(types.ErrTradeOrderNotFound)
	return false
}

func (self *Virtual) HistoryDealSelect(ticket Ulong) bool {
	selection := &self.selection
	selection.dealsMark++
	selection.deals = selection.deals[:0]
	if idx, ok := self.dealIdx[ticket]; ok {
		self.deals[idx].mark = selection.dealsMark
		selection.deals = append(selection.deals, idx)
		return true
	}
	self.setError(types.ErrTradeDealNotFound)
	return false
}

func (self *Virtual) HistoryOrdersTotal() Int {
	return Int(len(self.selection.orders))
}

func (self *Virtual) HistoryOrderGetTicket(index Int) Ulong {
	if index < 0 || int(index) >= len(self.selection.orders) {
		self.setError(types.ErrTradeOrderNotFound)
		return 0
	}
	return self.history[self.selection.orders[index]].ticket
}

func (self *Virtual) HistoryDealsTotal() Int {
	return Int(len(self.selection.deals))
}

func (self *Virtual) HistoryDealGetTicket(index Int) Ulong {
	if index < 0 || int(index) >= len(self.selection.deals) {
		self.setError(types.ErrTradeDealNotFound)
		return 0
	}
	return self.deals[self.selection.deals[index]].ticket
}

func (self *Virtual) HistoryOrderGetInteger(ticket Ulong,
	property types.EnumOrderPropertyInteger) Long {
	var result Long
	self.HistoryOrderGetIntegerValue(ticket, property, &result)
	return result
}

func (self *Virtual) HistoryOrderGetIntegerValue(ticket Ulong,
	property types.EnumOrderPropertyInteger, value *Long) bool {
	if item := self.historyOrder(ticket); item != nil {
		return self.orderInteger(item, property, value)
	}
	return false
}

func (self *Virtual) HistoryOrderGetDouble(ticket Ulong,
	property types.EnumOrderPropertyDouble) Double {
	var result Double
	self.HistoryOrderGetDoubleValue(ticket, property, &result)
	return result
}

func (self *Virtual) HistoryOrderGetDoubleValue(ticket Ulong,
	property types.EnumOrderPropertyDouble, value *Double) bool {
	if item := self.historyOrder(ticket); item != nil {
		return self.orderDouble(item, property, value)
	}
	return false
}

func (self *Virtual) HistoryOrderGetString(ticket Ulong,
	property types.EnumOrderPropertyString) string {
	var result string
	self.HistoryOrderGetStringValue(ticket, property, &result)
	return result
}

func (self *Virtual) HistoryOrderGetStringValue(ticket Ulong,
	property types.EnumOrderPropertyString, value *string) bool {
	if item := self.historyOrder(ticket); item != nil {
		return self.orderString(item, property, value)
	}
	return false
}

func (self *Virtual) HistoryDealGetInteger(ticket Ulong,
	property types.EnumDealPropertyInteger) Long {
	var result Long
	self.HistoryDealGetIntegerValue(ticket, property, &result)
	return result
}

func (self *Virtual) HistoryDealGetIntegerValue(ticket Ulong,
	property types.EnumDealPropertyInteger, value *Long) bool {
	item := self.historyDeal(ticket)
	if item == nil {
		return false
	}
	switch property {
	case types.DealTicket:
		*value = Long(item.ticket)
	case types.DealOrder:
		*value = Long(item.order)
	case types.DealTime:
		*value = Long(item.time)
	case types.DealTimeMsc:
		*value = item.timeMsc
	case types.DealType:
		*value = Long(item.kind)
	case types.DealEntry:
		*value = Long(item.entry)
	case types.DealMagic:
		*value = Long(item.magic)
	case types.DealReason:
		*value = Long(item.reason)
	case types.DealPositionId:
		*value = Long(item.positionID)
	default:
		self.setError(types.ErrTradeWrongProperty)
		return false
	}
	return true
}

func (self *Virtual) HistoryDealGetDouble(ticket Ulong,
	property types.EnumDealPropertyDouble) Double {
	var result Double
	self.HistoryDealGetDoubleValue(ticket, property, &result)
	return result
}

func (self *Virtual) HistoryDealGetDoubleValue(ticket Ulong,
	property types.EnumDealPropertyDouble, value *Double) bool {
	item := self.historyDeal(ticket)
	if item == nil {
		return false
	}
	switch property {
	case types.DealVolume:
		*value = item.volume
	case types.DealPrice:
		*value = item.price
	case types.DealCommission:
		*value = item.commission
	case types.DealSwap:
		*value = item.swap
	case types.DealProfit:
		*value = item.profit
	case types.DealFee:
		*value = 0
	case types.DealSl:
		*value = item.sl
	case types.DealTp:
		*value = item.tp
	default:
		self.setError(types.ErrTradeWrongProperty)
		return false
	}
	return true
}

func (self *Virtual) HistoryDealGetString(ticket Ulong,
	property types.EnumDealPropertyString) string {
	var result string
	self.HistoryDealGetStringValue(ticket, property, &result)
	return result
}

func (self *Virtual) HistoryDealGetStringValue(ticket Ulong,
	property types.EnumDealPropertyString, value *string) bool {
	item := self.historyDeal(ticket)
	if item == nil {
		return false
	}
	switch property {
	case types.DealSymbol:
		*value = item.name
	case types.DealComment:
		*value = item.comment
	case types.DealExternalId:
		*value = ""
	default:
		self.setError(types.ErrTradeWrongProperty)
		return false
	}
	return true
}

func (self *Virtual) historyOrder(ticket Ulong) *order {
	if idx, ok := self.orderIdx[ticket]; ok && self.history[idx].mark == self.selection.ordersMark &&
		self.selection.ordersMark != 0 {
		return &self.history[idx]
	}
	self.setError(types.ErrTradeOrderNotFound)
	return nil
}

func (self *Virtual) historyDeal(ticket Ulong) *deal {
	if idx, ok := self.dealIdx[ticket]; ok && self.deals[idx].mark == self.selection.dealsMark &&
		self.selection.dealsMark != 0 {
		return &self.deals[idx]
	}
	self.setError(types.ErrTradeDealNotFound)
	return nil
}

func (self *Virtual) orderInteger(item *order, property types.EnumOrderPropertyInteger,
	value *Long) bool {
	switch property {
	case types.OrderTicket:
		*value = Long(item.ticket)
	case types.OrderTimeSetup:
		*value = Long(item.timeSetup)
	case types.OrderType:
		*value = Long(item.kind)
	case types.OrderState:
		*value = Long(item.state)
	case types.OrderTimeExpiration:
		*value = Long(item.timeExpiration)
	case types.OrderTimeDone:
		*value = Long(item.timeDone)
	case types.OrderTimeSetupMsc:
		*value = item.setupMsc
	case types.OrderTimeDoneMsc:
		*value = item.doneMsc
	case types.OrderTypeFilling:
		*value = Long(item.filling)
	case types.OrderTypeTime:
		*value = Long(item.lifetime)
	case types.OrderMagic:
		*value = Long(item.magic)
	case types.OrderReason:
		*value = Long(item.reason)
	case types.OrderPositionId:
		*value = Long(item.positionID)
	case types.OrderPositionById:
		*value = Long(item.positionByID)
	default:
		self.setError(types.ErrTradeWrongProperty)
		return false
	}
	return true
}

func (self *Virtual) orderDouble(item *order, property types.EnumOrderPropertyDouble,
	value *Double) bool {
	switch property {
	case types.OrderVolumeInitial:
		*value = item.volumeInitial
	case types.OrderVolumeCurrent:
		*value = item.volumeCurrent
	case types.OrderPriceOpen:
		*value = item.priceOpen
	case types.OrderSl:
		*value = item.sl
	case types.OrderTp:
		*value = item.tp
	case types.OrderPriceCurrent:
		*value = self.markets[item.symbol].openPrice(item.buy())
	case types.OrderPriceStoplimit:
		*value = item.priceStoplimit
	default:
		self.setError(types.ErrTradeWrongProperty)
		return false
	}
	return true
}

func (self *Virtual) orderString(item *order, property types.EnumOrderPropertyString,
	value *string) bool {
	switch property {
	case types.OrderSymbol:
		*value = item.name
	case types.OrderComment:
		*value = item.comment
	case types.OrderExternalId:
		*value = ""
	default:
		self.setError(types.ErrTradeWrongProperty)
		return false
	}
	return true
}
