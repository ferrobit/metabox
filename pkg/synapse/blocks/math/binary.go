package math

import (
	stdmath "math"

	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: The blocks of two operands take A and B and give A op B: Mod is the remainder of A / B with
// the sign of A, Pow is A to the power of B, Min and Max the smaller and the larger one. Division
// by zero and the like give infinities and NaN, as the floats do. B that is not linked is the B of
// the configuration.
type Add[T, U Operand] struct {
	Conf struct {
		B synapse.Double `default:"0"`
	}
	In struct {
		A *T
		B *U `optional:"true"`
	}
	Out struct {
		Out T
	}
	operands operands
}
type Sub[T, U Operand] struct {
	Conf struct {
		B synapse.Double `default:"0"`
	}
	In struct {
		A *T
		B *U `optional:"true"`
	}
	Out struct {
		Out T
	}
	operands operands
}
type Mul[T, U Operand] struct {
	Conf struct {
		B synapse.Double `default:"1"`
	}
	In struct {
		A *T
		B *U `optional:"true"`
	}
	Out struct {
		Out T
	}
	operands operands
}
type Div[T, U Operand] struct {
	Conf struct {
		B synapse.Double `default:"1"`
	}
	In struct {
		A *T
		B *U `optional:"true"`
	}
	Out struct {
		Out T
	}
	operands operands
}
type Mod[T, U Operand] struct {
	Conf struct {
		B synapse.Double `default:"1"`
	}
	In struct {
		A *T
		B *U `optional:"true"`
	}
	Out struct {
		Out T
	}
	operands operands
}
type Pow[T, U Operand] struct {
	Conf struct {
		B synapse.Double `default:"2"`
	}
	In struct {
		A *T
		B *U `optional:"true"`
	}
	Out struct {
		Out T
	}
	operands operands
}
type Min[T, U Operand] struct {
	Conf struct {
		B synapse.Double `default:"0"`
	}
	In struct {
		A *T
		B *U `optional:"true"`
	}
	Out struct {
		Out T
	}
	operands operands
}
type Max[T, U Operand] struct {
	Conf struct {
		B synapse.Double `default:"0"`
	}
	In struct {
		A *T
		B *U `optional:"true"`
	}
	Out struct {
		Out T
	}
	operands operands
}

var (
	_ synapse.Block     = &Add[synapse.Double, synapse.Double]{}
	_ synapse.Block     = &Sub[synapse.Double, synapse.Double]{}
	_ synapse.Block     = &Mul[synapse.Double, synapse.Double]{}
	_ synapse.Block     = &Div[synapse.Double, synapse.Double]{}
	_ synapse.Block     = &Mod[synapse.Double, synapse.Double]{}
	_ synapse.Block     = &Pow[synapse.Double, synapse.Double]{}
	_ synapse.Block     = &Min[synapse.Double, synapse.Double]{}
	_ synapse.Block     = &Max[synapse.Double, synapse.Double]{}
	_ synapse.Describer = &Add[synapse.Double, synapse.Double]{}
	_ synapse.Describer = &Sub[synapse.Double, synapse.Double]{}
	_ synapse.Describer = &Mul[synapse.Double, synapse.Double]{}
	_ synapse.Describer = &Div[synapse.Double, synapse.Double]{}
	_ synapse.Describer = &Mod[synapse.Double, synapse.Double]{}
	_ synapse.Describer = &Pow[synapse.Double, synapse.Double]{}
	_ synapse.Describer = &Min[synapse.Double, synapse.Double]{}
	_ synapse.Describer = &Max[synapse.Double, synapse.Double]{}
)

func (self *Add[T, U]) Init(init *synapse.Init) error {
	return bind(&self.operands, self.In.A, self.In.B, &self.Out.Out, self.Conf.B, add)
}

func (self *Add[T, U]) Run() error {
	self.operands.run()
	return nil
}

func (self *Add[T, U]) Free() {
	release(&self.operands, &self.Out.Out)
}

func (self *Add[T, U]) Description() string {
	return "A + B of numbers, or of series point by point."
}

func (self *Sub[T, U]) Init(init *synapse.Init) error {
	return bind(&self.operands, self.In.A, self.In.B, &self.Out.Out, self.Conf.B, subtract)
}

func (self *Sub[T, U]) Run() error {
	self.operands.run()
	return nil
}

func (self *Sub[T, U]) Free() {
	release(&self.operands, &self.Out.Out)
}

func (self *Sub[T, U]) Description() string {
	return "A - B of numbers, or of series point by point."
}

func (self *Mul[T, U]) Init(init *synapse.Init) error {
	return bind(&self.operands, self.In.A, self.In.B, &self.Out.Out, self.Conf.B, multiply)
}

func (self *Mul[T, U]) Run() error {
	self.operands.run()
	return nil
}

func (self *Mul[T, U]) Free() {
	release(&self.operands, &self.Out.Out)
}

func (self *Mul[T, U]) Description() string {
	return "A * B of numbers, or of series point by point."
}

func (self *Div[T, U]) Init(init *synapse.Init) error {
	return bind(&self.operands, self.In.A, self.In.B, &self.Out.Out, self.Conf.B, divide)
}

func (self *Div[T, U]) Run() error {
	self.operands.run()
	return nil
}

func (self *Div[T, U]) Free() {
	release(&self.operands, &self.Out.Out)
}

func (self *Div[T, U]) Description() string {
	return "A / B of numbers, or of series point by point; a division by zero gives infinity or " +
		"NaN."
}

func (self *Mod[T, U]) Init(init *synapse.Init) error {
	return bind(&self.operands, self.In.A, self.In.B, &self.Out.Out, self.Conf.B, stdmath.Mod)
}

func (self *Mod[T, U]) Run() error {
	self.operands.run()
	return nil
}

func (self *Mod[T, U]) Free() {
	release(&self.operands, &self.Out.Out)
}

func (self *Mod[T, U]) Description() string {
	return "The remainder of A / B with the sign of A."
}

func (self *Pow[T, U]) Init(init *synapse.Init) error {
	return bind(&self.operands, self.In.A, self.In.B, &self.Out.Out, self.Conf.B, stdmath.Pow)
}

func (self *Pow[T, U]) Run() error {
	self.operands.run()
	return nil
}

func (self *Pow[T, U]) Free() {
	release(&self.operands, &self.Out.Out)
}

func (self *Pow[T, U]) Description() string {
	return "A to the power of B."
}

func (self *Min[T, U]) Init(init *synapse.Init) error {
	return bind(&self.operands, self.In.A, self.In.B, &self.Out.Out, self.Conf.B, stdmath.Min)
}

func (self *Min[T, U]) Run() error {
	self.operands.run()
	return nil
}

func (self *Min[T, U]) Free() {
	release(&self.operands, &self.Out.Out)
}

func (self *Min[T, U]) Description() string {
	return "The smaller one of A and B."
}

func (self *Max[T, U]) Init(init *synapse.Init) error {
	return bind(&self.operands, self.In.A, self.In.B, &self.Out.Out, self.Conf.B, stdmath.Max)
}

func (self *Max[T, U]) Run() error {
	self.operands.run()
	return nil
}

func (self *Max[T, U]) Free() {
	release(&self.operands, &self.Out.Out)
}

func (self *Max[T, U]) Description() string {
	return "The larger one of A and B."
}

func add(first, second float64) float64 {
	return first + second
}

func subtract(first, second float64) float64 {
	return first - second
}

func multiply(first, second float64) float64 {
	return first * second
}

func divide(first, second float64) float64 {
	return first / second
}
