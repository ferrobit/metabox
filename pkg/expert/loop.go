package expert

import (
	"errors"
	"fmt"
	"io"
	"net"

	"orion.io/tools/metabox/pkg/market/providers/mt5"
	"orion.io/tools/metabox/pkg/market/providers/mt5/proxy"
	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
)

type Endpoint interface {
	Proxy() *proxy.Proxy
	Receive() ([]byte, error)
	Reply(packet []byte) error
}

type Binder interface {
	Bind(api mt5.API)
}

type Expert struct {
	mt5.Handler
	api      *proxy.Proxy
	events   uint64
	finished bool
}

type NilHandler struct {
	mt5.API
}

var (
	_ mt5.Handler = &Expert{}
	_ mt5.Handler = &NilHandler{}
	_ Binder      = &NilHandler{}
)

func New(handler mt5.Handler) (*Expert, error) {
	if handler == nil {
		return nil, errors.New("expert.New failed: unexpected <nil> handler")
	}
	return &Expert{Handler: handler}, nil
}

func (self *Expert) API() *proxy.Proxy {
	return self.api
}

func (self *Expert) Events() uint64 {
	return self.events
}

func (self *Expert) Finished() bool {
	return self.finished
}

func (self *Expert) Attach(api *proxy.Proxy) error {
	if api == nil {
		return errors.New("expert.Attach failed: unexpected <nil> proxy")
	}
	self.api, self.events, self.finished = api, 0, false
	if binder, ok := self.Handler.(Binder); ok {
		binder.Bind(api)
	}
	api.SetHandler(self)
	return nil
}

func (self *Expert) Run(endpoint Endpoint) error {
	if endpoint == nil {
		return errors.New("expert.Run failed: unexpected <nil> endpoint")
	} else if err := self.Attach(endpoint.Proxy()); err != nil {
		return fmt.Errorf("expert.Run failed: %w", err)
	}
	for !self.finished {
		if err := self.step(endpoint); errors.Is(err, io.EOF) || errors.Is(err, net.ErrClosed) {
			return nil
		} else if err != nil {
			return fmt.Errorf("expert.Run failed: %w", err)
		}
	}
	return nil
}

func (self *Expert) Step(endpoint Endpoint) error {
	if endpoint == nil {
		return errors.New("expert.Step failed: unexpected <nil> endpoint")
	} else if self.api == nil {
		return errors.New("expert.Step failed: expert is not attached")
	} else if err := self.step(endpoint); err != nil {
		return fmt.Errorf("expert.Step failed: %w", err)
	}
	return nil
}

func (self *Expert) OnDeinit(reason types.Int) {
	self.Handler.OnDeinit(reason)
	self.finished = true
}

func (self *Expert) step(endpoint Endpoint) error {
	packet, err := endpoint.Receive()
	if err != nil {
		return fmt.Errorf("failed to receive event: %w", err)
	}
	self.events++
	output, failure := self.api.Handle(packet)
	if output != nil {
		if err = endpoint.Reply(output); err != nil {
			return fmt.Errorf("failed to reply to event %v: %w", self.events, err)
		}
	}
	if failure != nil {
		return fmt.Errorf("failed to handle event %v: %w", self.events, failure)
	}
	return nil
}

func (self *NilHandler) Bind(api mt5.API) {
	self.API = api
}

func (self *NilHandler) OnInit() types.Int {
	return types.Int(types.InitSucceeded)
}

func (self *NilHandler) OnDeinit(reason types.Int) {
}

func (self *NilHandler) OnStart() {
}

func (self *NilHandler) OnTick() {
}

func (self *NilHandler) OnCalculateArray(ratesTotal, prevCalculated, begin types.Int,
	data []types.Double) types.Int {
	return ratesTotal
}

func (self *NilHandler) OnCalculate(ratesTotal, prevCalculated types.Int, time []types.Datetime,
	open, high, low, close []types.Double, tickVolume, volume []types.Long,
	spread []types.Int) types.Int {
	return ratesTotal
}

func (self *NilHandler) OnTimer() {
}

func (self *NilHandler) OnChartEvent(event types.Int, lparam types.Long, dparam types.Double,
	sparam string) {
}

func (self *NilHandler) OnBookEvent(symbol string) {
}

func (self *NilHandler) OnTrade() {
}

func (self *NilHandler) OnTradeTransaction(trans *types.MqlTradeTransaction,
	request *types.MqlTradeRequest, result *types.MqlTradeResult) {
}

func (self *NilHandler) OnTester() types.Double {
	return 0
}

func (self *NilHandler) OnTesterInit() types.Int {
	return types.Int(types.InitSucceeded)
}

func (self *NilHandler) OnTesterPass() {
}

func (self *NilHandler) OnTesterDeinit() {
}
