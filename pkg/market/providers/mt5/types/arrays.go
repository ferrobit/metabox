package types

type EnumArrayprintFlags Int

type Arrays interface {
	ArrayPrint(array any, digits Uint, separator string, start, count, flags Ulong)
	ArrayIsDynamic(array any) bool
	ArrayResize(array any, size, reserve Int) Int
	ArrayFree(array any)
	ArraySize(array any) Int
	ArrayRange(array any, dimension Int) Int
	ArrayInitialize(array, value any) Int
	ArrayFill(array any, start, count Int, value any)
	ArrayInsert(target, source any, to, from, count Uint) bool
	ArrayCopy(target, source any, to, from, count Int) bool
	ArrayRemove(array any, start, count Uint) bool
	ArrayReverse(array any, start, count Uint) bool
	ArraySwap(array1, array2 any) bool
	ArrayCompare(array1, array2 any, start1, start2, count Int) Int
	ArraySort(array any) bool
	ArrayBsearch(array, value any) Int
	ArrayMaximum(array any, start, count Int) Int
	ArrayMinimum(array any, start, count Int) Int
	ArrayIsSeries(array any) bool
	ArrayGetAsSeries(array any) bool
	ArraySetAsSeries(array any, asSeries bool) bool
	ZeroMemory(entity any)
}

type ArraysStub struct{}

var _ Arrays = ArraysStub{}

func (self ArraysStub) ArrayPrint(array any, digits Uint, separator string,
	start, count, flags Ulong) {
	panic("types.Arrays.ArrayPrint is not implemented")
}

func (self ArraysStub) ArrayIsDynamic(array any) bool {
	panic("types.Arrays.ArrayIsDynamic is not implemented")
}

func (self ArraysStub) ArrayResize(array any, size, reserve Int) Int {
	panic("types.Arrays.ArrayResize is not implemented")
}

func (self ArraysStub) ArrayFree(array any) {
	panic("types.Arrays.ArrayFree is not implemented")
}

func (self ArraysStub) ArraySize(array any) Int {
	panic("types.Arrays.ArraySize is not implemented")
}

func (self ArraysStub) ArrayRange(array any, dimension Int) Int {
	panic("types.Arrays.ArrayRange is not implemented")
}

func (self ArraysStub) ArrayInitialize(array, value any) Int {
	panic("types.Arrays.ArrayInitialize is not implemented")
}

func (self ArraysStub) ArrayFill(array any, start, count Int, value any) {
	panic("types.Arrays.ArrayFill is not implemented")
}

func (self ArraysStub) ArrayInsert(target, source any, to, from, count Uint) bool {
	panic("types.Arrays.ArrayInsert is not implemented")
}

func (self ArraysStub) ArrayCopy(target, source any, to, from, count Int) bool {
	panic("types.Arrays.ArrayCopy is not implemented")
}

func (self ArraysStub) ArrayRemove(array any, start, count Uint) bool {
	panic("types.Arrays.ArrayRemove is not implemented")
}

func (self ArraysStub) ArrayReverse(array any, start, count Uint) bool {
	panic("types.Arrays.ArrayReverse is not implemented")
}

func (self ArraysStub) ArraySwap(array1, array2 any) bool {
	panic("types.Arrays.ArraySwap is not implemented")
}

func (self ArraysStub) ArrayCompare(array1, array2 any, start1, start2, count Int) Int {
	panic("types.Arrays.ArrayCompare is not implemented")
}

func (self ArraysStub) ArraySort(array any) bool {
	panic("types.Arrays.ArraySort is not implemented")
}

func (self ArraysStub) ArrayBsearch(array, value any) Int {
	panic("types.Arrays.ArrayBsearch is not implemented")
}

func (self ArraysStub) ArrayMaximum(array any, start, count Int) Int {
	panic("types.Arrays.ArrayMaximum is not implemented")
}

func (self ArraysStub) ArrayMinimum(array any, start, count Int) Int {
	panic("types.Arrays.ArrayMinimum is not implemented")
}

func (self ArraysStub) ArrayIsSeries(array any) bool {
	panic("types.Arrays.ArrayIsSeries is not implemented")
}

func (self ArraysStub) ArrayGetAsSeries(array any) bool {
	panic("types.Arrays.ArrayGetAsSeries is not implemented")
}

func (self ArraysStub) ArraySetAsSeries(array any, asSeries bool) bool {
	panic("types.Arrays.ArraySetAsSeries is not implemented")
}

func (self ArraysStub) ZeroMemory(entity any) {
	panic("types.Arrays.ZeroMemory is not implemented")
}
