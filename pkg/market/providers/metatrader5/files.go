package metatrader5

type EnumFilePosition Int
type EnumFilePropertyInteger Int
type EnumFileOpenFlags Int
type EnumFileIntegerSize Int
type EnumFsdFlags Int

type Files interface {
	FileSave(filename string, data any, flag Int) bool
	FileLoad(filename string, data any, flag Int) Long
	FileOpen(filename string, flags Int, delimiter Short, codepage Uint) Int
	FileOpenDelimiter(filename string, flags Int, delimiter string, codepage Uint) Int
	FileClose(handle Int)
	FileWriteArray(handle Int, array any, start, count Int) Uint
	FileReadArray(handle Int, array any, start, count Int) Uint
	FileWriteStruct(handle Int, data any, size Int) Uint
	FileReadStruct(handle Int, data any, size Int) Uint
	FileWriteDouble(handle Int, value Double) Uint
	FileWriteFloat(handle Int, value Float) Uint
	FileWriteLong(handle Int, value Long) Uint
	FileWriteInteger(handle, value, size Int) Uint
	FileWriteString(handle Int, value string, length Int) Uint
	FileReadDouble(handle Int) Double
	FileReadFloat(handle Int) Float
	FileReadLong(handle Int) Long
	FileReadInteger(handle, size Int) Int
	FileReadString(handle, length Int) string
	FileWrite(handle Int, args ...any) Uint
	FileReadBool(handle Int) bool
	FileReadDatetime(handle Int) Datetime
	FileReadNumber(handle Int) Double
	FileSeek(handle Int, offset Long, origin EnumFilePosition) bool
	FileTell(handle Int) Ulong
	FileIsEnding(handle Int) bool
	FileIsLineEnding(handle Int) bool
	FileSize(handle Int) Ulong
	FileGetInteger(handle Int, property EnumFilePropertyInteger) Long
	FileGetIntegerByName(filename string, property EnumFilePropertyInteger, common bool) Long
	FileFlush(handle Int)
	FileIsExist(filename string, flag Int) bool
	FileDelete(filename string, flag Int) bool
	FileCopy(source string, flag Int, destination string, mode Int) bool
	FileMove(source string, flag Int, destination string, mode Int) bool
	FileFindFirst(filter string, found *string, flag Int) Long
	FileFindNext(handle Long, found *string) bool
	FileFindClose(handle Long)
	FolderCreate(folder string, flag Int) bool
	FolderClean(folder string, flag Int) bool
	FolderDelete(folder string, flag Int) bool
	FileSelectDialog(caption, initDir, filter string, flags Uint, filenames *[]string,
		defaultName string) Int
}

type FilesStub struct{}

const (
	SeekSet EnumFilePosition = iota
	SeekCur
	SeekEnd
)

const (
	FileExists EnumFilePropertyInteger = iota
	FileCreateDate
	FileModifyDate
	FileAccessDate
	FileSize
	FilePosition
	FileEnd
	FileLineEnd
	FileIsCommon
	FileIsText
	FileIsBinary
	FileIsCsv
	FileIsAnsi
	FileIsReadable
	FileIsWritable
)

const (
	FileRead       EnumFileOpenFlags = 1
	FileWrite      EnumFileOpenFlags = 2
	FileBin        EnumFileOpenFlags = 4
	FileCsv        EnumFileOpenFlags = 8
	FileTxt        EnumFileOpenFlags = 16
	FileAnsi       EnumFileOpenFlags = 32
	FileUnicode    EnumFileOpenFlags = 64
	FileShareRead  EnumFileOpenFlags = 128
	FileShareWrite EnumFileOpenFlags = 256
	FileRewrite    EnumFileOpenFlags = 512
	FileCommon     EnumFileOpenFlags = 4096
)

const (
	CharValue  EnumFileIntegerSize = 1
	ShortValue EnumFileIntegerSize = 2
	IntValue   EnumFileIntegerSize = 4
)

const (
	FsdWriteFile EnumFsdFlags = iota
	FsdSelectFolder
	FsdAllowMultiselect
	FsdFileMustExist
	FsdCommonFolder
)

var _ Files = FilesStub{}

func (self FilesStub) FileSave(filename string, data any, flag Int) bool {
	panic("metatrader5.Files.FileSave is not implemented")
}

func (self FilesStub) FileLoad(filename string, data any, flag Int) Long {
	panic("metatrader5.Files.FileLoad is not implemented")
}

func (self FilesStub) FileOpen(filename string, flags Int, delimiter Short, codepage Uint) Int {
	panic("metatrader5.Files.FileOpen is not implemented")
}

func (self FilesStub) FileOpenDelimiter(filename string, flags Int, delimiter string,
	codepage Uint) Int {
	panic("metatrader5.Files.FileOpenDelimiter is not implemented")
}

func (self FilesStub) FileClose(handle Int) {
	panic("metatrader5.Files.FileClose is not implemented")
}

func (self FilesStub) FileWriteArray(handle Int, array any, start, count Int) Uint {
	panic("metatrader5.Files.FileWriteArray is not implemented")
}

func (self FilesStub) FileReadArray(handle Int, array any, start, count Int) Uint {
	panic("metatrader5.Files.FileReadArray is not implemented")
}

func (self FilesStub) FileWriteStruct(handle Int, data any, size Int) Uint {
	panic("metatrader5.Files.FileWriteStruct is not implemented")
}

func (self FilesStub) FileReadStruct(handle Int, data any, size Int) Uint {
	panic("metatrader5.Files.FileReadStruct is not implemented")
}

func (self FilesStub) FileWriteDouble(handle Int, value Double) Uint {
	panic("metatrader5.Files.FileWriteDouble is not implemented")
}

func (self FilesStub) FileWriteFloat(handle Int, value Float) Uint {
	panic("metatrader5.Files.FileWriteFloat is not implemented")
}

func (self FilesStub) FileWriteLong(handle Int, value Long) Uint {
	panic("metatrader5.Files.FileWriteLong is not implemented")
}

func (self FilesStub) FileWriteInteger(handle, value, size Int) Uint {
	panic("metatrader5.Files.FileWriteInteger is not implemented")
}

func (self FilesStub) FileWriteString(handle Int, value string, length Int) Uint {
	panic("metatrader5.Files.FileWriteString is not implemented")
}

func (self FilesStub) FileReadDouble(handle Int) Double {
	panic("metatrader5.Files.FileReadDouble is not implemented")
}

func (self FilesStub) FileReadFloat(handle Int) Float {
	panic("metatrader5.Files.FileReadFloat is not implemented")
}

func (self FilesStub) FileReadLong(handle Int) Long {
	panic("metatrader5.Files.FileReadLong is not implemented")
}

func (self FilesStub) FileReadInteger(handle, size Int) Int {
	panic("metatrader5.Files.FileReadInteger is not implemented")
}

func (self FilesStub) FileReadString(handle, length Int) string {
	panic("metatrader5.Files.FileReadString is not implemented")
}

func (self FilesStub) FileWrite(handle Int, args ...any) Uint {
	panic("metatrader5.Files.FileWrite is not implemented")
}

func (self FilesStub) FileReadBool(handle Int) bool {
	panic("metatrader5.Files.FileReadBool is not implemented")
}

func (self FilesStub) FileReadDatetime(handle Int) Datetime {
	panic("metatrader5.Files.FileReadDatetime is not implemented")
}

func (self FilesStub) FileReadNumber(handle Int) Double {
	panic("metatrader5.Files.FileReadNumber is not implemented")
}

func (self FilesStub) FileSeek(handle Int, offset Long, origin EnumFilePosition) bool {
	panic("metatrader5.Files.FileSeek is not implemented")
}

func (self FilesStub) FileTell(handle Int) Ulong {
	panic("metatrader5.Files.FileTell is not implemented")
}

func (self FilesStub) FileIsEnding(handle Int) bool {
	panic("metatrader5.Files.FileIsEnding is not implemented")
}

func (self FilesStub) FileIsLineEnding(handle Int) bool {
	panic("metatrader5.Files.FileIsLineEnding is not implemented")
}

func (self FilesStub) FileSize(handle Int) Ulong {
	panic("metatrader5.Files.FileSize is not implemented")
}

func (self FilesStub) FileGetInteger(handle Int, property EnumFilePropertyInteger) Long {
	panic("metatrader5.Files.FileGetInteger is not implemented")
}

func (self FilesStub) FileGetIntegerByName(filename string, property EnumFilePropertyInteger,
	common bool) Long {
	panic("metatrader5.Files.FileGetIntegerByName is not implemented")
}

func (self FilesStub) FileFlush(handle Int) {
	panic("metatrader5.Files.FileFlush is not implemented")
}

func (self FilesStub) FileIsExist(filename string, flag Int) bool {
	panic("metatrader5.Files.FileIsExist is not implemented")
}

func (self FilesStub) FileDelete(filename string, flag Int) bool {
	panic("metatrader5.Files.FileDelete is not implemented")
}

func (self FilesStub) FileCopy(source string, flag Int, destination string, mode Int) bool {
	panic("metatrader5.Files.FileCopy is not implemented")
}

func (self FilesStub) FileMove(source string, flag Int, destination string, mode Int) bool {
	panic("metatrader5.Files.FileMove is not implemented")
}

func (self FilesStub) FileFindFirst(filter string, found *string, flag Int) Long {
	panic("metatrader5.Files.FileFindFirst is not implemented")
}

func (self FilesStub) FileFindNext(handle Long, found *string) bool {
	panic("metatrader5.Files.FileFindNext is not implemented")
}

func (self FilesStub) FileFindClose(handle Long) {
	panic("metatrader5.Files.FileFindClose is not implemented")
}

func (self FilesStub) FolderCreate(folder string, flag Int) bool {
	panic("metatrader5.Files.FolderCreate is not implemented")
}

func (self FilesStub) FolderClean(folder string, flag Int) bool {
	panic("metatrader5.Files.FolderClean is not implemented")
}

func (self FilesStub) FolderDelete(folder string, flag Int) bool {
	panic("metatrader5.Files.FolderDelete is not implemented")
}

func (self FilesStub) FileSelectDialog(caption, initDir, filter string, flags Uint,
	filenames *[]string, defaultName string) Int {
	panic("metatrader5.Files.FileSelectDialog is not implemented")
}
