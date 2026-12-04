package transform

import (
	"math"

	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Peak measures how far a series goes from its mean: Rise is its largest rise over the mean,
// Fall its largest fall under it (both 0 or more), Mean the mean by time (a point holds its price
// until the next one, as in Fourier; the plain mean when all points have one time). The price less
// its filtered and restored line is the noise: its peaks are the width of the noise around the
// line. All are NaN while In has no points.
type Peak struct {
	In struct {
		In *synapse.Array[synapse.Point]
	}
	Out struct {
		Mean synapse.Double
		Rise synapse.Double
		Fall synapse.Double
	}
	version uint64
}

var (
	_ synapse.Block     = &Peak{}
	_ synapse.Describer = &Peak{}
)

func (self *Peak) Init(init *synapse.Init) error {
	self.Free()
	return nil
}

func (self *Peak) Run() error {
	input := self.In.In
	if input.Version() == self.version {
		return nil
	} else if self.version = input.Version(); input.Length() == 0 {
		self.clear()
		return nil
	}
	mean := self.mean()
	rise, fall := 0.0, 0.0
	for iterator := input.First(); iterator.Valid(); iterator.Next() {
		price := float64(iterator.Get().Price)
		rise, fall = max(rise, price-mean), max(fall, mean-price)
	}
	self.Out.Mean, self.Out.Rise, self.Out.Fall = synapse.Double(mean), synapse.Double(rise),
		synapse.Double(fall)
	return nil
}

func (self *Peak) Free() {
	self.clear()
	self.version = 0
}

func (self *Peak) Description() string {
	return "The largest rise of a series over its mean and its largest fall under it: the peaks of " +
		"the noise."
}

func (self *Peak) clear() {
	nan := synapse.Double(math.NaN())
	self.Out.Mean, self.Out.Rise, self.Out.Fall = nan, nan, nan
}

func (self *Peak) mean() float64 {
	iterator := self.In.In.First()
	point := iterator.Get()
	sum, plain, span, count := 0.0, 0.0, 0.0, 0
	for iterator.Next(); iterator.Valid(); iterator.Next() {
		next := iterator.Get()
		step := float64(next.Time.Microsecond()) - float64(point.Time.Microsecond())
		sum, plain, span, count = sum+float64(point.Price)*step, plain+float64(point.Price),
			span+step, count+1
		point = next
	}
	if span > 0 {
		return sum / span
	}
	return (plain + float64(point.Price)) / float64(count+1)
}
