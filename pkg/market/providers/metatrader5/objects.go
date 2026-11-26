package metatrader5

type EnumObject Int
type EnumObjectPropertyInteger Int
type EnumObjectPropertyDouble Int
type EnumObjectPropertyString Int
type EnumBaseCorner Int
type EnumAnchorPoint Int
type EnumArrowAnchor Int
type EnumBorderType Int
type EnumGannDirection Int
type EnumElliotWaveDegree Int
type EnumObjPeriods Int
type EnumFontFlags Int
type EnumFontWeights Int
type EnumTextAnchor Int

type Objects interface {
	ObjectCreate(chartId Long, name string, kind EnumObject, window Int, time1 Datetime, price1 Double,
		time2 Datetime, price2 Double, args ...any) bool
	ObjectsDeleteAll(chartId Long, window, kind Int) Int
	ObjectsDeleteAllPrefix(chartId Long, prefix string, window, kind Int) Int
	ObjectDelete(chartId Long, name string) bool
	ObjectsTotal(chartId Long, window, kind Int) Int
	ObjectName(chartId Long, index, window, kind Int) string
	ObjectFind(chartId Long, name string) Int
	ObjectSetInteger(chartId Long, name string, property EnumObjectPropertyInteger, value Long) bool
	ObjectSetIntegerModifier(chartId Long, name string, property EnumObjectPropertyInteger,
		modifier Int, value Long) bool
	ObjectGetInteger(chartId Long, name string, property EnumObjectPropertyInteger, modifier Int) Long
	ObjectGetIntegerValue(chartId Long, name string, property EnumObjectPropertyInteger, modifier Int,
		value *Long) bool
	ObjectSetDouble(chartId Long, name string, property EnumObjectPropertyDouble, value Double) bool
	ObjectSetDoubleModifier(chartId Long, name string, property EnumObjectPropertyDouble, modifier Int,
		value Double) bool
	ObjectGetDouble(chartId Long, name string, property EnumObjectPropertyDouble, modifier Int) Double
	ObjectGetDoubleValue(chartId Long, name string, property EnumObjectPropertyDouble, modifier Int,
		value *Double) bool
	ObjectSetString(chartId Long, name string, property EnumObjectPropertyString, value string) bool
	ObjectSetStringModifier(chartId Long, name string, property EnumObjectPropertyString, modifier Int,
		value string) bool
	ObjectGetString(chartId Long, name string, property EnumObjectPropertyString, modifier Int) string
	ObjectGetStringValue(chartId Long, name string, property EnumObjectPropertyString, modifier Int,
		value *string) bool
	ObjectMove(chartId Long, name string, index Int, time Datetime, price Double) bool
	ObjectGetValueByTime(chartId Long, name string, time Datetime, line Int) Double
	ObjectGetTimeByValue(chartId Long, name string, value Double, line Int) Datetime
}

type ObjectsStub struct{}

const (
	ObjVline EnumObject = iota
	ObjHline
	ObjTrend
	ObjArrowedLine
	ObjCycles
	ObjChannel
	ObjStddevchannel
	ObjRegression
	ObjPitchfork
	ObjFibo
	ObjFibotimes
	ObjFibofan
	ObjFiboarc
	ObjFibochannel
	ObjExpansion
	ObjGannline
	ObjGannfan
	ObjGanngrid
	ObjElliotwave5
	ObjElliotwave3
	ObjRectangle
	ObjTriangle
	ObjEllipse
	ObjArrowThumbUp
	ObjArrowThumbDown
	ObjArrowUp
	ObjArrowDown
	ObjArrowStop
	ObjArrowCheck
	ObjArrowLeftPrice
	ObjArrowRightPrice
	ObjArrowBuy
	ObjArrowSell
	ObjArrow
	ObjText
	ObjBitmap
	ObjEvent
	ObjLabel
	ObjRectangleLabel
	ObjBitmapLabel
	ObjButton
	ObjEdit
	ObjChart
	ObjTrendbyangle
)

const (
	ObjpropColor EnumObjectPropertyInteger = iota
	ObjpropStyle
	ObjpropWidth
	ObjpropBack
	ObjpropZorder
	ObjpropFill
	ObjpropHidden
	ObjpropSelected
	ObjpropReadonly
	ObjpropType
	ObjpropTime
	ObjpropSelectable
	ObjpropCreatetime
	ObjpropLevels
	ObjpropLevelcolor
	ObjpropLevelstyle
	ObjpropLevelwidth
	ObjpropAlign
	ObjpropFontsize
	ObjpropRayLeft
	ObjpropRayRight
	ObjpropRay
	ObjpropEllipse
	ObjpropArrowcode
	ObjpropTimeframes
	ObjpropAnchor
	ObjpropXdistance
	ObjpropYdistance
	ObjpropDirection
	ObjpropDegree
	ObjpropDrawlines
	ObjpropState
	ObjpropChartId
	ObjpropXsize
	ObjpropYsize
	ObjpropXoffset
	ObjpropYoffset
	ObjpropPeriod
	ObjpropDateScale
	ObjpropPriceScale
	ObjpropChartScale
	ObjpropBgcolor
	ObjpropCorner
	ObjpropBorderType
	ObjpropBorderColor
)

const (
	ObjpropPrice EnumObjectPropertyDouble = iota
	ObjpropLevelvalue
	ObjpropScale
	ObjpropAngle
	ObjpropDeviation
)

const (
	ObjpropName EnumObjectPropertyString = iota
	ObjpropText
	ObjpropTooltip
	ObjpropLeveltext
	ObjpropFont
	ObjpropBmpfile
	ObjpropSymbol
)

const (
	CornerLeftUpper EnumBaseCorner = iota
	CornerLeftLower
	CornerRightLower
	CornerRightUpper
)

const (
	AnchorLeftUpper EnumAnchorPoint = iota
	AnchorLeft
	AnchorLeftLower
	AnchorLower
	AnchorRightLower
	AnchorRight
	AnchorRightUpper
	AnchorUpper
	AnchorCenter
)

const (
	AnchorTop EnumArrowAnchor = iota
	AnchorBottom
)

const (
	BorderFlat EnumBorderType = iota
	BorderRaised
	BorderSunken
)

const (
	GannUpTrend EnumGannDirection = iota
	GannDownTrend
)

const (
	ElliottGrandSupercycle EnumElliotWaveDegree = iota
	ElliottSupercycle
	ElliottCycle
	ElliottPrimary
	ElliottIntermediate
	ElliottMinor
	ElliottMinute
	ElliottMinuette
	ElliottSubminuette
)

const (
	ObjNoPeriods  EnumObjPeriods = 0
	ObjPeriodM1   EnumObjPeriods = 0x00000001
	ObjPeriodM2   EnumObjPeriods = 0x00000002
	ObjPeriodM3   EnumObjPeriods = 0x00000004
	ObjPeriodM4   EnumObjPeriods = 0x00000008
	ObjPeriodM5   EnumObjPeriods = 0x00000010
	ObjPeriodM6   EnumObjPeriods = 0x00000020
	ObjPeriodM10  EnumObjPeriods = 0x00000040
	ObjPeriodM12  EnumObjPeriods = 0x00000080
	ObjPeriodM15  EnumObjPeriods = 0x00000100
	ObjPeriodM20  EnumObjPeriods = 0x00000200
	ObjPeriodM30  EnumObjPeriods = 0x00000400
	ObjPeriodH1   EnumObjPeriods = 0x00000800
	ObjPeriodH2   EnumObjPeriods = 0x00001000
	ObjPeriodH3   EnumObjPeriods = 0x00002000
	ObjPeriodH4   EnumObjPeriods = 0x00004000
	ObjPeriodH6   EnumObjPeriods = 0x00008000
	ObjPeriodH8   EnumObjPeriods = 0x00010000
	ObjPeriodH12  EnumObjPeriods = 0x00020000
	ObjPeriodD1   EnumObjPeriods = 0x00040000
	ObjPeriodW1   EnumObjPeriods = 0x00080000
	ObjPeriodMn1  EnumObjPeriods = 0x00100000
	ObjAllPeriods EnumObjPeriods = 0x001fffff
)

const (
	FontItalic EnumFontFlags = iota
	FontUnderline
	FontStrikeout
)

const (
	FwDontcare   EnumFontWeights = 0
	FwThin       EnumFontWeights = 100
	FwExtralight EnumFontWeights = 200
	FwUltralight EnumFontWeights = 200
	FwLight      EnumFontWeights = 300
	FwNormal     EnumFontWeights = 400
	FwRegular    EnumFontWeights = 400
	FwMedium     EnumFontWeights = 500
	FwSemibold   EnumFontWeights = 600
	FwDemibold   EnumFontWeights = 600
	FwBold       EnumFontWeights = 700
	FwExtrabold  EnumFontWeights = 800
	FwUltrabold  EnumFontWeights = 800
	FwHeavy      EnumFontWeights = 900
	FwBlack      EnumFontWeights = 900
)

const (
	TaLeft EnumTextAnchor = iota
	TaCenter
	TaRight
	TaTop
	TaVcenter
	TaBottom
)

var _ Objects = ObjectsStub{}

func (self ObjectsStub) ObjectCreate(chartId Long, name string, kind EnumObject, window Int,
	time1 Datetime, price1 Double, time2 Datetime, price2 Double, args ...any) bool {
	panic("metatrader5.Objects.ObjectCreate is not implemented")
}

func (self ObjectsStub) ObjectsDeleteAll(chartId Long, window, kind Int) Int {
	panic("metatrader5.Objects.ObjectsDeleteAll is not implemented")
}

func (self ObjectsStub) ObjectsDeleteAllPrefix(chartId Long, prefix string, window, kind Int) Int {
	panic("metatrader5.Objects.ObjectsDeleteAllPrefix is not implemented")
}

func (self ObjectsStub) ObjectDelete(chartId Long, name string) bool {
	panic("metatrader5.Objects.ObjectDelete is not implemented")
}

func (self ObjectsStub) ObjectsTotal(chartId Long, window, kind Int) Int {
	panic("metatrader5.Objects.ObjectsTotal is not implemented")
}

func (self ObjectsStub) ObjectName(chartId Long, index, window, kind Int) string {
	panic("metatrader5.Objects.ObjectName is not implemented")
}

func (self ObjectsStub) ObjectFind(chartId Long, name string) Int {
	panic("metatrader5.Objects.ObjectFind is not implemented")
}

func (self ObjectsStub) ObjectSetInteger(chartId Long, name string,
	property EnumObjectPropertyInteger, value Long) bool {
	panic("metatrader5.Objects.ObjectSetInteger is not implemented")
}

func (self ObjectsStub) ObjectSetIntegerModifier(chartId Long, name string,
	property EnumObjectPropertyInteger, modifier Int, value Long) bool {
	panic("metatrader5.Objects.ObjectSetIntegerModifier is not implemented")
}

func (self ObjectsStub) ObjectGetInteger(chartId Long, name string,
	property EnumObjectPropertyInteger, modifier Int) Long {
	panic("metatrader5.Objects.ObjectGetInteger is not implemented")
}

func (self ObjectsStub) ObjectGetIntegerValue(chartId Long, name string,
	property EnumObjectPropertyInteger, modifier Int, value *Long) bool {
	panic("metatrader5.Objects.ObjectGetIntegerValue is not implemented")
}

func (self ObjectsStub) ObjectSetDouble(chartId Long, name string,
	property EnumObjectPropertyDouble, value Double) bool {
	panic("metatrader5.Objects.ObjectSetDouble is not implemented")
}

func (self ObjectsStub) ObjectSetDoubleModifier(chartId Long, name string,
	property EnumObjectPropertyDouble, modifier Int, value Double) bool {
	panic("metatrader5.Objects.ObjectSetDoubleModifier is not implemented")
}

func (self ObjectsStub) ObjectGetDouble(chartId Long, name string,
	property EnumObjectPropertyDouble, modifier Int) Double {
	panic("metatrader5.Objects.ObjectGetDouble is not implemented")
}

func (self ObjectsStub) ObjectGetDoubleValue(chartId Long, name string,
	property EnumObjectPropertyDouble, modifier Int, value *Double) bool {
	panic("metatrader5.Objects.ObjectGetDoubleValue is not implemented")
}

func (self ObjectsStub) ObjectSetString(chartId Long, name string,
	property EnumObjectPropertyString, value string) bool {
	panic("metatrader5.Objects.ObjectSetString is not implemented")
}

func (self ObjectsStub) ObjectSetStringModifier(chartId Long, name string,
	property EnumObjectPropertyString, modifier Int, value string) bool {
	panic("metatrader5.Objects.ObjectSetStringModifier is not implemented")
}

func (self ObjectsStub) ObjectGetString(chartId Long, name string,
	property EnumObjectPropertyString, modifier Int) string {
	panic("metatrader5.Objects.ObjectGetString is not implemented")
}

func (self ObjectsStub) ObjectGetStringValue(chartId Long, name string,
	property EnumObjectPropertyString, modifier Int, value *string) bool {
	panic("metatrader5.Objects.ObjectGetStringValue is not implemented")
}

func (self ObjectsStub) ObjectMove(chartId Long, name string, index Int, time Datetime,
	price Double) bool {
	panic("metatrader5.Objects.ObjectMove is not implemented")
}

func (self ObjectsStub) ObjectGetValueByTime(chartId Long, name string, time Datetime,
	line Int) Double {
	panic("metatrader5.Objects.ObjectGetValueByTime is not implemented")
}

func (self ObjectsStub) ObjectGetTimeByValue(chartId Long, name string, value Double,
	line Int) Datetime {
	panic("metatrader5.Objects.ObjectGetTimeByValue is not implemented")
}
