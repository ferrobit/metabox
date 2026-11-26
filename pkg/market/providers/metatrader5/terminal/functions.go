package terminal

import (
	"fmt"

	"orion.io/tools/metabox/pkg/market/providers/metatrader5/proxy"
)

func (self *Terminal) call(index int) error {
	switch record := self.inbox.Record(index); record.Function {
	case proxy.FunctionOrderCalcMargin:
		return self.orderCalcMargin(index, record.Sequence)
	case proxy.FunctionOrderCalcProfit:
		return self.orderCalcProfit(index, record.Sequence)
	case proxy.FunctionOrderCheck:
		return self.orderCheck(index, record.Sequence)
	case proxy.FunctionOrderSend:
		return self.orderSend(index, record.Sequence)
	case proxy.FunctionOrderSendAsync:
		return self.orderSendAsync(index, record.Sequence)
	case proxy.FunctionOrdersTotal:
		return self.ordersTotal(index, record.Sequence)
	case proxy.FunctionOrderGetTicket:
		return self.orderGetTicket(index, record.Sequence)
	case proxy.FunctionOrderSelect:
		return self.orderSelect(index, record.Sequence)
	case proxy.FunctionOrderGetInteger:
		return self.orderGetInteger(index, record.Sequence)
	case proxy.FunctionOrderGetIntegerValue:
		return self.orderGetIntegerValue(index, record.Sequence)
	case proxy.FunctionOrderGetDouble:
		return self.orderGetDouble(index, record.Sequence)
	case proxy.FunctionOrderGetDoubleValue:
		return self.orderGetDoubleValue(index, record.Sequence)
	case proxy.FunctionOrderGetString:
		return self.orderGetString(index, record.Sequence)
	case proxy.FunctionOrderGetStringValue:
		return self.orderGetStringValue(index, record.Sequence)
	case proxy.FunctionPositionsTotal:
		return self.positionsTotal(index, record.Sequence)
	case proxy.FunctionPositionGetSymbol:
		return self.positionGetSymbol(index, record.Sequence)
	case proxy.FunctionPositionGetTicket:
		return self.positionGetTicket(index, record.Sequence)
	case proxy.FunctionPositionSelect:
		return self.positionSelect(index, record.Sequence)
	case proxy.FunctionPositionSelectByTicket:
		return self.positionSelectByTicket(index, record.Sequence)
	case proxy.FunctionPositionGetInteger:
		return self.positionGetInteger(index, record.Sequence)
	case proxy.FunctionPositionGetIntegerValue:
		return self.positionGetIntegerValue(index, record.Sequence)
	case proxy.FunctionPositionGetDouble:
		return self.positionGetDouble(index, record.Sequence)
	case proxy.FunctionPositionGetDoubleValue:
		return self.positionGetDoubleValue(index, record.Sequence)
	case proxy.FunctionPositionGetString:
		return self.positionGetString(index, record.Sequence)
	case proxy.FunctionPositionGetStringValue:
		return self.positionGetStringValue(index, record.Sequence)
	case proxy.FunctionHistorySelect:
		return self.historySelect(index, record.Sequence)
	case proxy.FunctionHistorySelectByPosition:
		return self.historySelectByPosition(index, record.Sequence)
	case proxy.FunctionHistoryOrderSelect:
		return self.historyOrderSelect(index, record.Sequence)
	case proxy.FunctionHistoryDealSelect:
		return self.historyDealSelect(index, record.Sequence)
	case proxy.FunctionHistoryOrdersTotal:
		return self.historyOrdersTotal(index, record.Sequence)
	case proxy.FunctionHistoryOrderGetTicket:
		return self.historyOrderGetTicket(index, record.Sequence)
	case proxy.FunctionHistoryDealsTotal:
		return self.historyDealsTotal(index, record.Sequence)
	case proxy.FunctionHistoryDealGetTicket:
		return self.historyDealGetTicket(index, record.Sequence)
	case proxy.FunctionHistoryOrderGetInteger:
		return self.historyOrderGetInteger(index, record.Sequence)
	case proxy.FunctionHistoryOrderGetIntegerValue:
		return self.historyOrderGetIntegerValue(index, record.Sequence)
	case proxy.FunctionHistoryOrderGetDouble:
		return self.historyOrderGetDouble(index, record.Sequence)
	case proxy.FunctionHistoryOrderGetDoubleValue:
		return self.historyOrderGetDoubleValue(index, record.Sequence)
	case proxy.FunctionHistoryOrderGetString:
		return self.historyOrderGetString(index, record.Sequence)
	case proxy.FunctionHistoryOrderGetStringValue:
		return self.historyOrderGetStringValue(index, record.Sequence)
	case proxy.FunctionHistoryDealGetInteger:
		return self.historyDealGetInteger(index, record.Sequence)
	case proxy.FunctionHistoryDealGetIntegerValue:
		return self.historyDealGetIntegerValue(index, record.Sequence)
	case proxy.FunctionHistoryDealGetDouble:
		return self.historyDealGetDouble(index, record.Sequence)
	case proxy.FunctionHistoryDealGetDoubleValue:
		return self.historyDealGetDoubleValue(index, record.Sequence)
	case proxy.FunctionHistoryDealGetString:
		return self.historyDealGetString(index, record.Sequence)
	case proxy.FunctionHistoryDealGetStringValue:
		return self.historyDealGetStringValue(index, record.Sequence)
	case proxy.FunctionAccountInfoDouble:
		return self.accountInfoDouble(index, record.Sequence)
	case proxy.FunctionAccountInfoInteger:
		return self.accountInfoInteger(index, record.Sequence)
	case proxy.FunctionAccountInfoString:
		return self.accountInfoString(index, record.Sequence)
	case proxy.FunctionResetLastError:
		return self.resetLastError(index, record.Sequence)
	case proxy.FunctionSetUserError:
		return self.setUserError(index, record.Sequence)
	default:
		return fmt.Errorf("unexpected function '%v'", record.Function)
	}
}
