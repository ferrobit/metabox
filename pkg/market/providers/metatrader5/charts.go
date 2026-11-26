package metatrader5

type EnumChartPropertyInteger Int
type EnumChartPropertyDouble Int
type EnumChartPropertyString Int
type EnumChartMode Int
type EnumChartVolumeMode Int
type EnumChartPosition Int
type EnumAlignMode Int

type Charts interface {
	Symbol() string
	Period() EnumTimeframes
	Point() Double
	Digits() Int
	ChartID() Long
	ChartFirst() Long
	ChartNext(chartId Long) Long
	ChartSymbol(chartId Long) string
	ChartPeriod(chartId Long) EnumTimeframes
	ChartSetInteger(chartId Long, property EnumChartPropertyInteger, value Long) bool
	ChartSetIntegerWindow(chartId Long, property EnumChartPropertyInteger, window Int, value Long) bool
	ChartGetInteger(chartId Long, property EnumChartPropertyInteger, window Int) Long
	ChartGetIntegerValue(chartId Long, property EnumChartPropertyInteger, window Int, value *Long) bool
	ChartSetDouble(chartId Long, property EnumChartPropertyDouble, value Double) bool
	ChartGetDouble(chartId Long, property EnumChartPropertyDouble, window Int) Double
	ChartGetDoubleValue(chartId Long, property EnumChartPropertyDouble, window Int, value *Double) bool
	ChartSetString(chartId Long, property EnumChartPropertyString, value string) bool
	ChartGetString(chartId Long, property EnumChartPropertyString) string
	ChartGetStringValue(chartId Long, property EnumChartPropertyString, value *string) bool
	ChartWindowOnDropped() Int
	ChartPriceOnDropped() Double
	ChartTimeOnDropped() Datetime
	ChartXOnDropped() Int
	ChartYOnDropped() Int
	ChartTimePriceToXY(chartId Long, window Int, time Datetime, price Double, x, y *Int) bool
	ChartXYToTimePrice(chartId Long, x, y Int, window *Int, time *Datetime, price *Double) bool
	ChartNavigate(chartId Long, position EnumChartPosition, shift Int) bool
	ChartRedraw(chartId Long)
	ChartSetSymbolPeriod(chartId Long, symbol string, timeframe EnumTimeframes) bool
	ChartOpen(symbol string, timeframe EnumTimeframes) Long
	ChartClose(chartId Long) bool
	ChartSaveTemplate(chartId Long, filename string) bool
	ChartApplyTemplate(chartId Long, filename string) bool
	ChartScreenShot(chartId Long, filename string, width, height Int, alignment EnumAlignMode) bool
}

type ChartsStub struct{}

const (
	ChartShow EnumChartPropertyInteger = iota
	ChartIsObject
	ChartBringToTop
	ChartContextMenu
	ChartCrosshairTool
	ChartMouseScroll
	ChartEventMouseWheel
	ChartEventMouseMove
	ChartEventObjectCreate
	ChartEventObjectDelete
	ChartMode
	ChartForeground
	ChartShift
	ChartAutoscroll
	ChartKeyboardControl
	ChartQuickNavigation
	ChartScale
	ChartScalefix
	ChartScalefix11
	ChartScalePtPerBar
	ChartShowTicker
	ChartShowOhlc
	ChartShowBidLine
	ChartShowAskLine
	ChartShowLastLine
	ChartShowPeriodSep
	ChartShowGrid
	ChartShowVolumes
	ChartShowObjectDescr
	ChartShowTradeHistory
	ChartVisibleBars
	ChartWindowsTotal
	ChartWindowIsVisible
	ChartWindowHandle
	ChartWindowYdistance
	ChartFirstVisibleBar
	ChartWidthInBars
	ChartWidthInPixels
	ChartHeightInPixels
	ChartColorBackground
	ChartColorForeground
	ChartColorGrid
	ChartColorVolume
	ChartColorChartUp
	ChartColorChartDown
	ChartColorChartLine
	ChartColorCandleBull
	ChartColorCandleBear
	ChartColorBid
	ChartColorAsk
	ChartColorLast
	ChartColorStopLevel
	ChartShowTradeLevels
	ChartDragTradeLevels
	ChartShowDateScale
	ChartShowPriceScale
	ChartShowOneClick
	ChartIsMaximized
	ChartIsMinimized
	ChartIsDocked
	ChartFloatLeft
	ChartFloatTop
	ChartFloatRight
	ChartFloatBottom
)

const (
	ChartShiftSize EnumChartPropertyDouble = iota
	ChartFixedPosition
	ChartFixedMax
	ChartFixedMin
	ChartPointsPerBar
	ChartPriceMin
	ChartPriceMax
)

const (
	ChartComment EnumChartPropertyString = iota
	ChartExpertName
	ChartScriptName
)

const (
	ChartBars    EnumChartMode = 0
	ChartCandles EnumChartMode = 1
	ChartLine    EnumChartMode = 2
)

const (
	ChartVolumeHide EnumChartVolumeMode = 0
	ChartVolumeTick EnumChartVolumeMode = 1
	ChartVolumeReal EnumChartVolumeMode = 2
)

const (
	ChartBegin EnumChartPosition = iota
	ChartCurrentPos
	ChartEnd
)

const (
	AlignLeft EnumAlignMode = iota
	AlignCenter
	AlignRight
)

var _ Charts = ChartsStub{}

func (self ChartsStub) Symbol() string {
	panic("metatrader5.Charts.Symbol is not implemented")
}

func (self ChartsStub) Period() EnumTimeframes {
	panic("metatrader5.Charts.Period is not implemented")
}

func (self ChartsStub) Point() Double {
	panic("metatrader5.Charts.Point is not implemented")
}

func (self ChartsStub) Digits() Int {
	panic("metatrader5.Charts.Digits is not implemented")
}

func (self ChartsStub) ChartID() Long {
	panic("metatrader5.Charts.ChartID is not implemented")
}

func (self ChartsStub) ChartFirst() Long {
	panic("metatrader5.Charts.ChartFirst is not implemented")
}

func (self ChartsStub) ChartNext(chartId Long) Long {
	panic("metatrader5.Charts.ChartNext is not implemented")
}

func (self ChartsStub) ChartSymbol(chartId Long) string {
	panic("metatrader5.Charts.ChartSymbol is not implemented")
}

func (self ChartsStub) ChartPeriod(chartId Long) EnumTimeframes {
	panic("metatrader5.Charts.ChartPeriod is not implemented")
}

func (self ChartsStub) ChartSetInteger(chartId Long, property EnumChartPropertyInteger,
	value Long) bool {
	panic("metatrader5.Charts.ChartSetInteger is not implemented")
}

func (self ChartsStub) ChartSetIntegerWindow(chartId Long, property EnumChartPropertyInteger,
	window Int, value Long) bool {
	panic("metatrader5.Charts.ChartSetIntegerWindow is not implemented")
}

func (self ChartsStub) ChartGetInteger(chartId Long, property EnumChartPropertyInteger,
	window Int) Long {
	panic("metatrader5.Charts.ChartGetInteger is not implemented")
}

func (self ChartsStub) ChartGetIntegerValue(chartId Long, property EnumChartPropertyInteger,
	window Int, value *Long) bool {
	panic("metatrader5.Charts.ChartGetIntegerValue is not implemented")
}

func (self ChartsStub) ChartSetDouble(chartId Long, property EnumChartPropertyDouble,
	value Double) bool {
	panic("metatrader5.Charts.ChartSetDouble is not implemented")
}

func (self ChartsStub) ChartGetDouble(chartId Long, property EnumChartPropertyDouble,
	window Int) Double {
	panic("metatrader5.Charts.ChartGetDouble is not implemented")
}

func (self ChartsStub) ChartGetDoubleValue(chartId Long, property EnumChartPropertyDouble,
	window Int, value *Double) bool {
	panic("metatrader5.Charts.ChartGetDoubleValue is not implemented")
}

func (self ChartsStub) ChartSetString(chartId Long, property EnumChartPropertyString,
	value string) bool {
	panic("metatrader5.Charts.ChartSetString is not implemented")
}

func (self ChartsStub) ChartGetString(chartId Long, property EnumChartPropertyString) string {
	panic("metatrader5.Charts.ChartGetString is not implemented")
}

func (self ChartsStub) ChartGetStringValue(chartId Long, property EnumChartPropertyString,
	value *string) bool {
	panic("metatrader5.Charts.ChartGetStringValue is not implemented")
}

func (self ChartsStub) ChartWindowOnDropped() Int {
	panic("metatrader5.Charts.ChartWindowOnDropped is not implemented")
}

func (self ChartsStub) ChartPriceOnDropped() Double {
	panic("metatrader5.Charts.ChartPriceOnDropped is not implemented")
}

func (self ChartsStub) ChartTimeOnDropped() Datetime {
	panic("metatrader5.Charts.ChartTimeOnDropped is not implemented")
}

func (self ChartsStub) ChartXOnDropped() Int {
	panic("metatrader5.Charts.ChartXOnDropped is not implemented")
}

func (self ChartsStub) ChartYOnDropped() Int {
	panic("metatrader5.Charts.ChartYOnDropped is not implemented")
}

func (self ChartsStub) ChartTimePriceToXY(chartId Long, window Int, time Datetime, price Double,
	x, y *Int) bool {
	panic("metatrader5.Charts.ChartTimePriceToXY is not implemented")
}

func (self ChartsStub) ChartXYToTimePrice(chartId Long, x, y Int, window *Int, time *Datetime,
	price *Double) bool {
	panic("metatrader5.Charts.ChartXYToTimePrice is not implemented")
}

func (self ChartsStub) ChartNavigate(chartId Long, position EnumChartPosition, shift Int) bool {
	panic("metatrader5.Charts.ChartNavigate is not implemented")
}

func (self ChartsStub) ChartRedraw(chartId Long) {
	panic("metatrader5.Charts.ChartRedraw is not implemented")
}

func (self ChartsStub) ChartSetSymbolPeriod(chartId Long, symbol string,
	timeframe EnumTimeframes) bool {
	panic("metatrader5.Charts.ChartSetSymbolPeriod is not implemented")
}

func (self ChartsStub) ChartOpen(symbol string, timeframe EnumTimeframes) Long {
	panic("metatrader5.Charts.ChartOpen is not implemented")
}

func (self ChartsStub) ChartClose(chartId Long) bool {
	panic("metatrader5.Charts.ChartClose is not implemented")
}

func (self ChartsStub) ChartSaveTemplate(chartId Long, filename string) bool {
	panic("metatrader5.Charts.ChartSaveTemplate is not implemented")
}

func (self ChartsStub) ChartApplyTemplate(chartId Long, filename string) bool {
	panic("metatrader5.Charts.ChartApplyTemplate is not implemented")
}

func (self ChartsStub) ChartScreenShot(chartId Long, filename string, width, height Int,
	alignment EnumAlignMode) bool {
	panic("metatrader5.Charts.ChartScreenShot is not implemented")
}
