package quote

type MqlRate struct {
	Time    Datetime
	Open    Double
	High    Double
	Low     Double
	Close   Double
	TickVol Long
	Spread  Int
	Vol     Long
}
