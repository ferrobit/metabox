package transform

import (
	"errors"
	"fmt"
	"math"

	"orion.io/tools/metabox/pkg/robots/robot"
	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Hann weighs the window of the harmonics (Fourier with the grid of the window) by the Hann
// window, a bell that falls to zero at both ends of it: the harmonic k becomes V(k) - V(k-1)/2 -
// V(k+1)/2, the gain of the window made up, and V(0) is zero, as the transform takes the mean away.
// The spectrum is smoother and a price that does not meet itself at the ends of the window leaks
// less into the short waves, so the dips of the spectrum are its own. The waves are for the chart
// and Dip, not for Restore: the price they give back is the weighed one. The harmonic after the
// shortest is not known, so the shortest wave is left out. Waves that are not harmonics of one
// window give nothing, the journal tells it once.
type Hann struct {
	In struct {
		In *synapse.Array[synapse.Wave]
	}
	Out struct {
		Out synapse.Array[synapse.Wave]
	}
	journal robot.Journal
	version uint64
	warned  bool
}

var (
	_ synapse.Block     = &Hann{}
	_ synapse.Describer = &Hann{}
)

func (self *Hann) Init(init *synapse.Init) error {
	var err error
	self.Free()
	if init == nil || init.Arena == nil {
		return errors.New("unexpected <nil> arena")
	} else if self.In.In == nil {
		return errors.New("unexpected <nil> input 'In'")
	} else if self.Out.Out, err = synapse.NewArray[synapse.Wave](init.Arena,
		self.In.In.Capacity()); err != nil {
		return fmt.Errorf("failed to create hann output: %w", err)
	}
	if self.journal = init.Settings.Journal; self.journal == nil {
		self.journal = robot.NilJournal{}
	}
	return nil
}

func (self *Hann) Run() error {
	input, output := self.In.In, &self.Out.Out
	if input.Version() == self.version {
		return nil
	}
	self.version = input.Version()
	output.Reset()
	count := input.Length()
	if count < 2 {
		return nil
	} else if err := output.Reserve(input.Capacity()); err != nil {
		return fmt.Errorf("failed to grow hann output: %w", err)
	}
	// NOTE: position turns the order of a wave (0: the longest) into its index and back.
	position := func(order int) int {
		return order
	}
	if input.Get(0).Period.Microsecond() < input.Get(count-1).Period.Microsecond() {
		position = func(order int) int {
			return count - 1 - order
		}
	}
	if !self.harmonic(position, count) {
		if !self.warned {
			self.warned = true
			self.journal.Record(robot.LevelWarning, "the waves are not the harmonics of a window: "+
				"Hann takes the waves of Fourier with the grid of the window")
		}
		return nil
	}
	for index := range count {
		order := position(index)
		if order == count-1 {
			continue
		}
		value := input.Get(index).Value - input.Get(position(order+1)).Value/2
		if order > 0 {
			value -= input.Get(position(order-1)).Value / 2
		}
		output.Push(synapse.Wave{Period: input.Get(index).Period, Value: value})
	}
	return nil
}

func (self *Hann) Free() {
	self.Out.Out, self.journal, self.version, self.warned = synapse.Array[synapse.Wave]{},
		robot.NilJournal{}, 0, false
}

// NOTE: harmonic tells whether the frequencies are 1, 2, 3... times the one of the longest wave
// (the order 0): the periods are microseconds, so a little off is still a harmonic.
func (self *Hann) harmonic(position func(int) int, count int) bool {
	base := 1 / self.In.In.Get(position(0)).Period.Seconds()
	if math.IsInf(base, 0) || math.IsNaN(base) {
		return false
	}
	for order := range count {
		frequency := 1 / self.In.In.Get(position(order)).Period.Seconds()
		if math.Abs(frequency-float64(order+1)*base) > 1e-3*base {
			return false
		}
	}
	return true
}

func (self *Hann) Description() string {
	return "The harmonics of Fourier weighed by the Hann window: a smoother spectrum for the chart " +
		"and Dip, not for Restore."
}
