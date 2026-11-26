package metatrader5

type EnumTimeframes Int
type EnumSeriesInfoInteger Int
type EnumSeriesmode Int

type MqlTick struct {
	Time       Datetime
	Bid        Double
	Ask        Double
	Last       Double
	Volume     Ulong
	TimeMsc    Long
	Flags      Uint
	VolumeReal Double
}

type Timeseries interface {
	PeriodSeconds(period EnumTimeframes) Int
	SeriesInfoInteger(symbol string, timeframe EnumTimeframes, property EnumSeriesInfoInteger) Long
	SeriesInfoIntegerValue(symbol string, timeframe EnumTimeframes, property EnumSeriesInfoInteger,
		result *Long) bool
	Bars(symbol string, timeframe EnumTimeframes) Int
	BarsRange(symbol string, timeframe EnumTimeframes, start, stop Datetime) Int
	IBars(symbol string, timeframe EnumTimeframes) Int
	IBarShift(symbol string, timeframe EnumTimeframes, time Datetime, exact bool) Int
	CopyRates(symbol string, timeframe EnumTimeframes, offset, count Int, rates *[]MqlRates) Int
	CopyRatesFrom(symbol string, timeframe EnumTimeframes, start Datetime, count Int,
		rates *[]MqlRates) Int
	CopyRatesRange(symbol string, timeframe EnumTimeframes, start, stop Datetime,
		rates *[]MqlRates) Int
	CopyTime(symbol string, timeframe EnumTimeframes, offset, count Int, array *[]Datetime) Int
	CopyTimeFrom(symbol string, timeframe EnumTimeframes, start Datetime, count Int,
		array *[]Datetime) Int
	CopyTimeRange(symbol string, timeframe EnumTimeframes, start, stop Datetime, array *[]Datetime) Int
	CopyOpen(symbol string, timeframe EnumTimeframes, offset, count Int, array *[]Double) Int
	CopyOpenFrom(symbol string, timeframe EnumTimeframes, start Datetime, count Int,
		array *[]Double) Int
	CopyOpenRange(symbol string, timeframe EnumTimeframes, start, stop Datetime, array *[]Double) Int
	CopyHigh(symbol string, timeframe EnumTimeframes, offset, count Int, array *[]Double) Int
	CopyHighFrom(symbol string, timeframe EnumTimeframes, start Datetime, count Int,
		array *[]Double) Int
	CopyHighRange(symbol string, timeframe EnumTimeframes, start, stop Datetime, array *[]Double) Int
	CopyLow(symbol string, timeframe EnumTimeframes, offset, count Int, array *[]Double) Int
	CopyLowFrom(symbol string, timeframe EnumTimeframes, start Datetime, count Int,
		array *[]Double) Int
	CopyLowRange(symbol string, timeframe EnumTimeframes, start, stop Datetime, array *[]Double) Int
	CopyClose(symbol string, timeframe EnumTimeframes, offset, count Int, array *[]Double) Int
	CopyCloseFrom(symbol string, timeframe EnumTimeframes, start Datetime, count Int,
		array *[]Double) Int
	CopyCloseRange(symbol string, timeframe EnumTimeframes, start, stop Datetime, array *[]Double) Int
	CopyTickVolume(symbol string, timeframe EnumTimeframes, offset, count Int, array *[]Long) Int
	CopyTickVolumeFrom(symbol string, timeframe EnumTimeframes, start Datetime, count Int,
		array *[]Long) Int
	CopyTickVolumeRange(symbol string, timeframe EnumTimeframes, start, stop Datetime,
		array *[]Long) Int
	CopyRealVolume(symbol string, timeframe EnumTimeframes, offset, count Int, array *[]Long) Int
	CopyRealVolumeFrom(symbol string, timeframe EnumTimeframes, start Datetime, count Int,
		array *[]Long) Int
	CopyRealVolumeRange(symbol string, timeframe EnumTimeframes, start, stop Datetime,
		array *[]Long) Int
	CopySpread(symbol string, timeframe EnumTimeframes, offset, count Int, array *[]Int) Int
	CopySpreadFrom(symbol string, timeframe EnumTimeframes, start Datetime, count Int,
		array *[]Int) Int
	CopySpreadRange(symbol string, timeframe EnumTimeframes, start, stop Datetime, array *[]Int) Int
	ITime(symbol string, timeframe EnumTimeframes, offset Int) Datetime
	IOpen(symbol string, timeframe EnumTimeframes, offset Int) Double
	IHigh(symbol string, timeframe EnumTimeframes, offset Int) Double
	ILow(symbol string, timeframe EnumTimeframes, offset Int) Double
	IClose(symbol string, timeframe EnumTimeframes, offset Int) Double
	ITickVolume(symbol string, timeframe EnumTimeframes, offset Int) Long
	IVolume(symbol string, timeframe EnumTimeframes, offset Int) Long
	IRealVolume(symbol string, timeframe EnumTimeframes, offset Int) Long
	ISpread(symbol string, timeframe EnumTimeframes, offset Int) Int
	IHighest(symbol string, timeframe EnumTimeframes, kind EnumSeriesmode, count, offset Int) Int
	ILowest(symbol string, timeframe EnumTimeframes, kind EnumSeriesmode, count, offset Int) Int
	CopyTicks(symbol string, ticks *[]MqlTick, flags Uint, from Ulong, count Uint) Int
	CopyTicksRange(symbol string, ticks *[]MqlTick, flags Uint, from, to Ulong) Int
}

type TimeseriesStub struct{}

const (
	PeriodCurrent EnumTimeframes = 0
	PeriodM1      EnumTimeframes = 1
	PeriodM2      EnumTimeframes = 2
	PeriodM3      EnumTimeframes = 3
	PeriodM4      EnumTimeframes = 4
	PeriodM5      EnumTimeframes = 5
	PeriodM6      EnumTimeframes = 6
	PeriodM10     EnumTimeframes = 10
	PeriodM12     EnumTimeframes = 12
	PeriodM15     EnumTimeframes = 15
	PeriodM20     EnumTimeframes = 20
	PeriodM30     EnumTimeframes = 30
	PeriodH1      EnumTimeframes = 16385
	PeriodH2      EnumTimeframes = 16386
	PeriodH3      EnumTimeframes = 16387
	PeriodH4      EnumTimeframes = 16388
	PeriodH6      EnumTimeframes = 16390
	PeriodH8      EnumTimeframes = 16392
	PeriodH12     EnumTimeframes = 16396
	PeriodD1      EnumTimeframes = 16408
	PeriodW1      EnumTimeframes = 32769
	PeriodMn1     EnumTimeframes = 49153
)

const (
	SeriesBarsCount EnumSeriesInfoInteger = iota
	SeriesFirstdate
	SeriesLastbarDate
	SeriesSynchronized
	SeriesServerFirstdate
	SeriesTerminalFirstdate
)

const (
	ModeOpen EnumSeriesmode = iota
	ModeLow
	ModeHigh
	ModeClose
	ModeVolume
	ModeRealVolume
	ModeSpread
)

var _ Timeseries = TimeseriesStub{}

func (self TimeseriesStub) PeriodSeconds(period EnumTimeframes) Int {
	panic("metatrader5.Timeseries.PeriodSeconds is not implemented")
}

func (self TimeseriesStub) SeriesInfoInteger(symbol string, timeframe EnumTimeframes,
	property EnumSeriesInfoInteger) Long {
	panic("metatrader5.Timeseries.SeriesInfoInteger is not implemented")
}

func (self TimeseriesStub) SeriesInfoIntegerValue(symbol string, timeframe EnumTimeframes,
	property EnumSeriesInfoInteger, result *Long) bool {
	panic("metatrader5.Timeseries.SeriesInfoIntegerValue is not implemented")
}

func (self TimeseriesStub) Bars(symbol string, timeframe EnumTimeframes) Int {
	panic("metatrader5.Timeseries.Bars is not implemented")
}

func (self TimeseriesStub) BarsRange(symbol string, timeframe EnumTimeframes,
	start, stop Datetime) Int {
	panic("metatrader5.Timeseries.BarsRange is not implemented")
}

func (self TimeseriesStub) IBars(symbol string, timeframe EnumTimeframes) Int {
	panic("metatrader5.Timeseries.IBars is not implemented")
}

func (self TimeseriesStub) IBarShift(symbol string, timeframe EnumTimeframes, time Datetime,
	exact bool) Int {
	panic("metatrader5.Timeseries.IBarShift is not implemented")
}

func (self TimeseriesStub) CopyRates(symbol string, timeframe EnumTimeframes, offset, count Int,
	rates *[]MqlRates) Int {
	panic("metatrader5.Timeseries.CopyRates is not implemented")
}

func (self TimeseriesStub) CopyRatesFrom(symbol string, timeframe EnumTimeframes, start Datetime,
	count Int, rates *[]MqlRates) Int {
	panic("metatrader5.Timeseries.CopyRatesFrom is not implemented")
}

func (self TimeseriesStub) CopyRatesRange(symbol string, timeframe EnumTimeframes,
	start, stop Datetime, rates *[]MqlRates) Int {
	panic("metatrader5.Timeseries.CopyRatesRange is not implemented")
}

func (self TimeseriesStub) CopyTime(symbol string, timeframe EnumTimeframes, offset, count Int,
	array *[]Datetime) Int {
	panic("metatrader5.Timeseries.CopyTime is not implemented")
}

func (self TimeseriesStub) CopyTimeFrom(symbol string, timeframe EnumTimeframes, start Datetime,
	count Int, array *[]Datetime) Int {
	panic("metatrader5.Timeseries.CopyTimeFrom is not implemented")
}

func (self TimeseriesStub) CopyTimeRange(symbol string, timeframe EnumTimeframes,
	start, stop Datetime, array *[]Datetime) Int {
	panic("metatrader5.Timeseries.CopyTimeRange is not implemented")
}

func (self TimeseriesStub) CopyOpen(symbol string, timeframe EnumTimeframes, offset, count Int,
	array *[]Double) Int {
	panic("metatrader5.Timeseries.CopyOpen is not implemented")
}

func (self TimeseriesStub) CopyOpenFrom(symbol string, timeframe EnumTimeframes, start Datetime,
	count Int, array *[]Double) Int {
	panic("metatrader5.Timeseries.CopyOpenFrom is not implemented")
}

func (self TimeseriesStub) CopyOpenRange(symbol string, timeframe EnumTimeframes,
	start, stop Datetime, array *[]Double) Int {
	panic("metatrader5.Timeseries.CopyOpenRange is not implemented")
}

func (self TimeseriesStub) CopyHigh(symbol string, timeframe EnumTimeframes, offset, count Int,
	array *[]Double) Int {
	panic("metatrader5.Timeseries.CopyHigh is not implemented")
}

func (self TimeseriesStub) CopyHighFrom(symbol string, timeframe EnumTimeframes, start Datetime,
	count Int, array *[]Double) Int {
	panic("metatrader5.Timeseries.CopyHighFrom is not implemented")
}

func (self TimeseriesStub) CopyHighRange(symbol string, timeframe EnumTimeframes,
	start, stop Datetime, array *[]Double) Int {
	panic("metatrader5.Timeseries.CopyHighRange is not implemented")
}

func (self TimeseriesStub) CopyLow(symbol string, timeframe EnumTimeframes, offset, count Int,
	array *[]Double) Int {
	panic("metatrader5.Timeseries.CopyLow is not implemented")
}

func (self TimeseriesStub) CopyLowFrom(symbol string, timeframe EnumTimeframes, start Datetime,
	count Int, array *[]Double) Int {
	panic("metatrader5.Timeseries.CopyLowFrom is not implemented")
}

func (self TimeseriesStub) CopyLowRange(symbol string, timeframe EnumTimeframes,
	start, stop Datetime, array *[]Double) Int {
	panic("metatrader5.Timeseries.CopyLowRange is not implemented")
}

func (self TimeseriesStub) CopyClose(symbol string, timeframe EnumTimeframes, offset, count Int,
	array *[]Double) Int {
	panic("metatrader5.Timeseries.CopyClose is not implemented")
}

func (self TimeseriesStub) CopyCloseFrom(symbol string, timeframe EnumTimeframes, start Datetime,
	count Int, array *[]Double) Int {
	panic("metatrader5.Timeseries.CopyCloseFrom is not implemented")
}

func (self TimeseriesStub) CopyCloseRange(symbol string, timeframe EnumTimeframes,
	start, stop Datetime, array *[]Double) Int {
	panic("metatrader5.Timeseries.CopyCloseRange is not implemented")
}

func (self TimeseriesStub) CopyTickVolume(symbol string, timeframe EnumTimeframes,
	offset, count Int, array *[]Long) Int {
	panic("metatrader5.Timeseries.CopyTickVolume is not implemented")
}

func (self TimeseriesStub) CopyTickVolumeFrom(symbol string, timeframe EnumTimeframes,
	start Datetime, count Int, array *[]Long) Int {
	panic("metatrader5.Timeseries.CopyTickVolumeFrom is not implemented")
}

func (self TimeseriesStub) CopyTickVolumeRange(symbol string, timeframe EnumTimeframes,
	start, stop Datetime, array *[]Long) Int {
	panic("metatrader5.Timeseries.CopyTickVolumeRange is not implemented")
}

func (self TimeseriesStub) CopyRealVolume(symbol string, timeframe EnumTimeframes,
	offset, count Int, array *[]Long) Int {
	panic("metatrader5.Timeseries.CopyRealVolume is not implemented")
}

func (self TimeseriesStub) CopyRealVolumeFrom(symbol string, timeframe EnumTimeframes,
	start Datetime, count Int, array *[]Long) Int {
	panic("metatrader5.Timeseries.CopyRealVolumeFrom is not implemented")
}

func (self TimeseriesStub) CopyRealVolumeRange(symbol string, timeframe EnumTimeframes,
	start, stop Datetime, array *[]Long) Int {
	panic("metatrader5.Timeseries.CopyRealVolumeRange is not implemented")
}

func (self TimeseriesStub) CopySpread(symbol string, timeframe EnumTimeframes, offset, count Int,
	array *[]Int) Int {
	panic("metatrader5.Timeseries.CopySpread is not implemented")
}

func (self TimeseriesStub) CopySpreadFrom(symbol string, timeframe EnumTimeframes, start Datetime,
	count Int, array *[]Int) Int {
	panic("metatrader5.Timeseries.CopySpreadFrom is not implemented")
}

func (self TimeseriesStub) CopySpreadRange(symbol string, timeframe EnumTimeframes,
	start, stop Datetime, array *[]Int) Int {
	panic("metatrader5.Timeseries.CopySpreadRange is not implemented")
}

func (self TimeseriesStub) ITime(symbol string, timeframe EnumTimeframes, offset Int) Datetime {
	panic("metatrader5.Timeseries.ITime is not implemented")
}

func (self TimeseriesStub) IOpen(symbol string, timeframe EnumTimeframes, offset Int) Double {
	panic("metatrader5.Timeseries.IOpen is not implemented")
}

func (self TimeseriesStub) IHigh(symbol string, timeframe EnumTimeframes, offset Int) Double {
	panic("metatrader5.Timeseries.IHigh is not implemented")
}

func (self TimeseriesStub) ILow(symbol string, timeframe EnumTimeframes, offset Int) Double {
	panic("metatrader5.Timeseries.ILow is not implemented")
}

func (self TimeseriesStub) IClose(symbol string, timeframe EnumTimeframes, offset Int) Double {
	panic("metatrader5.Timeseries.IClose is not implemented")
}

func (self TimeseriesStub) ITickVolume(symbol string, timeframe EnumTimeframes, offset Int) Long {
	panic("metatrader5.Timeseries.ITickVolume is not implemented")
}

func (self TimeseriesStub) IVolume(symbol string, timeframe EnumTimeframes, offset Int) Long {
	panic("metatrader5.Timeseries.IVolume is not implemented")
}

func (self TimeseriesStub) IRealVolume(symbol string, timeframe EnumTimeframes, offset Int) Long {
	panic("metatrader5.Timeseries.IRealVolume is not implemented")
}

func (self TimeseriesStub) ISpread(symbol string, timeframe EnumTimeframes, offset Int) Int {
	panic("metatrader5.Timeseries.ISpread is not implemented")
}

func (self TimeseriesStub) IHighest(symbol string, timeframe EnumTimeframes, kind EnumSeriesmode,
	count, offset Int) Int {
	panic("metatrader5.Timeseries.IHighest is not implemented")
}

func (self TimeseriesStub) ILowest(symbol string, timeframe EnumTimeframes, kind EnumSeriesmode,
	count, offset Int) Int {
	panic("metatrader5.Timeseries.ILowest is not implemented")
}

func (self TimeseriesStub) CopyTicks(symbol string, ticks *[]MqlTick, flags Uint, from Ulong,
	count Uint) Int {
	panic("metatrader5.Timeseries.CopyTicks is not implemented")
}

func (self TimeseriesStub) CopyTicksRange(symbol string, ticks *[]MqlTick, flags Uint,
	from, to Ulong) Int {
	panic("metatrader5.Timeseries.CopyTicksRange is not implemented")
}
