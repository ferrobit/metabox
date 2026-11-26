package types

type EnumPointerType Int

type Pointers interface {
	CheckPointer(pointer any) EnumPointerType
	GetPointer(object any) any
}

type PointersStub struct{}

var _ Pointers = PointersStub{}

func (self PointersStub) CheckPointer(pointer any) EnumPointerType {
	panic("types.Pointers.CheckPointer is not implemented")
}

func (self PointersStub) GetPointer(object any) any {
	panic("types.Pointers.GetPointer is not implemented")
}
