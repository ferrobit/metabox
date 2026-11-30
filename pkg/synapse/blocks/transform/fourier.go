package transform

import (
	"errors"
	"fmt"

	"orion.io/tools/metabox/pkg/synapse"
)

type Fourier struct {
	Conf struct {
		Waves int
	}
	In struct {
		In *synapse.Array[synapse.Point]
	}
	Out struct {
		Out synapse.Array[synapse.Wave]
	}
}

var _ synapse.Block = &Fourier{}

func (self *Fourier) Init(init *synapse.Init) error {
	var err error
	self.Free()
	if init == nil || init.Arena == nil {
		return errors.New("unexpected <nil> arena")
	} else if self.In.In == nil {
		return errors.New("unexpected <nil> input 'In'")
	} else if self.Out.Out, err = synapse.NewArray[synapse.Wave](init.Arena,
		self.Conf.Waves); err != nil {
		return fmt.Errorf("failed to create fourier output: %w", err)
	}
	return nil
}

func (self *Fourier) Run() error {
	// TODO: Compute amplitudes of the input window by period.
	return nil
}

func (self *Fourier) Free() {
	self.Out.Out = synapse.Array[synapse.Wave]{}
}
