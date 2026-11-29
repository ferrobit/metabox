package terminal

import (
	"errors"
	"fmt"
	"unsafe"

	"orion.io/tools/metabox/pkg/market/providers/mt5/proxy"
)

// NOTE: An array of ticks larger than KeptTicks is given back to the memory after its last part.
const KeptTicks = 4096

// NOTE: The ticks of the last CopyTicks or CopyTicksRange stay in the terminal until the next
// NOTE: one: the expert takes them part by part, every part with the error of the request.
func (self *Terminal) copyTicks(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.CopyTicksRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read CopyTicks request: %w", err)
	}
	call := (*proxy.CopyTicksRequest)(pointer)
	var symbol string
	if symbol, err = self.inbox.String(index, call.Symbol); err != nil {
		return fmt.Errorf("failed to read CopyTicks symbol: %w", err)
	}
	self.copied = self.target.CopyTicks(symbol, &self.history, call.Flags, call.From, call.Count)
	self.failure = self.target.GetLastError()
	return self.sendTicks(proxy.FunctionCopyTicks, sequence, 0, call.Limit)
}

func (self *Terminal) copyTicksRange(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.CopyTicksRangeRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read CopyTicksRange request: %w", err)
	}
	call := (*proxy.CopyTicksRangeRequest)(pointer)
	var symbol string
	if symbol, err = self.inbox.String(index, call.Symbol); err != nil {
		return fmt.Errorf("failed to read CopyTicksRange symbol: %w", err)
	}
	self.copied = self.target.CopyTicksRange(symbol, &self.history, call.Flags, call.From, call.To)
	self.failure = self.target.GetLastError()
	return self.sendTicks(proxy.FunctionCopyTicksRange, sequence, 0, call.Limit)
}

func (self *Terminal) copyTicksNext(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.CopyTicksNextRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read CopyTicksNext request: %w", err)
	}
	call := (*proxy.CopyTicksNextRequest)(pointer)
	return self.sendTicks(proxy.FunctionCopyTicksNext, sequence, call.Offset, call.Limit)
}

func (self *Terminal) sendTicks(function proxy.Function, sequence uint32, offset,
	limit Uint) error {
	size := int(unsafe.Sizeof(proxy.CopyTicksResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("CopyTicks response does not fit")
	}
	available := min(len(self.history), max(int(self.copied), 0))
	first := min(int(offset), available)
	count := min(available-first, int(limit), self.outbox.Room(size)/proxy.TickSize)
	reply := (*proxy.CopyTicksResponse)(self.outbox.Begin(function, sequence, self.failure, size))
	reply.Returned = self.copied
	block := self.outbox.Ticks(&reply.Ticks, count)
	for index := range block {
		block[index].Store(self.outbox, &self.history[first+index])
	}
	self.outbox.End()
	if first+count >= available && cap(self.history) > KeptTicks {
		self.history = nil
	}
	return nil
}
