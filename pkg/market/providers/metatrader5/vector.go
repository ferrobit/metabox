package metatrader5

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

const (
	CopyRatesOpen       EnumCopyRates = 1
	CopyRatesHigh       EnumCopyRates = 2
	CopyRatesLow        EnumCopyRates = 4
	CopyRatesClose      EnumCopyRates = 8
	CopyRatesTime       EnumCopyRates = 16
	CopyRatesVolumeTick EnumCopyRates = 32
	CopyRatesVolumeReal EnumCopyRates = 64
	CopyRatesSpread     EnumCopyRates = 128
	CopyRatesOhlc       EnumCopyRates = 15
	CopyRatesOhlct      EnumCopyRates = 31
)

const (
	CopyTicksInfo   EnumCopyTicks = 1
	CopyTicksTrade  EnumCopyTicks = 2
	CopyTicksAll    EnumCopyTicks = 3
	CopyTicksTimeMs EnumCopyTicks = 1 << 8
	CopyTicksBid    EnumCopyTicks = 1 << 9
	CopyTicksAsk    EnumCopyTicks = 1 << 10
	CopyTicksLast   EnumCopyTicks = 1 << 11
	CopyTicksVolume EnumCopyTicks = 1 << 12
	CopyTicksFlags  EnumCopyTicks = 1 << 13
)

const (
	VectorNormInf EnumVectorNorm = iota
	VectorNormMinusInf
	VectorNormP
)

const (
	VectorConvolveFull EnumVectorConvolve = iota
	VectorConvolveSame
	VectorConvolveValid
)

const (
	AfElu EnumActivationFunction = iota
	AfExp
	AfGelu
	AfHardSigmoid
	AfLinear
	AfLrelu
	AfRelu
	AfSelu
	AfSigmoid
	AfSoftmax
	AfSoftplus
	AfSoftsign
	AfSwish
	AfTanh
	AfTrelu
)

const (
	LossMse EnumLossFunction = iota
	LossMae
	LossCce
	LossBce
	LossMape
	LossMsle
	LossKld
	LossCosine
	LossPoisson
	LossHinge
	LossSqHinge
	LossCatHinge
	LossLogCosh
	LossHuber
)

var (
	_ Vector[Double]  = VectorStub[Double]{}
	_ Vector[Float]   = VectorStub[Float]{}
	_ Vector[Complex] = VectorStub[Complex]{}
)

func (self VectorStub[T]) Ones(size Ulong) Vector[T] {
	panic("metatrader5.Vector.Ones is not implemented")
}

func (self VectorStub[T]) Zeros(size Ulong) Vector[T] {
	panic("metatrader5.Vector.Zeros is not implemented")
}

func (self VectorStub[T]) Full(size Ulong, value Double) Vector[T] {
	panic("metatrader5.Vector.Full is not implemented")
}

func (self VectorStub[T]) Init(size Ulong, rule any, args ...any) {
	panic("metatrader5.Vector.Init is not implemented")
}

func (self VectorStub[T]) Fill(value T) {
	panic("metatrader5.Vector.Fill is not implemented")
}

func (self VectorStub[T]) Copy(source Vector[T]) bool {
	panic("metatrader5.Vector.Copy is not implemented")
}

func (self VectorStub[T]) Assign(array []T) bool {
	panic("metatrader5.Vector.Assign is not implemented")
}

func (self VectorStub[T]) AssignMatrix(m Matrix[T]) bool {
	panic("metatrader5.Vector.AssignMatrix is not implemented")
}

func (self VectorStub[T]) Swap(vec Vector[T]) bool {
	panic("metatrader5.Vector.Swap is not implemented")
}

func (self VectorStub[T]) SwapMatrix(vec Matrix[T]) bool {
	panic("metatrader5.Vector.SwapMatrix is not implemented")
}

func (self VectorStub[T]) SwapArray(arr *[]T) bool {
	panic("metatrader5.Vector.SwapArray is not implemented")
}

func (self VectorStub[T]) CopyRates(symbol string, tf EnumTimeframes,
	ratesMask, start, count Ulong) bool {
	panic("metatrader5.Vector.CopyRates is not implemented")
}

func (self VectorStub[T]) CopyRatesFrom(symbol string, tf EnumTimeframes, ratesMask Ulong,
	from Datetime, count Ulong) bool {
	panic("metatrader5.Vector.CopyRatesFrom is not implemented")
}

func (self VectorStub[T]) CopyRatesRange(symbol string, tf EnumTimeframes, ratesMask Ulong,
	from, to Datetime) bool {
	panic("metatrader5.Vector.CopyRatesRange is not implemented")
}

func (self VectorStub[T]) CopyTicks(symbol string, flags Uint, fromMsc Ulong, count Uint) bool {
	panic("metatrader5.Vector.CopyTicks is not implemented")
}

func (self VectorStub[T]) CopyTicksRange(symbol string, flags Uint, fromMsc, toMsc Ulong) bool {
	panic("metatrader5.Vector.CopyTicksRange is not implemented")
}

func (self VectorStub[T]) Resize(size, reserve Ulong) bool {
	panic("metatrader5.Vector.Resize is not implemented")
}

func (self VectorStub[T]) Compare(v Vector[T], epsilon T) Ulong {
	panic("metatrader5.Vector.Compare is not implemented")
}

func (self VectorStub[T]) CompareByDigits(v Vector[T], digits Int) Ulong {
	panic("metatrader5.Vector.CompareByDigits is not implemented")
}

func (self VectorStub[T]) Sort(compare any, context T) {
	panic("metatrader5.Vector.Sort is not implemented")
}

func (self VectorStub[T]) SortIndexes(compare any, context T) Vector[T] {
	panic("metatrader5.Vector.SortIndexes is not implemented")
}

func (self VectorStub[T]) Clip(minimum, maximum T) bool {
	panic("metatrader5.Vector.Clip is not implemented")
}

func (self VectorStub[T]) Dot(v Vector[T]) T {
	panic("metatrader5.Vector.Dot is not implemented")
}

func (self VectorStub[T]) Outer(v Vector[T]) Matrix[T] {
	panic("metatrader5.Vector.Outer is not implemented")
}

func (self VectorStub[T]) Kron(m Matrix[T]) Matrix[T] {
	panic("metatrader5.Vector.Kron is not implemented")
}

func (self VectorStub[T]) KronVector(v Vector[T]) Matrix[T] {
	panic("metatrader5.Vector.KronVector is not implemented")
}

func (self VectorStub[T]) Cov(v Vector[T]) Matrix[T] {
	panic("metatrader5.Vector.Cov is not implemented")
}

func (self VectorStub[T]) CorrCoef(v Vector[T]) T {
	panic("metatrader5.Vector.CorrCoef is not implemented")
}

func (self VectorStub[T]) Correlate(v Vector[T], mode EnumVectorConvolve) Vector[T] {
	panic("metatrader5.Vector.Correlate is not implemented")
}

func (self VectorStub[T]) Convolve(v Vector[T], mode EnumVectorConvolve) Vector[T] {
	panic("metatrader5.Vector.Convolve is not implemented")
}

func (self VectorStub[T]) ArgMax() Ulong {
	panic("metatrader5.Vector.ArgMax is not implemented")
}

func (self VectorStub[T]) ArgMin() Ulong {
	panic("metatrader5.Vector.ArgMin is not implemented")
}

func (self VectorStub[T]) Max() T {
	panic("metatrader5.Vector.Max is not implemented")
}

func (self VectorStub[T]) Min() T {
	panic("metatrader5.Vector.Min is not implemented")
}

func (self VectorStub[T]) Ptp() T {
	panic("metatrader5.Vector.Ptp is not implemented")
}

func (self VectorStub[T]) Sum() T {
	panic("metatrader5.Vector.Sum is not implemented")
}

func (self VectorStub[T]) Prod() T {
	panic("metatrader5.Vector.Prod is not implemented")
}

func (self VectorStub[T]) CumSum() Vector[T] {
	panic("metatrader5.Vector.CumSum is not implemented")
}

func (self VectorStub[T]) CumProd() Vector[T] {
	panic("metatrader5.Vector.CumProd is not implemented")
}

func (self VectorStub[T]) Median() T {
	panic("metatrader5.Vector.Median is not implemented")
}

func (self VectorStub[T]) Mean() T {
	panic("metatrader5.Vector.Mean is not implemented")
}

func (self VectorStub[T]) Average(weights Vector[T]) T {
	panic("metatrader5.Vector.Average is not implemented")
}

func (self VectorStub[T]) Std() T {
	panic("metatrader5.Vector.Std is not implemented")
}

func (self VectorStub[T]) Var() T {
	panic("metatrader5.Vector.Var is not implemented")
}

func (self VectorStub[T]) Percentile(percent Int) T {
	panic("metatrader5.Vector.Percentile is not implemented")
}

func (self VectorStub[T]) Quantile(quantile Double) T {
	panic("metatrader5.Vector.Quantile is not implemented")
}

func (self VectorStub[T]) RegressionMetric(vectorTrue Vector[T], metric EnumRegressionMetric) T {
	panic("metatrader5.Vector.RegressionMetric is not implemented")
}

func (self VectorStub[T]) Size() Ulong {
	panic("metatrader5.Vector.Size is not implemented")
}

func (self VectorStub[T]) Norm(norm EnumVectorNorm, normP Int) Double {
	panic("metatrader5.Vector.Norm is not implemented")
}

func (self VectorStub[T]) Activation(out Vector[T], activation EnumActivationFunction) bool {
	panic("metatrader5.Vector.Activation is not implemented")
}

func (self VectorStub[T]) Derivative(out Vector[T], loss EnumActivationFunction) bool {
	panic("metatrader5.Vector.Derivative is not implemented")
}

func (self VectorStub[T]) Loss(target Vector[T], loss EnumLossFunction) T {
	panic("metatrader5.Vector.Loss is not implemented")
}
