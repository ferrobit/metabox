package types

type EnumChartEvent Int

type ChartEvents interface {
	TranslateKey(key Int) Short
	EventChartCustom(chartId Long, customEventId Ushort, lparam Long, dparam Double,
		sparam string) bool
}

type ChartEventsStub struct{}

var _ ChartEvents = ChartEventsStub{}

func (self ChartEventsStub) TranslateKey(key Int) Short {
	panic("types.ChartEvents.TranslateKey is not implemented")
}

func (self ChartEventsStub) EventChartCustom(chartId Long, customEventId Ushort, lparam Long,
	dparam Double, sparam string) bool {
	panic("types.ChartEvents.EventChartCustom is not implemented")
}
