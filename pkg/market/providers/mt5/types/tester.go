package types

type EnumStatistics Int

type Tester interface {
	TesterStatistics(statistic EnumStatistics) Double
	ParameterGetRange(name string, enable *bool, value, start, step, stop *Long) bool
	ParameterGetRangeDouble(name string, enable *bool, value, start, step, stop *Double) bool
	ParameterSetRange(name string, enable bool, value, start, step, stop Long) bool
	ParameterSetRangeDouble(name string, enable bool, value, start, step, stop Double) bool
	FrameAdd(name string, id Ulong, value Double, filename string) bool
	FrameAddData(name string, id Ulong, value Double, data any) bool
	FrameFirst() bool
	FrameFilter(name string, id Ulong) bool
	FrameNext(pass *Ulong, name *string, id *Ulong, value *Double) bool
	FrameNextData(pass *Ulong, name *string, id *Ulong, value *Double, data any) bool
	FrameInputs(pass Ulong, parameters *[]string, count *Uint) bool
	TesterHideIndicators(hide bool)
	TesterDeposit(money Double) bool
	TesterWithdrawal(money Double) bool
	TesterStop()
}

type TesterStub struct{}

var _ Tester = TesterStub{}

func (self TesterStub) TesterStatistics(statistic EnumStatistics) Double {
	panic("types.Tester.TesterStatistics is not implemented")
}

func (self TesterStub) ParameterGetRange(name string, enable *bool,
	value, start, step, stop *Long) bool {
	panic("types.Tester.ParameterGetRange is not implemented")
}

func (self TesterStub) ParameterGetRangeDouble(name string, enable *bool,
	value, start, step, stop *Double) bool {
	panic("types.Tester.ParameterGetRangeDouble is not implemented")
}

func (self TesterStub) ParameterSetRange(name string, enable bool,
	value, start, step, stop Long) bool {
	panic("types.Tester.ParameterSetRange is not implemented")
}

func (self TesterStub) ParameterSetRangeDouble(name string, enable bool,
	value, start, step, stop Double) bool {
	panic("types.Tester.ParameterSetRangeDouble is not implemented")
}

func (self TesterStub) FrameAdd(name string, id Ulong, value Double, filename string) bool {
	panic("types.Tester.FrameAdd is not implemented")
}

func (self TesterStub) FrameAddData(name string, id Ulong, value Double, data any) bool {
	panic("types.Tester.FrameAddData is not implemented")
}

func (self TesterStub) FrameFirst() bool {
	panic("types.Tester.FrameFirst is not implemented")
}

func (self TesterStub) FrameFilter(name string, id Ulong) bool {
	panic("types.Tester.FrameFilter is not implemented")
}

func (self TesterStub) FrameNext(pass *Ulong, name *string, id *Ulong, value *Double) bool {
	panic("types.Tester.FrameNext is not implemented")
}

func (self TesterStub) FrameNextData(pass *Ulong, name *string, id *Ulong, value *Double,
	data any) bool {
	panic("types.Tester.FrameNextData is not implemented")
}

func (self TesterStub) FrameInputs(pass Ulong, parameters *[]string, count *Uint) bool {
	panic("types.Tester.FrameInputs is not implemented")
}

func (self TesterStub) TesterHideIndicators(hide bool) {
	panic("types.Tester.TesterHideIndicators is not implemented")
}

func (self TesterStub) TesterDeposit(money Double) bool {
	panic("types.Tester.TesterDeposit is not implemented")
}

func (self TesterStub) TesterWithdrawal(money Double) bool {
	panic("types.Tester.TesterWithdrawal is not implemented")
}

func (self TesterStub) TesterStop() {
	panic("types.Tester.TesterStop is not implemented")
}
