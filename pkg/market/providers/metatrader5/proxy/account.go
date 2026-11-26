package proxy

import (
	"fmt"
	"unsafe"

	"orion.io/tools/metabox/pkg/market/providers/metatrader5"
)

type AccountInfoDoubleRequest struct {
	Property metatrader5.EnumAccountInfoDouble
	_        [4]byte
}

type AccountInfoDoubleResponse struct {
	Returned Double
}

type AccountInfoDoubleResult struct {
	Deferred
}

type AccountInfoIntegerRequest struct {
	Property metatrader5.EnumAccountInfoInteger
	_        [4]byte
}

type AccountInfoIntegerResponse struct {
	Returned Long
}

type AccountInfoIntegerResult struct {
	Deferred
}

type AccountInfoStringRequest struct {
	Property metatrader5.EnumAccountInfoString
	_        [4]byte
}

type AccountInfoStringResponse struct {
	Returned Text
}

type AccountInfoStringResult struct {
	Deferred
}

const (
	FunctionAccountInfoDouble  Function = 200
	FunctionAccountInfoInteger Function = 201
	FunctionAccountInfoString  Function = 202
)

func (self *Proxy) DeferAccountInfoDouble(
	property metatrader5.EnumAccountInfoDouble) AccountInfoDoubleResult {
	pointer, deferred := self.begin(FunctionAccountInfoDouble,
		int(unsafe.Sizeof(AccountInfoDoubleRequest{})), 0)
	if pointer != nil {
		call := (*AccountInfoDoubleRequest)(pointer)
		call.Property = property
		self.calls.End()
	}
	return AccountInfoDoubleResult{deferred}
}

func (self *Proxy) AccountInfoDouble(property metatrader5.EnumAccountInfoDouble) Double {
	returned, err := self.DeferAccountInfoDouble(property).Get()
	self.check(err)
	return returned
}

func (self AccountInfoDoubleResult) Get() (Double, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(AccountInfoDoubleResponse{}))); err != nil {
		return 0, fmt.Errorf("failed to get AccountInfoDouble result: %w", err)
	} else {
		reply := (*AccountInfoDoubleResponse)(pointer)
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferAccountInfoInteger(
	property metatrader5.EnumAccountInfoInteger) AccountInfoIntegerResult {
	pointer, deferred := self.begin(FunctionAccountInfoInteger,
		int(unsafe.Sizeof(AccountInfoIntegerRequest{})), 0)
	if pointer != nil {
		call := (*AccountInfoIntegerRequest)(pointer)
		call.Property = property
		self.calls.End()
	}
	return AccountInfoIntegerResult{deferred}
}

func (self *Proxy) AccountInfoInteger(property metatrader5.EnumAccountInfoInteger) Long {
	returned, err := self.DeferAccountInfoInteger(property).Get()
	self.check(err)
	return returned
}

func (self AccountInfoIntegerResult) Get() (Long, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(AccountInfoIntegerResponse{}))); err != nil {
		return 0, fmt.Errorf("failed to get AccountInfoInteger result: %w", err)
	} else {
		reply := (*AccountInfoIntegerResponse)(pointer)
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferAccountInfoString(
	property metatrader5.EnumAccountInfoString) AccountInfoStringResult {
	pointer, deferred := self.begin(FunctionAccountInfoString,
		int(unsafe.Sizeof(AccountInfoStringRequest{})), 0)
	if pointer != nil {
		call := (*AccountInfoStringRequest)(pointer)
		call.Property = property
		self.calls.End()
	}
	return AccountInfoStringResult{deferred}
}

func (self *Proxy) AccountInfoString(property metatrader5.EnumAccountInfoString) string {
	returned, err := self.DeferAccountInfoString(property).Get()
	self.check(err)
	return returned
}

func (self AccountInfoStringResult) Get() (string, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(AccountInfoStringResponse{}))); err != nil {
		return "", fmt.Errorf("failed to get AccountInfoString result: %w", err)
	} else {
		reply := (*AccountInfoStringResponse)(pointer)
		if returned, err := self.text(reply.Returned); err != nil {
			return "", fmt.Errorf("failed to get AccountInfoString result text: %w", err)
		} else {
			return returned, nil
		}
	}
}
