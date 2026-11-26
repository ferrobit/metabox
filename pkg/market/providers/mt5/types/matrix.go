package types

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

var (
	_ Matrix[Double]  = MatrixStub[Double]{}
	_ Matrix[Float]   = MatrixStub[Float]{}
	_ Matrix[Complex] = MatrixStub[Complex]{}
)

func (self MatrixStub[T]) Eye(rows, cols Ulong, diagonal Int) Matrix[T] {
	panic("types.Matrix.Eye is not implemented")
}

func (self MatrixStub[T]) Tri(rows, cols Ulong, diagonal Int) Matrix[T] {
	panic("types.Matrix.Tri is not implemented")
}

func (self MatrixStub[T]) Identity(rows, cols Ulong) Matrix[T] {
	panic("types.Matrix.Identity is not implemented")
}

func (self MatrixStub[T]) Ones(rows, cols Ulong) Matrix[T] {
	panic("types.Matrix.Ones is not implemented")
}

func (self MatrixStub[T]) Zeros(rows, cols Ulong) Matrix[T] {
	panic("types.Matrix.Zeros is not implemented")
}

func (self MatrixStub[T]) Full(rows, cols Ulong, value Double) Matrix[T] {
	panic("types.Matrix.Full is not implemented")
}

func (self MatrixStub[T]) SetIdentity() {
	panic("types.Matrix.SetIdentity is not implemented")
}

func (self MatrixStub[T]) Init(rows, cols Ulong, rule any, args ...any) {
	panic("types.Matrix.Init is not implemented")
}

func (self MatrixStub[T]) Fill(value T) {
	panic("types.Matrix.Fill is not implemented")
}

func (self MatrixStub[T]) Copy(source Matrix[T]) bool {
	panic("types.Matrix.Copy is not implemented")
}

func (self MatrixStub[T]) Assign(source Matrix[T]) bool {
	panic("types.Matrix.Assign is not implemented")
}

func (self MatrixStub[T]) AssignArray(array []T) bool {
	panic("types.Matrix.AssignArray is not implemented")
}

func (self MatrixStub[T]) AssignVector(v Vector[T]) bool {
	panic("types.Matrix.AssignVector is not implemented")
}

func (self MatrixStub[T]) Swap(vec Vector[T]) bool {
	panic("types.Matrix.Swap is not implemented")
}

func (self MatrixStub[T]) SwapMatrix(vec Matrix[T]) bool {
	panic("types.Matrix.SwapMatrix is not implemented")
}

func (self MatrixStub[T]) SwapArray(arr *[]T) bool {
	panic("types.Matrix.SwapArray is not implemented")
}

func (self MatrixStub[T]) CopyRates(symbol string, tf EnumTimeframes,
	ratesMask, start, count Ulong) bool {
	panic("types.Matrix.CopyRates is not implemented")
}

func (self MatrixStub[T]) CopyRatesFrom(symbol string, tf EnumTimeframes, ratesMask Ulong,
	from Datetime, count Ulong) bool {
	panic("types.Matrix.CopyRatesFrom is not implemented")
}

func (self MatrixStub[T]) CopyRatesRange(symbol string, tf EnumTimeframes, ratesMask Ulong,
	from, to Datetime) bool {
	panic("types.Matrix.CopyRatesRange is not implemented")
}

func (self MatrixStub[T]) CopyTicks(symbol string, flags Uint, fromMsc Ulong, count Uint) bool {
	panic("types.Matrix.CopyTicks is not implemented")
}

func (self MatrixStub[T]) CopyTicksRange(symbol string, flags Uint, fromMsc, toMsc Ulong) bool {
	panic("types.Matrix.CopyTicksRange is not implemented")
}

func (self MatrixStub[T]) Transpose() Matrix[T] {
	panic("types.Matrix.Transpose is not implemented")
}

func (self MatrixStub[T]) Col(n Ulong) Vector[T] {
	panic("types.Matrix.Col is not implemented")
}

func (self MatrixStub[T]) SetCol(v Vector[T], n Ulong) {
	panic("types.Matrix.SetCol is not implemented")
}

func (self MatrixStub[T]) Row(n Ulong) Vector[T] {
	panic("types.Matrix.Row is not implemented")
}

func (self MatrixStub[T]) SetRow(v Vector[T], n Ulong) {
	panic("types.Matrix.SetRow is not implemented")
}

func (self MatrixStub[T]) Diag(n Int) Vector[T] {
	panic("types.Matrix.Diag is not implemented")
}

func (self MatrixStub[T]) SetDiag(v Vector[T], n Int) {
	panic("types.Matrix.SetDiag is not implemented")
}

func (self MatrixStub[T]) TriL(n Int) Matrix[T] {
	panic("types.Matrix.TriL is not implemented")
}

func (self MatrixStub[T]) TriU(n Int) Matrix[T] {
	panic("types.Matrix.TriU is not implemented")
}

func (self MatrixStub[T]) SwapCols(n1, n2 Ulong) bool {
	panic("types.Matrix.SwapCols is not implemented")
}

func (self MatrixStub[T]) SwapRows(n1, n2 Ulong) bool {
	panic("types.Matrix.SwapRows is not implemented")
}

func (self MatrixStub[T]) Flat(i Ulong) T {
	panic("types.Matrix.Flat is not implemented")
}

func (self MatrixStub[T]) SetFlat(i Ulong, value T) bool {
	panic("types.Matrix.SetFlat is not implemented")
}

func (self MatrixStub[T]) Resize(rows, cols, reserve Ulong) bool {
	panic("types.Matrix.Resize is not implemented")
}

func (self MatrixStub[T]) Reshape(rows, cols Ulong) {
	panic("types.Matrix.Reshape is not implemented")
}

func (self MatrixStub[T]) Compare(m Matrix[T], epsilon T) Ulong {
	panic("types.Matrix.Compare is not implemented")
}

func (self MatrixStub[T]) CompareByDigits(m Matrix[T], digits Int) Ulong {
	panic("types.Matrix.CompareByDigits is not implemented")
}

func (self MatrixStub[T]) Split(nparts Ulong, axis Int, splitted *[]Matrix[T]) bool {
	panic("types.Matrix.Split is not implemented")
}

func (self MatrixStub[T]) SplitSizes(parts []Ulong, axis Int, splitted *[]Matrix[T]) {
	panic("types.Matrix.SplitSizes is not implemented")
}

func (self MatrixStub[T]) Hsplit(nparts Ulong, splitted *[]Matrix[T]) bool {
	panic("types.Matrix.Hsplit is not implemented")
}

func (self MatrixStub[T]) HsplitSizes(parts []Ulong, splitted *[]Matrix[T]) {
	panic("types.Matrix.HsplitSizes is not implemented")
}

func (self MatrixStub[T]) Vsplit(nparts Ulong, splitted *[]Matrix[T]) bool {
	panic("types.Matrix.Vsplit is not implemented")
}

func (self MatrixStub[T]) VsplitSizes(parts []Ulong, splitted *[]Matrix[T]) {
	panic("types.Matrix.VsplitSizes is not implemented")
}

func (self MatrixStub[T]) Sort(compare any, context T) {
	panic("types.Matrix.Sort is not implemented")
}

func (self MatrixStub[T]) SortAxis(axis Int, compare any, context T) {
	panic("types.Matrix.SortAxis is not implemented")
}

func (self MatrixStub[T]) SortIndexes(compare any, context T) Matrix[T] {
	panic("types.Matrix.SortIndexes is not implemented")
}

func (self MatrixStub[T]) SortAxisIndexes(axis Int, compare any, context T) Matrix[T] {
	panic("types.Matrix.SortAxisIndexes is not implemented")
}

func (self MatrixStub[T]) Clip(minimum, maximum T) bool {
	panic("types.Matrix.Clip is not implemented")
}

func (self MatrixStub[T]) MatMul(m Matrix[T]) Matrix[T] {
	panic("types.Matrix.MatMul is not implemented")
}

func (self MatrixStub[T]) Power(power Int) Matrix[T] {
	panic("types.Matrix.Power is not implemented")
}

func (self MatrixStub[T]) Inner(m Matrix[T]) Matrix[T] {
	panic("types.Matrix.Inner is not implemented")
}

func (self MatrixStub[T]) Outer(m Matrix[T]) Matrix[T] {
	panic("types.Matrix.Outer is not implemented")
}

func (self MatrixStub[T]) Kron(m Matrix[T]) Matrix[T] {
	panic("types.Matrix.Kron is not implemented")
}

func (self MatrixStub[T]) KronVector(v Vector[T]) Matrix[T] {
	panic("types.Matrix.KronVector is not implemented")
}

func (self MatrixStub[T]) CorrCoef(rows bool) Matrix[T] {
	panic("types.Matrix.CorrCoef is not implemented")
}

func (self MatrixStub[T]) Cov(rows bool) Matrix[T] {
	panic("types.Matrix.Cov is not implemented")
}

func (self MatrixStub[T]) Cholesky(l Matrix[T]) bool {
	panic("types.Matrix.Cholesky is not implemented")
}

func (self MatrixStub[T]) Eig(eigenVectors Matrix[T], eigenValues Vector[T]) bool {
	panic("types.Matrix.Eig is not implemented")
}

func (self MatrixStub[T]) EigVals(eigenValues Vector[T]) bool {
	panic("types.Matrix.EigVals is not implemented")
}

func (self MatrixStub[T]) LU(l, u Matrix[T]) bool {
	panic("types.Matrix.LU is not implemented")
}

func (self MatrixStub[T]) LUP(l, u, p Matrix[T]) bool {
	panic("types.Matrix.LUP is not implemented")
}

func (self MatrixStub[T]) QR(q, r Matrix[T]) bool {
	panic("types.Matrix.QR is not implemented")
}

func (self MatrixStub[T]) SVD(u, v Matrix[T], singularValues Vector[T]) bool {
	panic("types.Matrix.SVD is not implemented")
}

func (self MatrixStub[T]) ArgMax() Ulong {
	panic("types.Matrix.ArgMax is not implemented")
}

func (self MatrixStub[T]) ArgMaxAxis(axis Int) Vector[T] {
	panic("types.Matrix.ArgMaxAxis is not implemented")
}

func (self MatrixStub[T]) ArgMin() Ulong {
	panic("types.Matrix.ArgMin is not implemented")
}

func (self MatrixStub[T]) ArgMinAxis(axis Int) Vector[T] {
	panic("types.Matrix.ArgMinAxis is not implemented")
}

func (self MatrixStub[T]) Max() T {
	panic("types.Matrix.Max is not implemented")
}

func (self MatrixStub[T]) MaxAxis(axis Int) Vector[T] {
	panic("types.Matrix.MaxAxis is not implemented")
}

func (self MatrixStub[T]) Min() T {
	panic("types.Matrix.Min is not implemented")
}

func (self MatrixStub[T]) MinAxis(axis Int) Vector[T] {
	panic("types.Matrix.MinAxis is not implemented")
}

func (self MatrixStub[T]) Ptp() T {
	panic("types.Matrix.Ptp is not implemented")
}

func (self MatrixStub[T]) PtpAxis(axis Int) Vector[T] {
	panic("types.Matrix.PtpAxis is not implemented")
}

func (self MatrixStub[T]) Sum() T {
	panic("types.Matrix.Sum is not implemented")
}

func (self MatrixStub[T]) SumAxis(axis Int) Vector[T] {
	panic("types.Matrix.SumAxis is not implemented")
}

func (self MatrixStub[T]) Prod() T {
	panic("types.Matrix.Prod is not implemented")
}

func (self MatrixStub[T]) ProdAxis(axis Int) Vector[T] {
	panic("types.Matrix.ProdAxis is not implemented")
}

func (self MatrixStub[T]) CumSum() Vector[T] {
	panic("types.Matrix.CumSum is not implemented")
}

func (self MatrixStub[T]) CumSumAxis(axis Int) Matrix[T] {
	panic("types.Matrix.CumSumAxis is not implemented")
}

func (self MatrixStub[T]) CumProd() Vector[T] {
	panic("types.Matrix.CumProd is not implemented")
}

func (self MatrixStub[T]) CumProdAxis(axis Int) Matrix[T] {
	panic("types.Matrix.CumProdAxis is not implemented")
}

func (self MatrixStub[T]) Median() T {
	panic("types.Matrix.Median is not implemented")
}

func (self MatrixStub[T]) MedianAxis(axis Int) Vector[T] {
	panic("types.Matrix.MedianAxis is not implemented")
}

func (self MatrixStub[T]) Mean() T {
	panic("types.Matrix.Mean is not implemented")
}

func (self MatrixStub[T]) MeanAxis(axis Int) Vector[T] {
	panic("types.Matrix.MeanAxis is not implemented")
}

func (self MatrixStub[T]) Average(weights Matrix[T]) T {
	panic("types.Matrix.Average is not implemented")
}

func (self MatrixStub[T]) AverageAxis(weights Matrix[T], axis Int) Vector[T] {
	panic("types.Matrix.AverageAxis is not implemented")
}

func (self MatrixStub[T]) Std() T {
	panic("types.Matrix.Std is not implemented")
}

func (self MatrixStub[T]) StdAxis(axis Int) Vector[T] {
	panic("types.Matrix.StdAxis is not implemented")
}

func (self MatrixStub[T]) Var() T {
	panic("types.Matrix.Var is not implemented")
}

func (self MatrixStub[T]) VarAxis(axis Int) Vector[T] {
	panic("types.Matrix.VarAxis is not implemented")
}

func (self MatrixStub[T]) Percentile(percent Int) T {
	panic("types.Matrix.Percentile is not implemented")
}

func (self MatrixStub[T]) PercentileAxis(percent, axis Int) Vector[T] {
	panic("types.Matrix.PercentileAxis is not implemented")
}

func (self MatrixStub[T]) Quantile(quantile Double) T {
	panic("types.Matrix.Quantile is not implemented")
}

func (self MatrixStub[T]) QuantileAxis(quantile Double, axis Int) Vector[T] {
	panic("types.Matrix.QuantileAxis is not implemented")
}

func (self MatrixStub[T]) RegressionMetric(matrixTrue Matrix[T], metric EnumRegressionMetric) T {
	panic("types.Matrix.RegressionMetric is not implemented")
}

func (self MatrixStub[T]) RegressionMetricAxis(matrixTrue Matrix[T], metric EnumRegressionMetric,
	axis Int) Vector[T] {
	panic("types.Matrix.RegressionMetricAxis is not implemented")
}

func (self MatrixStub[T]) Rows() Ulong {
	panic("types.Matrix.Rows is not implemented")
}

func (self MatrixStub[T]) Cols() Ulong {
	panic("types.Matrix.Cols is not implemented")
}

func (self MatrixStub[T]) Norm(norm EnumMatrixNorm) Double {
	panic("types.Matrix.Norm is not implemented")
}

func (self MatrixStub[T]) Cond(norm EnumMatrixNorm) Double {
	panic("types.Matrix.Cond is not implemented")
}

func (self MatrixStub[T]) Det() Double {
	panic("types.Matrix.Det is not implemented")
}

func (self MatrixStub[T]) SLogDet(sign *Int) Double {
	panic("types.Matrix.SLogDet is not implemented")
}

func (self MatrixStub[T]) Trace() Double {
	panic("types.Matrix.Trace is not implemented")
}

func (self MatrixStub[T]) Rank() Int {
	panic("types.Matrix.Rank is not implemented")
}

func (self MatrixStub[T]) Spectrum() Vector[T] {
	panic("types.Matrix.Spectrum is not implemented")
}

func (self MatrixStub[T]) Solve(b Vector[T]) Vector[T] {
	panic("types.Matrix.Solve is not implemented")
}

func (self MatrixStub[T]) LstSq(b Vector[T]) Vector[T] {
	panic("types.Matrix.LstSq is not implemented")
}

func (self MatrixStub[T]) Inv() Matrix[T] {
	panic("types.Matrix.Inv is not implemented")
}

func (self MatrixStub[T]) PInv() Matrix[T] {
	panic("types.Matrix.PInv is not implemented")
}

func (self MatrixStub[T]) Activation(out Matrix[T], activation EnumActivationFunction) bool {
	panic("types.Matrix.Activation is not implemented")
}

func (self MatrixStub[T]) Derivative(out Matrix[T], loss EnumActivationFunction) bool {
	panic("types.Matrix.Derivative is not implemented")
}

func (self MatrixStub[T]) Loss(target Matrix[T], loss EnumLossFunction) T {
	panic("types.Matrix.Loss is not implemented")
}
