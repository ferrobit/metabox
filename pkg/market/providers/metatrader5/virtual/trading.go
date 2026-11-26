package virtual

import "orion.io/tools/metabox/pkg/market/providers/metatrader5"

var _ metatrader5.Trading = &Virtual{}

func success(retcode EnumTradeRetcodes) bool {
	return retcode == metatrader5.TradeRetcodeDone || retcode == metatrader5.TradeRetcodeDonePartial ||
		retcode == metatrader5.TradeRetcodePlaced
}

func comment(retcode EnumTradeRetcodes) string {
	switch retcode {
	case 0, metatrader5.TradeRetcodeDone:
		return "Request executed"
	case metatrader5.TradeRetcodeDonePartial:
		return "Request executed partially"
	case metatrader5.TradeRetcodePlaced:
		return "Order placed"
	case metatrader5.TradeRetcodeRequote:
		return "Requote"
	case metatrader5.TradeRetcodeReject:
		return "Request rejected"
	case metatrader5.TradeRetcodeInvalid:
		return "Invalid request"
	case metatrader5.TradeRetcodeInvalidVolume:
		return "Invalid volume"
	case metatrader5.TradeRetcodeInvalidPrice:
		return "Invalid price"
	case metatrader5.TradeRetcodeInvalidStops:
		return "Invalid stops"
	case metatrader5.TradeRetcodeTradeDisabled:
		return "Trade is disabled"
	case metatrader5.TradeRetcodeNoMoney:
		return "Not enough money"
	case metatrader5.TradeRetcodePriceOff:
		return "No quotes to process the request"
	case metatrader5.TradeRetcodeInvalidExpiration:
		return "Invalid expiration"
	case metatrader5.TradeRetcodeNoChanges:
		return "No changes in request"
	case metatrader5.TradeRetcodeFrozen:
		return "Order or position frozen"
	case metatrader5.TradeRetcodeInvalidFill:
		return "Invalid order filling type"
	case metatrader5.TradeRetcodeLimitOrders:
		return "Limit of pending orders reached"
	case metatrader5.TradeRetcodeLimitVolume:
		return "Volume limit reached"
	case metatrader5.TradeRetcodeInvalidOrder:
		return "Invalid or prohibited order type"
	case metatrader5.TradeRetcodePositionClosed:
		return "Position already closed"
	case metatrader5.TradeRetcodeInvalidCloseVolume:
		return "Close volume exceeds position volume"
	case metatrader5.TradeRetcodeLongOnly:
		return "Only long positions are allowed"
	case metatrader5.TradeRetcodeShortOnly:
		return "Only short positions are allowed"
	case metatrader5.TradeRetcodeCloseOnly:
		return "Only position closing is allowed"
	case metatrader5.TradeRetcodeFifoClose:
		return "Position closing is allowed only by FIFO rule"
	}
	return "Unknown error"
}

func (self *Virtual) OrderCalcMargin(action EnumOrderType, symbol string, volume, price Double,
	margin *Double) bool {
	index, ok := self.index[symbol]
	if !ok {
		self.setError(metatrader5.ErrMarketUnknownSymbol)
		return false
	} else if margin == nil || action < metatrader5.OrderTypeBuy ||
		action > metatrader5.OrderTypeSellStopLimit || volume <= 0 {
		self.setError(metatrader5.ErrInvalidParameter)
		return false
	}
	kind := orderType((&order{kind: action}).buy())
	if result, ok := self.margin(&self.markets[index], kind, volume, price); ok {
		*margin = result
		return true
	}
	self.setError(metatrader5.ErrTradeCalcFailed)
	return false
}

func (self *Virtual) OrderCalcProfit(action EnumOrderType, symbol string, volume, openPrice,
	closePrice Double, profit *Double) bool {
	index, ok := self.index[symbol]
	if !ok {
		self.setError(metatrader5.ErrMarketUnknownSymbol)
		return false
	} else if profit == nil || action != metatrader5.OrderTypeBuy &&
		action != metatrader5.OrderTypeSell {
		self.setError(metatrader5.ErrInvalidParameter)
		return false
	}
	buy := action == metatrader5.OrderTypeBuy
	if result, ok := self.profit(&self.markets[index], buy, volume, openPrice, closePrice); ok {
		*profit = result
		return true
	}
	self.setError(metatrader5.ErrTradeCalcFailed)
	return false
}

func (self *Virtual) OrderCheck(request *MqlTradeRequest, result *MqlTradeCheckResult) bool {
	if request == nil || result == nil {
		self.setError(metatrader5.ErrInvalidParameter)
		return false
	}
	var trade MqlTradeResult
	*result = MqlTradeCheckResult{}
	retcode := self.process(request, &trade, result)
	result.Retcode, result.Comment = Uint(retcode), comment(retcode)
	if retcode != 0 {
		self.setError(metatrader5.ErrTradeSendFailed)
		return false
	}
	return true
}

func (self *Virtual) OrderSend(request *MqlTradeRequest, result *MqlTradeResult) bool {
	if request == nil || result == nil {
		self.setError(metatrader5.ErrInvalidParameter)
		return false
	}
	self.requestID++
	*result = MqlTradeResult{}
	retcode := self.process(request, result, nil)
	result.Retcode, result.Comment, result.RequestId = Uint(retcode), comment(retcode), self.requestID
	self.emitRequest(request, result)
	if !success(retcode) {
		self.setError(metatrader5.ErrTradeSendFailed)
		return false
	}
	return true
}

func (self *Virtual) OrderSendAsync(request *MqlTradeRequest, result *MqlTradeResult) bool {
	if !self.OrderSend(request, result) {
		return false
	}
	*result = MqlTradeResult{Retcode: Uint(metatrader5.TradeRetcodePlaced),
		Comment: comment(metatrader5.TradeRetcodePlaced), RequestId: self.requestID}
	return true
}

func (self *Virtual) OrdersTotal() Int {
	return Int(len(self.orders))
}

func (self *Virtual) OrderGetTicket(index Int) Ulong {
	if index < 0 || int(index) >= len(self.orders) {
		self.selection.orderSelected = false
		self.setError(metatrader5.ErrTradeOrderNotFound)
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
	self.setError(metatrader5.ErrTradeOrderNotFound)
	return false
}

func (self *Virtual) OrderGetInteger(property metatrader5.EnumOrderPropertyInteger) Long {
	var result Long
	self.OrderGetIntegerValue(property, &result)
	return result
}

func (self *Virtual) OrderGetIntegerValue(property metatrader5.EnumOrderPropertyInteger,
	value *Long) bool {
	if !self.selection.orderSelected {
		self.setError(metatrader5.ErrTradeOrderNotFound)
		return false
	}
	return self.orderInteger(&self.selection.order, property, value)
}

func (self *Virtual) OrderGetDouble(property metatrader5.EnumOrderPropertyDouble) Double {
	var result Double
	self.OrderGetDoubleValue(property, &result)
	return result
}

func (self *Virtual) OrderGetDoubleValue(property metatrader5.EnumOrderPropertyDouble,
	value *Double) bool {
	if !self.selection.orderSelected {
		self.setError(metatrader5.ErrTradeOrderNotFound)
		return false
	}
	return self.orderDouble(&self.selection.order, property, value)
}

func (self *Virtual) OrderGetString(property metatrader5.EnumOrderPropertyString) string {
	var result string
	self.OrderGetStringValue(property, &result)
	return result
}

func (self *Virtual) OrderGetStringValue(property metatrader5.EnumOrderPropertyString,
	value *string) bool {
	if !self.selection.orderSelected {
		self.setError(metatrader5.ErrTradeOrderNotFound)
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
		self.setError(metatrader5.ErrTradePositionNotFound)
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
	self.setError(metatrader5.ErrTradePositionNotFound)
	return false
}

func (self *Virtual) PositionSelectByTicket(ticket Ulong) bool {
	if idx := self.findPosition(ticket); idx >= 0 {
		self.selection.position, self.selection.positionSelected = self.positions[idx], true
		return true
	}
	self.selection.positionSelected = false
	self.setError(metatrader5.ErrTradePositionNotFound)
	return false
}

func (self *Virtual) PositionGetInteger(property metatrader5.EnumPositionPropertyInteger) Long {
	var result Long
	self.PositionGetIntegerValue(property, &result)
	return result
}

func (self *Virtual) PositionGetIntegerValue(property metatrader5.EnumPositionPropertyInteger,
	value *Long) bool {
	if !self.selection.positionSelected {
		self.setError(metatrader5.ErrTradePositionNotFound)
		return false
	}
	position := &self.selection.position
	switch property {
	case metatrader5.PositionTicket:
		*value = Long(position.ticket)
	case metatrader5.PositionTime:
		*value = Long(position.time)
	case metatrader5.PositionTimeMsc:
		*value = position.timeMsc
	case metatrader5.PositionTimeUpdate:
		*value = Long(position.timeUpdate)
	case metatrader5.PositionTimeUpdateMsc:
		*value = position.updateMsc
	case metatrader5.PositionType:
		*value = Long(position.kind())
	case metatrader5.PositionMagic:
		*value = Long(position.magic)
	case metatrader5.PositionIdentifier:
		*value = Long(position.identifier)
	case metatrader5.PositionReason:
		*value = Long(position.reason)
	default:
		self.setError(metatrader5.ErrTradeWrongProperty)
		return false
	}
	return true
}

func (self *Virtual) PositionGetDouble(property metatrader5.EnumPositionPropertyDouble) Double {
	var result Double
	self.PositionGetDoubleValue(property, &result)
	return result
}

func (self *Virtual) PositionGetDoubleValue(property metatrader5.EnumPositionPropertyDouble,
	value *Double) bool {
	if !self.selection.positionSelected {
		self.setError(metatrader5.ErrTradePositionNotFound)
		return false
	}
	position := &self.selection.position
	switch property {
	case metatrader5.PositionVolume:
		*value = position.volume
	case metatrader5.PositionPriceOpen:
		*value = position.priceOpen
	case metatrader5.PositionSl:
		*value = position.sl
	case metatrader5.PositionTp:
		*value = position.tp
	case metatrader5.PositionPriceCurrent:
		*value = position.price
	case metatrader5.PositionSwap:
		*value = position.swap
	case metatrader5.PositionProfit:
		*value = position.profit
	case metatrader5.PositionCommission:
		*value = 0
	default:
		self.setError(metatrader5.ErrTradeWrongProperty)
		return false
	}
	return true
}

func (self *Virtual) PositionGetString(property metatrader5.EnumPositionPropertyString) string {
	var result string
	self.PositionGetStringValue(property, &result)
	return result
}

func (self *Virtual) PositionGetStringValue(property metatrader5.EnumPositionPropertyString,
	value *string) bool {
	if !self.selection.positionSelected {
		self.setError(metatrader5.ErrTradePositionNotFound)
		return false
	}
	switch property {
	case metatrader5.PositionSymbol:
		*value = self.selection.position.name
	case metatrader5.PositionComment:
		*value = self.selection.position.comment
	case metatrader5.PositionExternalId:
		*value = ""
	default:
		self.setError(metatrader5.ErrTradeWrongProperty)
		return false
	}
	return true
}

func (self *Virtual) HistorySelect(from, to Datetime) bool {
	if from > to {
		self.setError(metatrader5.ErrInvalidParameter)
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
	self.setError(metatrader5.ErrTradeOrderNotFound)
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
	self.setError(metatrader5.ErrTradeDealNotFound)
	return false
}

func (self *Virtual) HistoryOrdersTotal() Int {
	return Int(len(self.selection.orders))
}

func (self *Virtual) HistoryOrderGetTicket(index Int) Ulong {
	if index < 0 || int(index) >= len(self.selection.orders) {
		self.setError(metatrader5.ErrTradeOrderNotFound)
		return 0
	}
	return self.history[self.selection.orders[index]].ticket
}

func (self *Virtual) HistoryDealsTotal() Int {
	return Int(len(self.selection.deals))
}

func (self *Virtual) HistoryDealGetTicket(index Int) Ulong {
	if index < 0 || int(index) >= len(self.selection.deals) {
		self.setError(metatrader5.ErrTradeDealNotFound)
		return 0
	}
	return self.deals[self.selection.deals[index]].ticket
}

func (self *Virtual) HistoryOrderGetInteger(ticket Ulong,
	property metatrader5.EnumOrderPropertyInteger) Long {
	var result Long
	self.HistoryOrderGetIntegerValue(ticket, property, &result)
	return result
}

func (self *Virtual) HistoryOrderGetIntegerValue(ticket Ulong,
	property metatrader5.EnumOrderPropertyInteger, value *Long) bool {
	if item := self.historyOrder(ticket); item != nil {
		return self.orderInteger(item, property, value)
	}
	return false
}

func (self *Virtual) HistoryOrderGetDouble(ticket Ulong,
	property metatrader5.EnumOrderPropertyDouble) Double {
	var result Double
	self.HistoryOrderGetDoubleValue(ticket, property, &result)
	return result
}

func (self *Virtual) HistoryOrderGetDoubleValue(ticket Ulong,
	property metatrader5.EnumOrderPropertyDouble, value *Double) bool {
	if item := self.historyOrder(ticket); item != nil {
		return self.orderDouble(item, property, value)
	}
	return false
}

func (self *Virtual) HistoryOrderGetString(ticket Ulong,
	property metatrader5.EnumOrderPropertyString) string {
	var result string
	self.HistoryOrderGetStringValue(ticket, property, &result)
	return result
}

func (self *Virtual) HistoryOrderGetStringValue(ticket Ulong,
	property metatrader5.EnumOrderPropertyString, value *string) bool {
	if item := self.historyOrder(ticket); item != nil {
		return self.orderString(item, property, value)
	}
	return false
}

func (self *Virtual) HistoryDealGetInteger(ticket Ulong,
	property metatrader5.EnumDealPropertyInteger) Long {
	var result Long
	self.HistoryDealGetIntegerValue(ticket, property, &result)
	return result
}

func (self *Virtual) HistoryDealGetIntegerValue(ticket Ulong,
	property metatrader5.EnumDealPropertyInteger, value *Long) bool {
	item := self.historyDeal(ticket)
	if item == nil {
		return false
	}
	switch property {
	case metatrader5.DealTicket:
		*value = Long(item.ticket)
	case metatrader5.DealOrder:
		*value = Long(item.order)
	case metatrader5.DealTime:
		*value = Long(item.time)
	case metatrader5.DealTimeMsc:
		*value = item.timeMsc
	case metatrader5.DealType:
		*value = Long(item.kind)
	case metatrader5.DealEntry:
		*value = Long(item.entry)
	case metatrader5.DealMagic:
		*value = Long(item.magic)
	case metatrader5.DealReason:
		*value = Long(item.reason)
	case metatrader5.DealPositionId:
		*value = Long(item.positionID)
	default:
		self.setError(metatrader5.ErrTradeWrongProperty)
		return false
	}
	return true
}

func (self *Virtual) HistoryDealGetDouble(ticket Ulong,
	property metatrader5.EnumDealPropertyDouble) Double {
	var result Double
	self.HistoryDealGetDoubleValue(ticket, property, &result)
	return result
}

func (self *Virtual) HistoryDealGetDoubleValue(ticket Ulong,
	property metatrader5.EnumDealPropertyDouble, value *Double) bool {
	item := self.historyDeal(ticket)
	if item == nil {
		return false
	}
	switch property {
	case metatrader5.DealVolume:
		*value = item.volume
	case metatrader5.DealPrice:
		*value = item.price
	case metatrader5.DealCommission:
		*value = item.commission
	case metatrader5.DealSwap:
		*value = item.swap
	case metatrader5.DealProfit:
		*value = item.profit
	case metatrader5.DealFee:
		*value = 0
	case metatrader5.DealSl:
		*value = item.sl
	case metatrader5.DealTp:
		*value = item.tp
	default:
		self.setError(metatrader5.ErrTradeWrongProperty)
		return false
	}
	return true
}

func (self *Virtual) HistoryDealGetString(ticket Ulong,
	property metatrader5.EnumDealPropertyString) string {
	var result string
	self.HistoryDealGetStringValue(ticket, property, &result)
	return result
}

func (self *Virtual) HistoryDealGetStringValue(ticket Ulong,
	property metatrader5.EnumDealPropertyString, value *string) bool {
	item := self.historyDeal(ticket)
	if item == nil {
		return false
	}
	switch property {
	case metatrader5.DealSymbol:
		*value = item.name
	case metatrader5.DealComment:
		*value = item.comment
	case metatrader5.DealExternalId:
		*value = ""
	default:
		self.setError(metatrader5.ErrTradeWrongProperty)
		return false
	}
	return true
}

func (self *Virtual) historyOrder(ticket Ulong) *order {
	if idx, ok := self.orderIdx[ticket]; ok && self.history[idx].mark == self.selection.ordersMark &&
		self.selection.ordersMark != 0 {
		return &self.history[idx]
	}
	self.setError(metatrader5.ErrTradeOrderNotFound)
	return nil
}

func (self *Virtual) historyDeal(ticket Ulong) *deal {
	if idx, ok := self.dealIdx[ticket]; ok && self.deals[idx].mark == self.selection.dealsMark &&
		self.selection.dealsMark != 0 {
		return &self.deals[idx]
	}
	self.setError(metatrader5.ErrTradeDealNotFound)
	return nil
}

func (self *Virtual) orderInteger(item *order, property metatrader5.EnumOrderPropertyInteger,
	value *Long) bool {
	switch property {
	case metatrader5.OrderTicket:
		*value = Long(item.ticket)
	case metatrader5.OrderTimeSetup:
		*value = Long(item.timeSetup)
	case metatrader5.OrderType:
		*value = Long(item.kind)
	case metatrader5.OrderState:
		*value = Long(item.state)
	case metatrader5.OrderTimeExpiration:
		*value = Long(item.timeExpiration)
	case metatrader5.OrderTimeDone:
		*value = Long(item.timeDone)
	case metatrader5.OrderTimeSetupMsc:
		*value = item.setupMsc
	case metatrader5.OrderTimeDoneMsc:
		*value = item.doneMsc
	case metatrader5.OrderTypeFilling:
		*value = Long(item.filling)
	case metatrader5.OrderTypeTime:
		*value = Long(item.lifetime)
	case metatrader5.OrderMagic:
		*value = Long(item.magic)
	case metatrader5.OrderReason:
		*value = Long(item.reason)
	case metatrader5.OrderPositionId:
		*value = Long(item.positionID)
	case metatrader5.OrderPositionById:
		*value = Long(item.positionByID)
	default:
		self.setError(metatrader5.ErrTradeWrongProperty)
		return false
	}
	return true
}

func (self *Virtual) orderDouble(item *order, property metatrader5.EnumOrderPropertyDouble,
	value *Double) bool {
	switch property {
	case metatrader5.OrderVolumeInitial:
		*value = item.volumeInitial
	case metatrader5.OrderVolumeCurrent:
		*value = item.volumeCurrent
	case metatrader5.OrderPriceOpen:
		*value = item.priceOpen
	case metatrader5.OrderSl:
		*value = item.sl
	case metatrader5.OrderTp:
		*value = item.tp
	case metatrader5.OrderPriceCurrent:
		*value = self.markets[item.symbol].openPrice(item.buy())
	case metatrader5.OrderPriceStoplimit:
		*value = item.priceStoplimit
	default:
		self.setError(metatrader5.ErrTradeWrongProperty)
		return false
	}
	return true
}

func (self *Virtual) orderString(item *order, property metatrader5.EnumOrderPropertyString,
	value *string) bool {
	switch property {
	case metatrader5.OrderSymbol:
		*value = item.name
	case metatrader5.OrderComment:
		*value = item.comment
	case metatrader5.OrderExternalId:
		*value = ""
	default:
		self.setError(metatrader5.ErrTradeWrongProperty)
		return false
	}
	return true
}
