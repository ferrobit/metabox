package metatrader5

type EnumCalendarEventType Int
type EnumCalendarEventSector Int
type EnumCalendarEventFrequency Int
type EnumCalendarEventTimemode Int
type EnumCalendarEventImportance Int
type EnumCalendarEventUnit Int
type EnumCalendarEventMultiplier Int
type EnumCalendarEventImpact Int

type MqlCalendarCountry struct {
	Id             Ulong
	Name           string
	Code           string
	Currency       string
	CurrencySymbol string
	UrlName        string
}

type MqlCalendarEvent struct {
	Id         Ulong
	Type       EnumCalendarEventType
	Sector     EnumCalendarEventSector
	Frequency  EnumCalendarEventFrequency
	TimeMode   EnumCalendarEventTimemode
	CountryId  Ulong
	Unit       EnumCalendarEventUnit
	Importance EnumCalendarEventImportance
	Multiplier EnumCalendarEventMultiplier
	Digits     Uint
	SourceUrl  string
	EventCode  string
	Name       string
}

type MqlCalendarValue struct {
	Id               Ulong
	EventId          Ulong
	Time             Datetime
	Period           Datetime
	Revision         Int
	ActualValue      Long
	PrevValue        Long
	RevisedPrevValue Long
	ForecastValue    Long
	ImpactType       EnumCalendarEventImpact
}

type Calendar interface {
	CalendarCountries(countries *[]MqlCalendarCountry) Int
	CalendarCountryById(id Long, country *MqlCalendarCountry) bool
	CalendarEventByCountry(country string, events *[]MqlCalendarEvent) Int
	CalendarEventByCurrency(currency string, events *[]MqlCalendarEvent) Int
	CalendarEventById(id Ulong, event *MqlCalendarEvent) bool
	CalendarValueHistory(values *[]MqlCalendarValue, from, to Datetime, country, currency string) Int
	CalendarValueHistoryByEvent(id Ulong, values *[]MqlCalendarValue, from, to Datetime) Int
	CalendarValueById(id Ulong, value *MqlCalendarValue) bool
	CalendarValueLast(changeId *Ulong, values *[]MqlCalendarValue, country, currency string) Int
	CalendarValueLastByEvent(id Ulong, changeId *Ulong, values *[]MqlCalendarValue) Int
}

type CalendarStub struct{}

const (
	CalendarTypeEvent EnumCalendarEventType = iota
	CalendarTypeIndicator
	CalendarTypeHoliday
)

const (
	CalendarSectorNone EnumCalendarEventSector = iota
	CalendarSectorMarket
	CalendarSectorGdp
	CalendarSectorJobs
	CalendarSectorPrices
	CalendarSectorMoney
	CalendarSectorTrade
	CalendarSectorGovernment
	CalendarSectorBusiness
	CalendarSectorConsumer
	CalendarSectorHousing
	CalendarSectorTaxes
	CalendarSectorHolidays
)

const (
	CalendarFrequencyNone EnumCalendarEventFrequency = iota
	CalendarFrequencyWeek
	CalendarFrequencyMonth
	CalendarFrequencyQuarter
	CalendarFrequencyYear
	CalendarFrequencyDay
)

const (
	CalendarTimemodeDatetime EnumCalendarEventTimemode = iota
	CalendarTimemodeDate
	CalendarTimemodeNotime
	CalendarTimemodeTentative
)

const (
	CalendarImportanceNone EnumCalendarEventImportance = iota
	CalendarImportanceLow
	CalendarImportanceModerate
	CalendarImportanceHigh
)

const (
	CalendarUnitNone EnumCalendarEventUnit = iota
	CalendarUnitPercent
	CalendarUnitCurrency
	CalendarUnitHour
	CalendarUnitJob
	CalendarUnitRig
	CalendarUnitUsd
	CalendarUnitPeople
	CalendarUnitMortgage
	CalendarUnitVote
	CalendarUnitBarrel
	CalendarUnitCubicfeet
	CalendarUnitPosition
	CalendarUnitBuilding
)

const (
	CalendarMultiplierNone EnumCalendarEventMultiplier = iota
	CalendarMultiplierThousands
	CalendarMultiplierMillions
	CalendarMultiplierBillions
	CalendarMultiplierTrillions
)

const (
	CalendarImpactNa EnumCalendarEventImpact = iota
	CalendarImpactPositive
	CalendarImpactNegative
)

var _ Calendar = CalendarStub{}

func (self CalendarStub) CalendarCountries(countries *[]MqlCalendarCountry) Int {
	panic("metatrader5.Calendar.CalendarCountries is not implemented")
}

func (self CalendarStub) CalendarCountryById(id Long, country *MqlCalendarCountry) bool {
	panic("metatrader5.Calendar.CalendarCountryById is not implemented")
}

func (self CalendarStub) CalendarEventByCountry(country string, events *[]MqlCalendarEvent) Int {
	panic("metatrader5.Calendar.CalendarEventByCountry is not implemented")
}

func (self CalendarStub) CalendarEventByCurrency(currency string, events *[]MqlCalendarEvent) Int {
	panic("metatrader5.Calendar.CalendarEventByCurrency is not implemented")
}

func (self CalendarStub) CalendarEventById(id Ulong, event *MqlCalendarEvent) bool {
	panic("metatrader5.Calendar.CalendarEventById is not implemented")
}

func (self CalendarStub) CalendarValueHistory(values *[]MqlCalendarValue, from, to Datetime,
	country, currency string) Int {
	panic("metatrader5.Calendar.CalendarValueHistory is not implemented")
}

func (self CalendarStub) CalendarValueHistoryByEvent(id Ulong, values *[]MqlCalendarValue,
	from, to Datetime) Int {
	panic("metatrader5.Calendar.CalendarValueHistoryByEvent is not implemented")
}

func (self CalendarStub) CalendarValueById(id Ulong, value *MqlCalendarValue) bool {
	panic("metatrader5.Calendar.CalendarValueById is not implemented")
}

func (self CalendarStub) CalendarValueLast(changeId *Ulong, values *[]MqlCalendarValue,
	country, currency string) Int {
	panic("metatrader5.Calendar.CalendarValueLast is not implemented")
}

func (self CalendarStub) CalendarValueLastByEvent(id Ulong, changeId *Ulong,
	values *[]MqlCalendarValue) Int {
	panic("metatrader5.Calendar.CalendarValueLastByEvent is not implemented")
}
