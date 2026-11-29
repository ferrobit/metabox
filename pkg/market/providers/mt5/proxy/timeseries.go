package proxy

import (
	"errors"
	"fmt"
	"slices"
	"unsafe"
)

// NOTE: The ticks of the history do not fit into one packet, so a request for them is a talk. The
// NOTE: terminal copies the ticks into an array of its own and answers with their number and the
// NOTE: first `Limit` of them, CopyTicksNext then asks for the next part of the same array. The
// NOTE: ticks lie in the record as a block of Tick structures.
type CopyTicksRequest struct {
	From   Ulong
	Symbol Text
	Flags  Uint
	Count  Uint
	Limit  Uint
	_      [4]byte
}

type CopyTicksRangeRequest struct {
	From   Ulong
	To     Ulong
	Symbol Text
	Flags  Uint
	Limit  Uint
}

type CopyTicksNextRequest struct {
	Offset Uint
	Limit  Uint
}

type CopyTicksResponse struct {
	Ticks    Text
	Returned Int
	_        [4]byte
}

const (
	FunctionCopyTicks      Function = 500
	FunctionCopyTicksRange Function = 501
	FunctionCopyTicksNext  Function = 502
)

// NOTE: A part of TicksChunk ticks fits into one UDP datagram with room to spare.
const (
	TickSize   = int(unsafe.Sizeof(Tick{}))
	TicksChunk = 512
)

func ticksChunk(capacity int) Uint {
	room := capacity - HeaderSize - RecordSize - int(unsafe.Sizeof(CopyTicksResponse{}))
	return Uint(min(max(room/TickSize, 1), TicksChunk))
}

// NOTE: The ticks replace the content of the slice of the caller, its memory is used again.
func (self *Proxy) CopyTicks(symbol string, ticks *[]MqlTick, flags Uint, from Ulong,
	count Uint) Int {
	if ticks == nil {
		_ = self.fail(errors.New("unexpected <nil> ticks for CopyTicks"))
		return -1
	}
	_ = self.Flush()
	pointer, deferred := self.begin(FunctionCopyTicks, int(unsafe.Sizeof(CopyTicksRequest{})),
		len(symbol))
	if pointer != nil {
		call := (*CopyTicksRequest)(pointer)
		self.calls.Text(&call.Symbol, symbol)
		call.From, call.Flags, call.Count, call.Limit = from, flags, count, self.chunk
		self.calls.End()
	}
	returned, err := self.collect(deferred, ticks)
	self.check(err)
	return returned
}

func (self *Proxy) CopyTicksRange(symbol string, ticks *[]MqlTick, flags Uint, from,
	to Ulong) Int {
	if ticks == nil {
		_ = self.fail(errors.New("unexpected <nil> ticks for CopyTicksRange"))
		return -1
	}
	_ = self.Flush()
	pointer, deferred := self.begin(FunctionCopyTicksRange,
		int(unsafe.Sizeof(CopyTicksRangeRequest{})), len(symbol))
	if pointer != nil {
		call := (*CopyTicksRangeRequest)(pointer)
		self.calls.Text(&call.Symbol, symbol)
		call.From, call.To, call.Flags, call.Limit = from, to, flags, self.chunk
		self.calls.End()
	}
	returned, err := self.collect(deferred, ticks)
	self.check(err)
	return returned
}

// NOTE: collect gathers the ticks of a request part by part. The error of the terminal is the one
// NOTE: of the request itself: every part carries it again.
func (self *Proxy) collect(deferred Deferred, ticks *[]MqlTick) (Int, error) {
	*ticks = (*ticks)[:0]
	total, err := deferred.ticks(ticks)
	if err != nil {
		*ticks = (*ticks)[:0]
		return -1, fmt.Errorf("failed to get ticks of call '%v': %w", deferred.function, err)
	}
	for int(total) > len(*ticks) {
		received := len(*ticks)
		pointer, next := self.begin(FunctionCopyTicksNext,
			int(unsafe.Sizeof(CopyTicksNextRequest{})), 0)
		if pointer != nil {
			call := (*CopyTicksNextRequest)(pointer)
			call.Offset, call.Limit = Uint(received), self.chunk
			self.calls.End()
		}
		if _, err = next.ticks(ticks); err == nil && len(*ticks) == received {
			err = errors.New("the terminal gave no ticks")
		}
		if err != nil {
			*ticks = (*ticks)[:0]
			return -1, fmt.Errorf("failed to get ticks from %v of %v: %w", received, total, err)
		}
	}
	return total, nil
}

func (self Deferred) ticks(target *[]MqlTick) (Int, error) {
	pointer, err := self.fixed(int(unsafe.Sizeof(CopyTicksResponse{})))
	if err != nil {
		return 0, err
	}
	reply := (*CopyTicksResponse)(pointer)
	block, err := self.proxy.results.Bytes(int(self.sequence), reply.Ticks)
	if err != nil {
		return 0, fmt.Errorf("failed to get block of ticks: %w", err)
	} else if len(block)%TickSize != 0 || reply.Ticks.Offset%Alignment != 0 {
		return 0, fmt.Errorf("invalid block of ticks (%v, %v)", reply.Ticks.Offset,
			reply.Ticks.Length)
	} else if len(block) == 0 {
		return reply.Returned, nil
	}
	source := unsafe.Slice((*Tick)(unsafe.Pointer(&block[0])), len(block)/TickSize)
	offset := len(*target)
	*target = slices.Grow(*target, len(source))[:offset+len(source)]
	for index := range source {
		if err = source[index].Load(self.proxy.results, int(self.sequence),
			&(*target)[offset+index]); err != nil {
			return 0, fmt.Errorf("failed to get tick %v: %w", index, err)
		}
	}
	return reply.Returned, nil
}
