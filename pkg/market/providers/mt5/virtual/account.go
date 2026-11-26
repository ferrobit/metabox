package virtual

import "orion.io/tools/metabox/pkg/market/providers/mt5/types"

var _ types.Account = &Virtual{}

func (self *Virtual) AccountInfoDouble(property types.EnumAccountInfoDouble) Double {
	switch property {
	case types.AccountBalance:
		return self.balance
	case types.AccountCredit:
		return self.credit
	case types.AccountProfit:
		return self.floating()
	case types.AccountEquity:
		return self.equity()
	case types.AccountMarginSoCall:
		return self.config.MarginCall
	case types.AccountMarginSoSo:
		return self.config.StopOut
	case types.AccountMargin, types.AccountMarginFree, types.AccountMarginLevel:
		margin, _ := self.accountMargin(nil)
		equity := self.equity()
		switch property {
		case types.AccountMarginFree:
			return equity - margin
		case types.AccountMarginLevel:
			return self.level(equity, margin)
		}
		return margin
	case types.AccountMarginInitial, types.AccountMarginMaintenance,
		types.AccountAssets, types.AccountLiabilities,
		types.AccountCommissionBlocked:
		return 0
	}
	self.setError(types.ErrInvalidParameter)
	return 0
}

func (self *Virtual) AccountInfoInteger(property types.EnumAccountInfoInteger) Long {
	switch property {
	case types.AccountLogin:
		return self.config.Login
	case types.AccountCurrencyDigits:
		return Long(self.config.CurrencyDigits)
	case types.AccountTradeAllowed, types.AccountTradeExpert:
		return 1
	case types.AccountLimitOrders:
		return Long(self.config.LimitOrders)
	case types.AccountFifoClose:
		if self.config.FifoClose {
			return 1
		}
		return 0
	case types.AccountLeverage:
		return self.config.Leverage
	case types.AccountMarginSoMode:
		return Long(self.config.StopoutMode)
	case types.AccountTradeMode:
		return Long(self.config.TradeMode)
	case types.AccountMarginMode:
		return Long(self.config.MarginMode)
	}
	self.setError(types.ErrInvalidParameter)
	return 0
}

func (self *Virtual) AccountInfoString(property types.EnumAccountInfoString) string {
	switch property {
	case types.AccountName:
		return self.config.Name
	case types.AccountServer:
		return self.config.Server
	case types.AccountCompany:
		return self.config.Company
	case types.AccountCurrency:
		return self.config.Currency
	}
	self.setError(types.ErrInvalidParameter)
	return ""
}
