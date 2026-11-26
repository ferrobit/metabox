package types

type EnumProgramType Int
type EnumLicenseType Int
type EnumMqlInfoInteger Int
type EnumMqlInfoString Int
type EnumTerminalInfoInteger Int
type EnumTerminalInfoDouble Int
type EnumTerminalInfoString Int
type EnumRuntimeErrors Int

type Environment interface {
	MQLInfoInteger(p EnumMqlInfoInteger) Int
	MQLInfoString(p EnumMqlInfoString) string
	TerminalInfoInteger(p EnumTerminalInfoInteger) Int
	TerminalInfoDouble(p EnumTerminalInfoDouble) Double
	TerminalInfoString(p EnumTerminalInfoString) string
	IsStopped() bool
	UninitializeReason() Int
	TerminalClose(retcode Int) bool
	SetReturnError(retcode Int)
	GetLastError() Int
	ResetLastError()
	SetUserError(userError Ushort)
	DebugBreak()
}

type EnvironmentStub struct{}

var _ Environment = EnvironmentStub{}

func (self EnvironmentStub) MQLInfoInteger(p EnumMqlInfoInteger) Int {
	panic("types.Environment.MQLInfoInteger is not implemented")
}

func (self EnvironmentStub) MQLInfoString(p EnumMqlInfoString) string {
	panic("types.Environment.MQLInfoString is not implemented")
}

func (self EnvironmentStub) TerminalInfoInteger(p EnumTerminalInfoInteger) Int {
	panic("types.Environment.TerminalInfoInteger is not implemented")
}

func (self EnvironmentStub) TerminalInfoDouble(p EnumTerminalInfoDouble) Double {
	panic("types.Environment.TerminalInfoDouble is not implemented")
}

func (self EnvironmentStub) TerminalInfoString(p EnumTerminalInfoString) string {
	panic("types.Environment.TerminalInfoString is not implemented")
}

func (self EnvironmentStub) IsStopped() bool {
	panic("types.Environment.IsStopped is not implemented")
}

func (self EnvironmentStub) UninitializeReason() Int {
	panic("types.Environment.UninitializeReason is not implemented")
}

func (self EnvironmentStub) TerminalClose(retcode Int) bool {
	panic("types.Environment.TerminalClose is not implemented")
}

func (self EnvironmentStub) SetReturnError(retcode Int) {
	panic("types.Environment.SetReturnError is not implemented")
}

func (self EnvironmentStub) GetLastError() Int {
	panic("types.Environment.GetLastError is not implemented")
}

func (self EnvironmentStub) ResetLastError() {
	panic("types.Environment.ResetLastError is not implemented")
}

func (self EnvironmentStub) SetUserError(userError Ushort) {
	panic("types.Environment.SetUserError is not implemented")
}

func (self EnvironmentStub) DebugBreak() {
	panic("types.Environment.DebugBreak is not implemented")
}
