package main

import "C"

import (
	"fmt"
	"os"
	"unsafe"

	"orion.io/tools/metabox/pkg/market/providers/metatrader5"
	"orion.io/tools/metabox/pkg/market/providers/metatrader5/direct"
	"orion.io/tools/metabox/pkg/market/providers/metatrader5/proxy"
)

type expert struct {
	metatrader5.HandlerStub
	api       *proxy.Proxy
	positions Int
}

type bridge struct {
	direct *direct.Direct
	data   []byte
	size   int
	result int
}

type Double = metatrader5.Double
type Int = metatrader5.Int
type Long = metatrader5.Long
type MqlTradeRequest = metatrader5.MqlTradeRequest
type MqlTradeResult = metatrader5.MqlTradeResult
type MqlTradeTransaction = metatrader5.MqlTradeTransaction

var _ metatrader5.Handler = &expert{}

var shared = makeBridge()

//export MetaboxEntry
func MetaboxEntry(data *C.uchar, size, capacity C.int) C.int {
	if shared.direct == nil || data == nil || size < 0 || capacity < size {
		return -1
	}
	shared.data = unsafe.Slice((*byte)(unsafe.Pointer(data)), int(capacity))
	shared.size = int(size)
	shared.enter()
	return C.int(shared.result)
}

func main() {
}

func makeBridge() *bridge {
	result := &bridge{}
	if entry, err := direct.New(proxy.DefaultConfig()); err != nil {
		fmt.Fprintf(os.Stderr, "metabox: failed to create direct entry point: %v\n", err)
	} else {
		entry.Proxy().SetHandler(&expert{api: entry.Proxy()})
		result.direct = entry
	}
	return result
}

func (self *bridge) enter() {
	output, err := self.direct.Entry(self.data[:self.size])
	if err != nil {
		fmt.Fprintf(os.Stderr, "metabox: %v\n", err)
	}
	if output == nil {
		self.result = -1
	} else if len(output) > len(self.data) {
		self.result = -2
	} else {
		self.result = copy(self.data, output)
	}
}

func (self *expert) OnInit() Int {
	return 0
}

func (self *expert) OnDeinit(reason Int) {
}

func (self *expert) OnTick() {
	self.positions = self.api.PositionsTotal()
}

func (self *expert) OnTimer() {
}

func (self *expert) OnTrade() {
}

func (self *expert) OnTradeTransaction(trans *MqlTradeTransaction, request *MqlTradeRequest,
	result *MqlTradeResult) {
}

func (self *expert) OnChartEvent(event Int, lparam Long, dparam Double, sparam string) {
}

func (self *expert) OnBookEvent(symbol string) {
}

func (self *expert) OnTester() Double {
	return self.api.AccountInfoDouble(metatrader5.AccountEquity)
}
