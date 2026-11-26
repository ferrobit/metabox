package types

type EnumCopyRates Int
type EnumCopyTicks Int
type EnumVectorNorm Int
type EnumVectorConvolve Int
type EnumActivationFunction Int
type EnumLossFunction Int

type Vector[T Scalar] interface {
	Ones(size Ulong) Vector[T]
	Zeros(size Ulong) Vector[T]
	Full(size Ulong, value Double) Vector[T]
	Init(size Ulong, rule any, args ...any)
	Fill(value T)
	Copy(source Vector[T]) bool
	Assign(array []T) bool
	AssignMatrix(m Matrix[T]) bool
	Swap(vec Vector[T]) bool
	SwapMatrix(vec Matrix[T]) bool
	SwapArray(arr *[]T) bool
	CopyRates(symbol string, tf EnumTimeframes, ratesMask, start, count Ulong) bool
	CopyRatesFrom(symbol string, tf EnumTimeframes, ratesMask Ulong, from Datetime, count Ulong) bool
	CopyRatesRange(symbol string, tf EnumTimeframes, ratesMask Ulong, from, to Datetime) bool
	CopyTicks(symbol string, flags Uint, fromMsc Ulong, count Uint) bool
	CopyTicksRange(symbol string, flags Uint, fromMsc, toMsc Ulong) bool
	Resize(size, reserve Ulong) bool
	Compare(v Vector[T], epsilon T) Ulong
	CompareByDigits(v Vector[T], digits Int) Ulong
	Sort(compare any, context T)
	SortIndexes(compare any, context T) Vector[T]
	Clip(minimum, maximum T) bool
	Dot(v Vector[T]) T
	Outer(v Vector[T]) Matrix[T]
	Kron(m Matrix[T]) Matrix[T]
	KronVector(v Vector[T]) Matrix[T]
	Cov(v Vector[T]) Matrix[T]
	CorrCoef(v Vector[T]) T
	Correlate(v Vector[T], mode EnumVectorConvolve) Vector[T]
	Convolve(v Vector[T], mode EnumVectorConvolve) Vector[T]
	ArgMax() Ulong
	ArgMin() Ulong
	Max() T
	Min() T
	Ptp() T
	Sum() T
	Prod() T
	CumSum() Vector[T]
	CumProd() Vector[T]
	Median() T
	Mean() T
	Average(weights Vector[T]) T
	Std() T
	Var() T
	Percentile(percent Int) T
	Quantile(quantile Double) T
	RegressionMetric(vectorTrue Vector[T], metric EnumRegressionMetric) T
	Size() Ulong
	Norm(norm EnumVectorNorm, normP Int) Double
	Activation(out Vector[T], activation EnumActivationFunction) bool
	Derivative(out Vector[T], loss EnumActivationFunction) bool
	Loss(target Vector[T], loss EnumLossFunction) T
}

type VectorStub[T Scalar] struct{}

var (
	_ Vector[Double]  = VectorStub[Double]{}
	_ Vector[Float]   = VectorStub[Float]{}
	_ Vector[Complex] = VectorStub[Complex]{}
)

func (self VectorStub[T]) Ones(size Ulong) Vector[T] {
	panic("types.Vector.Ones is not implemented")
}

func (self VectorStub[T]) Zeros(size Ulong) Vector[T] {
	panic("types.Vector.Zeros is not implemented")
}

func (self VectorStub[T]) Full(size Ulong, value Double) Vector[T] {
	panic("types.Vector.Full is not implemented")
}

func (self VectorStub[T]) Init(size Ulong, rule any, args ...any) {
	panic("types.Vector.Init is not implemented")
}

func (self VectorStub[T]) Fill(value T) {
	panic("types.Vector.Fill is not implemented")
}

func (self VectorStub[T]) Copy(source Vector[T]) bool {
	panic("types.Vector.Copy is not implemented")
}

func (self VectorStub[T]) Assign(array []T) bool {
	panic("types.Vector.Assign is not implemented")
}

func (self VectorStub[T]) AssignMatrix(m Matrix[T]) bool {
	panic("types.Vector.AssignMatrix is not implemented")
}

func (self VectorStub[T]) Swap(vec Vector[T]) bool {
	panic("types.Vector.Swap is not implemented")
}

func (self VectorStub[T]) SwapMatrix(vec Matrix[T]) bool {
	panic("types.Vector.SwapMatrix is not implemented")
}

func (self VectorStub[T]) SwapArray(arr *[]T) bool {
	panic("types.Vector.SwapArray is not implemented")
}

func (self VectorStub[T]) CopyRates(symbol string, tf EnumTimeframes,
	ratesMask, start, count Ulong) bool {
	panic("types.Vector.CopyRates is not implemented")
}

func (self VectorStub[T]) CopyRatesFrom(symbol string, tf EnumTimeframes, ratesMask Ulong,
	from Datetime, count Ulong) bool {
	panic("types.Vector.CopyRatesFrom is not implemented")
}

func (self VectorStub[T]) CopyRatesRange(symbol string, tf EnumTimeframes, ratesMask Ulong,
	from, to Datetime) bool {
	panic("types.Vector.CopyRatesRange is not implemented")
}

func (self VectorStub[T]) CopyTicks(symbol string, flags Uint, fromMsc Ulong, count Uint) bool {
	panic("types.Vector.CopyTicks is not implemented")
}

func (self VectorStub[T]) CopyTicksRange(symbol string, flags Uint, fromMsc, toMsc Ulong) bool {
	panic("types.Vector.CopyTicksRange is not implemented")
}

func (self VectorStub[T]) Resize(size, reserve Ulong) bool {
	panic("types.Vector.Resize is not implemented")
}

func (self VectorStub[T]) Compare(v Vector[T], epsilon T) Ulong {
	panic("types.Vector.Compare is not implemented")
}

func (self VectorStub[T]) CompareByDigits(v Vector[T], digits Int) Ulong {
	panic("types.Vector.CompareByDigits is not implemented")
}

func (self VectorStub[T]) Sort(compare any, context T) {
	panic("types.Vector.Sort is not implemented")
}

func (self VectorStub[T]) SortIndexes(compare any, context T) Vector[T] {
	panic("types.Vector.SortIndexes is not implemented")
}

func (self VectorStub[T]) Clip(minimum, maximum T) bool {
	panic("types.Vector.Clip is not implemented")
}

func (self VectorStub[T]) Dot(v Vector[T]) T {
	panic("types.Vector.Dot is not implemented")
}

func (self VectorStub[T]) Outer(v Vector[T]) Matrix[T] {
	panic("types.Vector.Outer is not implemented")
}

func (self VectorStub[T]) Kron(m Matrix[T]) Matrix[T] {
	panic("types.Vector.Kron is not implemented")
}

func (self VectorStub[T]) KronVector(v Vector[T]) Matrix[T] {
	panic("types.Vector.KronVector is not implemented")
}

func (self VectorStub[T]) Cov(v Vector[T]) Matrix[T] {
	panic("types.Vector.Cov is not implemented")
}

func (self VectorStub[T]) CorrCoef(v Vector[T]) T {
	panic("types.Vector.CorrCoef is not implemented")
}

func (self VectorStub[T]) Correlate(v Vector[T], mode EnumVectorConvolve) Vector[T] {
	panic("types.Vector.Correlate is not implemented")
}

func (self VectorStub[T]) Convolve(v Vector[T], mode EnumVectorConvolve) Vector[T] {
	panic("types.Vector.Convolve is not implemented")
}

func (self VectorStub[T]) ArgMax() Ulong {
	panic("types.Vector.ArgMax is not implemented")
}

func (self VectorStub[T]) ArgMin() Ulong {
	panic("types.Vector.ArgMin is not implemented")
}

func (self VectorStub[T]) Max() T {
	panic("types.Vector.Max is not implemented")
}

func (self VectorStub[T]) Min() T {
	panic("types.Vector.Min is not implemented")
}

func (self VectorStub[T]) Ptp() T {
	panic("types.Vector.Ptp is not implemented")
}

func (self VectorStub[T]) Sum() T {
	panic("types.Vector.Sum is not implemented")
}

func (self VectorStub[T]) Prod() T {
	panic("types.Vector.Prod is not implemented")
}

func (self VectorStub[T]) CumSum() Vector[T] {
	panic("types.Vector.CumSum is not implemented")
}

func (self VectorStub[T]) CumProd() Vector[T] {
	panic("types.Vector.CumProd is not implemented")
}

func (self VectorStub[T]) Median() T {
	panic("types.Vector.Median is not implemented")
}

func (self VectorStub[T]) Mean() T {
	panic("types.Vector.Mean is not implemented")
}

func (self VectorStub[T]) Average(weights Vector[T]) T {
	panic("types.Vector.Average is not implemented")
}

func (self VectorStub[T]) Std() T {
	panic("types.Vector.Std is not implemented")
}

func (self VectorStub[T]) Var() T {
	panic("types.Vector.Var is not implemented")
}

func (self VectorStub[T]) Percentile(percent Int) T {
	panic("types.Vector.Percentile is not implemented")
}

func (self VectorStub[T]) Quantile(quantile Double) T {
	panic("types.Vector.Quantile is not implemented")
}

func (self VectorStub[T]) RegressionMetric(vectorTrue Vector[T], metric EnumRegressionMetric) T {
	panic("types.Vector.RegressionMetric is not implemented")
}

func (self VectorStub[T]) Size() Ulong {
	panic("types.Vector.Size is not implemented")
}

func (self VectorStub[T]) Norm(norm EnumVectorNorm, normP Int) Double {
	panic("types.Vector.Norm is not implemented")
}

func (self VectorStub[T]) Activation(out Vector[T], activation EnumActivationFunction) bool {
	panic("types.Vector.Activation is not implemented")
}

func (self VectorStub[T]) Derivative(out Vector[T], loss EnumActivationFunction) bool {
	panic("types.Vector.Derivative is not implemented")
}

func (self VectorStub[T]) Loss(target Vector[T], loss EnumLossFunction) T {
	panic("types.Vector.Loss is not implemented")
}
