package expert_test

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"testing"
	"time"
	"unsafe"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/expert"
	"orion.io/tools/metabox/pkg/market/providers/mt5"
	"orion.io/tools/metabox/pkg/market/providers/mt5/direct"
	"orion.io/tools/metabox/pkg/market/providers/mt5/proxy"
	"orion.io/tools/metabox/pkg/market/providers/mt5/remote"
	"orion.io/tools/metabox/pkg/market/providers/mt5/terminal"
	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
)

type fakeTerminal struct {
	mt5.APIStub
	lastError types.Int
	doubles   int
	orders    int
}

type tickHandler struct {
	expert.NilHandler
	api     *proxy.Proxy
	ticks   int
	reason  types.Int
	balance types.Double
	request types.MqlTradeRequest
	result  types.MqlTradeResult
	err     error
}

type loopEndpoint struct {
	api        *proxy.Proxy
	events     [][]byte
	next       int
	replies    int
	kinds      int
	receiveErr error
	replyErr   error
}

const (
	SessionTicks  = 25
	SessionReason = 3
	SessionInit   = 7
)

var (
	_ mt5.API         = &fakeTerminal{}
	_ mt5.Handler     = &tickHandler{}
	_ expert.Binder   = &tickHandler{}
	_ expert.Endpoint = &loopEndpoint{}
	_ expert.Endpoint = &remote.Server{}
)

var comments = [...]string{"alpha", "beta", "gamma"}

func makeEvent(function proxy.Function) []byte {
	writer := proxy.NewWriter(proxy.MinCapacity, 4)
	if function == proxy.FunctionOnDeinit {
		pointer := writer.Begin(function, 0, 0, int(unsafe.Sizeof(proxy.OnDeinitMessage{})))
		(*proxy.OnDeinitMessage)(pointer).Reason = SessionReason
	} else {
		writer.Begin(function, 0, 0, 0)
	}
	writer.End()
	return slices.Clone(writer.Finish(proxy.KindEvent))
}

func makeSession(ticks int, tail ...[]byte) [][]byte {
	result := [][]byte{makeEvent(proxy.FunctionOnInit)}
	result = append(result, slices.Repeat([][]byte{makeEvent(proxy.FunctionOnTick)}, ticks)...)
	return append(result, tail...)
}

func makeLoopback(t *testing.T) (*fakeTerminal, *tickHandler, *expert.Expert, *proxy.Proxy) {
	target, handler := &fakeTerminal{}, &tickHandler{}
	emulator, err := terminal.New(target, nil, proxy.DefaultConfig())
	require.NoError(t, err)
	api, err := proxy.New(proxy.DefaultConfig(), emulator)
	require.NoError(t, err)
	instance, err := expert.New(handler)
	require.NoError(t, err)
	return target, handler, instance, api
}

func runSession(t *testing.T, emulator *terminal.Terminal) {
	require.Equal(t, types.Int(SessionInit), emulator.OnInit())
	for range SessionTicks {
		emulator.OnTick()
	}
	emulator.OnDeinit(SessionReason)
	require.NoError(t, emulator.Err())
	require.Equal(t, types.Int(0), emulator.Status())
}

func checkSession(t *testing.T, target *fakeTerminal, handler *tickHandler,
	instance *expert.Expert) {
	require.NoError(t, handler.err)
	require.NoError(t, handler.api.Err())
	require.True(t, instance.Finished())
	require.Equal(t, SessionTicks, handler.ticks)
	require.Equal(t, types.Int(SessionReason), handler.reason)
	require.Equal(t, 3*SessionTicks, target.doubles)
	require.Equal(t, SessionTicks, target.orders)
	require.Equal(t, uint64(3*SessionTicks), handler.api.Exchanges())
	require.Equal(t, types.Double(10000+3*SessionTicks-2), handler.balance)
}

func TestExpert_Allocations(t *testing.T) {
	_, handler, instance, api := makeLoopback(t)
	endpoint := &loopEndpoint{api: api, events: makeSession(1000)}
	require.NoError(t, instance.Attach(api))
	require.NoError(t, instance.Step(endpoint))
	var failure error
	allocations := testing.AllocsPerRun(200, func() {
		if err := instance.Step(endpoint); err != nil {
			failure = err
		}
	})
	require.Zero(t, allocations)
	require.NoError(t, failure)
	require.NoError(t, handler.err)
	require.NoError(t, api.Err())
	require.Equal(t, endpoint.next, endpoint.kinds)
}

func TestExpert_Direct(t *testing.T) {
	target, handler := &fakeTerminal{}, &tickHandler{}
	instance, err := expert.New(handler)
	require.NoError(t, err)
	entry, err := direct.New(proxy.DefaultConfig())
	require.NoError(t, err)
	defer entry.Free()
	require.NoError(t, instance.Attach(entry.Proxy()))
	require.Same(t, entry.Proxy(), instance.API())
	link, err := terminal.NewDirectLink(entry)
	require.NoError(t, err)
	emulator, err := terminal.New(target, link, proxy.DefaultConfig())
	require.NoError(t, err)
	runSession(t, emulator)
	require.False(t, entry.Running())
	checkSession(t, target, handler, instance)
}

func TestExpert_EndOfStream(t *testing.T) {
	target, handler, instance, api := makeLoopback(t)
	endpoint := &loopEndpoint{api: api, events: makeSession(SessionTicks)}
	require.NoError(t, instance.Run(endpoint))
	require.False(t, instance.Finished())
	require.NoError(t, handler.err)
	require.Equal(t, SessionTicks, target.orders)
	require.Equal(t, uint64(SessionTicks+1), instance.Events())
	require.Equal(t, SessionTicks+1, endpoint.kinds)
}

func TestExpert_Errors(t *testing.T) {
	{
		instance, err := expert.New(nil)
		require.Error(t, err)
		require.Nil(t, instance)
	}
	{
		_, _, instance, api := makeLoopback(t)
		endpoint := &loopEndpoint{api: api, events: makeSession(1)}
		require.Error(t, instance.Run(nil))
		require.Error(t, instance.Step(endpoint))
		require.Error(t, instance.Attach(nil))
		require.Error(t, instance.Run(&loopEndpoint{}))
		require.NoError(t, instance.Attach(api))
		require.Error(t, instance.Step(nil))
		require.NoError(t, instance.Step(endpoint))
	}
	{
		_, _, instance, api := makeLoopback(t)
		failure := errors.New("link is broken")
		endpoint := &loopEndpoint{api: api, events: makeSession(1), receiveErr: failure}
		err := instance.Run(endpoint)
		require.ErrorIs(t, err, failure)
		require.Contains(t, err.Error(), "failed to receive event")
	}
	{
		_, _, instance, api := makeLoopback(t)
		failure := errors.New("terminal is gone")
		endpoint := &loopEndpoint{api: api, events: makeSession(1), replyErr: failure}
		err := instance.Run(endpoint)
		require.ErrorIs(t, err, failure)
		require.Contains(t, err.Error(), "failed to reply to event 1")
	}
	{
		target, _, instance, api := makeLoopback(t)
		endpoint := &loopEndpoint{api: api, events: makeSession(2, makeEvent(999),
			makeEvent(proxy.FunctionOnTick))}
		err := instance.Run(endpoint)
		require.ErrorContains(t, err, "failed to handle event 4")
		require.ErrorContains(t, err, "unexpected event '999'")
		require.Equal(t, 4, endpoint.kinds)
		require.Equal(t, 2, target.orders)
	}
}

func TestExpert_Loopback(t *testing.T) {
	target, handler, instance, api := makeLoopback(t)
	endpoint := &loopEndpoint{api: api, events: makeSession(SessionTicks,
		makeEvent(proxy.FunctionOnDeinit), makeEvent(proxy.FunctionOnTick))}
	require.NoError(t, instance.Run(endpoint))
	require.Same(t, api, instance.API())
	require.Equal(t, uint64(SessionTicks+2), instance.Events())
	require.Equal(t, SessionTicks+2, endpoint.next)
	require.Equal(t, SessionTicks+2, endpoint.kinds)
	checkSession(t, target, handler, instance)
	require.NoError(t, instance.Run(endpoint))
	require.Equal(t, uint64(1), instance.Events())
	require.False(t, instance.Finished())
}

func TestExpert_Remote(t *testing.T) {
	link, err := terminal.DialRemote("127.0.0.1:0", "127.0.0.1:1", 5*time.Second)
	require.NoError(t, err)
	defer func() { require.NoError(t, link.Close()) }()
	config := remote.DefaultConfig()
	config.Listen, config.Terminal = "127.0.0.1:0", link.Address().String()
	server, err := remote.Listen(config)
	require.NoError(t, err)
	defer func() { require.NoError(t, server.Close()) }()
	link.SetServer(server.Address())
	target, handler := &fakeTerminal{}, &tickHandler{}
	instance, err := expert.New(handler)
	require.NoError(t, err)
	served := make(chan error, 1)
	go func() {
		served <- instance.Run(server)
	}()
	emulator, err := terminal.New(target, link, config.Proxy)
	require.NoError(t, err)
	runSession(t, emulator)
	select {
	case err = <-served:
		require.NoError(t, err)
	case <-time.After(5 * time.Second):
		require.FailNow(t, "expert did not finish after OnDeinit")
	}
	require.Equal(t, uint64(SessionTicks+2), instance.Events())
	checkSession(t, target, handler, instance)
}

func TestNilHandler_Methods(t *testing.T) {
	handler := &expert.NilHandler{}
	require.Nil(t, handler.API)
	api := &fakeTerminal{}
	handler.Bind(api)
	require.Same(t, api, handler.API)
	require.Equal(t, types.Int(types.InitSucceeded), handler.OnInit())
	require.Equal(t, types.Int(types.InitSucceeded), handler.OnTesterInit())
	require.Equal(t, types.Int(5), handler.OnCalculateArray(5, 2, 0, nil))
	require.Equal(t, types.Int(9), handler.OnCalculate(9, 3, nil, nil, nil, nil, nil, nil, nil,
		nil))
	require.Zero(t, handler.OnTester())
	handler.OnDeinit(1)
	handler.OnStart()
	handler.OnTick()
	handler.OnTimer()
	handler.OnChartEvent(1, 2, 3, "chart")
	handler.OnBookEvent("EURUSD")
	handler.OnTrade()
	handler.OnTradeTransaction(&types.MqlTradeTransaction{}, &types.MqlTradeRequest{},
		&types.MqlTradeResult{})
	handler.OnTesterPass()
	handler.OnTesterDeinit()
}

func (self *fakeTerminal) GetLastError() types.Int {
	return self.lastError
}

func (self *fakeTerminal) AccountInfoDouble(property types.EnumAccountInfoDouble) types.Double {
	self.doubles, self.lastError = self.doubles+1, 0
	if property == types.AccountBalance {
		return types.Double(10000 + self.doubles)
	}
	return types.Double(property)*1000 + 0.25
}

func (self *fakeTerminal) OrderSend(request *types.MqlTradeRequest,
	result *types.MqlTradeResult) bool {
	if self.orders++; request.Volume > 1 {
		self.lastError = types.Int(types.ErrTradeSendFailed)
		*result = types.MqlTradeResult{Retcode: types.Uint(types.TradeRetcodeInvalidVolume),
			Comment: "invalid volume"}
		return false
	}
	self.lastError = 0
	*result = types.MqlTradeResult{Retcode: types.Uint(types.TradeRetcodeDone),
		Deal: 2000 + request.Magic, Order: 1000 + request.Magic, Volume: request.Volume,
		Price: request.Price + 0.5, Bid: request.Price, Ask: request.Price + 1,
		Comment: comments[request.Magic%3], RequestId: types.Uint(request.Magic),
		RetcodeExternal: -types.Int(request.Magic)}
	return true
}

func (self *tickHandler) Bind(api mt5.API) {
	self.NilHandler.Bind(api)
	self.api, _ = api.(*proxy.Proxy)
}

func (self *tickHandler) OnInit() types.Int {
	return SessionInit
}

func (self *tickHandler) OnDeinit(reason types.Int) {
	self.reason = reason
}

func (self *tickHandler) OnTick() {
	self.ticks++
	exchanges, magic := self.api.Exchanges(), types.Ulong(self.ticks)
	self.balance = self.AccountInfoDouble(types.AccountBalance)
	equity := self.api.DeferAccountInfoDouble(types.AccountEquity)
	margin := self.api.DeferAccountInfoDouble(types.AccountMargin)
	self.check(!equity.Ready() && !margin.Ready(), "ready deferred calls")
	if value, err := margin.Get(); err != nil || value != types.Double(types.AccountMargin)*1000+0.25 {
		self.check(false, "AccountMargin")
	} else if value, err = equity.Get(); err != nil ||
		value != types.Double(types.AccountEquity)*1000+0.25 {
		self.check(false, "AccountEquity")
	}
	self.request = types.MqlTradeRequest{Action: types.TradeActionDeal, Magic: magic,
		Symbol: "EURUSD", Volume: 0.1, Price: types.Double(self.ticks), Type: types.OrderTypeBuy,
		Comment: "tick"}
	if self.ticks%2 == 0 {
		self.request.Volume = 5
	}
	if sent := self.OrderSend(&self.request, &self.result); self.ticks%2 == 0 {
		self.check(!sent, "OrderSend success")
		self.check(self.result.Retcode == types.Uint(types.TradeRetcodeInvalidVolume), "Retcode")
		self.check(self.result.Comment == "invalid volume", "Comment")
		self.check(self.GetLastError() == types.Int(types.ErrTradeSendFailed), "GetLastError")
	} else {
		self.check(sent, "OrderSend failure")
		self.check(self.result.Retcode == types.Uint(types.TradeRetcodeDone), "Retcode")
		self.check(self.result.Order == 1000+magic && self.result.Deal == 2000+magic, "ticket")
		self.check(self.result.Volume == 0.1 && self.result.Price == self.request.Price+0.5, "price")
		self.check(self.result.Bid == self.request.Price &&
			self.result.Ask == self.request.Price+1, "quote")
		self.check(self.result.Comment == comments[magic%3], "Comment")
		self.check(self.result.RequestId == types.Uint(magic), "RequestId")
		self.check(self.result.RetcodeExternal == -types.Int(magic), "RetcodeExternal")
		self.check(self.GetLastError() == 0, "GetLastError")
	}
	self.check(self.api.Exchanges()-exchanges == 3, "number of exchanges")
}

func (self *tickHandler) check(ok bool, name string) {
	if !ok && self.err == nil {
		self.err = fmt.Errorf("tick %v: unexpected %v", self.ticks, name)
	}
}

func (self *loopEndpoint) Proxy() *proxy.Proxy {
	return self.api
}

func (self *loopEndpoint) Receive() ([]byte, error) {
	if self.receiveErr != nil {
		return nil, self.receiveErr
	} else if self.next == len(self.events) {
		return nil, io.EOF
	}
	self.next++
	return self.events[self.next-1], nil
}

func (self *loopEndpoint) Reply(packet []byte) error {
	if self.replies++; self.replyErr != nil {
		return self.replyErr
	} else if (*proxy.Header)(unsafe.Pointer(&packet[0])).Kind == proxy.KindDone {
		self.kinds++
	}
	return nil
}
