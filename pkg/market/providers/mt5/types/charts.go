package types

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

var _ Charts = ChartsStub{}

func (self ChartsStub) Symbol() string {
	panic("types.Charts.Symbol is not implemented")
}

func (self ChartsStub) Period() EnumTimeframes {
	panic("types.Charts.Period is not implemented")
}

func (self ChartsStub) Point() Double {
	panic("types.Charts.Point is not implemented")
}

func (self ChartsStub) Digits() Int {
	panic("types.Charts.Digits is not implemented")
}

func (self ChartsStub) ChartID() Long {
	panic("types.Charts.ChartID is not implemented")
}

func (self ChartsStub) ChartFirst() Long {
	panic("types.Charts.ChartFirst is not implemented")
}

func (self ChartsStub) ChartNext(chartId Long) Long {
	panic("types.Charts.ChartNext is not implemented")
}

func (self ChartsStub) ChartSymbol(chartId Long) string {
	panic("types.Charts.ChartSymbol is not implemented")
}

func (self ChartsStub) ChartPeriod(chartId Long) EnumTimeframes {
	panic("types.Charts.ChartPeriod is not implemented")
}

func (self ChartsStub) ChartSetInteger(chartId Long, property EnumChartPropertyInteger,
	value Long) bool {
	panic("types.Charts.ChartSetInteger is not implemented")
}

func (self ChartsStub) ChartSetIntegerWindow(chartId Long, property EnumChartPropertyInteger,
	window Int, value Long) bool {
	panic("types.Charts.ChartSetIntegerWindow is not implemented")
}

func (self ChartsStub) ChartGetInteger(chartId Long, property EnumChartPropertyInteger,
	window Int) Long {
	panic("types.Charts.ChartGetInteger is not implemented")
}

func (self ChartsStub) ChartGetIntegerValue(chartId Long, property EnumChartPropertyInteger,
	window Int, value *Long) bool {
	panic("types.Charts.ChartGetIntegerValue is not implemented")
}

func (self ChartsStub) ChartSetDouble(chartId Long, property EnumChartPropertyDouble,
	value Double) bool {
	panic("types.Charts.ChartSetDouble is not implemented")
}

func (self ChartsStub) ChartGetDouble(chartId Long, property EnumChartPropertyDouble,
	window Int) Double {
	panic("types.Charts.ChartGetDouble is not implemented")
}

func (self ChartsStub) ChartGetDoubleValue(chartId Long, property EnumChartPropertyDouble,
	window Int, value *Double) bool {
	panic("types.Charts.ChartGetDoubleValue is not implemented")
}

func (self ChartsStub) ChartSetString(chartId Long, property EnumChartPropertyString,
	value string) bool {
	panic("types.Charts.ChartSetString is not implemented")
}

func (self ChartsStub) ChartGetString(chartId Long, property EnumChartPropertyString) string {
	panic("types.Charts.ChartGetString is not implemented")
}

func (self ChartsStub) ChartGetStringValue(chartId Long, property EnumChartPropertyString,
	value *string) bool {
	panic("types.Charts.ChartGetStringValue is not implemented")
}

func (self ChartsStub) ChartWindowOnDropped() Int {
	panic("types.Charts.ChartWindowOnDropped is not implemented")
}

func (self ChartsStub) ChartPriceOnDropped() Double {
	panic("types.Charts.ChartPriceOnDropped is not implemented")
}

func (self ChartsStub) ChartTimeOnDropped() Datetime {
	panic("types.Charts.ChartTimeOnDropped is not implemented")
}

func (self ChartsStub) ChartXOnDropped() Int {
	panic("types.Charts.ChartXOnDropped is not implemented")
}

func (self ChartsStub) ChartYOnDropped() Int {
	panic("types.Charts.ChartYOnDropped is not implemented")
}

func (self ChartsStub) ChartTimePriceToXY(chartId Long, window Int, time Datetime, price Double,
	x, y *Int) bool {
	panic("types.Charts.ChartTimePriceToXY is not implemented")
}

func (self ChartsStub) ChartXYToTimePrice(chartId Long, x, y Int, window *Int, time *Datetime,
	price *Double) bool {
	panic("types.Charts.ChartXYToTimePrice is not implemented")
}

func (self ChartsStub) ChartNavigate(chartId Long, position EnumChartPosition, shift Int) bool {
	panic("types.Charts.ChartNavigate is not implemented")
}

func (self ChartsStub) ChartRedraw(chartId Long) {
	panic("types.Charts.ChartRedraw is not implemented")
}

func (self ChartsStub) ChartSetSymbolPeriod(chartId Long, symbol string,
	timeframe EnumTimeframes) bool {
	panic("types.Charts.ChartSetSymbolPeriod is not implemented")
}

func (self ChartsStub) ChartOpen(symbol string, timeframe EnumTimeframes) Long {
	panic("types.Charts.ChartOpen is not implemented")
}

func (self ChartsStub) ChartClose(chartId Long) bool {
	panic("types.Charts.ChartClose is not implemented")
}

func (self ChartsStub) ChartSaveTemplate(chartId Long, filename string) bool {
	panic("types.Charts.ChartSaveTemplate is not implemented")
}

func (self ChartsStub) ChartApplyTemplate(chartId Long, filename string) bool {
	panic("types.Charts.ChartApplyTemplate is not implemented")
}

func (self ChartsStub) ChartScreenShot(chartId Long, filename string, width, height Int,
	alignment EnumAlignMode) bool {
	panic("types.Charts.ChartScreenShot is not implemented")
}
