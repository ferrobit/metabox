package metatrader5

type MqlDateTime struct {
	Year      Int
	Mon       Int
	Day       Int
	Hour      Int
	Min       Int
	Sec       Int
	DayOfWeek Int
	DayOfYear Int
}

type Time interface {
	TimeLocal() Datetime
	TimeLocalStruct(dt *MqlDateTime) Datetime
	TimeCurrent() Datetime
	TimeCurrentStruct(dt *MqlDateTime) Datetime
	TimeTradeServer() Datetime
	TimeTradeServerStruct(dt *MqlDateTime) Datetime
	TimeDaylightSavings() Int
	TimeGMT() Datetime
	TimeGMTStruct(dt *MqlDateTime) Datetime
	TimeGMTOffset() Int
	Sleep(milliseconds Int)
	GetTickCount() Uint
	GetTickCount64() Ulong
	GetMicrosecondCount() Ulong
}

type TimeStub struct{}

var _ Time = TimeStub{}

func (self TimeStub) TimeLocal() Datetime {
	panic("metatrader5.Time.TimeLocal is not implemented")
}

func (self TimeStub) TimeLocalStruct(dt *MqlDateTime) Datetime {
	panic("metatrader5.Time.TimeLocalStruct is not implemented")
}

func (self TimeStub) TimeCurrent() Datetime {
	panic("metatrader5.Time.TimeCurrent is not implemented")
}

func (self TimeStub) TimeCurrentStruct(dt *MqlDateTime) Datetime {
	panic("metatrader5.Time.TimeCurrentStruct is not implemented")
}

func (self TimeStub) TimeTradeServer() Datetime {
	panic("metatrader5.Time.TimeTradeServer is not implemented")
}

func (self TimeStub) TimeTradeServerStruct(dt *MqlDateTime) Datetime {
	panic("metatrader5.Time.TimeTradeServerStruct is not implemented")
}

func (self TimeStub) TimeDaylightSavings() Int {
	panic("metatrader5.Time.TimeDaylightSavings is not implemented")
}

func (self TimeStub) TimeGMT() Datetime {
	panic("metatrader5.Time.TimeGMT is not implemented")
}

func (self TimeStub) TimeGMTStruct(dt *MqlDateTime) Datetime {
	panic("metatrader5.Time.TimeGMTStruct is not implemented")
}

func (self TimeStub) TimeGMTOffset() Int {
	panic("metatrader5.Time.TimeGMTOffset is not implemented")
}

func (self TimeStub) Sleep(milliseconds Int) {
	panic("metatrader5.Time.Sleep is not implemented")
}

func (self TimeStub) GetTickCount() Uint {
	panic("metatrader5.Time.GetTickCount is not implemented")
}

func (self TimeStub) GetTickCount64() Ulong {
	panic("metatrader5.Time.GetTickCount64 is not implemented")
}

func (self TimeStub) GetMicrosecondCount() Ulong {
	panic("metatrader5.Time.GetMicrosecondCount is not implemented")
}
