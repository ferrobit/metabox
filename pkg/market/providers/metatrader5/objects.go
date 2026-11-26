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
