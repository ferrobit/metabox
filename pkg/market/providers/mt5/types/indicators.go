package types

type EnumAppliedPrice Int
type EnumAppliedVolume Int
type EnumMaMethod Int
type EnumStoPrice Int
type EnumDatatype Int
type EnumIndicator Int
type EnumIndicatorLines Int

type MqlParam struct {
	Type         EnumDatatype
	IntegerValue Long
	DoubleValue  Double
	StringValue  string
}

type Indicators interface {
	ICustom(symbol string, timeframe EnumTimeframes, pathname string, args ...any) Int
	BarsCalculated(handle Int) Int
	CopyBuffer(handle, buffer, offset, count Int, array *[]Double) Int
	CopyBufferFrom(handle, buffer Int, start Datetime, count Int, array *[]Double) Int
	CopyBufferRange(handle, buffer Int, start, stop Datetime, array *[]Double) Int
	IAC(symbol string, timeframe EnumTimeframes) Int
	IAD(symbol string, timeframe EnumTimeframes, volume EnumAppliedVolume) Int
	IADX(symbol string, timeframe EnumTimeframes, period Int) Int
	IADXWilder(symbol string, timeframe EnumTimeframes, period Int) Int
	IAlligator(symbol string, timeframe EnumTimeframes,
		jawPeriod, jawShift, teethPeriod, teethShift, lipsPeriod, lipsShift Int, method EnumMaMethod,
		price EnumAppliedPrice) Int
	IAMA(symbol string, timeframe EnumTimeframes, period, fast, slow, shift Int,
		price EnumAppliedPrice) Int
	IAO(symbol string, timeframe EnumTimeframes) Int
	IATR(symbol string, timeframe EnumTimeframes, period Int) Int
	IBands(symbol string, timeframe EnumTimeframes, period, shift Int, deviation Double,
		price EnumAppliedPrice) Int
	IBearsPower(symbol string, timeframe EnumTimeframes, period Int) Int
	IBullsPower(symbol string, timeframe EnumTimeframes, period Int) Int
	IBWMFI(symbol string, timeframe EnumTimeframes, volume EnumAppliedVolume) Int
	ICCI(symbol string, timeframe EnumTimeframes, period Int, price EnumAppliedPrice) Int
	IChaikin(symbol string, timeframe EnumTimeframes, fast, slow Int, method EnumMaMethod,
		volume EnumAppliedVolume) Int
	IDEMA(symbol string, timeframe EnumTimeframes, period, shift Int, price EnumAppliedPrice) Int
	IDeMarker(symbol string, timeframe EnumTimeframes, period Int) Int
	IEnvelopes(symbol string, timeframe EnumTimeframes, period, shift Int, method EnumMaMethod,
		price EnumAppliedPrice, deviation Double) Int
	IForce(symbol string, timeframe EnumTimeframes, period Int, method EnumMaMethod,
		volume EnumAppliedVolume) Int
	IFractals(symbol string, timeframe EnumTimeframes) Int
	IFrAMA(symbol string, timeframe EnumTimeframes, period, shift Int, price EnumAppliedPrice) Int
	IGator(symbol string, timeframe EnumTimeframes,
		jawPeriod, jawShift, teethPeriod, teethShift, lipsPeriod, lipsShift Int, method EnumMaMethod,
		price EnumAppliedPrice) Int
	IIchimoku(symbol string, timeframe EnumTimeframes, tenkan, kijun, senkou Int) Int
	IMomentum(symbol string, timeframe EnumTimeframes, period Int, price EnumAppliedPrice) Int
	IMFI(symbol string, timeframe EnumTimeframes, period Int, volume EnumAppliedVolume) Int
	IMA(symbol string, timeframe EnumTimeframes, period, shift Int, method EnumMaMethod,
		price EnumAppliedPrice) Int
	IMACD(symbol string, timeframe EnumTimeframes, fast, slow, signal Int, price EnumAppliedPrice) Int
	IOBV(symbol string, timeframe EnumTimeframes, volume EnumAppliedVolume) Int
	IOsMA(symbol string, timeframe EnumTimeframes, fast, slow, signal Int, price EnumAppliedPrice) Int
	IRSI(symbol string, timeframe EnumTimeframes, period Int, price EnumAppliedPrice) Int
	IRVI(symbol string, timeframe EnumTimeframes, period Int) Int
	ISAR(symbol string, timeframe EnumTimeframes, step, maximum Double) Int
	IStdDev(symbol string, timeframe EnumTimeframes, period, shift Int, method EnumMaMethod,
		price EnumAppliedPrice) Int
	IStochastic(symbol string, timeframe EnumTimeframes, kperiod, dperiod, slowing Int,
		method EnumMaMethod, price EnumStoPrice) Int
	ITEMA(symbol string, timeframe EnumTimeframes, period, shift Int, price EnumAppliedPrice) Int
	ITriX(symbol string, timeframe EnumTimeframes, period Int, price EnumAppliedPrice) Int
	IVIDyA(symbol string, timeframe EnumTimeframes, momentum, smooth, shift Int,
		price EnumAppliedPrice) Int
	IVolumes(symbol string, timeframe EnumTimeframes, volume EnumAppliedVolume) Int
	IWPR(symbol string, timeframe EnumTimeframes, period Int) Int
	IndicatorCreate(symbol string, timeframe EnumTimeframes, indicator EnumIndicator, count Int,
		parameters []MqlParam) Int
	IndicatorRelease(handle Int) bool
	IndicatorParameters(handle Int, kind *EnumIndicator, params *[]MqlParam) Int
	ChartWindowFind() Int
	ChartWindowFindByName(chartId Long, shortname string) Int
	ChartIndicatorsTotal(chartId Long, window Int) Int
	ChartIndicatorName(chartId Long, window, index Int) string
	ChartIndicatorGet(chartId Long, window Int, shortname string) Int
	ChartIndicatorAdd(chartId Long, window, handle Int) bool
	ChartIndicatorDelete(chartId Long, window Int, shortname string) bool
}

type IndicatorsStub struct{}

var _ Indicators = IndicatorsStub{}

func (self IndicatorsStub) ICustom(symbol string, timeframe EnumTimeframes, pathname string,
	args ...any) Int {
	panic("types.Indicators.ICustom is not implemented")
}

func (self IndicatorsStub) BarsCalculated(handle Int) Int {
	panic("types.Indicators.BarsCalculated is not implemented")
}

func (self IndicatorsStub) CopyBuffer(handle, buffer, offset, count Int, array *[]Double) Int {
	panic("types.Indicators.CopyBuffer is not implemented")
}

func (self IndicatorsStub) CopyBufferFrom(handle, buffer Int, start Datetime, count Int,
	array *[]Double) Int {
	panic("types.Indicators.CopyBufferFrom is not implemented")
}

func (self IndicatorsStub) CopyBufferRange(handle, buffer Int, start, stop Datetime,
	array *[]Double) Int {
	panic("types.Indicators.CopyBufferRange is not implemented")
}

func (self IndicatorsStub) IAC(symbol string, timeframe EnumTimeframes) Int {
	panic("types.Indicators.IAC is not implemented")
}

func (self IndicatorsStub) IAD(symbol string, timeframe EnumTimeframes,
	volume EnumAppliedVolume) Int {
	panic("types.Indicators.IAD is not implemented")
}

func (self IndicatorsStub) IADX(symbol string, timeframe EnumTimeframes, period Int) Int {
	panic("types.Indicators.IADX is not implemented")
}

func (self IndicatorsStub) IADXWilder(symbol string, timeframe EnumTimeframes, period Int) Int {
	panic("types.Indicators.IADXWilder is not implemented")
}

func (self IndicatorsStub) IAlligator(symbol string, timeframe EnumTimeframes,
	jawPeriod, jawShift, teethPeriod, teethShift, lipsPeriod, lipsShift Int, method EnumMaMethod,
	price EnumAppliedPrice) Int {
	panic("types.Indicators.IAlligator is not implemented")
}

func (self IndicatorsStub) IAMA(symbol string, timeframe EnumTimeframes,
	period, fast, slow, shift Int, price EnumAppliedPrice) Int {
	panic("types.Indicators.IAMA is not implemented")
}

func (self IndicatorsStub) IAO(symbol string, timeframe EnumTimeframes) Int {
	panic("types.Indicators.IAO is not implemented")
}

func (self IndicatorsStub) IATR(symbol string, timeframe EnumTimeframes, period Int) Int {
	panic("types.Indicators.IATR is not implemented")
}

func (self IndicatorsStub) IBands(symbol string, timeframe EnumTimeframes, period, shift Int,
	deviation Double, price EnumAppliedPrice) Int {
	panic("types.Indicators.IBands is not implemented")
}

func (self IndicatorsStub) IBearsPower(symbol string, timeframe EnumTimeframes, period Int) Int {
	panic("types.Indicators.IBearsPower is not implemented")
}

func (self IndicatorsStub) IBullsPower(symbol string, timeframe EnumTimeframes, period Int) Int {
	panic("types.Indicators.IBullsPower is not implemented")
}

func (self IndicatorsStub) IBWMFI(symbol string, timeframe EnumTimeframes,
	volume EnumAppliedVolume) Int {
	panic("types.Indicators.IBWMFI is not implemented")
}

func (self IndicatorsStub) ICCI(symbol string, timeframe EnumTimeframes, period Int,
	price EnumAppliedPrice) Int {
	panic("types.Indicators.ICCI is not implemented")
}

func (self IndicatorsStub) IChaikin(symbol string, timeframe EnumTimeframes, fast, slow Int,
	method EnumMaMethod, volume EnumAppliedVolume) Int {
	panic("types.Indicators.IChaikin is not implemented")
}

func (self IndicatorsStub) IDEMA(symbol string, timeframe EnumTimeframes, period, shift Int,
	price EnumAppliedPrice) Int {
	panic("types.Indicators.IDEMA is not implemented")
}

func (self IndicatorsStub) IDeMarker(symbol string, timeframe EnumTimeframes, period Int) Int {
	panic("types.Indicators.IDeMarker is not implemented")
}

func (self IndicatorsStub) IEnvelopes(symbol string, timeframe EnumTimeframes, period, shift Int,
	method EnumMaMethod, price EnumAppliedPrice, deviation Double) Int {
	panic("types.Indicators.IEnvelopes is not implemented")
}

func (self IndicatorsStub) IForce(symbol string, timeframe EnumTimeframes, period Int,
	method EnumMaMethod, volume EnumAppliedVolume) Int {
	panic("types.Indicators.IForce is not implemented")
}

func (self IndicatorsStub) IFractals(symbol string, timeframe EnumTimeframes) Int {
	panic("types.Indicators.IFractals is not implemented")
}

func (self IndicatorsStub) IFrAMA(symbol string, timeframe EnumTimeframes, period, shift Int,
	price EnumAppliedPrice) Int {
	panic("types.Indicators.IFrAMA is not implemented")
}

func (self IndicatorsStub) IGator(symbol string, timeframe EnumTimeframes,
	jawPeriod, jawShift, teethPeriod, teethShift, lipsPeriod, lipsShift Int, method EnumMaMethod,
	price EnumAppliedPrice) Int {
	panic("types.Indicators.IGator is not implemented")
}

func (self IndicatorsStub) IIchimoku(symbol string, timeframe EnumTimeframes,
	tenkan, kijun, senkou Int) Int {
	panic("types.Indicators.IIchimoku is not implemented")
}

func (self IndicatorsStub) IMomentum(symbol string, timeframe EnumTimeframes, period Int,
	price EnumAppliedPrice) Int {
	panic("types.Indicators.IMomentum is not implemented")
}

func (self IndicatorsStub) IMFI(symbol string, timeframe EnumTimeframes, period Int,
	volume EnumAppliedVolume) Int {
	panic("types.Indicators.IMFI is not implemented")
}

func (self IndicatorsStub) IMA(symbol string, timeframe EnumTimeframes, period, shift Int,
	method EnumMaMethod, price EnumAppliedPrice) Int {
	panic("types.Indicators.IMA is not implemented")
}

func (self IndicatorsStub) IMACD(symbol string, timeframe EnumTimeframes, fast, slow, signal Int,
	price EnumAppliedPrice) Int {
	panic("types.Indicators.IMACD is not implemented")
}

func (self IndicatorsStub) IOBV(symbol string, timeframe EnumTimeframes,
	volume EnumAppliedVolume) Int {
	panic("types.Indicators.IOBV is not implemented")
}

func (self IndicatorsStub) IOsMA(symbol string, timeframe EnumTimeframes, fast, slow, signal Int,
	price EnumAppliedPrice) Int {
	panic("types.Indicators.IOsMA is not implemented")
}

func (self IndicatorsStub) IRSI(symbol string, timeframe EnumTimeframes, period Int,
	price EnumAppliedPrice) Int {
	panic("types.Indicators.IRSI is not implemented")
}

func (self IndicatorsStub) IRVI(symbol string, timeframe EnumTimeframes, period Int) Int {
	panic("types.Indicators.IRVI is not implemented")
}

func (self IndicatorsStub) ISAR(symbol string, timeframe EnumTimeframes, step, maximum Double) Int {
	panic("types.Indicators.ISAR is not implemented")
}

func (self IndicatorsStub) IStdDev(symbol string, timeframe EnumTimeframes, period, shift Int,
	method EnumMaMethod, price EnumAppliedPrice) Int {
	panic("types.Indicators.IStdDev is not implemented")
}

func (self IndicatorsStub) IStochastic(symbol string, timeframe EnumTimeframes,
	kperiod, dperiod, slowing Int, method EnumMaMethod, price EnumStoPrice) Int {
	panic("types.Indicators.IStochastic is not implemented")
}

func (self IndicatorsStub) ITEMA(symbol string, timeframe EnumTimeframes, period, shift Int,
	price EnumAppliedPrice) Int {
	panic("types.Indicators.ITEMA is not implemented")
}

func (self IndicatorsStub) ITriX(symbol string, timeframe EnumTimeframes, period Int,
	price EnumAppliedPrice) Int {
	panic("types.Indicators.ITriX is not implemented")
}

func (self IndicatorsStub) IVIDyA(symbol string, timeframe EnumTimeframes,
	momentum, smooth, shift Int, price EnumAppliedPrice) Int {
	panic("types.Indicators.IVIDyA is not implemented")
}

func (self IndicatorsStub) IVolumes(symbol string, timeframe EnumTimeframes,
	volume EnumAppliedVolume) Int {
	panic("types.Indicators.IVolumes is not implemented")
}

func (self IndicatorsStub) IWPR(symbol string, timeframe EnumTimeframes, period Int) Int {
	panic("types.Indicators.IWPR is not implemented")
}

func (self IndicatorsStub) IndicatorCreate(symbol string, timeframe EnumTimeframes,
	indicator EnumIndicator, count Int, parameters []MqlParam) Int {
	panic("types.Indicators.IndicatorCreate is not implemented")
}

func (self IndicatorsStub) IndicatorRelease(handle Int) bool {
	panic("types.Indicators.IndicatorRelease is not implemented")
}

func (self IndicatorsStub) IndicatorParameters(handle Int, kind *EnumIndicator,
	params *[]MqlParam) Int {
	panic("types.Indicators.IndicatorParameters is not implemented")
}

func (self IndicatorsStub) ChartWindowFind() Int {
	panic("types.Indicators.ChartWindowFind is not implemented")
}

func (self IndicatorsStub) ChartWindowFindByName(chartId Long, shortname string) Int {
	panic("types.Indicators.ChartWindowFindByName is not implemented")
}

func (self IndicatorsStub) ChartIndicatorsTotal(chartId Long, window Int) Int {
	panic("types.Indicators.ChartIndicatorsTotal is not implemented")
}

func (self IndicatorsStub) ChartIndicatorName(chartId Long, window, index Int) string {
	panic("types.Indicators.ChartIndicatorName is not implemented")
}

func (self IndicatorsStub) ChartIndicatorGet(chartId Long, window Int, shortname string) Int {
	panic("types.Indicators.ChartIndicatorGet is not implemented")
}

func (self IndicatorsStub) ChartIndicatorAdd(chartId Long, window, handle Int) bool {
	panic("types.Indicators.ChartIndicatorAdd is not implemented")
}

func (self IndicatorsStub) ChartIndicatorDelete(chartId Long, window Int, shortname string) bool {
	panic("types.Indicators.ChartIndicatorDelete is not implemented")
}
