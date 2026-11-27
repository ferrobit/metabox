package virtual

import "orion.io/tools/metabox/pkg/market/providers/mt5/types"

var _ types.Symbols = &Virtual{}

func (self *Virtual) SymbolsTotal(selected bool) Int {
	return Int(len(self.markets))
}

func (self *Virtual) SymbolName(index Int, selected bool) string {
	if index < 0 || int(index) >= len(self.markets) {
		self.setError(types.ErrMarketUnknownSymbol)
		return ""
	}
	return self.markets[index].spec.Name
}

// NOTE: Every symbol of the emulator is always shown in the market watch.
func (self *Virtual) SymbolSelect(name string, selection bool) bool {
	if self.market(name) == nil {
		return false
	} else if !selection {
		self.setError(types.ErrMarketSelectError)
		return false
	}
	return true
}

func (self *Virtual) SymbolExist(name string, isCustom *bool) bool {
	if isCustom != nil {
		*isCustom = false
	}
	_, ok := self.index[name]
	return ok
}

func (self *Virtual) SymbolIsSynchronized(name string) bool {
	return self.market(name) != nil
}

func (self *Virtual) SymbolInfoTick(symbol string, tick *MqlTick) bool {
	if market := self.market(symbol); market == nil {
		return false
	} else if tick == nil {
		self.setError(types.ErrInvalidParameter)
		return false
	} else if !market.ready {
		self.setError(types.ErrMarketLasttimeUnknown)
		return false
	} else {
		*tick = market.tick
		return true
	}
}

func (self *Virtual) SymbolInfoMarginRate(symbol string, orderType EnumOrderType, initial,
	maintenance *Double) bool {
	if market := self.market(symbol); market == nil {
		return false
	} else if initial == nil || maintenance == nil || orderType < types.OrderTypeBuy ||
		orderType > types.OrderTypeSellStopLimit {
		self.setError(types.ErrInvalidParameter)
		return false
	} else {
		*initial, *maintenance = market.spec.MarginRates[orderType], market.spec.MarginRates[orderType]
		return true
	}
}

func (self *Virtual) SymbolInfoInteger(symbol string, property types.EnumSymbolInfoInteger) Long {
	var result Long
	self.SymbolInfoIntegerValue(symbol, property, &result)
	return result
}

func (self *Virtual) SymbolInfoIntegerValue(symbol string, property types.EnumSymbolInfoInteger,
	value *Long) bool {
	market := self.market(symbol)
	if market == nil {
		return false
	} else if value == nil {
		self.setError(types.ErrInvalidParameter)
		return false
	}
	spec := &market.spec
	switch property {
	case types.SymbolSelect, types.SymbolVisible, types.SymbolExist, types.SymbolSpreadFloat:
		*value = 1
	case types.SymbolCustom:
		*value = 0
	case types.SymbolDigits:
		*value = Long(spec.Digits)
	case types.SymbolSpread:
		*value = Long(round((market.tick.Ask - market.tick.Bid) / spec.Point))
	case types.SymbolTime:
		*value = Long(market.tick.Time)
	case types.SymbolTimeMsc:
		*value = market.tick.TimeMsc
	case types.SymbolTicksBookdepth:
		*value = Long(len(market.book))
	case types.SymbolTradeCalcMode:
		*value = Long(spec.CalcMode)
	case types.SymbolTradeMode:
		*value = Long(spec.TradeMode)
	case types.SymbolTradeStopsLevel:
		*value = Long(spec.StopsLevel)
	case types.SymbolTradeFreezeLevel:
		*value = Long(spec.FreezeLevel)
	case types.SymbolTradeExemode:
		*value = Long(spec.Execution)
	case types.SymbolSwapMode:
		*value = Long(spec.SwapMode)
	case types.SymbolSwapRollover3days:
		*value = Long(spec.SwapTriple)
	case types.SymbolExpirationMode:
		*value = Long(spec.ExpirationMode)
	case types.SymbolFillingMode:
		*value = Long(spec.FillingMode)
	case types.SymbolOrderMode:
		*value = Long(spec.OrderMode)
	case types.SymbolMarginHedgedUseLeg:
		if *value = 0; spec.MarginHedgedLeg {
			*value = 1
		}
	default:
		self.setError(types.ErrMarketWrongProperty)
		return false
	}
	return true
}

func (self *Virtual) SymbolInfoDouble(symbol string, property types.EnumSymbolInfoDouble) Double {
	var result Double
	self.SymbolInfoDoubleValue(symbol, property, &result)
	return result
}

func (self *Virtual) SymbolInfoDoubleValue(symbol string, property types.EnumSymbolInfoDouble,
	value *Double) bool {
	market := self.market(symbol)
	if market == nil {
		return false
	} else if value == nil {
		self.setError(types.ErrInvalidParameter)
		return false
	}
	spec := &market.spec
	switch property {
	case types.SymbolBid:
		*value = market.tick.Bid
	case types.SymbolAsk:
		*value = market.tick.Ask
	case types.SymbolLast:
		*value = market.tick.Last
	case types.SymbolVolumeReal:
		*value = market.tick.VolumeReal
	case types.SymbolPoint:
		*value = spec.Point
	case types.SymbolTradeTickValue, types.SymbolTradeTickValueProfit,
		types.SymbolTradeTickValueLoss:
		if *value = spec.TickValue; spec.CurrencyProfit != self.config.Currency {
			*value, _ = self.convert(spec.TickValue, spec.CurrencyProfit)
		}
	case types.SymbolTradeTickSize:
		*value = spec.TickSize
	case types.SymbolTradeContractSize:
		*value = spec.ContractSize
	case types.SymbolTradeAccruedInterest:
		*value = spec.AccruedInterest
	case types.SymbolTradeFaceValue:
		*value = spec.FaceValue
	case types.SymbolVolumeMin:
		*value = spec.VolumeMin
	case types.SymbolVolumeMax:
		*value = spec.VolumeMax
	case types.SymbolVolumeStep:
		*value = spec.VolumeStep
	case types.SymbolVolumeLimit:
		*value = spec.VolumeLimit
	case types.SymbolSwapLong:
		*value = spec.SwapLong
	case types.SymbolSwapShort:
		*value = spec.SwapShort
	case types.SymbolMarginInitial:
		*value = spec.MarginInitial
	case types.SymbolMarginMaintenance:
		*value = spec.MarginMaintenance
	case types.SymbolMarginHedged:
		*value = spec.MarginHedged
	default:
		self.setError(types.ErrMarketWrongProperty)
		return false
	}
	return true
}

func (self *Virtual) SymbolInfoString(symbol string, property types.EnumSymbolInfoString) string {
	var result string
	self.SymbolInfoStringValue(symbol, property, &result)
	return result
}

func (self *Virtual) SymbolInfoStringValue(symbol string, property types.EnumSymbolInfoString,
	value *string) bool {
	market := self.market(symbol)
	if market == nil {
		return false
	} else if value == nil {
		self.setError(types.ErrInvalidParameter)
		return false
	}
	spec := &market.spec
	switch property {
	case types.SymbolCurrencyBase:
		*value = spec.CurrencyBase
	case types.SymbolCurrencyProfit:
		*value = spec.CurrencyProfit
	case types.SymbolCurrencyMargin:
		*value = spec.CurrencyMargin
	case types.SymbolDescription, types.SymbolPath:
		*value = spec.Name
	case types.SymbolBasis, types.SymbolCategory, types.SymbolCountry, types.SymbolSectorName,
		types.SymbolIndustryName, types.SymbolBank, types.SymbolExchange, types.SymbolFormula,
		types.SymbolIsin, types.SymbolPage:
		*value = ""
	default:
		self.setError(types.ErrMarketWrongProperty)
		return false
	}
	return true
}

func (self *Virtual) market(symbol string) *market {
	if index, ok := self.index[symbol]; ok {
		return &self.markets[index]
	}
	self.setError(types.ErrMarketUnknownSymbol)
	return nil
}
