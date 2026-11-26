package metatrader5

type EnumIndexbufferType Int
type EnumPlotPropertyInteger Int
type EnumPlotPropertyDouble Int
type EnumPlotPropertyString Int
type EnumDrawType Int
type EnumLineStyle Int
type EnumCustomindPropertyInteger Int
type EnumCustomindPropertyDouble Int
type EnumCustomindPropertyString Int

type CustomIndicators interface {
	SetIndexBuffer(index Int, buffer *[]Double, mode EnumIndexbufferType) bool
	PlotIndexSetInteger(index Int, property EnumPlotPropertyInteger, value Int) bool
	PlotIndexSetIntegerModifier(index Int, property EnumPlotPropertyInteger, modifier, value Int) bool
	PlotIndexGetInteger(index Int, property EnumPlotPropertyInteger) Int
	PlotIndexGetIntegerModifier(index Int, property EnumPlotPropertyInteger, modifier Int) Int
	PlotIndexSetString(index Int, property EnumPlotPropertyString, value string) bool
	PlotIndexSetDouble(index Int, property EnumPlotPropertyDouble, value Double) bool
	IndicatorSetDouble(property EnumCustomindPropertyDouble, value Double) bool
	IndicatorSetDoubleModifier(property EnumCustomindPropertyDouble, modifier Int, value Double) bool
	IndicatorSetInteger(property EnumCustomindPropertyInteger, value Int) bool
	IndicatorSetIntegerModifier(property EnumCustomindPropertyInteger, modifier, value Int) bool
	IndicatorSetString(property EnumCustomindPropertyString, value string) bool
	IndicatorSetStringModifier(property EnumCustomindPropertyString, modifier Int, value string) bool
}

type CustomIndicatorsStub struct{}

const (
	IndicatorData EnumIndexbufferType = iota
	IndicatorColorIndex
	IndicatorCalculations
)

const (
	PlotArrow EnumPlotPropertyInteger = iota
	PlotArrowShift
	PlotDrawBegin
	PlotDrawType
	PlotShowData
	PlotShift
	PlotLineStyle
	PlotLineWidth
	PlotColorIndexes
	PlotLineColor
)

const (
	PlotEmptyValue EnumPlotPropertyDouble = iota
)

const (
	PlotLabel EnumPlotPropertyString = iota
)

const (
	DrawNone EnumDrawType = iota
	DrawLine
	DrawSection
	DrawArrow
	DrawHistogram
	DrawHistogram2
	DrawZigzag
	DrawFilling
	DrawBars
	DrawCandles
	DrawColorLine
	DrawColorSection
	DrawColorArrow
	DrawColorHistogram
	DrawColorHistogram2
	DrawColorZigzag
	DrawColorBars
	DrawColorCandles
)

const (
	StyleSolid EnumLineStyle = iota
	StyleDash
	StyleDot
	StyleDashdot
	StyleDashdotdot
)

const (
	IndicatorDigits EnumCustomindPropertyInteger = iota
	IndicatorHeight
	IndicatorLevels
	IndicatorLevelcolor
	IndicatorLevelstyle
	IndicatorLevelwidth
)

const (
	IndicatorMinimum EnumCustomindPropertyDouble = iota
	IndicatorMaximum
	IndicatorLevelvalue
)

const (
	IndicatorShortname EnumCustomindPropertyString = iota
	IndicatorLeveltext
)

var _ CustomIndicators = CustomIndicatorsStub{}

func (self CustomIndicatorsStub) SetIndexBuffer(index Int, buffer *[]Double,
	mode EnumIndexbufferType) bool {
	panic("metatrader5.CustomIndicators.SetIndexBuffer is not implemented")
}

func (self CustomIndicatorsStub) PlotIndexSetInteger(index Int, property EnumPlotPropertyInteger,
	value Int) bool {
	panic("metatrader5.CustomIndicators.PlotIndexSetInteger is not implemented")
}

func (self CustomIndicatorsStub) PlotIndexSetIntegerModifier(index Int,
	property EnumPlotPropertyInteger, modifier, value Int) bool {
	panic("metatrader5.CustomIndicators.PlotIndexSetIntegerModifier is not implemented")
}

func (self CustomIndicatorsStub) PlotIndexGetInteger(index Int,
	property EnumPlotPropertyInteger) Int {
	panic("metatrader5.CustomIndicators.PlotIndexGetInteger is not implemented")
}

func (self CustomIndicatorsStub) PlotIndexGetIntegerModifier(index Int,
	property EnumPlotPropertyInteger, modifier Int) Int {
	panic("metatrader5.CustomIndicators.PlotIndexGetIntegerModifier is not implemented")
}

func (self CustomIndicatorsStub) PlotIndexSetString(index Int, property EnumPlotPropertyString,
	value string) bool {
	panic("metatrader5.CustomIndicators.PlotIndexSetString is not implemented")
}

func (self CustomIndicatorsStub) PlotIndexSetDouble(index Int, property EnumPlotPropertyDouble,
	value Double) bool {
	panic("metatrader5.CustomIndicators.PlotIndexSetDouble is not implemented")
}

func (self CustomIndicatorsStub) IndicatorSetDouble(property EnumCustomindPropertyDouble,
	value Double) bool {
	panic("metatrader5.CustomIndicators.IndicatorSetDouble is not implemented")
}

func (self CustomIndicatorsStub) IndicatorSetDoubleModifier(property EnumCustomindPropertyDouble,
	modifier Int, value Double) bool {
	panic("metatrader5.CustomIndicators.IndicatorSetDoubleModifier is not implemented")
}

func (self CustomIndicatorsStub) IndicatorSetInteger(property EnumCustomindPropertyInteger,
	value Int) bool {
	panic("metatrader5.CustomIndicators.IndicatorSetInteger is not implemented")
}

func (self CustomIndicatorsStub) IndicatorSetIntegerModifier(property EnumCustomindPropertyInteger,
	modifier, value Int) bool {
	panic("metatrader5.CustomIndicators.IndicatorSetIntegerModifier is not implemented")
}

func (self CustomIndicatorsStub) IndicatorSetString(property EnumCustomindPropertyString,
	value string) bool {
	panic("metatrader5.CustomIndicators.IndicatorSetString is not implemented")
}

func (self CustomIndicatorsStub) IndicatorSetStringModifier(property EnumCustomindPropertyString,
	modifier Int, value string) bool {
	panic("metatrader5.CustomIndicators.IndicatorSetStringModifier is not implemented")
}
