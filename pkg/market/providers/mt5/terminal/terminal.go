package terminal

import (
	"errors"
	"fmt"
	"unsafe"

	"orion.io/tools/metabox/pkg/market/providers/mt5"
	"orion.io/tools/metabox/pkg/market/providers/mt5/proxy"
)

type Terminal struct {
	mt5.HandlerStub
	target    mt5.API
	link      proxy.Transport
	inbox     *proxy.Reader
	outbox    *proxy.Writer
	request   MqlTradeRequest
	result    MqlTradeResult
	check     MqlTradeCheckResult
	tick      MqlTick
	history   []MqlTick
	copied    Int
	failure   Int
	real      Double
	integer   Long
	text      string
	status    Int
	events    uint64
	exchanges uint64
	err       error
}

var (
	_ mt5.Handler     = &Terminal{}
	_ proxy.Transport = &Terminal{}
)

func New(target mt5.API, link proxy.Transport, config proxy.Config) (*Terminal, error) {
	if target == nil {
		return nil, errors.New("unexpected <nil> target")
	} else if config.Capacity < proxy.MinCapacity || config.Capacity%proxy.Alignment != 0 {
		return nil, fmt.Errorf("invalid capacity (%v)", config.Capacity)
	} else if config.Records < 1 {
		return nil, fmt.Errorf("invalid number of records (%v)", config.Records)
	}
	strings := proxy.NewStrings(config.Strings)
	return &Terminal{target: target, link: link,
		inbox:  proxy.NewReader(config.Capacity, config.Records, strings),
		outbox: proxy.NewWriter(config.Capacity, config.Records)}, nil
}

func (self *Terminal) SetLink(link proxy.Transport) {
	self.link = link
}

func (self *Terminal) Err() error {
	return self.err
}

func (self *Terminal) Status() Int {
	return self.status
}

func (self *Terminal) Events() uint64 {
	return self.events
}

func (self *Terminal) Exchanges() uint64 {
	return self.exchanges
}

func (self *Terminal) Exchange(packet []byte) ([]byte, error) {
	if err := self.inbox.Load(packet); err != nil {
		return nil, fmt.Errorf("failed to load call packet: %w", err)
	} else if kind := self.inbox.Kind(); kind != proxy.KindCalls {
		return nil, fmt.Errorf("unexpected packet kind '%v'", kind)
	} else if _, err = self.execute(); err != nil {
		return nil, fmt.Errorf("failed to execute calls: %w", err)
	}
	return self.outbox.Finish(proxy.KindResults), nil
}

func (self *Terminal) begin(function proxy.Function, fixed, dynamic int) unsafe.Pointer {
	self.outbox.Reset()
	if !self.outbox.Fits(fixed, dynamic) {
		self.err = fmt.Errorf("event '%v' does not fit into the event buffer", function)
		return nil
	}
	return self.outbox.Begin(function, 0, 0, fixed)
}

func (self *Terminal) run() proxy.Return {
	self.outbox.End()
	packet := self.outbox.Finish(proxy.KindEvent)
	self.events++
	if self.link == nil {
		self.err = errors.New("unexpected <nil> link")
		return proxy.Return{}
	}
	for {
		self.exchanges++
		if response, err := self.link.Exchange(packet); err != nil {
			self.err = fmt.Errorf("failed to exchange packet: %w", err)
			return proxy.Return{}
		} else if err = self.inbox.Load(response); err != nil {
			self.err = fmt.Errorf("failed to load response packet: %w", err)
			return proxy.Return{}
		}
		switch result, err := self.execute(); {
		case err != nil:
			self.err = fmt.Errorf("failed to execute calls: %w", err)
			return proxy.Return{}
		case self.inbox.Kind() == proxy.KindDone:
			return result
		case self.inbox.Kind() != proxy.KindCalls:
			self.err = fmt.Errorf("unexpected packet kind '%v'", self.inbox.Kind())
			return proxy.Return{}
		}
		packet = self.outbox.Finish(proxy.KindResults)
	}
}

func (self *Terminal) execute() (proxy.Return, error) {
	self.outbox.Reset()
	var result proxy.Return
	for index := range self.inbox.Count() {
		if record := self.inbox.Record(index); record.Function != proxy.FunctionReturn {
			if err := self.call(index); err != nil {
				return result, fmt.Errorf("failed to execute record %v: %w", index, err)
			}
		} else if pointer, err := self.inbox.Fixed(index,
			int(unsafe.Sizeof(proxy.Return{}))); err != nil {
			return result, fmt.Errorf("failed to read return record: %w", err)
		} else {
			result, self.status = *(*proxy.Return)(pointer), record.Status
		}
	}
	return result, nil
}
