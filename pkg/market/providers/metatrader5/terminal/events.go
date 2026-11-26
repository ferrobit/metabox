package terminal

import (
	"unsafe"

	"orion.io/tools/metabox/pkg/market/providers/metatrader5/proxy"
)

func (self *Terminal) OnInit() Int {
	if pointer := self.begin(proxy.FunctionOnInit, 0, 0); pointer != nil {
		return Int(self.run().Integer)
	}
	return 0
}

func (self *Terminal) OnDeinit(reason Int) {
	if pointer := self.begin(proxy.FunctionOnDeinit, int(unsafe.Sizeof(proxy.OnDeinitMessage{})),
		0); pointer != nil {
		message := (*proxy.OnDeinitMessage)(pointer)
		message.Reason = reason
		self.run()
	}
}

func (self *Terminal) OnStart() {
	if pointer := self.begin(proxy.FunctionOnStart, 0, 0); pointer != nil {
		self.run()
	}
}

func (self *Terminal) OnTick() {
	if pointer := self.begin(proxy.FunctionOnTick, 0, 0); pointer != nil {
		self.run()
	}
}

func (self *Terminal) OnTimer() {
	if pointer := self.begin(proxy.FunctionOnTimer, 0, 0); pointer != nil {
		self.run()
	}
}

func (self *Terminal) OnChartEvent(event Int, lparam Long, dparam Double, sparam string) {
	if pointer := self.begin(proxy.FunctionOnChartEvent,
		int(unsafe.Sizeof(proxy.OnChartEventMessage{})), len(sparam)); pointer != nil {
		message := (*proxy.OnChartEventMessage)(pointer)
		message.Event = event
		message.Lparam = lparam
		message.Dparam = dparam
		self.outbox.Text(&message.Sparam, sparam)
		self.run()
	}
}

func (self *Terminal) OnBookEvent(symbol string) {
	if pointer := self.begin(proxy.FunctionOnBookEvent,
		int(unsafe.Sizeof(proxy.OnBookEventMessage{})), len(symbol)); pointer != nil {
		message := (*proxy.OnBookEventMessage)(pointer)
		self.outbox.Text(&message.Symbol, symbol)
		self.run()
	}
}

func (self *Terminal) OnTrade() {
	if pointer := self.begin(proxy.FunctionOnTrade, 0, 0); pointer != nil {
		self.run()
	}
}

func (self *Terminal) OnTradeTransaction(trans *MqlTradeTransaction, request *MqlTradeRequest,
	result *MqlTradeResult) {
	if pointer := self.begin(proxy.FunctionOnTradeTransaction,
		int(unsafe.Sizeof(proxy.OnTradeTransactionMessage{})),
		proxy.TradeTransactionLength(trans)+proxy.TradeRequestLength(request)+
			proxy.TradeResultLength(result)); pointer != nil {
		message := (*proxy.OnTradeTransactionMessage)(pointer)
		message.Trans.Store(self.outbox, trans)
		message.Request.Store(self.outbox, request)
		message.Result.Store(self.outbox, result)
		self.run()
	}
}

func (self *Terminal) OnTester() Double {
	if pointer := self.begin(proxy.FunctionOnTester, 0, 0); pointer != nil {
		return self.run().Real
	}
	return 0
}

func (self *Terminal) OnTesterInit() Int {
	if pointer := self.begin(proxy.FunctionOnTesterInit, 0, 0); pointer != nil {
		return Int(self.run().Integer)
	}
	return 0
}

func (self *Terminal) OnTesterPass() {
	if pointer := self.begin(proxy.FunctionOnTesterPass, 0, 0); pointer != nil {
		self.run()
	}
}

func (self *Terminal) OnTesterDeinit() {
	if pointer := self.begin(proxy.FunctionOnTesterDeinit, 0, 0); pointer != nil {
		self.run()
	}
}
