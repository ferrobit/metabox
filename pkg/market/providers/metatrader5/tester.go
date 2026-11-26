package metatrader5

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

const (
	StatInitialDeposit EnumStatistics = iota
	StatWithdrawal
	StatProfit
	StatGrossProfit
	StatGrossLoss
	StatMaxProfittrade
	StatMaxLosstrade
	StatConprofitmax
	StatMaxConwins
	StatConlossmax
	StatMaxConlosses
	StatBalancemin
	StatBalanceDd
	StatBalanceddPercent
	StatBalanceDdrelPercent
	StatBalanceDdRelative
	StatEquitymin
	StatEquityDd
	StatEquityddPercent
	StatEquityDdrelPercent
	StatEquityDdRelative
	StatExpectedPayoff
	StatProfitFactor
	StatRecoveryFactor
	StatSharpeRatio
	StatMinMarginlevel
	StatCustomOntester
	StatDeals
	StatTrades
	StatProfitTrades
	StatLossTrades
	StatShortTrades
	StatLongTrades
	StatProfitShorttrades
	StatProfitLongtrades
	StatProfittradesAvgcon
	StatLosstradesAvgcon
	StatConprofitmaxTrades
	StatMaxConprofitTrades
	StatConlossmaxTrades
	StatMaxConlossTrades
)

var _ Tester = TesterStub{}

func (self TesterStub) TesterStatistics(statistic EnumStatistics) Double {
	panic("metatrader5.Tester.TesterStatistics is not implemented")
}

func (self TesterStub) ParameterGetRange(name string, enable *bool,
	value, start, step, stop *Long) bool {
	panic("metatrader5.Tester.ParameterGetRange is not implemented")
}

func (self TesterStub) ParameterGetRangeDouble(name string, enable *bool,
	value, start, step, stop *Double) bool {
	panic("metatrader5.Tester.ParameterGetRangeDouble is not implemented")
}

func (self TesterStub) ParameterSetRange(name string, enable bool,
	value, start, step, stop Long) bool {
	panic("metatrader5.Tester.ParameterSetRange is not implemented")
}

func (self TesterStub) ParameterSetRangeDouble(name string, enable bool,
	value, start, step, stop Double) bool {
	panic("metatrader5.Tester.ParameterSetRangeDouble is not implemented")
}

func (self TesterStub) FrameAdd(name string, id Ulong, value Double, filename string) bool {
	panic("metatrader5.Tester.FrameAdd is not implemented")
}

func (self TesterStub) FrameAddData(name string, id Ulong, value Double, data any) bool {
	panic("metatrader5.Tester.FrameAddData is not implemented")
}

func (self TesterStub) FrameFirst() bool {
	panic("metatrader5.Tester.FrameFirst is not implemented")
}

func (self TesterStub) FrameFilter(name string, id Ulong) bool {
	panic("metatrader5.Tester.FrameFilter is not implemented")
}

func (self TesterStub) FrameNext(pass *Ulong, name *string, id *Ulong, value *Double) bool {
	panic("metatrader5.Tester.FrameNext is not implemented")
}

func (self TesterStub) FrameNextData(pass *Ulong, name *string, id *Ulong, value *Double,
	data any) bool {
	panic("metatrader5.Tester.FrameNextData is not implemented")
}

func (self TesterStub) FrameInputs(pass Ulong, parameters *[]string, count *Uint) bool {
	panic("metatrader5.Tester.FrameInputs is not implemented")
}

func (self TesterStub) TesterHideIndicators(hide bool) {
	panic("metatrader5.Tester.TesterHideIndicators is not implemented")
}

func (self TesterStub) TesterDeposit(money Double) bool {
	panic("metatrader5.Tester.TesterDeposit is not implemented")
}

func (self TesterStub) TesterWithdrawal(money Double) bool {
	panic("metatrader5.Tester.TesterWithdrawal is not implemented")
}

func (self TesterStub) TesterStop() {
	panic("metatrader5.Tester.TesterStop is not implemented")
}
