package types

type Timer interface {
	EventSetTimer(seconds Int) bool
	EventSetMillisecondTimer(milliseconds Int) bool
	EventKillTimer()
}

type TimerStub struct{}

var _ Timer = TimerStub{}

func (self TimerStub) EventSetTimer(seconds Int) bool {
	panic("types.Timer.EventSetTimer is not implemented")
}

func (self TimerStub) EventSetMillisecondTimer(milliseconds Int) bool {
	panic("types.Timer.EventSetMillisecondTimer is not implemented")
}

func (self TimerStub) EventKillTimer() {
	panic("types.Timer.EventKillTimer is not implemented")
}
