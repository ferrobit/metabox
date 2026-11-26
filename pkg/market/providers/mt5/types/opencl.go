package types

type EnumOpenclFlags Int

type OpenCL interface {
	CLContextCreate(device Int) Int
	CLContextFree(context Int)
	CLProgramCreate(context Int, source string) Int
	CLProgramCreateBuildLog(context Int, source string, buildLog *string) Int
	CLProgramFree(program Int)
	CLKernelCreate(program Int, kernelName string) Int
	CLKernelFree(kernel Int)
	CLSetKernelArg(kernel Int, argIndex Uint, argValue any) bool
	CLSetKernelArgMem(kernel Int, argIndex Uint, clMemHandle Int) bool
	CLBufferCreate(context Int, size, flags Uint) Int
	CLBufferFree(buffer Int)
	CLBufferWrite(buffer Int, data any, bufferOffset, dataOffset, dataCount Uint) Uint
	CLBufferRead(buffer Int, data any, bufferOffset, dataOffset, dataCount Uint) Uint
	CLExecute(kernel Int) bool
	CLExecuteWork(kernel Int, workDim Uint, globalWorkOffset, globalWorkSize []Uint) bool
	CLExecuteWorkLocal(kernel Int, workDim Uint,
		globalWorkOffset, globalWorkSize, localWorkSize []Uint) bool
}

type OpenCLStub struct{}

var _ OpenCL = OpenCLStub{}

func (self OpenCLStub) CLContextCreate(device Int) Int {
	panic("types.OpenCL.CLContextCreate is not implemented")
}

func (self OpenCLStub) CLContextFree(context Int) {
	panic("types.OpenCL.CLContextFree is not implemented")
}

func (self OpenCLStub) CLProgramCreate(context Int, source string) Int {
	panic("types.OpenCL.CLProgramCreate is not implemented")
}

func (self OpenCLStub) CLProgramCreateBuildLog(context Int, source string, buildLog *string) Int {
	panic("types.OpenCL.CLProgramCreateBuildLog is not implemented")
}

func (self OpenCLStub) CLProgramFree(program Int) {
	panic("types.OpenCL.CLProgramFree is not implemented")
}

func (self OpenCLStub) CLKernelCreate(program Int, kernelName string) Int {
	panic("types.OpenCL.CLKernelCreate is not implemented")
}

func (self OpenCLStub) CLKernelFree(kernel Int) {
	panic("types.OpenCL.CLKernelFree is not implemented")
}

func (self OpenCLStub) CLSetKernelArg(kernel Int, argIndex Uint, argValue any) bool {
	panic("types.OpenCL.CLSetKernelArg is not implemented")
}

func (self OpenCLStub) CLSetKernelArgMem(kernel Int, argIndex Uint, clMemHandle Int) bool {
	panic("types.OpenCL.CLSetKernelArgMem is not implemented")
}

func (self OpenCLStub) CLBufferCreate(context Int, size, flags Uint) Int {
	panic("types.OpenCL.CLBufferCreate is not implemented")
}

func (self OpenCLStub) CLBufferFree(buffer Int) {
	panic("types.OpenCL.CLBufferFree is not implemented")
}

func (self OpenCLStub) CLBufferWrite(buffer Int, data any,
	bufferOffset, dataOffset, dataCount Uint) Uint {
	panic("types.OpenCL.CLBufferWrite is not implemented")
}

func (self OpenCLStub) CLBufferRead(buffer Int, data any,
	bufferOffset, dataOffset, dataCount Uint) Uint {
	panic("types.OpenCL.CLBufferRead is not implemented")
}

func (self OpenCLStub) CLExecute(kernel Int) bool {
	panic("types.OpenCL.CLExecute is not implemented")
}

func (self OpenCLStub) CLExecuteWork(kernel Int, workDim Uint,
	globalWorkOffset, globalWorkSize []Uint) bool {
	panic("types.OpenCL.CLExecuteWork is not implemented")
}

func (self OpenCLStub) CLExecuteWorkLocal(kernel Int, workDim Uint,
	globalWorkOffset, globalWorkSize, localWorkSize []Uint) bool {
	panic("types.OpenCL.CLExecuteWorkLocal is not implemented")
}
