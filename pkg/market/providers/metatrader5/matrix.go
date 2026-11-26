package metatrader5

type EnumMatrixNorm Int
type EnumRegressionMetric Int

type Matrix[T Scalar] interface {
	Eye(rows, cols Ulong, diagonal Int) Matrix[T]
	Tri(rows, cols Ulong, diagonal Int) Matrix[T]
	Identity(rows, cols Ulong) Matrix[T]
	Ones(rows, cols Ulong) Matrix[T]
	Zeros(rows, cols Ulong) Matrix[T]
	Full(rows, cols Ulong, value Double) Matrix[T]
	SetIdentity()
	Init(rows, cols Ulong, rule any, args ...any)
	Fill(value T)
	Copy(source Matrix[T]) bool
	Assign(source Matrix[T]) bool
	AssignArray(array []T) bool
	AssignVector(v Vector[T]) bool
	Swap(vec Vector[T]) bool
	SwapMatrix(vec Matrix[T]) bool
	SwapArray(arr *[]T) bool
	CopyRates(symbol string, tf EnumTimeframes, ratesMask, start, count Ulong) bool
	CopyRatesFrom(symbol string, tf EnumTimeframes, ratesMask Ulong, from Datetime, count Ulong) bool
	CopyRatesRange(symbol string, tf EnumTimeframes, ratesMask Ulong, from, to Datetime) bool
	CopyTicks(symbol string, flags Uint, fromMsc Ulong, count Uint) bool
	CopyTicksRange(symbol string, flags Uint, fromMsc, toMsc Ulong) bool
	Transpose() Matrix[T]
	Col(n Ulong) Vector[T]
	SetCol(v Vector[T], n Ulong)
	Row(n Ulong) Vector[T]
	SetRow(v Vector[T], n Ulong)
	Diag(n Int) Vector[T]
	SetDiag(v Vector[T], n Int)
	TriL(n Int) Matrix[T]
	TriU(n Int) Matrix[T]
	SwapCols(n1, n2 Ulong) bool
	SwapRows(n1, n2 Ulong) bool
	Flat(i Ulong) T
	SetFlat(i Ulong, value T) bool
	Resize(rows, cols, reserve Ulong) bool
	Reshape(rows, cols Ulong)
	Compare(m Matrix[T], epsilon T) Ulong
	CompareByDigits(m Matrix[T], digits Int) Ulong
	Split(nparts Ulong, axis Int, splitted *[]Matrix[T]) bool
	SplitSizes(parts []Ulong, axis Int, splitted *[]Matrix[T])
	Hsplit(nparts Ulong, splitted *[]Matrix[T]) bool
	HsplitSizes(parts []Ulong, splitted *[]Matrix[T])
	Vsplit(nparts Ulong, splitted *[]Matrix[T]) bool
	VsplitSizes(parts []Ulong, splitted *[]Matrix[T])
	Sort(compare any, context T)
	SortAxis(axis Int, compare any, context T)
	SortIndexes(compare any, context T) Matrix[T]
	SortAxisIndexes(axis Int, compare any, context T) Matrix[T]
	Clip(minimum, maximum T) bool
	MatMul(m Matrix[T]) Matrix[T]
	Power(power Int) Matrix[T]
	Inner(m Matrix[T]) Matrix[T]
	Outer(m Matrix[T]) Matrix[T]
	Kron(m Matrix[T]) Matrix[T]
	KronVector(v Vector[T]) Matrix[T]
	CorrCoef(rows bool) Matrix[T]
	Cov(rows bool) Matrix[T]
	Cholesky(l Matrix[T]) bool
	Eig(eigenVectors Matrix[T], eigenValues Vector[T]) bool
	EigVals(eigenValues Vector[T]) bool
	LU(l, u Matrix[T]) bool
	LUP(l, u, p Matrix[T]) bool
	QR(q, r Matrix[T]) bool
	SVD(u, v Matrix[T], singularValues Vector[T]) bool
	ArgMax() Ulong
	ArgMaxAxis(axis Int) Vector[T]
	ArgMin() Ulong
	ArgMinAxis(axis Int) Vector[T]
	Max() T
	MaxAxis(axis Int) Vector[T]
	Min() T
	MinAxis(axis Int) Vector[T]
	Ptp() T
	PtpAxis(axis Int) Vector[T]
	Sum() T
	SumAxis(axis Int) Vector[T]
	Prod() T
	ProdAxis(axis Int) Vector[T]
	CumSum() Vector[T]
	CumSumAxis(axis Int) Matrix[T]
	CumProd() Vector[T]
	CumProdAxis(axis Int) Matrix[T]
	Median() T
	MedianAxis(axis Int) Vector[T]
	Mean() T
	MeanAxis(axis Int) Vector[T]
	Average(weights Matrix[T]) T
	AverageAxis(weights Matrix[T], axis Int) Vector[T]
	Std() T
	StdAxis(axis Int) Vector[T]
	Var() T
	VarAxis(axis Int) Vector[T]
	Percentile(percent Int) T
	PercentileAxis(percent, axis Int) Vector[T]
	Quantile(quantile Double) T
	QuantileAxis(quantile Double, axis Int) Vector[T]
	RegressionMetric(matrixTrue Matrix[T], metric EnumRegressionMetric) T
	RegressionMetricAxis(matrixTrue Matrix[T], metric EnumRegressionMetric, axis Int) Vector[T]
	Rows() Ulong
	Cols() Ulong
	Norm(norm EnumMatrixNorm) Double
	Cond(norm EnumMatrixNorm) Double
	Det() Double
	SLogDet(sign *Int) Double
	Trace() Double
	Rank() Int
	Spectrum() Vector[T]
	Solve(b Vector[T]) Vector[T]
	LstSq(b Vector[T]) Vector[T]
	Inv() Matrix[T]
	PInv() Matrix[T]
	Activation(out Matrix[T], activation EnumActivationFunction) bool
	Derivative(out Matrix[T], loss EnumActivationFunction) bool
	Loss(target Matrix[T], loss EnumLossFunction) T
}

type MatrixStub[T Scalar] struct{}

const (
	MatrixNormFrobenius EnumMatrixNorm = iota
	MatrixNormSpectral
	MatrixNormNuclear
	MatrixNormInf
	MatrixNormMinusInf
	MatrixNormP1
	MatrixNormMinusP1
	MatrixNormP2
	MatrixNormMinusP2
)

const (
	RegressionMae EnumRegressionMetric = iota
	RegressionMse
	RegressionRmse
	RegressionR2
	RegressionMape
	RegressionMspe
	RegressionRmsle
)

var (
	_ Matrix[Double]  = MatrixStub[Double]{}
	_ Matrix[Float]   = MatrixStub[Float]{}
	_ Matrix[Complex] = MatrixStub[Complex]{}
)

func (self MatrixStub[T]) Eye(rows, cols Ulong, diagonal Int) Matrix[T] {
	panic("metatrader5.Matrix.Eye is not implemented")
}

func (self MatrixStub[T]) Tri(rows, cols Ulong, diagonal Int) Matrix[T] {
	panic("metatrader5.Matrix.Tri is not implemented")
}

func (self MatrixStub[T]) Identity(rows, cols Ulong) Matrix[T] {
	panic("metatrader5.Matrix.Identity is not implemented")
}

func (self MatrixStub[T]) Ones(rows, cols Ulong) Matrix[T] {
	panic("metatrader5.Matrix.Ones is not implemented")
}

func (self MatrixStub[T]) Zeros(rows, cols Ulong) Matrix[T] {
	panic("metatrader5.Matrix.Zeros is not implemented")
}

func (self MatrixStub[T]) Full(rows, cols Ulong, value Double) Matrix[T] {
	panic("metatrader5.Matrix.Full is not implemented")
}

func (self MatrixStub[T]) SetIdentity() {
	panic("metatrader5.Matrix.SetIdentity is not implemented")
}

func (self MatrixStub[T]) Init(rows, cols Ulong, rule any, args ...any) {
	panic("metatrader5.Matrix.Init is not implemented")
}

func (self MatrixStub[T]) Fill(value T) {
	panic("metatrader5.Matrix.Fill is not implemented")
}

func (self MatrixStub[T]) Copy(source Matrix[T]) bool {
	panic("metatrader5.Matrix.Copy is not implemented")
}

func (self MatrixStub[T]) Assign(source Matrix[T]) bool {
	panic("metatrader5.Matrix.Assign is not implemented")
}

func (self MatrixStub[T]) AssignArray(array []T) bool {
	panic("metatrader5.Matrix.AssignArray is not implemented")
}

func (self MatrixStub[T]) AssignVector(v Vector[T]) bool {
	panic("metatrader5.Matrix.AssignVector is not implemented")
}

func (self MatrixStub[T]) Swap(vec Vector[T]) bool {
	panic("metatrader5.Matrix.Swap is not implemented")
}

func (self MatrixStub[T]) SwapMatrix(vec Matrix[T]) bool {
	panic("metatrader5.Matrix.SwapMatrix is not implemented")
}

func (self MatrixStub[T]) SwapArray(arr *[]T) bool {
	panic("metatrader5.Matrix.SwapArray is not implemented")
}

func (self MatrixStub[T]) CopyRates(symbol string, tf EnumTimeframes,
	ratesMask, start, count Ulong) bool {
	panic("metatrader5.Matrix.CopyRates is not implemented")
}

func (self MatrixStub[T]) CopyRatesFrom(symbol string, tf EnumTimeframes, ratesMask Ulong,
	from Datetime, count Ulong) bool {
	panic("metatrader5.Matrix.CopyRatesFrom is not implemented")
}

func (self MatrixStub[T]) CopyRatesRange(symbol string, tf EnumTimeframes, ratesMask Ulong,
	from, to Datetime) bool {
	panic("metatrader5.Matrix.CopyRatesRange is not implemented")
}

func (self MatrixStub[T]) CopyTicks(symbol string, flags Uint, fromMsc Ulong, count Uint) bool {
	panic("metatrader5.Matrix.CopyTicks is not implemented")
}

func (self MatrixStub[T]) CopyTicksRange(symbol string, flags Uint, fromMsc, toMsc Ulong) bool {
	panic("metatrader5.Matrix.CopyTicksRange is not implemented")
}

func (self MatrixStub[T]) Transpose() Matrix[T] {
	panic("metatrader5.Matrix.Transpose is not implemented")
}

func (self MatrixStub[T]) Col(n Ulong) Vector[T] {
	panic("metatrader5.Matrix.Col is not implemented")
}

func (self MatrixStub[T]) SetCol(v Vector[T], n Ulong) {
	panic("metatrader5.Matrix.SetCol is not implemented")
}

func (self MatrixStub[T]) Row(n Ulong) Vector[T] {
	panic("metatrader5.Matrix.Row is not implemented")
}

func (self MatrixStub[T]) SetRow(v Vector[T], n Ulong) {
	panic("metatrader5.Matrix.SetRow is not implemented")
}

func (self MatrixStub[T]) Diag(n Int) Vector[T] {
	panic("metatrader5.Matrix.Diag is not implemented")
}

func (self MatrixStub[T]) SetDiag(v Vector[T], n Int) {
	panic("metatrader5.Matrix.SetDiag is not implemented")
}

func (self MatrixStub[T]) TriL(n Int) Matrix[T] {
	panic("metatrader5.Matrix.TriL is not implemented")
}

func (self MatrixStub[T]) TriU(n Int) Matrix[T] {
	panic("metatrader5.Matrix.TriU is not implemented")
}

func (self MatrixStub[T]) SwapCols(n1, n2 Ulong) bool {
	panic("metatrader5.Matrix.SwapCols is not implemented")
}

func (self MatrixStub[T]) SwapRows(n1, n2 Ulong) bool {
	panic("metatrader5.Matrix.SwapRows is not implemented")
}

func (self MatrixStub[T]) Flat(i Ulong) T {
	panic("metatrader5.Matrix.Flat is not implemented")
}

func (self MatrixStub[T]) SetFlat(i Ulong, value T) bool {
	panic("metatrader5.Matrix.SetFlat is not implemented")
}

func (self MatrixStub[T]) Resize(rows, cols, reserve Ulong) bool {
	panic("metatrader5.Matrix.Resize is not implemented")
}

func (self MatrixStub[T]) Reshape(rows, cols Ulong) {
	panic("metatrader5.Matrix.Reshape is not implemented")
}

func (self MatrixStub[T]) Compare(m Matrix[T], epsilon T) Ulong {
	panic("metatrader5.Matrix.Compare is not implemented")
}

func (self MatrixStub[T]) CompareByDigits(m Matrix[T], digits Int) Ulong {
	panic("metatrader5.Matrix.CompareByDigits is not implemented")
}

func (self MatrixStub[T]) Split(nparts Ulong, axis Int, splitted *[]Matrix[T]) bool {
	panic("metatrader5.Matrix.Split is not implemented")
}

func (self MatrixStub[T]) SplitSizes(parts []Ulong, axis Int, splitted *[]Matrix[T]) {
	panic("metatrader5.Matrix.SplitSizes is not implemented")
}

func (self MatrixStub[T]) Hsplit(nparts Ulong, splitted *[]Matrix[T]) bool {
	panic("metatrader5.Matrix.Hsplit is not implemented")
}

func (self MatrixStub[T]) HsplitSizes(parts []Ulong, splitted *[]Matrix[T]) {
	panic("metatrader5.Matrix.HsplitSizes is not implemented")
}

func (self MatrixStub[T]) Vsplit(nparts Ulong, splitted *[]Matrix[T]) bool {
	panic("metatrader5.Matrix.Vsplit is not implemented")
}

func (self MatrixStub[T]) VsplitSizes(parts []Ulong, splitted *[]Matrix[T]) {
	panic("metatrader5.Matrix.VsplitSizes is not implemented")
}

func (self MatrixStub[T]) Sort(compare any, context T) {
	panic("metatrader5.Matrix.Sort is not implemented")
}

func (self MatrixStub[T]) SortAxis(axis Int, compare any, context T) {
	panic("metatrader5.Matrix.SortAxis is not implemented")
}

func (self MatrixStub[T]) SortIndexes(compare any, context T) Matrix[T] {
	panic("metatrader5.Matrix.SortIndexes is not implemented")
}

func (self MatrixStub[T]) SortAxisIndexes(axis Int, compare any, context T) Matrix[T] {
	panic("metatrader5.Matrix.SortAxisIndexes is not implemented")
}

func (self MatrixStub[T]) Clip(minimum, maximum T) bool {
	panic("metatrader5.Matrix.Clip is not implemented")
}

func (self MatrixStub[T]) MatMul(m Matrix[T]) Matrix[T] {
	panic("metatrader5.Matrix.MatMul is not implemented")
}

func (self MatrixStub[T]) Power(power Int) Matrix[T] {
	panic("metatrader5.Matrix.Power is not implemented")
}

func (self MatrixStub[T]) Inner(m Matrix[T]) Matrix[T] {
	panic("metatrader5.Matrix.Inner is not implemented")
}

func (self MatrixStub[T]) Outer(m Matrix[T]) Matrix[T] {
	panic("metatrader5.Matrix.Outer is not implemented")
}

func (self MatrixStub[T]) Kron(m Matrix[T]) Matrix[T] {
	panic("metatrader5.Matrix.Kron is not implemented")
}

func (self MatrixStub[T]) KronVector(v Vector[T]) Matrix[T] {
	panic("metatrader5.Matrix.KronVector is not implemented")
}

func (self MatrixStub[T]) CorrCoef(rows bool) Matrix[T] {
	panic("metatrader5.Matrix.CorrCoef is not implemented")
}

func (self MatrixStub[T]) Cov(rows bool) Matrix[T] {
	panic("metatrader5.Matrix.Cov is not implemented")
}

func (self MatrixStub[T]) Cholesky(l Matrix[T]) bool {
	panic("metatrader5.Matrix.Cholesky is not implemented")
}

func (self MatrixStub[T]) Eig(eigenVectors Matrix[T], eigenValues Vector[T]) bool {
	panic("metatrader5.Matrix.Eig is not implemented")
}

func (self MatrixStub[T]) EigVals(eigenValues Vector[T]) bool {
	panic("metatrader5.Matrix.EigVals is not implemented")
}

func (self MatrixStub[T]) LU(l, u Matrix[T]) bool {
	panic("metatrader5.Matrix.LU is not implemented")
}

func (self MatrixStub[T]) LUP(l, u, p Matrix[T]) bool {
	panic("metatrader5.Matrix.LUP is not implemented")
}

func (self MatrixStub[T]) QR(q, r Matrix[T]) bool {
	panic("metatrader5.Matrix.QR is not implemented")
}

func (self MatrixStub[T]) SVD(u, v Matrix[T], singularValues Vector[T]) bool {
	panic("metatrader5.Matrix.SVD is not implemented")
}

func (self MatrixStub[T]) ArgMax() Ulong {
	panic("metatrader5.Matrix.ArgMax is not implemented")
}

func (self MatrixStub[T]) ArgMaxAxis(axis Int) Vector[T] {
	panic("metatrader5.Matrix.ArgMaxAxis is not implemented")
}

func (self MatrixStub[T]) ArgMin() Ulong {
	panic("metatrader5.Matrix.ArgMin is not implemented")
}

func (self MatrixStub[T]) ArgMinAxis(axis Int) Vector[T] {
	panic("metatrader5.Matrix.ArgMinAxis is not implemented")
}

func (self MatrixStub[T]) Max() T {
	panic("metatrader5.Matrix.Max is not implemented")
}

func (self MatrixStub[T]) MaxAxis(axis Int) Vector[T] {
	panic("metatrader5.Matrix.MaxAxis is not implemented")
}

func (self MatrixStub[T]) Min() T {
	panic("metatrader5.Matrix.Min is not implemented")
}

func (self MatrixStub[T]) MinAxis(axis Int) Vector[T] {
	panic("metatrader5.Matrix.MinAxis is not implemented")
}

func (self MatrixStub[T]) Ptp() T {
	panic("metatrader5.Matrix.Ptp is not implemented")
}

func (self MatrixStub[T]) PtpAxis(axis Int) Vector[T] {
	panic("metatrader5.Matrix.PtpAxis is not implemented")
}

func (self MatrixStub[T]) Sum() T {
	panic("metatrader5.Matrix.Sum is not implemented")
}

func (self MatrixStub[T]) SumAxis(axis Int) Vector[T] {
	panic("metatrader5.Matrix.SumAxis is not implemented")
}

func (self MatrixStub[T]) Prod() T {
	panic("metatrader5.Matrix.Prod is not implemented")
}

func (self MatrixStub[T]) ProdAxis(axis Int) Vector[T] {
	panic("metatrader5.Matrix.ProdAxis is not implemented")
}

func (self MatrixStub[T]) CumSum() Vector[T] {
	panic("metatrader5.Matrix.CumSum is not implemented")
}

func (self MatrixStub[T]) CumSumAxis(axis Int) Matrix[T] {
	panic("metatrader5.Matrix.CumSumAxis is not implemented")
}

func (self MatrixStub[T]) CumProd() Vector[T] {
	panic("metatrader5.Matrix.CumProd is not implemented")
}

func (self MatrixStub[T]) CumProdAxis(axis Int) Matrix[T] {
	panic("metatrader5.Matrix.CumProdAxis is not implemented")
}

func (self MatrixStub[T]) Median() T {
	panic("metatrader5.Matrix.Median is not implemented")
}

func (self MatrixStub[T]) MedianAxis(axis Int) Vector[T] {
	panic("metatrader5.Matrix.MedianAxis is not implemented")
}

func (self MatrixStub[T]) Mean() T {
	panic("metatrader5.Matrix.Mean is not implemented")
}

func (self MatrixStub[T]) MeanAxis(axis Int) Vector[T] {
	panic("metatrader5.Matrix.MeanAxis is not implemented")
}

func (self MatrixStub[T]) Average(weights Matrix[T]) T {
	panic("metatrader5.Matrix.Average is not implemented")
}

func (self MatrixStub[T]) AverageAxis(weights Matrix[T], axis Int) Vector[T] {
	panic("metatrader5.Matrix.AverageAxis is not implemented")
}

func (self MatrixStub[T]) Std() T {
	panic("metatrader5.Matrix.Std is not implemented")
}

func (self MatrixStub[T]) StdAxis(axis Int) Vector[T] {
	panic("metatrader5.Matrix.StdAxis is not implemented")
}

func (self MatrixStub[T]) Var() T {
	panic("metatrader5.Matrix.Var is not implemented")
}

func (self MatrixStub[T]) VarAxis(axis Int) Vector[T] {
	panic("metatrader5.Matrix.VarAxis is not implemented")
}

func (self MatrixStub[T]) Percentile(percent Int) T {
	panic("metatrader5.Matrix.Percentile is not implemented")
}

func (self MatrixStub[T]) PercentileAxis(percent, axis Int) Vector[T] {
	panic("metatrader5.Matrix.PercentileAxis is not implemented")
}

func (self MatrixStub[T]) Quantile(quantile Double) T {
	panic("metatrader5.Matrix.Quantile is not implemented")
}

func (self MatrixStub[T]) QuantileAxis(quantile Double, axis Int) Vector[T] {
	panic("metatrader5.Matrix.QuantileAxis is not implemented")
}

func (self MatrixStub[T]) RegressionMetric(matrixTrue Matrix[T], metric EnumRegressionMetric) T {
	panic("metatrader5.Matrix.RegressionMetric is not implemented")
}

func (self MatrixStub[T]) RegressionMetricAxis(matrixTrue Matrix[T], metric EnumRegressionMetric,
	axis Int) Vector[T] {
	panic("metatrader5.Matrix.RegressionMetricAxis is not implemented")
}

func (self MatrixStub[T]) Rows() Ulong {
	panic("metatrader5.Matrix.Rows is not implemented")
}

func (self MatrixStub[T]) Cols() Ulong {
	panic("metatrader5.Matrix.Cols is not implemented")
}

func (self MatrixStub[T]) Norm(norm EnumMatrixNorm) Double {
	panic("metatrader5.Matrix.Norm is not implemented")
}

func (self MatrixStub[T]) Cond(norm EnumMatrixNorm) Double {
	panic("metatrader5.Matrix.Cond is not implemented")
}

func (self MatrixStub[T]) Det() Double {
	panic("metatrader5.Matrix.Det is not implemented")
}

func (self MatrixStub[T]) SLogDet(sign *Int) Double {
	panic("metatrader5.Matrix.SLogDet is not implemented")
}

func (self MatrixStub[T]) Trace() Double {
	panic("metatrader5.Matrix.Trace is not implemented")
}

func (self MatrixStub[T]) Rank() Int {
	panic("metatrader5.Matrix.Rank is not implemented")
}

func (self MatrixStub[T]) Spectrum() Vector[T] {
	panic("metatrader5.Matrix.Spectrum is not implemented")
}

func (self MatrixStub[T]) Solve(b Vector[T]) Vector[T] {
	panic("metatrader5.Matrix.Solve is not implemented")
}

func (self MatrixStub[T]) LstSq(b Vector[T]) Vector[T] {
	panic("metatrader5.Matrix.LstSq is not implemented")
}

func (self MatrixStub[T]) Inv() Matrix[T] {
	panic("metatrader5.Matrix.Inv is not implemented")
}

func (self MatrixStub[T]) PInv() Matrix[T] {
	panic("metatrader5.Matrix.PInv is not implemented")
}

func (self MatrixStub[T]) Activation(out Matrix[T], activation EnumActivationFunction) bool {
	panic("metatrader5.Matrix.Activation is not implemented")
}

func (self MatrixStub[T]) Derivative(out Matrix[T], loss EnumActivationFunction) bool {
	panic("metatrader5.Matrix.Derivative is not implemented")
}

func (self MatrixStub[T]) Loss(target Matrix[T], loss EnumLossFunction) T {
	panic("metatrader5.Matrix.Loss is not implemented")
}
