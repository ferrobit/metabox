package metatrader5

type EnumPointerType Int

type Pointers interface {
	CheckPointer(pointer any) EnumPointerType
	GetPointer(object any) any
}

type PointersStub struct{}

const (
	PointerInvalid EnumPointerType = iota
	PointerDynamic
	PointerAutomatic
)

var _ Pointers = PointersStub{}

func (self PointersStub) CheckPointer(pointer any) EnumPointerType {
	panic("metatrader5.Pointers.CheckPointer is not implemented")
}

func (self PointersStub) GetPointer(object any) any {
	panic("metatrader5.Pointers.GetPointer is not implemented")
}
