package transform

import (
	"errors"
	"fmt"

	"orion.io/tools/metabox/pkg/synapse"
)

type Wavelet struct {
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

var _ synapse.Block = &Wavelet{}

func (self *Wavelet) Init(init *synapse.Init) error {
	var err error
	self.Free()
	if init == nil || init.Arena == nil {
		return errors.New("unexpected <nil> arena")
	} else if self.In.In == nil {
		return errors.New("unexpected <nil> input 'In'")
	} else if self.Out.Out, err = synapse.NewArray[synapse.Wave](init.Arena,
		self.Conf.Waves); err != nil {
		return fmt.Errorf("failed to create wavelet output: %w", err)
	}
	return nil
}

func (self *Wavelet) Run() error {
	// TODO: Compute amplitudes of the input window by period.
	return nil
}

func (self *Wavelet) Free() {
	self.Out.Out = synapse.Array[synapse.Wave]{}
}
