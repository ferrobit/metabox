package transform

import (
	"fmt"
	"math"

	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Filter keeps the waves of the periods it passes and weakens the others by a gain of every
// wave that does not shift its phase. Lowpass passes the periods longer than Period, highpass the
// shorter ones, bandpass the ones between Period and Upper, bandstop the others. Order 0 cuts
// sharp, more is the gain of a Butterworth filter of that order. The input Period, when it is
// linked, gives the period in seconds instead of the configuration (the Dip block finds one); a
// period that is not above zero passes all. The output tells the blocks after it the waves before
// the filters and the gains of the filters (ArrayInfo): Restore builds the filtered price of the
// waves of wavelets from them.
type Filter struct {
	Conf struct {
		Pass   Pass           `default:"lowpass"`
		Period synapse.Period `default:"1m"`
		Upper  synapse.Period `default:"5m"`
		Order  int            `default:"2" min:"0" max:"16"`
	}
	In struct {
		In     *synapse.Array[synapse.Wave]
		Period *synapse.Double `optional:"true"`
	}
	Out struct {
		Out synapse.Array[synapse.Wave]
	}
	gains    synapse.Array[synapse.Double]
	previous *synapse.Array[synapse.Double]
	version  uint64
	period   float64
}

var (
	_ synapse.Block     = &Filter{}
	_ synapse.Describer = &Filter{}
)

func (self *Filter) Init(init *synapse.Init) error {
	var err error
	self.Free()
	if self.Out.Out, err = synapse.NewArray[synapse.Wave](self.In.In.Capacity()); err != nil {
		return fmt.Errorf("failed to create filtered waves: %w", err)
	} else if self.gains, err = synapse.NewArray[synapse.Double](self.In.In.Capacity()); err != nil {
		return fmt.Errorf("failed to create filter gains: %w", err)
	}
	info := self.In.In.Info()
	if self.previous = info.Gains; info.Source == nil {
		info.Source = self.In.In
	}
	info.Gains = &self.gains
	self.Out.Out.SetInfo(info)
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
	output.Reserve(input.Capacity())
	self.gains.Reserve(input.Capacity())
	self.version, self.period = input.Version(), period
	lower, upper := period, self.Conf.Upper.Seconds()
	if lower > upper {
		lower, upper = upper, lower
	}
	output.Reset()
	changed := self.gains.Length() != input.Length()
	for index := range input.Length() {
		wave := input.Get(index)
		own, gain := self.total(index, wave, period, lower, upper)
		wave.Value *= complex(own, 0)
		output.Push(wave)
		changed = changed || float64(self.gains.Get(index)) != gain
	}
	if changed {
		self.gains.Reset()
		for index := range input.Length() {
			_, gain := self.total(index, input.Get(index), period, lower, upper)
			self.gains.Push(synapse.Double(gain))
		}
	}
	return nil
}

func (self *Filter) Free() {
	self.Out.Out, self.gains = synapse.Array[synapse.Wave]{}, synapse.Array[synapse.Double]{}
	self.previous, self.version, self.period = nil, 0, 0
}

// NOTE: total is the gain of the filter for the wave and the gain of all the filters before it
// and this one, as the info of the output tells it.
func (self *Filter) total(index int, wave synapse.Wave, period, lower,
	upper float64) (float64, float64) {
	own := 1.0
	if period > 0 {
		own = self.gain(wave.Period.Seconds(), period, lower, upper)
	}
	if self.previous != nil && index < self.previous.Length() {
		return own, own * float64(self.previous.Get(index))
	}
	return own, own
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
