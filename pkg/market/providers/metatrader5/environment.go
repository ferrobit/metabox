package metatrader5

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
	panic("metatrader5.Environment.MQLInfoInteger is not implemented")
}

func (self EnvironmentStub) MQLInfoString(p EnumMqlInfoString) string {
	panic("metatrader5.Environment.MQLInfoString is not implemented")
}

func (self EnvironmentStub) TerminalInfoInteger(p EnumTerminalInfoInteger) Int {
	panic("metatrader5.Environment.TerminalInfoInteger is not implemented")
}

func (self EnvironmentStub) TerminalInfoDouble(p EnumTerminalInfoDouble) Double {
	panic("metatrader5.Environment.TerminalInfoDouble is not implemented")
}

func (self EnvironmentStub) TerminalInfoString(p EnumTerminalInfoString) string {
	panic("metatrader5.Environment.TerminalInfoString is not implemented")
}

func (self EnvironmentStub) IsStopped() bool {
	panic("metatrader5.Environment.IsStopped is not implemented")
}

func (self EnvironmentStub) UninitializeReason() Int {
	panic("metatrader5.Environment.UninitializeReason is not implemented")
}

func (self EnvironmentStub) TerminalClose(retcode Int) bool {
	panic("metatrader5.Environment.TerminalClose is not implemented")
}

func (self EnvironmentStub) SetReturnError(retcode Int) {
	panic("metatrader5.Environment.SetReturnError is not implemented")
}

func (self EnvironmentStub) GetLastError() Int {
	panic("metatrader5.Environment.GetLastError is not implemented")
}

func (self EnvironmentStub) ResetLastError() {
	panic("metatrader5.Environment.ResetLastError is not implemented")
}

func (self EnvironmentStub) SetUserError(userError Ushort) {
	panic("metatrader5.Environment.SetUserError is not implemented")
}

func (self EnvironmentStub) DebugBreak() {
	panic("metatrader5.Environment.DebugBreak is not implemented")
}
