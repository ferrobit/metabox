package metatrader5

type Timer interface {
	EventSetTimer(seconds Int) bool
	EventSetMillisecondTimer(milliseconds Int) bool
	EventKillTimer()
}

type TimerStub struct{}

var _ Timer = TimerStub{}

func (self TimerStub) EventSetTimer(seconds Int) bool {
	panic("metatrader5.Timer.EventSetTimer is not implemented")
}

func (self TimerStub) EventSetMillisecondTimer(milliseconds Int) bool {
	panic("metatrader5.Timer.EventSetMillisecondTimer is not implemented")
}

func (self TimerStub) EventKillTimer() {
	panic("metatrader5.Timer.EventKillTimer is not implemented")
}
