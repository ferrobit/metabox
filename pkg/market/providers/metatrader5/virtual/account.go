package virtual

import "orion.io/tools/metabox/pkg/market/providers/metatrader5"

var _ metatrader5.Account = &Virtual{}

func (self *Virtual) AccountInfoDouble(property metatrader5.EnumAccountInfoDouble) Double {
	switch property {
	case metatrader5.AccountBalance:
		return self.balance
	case metatrader5.AccountCredit:
		return self.credit
	case metatrader5.AccountProfit:
		return self.floating()
	case metatrader5.AccountEquity:
		return self.equity()
	case metatrader5.AccountMarginSoCall:
		return self.config.MarginCall
	case metatrader5.AccountMarginSoSo:
		return self.config.StopOut
	case metatrader5.AccountMargin, metatrader5.AccountMarginFree, metatrader5.AccountMarginLevel:
		margin, _ := self.accountMargin(nil)
		equity := self.equity()
		switch property {
		case metatrader5.AccountMarginFree:
			return equity - margin
		case metatrader5.AccountMarginLevel:
			return self.level(equity, margin)
		}
		return margin
	case metatrader5.AccountMarginInitial, metatrader5.AccountMarginMaintenance,
		metatrader5.AccountAssets, metatrader5.AccountLiabilities,
		metatrader5.AccountCommissionBlocked:
		return 0
	}
	self.setError(metatrader5.ErrInvalidParameter)
	return 0
}

func (self *Virtual) AccountInfoInteger(property metatrader5.EnumAccountInfoInteger) Long {
	switch property {
	case metatrader5.AccountLogin:
		return self.config.Login
	case metatrader5.AccountCurrencyDigits:
		return Long(self.config.CurrencyDigits)
	case metatrader5.AccountTradeAllowed, metatrader5.AccountTradeExpert:
		return 1
	case metatrader5.AccountLimitOrders:
		return Long(self.config.LimitOrders)
	case metatrader5.AccountFifoClose:
		if self.config.FifoClose {
			return 1
		}
		return 0
	case metatrader5.AccountLeverage:
		return self.config.Leverage
	case metatrader5.AccountMarginSoMode:
		return Long(self.config.StopoutMode)
	case metatrader5.AccountTradeMode:
		return Long(self.config.TradeMode)
	case metatrader5.AccountMarginMode:
		return Long(self.config.MarginMode)
	}
	self.setError(metatrader5.ErrInvalidParameter)
	return 0
}

func (self *Virtual) AccountInfoString(property metatrader5.EnumAccountInfoString) string {
	switch property {
	case metatrader5.AccountName:
		return self.config.Name
	case metatrader5.AccountServer:
		return self.config.Server
	case metatrader5.AccountCompany:
		return self.config.Company
	case metatrader5.AccountCurrency:
		return self.config.Currency
	}
	self.setError(metatrader5.ErrInvalidParameter)
	return ""
}
