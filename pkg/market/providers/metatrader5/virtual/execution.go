package virtual

import "orion.io/tools/metabox/pkg/market/providers/metatrader5"

type request struct {
	source   *MqlTradeRequest
	result   *MqlTradeResult
	check    *MqlTradeCheckResult
	symbol   int
	market   *market
	exposure exposure
}

func checkVolume(spec *Symbol, volume Double) bool {
	return volume >= spec.VolumeMin-Epsilon && volume <= spec.VolumeMax+Epsilon &&
		aligned(volume, spec.VolumeStep)
}

func checkMarketFilling(spec *Symbol, filling metatrader5.EnumOrderTypeFilling) bool {
	instant := spec.Execution == metatrader5.SymbolTradeExecutionInstant ||
		spec.Execution == metatrader5.SymbolTradeExecutionRequest
	switch filling {
	case metatrader5.OrderFillingFok:
		return instant || spec.FillingMode&metatrader5.SymbolFillingFok != 0
	case metatrader5.OrderFillingIoc:
		return instant || spec.FillingMode&metatrader5.SymbolFillingIoc != 0
	case metatrader5.OrderFillingReturn:
		return spec.Execution != metatrader5.SymbolTradeExecutionMarket
	}
	return false
}

func checkPendingFilling(spec *Symbol, item *order) bool {
	limit := item.kind != metatrader5.OrderTypeBuyStop && item.kind != metatrader5.OrderTypeSellStop
	switch item.filling {
	case metatrader5.OrderFillingBoc:
		return limit && spec.FillingMode&metatrader5.SymbolFillingBoc != 0
	case metatrader5.OrderFillingReturn:
		return true
	case metatrader5.OrderFillingFok:
		return spec.Execution != metatrader5.SymbolTradeExecutionExchange ||
			spec.FillingMode&metatrader5.SymbolFillingFok != 0
	case metatrader5.OrderFillingIoc:
		return spec.Execution != metatrader5.SymbolTradeExecutionExchange ||
			spec.FillingMode&metatrader5.SymbolFillingIoc != 0
	}
	return false
}

func checkPendingPrice(market *market, item *order) bool {
	spec := &market.spec
	distance := Double(spec.StopsLevel)*spec.Point - Epsilon
	price, stoplimit := item.priceOpen, item.priceStoplimit
	bid, ask := market.tick.Bid, market.tick.Ask
	if price <= 0 || !aligned(price, spec.TickSize) {
		return false
	}
	boc := item.filling == metatrader5.OrderFillingBoc
	switch item.kind {
	case metatrader5.OrderTypeBuyLimit:
		return ask-price >= distance && (!boc || price < ask)
	case metatrader5.OrderTypeSellLimit:
		return price-bid >= distance && (!boc || price > bid)
	case metatrader5.OrderTypeBuyStop:
		return price-ask >= distance
	case metatrader5.OrderTypeSellStop:
		return bid-price >= distance
	case metatrader5.OrderTypeBuyStopLimit:
		return price-ask >= distance && stoplimit > 0 && aligned(stoplimit, spec.TickSize) &&
			price-stoplimit >= distance
	case metatrader5.OrderTypeSellStopLimit:
		return bid-price >= distance && stoplimit > 0 && aligned(stoplimit, spec.TickSize) &&
			stoplimit-price >= distance
	}
	return false
}

func endOfDay(value Datetime) Datetime {
	return (value/DaySeconds + 1) * DaySeconds
}

func (self *Virtual) process(source *MqlTradeRequest, result *MqlTradeResult,
	check *MqlTradeCheckResult) EnumTradeRetcodes {
	current := request{source: source, result: result, check: check, symbol: -1}
	switch source.Action {
	case metatrader5.TradeActionDeal:
		return self.actionDeal(&current)
	case metatrader5.TradeActionPending:
		return self.actionPending(&current)
	case metatrader5.TradeActionSltp:
		return self.actionStops(&current)
	case metatrader5.TradeActionModify:
		return self.actionModify(&current)
	case metatrader5.TradeActionRemove:
		return self.actionRemove(&current)
	case metatrader5.TradeActionCloseBy:
		return self.actionCloseBy(&current)
	}
	return metatrader5.TradeRetcodeInvalid
}

func (self *Virtual) lookup(current *request, name string) EnumTradeRetcodes {
	if index, ok := self.index[name]; !ok {
		self.setError(metatrader5.ErrMarketUnknownSymbol)
		return metatrader5.TradeRetcodeInvalid
	} else if current.symbol, current.market = index, &self.markets[index]; !current.market.ready {
		return metatrader5.TradeRetcodePriceOff
	}
	return 0
}

func (self *Virtual) actionDeal(current *request) EnumTradeRetcodes {
	source := current.source
	if retcode := self.lookup(current, source.Symbol); retcode != 0 {
		return retcode
	} else if source.Type != metatrader5.OrderTypeBuy && source.Type != metatrader5.OrderTypeSell {
		return metatrader5.TradeRetcodeInvalid
	}
	market := current.market
	spec := &market.spec
	buy := source.Type == metatrader5.OrderTypeBuy
	target := -1
	if source.Position != 0 {
		if target = self.findPosition(source.Position); target < 0 {
			return metatrader5.TradeRetcodePositionClosed
		} else if self.positions[target].symbol != current.symbol {
			return metatrader5.TradeRetcodeInvalid
		}
	} else if !self.hedging() {
		target = self.symbolPosition(current.symbol)
	}
	opening := source.Volume
	if target >= 0 {
		position := &self.positions[target]
		if self.hedging() && position.buy == buy {
			return metatrader5.TradeRetcodeInvalid
		} else if self.hedging() && source.Volume > position.volume+Epsilon {
			return metatrader5.TradeRetcodeInvalidCloseVolume
		} else if self.hedging() && self.config.FifoClose && !self.oldest(target) {
			return metatrader5.TradeRetcodeFifoClose
		} else if position.buy != buy {
			opening = max(0, source.Volume-position.volume)
		}
	}
	if retcode := self.checkTradeMode(spec, buy, opening > Epsilon); retcode != 0 {
		return retcode
	} else if spec.OrderMode&metatrader5.SymbolOrderMarket == 0 {
		return metatrader5.TradeRetcodeInvalidOrder
	} else if !checkVolume(spec, source.Volume) {
		return metatrader5.TradeRetcodeInvalidVolume
	} else if !checkMarketFilling(spec, source.TypeFilling) {
		return metatrader5.TradeRetcodeInvalidFill
	}
	price := market.openPrice(buy)
	limit := Double(0)
	switch spec.Execution {
	case metatrader5.SymbolTradeExecutionInstant, metatrader5.SymbolTradeExecutionRequest:
		if source.Price <= 0 {
			return metatrader5.TradeRetcodeInvalidPrice
		} else if abs(source.Price-price) > Double(source.Deviation)*spec.Point+Epsilon {
			current.result.Bid, current.result.Ask = market.tick.Bid, market.tick.Ask
			return metatrader5.TradeRetcodeRequote
		}
	default:
		if source.Price > 0 && source.Deviation > 0 {
			if limit = source.Price + Double(source.Deviation)*spec.Point; !buy {
				limit = source.Price - Double(source.Deviation)*spec.Point
			}
		}
	}
	if target < 0 || self.positions[target].buy == buy || opening > Epsilon {
		if retcode := self.checkStops(spec, buy, market.closePrice(buy), source.Sl,
			source.Tp); retcode != 0 {
			return retcode
		}
	}
	if opening > Epsilon {
		if retcode := self.checkVolumeLimit(current.symbol, opening); retcode != 0 {
			return retcode
		}
	}
	volume, price := market.liquidity(buy, source.Volume, limit, false)
	if volume < Epsilon {
		return metatrader5.TradeRetcodeReject
	} else if volume < source.Volume-Epsilon && source.TypeFilling == metatrader5.OrderFillingFok {
		return metatrader5.TradeRetcodeReject
	}
	current.exposure = exposure{symbol: current.symbol, kind: source.Type, volume: volume,
		price: price}
	if target >= 0 && self.hedging() {
		position := &self.positions[target]
		current.exposure = exposure{symbol: current.symbol, kind: orderType(position.buy),
			volume: -volume, price: position.priceOpen}
	}
	if retcode := self.checkMoney(current, opening > Epsilon); retcode != 0 {
		return retcode
	} else if current.check != nil {
		return 0
	}
	market.liquidity(buy, volume, limit, true)
	item := order{ticket: self.nextTicket(), symbol: current.symbol, name: spec.Name,
		kind: source.Type, state: metatrader5.OrderStateStarted, filling: source.TypeFilling,
		timeSetup: self.time, setupMsc: self.timeMsc, magic: source.Magic,
		reason: metatrader5.OrderReasonExpert, volumeInitial: source.Volume,
		volumeCurrent: source.Volume, priceOpen: source.Price, sl: source.Sl, tp: source.Tp,
		comment: source.Comment}
	if item.priceOpen == 0 {
		item.priceOpen = price
	}
	self.emitOrder(metatrader5.TradeTransactionOrderAdd, &item)
	result := current.result
	result.Deal = self.execute(&item, buy, volume, price, target)
	result.Order, result.Volume, result.Price = item.ticket, volume, price
	result.Bid, result.Ask = market.tick.Bid, market.tick.Ask
	item.volumeCurrent = source.Volume - volume
	item.timeDone, item.doneMsc = self.time, self.timeMsc
	if item.state = metatrader5.OrderStateFilled; item.volumeCurrent > Epsilon {
		item.state = metatrader5.OrderStateCanceled
	}
	self.emitOrder(metatrader5.TradeTransactionOrderDelete, &item)
	self.addHistory(item)
	if volume < source.Volume-Epsilon {
		return metatrader5.TradeRetcodeDonePartial
	}
	return metatrader5.TradeRetcodeDone
}

func (self *Virtual) actionPending(current *request) EnumTradeRetcodes {
	source := current.source
	if retcode := self.lookup(current, source.Symbol); retcode != 0 {
		return retcode
	}
	item := order{kind: source.Type, filling: source.TypeFilling, lifetime: source.TypeTime,
		priceOpen: source.Price, priceStoplimit: source.Stoplimit, sl: source.Sl, tp: source.Tp}
	if !item.pending() {
		return metatrader5.TradeRetcodeInvalid
	}
	spec := &current.market.spec
	if retcode := self.checkTradeMode(spec, item.buy(), true); retcode != 0 {
		return retcode
	} else if !checkVolume(spec, source.Volume) {
		return metatrader5.TradeRetcodeInvalidVolume
	} else if retcode := self.checkOrder(current, &item); retcode != 0 {
		return retcode
	} else if limit := self.config.LimitOrders; limit > 0 && len(self.orders) >= int(limit) {
		return metatrader5.TradeRetcodeLimitOrders
	} else if retcode := self.checkVolumeLimit(current.symbol, source.Volume); retcode != 0 {
		return retcode
	}
	current.exposure = exposure{symbol: current.symbol, kind: source.Type, volume: source.Volume,
		price: source.Price}
	if retcode := self.checkMoney(current, true); retcode != 0 {
		return retcode
	} else if current.check != nil {
		return 0
	}
	item.ticket, item.symbol, item.name = self.nextTicket(), current.symbol, spec.Name
	item.state, item.timeSetup, item.setupMsc = metatrader5.OrderStatePlaced, self.time, self.timeMsc
	item.magic, item.reason, item.comment = source.Magic, metatrader5.OrderReasonExpert, source.Comment
	item.volumeInitial, item.volumeCurrent = source.Volume, source.Volume
	self.orders = append(self.orders, item)
	self.changed = true
	self.emitOrder(metatrader5.TradeTransactionOrderAdd, &self.orders[len(self.orders)-1])
	result := current.result
	result.Order, result.Volume, result.Price = item.ticket, item.volumeInitial, item.priceOpen
	result.Bid, result.Ask = current.market.tick.Bid, current.market.tick.Ask
	return metatrader5.TradeRetcodeDone
}

func (self *Virtual) actionModify(current *request) EnumTradeRetcodes {
	source := current.source
	idx := self.findOrder(source.Order)
	if idx < 0 {
		self.setError(metatrader5.ErrTradeOrderNotFound)
		return metatrader5.TradeRetcodeInvalidOrder
	}
	original := &self.orders[idx]
	if current.symbol, current.market = original.symbol,
		&self.markets[original.symbol]; !current.market.ready {
		return metatrader5.TradeRetcodePriceOff
	}
	item := *original
	item.priceOpen, item.sl, item.tp = source.Price, source.Sl, source.Tp
	item.lifetime = source.TypeTime
	if item.kind == metatrader5.OrderTypeBuyStopLimit ||
		item.kind == metatrader5.OrderTypeSellStopLimit {
		item.priceStoplimit = source.Stoplimit
	}
	if self.frozen(current.market, original) {
		return metatrader5.TradeRetcodeFrozen
	} else if retcode := self.checkOrder(current, &item); retcode != 0 {
		return retcode
	} else if item.priceOpen == original.priceOpen && item.sl == original.sl &&
		item.tp == original.tp && item.priceStoplimit == original.priceStoplimit &&
		item.lifetime == original.lifetime && item.timeExpiration == original.timeExpiration {
		return metatrader5.TradeRetcodeNoChanges
	} else if current.check != nil {
		current.exposure = exposure{symbol: -1}
		return self.checkMoney(current, false)
	}
	*original = item
	self.changed = true
	self.emitOrder(metatrader5.TradeTransactionOrderUpdate, original)
	result := current.result
	result.Order, result.Volume, result.Price = item.ticket, item.volumeCurrent, item.priceOpen
	result.Bid, result.Ask = current.market.tick.Bid, current.market.tick.Ask
	return metatrader5.TradeRetcodeDone
}

func (self *Virtual) actionRemove(current *request) EnumTradeRetcodes {
	idx := self.findOrder(current.source.Order)
	if idx < 0 {
		self.setError(metatrader5.ErrTradeOrderNotFound)
		return metatrader5.TradeRetcodeInvalidOrder
	}
	market := &self.markets[self.orders[idx].symbol]
	if self.frozen(market, &self.orders[idx]) {
		return metatrader5.TradeRetcodeFrozen
	} else if current.check != nil {
		current.exposure = exposure{symbol: -1}
		return self.checkMoney(current, false)
	}
	current.result.Order = self.orders[idx].ticket
	self.finishOrder(idx, metatrader5.OrderStateCanceled)
	return metatrader5.TradeRetcodeDone
}

func (self *Virtual) actionStops(current *request) EnumTradeRetcodes {
	source := current.source
	idx := -1
	if source.Position != 0 {
		idx = self.findPosition(source.Position)
	} else if index, ok := self.index[source.Symbol]; ok && !self.hedging() {
		idx = self.symbolPosition(index)
	}
	if idx < 0 {
		self.setError(metatrader5.ErrTradePositionNotFound)
		return metatrader5.TradeRetcodePositionClosed
	}
	position := &self.positions[idx]
	market := &self.markets[position.symbol]
	spec := &market.spec
	if !market.ready {
		return metatrader5.TradeRetcodePriceOff
	} else if spec.TradeMode == metatrader5.SymbolTradeModeDisabled {
		return metatrader5.TradeRetcodeTradeDisabled
	} else if source.Sl != 0 && spec.OrderMode&metatrader5.SymbolOrderSl == 0 {
		return metatrader5.TradeRetcodeInvalidStops
	} else if source.Tp != 0 && spec.OrderMode&metatrader5.SymbolOrderTp == 0 {
		return metatrader5.TradeRetcodeInvalidStops
	} else if source.Sl == position.sl && source.Tp == position.tp {
		return metatrader5.TradeRetcodeNoChanges
	}
	price := market.closePrice(position.buy)
	freeze := Double(spec.FreezeLevel) * spec.Point
	if freeze > 0 && (position.sl != 0 && abs(price-position.sl) <= freeze ||
		position.tp != 0 && abs(position.tp-price) <= freeze) {
		return metatrader5.TradeRetcodeFrozen
	} else if retcode := self.checkStops(spec, position.buy, price, source.Sl,
		source.Tp); retcode != 0 {
		return retcode
	} else if current.check != nil {
		current.exposure = exposure{symbol: -1}
		return self.checkMoney(current, false)
	}
	position.sl, position.tp = source.Sl, source.Tp
	position.timeUpdate, position.updateMsc = self.time, self.timeMsc
	self.changed = true
	self.emitPosition(position)
	current.result.Bid, current.result.Ask = market.tick.Bid, market.tick.Ask
	return metatrader5.TradeRetcodeDone
}

func (self *Virtual) actionCloseBy(current *request) EnumTradeRetcodes {
	source := current.source
	if !self.hedging() {
		return metatrader5.TradeRetcodeInvalid
	}
	first, second := self.findPosition(source.Position), self.findPosition(source.PositionBy)
	if first < 0 || second < 0 {
		self.setError(metatrader5.ErrTradePositionNotFound)
		return metatrader5.TradeRetcodePositionClosed
	}
	position, opposite := &self.positions[first], &self.positions[second]
	market := &self.markets[position.symbol]
	spec := &market.spec
	if first == second || position.symbol != opposite.symbol || position.buy == opposite.buy {
		return metatrader5.TradeRetcodeInvalid
	} else if spec.OrderMode&metatrader5.SymbolOrderCloseby == 0 {
		return metatrader5.TradeRetcodeInvalidOrder
	} else if spec.TradeMode == metatrader5.SymbolTradeModeDisabled {
		return metatrader5.TradeRetcodeTradeDisabled
	} else if !market.ready {
		return metatrader5.TradeRetcodePriceOff
	} else if current.check != nil {
		current.exposure = exposure{symbol: -1}
		return self.checkMoney(current, false)
	}
	volume, price := min(position.volume, opposite.volume), opposite.priceOpen
	item := order{ticket: self.nextTicket(), symbol: position.symbol, name: spec.Name,
		kind: metatrader5.OrderTypeCloseBy, state: metatrader5.OrderStateStarted,
		timeSetup: self.time, setupMsc: self.timeMsc, magic: source.Magic,
		reason: metatrader5.OrderReasonExpert, positionID: position.identifier,
		positionByID: opposite.identifier, volumeInitial: volume, volumeCurrent: volume,
		priceOpen: price, comment: source.Comment}
	self.emitOrder(metatrader5.TradeTransactionOrderAdd, &item)
	identifier, oppositeID := position.identifier, opposite.identifier
	self.closeBy(&item, first, volume, price, oppositeID)
	if second = self.findIdentifier(oppositeID); second >= 0 {
		self.closeBy(&item, second, volume, price, identifier)
	}
	item.volumeCurrent, item.state = 0, metatrader5.OrderStateFilled
	item.timeDone, item.doneMsc = self.time, self.timeMsc
	self.emitOrder(metatrader5.TradeTransactionOrderDelete, &item)
	self.addHistory(item)
	current.result.Order, current.result.Volume, current.result.Price = item.ticket, volume, price
	current.result.Bid, current.result.Ask = market.tick.Bid, market.tick.Ask
	return metatrader5.TradeRetcodeDone
}

func (self *Virtual) checkTradeMode(spec *Symbol, buy, opening bool) EnumTradeRetcodes {
	switch spec.TradeMode {
	case metatrader5.SymbolTradeModeDisabled:
		return metatrader5.TradeRetcodeTradeDisabled
	case metatrader5.SymbolTradeModeCloseonly:
		if opening {
			return metatrader5.TradeRetcodeCloseOnly
		}
	case metatrader5.SymbolTradeModeLongonly:
		if opening && !buy {
			return metatrader5.TradeRetcodeLongOnly
		}
	case metatrader5.SymbolTradeModeShortonly:
		if opening && buy {
			return metatrader5.TradeRetcodeShortOnly
		}
	}
	if spec.CalcMode == metatrader5.SymbolCalcModeServCollateral {
		return metatrader5.TradeRetcodeTradeDisabled
	}
	return 0
}

func (self *Virtual) checkStops(spec *Symbol, buy bool, base, sl, tp Double) EnumTradeRetcodes {
	distance := Double(spec.StopsLevel)*spec.Point - Epsilon
	if sl < 0 || tp < 0 {
		return metatrader5.TradeRetcodeInvalidStops
	} else if sl != 0 && (!aligned(sl, spec.TickSize) || buy && (sl >= base || base-sl < distance) ||
		!buy && (sl <= base || sl-base < distance)) {
		return metatrader5.TradeRetcodeInvalidStops
	} else if tp != 0 && (!aligned(tp, spec.TickSize) || buy && (tp <= base || tp-base < distance) ||
		!buy && (tp >= base || base-tp < distance)) {
		return metatrader5.TradeRetcodeInvalidStops
	}
	return 0
}

func (self *Virtual) checkVolumeLimit(symbol int, volume Double) EnumTradeRetcodes {
	limit := self.markets[symbol].spec.VolumeLimit
	if limit <= 0 {
		return 0
	}
	total := volume
	for index := range self.positions {
		if self.positions[index].symbol == symbol {
			total += self.positions[index].volume
		}
	}
	for index := range self.orders {
		if self.orders[index].symbol == symbol {
			total += self.orders[index].volumeInitial
		}
	}
	if total > limit+Epsilon {
		return metatrader5.TradeRetcodeLimitVolume
	}
	return 0
}

func (self *Virtual) checkOrder(current *request, item *order) EnumTradeRetcodes {
	market := current.market
	spec := &market.spec
	var flag metatrader5.EnumSymbolOrderFlags
	switch item.kind {
	case metatrader5.OrderTypeBuyLimit, metatrader5.OrderTypeSellLimit:
		flag = metatrader5.SymbolOrderLimit
	case metatrader5.OrderTypeBuyStop, metatrader5.OrderTypeSellStop:
		flag = metatrader5.SymbolOrderStop
	default:
		flag = metatrader5.SymbolOrderStopLimit
	}
	if spec.OrderMode&flag == 0 {
		return metatrader5.TradeRetcodeInvalidOrder
	} else if item.sl != 0 && spec.OrderMode&metatrader5.SymbolOrderSl == 0 {
		return metatrader5.TradeRetcodeInvalidStops
	} else if item.tp != 0 && spec.OrderMode&metatrader5.SymbolOrderTp == 0 {
		return metatrader5.TradeRetcodeInvalidStops
	} else if !checkPendingFilling(spec, item) {
		return metatrader5.TradeRetcodeInvalidFill
	} else if !checkPendingPrice(market, item) {
		return metatrader5.TradeRetcodeInvalidPrice
	}
	entry := item.priceOpen
	if flag == metatrader5.SymbolOrderStopLimit {
		entry = item.priceStoplimit
	}
	if retcode := self.checkStops(spec, item.buy(), entry, item.sl, item.tp); retcode != 0 {
		return retcode
	}
	expiration, ok := self.expiration(spec, item.lifetime, current.source.Expiration)
	if !ok {
		return metatrader5.TradeRetcodeInvalidExpiration
	}
	item.timeExpiration = expiration
	return 0
}

func (self *Virtual) expiration(spec *Symbol, lifetime metatrader5.EnumOrderTypeTime,
	value Datetime) (Datetime, bool) {
	switch lifetime {
	case metatrader5.OrderTimeGtc:
		return 0, spec.ExpirationMode&metatrader5.SymbolExpirationGtc != 0
	case metatrader5.OrderTimeDay:
		return endOfDay(self.time), spec.ExpirationMode&metatrader5.SymbolExpirationDay != 0
	case metatrader5.OrderTimeSpecified:
		return value, spec.ExpirationMode&metatrader5.SymbolExpirationSpecified != 0 &&
			value > self.time
	case metatrader5.OrderTimeSpecifiedDay:
		return endOfDay(value), spec.ExpirationMode&metatrader5.SymbolExpirationSpecifiedDay != 0 &&
			endOfDay(value) > self.time
	}
	return 0, false
}

func (self *Virtual) checkMoney(current *request, opening bool) EnumTradeRetcodes {
	before, ok := self.accountMargin(nil)
	if !ok {
		return metatrader5.TradeRetcodePriceOff
	}
	after := before
	if current.exposure.symbol >= 0 {
		if after, ok = self.accountMargin(&current.exposure); !ok {
			return metatrader5.TradeRetcodePriceOff
		}
	}
	equity := self.equity()
	if opening && after > before+Epsilon && after-before > equity-before {
		return metatrader5.TradeRetcodeNoMoney
	}
	if check := current.check; check != nil {
		check.Balance, check.Equity, check.Profit = self.balance, equity, self.floating()
		check.Margin, check.MarginFree = after, equity-after
		check.MarginLevel = self.level(equity, after)
	}
	return 0
}

func (self *Virtual) frozen(market *market, item *order) bool {
	freeze := Double(market.spec.FreezeLevel) * market.spec.Point
	if freeze <= 0 {
		return false
	}
	return abs(market.openPrice(item.buy())-item.priceOpen) <= freeze
}

func (self *Virtual) execute(source *order, buy bool, volume, price Double, target int) Ulong {
	market := &self.markets[source.symbol]
	spec := &market.spec
	item := deal{ticket: self.nextDeal(), order: source.ticket, symbol: source.symbol,
		name: spec.Name, time: self.time, timeMsc: self.timeMsc, kind: dealType(buy),
		entry: metatrader5.DealEntryIn, magic: source.magic, reason: dealReason(source.reason),
		volume: volume, price: price, commission: -spec.Commission * volume, sl: source.sl,
		tp: source.tp, comment: source.comment}
	if target < 0 {
		self.positions = append(self.positions, position{ticket: source.ticket,
			identifier: source.ticket, symbol: source.symbol, name: spec.Name, buy: buy,
			time: self.time, timeMsc: self.timeMsc, timeUpdate: self.time, updateMsc: self.timeMsc,
			magic: source.magic, reason: positionReason(source.reason), volume: volume,
			priceOpen: price, sl: source.sl, tp: source.tp, price: market.closePrice(buy),
			comment: source.comment})
		target = len(self.positions) - 1
	} else if position := &self.positions[target]; position.buy == buy {
		position.priceOpen = (position.priceOpen*position.volume + price*volume) /
			(position.volume + volume)
		position.volume += volume
		if source.sl != 0 || source.tp != 0 {
			position.sl, position.tp = source.sl, source.tp
		}
		position.timeUpdate, position.updateMsc = self.time, self.timeMsc
	} else {
		closed := min(volume, position.volume)
		share := closed / position.volume
		item.profit, _ = self.profit(market, position.buy, closed, position.priceOpen, price)
		item.swap = position.swap * share
		position.swap -= item.swap
		position.timeUpdate, position.updateMsc = self.time, self.timeMsc
		switch {
		case volume < position.volume-Epsilon:
			item.entry = metatrader5.DealEntryOut
			position.volume -= volume
		case volume <= position.volume+Epsilon:
			item.entry = metatrader5.DealEntryOut
			position.volume = 0
		default:
			item.entry = metatrader5.DealEntryInout
			position.buy, position.volume, position.priceOpen = buy, volume-position.volume, price
			position.ticket, position.sl, position.tp = source.ticket, source.sl, source.tp
			position.swap, position.price = 0, market.closePrice(buy)
		}
	}
	position := &self.positions[target]
	item.positionID = position.identifier
	source.positionID = position.identifier
	self.balance += item.profit + item.swap + item.commission
	self.addDeal(item)
	if position.volume <= Epsilon {
		self.removePosition(target)
	} else {
		self.update(target)
	}
	return item.ticket
}

func (self *Virtual) closeBy(source *order, idx int, volume, price Double, by Ulong) {
	position := &self.positions[idx]
	market := &self.markets[position.symbol]
	item := deal{ticket: self.nextDeal(), order: source.ticket, symbol: position.symbol,
		name: position.name, time: self.time, timeMsc: self.timeMsc, kind: dealType(!position.buy),
		entry: metatrader5.DealEntryOutBy, magic: source.magic, reason: dealReason(source.reason),
		positionID: position.identifier, volume: volume, price: price, comment: source.comment}
	share := volume / position.volume
	item.profit, _ = self.profit(market, position.buy, volume, position.priceOpen, price)
	item.swap = position.swap * share
	position.swap -= item.swap
	position.volume -= volume
	self.balance += item.profit + item.swap
	self.dealIdx[item.ticket] = len(self.deals)
	self.deals = append(self.deals, item)
	self.changed = true
	self.emitDeal(&self.deals[len(self.deals)-1], by)
	if position.volume <= Epsilon {
		self.removePosition(idx)
	} else {
		self.update(idx)
	}
}

func (self *Virtual) findIdentifier(identifier Ulong) int {
	for index := range self.positions {
		if self.positions[index].identifier == identifier {
			return index
		}
	}
	return -1
}

func (self *Virtual) finishOrder(idx int, state EnumOrderState) {
	item := self.removeOrder(idx)
	item.state, item.timeDone, item.doneMsc = state, self.time, self.timeMsc
	self.emitOrder(metatrader5.TradeTransactionOrderDelete, &item)
	self.addHistory(item)
}

func (self *market) liquidity(buy bool, volume, limit Double, consume bool) (Double, Double) {
	if len(self.book) == 0 {
		return volume, self.openPrice(buy)
	}
	clear(self.taken)
	var filled, cost Double
	for filled < volume-Epsilon {
		best := -1
		for index := range self.book {
			item := &self.book[index]
			if self.left[index]-self.taken[index] <= Epsilon {
				continue
			}
			switch item.Type {
			case metatrader5.BookTypeSell, metatrader5.BookTypeSellMarket:
				if buy && (best < 0 || item.Price < self.book[best].Price) {
					best = index
				}
			default:
				if !buy && (best < 0 || item.Price > self.book[best].Price) {
					best = index
				}
			}
		}
		if best < 0 || limit > 0 && (buy && self.book[best].Price > limit ||
			!buy && self.book[best].Price < limit) {
			break
		}
		take := min(self.left[best]-self.taken[best], volume-filled)
		filled, cost = filled+take, cost+take*self.book[best].Price
		self.taken[best] += take
	}
	if consume {
		for index := range self.left {
			self.left[index] -= self.taken[index]
		}
	}
	if filled <= Epsilon {
		return 0, 0
	}
	return filled, cost / filled
}
