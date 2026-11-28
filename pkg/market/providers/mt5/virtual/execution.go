package virtual

import "orion.io/tools/metabox/pkg/market/providers/mt5/types"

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

func checkMarketFilling(spec *Symbol, filling types.EnumOrderTypeFilling) bool {
	instant := spec.Execution == types.SymbolTradeExecutionInstant ||
		spec.Execution == types.SymbolTradeExecutionRequest
	switch filling {
	case types.OrderFillingFok:
		return instant || spec.FillingMode&types.SymbolFillingFok != 0
	case types.OrderFillingIoc:
		return instant || spec.FillingMode&types.SymbolFillingIoc != 0
	case types.OrderFillingReturn:
		return spec.Execution != types.SymbolTradeExecutionMarket
	}
	return false
}

func checkPendingFilling(spec *Symbol, item *order) bool {
	limit := item.kind != types.OrderTypeBuyStop && item.kind != types.OrderTypeSellStop
	switch item.filling {
	case types.OrderFillingBoc:
		return limit && spec.FillingMode&types.SymbolFillingBoc != 0
	case types.OrderFillingReturn:
		return true
	case types.OrderFillingFok:
		return spec.Execution != types.SymbolTradeExecutionExchange ||
			spec.FillingMode&types.SymbolFillingFok != 0
	case types.OrderFillingIoc:
		return spec.Execution != types.SymbolTradeExecutionExchange ||
			spec.FillingMode&types.SymbolFillingIoc != 0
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
	boc := item.filling == types.OrderFillingBoc
	switch item.kind {
	case types.OrderTypeBuyLimit:
		return ask-price >= distance && (!boc || price < ask)
	case types.OrderTypeSellLimit:
		return price-bid >= distance && (!boc || price > bid)
	case types.OrderTypeBuyStop:
		return price-ask >= distance
	case types.OrderTypeSellStop:
		return bid-price >= distance
	case types.OrderTypeBuyStopLimit:
		return price-ask >= distance && stoplimit > 0 && aligned(stoplimit, spec.TickSize) &&
			price-stoplimit >= distance
	case types.OrderTypeSellStopLimit:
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
	case types.TradeActionDeal:
		return self.actionDeal(&current)
	case types.TradeActionPending:
		return self.actionPending(&current)
	case types.TradeActionSltp:
		return self.actionStops(&current)
	case types.TradeActionModify:
		return self.actionModify(&current)
	case types.TradeActionRemove:
		return self.actionRemove(&current)
	case types.TradeActionCloseBy:
		return self.actionCloseBy(&current)
	}
	return types.TradeRetcodeInvalid
}

func (self *Virtual) lookup(current *request, name string) EnumTradeRetcodes {
	if index, ok := self.index[name]; !ok {
		self.setError(types.ErrMarketUnknownSymbol)
		return types.TradeRetcodeInvalid
	} else if current.symbol, current.market = index, &self.markets[index]; !current.market.ready {
		return types.TradeRetcodePriceOff
	}
	return 0
}

func (self *Virtual) actionDeal(current *request) EnumTradeRetcodes {
	source := current.source
	if retcode := self.lookup(current, source.Symbol); retcode != 0 {
		return retcode
	} else if source.Type != types.OrderTypeBuy && source.Type != types.OrderTypeSell {
		return types.TradeRetcodeInvalid
	}
	market := current.market
	spec := &market.spec
	buy := source.Type == types.OrderTypeBuy
	target := -1
	if source.Position != 0 {
		if target = self.findPosition(source.Position); target < 0 {
			return types.TradeRetcodePositionClosed
		} else if self.positions[target].symbol != current.symbol {
			return types.TradeRetcodeInvalid
		}
	} else if !self.hedging() {
		target = self.symbolPosition(current.symbol)
	}
	opening := source.Volume
	if target >= 0 {
		position := &self.positions[target]
		if self.hedging() && position.buy == buy {
			return types.TradeRetcodeInvalid
		} else if self.hedging() && source.Volume > position.volume+Epsilon {
			return types.TradeRetcodeInvalidCloseVolume
		} else if self.hedging() && self.config.FifoClose && !self.oldest(target) {
			return types.TradeRetcodeFifoClose
		} else if position.buy != buy {
			opening = max(0, source.Volume-position.volume)
		}
	}
	if retcode := self.checkTradeMode(spec, buy, opening > Epsilon); retcode != 0 {
		return retcode
	} else if spec.OrderMode&types.SymbolOrderMarket == 0 {
		return types.TradeRetcodeInvalidOrder
	} else if !checkVolume(spec, source.Volume) {
		return types.TradeRetcodeInvalidVolume
	} else if !checkMarketFilling(spec, source.TypeFilling) {
		return types.TradeRetcodeInvalidFill
	}
	price := market.openPrice(buy)
	limit := Double(0)
	switch spec.Execution {
	case types.SymbolTradeExecutionInstant, types.SymbolTradeExecutionRequest:
		if source.Price <= 0 {
			return types.TradeRetcodeInvalidPrice
		} else if abs(source.Price-price) > Double(source.Deviation)*spec.Point+Epsilon {
			current.result.Bid, current.result.Ask = market.tick.Bid, market.tick.Ask
			return types.TradeRetcodeRequote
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
		return types.TradeRetcodeReject
	} else if volume < source.Volume-Epsilon && source.TypeFilling == types.OrderFillingFok {
		return types.TradeRetcodeReject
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
		kind: source.Type, state: types.OrderStateStarted, filling: source.TypeFilling,
		timeSetup: self.time, setupMsc: self.timeMsc, magic: source.Magic,
		reason: types.OrderReasonExpert, volumeInitial: source.Volume,
		volumeCurrent: source.Volume, priceOpen: source.Price, sl: source.Sl, tp: source.Tp,
		comment: source.Comment}
	if item.priceOpen == 0 {
		item.priceOpen = price
	}
	self.emitOrder(types.TradeTransactionOrderAdd, &item)
	result := current.result
	result.Deal = self.execute(&item, buy, volume, price, target)
	result.Order, result.Volume, result.Price = item.ticket, volume, price
	result.Bid, result.Ask = market.tick.Bid, market.tick.Ask
	item.volumeCurrent = source.Volume - volume
	item.timeDone, item.doneMsc = self.time, self.timeMsc
	if item.state = types.OrderStateFilled; item.volumeCurrent > Epsilon {
		item.state = types.OrderStateCanceled
	}
	self.emitOrder(types.TradeTransactionOrderDelete, &item)
	self.addHistory(item)
	if volume < source.Volume-Epsilon {
		return types.TradeRetcodeDonePartial
	}
	return types.TradeRetcodeDone
}

func (self *Virtual) actionPending(current *request) EnumTradeRetcodes {
	source := current.source
	if retcode := self.lookup(current, source.Symbol); retcode != 0 {
		return retcode
	}
	item := order{kind: source.Type, filling: source.TypeFilling, lifetime: source.TypeTime,
		priceOpen: source.Price, priceStoplimit: source.Stoplimit, sl: source.Sl, tp: source.Tp}
	if !item.pending() {
		return types.TradeRetcodeInvalid
	}
	spec := &current.market.spec
	if retcode := self.checkTradeMode(spec, item.buy(), true); retcode != 0 {
		return retcode
	} else if !checkVolume(spec, source.Volume) {
		return types.TradeRetcodeInvalidVolume
	} else if retcode := self.checkOrder(current, &item); retcode != 0 {
		return retcode
	} else if limit := self.config.LimitOrders; limit > 0 && len(self.orders) >= int(limit) {
		return types.TradeRetcodeLimitOrders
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
	item.state, item.timeSetup, item.setupMsc = types.OrderStatePlaced, self.time, self.timeMsc
	item.magic, item.reason, item.comment = source.Magic, types.OrderReasonExpert, source.Comment
	item.volumeInitial, item.volumeCurrent = source.Volume, source.Volume
	self.orders = append(self.orders, item)
	self.changed = true
	self.emitOrder(types.TradeTransactionOrderAdd, &self.orders[len(self.orders)-1])
	result := current.result
	result.Order, result.Volume, result.Price = item.ticket, item.volumeInitial, item.priceOpen
	result.Bid, result.Ask = current.market.tick.Bid, current.market.tick.Ask
	return types.TradeRetcodeDone
}

func (self *Virtual) actionModify(current *request) EnumTradeRetcodes {
	source := current.source
	idx := self.findOrder(source.Order)
	if idx < 0 {
		self.setError(types.ErrTradeOrderNotFound)
		return types.TradeRetcodeInvalidOrder
	}
	original := &self.orders[idx]
	if current.symbol, current.market = original.symbol,
		&self.markets[original.symbol]; !current.market.ready {
		return types.TradeRetcodePriceOff
	}
	item := *original
	item.priceOpen, item.sl, item.tp = source.Price, source.Sl, source.Tp
	item.lifetime = source.TypeTime
	if item.kind == types.OrderTypeBuyStopLimit ||
		item.kind == types.OrderTypeSellStopLimit {
		item.priceStoplimit = source.Stoplimit
	}
	if self.frozen(current.market, original) {
		return types.TradeRetcodeFrozen
	} else if retcode := self.checkOrder(current, &item); retcode != 0 {
		return retcode
	} else if item.priceOpen == original.priceOpen && item.sl == original.sl &&
		item.tp == original.tp && item.priceStoplimit == original.priceStoplimit &&
		item.lifetime == original.lifetime && item.timeExpiration == original.timeExpiration {
		return types.TradeRetcodeNoChanges
	} else if current.check != nil {
		current.exposure = exposure{symbol: -1}
		return self.checkMoney(current, false)
	}
	*original = item
	self.changed = true
	self.emitOrder(types.TradeTransactionOrderUpdate, original)
	result := current.result
	result.Order, result.Volume, result.Price = item.ticket, item.volumeCurrent, item.priceOpen
	result.Bid, result.Ask = current.market.tick.Bid, current.market.tick.Ask
	return types.TradeRetcodeDone
}

func (self *Virtual) actionRemove(current *request) EnumTradeRetcodes {
	idx := self.findOrder(current.source.Order)
	if idx < 0 {
		self.setError(types.ErrTradeOrderNotFound)
		return types.TradeRetcodeInvalidOrder
	}
	market := &self.markets[self.orders[idx].symbol]
	if self.frozen(market, &self.orders[idx]) {
		return types.TradeRetcodeFrozen
	} else if current.check != nil {
		current.exposure = exposure{symbol: -1}
		return self.checkMoney(current, false)
	}
	current.result.Order = self.orders[idx].ticket
	self.finishOrder(idx, types.OrderStateCanceled)
	return types.TradeRetcodeDone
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
		self.setError(types.ErrTradePositionNotFound)
		return types.TradeRetcodePositionClosed
	}
	position := &self.positions[idx]
	market := &self.markets[position.symbol]
	spec := &market.spec
	if !market.ready {
		return types.TradeRetcodePriceOff
	} else if spec.TradeMode == types.SymbolTradeModeDisabled {
		return types.TradeRetcodeTradeDisabled
	} else if source.Sl != 0 && spec.OrderMode&types.SymbolOrderSl == 0 {
		return types.TradeRetcodeInvalidStops
	} else if source.Tp != 0 && spec.OrderMode&types.SymbolOrderTp == 0 {
		return types.TradeRetcodeInvalidStops
	} else if source.Sl == position.sl && source.Tp == position.tp {
		return types.TradeRetcodeNoChanges
	}
	price := market.closePrice(position.buy)
	freeze := Double(spec.FreezeLevel) * spec.Point
	if freeze > 0 && (position.sl != 0 && abs(price-position.sl) <= freeze ||
		position.tp != 0 && abs(position.tp-price) <= freeze) {
		return types.TradeRetcodeFrozen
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
	return types.TradeRetcodeDone
}

func (self *Virtual) actionCloseBy(current *request) EnumTradeRetcodes {
	source := current.source
	if !self.hedging() {
		return types.TradeRetcodeInvalid
	}
	first, second := self.findPosition(source.Position), self.findPosition(source.PositionBy)
	if first < 0 || second < 0 {
		self.setError(types.ErrTradePositionNotFound)
		return types.TradeRetcodePositionClosed
	}
	position, opposite := &self.positions[first], &self.positions[second]
	market := &self.markets[position.symbol]
	spec := &market.spec
	if first == second || position.symbol != opposite.symbol || position.buy == opposite.buy {
		return types.TradeRetcodeInvalid
	} else if spec.OrderMode&types.SymbolOrderCloseby == 0 {
		return types.TradeRetcodeInvalidOrder
	} else if spec.TradeMode == types.SymbolTradeModeDisabled {
		return types.TradeRetcodeTradeDisabled
	} else if !market.ready {
		return types.TradeRetcodePriceOff
	} else if current.check != nil {
		current.exposure = exposure{symbol: -1}
		return self.checkMoney(current, false)
	}
	volume, price := min(position.volume, opposite.volume), opposite.priceOpen
	item := order{ticket: self.nextTicket(), symbol: position.symbol, name: spec.Name,
		kind: types.OrderTypeCloseBy, state: types.OrderStateStarted,
		timeSetup: self.time, setupMsc: self.timeMsc, magic: source.Magic,
		reason: types.OrderReasonExpert, positionID: position.identifier,
		positionByID: opposite.identifier, volumeInitial: volume, volumeCurrent: volume,
		priceOpen: price, comment: source.Comment}
	self.emitOrder(types.TradeTransactionOrderAdd, &item)
	identifier, oppositeID := position.identifier, opposite.identifier
	self.closeBy(&item, first, volume, price, oppositeID)
	if second = self.findIdentifier(oppositeID); second >= 0 {
		self.closeBy(&item, second, volume, price, identifier)
	}
	item.volumeCurrent, item.state = 0, types.OrderStateFilled
	item.timeDone, item.doneMsc = self.time, self.timeMsc
	self.emitOrder(types.TradeTransactionOrderDelete, &item)
	self.addHistory(item)
	current.result.Order, current.result.Volume, current.result.Price = item.ticket, volume, price
	current.result.Bid, current.result.Ask = market.tick.Bid, market.tick.Ask
	return types.TradeRetcodeDone
}

func (self *Virtual) checkTradeMode(spec *Symbol, buy, opening bool) EnumTradeRetcodes {
	switch spec.TradeMode {
	case types.SymbolTradeModeDisabled:
		return types.TradeRetcodeTradeDisabled
	case types.SymbolTradeModeCloseonly:
		if opening {
			return types.TradeRetcodeCloseOnly
		}
	case types.SymbolTradeModeLongonly:
		if opening && !buy {
			return types.TradeRetcodeLongOnly
		}
	case types.SymbolTradeModeShortonly:
		if opening && buy {
			return types.TradeRetcodeShortOnly
		}
	}
	if spec.CalcMode == types.SymbolCalcModeServCollateral {
		return types.TradeRetcodeTradeDisabled
	}
	return 0
}

func (self *Virtual) checkStops(spec *Symbol, buy bool, base, sl, tp Double) EnumTradeRetcodes {
	distance := Double(spec.StopsLevel)*spec.Point - Epsilon
	if sl < 0 || tp < 0 {
		return types.TradeRetcodeInvalidStops
	} else if sl != 0 && (!aligned(sl, spec.TickSize) || buy && (sl >= base || base-sl < distance) ||
		!buy && (sl <= base || sl-base < distance)) {
		return types.TradeRetcodeInvalidStops
	} else if tp != 0 && (!aligned(tp, spec.TickSize) || buy && (tp <= base || tp-base < distance) ||
		!buy && (tp >= base || base-tp < distance)) {
		return types.TradeRetcodeInvalidStops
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
		return types.TradeRetcodeLimitVolume
	}
	return 0
}

func (self *Virtual) checkOrder(current *request, item *order) EnumTradeRetcodes {
	market := current.market
	spec := &market.spec
	var flag types.EnumSymbolOrderFlags
	switch item.kind {
	case types.OrderTypeBuyLimit, types.OrderTypeSellLimit:
		flag = types.SymbolOrderLimit
	case types.OrderTypeBuyStop, types.OrderTypeSellStop:
		flag = types.SymbolOrderStop
	default:
		flag = types.SymbolOrderStopLimit
	}
	if spec.OrderMode&flag == 0 {
		return types.TradeRetcodeInvalidOrder
	} else if item.sl != 0 && spec.OrderMode&types.SymbolOrderSl == 0 {
		return types.TradeRetcodeInvalidStops
	} else if item.tp != 0 && spec.OrderMode&types.SymbolOrderTp == 0 {
		return types.TradeRetcodeInvalidStops
	} else if !checkPendingFilling(spec, item) {
		return types.TradeRetcodeInvalidFill
	} else if !checkPendingPrice(market, item) {
		return types.TradeRetcodeInvalidPrice
	}
	entry := item.priceOpen
	if flag == types.SymbolOrderStopLimit {
		entry = item.priceStoplimit
	}
	if retcode := self.checkStops(spec, item.buy(), entry, item.sl, item.tp); retcode != 0 {
		return retcode
	}
	expiration, ok := self.expiration(spec, item.lifetime, current.source.Expiration)
	if !ok {
		return types.TradeRetcodeInvalidExpiration
	}
	item.timeExpiration = expiration
	return 0
}

func (self *Virtual) expiration(spec *Symbol, lifetime types.EnumOrderTypeTime,
	value Datetime) (Datetime, bool) {
	switch lifetime {
	case types.OrderTimeGtc:
		return 0, spec.ExpirationMode&types.SymbolExpirationGtc != 0
	case types.OrderTimeDay:
		return endOfDay(self.time), spec.ExpirationMode&types.SymbolExpirationDay != 0
	case types.OrderTimeSpecified:
		return value, spec.ExpirationMode&types.SymbolExpirationSpecified != 0 &&
			value > self.time
	case types.OrderTimeSpecifiedDay:
		return endOfDay(value), spec.ExpirationMode&types.SymbolExpirationSpecifiedDay != 0 &&
			endOfDay(value) > self.time
	}
	return 0, false
}

func (self *Virtual) checkMoney(current *request, opening bool) EnumTradeRetcodes {
	before, ok := self.accountMargin(nil)
	if !ok {
		return types.TradeRetcodePriceOff
	}
	after := before
	if current.exposure.symbol >= 0 {
		if after, ok = self.accountMargin(&current.exposure); !ok {
			return types.TradeRetcodePriceOff
		}
	}
	equity := self.equity()
	if opening && after > before+Epsilon && after-before > equity-before {
		return types.TradeRetcodeNoMoney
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
		entry: types.DealEntryIn, magic: source.magic, reason: dealReason(source.reason),
		volume: volume, price: price, commission: self.money(-spec.Commission * volume),
		sl: source.sl, tp: source.tp, comment: source.comment}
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
		position.volume = snap(position.volume+volume, spec.VolumeStep)
		if source.sl != 0 || source.tp != 0 {
			position.sl, position.tp = source.sl, source.tp
		}
		position.timeUpdate, position.updateMsc = self.time, self.timeMsc
	} else {
		closed := min(volume, position.volume)
		share := closed / position.volume
		item.profit, _ = self.profit(market, position.buy, closed, position.priceOpen, price)
		item.profit, item.swap = self.money(item.profit), self.money(position.swap*share)
		position.swap -= item.swap
		position.timeUpdate, position.updateMsc = self.time, self.timeMsc
		switch {
		case volume < position.volume-Epsilon:
			item.entry = types.DealEntryOut
			position.volume = snap(position.volume-volume, spec.VolumeStep)
		case volume <= position.volume+Epsilon:
			item.entry = types.DealEntryOut
			position.volume = 0
		default:
			item.entry = types.DealEntryInout
			position.buy, position.priceOpen = buy, price
			position.volume = snap(volume-position.volume, spec.VolumeStep)
			position.ticket, position.sl, position.tp = source.ticket, source.sl, source.tp
			position.swap, position.price = 0, market.closePrice(buy)
		}
	}
	position := &self.positions[target]
	item.positionID = position.identifier
	source.positionID = position.identifier
	self.balance = self.money(self.balance + item.profit + item.swap + item.commission)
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
		entry: types.DealEntryOutBy, magic: source.magic, reason: dealReason(source.reason),
		positionID: position.identifier, volume: volume, price: price, comment: source.comment}
	share := volume / position.volume
	item.profit, _ = self.profit(market, position.buy, volume, position.priceOpen, price)
	item.profit, item.swap = self.money(item.profit), self.money(position.swap*share)
	position.swap -= item.swap
	position.volume = snap(position.volume-volume, market.spec.VolumeStep)
	self.balance = self.money(self.balance + item.profit + item.swap)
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
	self.emitOrder(types.TradeTransactionOrderDelete, &item)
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
			case types.BookTypeSell, types.BookTypeSellMarket:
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
