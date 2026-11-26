package metatrader5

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

const (
	AccountLogin EnumAccountInfoInteger = iota
	AccountCurrencyDigits
	AccountTradeAllowed
	AccountTradeExpert
	AccountLimitOrders
	AccountFifoClose
	AccountLeverage
	AccountMarginSoMode
	AccountTradeMode
	AccountMarginMode
)

const (
	AccountMargin EnumAccountInfoDouble = iota
	AccountMarginFree
	AccountMarginLevel
	AccountMarginSoCall
	AccountMarginSoSo
	AccountMarginInitial
	AccountMarginMaintenance
	AccountBalance
	AccountProfit
	AccountEquity
	AccountCredit
	AccountAssets
	AccountLiabilities
	AccountCommissionBlocked
)

const (
	AccountName EnumAccountInfoString = iota
	AccountServer
	AccountCompany
	AccountCurrency
)

const (
	AccountTradeModeDemo EnumAccountTradeMode = iota
	AccountTradeModeContest
	AccountTradeModeReal
)

const (
	AccountMarginModeRetailNetting EnumAccountMarginMode = iota
	AccountMarginModeExchange
	AccountMarginModeRetailHedging
)

const (
	AccountStopoutModePercent EnumAccountStopoutMode = iota
	AccountStopoutModeMoney
)

var _ Account = AccountStub{}

func (self AccountStub) AccountInfoDouble(property EnumAccountInfoDouble) Double {
	panic("metatrader5.Account.AccountInfoDouble is not implemented")
}

func (self AccountStub) AccountInfoInteger(property EnumAccountInfoInteger) Long {
	panic("metatrader5.Account.AccountInfoInteger is not implemented")
}

func (self AccountStub) AccountInfoString(property EnumAccountInfoString) string {
	panic("metatrader5.Account.AccountInfoString is not implemented")
}
