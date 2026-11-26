package virtual

import (
	"errors"
	"fmt"

	"orion.io/tools/metabox/pkg/market/providers/metatrader5"
)

func (self *Virtual) Tick(symbol string, tick *MqlTick) error {
	index, ok := self.index[symbol]
	if !ok {
		return fmt.Errorf("virtual.Tick failed: unknown symbol '%v'", symbol)
	} else if err := self.markets[index].update(tick); err != nil {
		return fmt.Errorf("virtual.Tick failed for '%v': %w", symbol, err)
	}
	market := &self.markets[index]
	self.advance(market.tick.Time, market.tick.TimeMsc)
	self.processOrders(index)
	self.processPositions(index)
	self.stopOut()
	return nil
}

func (self *Virtual) advance(time Datetime, timeMsc Long) {
	if timeMsc <= self.timeMsc {
		return
	}
	if previous := self.time; self.timeMsc != 0 && time/DaySeconds > previous/DaySeconds {
		self.rollover(previous / DaySeconds)
	}
	self.time, self.timeMsc = time, timeMsc
	for index := 0; index < len(self.orders); {
		if item := &self.orders[index]; item.timeExpiration != 0 && self.time >= item.timeExpiration {
			self.finishOrder(index, metatrader5.OrderStateExpired)
		} else {
			index++
		}
	}
}

func (self *Virtual) processOrders(symbol int) {
	for index := 0; index < len(self.orders); {
		if self.orders[index].symbol != symbol || !self.trigger(index) {
			index++
		}
	}
}

func (self *Virtual) trigger(idx int) bool {
	item := &self.orders[idx]
	market := &self.markets[item.symbol]
	bid, ask, price := market.tick.Bid, market.tick.Ask, item.priceOpen
	switch item.kind {
	case metatrader5.OrderTypeBuyLimit:
		if ask <= price+Epsilon {
			return self.activate(idx, price)
		}
	case metatrader5.OrderTypeSellLimit:
		if bid >= price-Epsilon {
			return self.activate(idx, price)
		}
	case metatrader5.OrderTypeBuyStop:
		if ask >= price-Epsilon {
			return self.activate(idx, ask)
		}
	case metatrader5.OrderTypeSellStop:
		if bid <= price+Epsilon {
			return self.activate(idx, bid)
		}
	case metatrader5.OrderTypeBuyStopLimit:
		if ask >= price-Epsilon {
			item.kind, item.priceOpen = metatrader5.OrderTypeBuyLimit, item.priceStoplimit
			self.changed = true
			self.emitOrder(metatrader5.TradeTransactionOrderUpdate, item)
			return self.trigger(idx)
		}
	case metatrader5.OrderTypeSellStopLimit:
		if bid <= price+Epsilon {
			item.kind, item.priceOpen = metatrader5.OrderTypeSellLimit, item.priceStoplimit
			self.changed = true
			self.emitOrder(metatrader5.TradeTransactionOrderUpdate, item)
			return self.trigger(idx)
		}
	}
	return false
}

func (self *Virtual) activate(idx int, price Double) bool {
	item := &self.orders[idx]
	buy := item.buy()
	target := -1
	if !self.hedging() {
		target = self.symbolPosition(item.symbol)
	}
	kind := orderType(buy)
	current := request{exposure: exposure{symbol: item.symbol, kind: kind,
		volume: item.volumeCurrent, price: price}}
	opening := target < 0 || self.positions[target].buy == buy ||
		item.volumeCurrent > self.positions[target].volume+Epsilon
	if self.checkMoney(&current, opening) != 0 {
		self.finishOrder(idx, metatrader5.OrderStateRejected)
		return true
	}
	source := self.removeOrder(idx)
	self.execute(&source, buy, source.volumeCurrent, price, target)
	source.state, source.volumeCurrent = metatrader5.OrderStateFilled, 0
	source.timeDone, source.doneMsc = self.time, self.timeMsc
	self.emitOrder(metatrader5.TradeTransactionOrderDelete, &source)
	self.addHistory(source)
	return true
}

func (self *Virtual) processPositions(symbol int) {
	for index := 0; index < len(self.positions); {
		position := &self.positions[index]
		if position.symbol != symbol {
			index++
			continue
		}
		self.update(index)
		market := &self.markets[symbol]
		price := market.closePrice(position.buy)
		switch {
		case position.sl != 0 && (position.buy && price <= position.sl ||
			!position.buy && price >= position.sl):
			self.closePosition(index, price, metatrader5.OrderReasonSl)
		case position.tp != 0 && (position.buy && price >= position.tp ||
			!position.buy && price <= position.tp):
			self.closePosition(index, position.tp, metatrader5.OrderReasonTp)
		default:
			index++
		}
	}
}

func (self *Virtual) update(idx int) {
	position := &self.positions[idx]
	market := &self.markets[position.symbol]
	position.price = market.closePrice(position.buy)
	if profit, ok := self.profit(market, position.buy, position.volume, position.priceOpen,
		position.price); ok {
		position.profit = profit
	}
}

func (self *Virtual) closePosition(idx int, price Double, reason EnumOrderReason) {
	position := &self.positions[idx]
	buy := !position.buy
	item := order{ticket: self.nextTicket(), symbol: position.symbol, name: position.name,
		kind: orderType(buy), state: metatrader5.OrderStateStarted,
		filling: metatrader5.OrderFillingFok, timeSetup: self.time, setupMsc: self.timeMsc,
		magic: position.magic, reason: reason, positionID: position.identifier,
		volumeInitial: position.volume, volumeCurrent: position.volume, priceOpen: price,
		sl: position.sl, tp: position.tp, comment: position.comment}
	switch reason {
	case metatrader5.OrderReasonSl:
		item.comment = fmt.Sprintf("[sl %v]", position.sl)
	case metatrader5.OrderReasonTp:
		item.comment = fmt.Sprintf("[tp %v]", position.tp)
	case metatrader5.OrderReasonSo:
		item.comment = "[so]"
	}
	self.emitOrder(metatrader5.TradeTransactionOrderAdd, &item)
	self.execute(&item, buy, item.volumeCurrent, price, idx)
	item.state, item.volumeCurrent = metatrader5.OrderStateFilled, 0
	item.timeDone, item.doneMsc = self.time, self.timeMsc
	self.emitOrder(metatrader5.TradeTransactionOrderDelete, &item)
	self.addHistory(item)
}

func (self *Virtual) stopOut() {
	for len(self.positions) != 0 && self.config.StopOut > 0 {
		margin, ok := self.accountMargin(nil)
		if !ok || margin <= 0 {
			return
		}
		equity := self.equity()
		if self.config.StopoutMode == metatrader5.AccountStopoutModeMoney {
			if equity > self.config.StopOut {
				return
			}
		} else if self.level(equity, margin) > self.config.StopOut {
			return
		}
		worst := 0
		for index := range self.positions {
			if self.positions[index].profit < self.positions[worst].profit {
				worst = index
			}
		}
		position := &self.positions[worst]
		market := &self.markets[position.symbol]
		self.closePosition(worst, market.closePrice(position.buy), metatrader5.OrderReasonSo)
	}
}

func (self *Virtual) rollover(day Datetime) {
	weekday := metatrader5.EnumDayOfWeek((day + EpochWeekday) % 7)
	for index := range self.positions {
		position := &self.positions[index]
		market := &self.markets[position.symbol]
		spec := &market.spec
		multiplier := Double(1)
		if weekday == spec.SwapTriple {
			multiplier = 3
		}
		rate := spec.SwapShort
		if position.buy {
			rate = spec.SwapLong
		}
		if swap, ok := self.swap(market, position, rate); ok {
			position.swap += swap * multiplier
		}
	}
}

func (self *Virtual) swap(market *market, position *position, rate Double) (Double, bool) {
	spec := &market.spec
	switch spec.SwapMode {
	case metatrader5.SymbolSwapModePoints:
		return self.profit(market, true, position.volume, 0, rate*spec.Point)
	case metatrader5.SymbolSwapModeCurrencySymbol:
		return self.convert(rate*position.volume, spec.CurrencyBase)
	case metatrader5.SymbolSwapModeCurrencyMargin:
		return self.convert(rate*position.volume, spec.CurrencyMargin)
	case metatrader5.SymbolSwapModeCurrencyDeposit:
		return rate * position.volume, true
	case metatrader5.SymbolSwapModeCurrencyProfit:
		return self.convert(rate*position.volume, spec.CurrencyProfit)
	case metatrader5.SymbolSwapModeInterestCurrent:
		return self.convert(position.price*spec.ContractSize*position.volume*rate/100/360,
			spec.CurrencyProfit)
	case metatrader5.SymbolSwapModeInterestOpen:
		return self.convert(position.priceOpen*spec.ContractSize*position.volume*rate/100/360,
			spec.CurrencyProfit)
	}
	return 0, true
}

func (self *market) update(tick *MqlTick) error {
	if tick == nil {
		return errors.New("unexpected <nil> tick")
	}
	current := *tick
	if current.TimeMsc == 0 {
		current.TimeMsc = Long(current.Time) * 1000
	} else if current.Time == 0 {
		current.Time = Datetime(current.TimeMsc / 1000)
	}
	if current.Bid <= 0 && current.Ask <= 0 && current.Last > 0 {
		current.Bid, current.Ask = current.Last, current.Last
	}
	if current.Bid <= 0 || current.Ask <= 0 {
		return fmt.Errorf("invalid prices (bid %v, ask %v)", current.Bid, current.Ask)
	} else if current.Ask < current.Bid {
		return fmt.Errorf("ask %v is below bid %v", current.Ask, current.Bid)
	}
	self.tick, self.ready = current, true
	return nil
}
