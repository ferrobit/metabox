package proxy

import (
	"fmt"
	"unsafe"

	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
)

type SymbolsTotalRequest struct {
	Selected bool
	_        [7]byte
}

type SymbolsTotalResponse struct {
	Returned Int
	_        [4]byte
}

type SymbolsTotalResult struct {
	Deferred
}

type SymbolNameRequest struct {
	Index    Int
	Selected bool
	_        [3]byte
}

type SymbolNameResponse struct {
	Returned Text
}

type SymbolNameResult struct {
	Deferred
}

type SymbolSelectRequest struct {
	Name      Text
	Selection bool
	_         [7]byte
}

type SymbolSelectResponse struct {
	Returned bool
	_        [7]byte
}

type SymbolSelectResult struct {
	Deferred
}

type SymbolInfoTickRequest struct {
	Symbol Text
}

type SymbolInfoTickResponse struct {
	Tick     Tick
	Returned bool
	_        [7]byte
}

type SymbolInfoTickResult struct {
	Deferred
}

type SymbolInfoIntegerRequest struct {
	Symbol   Text
	Property types.EnumSymbolInfoInteger
	_        [4]byte
}

type SymbolInfoIntegerResponse struct {
	Returned Long
}

type SymbolInfoIntegerResult struct {
	Deferred
}

type SymbolInfoDoubleRequest struct {
	Symbol   Text
	Property types.EnumSymbolInfoDouble
	_        [4]byte
}

type SymbolInfoDoubleResponse struct {
	Returned Double
}

type SymbolInfoDoubleResult struct {
	Deferred
}

type SymbolInfoStringRequest struct {
	Symbol   Text
	Property types.EnumSymbolInfoString
	_        [4]byte
}

type SymbolInfoStringResponse struct {
	Returned Text
}

type SymbolInfoStringResult struct {
	Deferred
}

const (
	FunctionSymbolsTotal      Function = 400
	FunctionSymbolName        Function = 401
	FunctionSymbolSelect      Function = 402
	FunctionSymbolInfoTick    Function = 403
	FunctionSymbolInfoInteger Function = 404
	FunctionSymbolInfoDouble  Function = 405
	FunctionSymbolInfoString  Function = 406
)

func (self *Proxy) DeferSymbolsTotal(selected bool) SymbolsTotalResult {
	pointer, deferred := self.begin(FunctionSymbolsTotal, int(unsafe.Sizeof(SymbolsTotalRequest{})), 0)
	if pointer != nil {
		call := (*SymbolsTotalRequest)(pointer)
		call.Selected = selected
		self.calls.End()
	}
	return SymbolsTotalResult{deferred}
}

func (self *Proxy) SymbolsTotal(selected bool) Int {
	returned, err := self.DeferSymbolsTotal(selected).Get()
	self.check(err)
	return returned
}

func (self SymbolsTotalResult) Get() (Int, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(SymbolsTotalResponse{}))); err != nil {
		return 0, fmt.Errorf("failed to get SymbolsTotal result: %w", err)
	} else {
		reply := (*SymbolsTotalResponse)(pointer)
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferSymbolName(index Int, selected bool) SymbolNameResult {
	pointer, deferred := self.begin(FunctionSymbolName, int(unsafe.Sizeof(SymbolNameRequest{})), 0)
	if pointer != nil {
		call := (*SymbolNameRequest)(pointer)
		call.Index = index
		call.Selected = selected
		self.calls.End()
	}
	return SymbolNameResult{deferred}
}

func (self *Proxy) SymbolName(index Int, selected bool) string {
	returned, err := self.DeferSymbolName(index, selected).Get()
	self.check(err)
	return returned
}

func (self SymbolNameResult) Get() (string, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(SymbolNameResponse{}))); err != nil {
		return "", fmt.Errorf("failed to get SymbolName result: %w", err)
	} else {
		reply := (*SymbolNameResponse)(pointer)
		if returned, err := self.text(reply.Returned); err != nil {
			return "", fmt.Errorf("failed to get SymbolName result text: %w", err)
		} else {
			return returned, nil
		}
	}
}

func (self *Proxy) DeferSymbolSelect(name string, selection bool) SymbolSelectResult {
	pointer, deferred := self.begin(FunctionSymbolSelect,
		int(unsafe.Sizeof(SymbolSelectRequest{})), len(name))
	if pointer != nil {
		call := (*SymbolSelectRequest)(pointer)
		self.calls.Text(&call.Name, name)
		call.Selection = selection
		self.calls.End()
	}
	return SymbolSelectResult{deferred}
}

func (self *Proxy) SymbolSelect(name string, selection bool) bool {
	returned, err := self.DeferSymbolSelect(name, selection).Get()
	self.check(err)
	return returned
}

func (self SymbolSelectResult) Get() (bool, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(SymbolSelectResponse{}))); err != nil {
		return false, fmt.Errorf("failed to get SymbolSelect result: %w", err)
	} else {
		reply := (*SymbolSelectResponse)(pointer)
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferSymbolInfoTick(symbol string) SymbolInfoTickResult {
	pointer, deferred := self.begin(FunctionSymbolInfoTick,
		int(unsafe.Sizeof(SymbolInfoTickRequest{})), len(symbol))
	if pointer != nil {
		call := (*SymbolInfoTickRequest)(pointer)
		self.calls.Text(&call.Symbol, symbol)
		self.calls.End()
	}
	return SymbolInfoTickResult{deferred}
}

func (self *Proxy) SymbolInfoTick(symbol string, tick *MqlTick) bool {
	returned, err := self.DeferSymbolInfoTick(symbol).Get(tick)
	self.check(err)
	return returned
}

func (self SymbolInfoTickResult) Get(tick *MqlTick) (bool, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(SymbolInfoTickResponse{}))); err != nil {
		return false, fmt.Errorf("failed to get SymbolInfoTick result: %w", err)
	} else {
		reply := (*SymbolInfoTickResponse)(pointer)
		if tick != nil {
			if err = reply.Tick.Load(self.proxy.results, int(self.sequence), tick); err != nil {
				return false, fmt.Errorf("failed to get SymbolInfoTick result tick: %w", err)
			}
		}
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferSymbolInfoInteger(symbol string,
	property types.EnumSymbolInfoInteger) SymbolInfoIntegerResult {
	pointer, deferred := self.begin(FunctionSymbolInfoInteger,
		int(unsafe.Sizeof(SymbolInfoIntegerRequest{})), len(symbol))
	if pointer != nil {
		call := (*SymbolInfoIntegerRequest)(pointer)
		self.calls.Text(&call.Symbol, symbol)
		call.Property = property
		self.calls.End()
	}
	return SymbolInfoIntegerResult{deferred}
}

func (self *Proxy) SymbolInfoInteger(symbol string, property types.EnumSymbolInfoInteger) Long {
	returned, err := self.DeferSymbolInfoInteger(symbol, property).Get()
	self.check(err)
	return returned
}

func (self SymbolInfoIntegerResult) Get() (Long, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(SymbolInfoIntegerResponse{}))); err != nil {
		return 0, fmt.Errorf("failed to get SymbolInfoInteger result: %w", err)
	} else {
		reply := (*SymbolInfoIntegerResponse)(pointer)
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferSymbolInfoDouble(symbol string,
	property types.EnumSymbolInfoDouble) SymbolInfoDoubleResult {
	pointer, deferred := self.begin(FunctionSymbolInfoDouble,
		int(unsafe.Sizeof(SymbolInfoDoubleRequest{})), len(symbol))
	if pointer != nil {
		call := (*SymbolInfoDoubleRequest)(pointer)
		self.calls.Text(&call.Symbol, symbol)
		call.Property = property
		self.calls.End()
	}
	return SymbolInfoDoubleResult{deferred}
}

func (self *Proxy) SymbolInfoDouble(symbol string, property types.EnumSymbolInfoDouble) Double {
	returned, err := self.DeferSymbolInfoDouble(symbol, property).Get()
	self.check(err)
	return returned
}

func (self SymbolInfoDoubleResult) Get() (Double, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(SymbolInfoDoubleResponse{}))); err != nil {
		return 0, fmt.Errorf("failed to get SymbolInfoDouble result: %w", err)
	} else {
		reply := (*SymbolInfoDoubleResponse)(pointer)
		return reply.Returned, nil
	}
}

func (self *Proxy) DeferSymbolInfoString(symbol string,
	property types.EnumSymbolInfoString) SymbolInfoStringResult {
	pointer, deferred := self.begin(FunctionSymbolInfoString,
		int(unsafe.Sizeof(SymbolInfoStringRequest{})), len(symbol))
	if pointer != nil {
		call := (*SymbolInfoStringRequest)(pointer)
		self.calls.Text(&call.Symbol, symbol)
		call.Property = property
		self.calls.End()
	}
	return SymbolInfoStringResult{deferred}
}

func (self *Proxy) SymbolInfoString(symbol string, property types.EnumSymbolInfoString) string {
	returned, err := self.DeferSymbolInfoString(symbol, property).Get()
	self.check(err)
	return returned
}

func (self SymbolInfoStringResult) Get() (string, error) {
	if pointer, err := self.fixed(int(unsafe.Sizeof(SymbolInfoStringResponse{}))); err != nil {
		return "", fmt.Errorf("failed to get SymbolInfoString result: %w", err)
	} else {
		reply := (*SymbolInfoStringResponse)(pointer)
		if returned, err := self.text(reply.Returned); err != nil {
			return "", fmt.Errorf("failed to get SymbolInfoString result text: %w", err)
		} else {
			return returned, nil
		}
	}
}
