package metatrader5

type EnumDeinitReason Int

type Execution interface {
	ExpertRemove()
}

type ExecutionStub struct{}

var _ Execution = ExecutionStub{}

func (self ExecutionStub) ExpertRemove() {
	panic("metatrader5.Execution.ExpertRemove is not implemented")
}
