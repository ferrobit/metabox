package types

type CustomSymbols interface {
	CustomSymbolCreate(name, path, origin string) bool
	CustomSymbolDelete(name string) bool
	CustomSymbolSetInteger(name string, property EnumSymbolInfoInteger, value Long) bool
	CustomSymbolSetDouble(name string, property EnumSymbolInfoDouble, value Double) bool
	CustomSymbolSetString(name string, property EnumSymbolInfoString, value string) bool
	CustomSymbolSetMarginRate(name string, orderType EnumOrderType, initial, maintenance Double) bool
	CustomSymbolSetSessionQuote(name string, dayOfWeek EnumDayOfWeek, sessionIndex Uint,
		from, to Datetime) bool
	CustomSymbolSetSessionTrade(name string, dayOfWeek EnumDayOfWeek, sessionIndex Uint,
		from, to Datetime) bool
	CustomRatesUpdate(symbol string, rates []MqlRates, count Uint) Int
	CustomRatesReplace(symbol string, from, to Datetime, rates []MqlRates, count Uint) Int
	CustomRatesDelete(symbol string, from, to Datetime) Int
	CustomTicksAdd(symbol string, ticks []MqlTick, count Uint) Int
	CustomTicksReplace(symbol string, fromMsc, toMsc Long, ticks []MqlTick, count Uint) Int
	CustomTicksDelete(symbol string, fromMsc, toMsc Long) Int
	CustomBookAdd(symbol string, books []MqlBookInfo, count Uint) Int
}

type CustomSymbolsStub struct{}

var _ CustomSymbols = CustomSymbolsStub{}

func (self CustomSymbolsStub) CustomSymbolCreate(name, path, origin string) bool {
	panic("types.CustomSymbols.CustomSymbolCreate is not implemented")
}

func (self CustomSymbolsStub) CustomSymbolDelete(name string) bool {
	panic("types.CustomSymbols.CustomSymbolDelete is not implemented")
}

func (self CustomSymbolsStub) CustomSymbolSetInteger(name string, property EnumSymbolInfoInteger,
	value Long) bool {
	panic("types.CustomSymbols.CustomSymbolSetInteger is not implemented")
}

func (self CustomSymbolsStub) CustomSymbolSetDouble(name string, property EnumSymbolInfoDouble,
	value Double) bool {
	panic("types.CustomSymbols.CustomSymbolSetDouble is not implemented")
}

func (self CustomSymbolsStub) CustomSymbolSetString(name string, property EnumSymbolInfoString,
	value string) bool {
	panic("types.CustomSymbols.CustomSymbolSetString is not implemented")
}

func (self CustomSymbolsStub) CustomSymbolSetMarginRate(name string, orderType EnumOrderType,
	initial, maintenance Double) bool {
	panic("types.CustomSymbols.CustomSymbolSetMarginRate is not implemented")
}

func (self CustomSymbolsStub) CustomSymbolSetSessionQuote(name string, dayOfWeek EnumDayOfWeek,
	sessionIndex Uint, from, to Datetime) bool {
	panic("types.CustomSymbols.CustomSymbolSetSessionQuote is not implemented")
}

func (self CustomSymbolsStub) CustomSymbolSetSessionTrade(name string, dayOfWeek EnumDayOfWeek,
	sessionIndex Uint, from, to Datetime) bool {
	panic("types.CustomSymbols.CustomSymbolSetSessionTrade is not implemented")
}

func (self CustomSymbolsStub) CustomRatesUpdate(symbol string, rates []MqlRates, count Uint) Int {
	panic("types.CustomSymbols.CustomRatesUpdate is not implemented")
}

func (self CustomSymbolsStub) CustomRatesReplace(symbol string, from, to Datetime, rates []MqlRates,
	count Uint) Int {
	panic("types.CustomSymbols.CustomRatesReplace is not implemented")
}

func (self CustomSymbolsStub) CustomRatesDelete(symbol string, from, to Datetime) Int {
	panic("types.CustomSymbols.CustomRatesDelete is not implemented")
}

func (self CustomSymbolsStub) CustomTicksAdd(symbol string, ticks []MqlTick, count Uint) Int {
	panic("types.CustomSymbols.CustomTicksAdd is not implemented")
}

func (self CustomSymbolsStub) CustomTicksReplace(symbol string, fromMsc, toMsc Long,
	ticks []MqlTick, count Uint) Int {
	panic("types.CustomSymbols.CustomTicksReplace is not implemented")
}

func (self CustomSymbolsStub) CustomTicksDelete(symbol string, fromMsc, toMsc Long) Int {
	panic("types.CustomSymbols.CustomTicksDelete is not implemented")
}

func (self CustomSymbolsStub) CustomBookAdd(symbol string, books []MqlBookInfo, count Uint) Int {
	panic("types.CustomSymbols.CustomBookAdd is not implemented")
}
