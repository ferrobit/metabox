package math

import (
	"encoding"
	"errors"
	"fmt"
	stdmath "math"

	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: An operand of the math blocks is a number or a series of points. A block on a series
// computes a point for every point of its first input, at its time; a second series gives the
// value it had at that time (its last point not later, its first point before it starts), a number
// gives its value now. A second input that is not linked is the value of the configuration. A
// series of one input is computed for its new points only.
type Operand interface {
	synapse.Double | synapse.Array[synapse.Point]
}

type Formula int

type operands struct {
	number    *synapse.Double
	series    *synapse.Array[synapse.Point]
	other     *synapse.Double
	others    *synapse.Array[synapse.Point]
	result    *synapse.Double
	results   *synapse.Array[synapse.Point]
	value     float64
	applyFunc func(float64, float64) float64
	versions  [2]uint64
	held      float64
	mark      synapse.ArrayMark
}

const (
	FormulaNeg Formula = iota
	FormulaAbs
	FormulaSign
	FormulaSqrt
	FormulaLn
	FormulaLog
	FormulaExp
	FormulaFloor
	FormulaCeil
	FormulaRound
	FormulaTrunc
	FormulaSin
	FormulaCos
	FormulaTan
	FormulaAsin
	FormulaAcos
	FormulaAtan
)

var (
	_ synapse.Chooser          = FormulaNeg
	_ encoding.TextMarshaler   = FormulaNeg
	_ encoding.TextUnmarshaler = new(Formula)
)

func bind[T, U Operand](self *operands, source *T, operand *U, target *T, value synapse.Double,
	applyFunc func(float64, float64) float64) error {
	var err error
	*self = operands{value: float64(value), applyFunc: applyFunc}
	if operand != nil {
		switch operand := any(operand).(type) {
		case *synapse.Double:
			self.other = operand
		case *synapse.Array[synapse.Point]:
			self.others = operand
		}
	}
	switch source := any(source).(type) {
	case *synapse.Double:
		if self.others != nil {
			return errors.New("unexpected series 'B' for a number 'A'")
		}
		self.number, self.result = source, any(target).(*synapse.Double)
	case *synapse.Array[synapse.Point]:
		self.series, self.results = source, any(target).(*synapse.Array[synapse.Point])
		if *self.results, err = synapse.NewArray[synapse.Point](source.Capacity()); err != nil {
			return fmt.Errorf("failed to create result series: %w", err)
		}
		self.results.SetInfo(source.Info())
	}
	return nil
}

func release[T Operand](self *operands, target *T) {
	*self, *target = operands{}, *new(T)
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

func (self Formula) Choices() []string {
	return []string{"neg", "abs", "sign", "sqrt", "ln", "log", "exp", "floor", "ceil", "round",
		"trunc", "sin", "cos", "tan", "asin", "acos", "atan"}
}

func (self Formula) MarshalText() ([]byte, error) {
	return synapse.MarshalChoice(self)
}

func (self *Formula) UnmarshalText(text []byte) error {
	return synapse.UnmarshalChoice(self, text)
}

// NOTE: applyFunc is the function of the formula, nil for a formula that is not one of the list.
func (self Formula) applyFunc() func(float64) float64 {
	functions := [...]func(float64) float64{negate, stdmath.Abs, sign, stdmath.Sqrt, stdmath.Log,
		stdmath.Log10, stdmath.Exp, stdmath.Floor, stdmath.Ceil, stdmath.Round, stdmath.Trunc,
		stdmath.Sin, stdmath.Cos, stdmath.Tan, stdmath.Asin, stdmath.Acos, stdmath.Atan}
	if self < 0 || int(self) >= len(functions) {
		return nil
	}
	return functions[self]
}

func (self *operands) run() {
	if self.number != nil {
		*self.result = synapse.Double(self.applyFunc(float64(*self.number), self.second()))
	} else if self.series != nil {
		self.compute()
	}
}

func (self *operands) second() float64 {
	if self.other != nil {
		return float64(*self.other)
	}
	return self.value
}

// NOTE: compute keeps the result in step with the series: when only new points came (and the
// oldest ones went) since the last run, it computes the new points and the first one (a History
// moves the time of its oldest point), else the whole series again.
func (self *operands) compute() {
	source, target, second, version := self.series, self.results, self.second(), uint64(0)
	if self.others != nil {
		version = self.others.Version()
	}
	same := stdmath.Float64bits(second) == stdmath.Float64bits(self.held)
	if source.Version() == self.versions[0] && version == self.versions[1] && same {
		return
	}
	target.Reserve(source.Capacity())
	length := source.Length()
	if added, ok := source.Added(self.mark); ok && same && self.others == nil && added <= length &&
		target.Length()+added >= length {
		target.Drop(target.Length() + added - length)
		self.push(length - added)
		if length > 0 {
			first, point := target.First(), source.Get(0)
			*first.Get() = synapse.Point{Time: point.Time,
				Price: synapse.Double(self.applyFunc(float64(point.Price), second))}
		}
	} else if target.Reset(); self.others == nil {
		self.push(0)
	} else {
		self.align()
	}
	self.versions, self.held, self.mark = [2]uint64{source.Version(), version}, second,
		source.Mark()
}

func (self *operands) push(start int) {
	source, target, second := self.series, self.results, self.second()
	for index := start; index < source.Length(); index++ {
		point := source.Get(index)
		target.Push(synapse.Point{Time: point.Time,
			Price: synapse.Double(self.applyFunc(float64(point.Price), second))})
	}
}

func (self *operands) align() {
	if self.others.Length() == 0 {
		return
	}
	other := self.others.First()
	held := float64(other.Get().Price)
	for iterator := self.series.First(); iterator.Valid(); iterator.Next() {
		point := iterator.Get()
		for ; other.Valid() && other.Get().Time.Microsecond() <= point.Time.Microsecond(); other.Next() {
			held = float64(other.Get().Price)
		}
		self.results.Push(synapse.Point{Time: point.Time,
			Price: synapse.Double(self.applyFunc(float64(point.Price), held))})
	}
}
