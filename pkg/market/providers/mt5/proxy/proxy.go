package proxy

import (
	"errors"
	"fmt"
	"unsafe"

	"orion.io/tools/metabox/pkg/market/providers/mt5"
	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
	"orion.io/tools/metabox/pkg/utils"
)

type Transport interface {
	Exchange(packet []byte) ([]byte, error)
}

type Config struct {
	Capacity int
	Records  int
	Strings  int
	Block    int
	Blocks   int
}

type Deferred struct {
	proxy    *Proxy
	batch    uint64
	sequence uint32
	function Function
}

type Proxy struct {
	mt5.APIStub
	transport   Transport
	handler     mt5.Handler
	calls       *Writer
	results     *Reader
	events      *Reader
	pool        *utils.Pool
	batch       uint64
	received    uint64
	exchanges   uint64
	chunk       Uint
	lastError   Int
	err         error
	transaction MqlTradeTransaction
	request     MqlTradeRequest
	result      MqlTradeResult
}

const MinCapacity = HeaderSize + RecordSize + 1024

var _ mt5.API = &Proxy{}

func DefaultConfig() Config {
	return Config{Capacity: 1 << 20, Records: 4096, Strings: 1024, Block: 64 << 10, Blocks: 16}
}

func New(config Config, transport Transport) (*Proxy, error) {
	if config.Capacity < MinCapacity || config.Capacity%Alignment != 0 {
		return nil, fmt.Errorf("invalid capacity (%v)", config.Capacity)
	} else if config.Records < 1 {
		return nil, fmt.Errorf("invalid number of records (%v)", config.Records)
	} else if transport == nil {
		return nil, errors.New("unexpected <nil> transport")
	}
	pool, err := utils.NewPool(config.Block, config.Blocks)
	if err != nil {
		return nil, fmt.Errorf("failed to create memory pool: %w", err)
	}
	return &Proxy{transport: transport, calls: NewWriter(config.Capacity, config.Records),
		results: NewReader(config.Capacity, config.Records, pool),
		events:  NewReader(config.Capacity, config.Records, pool), pool: pool, batch: 1,
		chunk: ticksChunk(config.Capacity)}, nil
}

func (self *Proxy) SetHandler(handler mt5.Handler) {
	self.handler = handler
}

func (self *Proxy) Err() error {
	return self.err
}

func (self *Proxy) Exchanges() uint64 {
	return self.exchanges
}

func (self *Proxy) Memory() utils.Stats {
	return self.pool.Stats()
}

func (self *Proxy) Free() {
	self.pool.Free()
}

func (self *Proxy) Pending() uint32 {
	return self.calls.Count()
}

func (self *Proxy) Flush() error {
	if self.calls.Empty() {
		return nil
	}
	return self.flush()
}

func (self *Proxy) Handle(packet []byte) ([]byte, error) {
	if self.handler == nil {
		return nil, errors.New("unexpected <nil> handler")
	}
	self.pool.Free() // NOTE: Strings from the previous event become invalid here.
	if err := self.events.Load(packet); err != nil {
		return nil, fmt.Errorf("failed to load event packet: %w", err)
	} else if kind := self.events.Kind(); kind != KindEvent {
		return nil, fmt.Errorf("unexpected packet kind '%v'", kind)
	}
	var result Return
	var status Int
	var err error
	for index := range self.events.Count() {
		if result, err = self.dispatch(index); err != nil {
			status, err = Int(types.ErrInternalError), self.fail(err)
			break
		}
	}
	return self.done(result, status), err
}

func (self *Proxy) GetLastError() Int {
	if !self.calls.Empty() {
		_ = self.flush()
	}
	return self.lastError
}

func (self *Proxy) begin(function Function, fixed, dynamic int) (unsafe.Pointer, Deferred) {
	if !self.calls.Fits(fixed, dynamic) && !self.calls.Empty() {
		_ = self.flush()
	}
	if !self.calls.Fits(fixed, dynamic) {
		_ = self.fail(fmt.Errorf("call '%v' does not fit into the call buffer (%v)", function,
			RecordSize+fixed+dynamic))
		return nil, Deferred{proxy: self}
	}
	sequence := self.calls.Count()
	return self.calls.Begin(function, sequence, 0, fixed),
		Deferred{proxy: self, batch: self.batch, sequence: sequence, function: function}
}

func (self *Proxy) flush() error {
	batch, count := self.batch, self.calls.Count()
	packet := self.calls.Finish(KindCalls)
	self.calls.Reset()
	self.batch, self.exchanges = self.batch+1, self.exchanges+1
	if response, err := self.transport.Exchange(packet); err != nil {
		return self.fail(fmt.Errorf("failed to exchange batch %v: %w", batch, err))
	} else if err = self.results.Load(response); err != nil {
		return self.fail(fmt.Errorf("failed to load results of batch %v: %w", batch, err))
	} else if kind := self.results.Kind(); kind != KindResults {
		return self.fail(fmt.Errorf("unexpected packet kind '%v' for batch %v", kind, batch))
	} else if self.results.Count() != int(count) {
		return self.fail(fmt.Errorf("unexpected number of results (%v) for batch %v",
			self.results.Count(), batch))
	}
	self.received = batch
	if count != 0 {
		self.lastError = self.results.Record(int(count) - 1).Status
	}
	return nil
}

func (self *Proxy) done(result Return, status Int) []byte {
	size := int(unsafe.Sizeof(Return{}))
	if !self.calls.Fits(size, 0) {
		_ = self.flush()
	}
	*(*Return)(self.calls.Begin(FunctionReturn, self.calls.Count(), status, size)) = result
	self.calls.End()
	packet := self.calls.Finish(KindDone)
	self.calls.Reset()
	self.batch++
	return packet
}

func (self *Proxy) fail(err error) error {
	self.err, self.lastError = err, Int(types.ErrInternalError)
	return err
}

func (self *Proxy) check(err error) {
	if err != nil {
		_ = self.fail(err)
	}
}

func (self Deferred) Ready() bool {
	return self.batch != 0 && self.batch == self.proxy.received
}

func (self Deferred) fixed(size int) (unsafe.Pointer, error) {
	proxy := self.proxy
	switch self.batch {
	case 0:
		return nil, fmt.Errorf("failed to defer call: %w", proxy.err)
	case proxy.batch:
		if err := proxy.flush(); err != nil {
			return nil, err
		}
	}
	if self.batch != proxy.received {
		return nil, fmt.Errorf("result of batch %v is no longer available", self.batch)
	} else if record := proxy.results.Record(int(self.sequence)); record.Function != self.function ||
		record.Sequence != self.sequence {
		return nil, fmt.Errorf("unexpected result '%v' (%v) for call '%v' (%v)", record.Function,
			record.Sequence, self.function, self.sequence)
	}
	return proxy.results.Fixed(int(self.sequence), size)
}

func (self Deferred) text(text Text) (string, error) {
	return self.proxy.results.String(int(self.sequence), text)
}
