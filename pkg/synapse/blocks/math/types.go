package math

import (
	"errors"
	"fmt"
	stdmath "math"

	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: An operand of the math blocks is a number or a series of points. A block on a series
// computes a point for every point of its first input, at its time; a second series gives the
// value it had at that time (its last point not later, its first point before it starts), a number
// gives its value now. A second input that is not linked is the value of the configuration.
type Operand interface {
	synapse.Double | synapse.Array[synapse.Point]
}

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
}

func bind[T, U Operand](self *operands, init *synapse.Init, port string, source *T, operand *U,
	target *T, value synapse.Double, applyFunc func(float64, float64) float64) error {
	var err error
	*self = operands{value: float64(value), applyFunc: applyFunc}
	if init == nil || init.Arena == nil {
		return errors.New("unexpected <nil> arena")
	} else if source == nil {
		return fmt.Errorf("unexpected <nil> input '%v'", port)
	}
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
		if *self.results, err = synapse.NewArray[synapse.Point](init.Arena,
			source.Capacity()); err != nil {
			return fmt.Errorf("failed to create result series: %w", err)
		}
	}
	return nil
}

func bindUnary[T Operand](self *operands, init *synapse.Init, source *T, target *T,
	applyFunc func(float64) float64) error {
	return bind(self, init, "In", source, (*T)(nil), target, 0, func(value, _ float64) float64 {
		return applyFunc(value)
	})
}

func release[T Operand](self *operands, target *T) {
	*self, *target = operands{}, *new(T)
}

func (self *operands) run() error {
	if self.number != nil {
		*self.result = synapse.Double(self.applyFunc(float64(*self.number), self.second()))
	} else if self.series != nil {
		return self.compute()
	}
	return nil
}

func (self *operands) second() float64 {
	if self.other != nil {
		return float64(*self.other)
	}
	return self.value
}

func (self *operands) compute() error {
	source, target, second, version := self.series, self.results, self.second(), uint64(0)
	if self.others != nil {
		version = self.others.Version()
	}
	if source.Version() == self.versions[0] && version == self.versions[1] &&
		stdmath.Float64bits(second) == stdmath.Float64bits(self.held) {
		return nil
	} else if err := target.Reserve(source.Capacity()); err != nil {
		return fmt.Errorf("failed to grow result series: %w", err)
	}
	self.versions, self.held = [2]uint64{source.Version(), version}, second
	target.Reset()
	if self.others == nil {
		for iterator := source.First(); iterator.Valid(); iterator.Next() {
			point := iterator.Get()
			target.Push(synapse.Point{Time: point.Time,
				Price: synapse.Double(self.applyFunc(float64(point.Price), second))})
		}
		return nil
	} else if self.others.Length() == 0 {
		return nil
	}
	other := self.others.First()
	held := float64(other.Get().Price)
	for iterator := source.First(); iterator.Valid(); iterator.Next() {
		point := iterator.Get()
		for ; other.Valid() && other.Get().Time.Microsecond() <= point.Time.Microsecond(); other.Next() {
			held = float64(other.Get().Price)
		}
		target.Push(synapse.Point{Time: point.Time,
			Price: synapse.Double(self.applyFunc(float64(point.Price), held))})
	}
	return nil
}
