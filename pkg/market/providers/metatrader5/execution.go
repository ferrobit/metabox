package metatrader5

type EnumDeinitReason Int

type Execution interface {
	ExpertRemove()
}

type ExecutionStub struct{}

const (
	ReasonProgram     EnumDeinitReason = 0
	ReasonRemove      EnumDeinitReason = 1
	ReasonRecompile   EnumDeinitReason = 2
	ReasonChartchange EnumDeinitReason = 3
	ReasonChartclose  EnumDeinitReason = 4
	ReasonParameters  EnumDeinitReason = 5
	ReasonAccount     EnumDeinitReason = 6
	ReasonTemplate    EnumDeinitReason = 7
	ReasonInitfailed  EnumDeinitReason = 8
	ReasonClose       EnumDeinitReason = 9
)

var _ Execution = ExecutionStub{}

func (self ExecutionStub) ExpertRemove() {
	panic("metatrader5.Execution.ExpertRemove is not implemented")
}
