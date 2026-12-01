package math

import (
	stdmath "math"

	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: The blocks of one operand give a function of In: Ln is the natural logarithm, Log the
// decimal one, Round rounds half away from zero, Trunc drops the fraction, Sign is -1, 0 or 1, the
// angles are in radians. Const gives its Value.
type Neg[T Operand] struct {
	In struct {
		In *T
	}
	Out struct {
		Out T
	}
	operands operands
}
type Abs[T Operand] struct {
	In struct {
		In *T
	}
	Out struct {
		Out T
	}
	operands operands
}
type Sign[T Operand] struct {
	In struct {
		In *T
	}
	Out struct {
		Out T
	}
	operands operands
}
type Sqrt[T Operand] struct {
	In struct {
		In *T
	}
	Out struct {
		Out T
	}
	operands operands
}
type Ln[T Operand] struct {
	In struct {
		In *T
	}
	Out struct {
		Out T
	}
	operands operands
}
type Log[T Operand] struct {
	In struct {
		In *T
	}
	Out struct {
		Out T
	}
	operands operands
}
type Exp[T Operand] struct {
	In struct {
		In *T
	}
	Out struct {
		Out T
	}
	operands operands
}
type Floor[T Operand] struct {
	In struct {
		In *T
	}
	Out struct {
		Out T
	}
	operands operands
}
type Ceil[T Operand] struct {
	In struct {
		In *T
	}
	Out struct {
		Out T
	}
	operands operands
}
type Round[T Operand] struct {
	In struct {
		In *T
	}
	Out struct {
		Out T
	}
	operands operands
}
type Trunc[T Operand] struct {
	In struct {
		In *T
	}
	Out struct {
		Out T
	}
	operands operands
}
type Sin[T Operand] struct {
	In struct {
		In *T
	}
	Out struct {
		Out T
	}
	operands operands
}
type Cos[T Operand] struct {
	In struct {
		In *T
	}
	Out struct {
		Out T
	}
	operands operands
}
type Tan[T Operand] struct {
	In struct {
		In *T
	}
	Out struct {
		Out T
	}
	operands operands
}
type Asin[T Operand] struct {
	In struct {
		In *T
	}
	Out struct {
		Out T
	}
	operands operands
}
type Acos[T Operand] struct {
	In struct {
		In *T
	}
	Out struct {
		Out T
	}
	operands operands
}
type Atan[T Operand] struct {
	In struct {
		In *T
	}
	Out struct {
		Out T
	}
	operands operands
}
type Const struct {
	Conf struct {
		Value synapse.Double
	}
	Out struct {
		Out synapse.Double
	}
}

var (
	_ synapse.Block     = &Neg[synapse.Double]{}
	_ synapse.Block     = &Abs[synapse.Double]{}
	_ synapse.Block     = &Sign[synapse.Double]{}
	_ synapse.Block     = &Sqrt[synapse.Double]{}
	_ synapse.Block     = &Ln[synapse.Double]{}
	_ synapse.Block     = &Log[synapse.Double]{}
	_ synapse.Block     = &Exp[synapse.Double]{}
	_ synapse.Block     = &Floor[synapse.Double]{}
	_ synapse.Block     = &Ceil[synapse.Double]{}
	_ synapse.Block     = &Round[synapse.Double]{}
	_ synapse.Block     = &Trunc[synapse.Double]{}
	_ synapse.Block     = &Sin[synapse.Double]{}
	_ synapse.Block     = &Cos[synapse.Double]{}
	_ synapse.Block     = &Tan[synapse.Double]{}
	_ synapse.Block     = &Asin[synapse.Double]{}
	_ synapse.Block     = &Acos[synapse.Double]{}
	_ synapse.Block     = &Atan[synapse.Double]{}
	_ synapse.Block     = &Const{}
	_ synapse.Describer = &Neg[synapse.Double]{}
	_ synapse.Describer = &Abs[synapse.Double]{}
	_ synapse.Describer = &Sign[synapse.Double]{}
	_ synapse.Describer = &Sqrt[synapse.Double]{}
	_ synapse.Describer = &Ln[synapse.Double]{}
	_ synapse.Describer = &Log[synapse.Double]{}
	_ synapse.Describer = &Exp[synapse.Double]{}
	_ synapse.Describer = &Floor[synapse.Double]{}
	_ synapse.Describer = &Ceil[synapse.Double]{}
	_ synapse.Describer = &Round[synapse.Double]{}
	_ synapse.Describer = &Trunc[synapse.Double]{}
	_ synapse.Describer = &Sin[synapse.Double]{}
	_ synapse.Describer = &Cos[synapse.Double]{}
	_ synapse.Describer = &Tan[synapse.Double]{}
	_ synapse.Describer = &Asin[synapse.Double]{}
	_ synapse.Describer = &Acos[synapse.Double]{}
	_ synapse.Describer = &Atan[synapse.Double]{}
	_ synapse.Describer = &Const{}
)

func (self *Const) Init(init *synapse.Init) error {
	self.Out.Out = self.Conf.Value
	return nil
}

func (self *Const) Run() error {
	return nil
}

func (self *Const) Description() string {
	return "A number of the configuration."
}

func (self *Neg[T]) Init(init *synapse.Init) error {
	return bindUnary(&self.operands, init, self.In.In, &self.Out.Out, negate)
}

func (self *Neg[T]) Run() error {
	return self.operands.run()
}

func (self *Neg[T]) Free() {
	release(&self.operands, &self.Out.Out)
}

func (self *Neg[T]) Description() string {
	return "In with the other sign."
}

func (self *Abs[T]) Init(init *synapse.Init) error {
	return bindUnary(&self.operands, init, self.In.In, &self.Out.Out, stdmath.Abs)
}

func (self *Abs[T]) Run() error {
	return self.operands.run()
}

func (self *Abs[T]) Free() {
	release(&self.operands, &self.Out.Out)
}

func (self *Abs[T]) Description() string {
	return "The absolute value of In."
}

func (self *Sign[T]) Init(init *synapse.Init) error {
	return bindUnary(&self.operands, init, self.In.In, &self.Out.Out, sign)
}

func (self *Sign[T]) Run() error {
	return self.operands.run()
}

func (self *Sign[T]) Free() {
	release(&self.operands, &self.Out.Out)
}

func (self *Sign[T]) Description() string {
	return "The sign of In: -1, 0 or 1."
}

func (self *Sqrt[T]) Init(init *synapse.Init) error {
	return bindUnary(&self.operands, init, self.In.In, &self.Out.Out, stdmath.Sqrt)
}

func (self *Sqrt[T]) Run() error {
	return self.operands.run()
}

func (self *Sqrt[T]) Free() {
	release(&self.operands, &self.Out.Out)
}

func (self *Sqrt[T]) Description() string {
	return "The square root of In."
}

func (self *Ln[T]) Init(init *synapse.Init) error {
	return bindUnary(&self.operands, init, self.In.In, &self.Out.Out, stdmath.Log)
}

func (self *Ln[T]) Run() error {
	return self.operands.run()
}

func (self *Ln[T]) Free() {
	release(&self.operands, &self.Out.Out)
}

func (self *Ln[T]) Description() string {
	return "The natural logarithm of In."
}

func (self *Log[T]) Init(init *synapse.Init) error {
	return bindUnary(&self.operands, init, self.In.In, &self.Out.Out, stdmath.Log10)
}

func (self *Log[T]) Run() error {
	return self.operands.run()
}

func (self *Log[T]) Free() {
	release(&self.operands, &self.Out.Out)
}

func (self *Log[T]) Description() string {
	return "The decimal logarithm of In."
}

func (self *Exp[T]) Init(init *synapse.Init) error {
	return bindUnary(&self.operands, init, self.In.In, &self.Out.Out, stdmath.Exp)
}

func (self *Exp[T]) Run() error {
	return self.operands.run()
}

func (self *Exp[T]) Free() {
	release(&self.operands, &self.Out.Out)
}

func (self *Exp[T]) Description() string {
	return "e to the power of In."
}

func (self *Floor[T]) Init(init *synapse.Init) error {
	return bindUnary(&self.operands, init, self.In.In, &self.Out.Out, stdmath.Floor)
}

func (self *Floor[T]) Run() error {
	return self.operands.run()
}

func (self *Floor[T]) Free() {
	release(&self.operands, &self.Out.Out)
}

func (self *Floor[T]) Description() string {
	return "In rounded down."
}

func (self *Ceil[T]) Init(init *synapse.Init) error {
	return bindUnary(&self.operands, init, self.In.In, &self.Out.Out, stdmath.Ceil)
}

func (self *Ceil[T]) Run() error {
	return self.operands.run()
}

func (self *Ceil[T]) Free() {
	release(&self.operands, &self.Out.Out)
}

func (self *Ceil[T]) Description() string {
	return "In rounded up."
}

func (self *Round[T]) Init(init *synapse.Init) error {
	return bindUnary(&self.operands, init, self.In.In, &self.Out.Out, stdmath.Round)
}

func (self *Round[T]) Run() error {
	return self.operands.run()
}

func (self *Round[T]) Free() {
	release(&self.operands, &self.Out.Out)
}

func (self *Round[T]) Description() string {
	return "In rounded to the nearest whole number, a half away from zero."
}

func (self *Trunc[T]) Init(init *synapse.Init) error {
	return bindUnary(&self.operands, init, self.In.In, &self.Out.Out, stdmath.Trunc)
}

func (self *Trunc[T]) Run() error {
	return self.operands.run()
}

func (self *Trunc[T]) Free() {
	release(&self.operands, &self.Out.Out)
}

func (self *Trunc[T]) Description() string {
	return "In without its fraction."
}

func (self *Sin[T]) Init(init *synapse.Init) error {
	return bindUnary(&self.operands, init, self.In.In, &self.Out.Out, stdmath.Sin)
}

func (self *Sin[T]) Run() error {
	return self.operands.run()
}

func (self *Sin[T]) Free() {
	release(&self.operands, &self.Out.Out)
}

func (self *Sin[T]) Description() string {
	return "The sine of In, radians."
}

func (self *Cos[T]) Init(init *synapse.Init) error {
	return bindUnary(&self.operands, init, self.In.In, &self.Out.Out, stdmath.Cos)
}

func (self *Cos[T]) Run() error {
	return self.operands.run()
}

func (self *Cos[T]) Free() {
	release(&self.operands, &self.Out.Out)
}

func (self *Cos[T]) Description() string {
	return "The cosine of In, radians."
}

func (self *Tan[T]) Init(init *synapse.Init) error {
	return bindUnary(&self.operands, init, self.In.In, &self.Out.Out, stdmath.Tan)
}

func (self *Tan[T]) Run() error {
	return self.operands.run()
}

func (self *Tan[T]) Free() {
	release(&self.operands, &self.Out.Out)
}

func (self *Tan[T]) Description() string {
	return "The tangent of In, radians."
}

func (self *Asin[T]) Init(init *synapse.Init) error {
	return bindUnary(&self.operands, init, self.In.In, &self.Out.Out, stdmath.Asin)
}

func (self *Asin[T]) Run() error {
	return self.operands.run()
}

func (self *Asin[T]) Free() {
	release(&self.operands, &self.Out.Out)
}

func (self *Asin[T]) Description() string {
	return "The arcsine of In, radians."
}

func (self *Acos[T]) Init(init *synapse.Init) error {
	return bindUnary(&self.operands, init, self.In.In, &self.Out.Out, stdmath.Acos)
}

func (self *Acos[T]) Run() error {
	return self.operands.run()
}

func (self *Acos[T]) Free() {
	release(&self.operands, &self.Out.Out)
}

func (self *Acos[T]) Description() string {
	return "The arccosine of In, radians."
}

func (self *Atan[T]) Init(init *synapse.Init) error {
	return bindUnary(&self.operands, init, self.In.In, &self.Out.Out, stdmath.Atan)
}

func (self *Atan[T]) Run() error {
	return self.operands.run()
}

func (self *Atan[T]) Free() {
	release(&self.operands, &self.Out.Out)
}

func (self *Atan[T]) Description() string {
	return "The arctangent of In, radians."
}

func negate(value float64) float64 {
	return -value
}

func sign(value float64) float64 {
	if value > 0 {
		return 1
	} else if value < 0 {
		return -1
	}
	return value
}
