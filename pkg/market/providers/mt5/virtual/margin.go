package virtual

import (
	"math"

	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
)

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

// NOTE: The money of a deal is rounded to the digits of the account currency, like a trade server
// NOTE: does it; otherwise the balance collects the noise of the floating point.
func (self *Virtual) money(value Double) Double {
	scale := math.Pow10(int(self.config.CurrencyDigits))
	return Double(math.Round(float64(value)*scale) / scale)
}

func (self *Virtual) profit(market *market, buy bool, volume, open, close Double) (Double, bool) {
	spec := &market.spec
	difference := close - open
	if !buy {
		difference = -difference
	}
	var result Double
	switch spec.CalcMode {
	case types.SymbolCalcModeFutures, types.SymbolCalcModeExchFutures,
		types.SymbolCalcModeExchFuturesForts:
		result = difference * volume * spec.TickValue / spec.TickSize
	case types.SymbolCalcModeExchBonds, types.SymbolCalcModeExchBondsMoex:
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
	buy := kind == types.OrderTypeBuy || kind == types.OrderTypeBuyLimit ||
		kind == types.OrderTypeBuyStop || kind == types.OrderTypeBuyStopLimit
	current := market.openPrice(buy)
	if current == 0 {
		current = price
	}
	leverage := Double(self.config.Leverage)
	var result Double
	switch spec.CalcMode {
	case types.SymbolCalcModeForex:
		result = volume * spec.ContractSize / leverage
	case types.SymbolCalcModeForexNoLeverage:
		result = volume * spec.ContractSize
	case types.SymbolCalcModeCfd:
		result = volume * spec.ContractSize * current
	case types.SymbolCalcModeCfdleverage:
		result = volume * spec.ContractSize * current / leverage
	case types.SymbolCalcModeCfdindex:
		result = volume * spec.ContractSize * current * spec.TickValue / spec.TickSize
	case types.SymbolCalcModeExchStocks, types.SymbolCalcModeExchStocksMoex:
		if last := market.tick.Last; last > 0 {
			current = last
		}
		result = volume * spec.ContractSize * current
	case types.SymbolCalcModeFutures, types.SymbolCalcModeExchFutures,
		types.SymbolCalcModeExchFuturesForts:
		result = volume * spec.MarginInitial
	case types.SymbolCalcModeExchBonds, types.SymbolCalcModeExchBondsMoex:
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
		case types.OrderTypeBuy:
			buyVolume, buyValue = buyVolume+extra.volume, buyValue+extra.volume*extra.price
		case types.OrderTypeSell:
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
		if buyMargin, ok = self.margin(market, types.OrderTypeBuy, buyVolume,
			buyValue/buyVolume); !ok {
			return 0, false
		}
	}
	if sellVolume > Epsilon {
		if sellMargin, ok = self.margin(market, types.OrderTypeSell, sellVolume,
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
