package metatrader5

type Strings interface {
	StringInit(variable *string, capacity Int, character Ushort) bool
	StringReserve(variable *string, capacity Uint) bool
	StringFill(variable *string, character Ushort) bool
	StringBufferLen(variable string) Int
	StringSetLength(variable *string, length Uint) bool
	StringLen(text string) Int
	StringAdd(variable *string, addition string) bool
	StringConcatenate(variable *string, args ...any) Int
	StringCompare(string1, string2 string, caseSensitive bool) Int
	StringToLower(variable *string) bool
	StringToUpper(variable *string) bool
	StringTrimLeft(variable *string) Int
	StringTrimRight(variable *string) Int
	StringFind(value, wanted string, start Int) Int
	StringReplace(variable *string, wanted, replacement string) Int
	StringSplit(value string, separator Ushort, result *[]string) Int
	StringSubstr(value string, start, length Int) string
	StringSetCharacter(variable *string, position Int, character Ushort) bool
	StringGetCharacter(value string, position Int) Ushort
	CharToString(code Uchar) string
	ShortToString(code Ushort) string
	StringToShortArray(text string, array *[]Ushort, start, count Int) Int
	ShortArrayToString(array []Ushort, start, count Int) string
	StringToCharArray(text string, array *[]Uchar, start, count Int, codepage Uint) Int
	CharArrayToString(array []Uchar, start, count Int, codepage Uint) string
	StringFormat(format string, args ...any) string
}

type StringsStub struct{}

var _ Strings = StringsStub{}

func (self StringsStub) StringInit(variable *string, capacity Int, character Ushort) bool {
	panic("metatrader5.Strings.StringInit is not implemented")
}

func (self StringsStub) StringReserve(variable *string, capacity Uint) bool {
	panic("metatrader5.Strings.StringReserve is not implemented")
}

func (self StringsStub) StringFill(variable *string, character Ushort) bool {
	panic("metatrader5.Strings.StringFill is not implemented")
}

func (self StringsStub) StringBufferLen(variable string) Int {
	panic("metatrader5.Strings.StringBufferLen is not implemented")
}

func (self StringsStub) StringSetLength(variable *string, length Uint) bool {
	panic("metatrader5.Strings.StringSetLength is not implemented")
}

func (self StringsStub) StringLen(text string) Int {
	panic("metatrader5.Strings.StringLen is not implemented")
}

func (self StringsStub) StringAdd(variable *string, addition string) bool {
	panic("metatrader5.Strings.StringAdd is not implemented")
}

func (self StringsStub) StringConcatenate(variable *string, args ...any) Int {
	panic("metatrader5.Strings.StringConcatenate is not implemented")
}

func (self StringsStub) StringCompare(string1, string2 string, caseSensitive bool) Int {
	panic("metatrader5.Strings.StringCompare is not implemented")
}

func (self StringsStub) StringToLower(variable *string) bool {
	panic("metatrader5.Strings.StringToLower is not implemented")
}

func (self StringsStub) StringToUpper(variable *string) bool {
	panic("metatrader5.Strings.StringToUpper is not implemented")
}

func (self StringsStub) StringTrimLeft(variable *string) Int {
	panic("metatrader5.Strings.StringTrimLeft is not implemented")
}

func (self StringsStub) StringTrimRight(variable *string) Int {
	panic("metatrader5.Strings.StringTrimRight is not implemented")
}

func (self StringsStub) StringFind(value, wanted string, start Int) Int {
	panic("metatrader5.Strings.StringFind is not implemented")
}

func (self StringsStub) StringReplace(variable *string, wanted, replacement string) Int {
	panic("metatrader5.Strings.StringReplace is not implemented")
}

func (self StringsStub) StringSplit(value string, separator Ushort, result *[]string) Int {
	panic("metatrader5.Strings.StringSplit is not implemented")
}

func (self StringsStub) StringSubstr(value string, start, length Int) string {
	panic("metatrader5.Strings.StringSubstr is not implemented")
}

func (self StringsStub) StringSetCharacter(variable *string, position Int, character Ushort) bool {
	panic("metatrader5.Strings.StringSetCharacter is not implemented")
}

func (self StringsStub) StringGetCharacter(value string, position Int) Ushort {
	panic("metatrader5.Strings.StringGetCharacter is not implemented")
}

func (self StringsStub) CharToString(code Uchar) string {
	panic("metatrader5.Strings.CharToString is not implemented")
}

func (self StringsStub) ShortToString(code Ushort) string {
	panic("metatrader5.Strings.ShortToString is not implemented")
}

func (self StringsStub) StringToShortArray(text string, array *[]Ushort, start, count Int) Int {
	panic("metatrader5.Strings.StringToShortArray is not implemented")
}

func (self StringsStub) ShortArrayToString(array []Ushort, start, count Int) string {
	panic("metatrader5.Strings.ShortArrayToString is not implemented")
}

func (self StringsStub) StringToCharArray(text string, array *[]Uchar, start, count Int,
	codepage Uint) Int {
	panic("metatrader5.Strings.StringToCharArray is not implemented")
}

func (self StringsStub) CharArrayToString(array []Uchar, start, count Int, codepage Uint) string {
	panic("metatrader5.Strings.CharArrayToString is not implemented")
}

func (self StringsStub) StringFormat(format string, args ...any) string {
	panic("metatrader5.Strings.StringFormat is not implemented")
}
