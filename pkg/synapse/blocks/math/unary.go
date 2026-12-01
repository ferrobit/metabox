package math

import (
	"fmt"

	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Function gives a function of In: ln is the natural logarithm, log the decimal one, round
// rounds half away from zero, trunc drops the fraction, sign is -1, 0 or 1, the angles are in
// radians. Const gives its Value.
type Function[T Operand] struct {
	Conf struct {
		Function Formula `default:"abs"`
	}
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
	_ synapse.Block     = &Function[synapse.Double]{}
	_ synapse.Block     = &Const{}
	_ synapse.Describer = &Function[synapse.Double]{}
	_ synapse.Describer = &Const{}
)

func (self *Function[T]) Init(init *synapse.Init) error {
	applyFunc := self.Conf.Function.applyFunc()
	if applyFunc == nil {
		return fmt.Errorf("invalid function (%v)", int(self.Conf.Function))
	}
	return bind(&self.operands, self.In.In, (*T)(nil), &self.Out.Out, 0,
		func(value, _ float64) float64 {
			return applyFunc(value)
		})
}

func (self *Function[T]) Run() error {
	self.operands.run()
	return nil
}

func (self *Function[T]) Free() {
	release(&self.operands, &self.Out.Out)
}

func (self *Function[T]) Description() string {
	return "A function of In: sign, root, logarithms, exponent, rounding, sine and the like."
}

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
