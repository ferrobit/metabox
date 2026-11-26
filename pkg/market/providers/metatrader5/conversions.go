package metatrader5

type EnumCodePage Int
type EnumTimeFormat Int

type Conversions interface {
	StringToDouble(text string) Double
	DoubleToString(number Double, digits Int) string
	StringToInteger(text string) Long
	IntegerToString(number Long, length Int, filling Ushort) string
	NormalizeDouble(number Double, digits Int) Double
	TimeToString(value Datetime, mode Int) string
	StringToTime(value string) Datetime
	TimeToStruct(value Datetime, dt *MqlDateTime) bool
	StructToTime(dt *MqlDateTime) Datetime
	ColorToString(value Color, showName bool) string
	StringToColor(text string) Color
	ColorToARGB(value Color, alpha Uchar) Uint
	StructToCharArray(object any, array *[]Uchar, pos Uint) bool
	CharArrayToStruct(object any, array []Uchar, pos Uint) bool
	EnumToString(value any) string
}

type ConversionsStub struct{}

const (
	CpAcp  EnumCodePage = 0
	CpUtf8 EnumCodePage = 65001
)

const (
	TimeDate    EnumTimeFormat = 1
	TimeMinutes EnumTimeFormat = 2
	TimeSeconds EnumTimeFormat = 4
)

var _ Conversions = ConversionsStub{}

func (self ConversionsStub) StringToDouble(text string) Double {
	panic("metatrader5.Conversions.StringToDouble is not implemented")
}

func (self ConversionsStub) DoubleToString(number Double, digits Int) string {
	panic("metatrader5.Conversions.DoubleToString is not implemented")
}

func (self ConversionsStub) StringToInteger(text string) Long {
	panic("metatrader5.Conversions.StringToInteger is not implemented")
}

func (self ConversionsStub) IntegerToString(number Long, length Int, filling Ushort) string {
	panic("metatrader5.Conversions.IntegerToString is not implemented")
}

func (self ConversionsStub) NormalizeDouble(number Double, digits Int) Double {
	panic("metatrader5.Conversions.NormalizeDouble is not implemented")
}

func (self ConversionsStub) TimeToString(value Datetime, mode Int) string {
	panic("metatrader5.Conversions.TimeToString is not implemented")
}

func (self ConversionsStub) StringToTime(value string) Datetime {
	panic("metatrader5.Conversions.StringToTime is not implemented")
}

func (self ConversionsStub) TimeToStruct(value Datetime, dt *MqlDateTime) bool {
	panic("metatrader5.Conversions.TimeToStruct is not implemented")
}

func (self ConversionsStub) StructToTime(dt *MqlDateTime) Datetime {
	panic("metatrader5.Conversions.StructToTime is not implemented")
}

func (self ConversionsStub) ColorToString(value Color, showName bool) string {
	panic("metatrader5.Conversions.ColorToString is not implemented")
}

func (self ConversionsStub) StringToColor(text string) Color {
	panic("metatrader5.Conversions.StringToColor is not implemented")
}

func (self ConversionsStub) ColorToARGB(value Color, alpha Uchar) Uint {
	panic("metatrader5.Conversions.ColorToARGB is not implemented")
}

func (self ConversionsStub) StructToCharArray(object any, array *[]Uchar, pos Uint) bool {
	panic("metatrader5.Conversions.StructToCharArray is not implemented")
}

func (self ConversionsStub) CharArrayToStruct(object any, array []Uchar, pos Uint) bool {
	panic("metatrader5.Conversions.CharArrayToStruct is not implemented")
}

func (self ConversionsStub) EnumToString(value any) string {
	panic("metatrader5.Conversions.EnumToString is not implemented")
}
