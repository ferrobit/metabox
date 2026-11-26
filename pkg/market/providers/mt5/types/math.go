package types

type EnumFpClass Int

type Math interface {
	MathAbs(value any) any
	Fabs(value any) any
	MathMax(value1, value2 any) any
	Fmax(value1, value2 any) any
	MathMin(value1, value2 any) any
	Fmin(value1, value2 any) any
	MathRound(value any) Double
	Round(value any) Double
	MathCeil(value any) Double
	Ceil(value any) Double
	MathFloor(value any) Double
	Floor(value any) Double
	MathMod(dividend, divider Double) Double
	Fmod(dividend, divider Double) Double
	MathPow(base, exponent Double) Double
	Pow(base, exponent Double) Double
	MathSqrt(value Double) Double
	Sqrt(value Double) Double
	MathExp(value Double) Double
	Exp(value Double) Double
	MathLog(value Double) Double
	Log(value Double) Double
	MathLog10(value Double) Double
	Log10(value Double) Double
	MathExpm1(value Double) Double
	Expm1(value Double) Double
	MathLog1p(value Double) Double
	Log1p(value Double) Double
	MathCos(value Double) Double
	Cos(value Double) Double
	MathSin(value Double) Double
	Sin(value Double) Double
	MathTan(value Double) Double
	Tan(value Double) Double
	MathArccos(value Double) Double
	Acos(value Double) Double
	MathArcsin(value Double) Double
	Asin(value Double) Double
	MathArctan(value Double) Double
	Atan(value Double) Double
	MathArctan2(y, x Double) Double
	Atan2(y, x Double) Double
	MathCosh(value Double) Double
	Cosh(value Double) Double
	MathSinh(value Double) Double
	Sinh(value Double) Double
	MathTanh(value Double) Double
	Tanh(value Double) Double
	MathArccosh(value Double) Double
	Acosh(value Double) Double
	MathArcsinh(value Double) Double
	Asinh(value Double) Double
	MathArctanh(value Double) Double
	Atanh(value Double) Double
	MathIsValidNumber(value Double) bool
	MathClassify(value Double) EnumFpClass
	MathSrand(seed Int)
	Srand(seed Int)
	MathRand() Int
	Rand() Int
	MathSwap(value any) any
}

type MathStub struct{}

var _ Math = MathStub{}

func (self MathStub) MathAbs(value any) any {
	panic("types.Math.MathAbs is not implemented")
}

func (self MathStub) Fabs(value any) any {
	panic("types.Math.Fabs is not implemented")
}

func (self MathStub) MathMax(value1, value2 any) any {
	panic("types.Math.MathMax is not implemented")
}

func (self MathStub) Fmax(value1, value2 any) any {
	panic("types.Math.Fmax is not implemented")
}

func (self MathStub) MathMin(value1, value2 any) any {
	panic("types.Math.MathMin is not implemented")
}

func (self MathStub) Fmin(value1, value2 any) any {
	panic("types.Math.Fmin is not implemented")
}

func (self MathStub) MathRound(value any) Double {
	panic("types.Math.MathRound is not implemented")
}

func (self MathStub) Round(value any) Double {
	panic("types.Math.Round is not implemented")
}

func (self MathStub) MathCeil(value any) Double {
	panic("types.Math.MathCeil is not implemented")
}

func (self MathStub) Ceil(value any) Double {
	panic("types.Math.Ceil is not implemented")
}

func (self MathStub) MathFloor(value any) Double {
	panic("types.Math.MathFloor is not implemented")
}

func (self MathStub) Floor(value any) Double {
	panic("types.Math.Floor is not implemented")
}

func (self MathStub) MathMod(dividend, divider Double) Double {
	panic("types.Math.MathMod is not implemented")
}

func (self MathStub) Fmod(dividend, divider Double) Double {
	panic("types.Math.Fmod is not implemented")
}

func (self MathStub) MathPow(base, exponent Double) Double {
	panic("types.Math.MathPow is not implemented")
}

func (self MathStub) Pow(base, exponent Double) Double {
	panic("types.Math.Pow is not implemented")
}

func (self MathStub) MathSqrt(value Double) Double {
	panic("types.Math.MathSqrt is not implemented")
}

func (self MathStub) Sqrt(value Double) Double {
	panic("types.Math.Sqrt is not implemented")
}

func (self MathStub) MathExp(value Double) Double {
	panic("types.Math.MathExp is not implemented")
}

func (self MathStub) Exp(value Double) Double {
	panic("types.Math.Exp is not implemented")
}

func (self MathStub) MathLog(value Double) Double {
	panic("types.Math.MathLog is not implemented")
}

func (self MathStub) Log(value Double) Double {
	panic("types.Math.Log is not implemented")
}

func (self MathStub) MathLog10(value Double) Double {
	panic("types.Math.MathLog10 is not implemented")
}

func (self MathStub) Log10(value Double) Double {
	panic("types.Math.Log10 is not implemented")
}

func (self MathStub) MathExpm1(value Double) Double {
	panic("types.Math.MathExpm1 is not implemented")
}

func (self MathStub) Expm1(value Double) Double {
	panic("types.Math.Expm1 is not implemented")
}

func (self MathStub) MathLog1p(value Double) Double {
	panic("types.Math.MathLog1p is not implemented")
}

func (self MathStub) Log1p(value Double) Double {
	panic("types.Math.Log1p is not implemented")
}

func (self MathStub) MathCos(value Double) Double {
	panic("types.Math.MathCos is not implemented")
}

func (self MathStub) Cos(value Double) Double {
	panic("types.Math.Cos is not implemented")
}

func (self MathStub) MathSin(value Double) Double {
	panic("types.Math.MathSin is not implemented")
}

func (self MathStub) Sin(value Double) Double {
	panic("types.Math.Sin is not implemented")
}

func (self MathStub) MathTan(value Double) Double {
	panic("types.Math.MathTan is not implemented")
}

func (self MathStub) Tan(value Double) Double {
	panic("types.Math.Tan is not implemented")
}

func (self MathStub) MathArccos(value Double) Double {
	panic("types.Math.MathArccos is not implemented")
}

func (self MathStub) Acos(value Double) Double {
	panic("types.Math.Acos is not implemented")
}

func (self MathStub) MathArcsin(value Double) Double {
	panic("types.Math.MathArcsin is not implemented")
}

func (self MathStub) Asin(value Double) Double {
	panic("types.Math.Asin is not implemented")
}

func (self MathStub) MathArctan(value Double) Double {
	panic("types.Math.MathArctan is not implemented")
}

func (self MathStub) Atan(value Double) Double {
	panic("types.Math.Atan is not implemented")
}

func (self MathStub) MathArctan2(y, x Double) Double {
	panic("types.Math.MathArctan2 is not implemented")
}

func (self MathStub) Atan2(y, x Double) Double {
	panic("types.Math.Atan2 is not implemented")
}

func (self MathStub) MathCosh(value Double) Double {
	panic("types.Math.MathCosh is not implemented")
}

func (self MathStub) Cosh(value Double) Double {
	panic("types.Math.Cosh is not implemented")
}

func (self MathStub) MathSinh(value Double) Double {
	panic("types.Math.MathSinh is not implemented")
}

func (self MathStub) Sinh(value Double) Double {
	panic("types.Math.Sinh is not implemented")
}

func (self MathStub) MathTanh(value Double) Double {
	panic("types.Math.MathTanh is not implemented")
}

func (self MathStub) Tanh(value Double) Double {
	panic("types.Math.Tanh is not implemented")
}

func (self MathStub) MathArccosh(value Double) Double {
	panic("types.Math.MathArccosh is not implemented")
}

func (self MathStub) Acosh(value Double) Double {
	panic("types.Math.Acosh is not implemented")
}

func (self MathStub) MathArcsinh(value Double) Double {
	panic("types.Math.MathArcsinh is not implemented")
}

func (self MathStub) Asinh(value Double) Double {
	panic("types.Math.Asinh is not implemented")
}

func (self MathStub) MathArctanh(value Double) Double {
	panic("types.Math.MathArctanh is not implemented")
}

func (self MathStub) Atanh(value Double) Double {
	panic("types.Math.Atanh is not implemented")
}

func (self MathStub) MathIsValidNumber(value Double) bool {
	panic("types.Math.MathIsValidNumber is not implemented")
}

func (self MathStub) MathClassify(value Double) EnumFpClass {
	panic("types.Math.MathClassify is not implemented")
}

func (self MathStub) MathSrand(seed Int) {
	panic("types.Math.MathSrand is not implemented")
}

func (self MathStub) Srand(seed Int) {
	panic("types.Math.Srand is not implemented")
}

func (self MathStub) MathRand() Int {
	panic("types.Math.MathRand is not implemented")
}

func (self MathStub) Rand() Int {
	panic("types.Math.Rand is not implemented")
}

func (self MathStub) MathSwap(value any) any {
	panic("types.Math.MathSwap is not implemented")
}
