package transform

import (
	"errors"
	"fmt"
	"math"

	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Filter keeps the waves of the periods it passes and weakens the others by a gain of every
// wave that does not shift its phase: the price restored from the waves does not lag. Lowpass
// passes the periods longer than Period, highpass the shorter ones, bandpass the ones between
// Period and Upper, bandstop the others. Order 0 cuts sharp, more is the gain of a Butterworth
// filter of that order. The input Period, when it is linked, gives the period in seconds instead
// of the configuration (the Dip block finds one); a period that is not above zero passes all.
type Filter struct {
	Conf struct {
		Pass   Pass           `default:"lowpass"`
		Period synapse.Period `default:"1m"`
		Upper  synapse.Period `default:"5m"`
		Order  int            `default:"2" min:"0" max:"16"`
	}
	In struct {
		In     *synapse.Array[synapse.Wave]
		Period *synapse.Double
	}
	Out struct {
		Out synapse.Array[synapse.Wave]
	}
	version uint64
	period  float64
}

var (
	_ synapse.Block     = &Filter{}
	_ synapse.Describer = &Filter{}
)

func (self *Filter) Init(init *synapse.Init) error {
	var err error
	self.Free()
	conf := &self.Conf
	if init == nil || init.Arena == nil {
		return errors.New("unexpected <nil> arena")
	} else if self.In.In == nil {
		return errors.New("unexpected <nil> input 'In'")
	} else if conf.Pass < PassLowpass || conf.Pass > PassBandstop {
		return fmt.Errorf("invalid pass (%v)", conf.Pass)
	} else if conf.Order < 0 || conf.Order > 16 {
		return fmt.Errorf("invalid filter order (%v)", conf.Order)
	} else if self.Out.Out, err = synapse.NewArray[synapse.Wave](init.Arena,
		self.In.In.Capacity()); err != nil {
		return fmt.Errorf("failed to create filtered waves: %w", err)
	}
	return nil
}

func (self *Filter) Run() error {
	input, output := self.In.In, &self.Out.Out
	period := self.Conf.Period.Seconds()
	if self.In.Period != nil {
		period = float64(*self.In.Period)
	}
	if input.Version() == self.version && (period == self.period ||
		math.IsNaN(period) && math.IsNaN(self.period)) {
		return nil
	}
	if err := output.Reserve(input.Capacity()); err != nil {
		return fmt.Errorf("failed to grow filtered waves: %w", err)
	}
	self.version, self.period = input.Version(), period
	lower, upper := period, self.Conf.Upper.Seconds()
	if lower > upper {
		lower, upper = upper, lower
	}
	output.Reset()
	for iterator := input.First(); iterator.Valid(); iterator.Next() {
		wave := *iterator.Get()
		if seconds := wave.Period.Seconds(); period > 0 {
			wave.Value *= complex(self.gain(seconds, period, lower, upper), 0)
		}
		output.Push(wave)
	}
	return nil
}

func (self *Filter) Free() {
	self.Out.Out, self.version, self.period = synapse.Array[synapse.Wave]{}, 0, 0
}

func (self *Filter) gain(seconds, period, lower, upper float64) float64 {
	switch self.Conf.Pass {
	case PassHighpass:
		return self.shorter(seconds, period)
	case PassBandpass:
		return self.longer(seconds, lower) * self.shorter(seconds, upper)
	case PassBandstop:
		return 1 - self.longer(seconds, lower)*self.shorter(seconds, upper)
	}
	return self.longer(seconds, period)
}

func (self *Filter) longer(seconds, edge float64) float64 {
	if self.Conf.Order == 0 {
		if seconds >= edge {
			return 1
		}
		return 0
	}
	return 1 / math.Sqrt(1+math.Pow(edge/seconds, float64(2*self.Conf.Order)))
}

func (self *Filter) shorter(seconds, edge float64) float64 {
	if self.Conf.Order == 0 {
		if seconds <= edge {
			return 1
		}
		return 0
	}
	return 1 / math.Sqrt(1+math.Pow(seconds/edge, float64(2*self.Conf.Order)))
}

func (self *Filter) Description() string {
	return "Keeps the waves of a pass band (low, high, band pass or stop) without a shift of phase; " +
		"the period may be linked."
}
