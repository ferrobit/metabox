package direct

import (
	"errors"
	"fmt"

	"github.com/ferrobit/go-setjmp"
	"orion.io/tools/metabox/pkg/market/providers/metatrader5/proxy"
)

type Direct struct {
	proxy   *proxy.Proxy
	caller  setjmp.JMPBuf
	worker  setjmp.JMPBuf
	input   []byte
	output  []byte
	err     error
	running bool
}

var _ proxy.Transport = &Direct{}

func New(config proxy.Config) (*Direct, error) {
	result := &Direct{}
	if proxy, err := proxy.New(config, result); err != nil {
		return nil, fmt.Errorf("failed to create proxy: %w", err)
	} else {
		result.proxy = proxy
		return result, nil
	}
}

func (self *Direct) Proxy() *proxy.Proxy {
	return self.proxy
}

func (self *Direct) Running() bool {
	return self.running
}

func (self *Direct) Free() {
	self.caller.Free()
	self.worker.Free()
}

func (self *Direct) Entry(input []byte) ([]byte, error) {
	self.input, self.output, self.err = input, nil, nil
	if set, err := self.caller.Set(); err != nil {
		return nil, fmt.Errorf("failed to save entry point: %w", err)
	} else if !set {
		return self.output, self.err
	} else if !self.running {
		self.running = true
		self.output, self.err = self.proxy.Handle(self.input)
		self.running = false
	} else if err = self.worker.Jump(); err != nil {
		return nil, fmt.Errorf("failed to resume event handler: %w", err)
	}
	return self.output, self.err
}

func (self *Direct) Exchange(packet []byte) ([]byte, error) {
	if !self.running {
		return nil, errors.New("exchange outside of event handler")
	}
	self.output, self.err = packet, nil
	if set, err := self.worker.Set(); err != nil {
		return nil, fmt.Errorf("failed to save event handler: %w", err)
	} else if set {
		if err = self.caller.Jump(); err != nil {
			return nil, fmt.Errorf("failed to return to entry point: %w", err)
		}
	}
	return self.input, nil
}
