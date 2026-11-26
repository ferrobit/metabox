package metatrader5

type EnumChartEvent Int

type ChartEvents interface {
	TranslateKey(key Int) Short
	EventChartCustom(chartId Long, customEventId Ushort, lparam Long, dparam Double,
		sparam string) bool
}

type ChartEventsStub struct{}

const (
	CharteventKeydown EnumChartEvent = iota
	CharteventMouseMove
	CharteventMouseWheel
	CharteventClick
	CharteventObjectCreate
	CharteventObjectChange
	CharteventObjectDelete
	CharteventObjectClick
	CharteventObjectDrag
	CharteventObjectEndedit
	CharteventChartChange
	CharteventCustom
	CharteventCustomLast
)

var _ ChartEvents = ChartEventsStub{}

func (self ChartEventsStub) TranslateKey(key Int) Short {
	panic("metatrader5.ChartEvents.TranslateKey is not implemented")
}

func (self ChartEventsStub) EventChartCustom(chartId Long, customEventId Ushort, lparam Long,
	dparam Double, sparam string) bool {
	panic("metatrader5.ChartEvents.EventChartCustom is not implemented")
}
