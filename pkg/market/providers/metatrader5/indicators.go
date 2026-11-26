package metatrader5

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

const (
	PriceClose    EnumAppliedPrice = 1
	PriceOpen     EnumAppliedPrice = 2
	PriceHigh     EnumAppliedPrice = 3
	PriceLow      EnumAppliedPrice = 4
	PriceMedian   EnumAppliedPrice = 5
	PriceTypical  EnumAppliedPrice = 6
	PriceWeighted EnumAppliedPrice = 7
)

const (
	VolumeTick EnumAppliedVolume = 0
	VolumeReal EnumAppliedVolume = 1
)

const (
	ModeSma  EnumMaMethod = 0
	ModeEma  EnumMaMethod = 1
	ModeSmma EnumMaMethod = 2
	ModeLwma EnumMaMethod = 3
)

const (
	StoLowhigh    EnumStoPrice = 0
	StoCloseclose EnumStoPrice = 1
)

const (
	TypeBool EnumDatatype = iota
	TypeChar
	TypeUchar
	TypeShort
	TypeUshort
	TypeColor
	TypeInt
	TypeUint
	TypeDatetime
	TypeLong
	TypeUlong
	TypeFloat
	TypeDouble
	TypeString
)

const (
	IndAc EnumIndicator = iota
	IndAd
	IndAdx
	IndAdxw
	IndAlligator
	IndAma
	IndAo
	IndAtr
	IndBands
	IndBears
	IndBulls
	IndBwmfi
	IndCci
	IndChaikin
	IndCustom
	IndDema
	IndDemarker
	IndEnvelopes
	IndForce
	IndFractals
	IndFrama
	IndGator
	IndIchimoku
	IndMa
	IndMacd
	IndMfi
	IndMomentum
	IndObv
	IndOsma
	IndRsi
	IndRvi
	IndSar
	IndStddev
	IndStochastic
	IndTema
	IndTrix
	IndVidya
	IndVolumes
	IndWpr
)

const (
	MainLine        EnumIndicatorLines = 0
	SignalLine      EnumIndicatorLines = 1
	PlusdiLine      EnumIndicatorLines = 1
	MinusdiLine     EnumIndicatorLines = 2
	GatorjawLine    EnumIndicatorLines = 0
	GatorteethLine  EnumIndicatorLines = 1
	GatorlipsLine   EnumIndicatorLines = 2
	BaseLine        EnumIndicatorLines = 0
	UpperBand       EnumIndicatorLines = 1
	LowerBand       EnumIndicatorLines = 2
	UpperLine       EnumIndicatorLines = 0
	LowerLine       EnumIndicatorLines = 1
	UpperHistogram  EnumIndicatorLines = 0
	LowerHistogram  EnumIndicatorLines = 2
	TenkansenLine   EnumIndicatorLines = 0
	KijunsenLine    EnumIndicatorLines = 1
	SenkouspanaLine EnumIndicatorLines = 2
	SenkouspanbLine EnumIndicatorLines = 3
	ChikouspanLine  EnumIndicatorLines = 4
)

var _ Indicators = IndicatorsStub{}

func (self IndicatorsStub) ICustom(symbol string, timeframe EnumTimeframes, pathname string,
	args ...any) Int {
	panic("metatrader5.Indicators.ICustom is not implemented")
}

func (self IndicatorsStub) BarsCalculated(handle Int) Int {
	panic("metatrader5.Indicators.BarsCalculated is not implemented")
}

func (self IndicatorsStub) CopyBuffer(handle, buffer, offset, count Int, array *[]Double) Int {
	panic("metatrader5.Indicators.CopyBuffer is not implemented")
}

func (self IndicatorsStub) CopyBufferFrom(handle, buffer Int, start Datetime, count Int,
	array *[]Double) Int {
	panic("metatrader5.Indicators.CopyBufferFrom is not implemented")
}

func (self IndicatorsStub) CopyBufferRange(handle, buffer Int, start, stop Datetime,
	array *[]Double) Int {
	panic("metatrader5.Indicators.CopyBufferRange is not implemented")
}

func (self IndicatorsStub) IAC(symbol string, timeframe EnumTimeframes) Int {
	panic("metatrader5.Indicators.IAC is not implemented")
}

func (self IndicatorsStub) IAD(symbol string, timeframe EnumTimeframes,
	volume EnumAppliedVolume) Int {
	panic("metatrader5.Indicators.IAD is not implemented")
}

func (self IndicatorsStub) IADX(symbol string, timeframe EnumTimeframes, period Int) Int {
	panic("metatrader5.Indicators.IADX is not implemented")
}

func (self IndicatorsStub) IADXWilder(symbol string, timeframe EnumTimeframes, period Int) Int {
	panic("metatrader5.Indicators.IADXWilder is not implemented")
}

func (self IndicatorsStub) IAlligator(symbol string, timeframe EnumTimeframes,
	jawPeriod, jawShift, teethPeriod, teethShift, lipsPeriod, lipsShift Int, method EnumMaMethod,
	price EnumAppliedPrice) Int {
	panic("metatrader5.Indicators.IAlligator is not implemented")
}

func (self IndicatorsStub) IAMA(symbol string, timeframe EnumTimeframes,
	period, fast, slow, shift Int, price EnumAppliedPrice) Int {
	panic("metatrader5.Indicators.IAMA is not implemented")
}

func (self IndicatorsStub) IAO(symbol string, timeframe EnumTimeframes) Int {
	panic("metatrader5.Indicators.IAO is not implemented")
}

func (self IndicatorsStub) IATR(symbol string, timeframe EnumTimeframes, period Int) Int {
	panic("metatrader5.Indicators.IATR is not implemented")
}

func (self IndicatorsStub) IBands(symbol string, timeframe EnumTimeframes, period, shift Int,
	deviation Double, price EnumAppliedPrice) Int {
	panic("metatrader5.Indicators.IBands is not implemented")
}

func (self IndicatorsStub) IBearsPower(symbol string, timeframe EnumTimeframes, period Int) Int {
	panic("metatrader5.Indicators.IBearsPower is not implemented")
}

func (self IndicatorsStub) IBullsPower(symbol string, timeframe EnumTimeframes, period Int) Int {
	panic("metatrader5.Indicators.IBullsPower is not implemented")
}

func (self IndicatorsStub) IBWMFI(symbol string, timeframe EnumTimeframes,
	volume EnumAppliedVolume) Int {
	panic("metatrader5.Indicators.IBWMFI is not implemented")
}

func (self IndicatorsStub) ICCI(symbol string, timeframe EnumTimeframes, period Int,
	price EnumAppliedPrice) Int {
	panic("metatrader5.Indicators.ICCI is not implemented")
}

func (self IndicatorsStub) IChaikin(symbol string, timeframe EnumTimeframes, fast, slow Int,
	method EnumMaMethod, volume EnumAppliedVolume) Int {
	panic("metatrader5.Indicators.IChaikin is not implemented")
}

func (self IndicatorsStub) IDEMA(symbol string, timeframe EnumTimeframes, period, shift Int,
	price EnumAppliedPrice) Int {
	panic("metatrader5.Indicators.IDEMA is not implemented")
}

func (self IndicatorsStub) IDeMarker(symbol string, timeframe EnumTimeframes, period Int) Int {
	panic("metatrader5.Indicators.IDeMarker is not implemented")
}

func (self IndicatorsStub) IEnvelopes(symbol string, timeframe EnumTimeframes, period, shift Int,
	method EnumMaMethod, price EnumAppliedPrice, deviation Double) Int {
	panic("metatrader5.Indicators.IEnvelopes is not implemented")
}

func (self IndicatorsStub) IForce(symbol string, timeframe EnumTimeframes, period Int,
	method EnumMaMethod, volume EnumAppliedVolume) Int {
	panic("metatrader5.Indicators.IForce is not implemented")
}

func (self IndicatorsStub) IFractals(symbol string, timeframe EnumTimeframes) Int {
	panic("metatrader5.Indicators.IFractals is not implemented")
}

func (self IndicatorsStub) IFrAMA(symbol string, timeframe EnumTimeframes, period, shift Int,
	price EnumAppliedPrice) Int {
	panic("metatrader5.Indicators.IFrAMA is not implemented")
}

func (self IndicatorsStub) IGator(symbol string, timeframe EnumTimeframes,
	jawPeriod, jawShift, teethPeriod, teethShift, lipsPeriod, lipsShift Int, method EnumMaMethod,
	price EnumAppliedPrice) Int {
	panic("metatrader5.Indicators.IGator is not implemented")
}

func (self IndicatorsStub) IIchimoku(symbol string, timeframe EnumTimeframes,
	tenkan, kijun, senkou Int) Int {
	panic("metatrader5.Indicators.IIchimoku is not implemented")
}

func (self IndicatorsStub) IMomentum(symbol string, timeframe EnumTimeframes, period Int,
	price EnumAppliedPrice) Int {
	panic("metatrader5.Indicators.IMomentum is not implemented")
}

func (self IndicatorsStub) IMFI(symbol string, timeframe EnumTimeframes, period Int,
	volume EnumAppliedVolume) Int {
	panic("metatrader5.Indicators.IMFI is not implemented")
}

func (self IndicatorsStub) IMA(symbol string, timeframe EnumTimeframes, period, shift Int,
	method EnumMaMethod, price EnumAppliedPrice) Int {
	panic("metatrader5.Indicators.IMA is not implemented")
}

func (self IndicatorsStub) IMACD(symbol string, timeframe EnumTimeframes, fast, slow, signal Int,
	price EnumAppliedPrice) Int {
	panic("metatrader5.Indicators.IMACD is not implemented")
}

func (self IndicatorsStub) IOBV(symbol string, timeframe EnumTimeframes,
	volume EnumAppliedVolume) Int {
	panic("metatrader5.Indicators.IOBV is not implemented")
}

func (self IndicatorsStub) IOsMA(symbol string, timeframe EnumTimeframes, fast, slow, signal Int,
	price EnumAppliedPrice) Int {
	panic("metatrader5.Indicators.IOsMA is not implemented")
}

func (self IndicatorsStub) IRSI(symbol string, timeframe EnumTimeframes, period Int,
	price EnumAppliedPrice) Int {
	panic("metatrader5.Indicators.IRSI is not implemented")
}

func (self IndicatorsStub) IRVI(symbol string, timeframe EnumTimeframes, period Int) Int {
	panic("metatrader5.Indicators.IRVI is not implemented")
}

func (self IndicatorsStub) ISAR(symbol string, timeframe EnumTimeframes, step, maximum Double) Int {
	panic("metatrader5.Indicators.ISAR is not implemented")
}

func (self IndicatorsStub) IStdDev(symbol string, timeframe EnumTimeframes, period, shift Int,
	method EnumMaMethod, price EnumAppliedPrice) Int {
	panic("metatrader5.Indicators.IStdDev is not implemented")
}

func (self IndicatorsStub) IStochastic(symbol string, timeframe EnumTimeframes,
	kperiod, dperiod, slowing Int, method EnumMaMethod, price EnumStoPrice) Int {
	panic("metatrader5.Indicators.IStochastic is not implemented")
}

func (self IndicatorsStub) ITEMA(symbol string, timeframe EnumTimeframes, period, shift Int,
	price EnumAppliedPrice) Int {
	panic("metatrader5.Indicators.ITEMA is not implemented")
}

func (self IndicatorsStub) ITriX(symbol string, timeframe EnumTimeframes, period Int,
	price EnumAppliedPrice) Int {
	panic("metatrader5.Indicators.ITriX is not implemented")
}

func (self IndicatorsStub) IVIDyA(symbol string, timeframe EnumTimeframes,
	momentum, smooth, shift Int, price EnumAppliedPrice) Int {
	panic("metatrader5.Indicators.IVIDyA is not implemented")
}

func (self IndicatorsStub) IVolumes(symbol string, timeframe EnumTimeframes,
	volume EnumAppliedVolume) Int {
	panic("metatrader5.Indicators.IVolumes is not implemented")
}

func (self IndicatorsStub) IWPR(symbol string, timeframe EnumTimeframes, period Int) Int {
	panic("metatrader5.Indicators.IWPR is not implemented")
}

func (self IndicatorsStub) IndicatorCreate(symbol string, timeframe EnumTimeframes,
	indicator EnumIndicator, count Int, parameters []MqlParam) Int {
	panic("metatrader5.Indicators.IndicatorCreate is not implemented")
}

func (self IndicatorsStub) IndicatorRelease(handle Int) bool {
	panic("metatrader5.Indicators.IndicatorRelease is not implemented")
}

func (self IndicatorsStub) IndicatorParameters(handle Int, kind *EnumIndicator,
	params *[]MqlParam) Int {
	panic("metatrader5.Indicators.IndicatorParameters is not implemented")
}

func (self IndicatorsStub) ChartWindowFind() Int {
	panic("metatrader5.Indicators.ChartWindowFind is not implemented")
}

func (self IndicatorsStub) ChartWindowFindByName(chartId Long, shortname string) Int {
	panic("metatrader5.Indicators.ChartWindowFindByName is not implemented")
}

func (self IndicatorsStub) ChartIndicatorsTotal(chartId Long, window Int) Int {
	panic("metatrader5.Indicators.ChartIndicatorsTotal is not implemented")
}

func (self IndicatorsStub) ChartIndicatorName(chartId Long, window, index Int) string {
	panic("metatrader5.Indicators.ChartIndicatorName is not implemented")
}

func (self IndicatorsStub) ChartIndicatorGet(chartId Long, window Int, shortname string) Int {
	panic("metatrader5.Indicators.ChartIndicatorGet is not implemented")
}

func (self IndicatorsStub) ChartIndicatorAdd(chartId Long, window, handle Int) bool {
	panic("metatrader5.Indicators.ChartIndicatorAdd is not implemented")
}

func (self IndicatorsStub) ChartIndicatorDelete(chartId Long, window Int, shortname string) bool {
	panic("metatrader5.Indicators.ChartIndicatorDelete is not implemented")
}
