package generic

import (
	"errors"
	"fmt"

	"orion.io/tools/metabox/pkg/synapse"
)

type Accum[T any] struct {
	Conf struct {
		Capacity    int `default:"1024" min:"1"`
		CapacityMin int
		CapacityMax int
	}
	In struct {
		In *T
	}
	Out struct {
		Out synapse.Array[T]
	}
}

var (
	_ synapse.Block = &Accum[synapse.Double]{}
	_ synapse.Block = &Accum[synapse.Point]{}
	_ synapse.Block = &Accum[synapse.Tick]{}
)

func (self *Accum[T]) Init(init *synapse.Init) error {
	var err error
	self.Free()
	if init == nil || init.Arena == nil {
		return errors.New("unexpected <nil> arena")
	} else if self.In.In == nil {
		return errors.New("unexpected <nil> input 'In'")
	} else if self.Out.Out, err = synapse.NewArray[T](init.Arena, self.Conf.Capacity); err != nil {
		return fmt.Errorf("failed to create accumulator array: %w", err)
	}
	return nil
}

func (self *Accum[T]) Run() error {
	self.Out.Out.Push(*self.In.In)
	return nil
}

func (self *Accum[T]) Free() {
	self.Out.Out = synapse.Array[T]{}
}
