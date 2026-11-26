package types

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
	panic("types.Time.TimeLocal is not implemented")
}

func (self TimeStub) TimeLocalStruct(dt *MqlDateTime) Datetime {
	panic("types.Time.TimeLocalStruct is not implemented")
}

func (self TimeStub) TimeCurrent() Datetime {
	panic("types.Time.TimeCurrent is not implemented")
}

func (self TimeStub) TimeCurrentStruct(dt *MqlDateTime) Datetime {
	panic("types.Time.TimeCurrentStruct is not implemented")
}

func (self TimeStub) TimeTradeServer() Datetime {
	panic("types.Time.TimeTradeServer is not implemented")
}

func (self TimeStub) TimeTradeServerStruct(dt *MqlDateTime) Datetime {
	panic("types.Time.TimeTradeServerStruct is not implemented")
}

func (self TimeStub) TimeDaylightSavings() Int {
	panic("types.Time.TimeDaylightSavings is not implemented")
}

func (self TimeStub) TimeGMT() Datetime {
	panic("types.Time.TimeGMT is not implemented")
}

func (self TimeStub) TimeGMTStruct(dt *MqlDateTime) Datetime {
	panic("types.Time.TimeGMTStruct is not implemented")
}

func (self TimeStub) TimeGMTOffset() Int {
	panic("types.Time.TimeGMTOffset is not implemented")
}

func (self TimeStub) Sleep(milliseconds Int) {
	panic("types.Time.Sleep is not implemented")
}

func (self TimeStub) GetTickCount() Uint {
	panic("types.Time.GetTickCount is not implemented")
}

func (self TimeStub) GetTickCount64() Ulong {
	panic("types.Time.GetTickCount64 is not implemented")
}

func (self TimeStub) GetMicrosecondCount() Ulong {
	panic("types.Time.GetMicrosecondCount is not implemented")
}
