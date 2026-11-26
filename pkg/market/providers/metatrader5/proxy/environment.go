package proxy

import (
	"unsafe"
)

type SetUserErrorRequest struct {
	UserError Ushort
	_         [6]byte
}

const (
	FunctionResetLastError Function = 300
	FunctionSetUserError   Function = 301
)

func (self *Proxy) DeferResetLastError() Deferred {
	pointer, deferred := self.begin(FunctionResetLastError, 0, 0)
	if pointer != nil {
		self.calls.End()
	}
	return deferred
}

func (self *Proxy) ResetLastError() {
	self.DeferResetLastError()
}

func (self *Proxy) DeferSetUserError(userError Ushort) Deferred {
	pointer, deferred := self.begin(FunctionSetUserError, int(unsafe.Sizeof(SetUserErrorRequest{})), 0)
	if pointer != nil {
		call := (*SetUserErrorRequest)(pointer)
		call.UserError = userError
		self.calls.End()
	}
	return deferred
}

func (self *Proxy) SetUserError(userError Ushort) {
	self.DeferSetUserError(userError)
}
