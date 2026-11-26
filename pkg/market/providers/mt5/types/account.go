package types

type EnumAccountInfoInteger Int
type EnumAccountInfoDouble Int
type EnumAccountInfoString Int
type EnumAccountTradeMode Int
type EnumAccountMarginMode Int
type EnumAccountStopoutMode Int

type Account interface {
	AccountInfoDouble(property EnumAccountInfoDouble) Double
	AccountInfoInteger(property EnumAccountInfoInteger) Long
	AccountInfoString(property EnumAccountInfoString) string
}

type AccountStub struct{}

var _ Account = AccountStub{}

func (self AccountStub) AccountInfoDouble(property EnumAccountInfoDouble) Double {
	panic("types.Account.AccountInfoDouble is not implemented")
}

func (self AccountStub) AccountInfoInteger(property EnumAccountInfoInteger) Long {
	panic("types.Account.AccountInfoInteger is not implemented")
}

func (self AccountStub) AccountInfoString(property EnumAccountInfoString) string {
	panic("types.Account.AccountInfoString is not implemented")
}
