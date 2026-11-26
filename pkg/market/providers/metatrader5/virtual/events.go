package virtual

import "orion.io/tools/metabox/pkg/market/providers/metatrader5"

func (self *Virtual) Dispatch() {
	if self.handler == nil {
		self.events, self.changed = self.events[:0], false
		return
	}
	for len(self.events) != 0 || self.changed {
		for index := 0; index < len(self.events); index++ {
			item := &self.events[index]
			self.handler.OnTradeTransaction(&item.transaction, &item.request, &item.result)
		}
		self.events = self.events[:0]
		if self.changed {
			self.changed = false
			self.handler.OnTrade()
		}
	}
}

func (self *Virtual) emitOrder(kind EnumTradeTransactionType, item *order) {
	if self.handler == nil {
		return
	}
	self.events = append(self.events, event{transaction: MqlTradeTransaction{Order: item.ticket,
		Symbol: item.name, Type: kind, OrderType: item.kind, OrderState: item.state,
		TimeType: item.lifetime, Price: item.priceOpen, PriceSl: item.sl, PriceTp: item.tp,
		Volume: item.volumeCurrent}})
	transaction := &self.events[len(self.events)-1].transaction
	if item.lifetime == metatrader5.OrderTimeSpecified ||
		item.lifetime == metatrader5.OrderTimeSpecifiedDay {
		transaction.TimeExpiration = item.timeExpiration
	}
	if item.kind == metatrader5.OrderTypeBuyStopLimit ||
		item.kind == metatrader5.OrderTypeSellStopLimit {
		transaction.PriceTrigger = item.priceStoplimit
	}
	if !item.pending() && kind != metatrader5.TradeTransactionOrderAdd {
		transaction.Position = item.positionID
	}
	if item.kind == metatrader5.OrderTypeCloseBy {
		transaction.PositionBy = item.positionByID
	}
}

func (self *Virtual) emitDeal(item *deal, positionBy Ulong) {
	if self.handler == nil {
		return
	}
	self.events = append(self.events, event{transaction: MqlTradeTransaction{Deal: item.ticket,
		Order: item.order, Symbol: item.name, Type: metatrader5.TradeTransactionDealAdd,
		DealType: item.kind, Price: item.price, PriceSl: item.sl, PriceTp: item.tp,
		Volume: item.volume, Position: item.positionID, PositionBy: positionBy}})
}

func (self *Virtual) emitPosition(item *position) {
	if self.handler == nil {
		return
	}
	self.events = append(self.events, event{transaction: MqlTradeTransaction{Symbol: item.name,
		Type: metatrader5.TradeTransactionPosition, DealType: dealType(item.buy),
		Price: item.priceOpen, PriceSl: item.sl, PriceTp: item.tp, Volume: item.volume,
		Position: item.ticket}})
}

func (self *Virtual) emitRequest(request *MqlTradeRequest, result *MqlTradeResult) {
	if self.handler == nil {
		return
	}
	self.events = append(self.events, event{transaction: MqlTradeTransaction{
		Type: metatrader5.TradeTransactionRequest}, request: *request, result: *result})
}
