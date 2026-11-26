package types

type EnumDayOfWeek Int
type EnumSymbolInfoInteger Int
type EnumSymbolInfoDouble Int
type EnumSymbolInfoString Int
type EnumSymbolChartMode Int
type EnumSymbolTradeMode Int
type EnumSymbolTradeExecution Int
type EnumSymbolCalcMode Int
type EnumSymbolOrderGtcMode Int
type EnumSymbolSwapMode Int
type EnumSymbolOptionMode Int
type EnumSymbolOptionRight Int
type EnumSymbolSector Int
type EnumSymbolIndustry Int
type EnumTickFlags Int
type EnumSymbolOrderFlags Int
type EnumSymbolFillingFlags Int
type EnumSymbolExpirationFlags Int

type Symbols interface {
	SymbolsTotal(selected bool) Int
	SymbolName(index Int, selected bool) string
	SymbolSelect(name string, selection bool) bool
	SymbolExist(name string, isCustom *bool) bool
	SymbolIsSynchronized(name string) bool
	SymbolInfoTick(symbol string, tick *MqlTick) bool
	SymbolInfoSessionQuote(symbol string, dayOfWeek EnumDayOfWeek, sessionIndex Uint,
		from, to *Datetime) bool
	SymbolInfoSessionTrade(symbol string, dayOfWeek EnumDayOfWeek, sessionIndex Uint,
		from, to *Datetime) bool
	SymbolInfoMarginRate(symbol string, orderType EnumOrderType, initial, maintenance *Double) bool
	SymbolInfoInteger(symbol string, property EnumSymbolInfoInteger) Long
	SymbolInfoIntegerValue(symbol string, property EnumSymbolInfoInteger, value *Long) bool
	SymbolInfoDouble(symbol string, property EnumSymbolInfoDouble) Double
	SymbolInfoDoubleValue(symbol string, property EnumSymbolInfoDouble, value *Double) bool
	SymbolInfoString(symbol string, property EnumSymbolInfoString) string
	SymbolInfoStringValue(symbol string, property EnumSymbolInfoString, value *string) bool
}

type SymbolsStub struct{}

var _ Symbols = SymbolsStub{}

func (self SymbolsStub) SymbolsTotal(selected bool) Int {
	panic("types.Symbols.SymbolsTotal is not implemented")
}

func (self SymbolsStub) SymbolName(index Int, selected bool) string {
	panic("types.Symbols.SymbolName is not implemented")
}

func (self SymbolsStub) SymbolSelect(name string, selection bool) bool {
	panic("types.Symbols.SymbolSelect is not implemented")
}

func (self SymbolsStub) SymbolExist(name string, isCustom *bool) bool {
	panic("types.Symbols.SymbolExist is not implemented")
}

func (self SymbolsStub) SymbolIsSynchronized(name string) bool {
	panic("types.Symbols.SymbolIsSynchronized is not implemented")
}

func (self SymbolsStub) SymbolInfoTick(symbol string, tick *MqlTick) bool {
	panic("types.Symbols.SymbolInfoTick is not implemented")
}

func (self SymbolsStub) SymbolInfoSessionQuote(symbol string, dayOfWeek EnumDayOfWeek,
	sessionIndex Uint, from, to *Datetime) bool {
	panic("types.Symbols.SymbolInfoSessionQuote is not implemented")
}

func (self SymbolsStub) SymbolInfoSessionTrade(symbol string, dayOfWeek EnumDayOfWeek,
	sessionIndex Uint, from, to *Datetime) bool {
	panic("types.Symbols.SymbolInfoSessionTrade is not implemented")
}

func (self SymbolsStub) SymbolInfoMarginRate(symbol string, orderType EnumOrderType,
	initial, maintenance *Double) bool {
	panic("types.Symbols.SymbolInfoMarginRate is not implemented")
}

func (self SymbolsStub) SymbolInfoInteger(symbol string, property EnumSymbolInfoInteger) Long {
	panic("types.Symbols.SymbolInfoInteger is not implemented")
}

func (self SymbolsStub) SymbolInfoIntegerValue(symbol string, property EnumSymbolInfoInteger,
	value *Long) bool {
	panic("types.Symbols.SymbolInfoIntegerValue is not implemented")
}

func (self SymbolsStub) SymbolInfoDouble(symbol string, property EnumSymbolInfoDouble) Double {
	panic("types.Symbols.SymbolInfoDouble is not implemented")
}

func (self SymbolsStub) SymbolInfoDoubleValue(symbol string, property EnumSymbolInfoDouble,
	value *Double) bool {
	panic("types.Symbols.SymbolInfoDoubleValue is not implemented")
}

func (self SymbolsStub) SymbolInfoString(symbol string, property EnumSymbolInfoString) string {
	panic("types.Symbols.SymbolInfoString is not implemented")
}

func (self SymbolsStub) SymbolInfoStringValue(symbol string, property EnumSymbolInfoString,
	value *string) bool {
	panic("types.Symbols.SymbolInfoStringValue is not implemented")
}
