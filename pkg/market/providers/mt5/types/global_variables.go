package types

type GlobalVariables interface {
	GlobalVariableSet(name string, value Double) Datetime
	GlobalVariableGet(name string) Double
	GlobalVariableGetValue(name string, value *Double) bool
	GlobalVariableCheck(name string) bool
	GlobalVariableTime(name string) Datetime
	GlobalVariablesTotal() Int
	GlobalVariableName(index Int) string
	GlobalVariableDel(name string) bool
	GlobalVariablesDeleteAll(prefix string, limit Datetime) Int
	GlobalVariableTemp(name string) bool
	GlobalVariableSetOnCondition(name string, value, precondition Double) bool
	GlobalVariablesFlush()
}

type GlobalVariablesStub struct{}

var _ GlobalVariables = GlobalVariablesStub{}

func (self GlobalVariablesStub) GlobalVariableSet(name string, value Double) Datetime {
	panic("types.GlobalVariables.GlobalVariableSet is not implemented")
}

func (self GlobalVariablesStub) GlobalVariableGet(name string) Double {
	panic("types.GlobalVariables.GlobalVariableGet is not implemented")
}

func (self GlobalVariablesStub) GlobalVariableGetValue(name string, value *Double) bool {
	panic("types.GlobalVariables.GlobalVariableGetValue is not implemented")
}

func (self GlobalVariablesStub) GlobalVariableCheck(name string) bool {
	panic("types.GlobalVariables.GlobalVariableCheck is not implemented")
}

func (self GlobalVariablesStub) GlobalVariableTime(name string) Datetime {
	panic("types.GlobalVariables.GlobalVariableTime is not implemented")
}

func (self GlobalVariablesStub) GlobalVariablesTotal() Int {
	panic("types.GlobalVariables.GlobalVariablesTotal is not implemented")
}

func (self GlobalVariablesStub) GlobalVariableName(index Int) string {
	panic("types.GlobalVariables.GlobalVariableName is not implemented")
}

func (self GlobalVariablesStub) GlobalVariableDel(name string) bool {
	panic("types.GlobalVariables.GlobalVariableDel is not implemented")
}

func (self GlobalVariablesStub) GlobalVariablesDeleteAll(prefix string, limit Datetime) Int {
	panic("types.GlobalVariables.GlobalVariablesDeleteAll is not implemented")
}

func (self GlobalVariablesStub) GlobalVariableTemp(name string) bool {
	panic("types.GlobalVariables.GlobalVariableTemp is not implemented")
}

func (self GlobalVariablesStub) GlobalVariableSetOnCondition(name string,
	value, precondition Double) bool {
	panic("types.GlobalVariables.GlobalVariableSetOnCondition is not implemented")
}

func (self GlobalVariablesStub) GlobalVariablesFlush() {
	panic("types.GlobalVariables.GlobalVariablesFlush is not implemented")
}
