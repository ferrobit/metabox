package metatrader5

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
	panic("metatrader5.GlobalVariables.GlobalVariableSet is not implemented")
}

func (self GlobalVariablesStub) GlobalVariableGet(name string) Double {
	panic("metatrader5.GlobalVariables.GlobalVariableGet is not implemented")
}

func (self GlobalVariablesStub) GlobalVariableGetValue(name string, value *Double) bool {
	panic("metatrader5.GlobalVariables.GlobalVariableGetValue is not implemented")
}

func (self GlobalVariablesStub) GlobalVariableCheck(name string) bool {
	panic("metatrader5.GlobalVariables.GlobalVariableCheck is not implemented")
}

func (self GlobalVariablesStub) GlobalVariableTime(name string) Datetime {
	panic("metatrader5.GlobalVariables.GlobalVariableTime is not implemented")
}

func (self GlobalVariablesStub) GlobalVariablesTotal() Int {
	panic("metatrader5.GlobalVariables.GlobalVariablesTotal is not implemented")
}

func (self GlobalVariablesStub) GlobalVariableName(index Int) string {
	panic("metatrader5.GlobalVariables.GlobalVariableName is not implemented")
}

func (self GlobalVariablesStub) GlobalVariableDel(name string) bool {
	panic("metatrader5.GlobalVariables.GlobalVariableDel is not implemented")
}

func (self GlobalVariablesStub) GlobalVariablesDeleteAll(prefix string, limit Datetime) Int {
	panic("metatrader5.GlobalVariables.GlobalVariablesDeleteAll is not implemented")
}

func (self GlobalVariablesStub) GlobalVariableTemp(name string) bool {
	panic("metatrader5.GlobalVariables.GlobalVariableTemp is not implemented")
}

func (self GlobalVariablesStub) GlobalVariableSetOnCondition(name string,
	value, precondition Double) bool {
	panic("metatrader5.GlobalVariables.GlobalVariableSetOnCondition is not implemented")
}

func (self GlobalVariablesStub) GlobalVariablesFlush() {
	panic("metatrader5.GlobalVariables.GlobalVariablesFlush is not implemented")
}
