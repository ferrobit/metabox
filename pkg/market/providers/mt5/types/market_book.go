package types

type EnumBookType Int

type MqlBookInfo struct {
	Type       EnumBookType
	Price      Double
	Volume     Long
	VolumeReal Double
}

type MarketBook interface {
	MarketBookAdd(symbol string) bool
	MarketBookRelease(symbol string) bool
	MarketBookGet(symbol string, book *[]MqlBookInfo) bool
}

type MarketBookStub struct{}

var _ MarketBook = MarketBookStub{}

func (self MarketBookStub) MarketBookAdd(symbol string) bool {
	panic("types.MarketBook.MarketBookAdd is not implemented")
}

func (self MarketBookStub) MarketBookRelease(symbol string) bool {
	panic("types.MarketBook.MarketBookRelease is not implemented")
}

func (self MarketBookStub) MarketBookGet(symbol string, book *[]MqlBookInfo) bool {
	panic("types.MarketBook.MarketBookGet is not implemented")
}
