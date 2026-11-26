package proxy

import (
	"fmt"
	"unsafe"
)

type OnDeinitMessage struct {
	Reason Int
	_      [4]byte
}

type OnChartEventMessage struct {
	Lparam Long
	Dparam Double
	Sparam Text
	Event  Int
	_      [4]byte
}

type OnBookEventMessage struct {
	Symbol Text
}

type OnTradeTransactionMessage struct {
	Request TradeRequest
	Trans   TradeTransaction
	Result  TradeResult
}

const (
	FunctionOnInit             Function = 10
	FunctionOnDeinit           Function = 11
	FunctionOnStart            Function = 12
	FunctionOnTick             Function = 13
	FunctionOnTimer            Function = 14
	FunctionOnChartEvent       Function = 15
	FunctionOnBookEvent        Function = 16
	FunctionOnTrade            Function = 17
	FunctionOnTradeTransaction Function = 18
	FunctionOnTester           Function = 19
	FunctionOnTesterInit       Function = 20
	FunctionOnTesterPass       Function = 21
	FunctionOnTesterDeinit     Function = 22
)

func (self *Proxy) dispatch(index int) (Return, error) {
	switch function := self.events.Record(index).Function; function {
	case FunctionOnInit:
		return self.onInit(index)
	case FunctionOnDeinit:
		return self.onDeinit(index)
	case FunctionOnStart:
		return self.onStart(index)
	case FunctionOnTick:
		return self.onTick(index)
	case FunctionOnTimer:
		return self.onTimer(index)
	case FunctionOnChartEvent:
		return self.onChartEvent(index)
	case FunctionOnBookEvent:
		return self.onBookEvent(index)
	case FunctionOnTrade:
		return self.onTrade(index)
	case FunctionOnTradeTransaction:
		return self.onTradeTransaction(index)
	case FunctionOnTester:
		return self.onTester(index)
	case FunctionOnTesterInit:
		return self.onTesterInit(index)
	case FunctionOnTesterPass:
		return self.onTesterPass(index)
	case FunctionOnTesterDeinit:
		return self.onTesterDeinit(index)
	default:
		return Return{}, fmt.Errorf("unexpected event '%v'", function)
	}
}

func (self *Proxy) onInit(index int) (Return, error) {
	return Return{Integer: Long(self.handler.OnInit())}, nil
}

func (self *Proxy) onDeinit(index int) (Return, error) {
	pointer, err := self.events.Fixed(index, int(unsafe.Sizeof(OnDeinitMessage{})))
	if err != nil {
		return Return{}, fmt.Errorf("failed to read OnDeinit message: %w", err)
	}
	message := (*OnDeinitMessage)(pointer)
	self.handler.OnDeinit(message.Reason)
	return Return{}, nil
}

func (self *Proxy) onStart(index int) (Return, error) {
	self.handler.OnStart()
	return Return{}, nil
}

func (self *Proxy) onTick(index int) (Return, error) {
	self.handler.OnTick()
	return Return{}, nil
}

func (self *Proxy) onTimer(index int) (Return, error) {
	self.handler.OnTimer()
	return Return{}, nil
}

func (self *Proxy) onChartEvent(index int) (Return, error) {
	pointer, err := self.events.Fixed(index, int(unsafe.Sizeof(OnChartEventMessage{})))
	if err != nil {
		return Return{}, fmt.Errorf("failed to read OnChartEvent message: %w", err)
	}
	message := (*OnChartEventMessage)(pointer)
	var sparam string
	if sparam, err = self.events.String(index, message.Sparam); err != nil {
		return Return{}, fmt.Errorf("failed to read OnChartEvent sparam: %w", err)
	}
	self.handler.OnChartEvent(message.Event, message.Lparam, message.Dparam, sparam)
	return Return{}, nil
}

func (self *Proxy) onBookEvent(index int) (Return, error) {
	pointer, err := self.events.Fixed(index, int(unsafe.Sizeof(OnBookEventMessage{})))
	if err != nil {
		return Return{}, fmt.Errorf("failed to read OnBookEvent message: %w", err)
	}
	message := (*OnBookEventMessage)(pointer)
	var symbol string
	if symbol, err = self.events.String(index, message.Symbol); err != nil {
		return Return{}, fmt.Errorf("failed to read OnBookEvent symbol: %w", err)
	}
	self.handler.OnBookEvent(symbol)
	return Return{}, nil
}

func (self *Proxy) onTrade(index int) (Return, error) {
	self.handler.OnTrade()
	return Return{}, nil
}

func (self *Proxy) onTradeTransaction(index int) (Return, error) {
	pointer, err := self.events.Fixed(index, int(unsafe.Sizeof(OnTradeTransactionMessage{})))
	if err != nil {
		return Return{}, fmt.Errorf("failed to read OnTradeTransaction message: %w", err)
	}
	message := (*OnTradeTransactionMessage)(pointer)
	if err = message.Trans.Load(self.events, index, &self.transaction); err != nil {
		return Return{}, fmt.Errorf("failed to read OnTradeTransaction trans: %w", err)
	}
	if err = message.Request.Load(self.events, index, &self.request); err != nil {
		return Return{}, fmt.Errorf("failed to read OnTradeTransaction request: %w", err)
	}
	if err = message.Result.Load(self.events, index, &self.result); err != nil {
		return Return{}, fmt.Errorf("failed to read OnTradeTransaction result: %w", err)
	}
	self.handler.OnTradeTransaction(&self.transaction, &self.request, &self.result)
	return Return{}, nil
}

func (self *Proxy) onTester(index int) (Return, error) {
	return Return{Real: self.handler.OnTester()}, nil
}

func (self *Proxy) onTesterInit(index int) (Return, error) {
	return Return{Integer: Long(self.handler.OnTesterInit())}, nil
}

func (self *Proxy) onTesterPass(index int) (Return, error) {
	self.handler.OnTesterPass()
	return Return{}, nil
}

func (self *Proxy) onTesterDeinit(index int) (Return, error) {
	self.handler.OnTesterDeinit()
	return Return{}, nil
}
