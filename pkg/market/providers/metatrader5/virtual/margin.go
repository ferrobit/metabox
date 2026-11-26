package virtual

import "orion.io/tools/metabox/pkg/market/providers/metatrader5"

type exposure struct {
	symbol int
	kind   EnumOrderType
	volume Double
	price  Double
}

func (self *Virtual) rate(source, target string) (Double, bool) {
	if source == target {
		return 1, true
	}
	for index := range self.markets {
		market := &self.markets[index]
		if !market.ready {
			continue
		}
		switch spec := &market.spec; {
		case spec.CurrencyBase == source && spec.CurrencyProfit == target && market.tick.Bid > 0:
			return market.tick.Bid, true
		case spec.CurrencyBase == target && spec.CurrencyProfit == source && market.tick.Ask > 0:
			return 1 / market.tick.Ask, true
		}
	}
	return 0, false
}

func (self *Virtual) convert(amount Double, currency string) (Double, bool) {
	if amount == 0 || currency == self.config.Currency {
		return amount, true
	} else if rate, ok := self.rate(currency, self.config.Currency); ok {
		return amount * rate, true
	} else {
		return 0, false
	}
}

func (self *Virtual) profit(market *market, buy bool, volume, open, close Double) (Double, bool) {
	spec := &market.spec
	difference := close - open
	if !buy {
		difference = -difference
	}
	var result Double
	switch spec.CalcMode {
	case metatrader5.SymbolCalcModeFutures, metatrader5.SymbolCalcModeExchFutures,
		metatrader5.SymbolCalcModeExchFuturesForts:
		result = difference * volume * spec.TickValue / spec.TickSize
	case metatrader5.SymbolCalcModeExchBonds, metatrader5.SymbolCalcModeExchBondsMoex:
		result = difference * volume * spec.ContractSize * spec.FaceValue / 100
	default:
		result = difference * volume * spec.ContractSize
	}
	return self.convert(result, spec.CurrencyProfit)
}

func (self *Virtual) margin(market *market, kind EnumOrderType, volume,
	price Double) (Double, bool) {
	spec := &market.spec
	rate := spec.MarginRates[kind]
	if rate == 0 || volume == 0 {
		return 0, true
	}
	buy := kind == metatrader5.OrderTypeBuy || kind == metatrader5.OrderTypeBuyLimit ||
		kind == metatrader5.OrderTypeBuyStop || kind == metatrader5.OrderTypeBuyStopLimit
	current := market.openPrice(buy)
	if current == 0 {
		current = price
	}
	leverage := Double(self.config.Leverage)
	var result Double
	switch spec.CalcMode {
	case metatrader5.SymbolCalcModeForex:
		result = volume * spec.ContractSize / leverage
	case metatrader5.SymbolCalcModeForexNoLeverage:
		result = volume * spec.ContractSize
	case metatrader5.SymbolCalcModeCfd:
		result = volume * spec.ContractSize * current
	case metatrader5.SymbolCalcModeCfdleverage:
		result = volume * spec.ContractSize * current / leverage
	case metatrader5.SymbolCalcModeCfdindex:
		result = volume * spec.ContractSize * current * spec.TickValue / spec.TickSize
	case metatrader5.SymbolCalcModeExchStocks, metatrader5.SymbolCalcModeExchStocksMoex:
		if last := market.tick.Last; last > 0 {
			current = last
		}
		result = volume * spec.ContractSize * current
	case metatrader5.SymbolCalcModeFutures, metatrader5.SymbolCalcModeExchFutures,
		metatrader5.SymbolCalcModeExchFuturesForts:
		result = volume * spec.MarginInitial
	case metatrader5.SymbolCalcModeExchBonds, metatrader5.SymbolCalcModeExchBondsMoex:
		result = volume * spec.ContractSize * spec.FaceValue * price / 100
	default:
		return 0, true
	}
	if spec.MarginInitial != 0 {
		result = volume * spec.MarginInitial
	}
	return self.convert(result*rate, spec.CurrencyMargin)
}

func (self *Virtual) symbolMargin(symbol int, extra *exposure) (Double, bool) {
	market := &self.markets[symbol]
	spec := &market.spec
	var buyVolume, buyValue, sellVolume, sellValue, result Double
	for index := range self.positions {
		if position := &self.positions[index]; position.symbol != symbol {
			continue
		} else if position.buy {
			buyVolume, buyValue = buyVolume+position.volume, buyValue+position.volume*position.priceOpen
		} else {
			sellVolume, sellValue = sellVolume+position.volume, sellValue+position.volume*position.priceOpen
		}
	}
	for index := range self.orders {
		if order := &self.orders[index]; order.symbol == symbol {
			if margin, ok := self.margin(market, order.kind, order.volumeCurrent, order.priceOpen); ok {
				result += margin
			} else {
				return 0, false
			}
		}
	}
	if extra != nil && extra.symbol == symbol {
		switch extra.kind {
		case metatrader5.OrderTypeBuy:
			buyVolume, buyValue = buyVolume+extra.volume, buyValue+extra.volume*extra.price
		case metatrader5.OrderTypeSell:
			sellVolume, sellValue = sellVolume+extra.volume, sellValue+extra.volume*extra.price
		default:
			if margin, ok := self.margin(market, extra.kind, extra.volume, extra.price); ok {
				result += margin
			} else {
				return 0, false
			}
		}
	}
	if !self.hedging() && buyVolume > 0 && sellVolume > 0 {
		covered := min(buyVolume, sellVolume)
		buyValue -= covered * buyValue / buyVolume
		sellValue -= covered * sellValue / sellVolume
		buyVolume, sellVolume = buyVolume-covered, sellVolume-covered
	}
	var buyMargin, sellMargin Double
	var ok bool
	if buyVolume > Epsilon {
		if buyMargin, ok = self.margin(market, metatrader5.OrderTypeBuy, buyVolume,
			buyValue/buyVolume); !ok {
			return 0, false
		}
	}
	if sellVolume > Epsilon {
		if sellMargin, ok = self.margin(market, metatrader5.OrderTypeSell, sellVolume,
			sellValue/sellVolume); !ok {
			return 0, false
		}
	}
	if !self.hedging() || buyVolume <= Epsilon || sellVolume <= Epsilon {
		return result + buyMargin + sellMargin, true
	} else if spec.MarginHedgedLeg {
		return result + max(buyMargin, sellMargin), true
	}
	covered := min(buyVolume, sellVolume)
	buyShare, sellShare := (buyVolume-covered)/buyVolume, (sellVolume-covered)/sellVolume
	result += buyMargin*buyShare + sellMargin*sellShare
	if spec.MarginHedged == 0 {
		return result, true
	} else if spec.MarginInitial != 0 {
		hedged, ok := self.convert(covered*spec.MarginHedged, spec.CurrencyMargin)
		return result + hedged, ok
	}
	full := (buyMargin*(1-buyShare) + sellMargin*(1-sellShare)) / 2
	return result + full*spec.MarginHedged/spec.ContractSize, true
}

func (self *Virtual) accountMargin(extra *exposure) (Double, bool) {
	var result Double
	for index := range self.markets {
		if margin, ok := self.symbolMargin(index, extra); ok {
			result += margin
		} else {
			return 0, false
		}
	}
	return result, true
}

func (self *Virtual) floating() Double {
	var result Double
	for index := range self.positions {
		result += self.positions[index].profit + self.positions[index].swap
	}
	return result
}

func (self *Virtual) equity() Double {
	return self.balance + self.credit + self.floating()
}

func (self *Virtual) level(equity, margin Double) Double {
	if margin == 0 {
		return 0
	}
	return equity / margin * 100
}
