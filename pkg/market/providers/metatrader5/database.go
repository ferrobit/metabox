package metatrader5

type EnumDatabaseOpenFlags Int
type EnumDatabaseFieldType Int
type EnumDatabaseImportFlags Int
type EnumDatabaseExportFlags Int
type EnumDatabasePrintFlags Int

type Database interface {
	DatabaseOpen(filename string, flags Uint) Int
	DatabaseClose(database Int)
	DatabaseExecute(database Int, sql string) bool
	DatabaseTableExists(database Int, table string) bool
	DatabasePrepare(database Int, sql string, args ...any) Int
	DatabaseReset(request Int) bool
	DatabaseFinalize(request Int)
	DatabaseBind(request, index Int, value any) bool
	DatabaseBindArray(request, index Int, array any) bool
	DatabaseRead(request Int) bool
	DatabaseReadBind(request Int, object any) bool
	DatabaseColumnsCount(request Int) Int
	DatabaseColumnName(request, column Int, name *string) bool
	DatabaseColumnType(request, column Int) EnumDatabaseFieldType
	DatabaseColumnSize(request, column Int) Int
	DatabaseColumnText(request, column Int, value *string) bool
	DatabaseColumnInteger(request, column Int, value *Int) bool
	DatabaseColumnLong(request, column Int, value *Long) bool
	DatabaseColumnDouble(request, column Int, value *Double) bool
	DatabaseColumnBlob(request, column Int, data any) bool
	DatabaseTransactionBegin(database Int) bool
	DatabaseTransactionCommit(database Int) bool
	DatabaseTransactionRollback(database Int) bool
	DatabaseImport(database Int, table, filename string, flags Uint, separator string, skipRows Ulong,
		commentChars string) Long
	DatabaseExport(database Int, tableOrSql, filename string, flags Uint, separator string) Long
	DatabasePrint(database Int, tableOrSql string, flags Uint) Long
}

type DatabaseStub struct{}

const (
	DatabaseOpenReadonly EnumDatabaseOpenFlags = iota
	DatabaseOpenReadwrite
	DatabaseOpenCreate
	DatabaseOpenMemory
	DatabaseOpenCommon
)

const (
	DatabaseFieldTypeInvalid EnumDatabaseFieldType = iota
	DatabaseFieldTypeInteger
	DatabaseFieldTypeFloat
	DatabaseFieldTypeText
	DatabaseFieldTypeBlob
	DatabaseFieldTypeNull
)

const (
	DatabaseImportHeader EnumDatabaseImportFlags = iota
	DatabaseImportCrlf
	DatabaseImportAppend
	DatabaseImportQuotedStrings
	DatabaseImportCommonFolder
)

const (
	DatabaseExportHeader EnumDatabaseExportFlags = iota
	DatabaseExportIndex
	DatabaseExportNoBom
	DatabaseExportCrlf
	DatabaseExportAppend
	DatabaseExportQuotedStrings
	DatabaseExportCommonFolder
)

const (
	DatabasePrintNoHeader EnumDatabasePrintFlags = iota
	DatabasePrintNoIndex
	DatabasePrintNoFrame
	DatabasePrintStringsRight
)

var _ Database = DatabaseStub{}

func (self DatabaseStub) DatabaseOpen(filename string, flags Uint) Int {
	panic("metatrader5.Database.DatabaseOpen is not implemented")
}

func (self DatabaseStub) DatabaseClose(database Int) {
	panic("metatrader5.Database.DatabaseClose is not implemented")
}

func (self DatabaseStub) DatabaseExecute(database Int, sql string) bool {
	panic("metatrader5.Database.DatabaseExecute is not implemented")
}

func (self DatabaseStub) DatabaseTableExists(database Int, table string) bool {
	panic("metatrader5.Database.DatabaseTableExists is not implemented")
}

func (self DatabaseStub) DatabasePrepare(database Int, sql string, args ...any) Int {
	panic("metatrader5.Database.DatabasePrepare is not implemented")
}

func (self DatabaseStub) DatabaseReset(request Int) bool {
	panic("metatrader5.Database.DatabaseReset is not implemented")
}

func (self DatabaseStub) DatabaseFinalize(request Int) {
	panic("metatrader5.Database.DatabaseFinalize is not implemented")
}

func (self DatabaseStub) DatabaseBind(request, index Int, value any) bool {
	panic("metatrader5.Database.DatabaseBind is not implemented")
}

func (self DatabaseStub) DatabaseBindArray(request, index Int, array any) bool {
	panic("metatrader5.Database.DatabaseBindArray is not implemented")
}

func (self DatabaseStub) DatabaseRead(request Int) bool {
	panic("metatrader5.Database.DatabaseRead is not implemented")
}

func (self DatabaseStub) DatabaseReadBind(request Int, object any) bool {
	panic("metatrader5.Database.DatabaseReadBind is not implemented")
}

func (self DatabaseStub) DatabaseColumnsCount(request Int) Int {
	panic("metatrader5.Database.DatabaseColumnsCount is not implemented")
}

func (self DatabaseStub) DatabaseColumnName(request, column Int, name *string) bool {
	panic("metatrader5.Database.DatabaseColumnName is not implemented")
}

func (self DatabaseStub) DatabaseColumnType(request, column Int) EnumDatabaseFieldType {
	panic("metatrader5.Database.DatabaseColumnType is not implemented")
}

func (self DatabaseStub) DatabaseColumnSize(request, column Int) Int {
	panic("metatrader5.Database.DatabaseColumnSize is not implemented")
}

func (self DatabaseStub) DatabaseColumnText(request, column Int, value *string) bool {
	panic("metatrader5.Database.DatabaseColumnText is not implemented")
}

func (self DatabaseStub) DatabaseColumnInteger(request, column Int, value *Int) bool {
	panic("metatrader5.Database.DatabaseColumnInteger is not implemented")
}

func (self DatabaseStub) DatabaseColumnLong(request, column Int, value *Long) bool {
	panic("metatrader5.Database.DatabaseColumnLong is not implemented")
}

func (self DatabaseStub) DatabaseColumnDouble(request, column Int, value *Double) bool {
	panic("metatrader5.Database.DatabaseColumnDouble is not implemented")
}

func (self DatabaseStub) DatabaseColumnBlob(request, column Int, data any) bool {
	panic("metatrader5.Database.DatabaseColumnBlob is not implemented")
}

func (self DatabaseStub) DatabaseTransactionBegin(database Int) bool {
	panic("metatrader5.Database.DatabaseTransactionBegin is not implemented")
}

func (self DatabaseStub) DatabaseTransactionCommit(database Int) bool {
	panic("metatrader5.Database.DatabaseTransactionCommit is not implemented")
}

func (self DatabaseStub) DatabaseTransactionRollback(database Int) bool {
	panic("metatrader5.Database.DatabaseTransactionRollback is not implemented")
}

func (self DatabaseStub) DatabaseImport(database Int, table, filename string, flags Uint,
	separator string, skipRows Ulong, commentChars string) Long {
	panic("metatrader5.Database.DatabaseImport is not implemented")
}

func (self DatabaseStub) DatabaseExport(database Int, tableOrSql, filename string, flags Uint,
	separator string) Long {
	panic("metatrader5.Database.DatabaseExport is not implemented")
}

func (self DatabaseStub) DatabasePrint(database Int, tableOrSql string, flags Uint) Long {
	panic("metatrader5.Database.DatabasePrint is not implemented")
}
