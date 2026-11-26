package terminal

import (
	"errors"
	"fmt"
	"unsafe"

	"orion.io/tools/metabox/pkg/market/providers/metatrader5/proxy"
)

func (self *Terminal) accountInfoDouble(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.AccountInfoDoubleRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read AccountInfoDouble request: %w", err)
	}
	call := (*proxy.AccountInfoDoubleRequest)(pointer)
	returned := self.target.AccountInfoDouble(call.Property)
	size := int(unsafe.Sizeof(proxy.AccountInfoDoubleResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("AccountInfoDouble response does not fit")
	}
	reply := (*proxy.AccountInfoDoubleResponse)(self.outbox.Begin(proxy.FunctionAccountInfoDouble,
		sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	self.outbox.End()
	return nil
}

func (self *Terminal) accountInfoInteger(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.AccountInfoIntegerRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read AccountInfoInteger request: %w", err)
	}
	call := (*proxy.AccountInfoIntegerRequest)(pointer)
	returned := self.target.AccountInfoInteger(call.Property)
	size := int(unsafe.Sizeof(proxy.AccountInfoIntegerResponse{}))
	if !self.outbox.Fits(size, 0) {
		return errors.New("AccountInfoInteger response does not fit")
	}
	reply := (*proxy.AccountInfoIntegerResponse)(self.outbox.Begin(proxy.FunctionAccountInfoInteger,
		sequence, self.target.GetLastError(), size))
	reply.Returned = returned
	self.outbox.End()
	return nil
}

func (self *Terminal) accountInfoString(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.AccountInfoStringRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read AccountInfoString request: %w", err)
	}
	call := (*proxy.AccountInfoStringRequest)(pointer)
	returned := self.target.AccountInfoString(call.Property)
	size := int(unsafe.Sizeof(proxy.AccountInfoStringResponse{}))
	if !self.outbox.Fits(size, len(returned)) {
		return errors.New("AccountInfoString response does not fit")
	}
	reply := (*proxy.AccountInfoStringResponse)(self.outbox.Begin(proxy.FunctionAccountInfoString,
		sequence, self.target.GetLastError(), size))
	self.outbox.Text(&reply.Returned, returned)
	self.outbox.End()
	return nil
}
