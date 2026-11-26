package types

type EnumDeinitReason Int

type Execution interface {
	ExpertRemove()
}

type ExecutionStub struct{}

var _ Execution = ExecutionStub{}

func (self ExecutionStub) ExpertRemove() {
	panic("types.Execution.ExpertRemove is not implemented")
}
