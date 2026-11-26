package terminal

import (
	"errors"
	"fmt"
	"unsafe"

	"orion.io/tools/metabox/pkg/market/providers/metatrader5/proxy"
)

func (self *Terminal) resetLastError(index int, sequence uint32) error {
	self.target.ResetLastError()
	size := 0
	if !self.outbox.Fits(size, 0) {
		return errors.New("ResetLastError response does not fit")
	}
	self.outbox.Begin(proxy.FunctionResetLastError, sequence, self.target.GetLastError(), size)
	self.outbox.End()
	return nil
}

func (self *Terminal) setUserError(index int, sequence uint32) error {
	pointer, err := self.inbox.Fixed(index, int(unsafe.Sizeof(proxy.SetUserErrorRequest{})))
	if err != nil {
		return fmt.Errorf("failed to read SetUserError request: %w", err)
	}
	call := (*proxy.SetUserErrorRequest)(pointer)
	self.target.SetUserError(call.UserError)
	size := 0
	if !self.outbox.Fits(size, 0) {
		return errors.New("SetUserError response does not fit")
	}
	self.outbox.Begin(proxy.FunctionSetUserError, sequence, self.target.GetLastError(), size)
	self.outbox.End()
	return nil
}
