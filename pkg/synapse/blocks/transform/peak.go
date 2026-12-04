package transform

import (
	"math"

	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Peak measures a series over the last Span of it: the points not older than Span before its
// last point ("auto": the whole series). Max and Min are the largest and the smallest price, Mean
// the mean by time (a point holds its price until the next one, as in Fourier; the plain mean when
// all points have one time), Rise the largest rise over the mean, Fall the largest fall under it
// (both 0 or more), Level the larger of the two. The price less its filtered and restored line is
// the noise: Level is the level of the noise, Rise and Fall its width over and under the line. All
// are NaN while In has no points.
type Peak struct {
	Conf struct {
		Span synapse.AutoPeriod `default:"auto"`
	}
	In struct {
		In *synapse.Array[synapse.Point]
	}
	Out struct {
		Max   synapse.Double
		Min   synapse.Double
		Mean  synapse.Double
		Rise  synapse.Double
		Fall  synapse.Double
		Level synapse.Double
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
	first := self.first()
	mean := self.mean(first)
	highest, lowest := math.Inf(-1), math.Inf(1)
	for iterator := first; iterator.Valid(); iterator.Next() {
		price := float64(iterator.Get().Price)
		highest, lowest = max(highest, price), min(lowest, price)
	}
	rise, fall := max(highest-mean, 0), max(mean-lowest, 0)
	self.Out.Max, self.Out.Min, self.Out.Mean = synapse.Double(highest), synapse.Double(lowest),
		synapse.Double(mean)
	self.Out.Rise, self.Out.Fall, self.Out.Level = synapse.Double(rise), synapse.Double(fall),
		synapse.Double(max(rise, fall))
	return nil
}

func (self *Peak) Free() {
	self.clear()
	self.version = 0
}

func (self *Peak) Description() string {
	return "The largest and the smallest price of the last span of a series, its rise over and fall " +
		"under its mean: the level of the noise."
}

func (self *Peak) clear() {
	nan := synapse.Double(math.NaN())
	self.Out.Max, self.Out.Min, self.Out.Mean = nan, nan, nan
	self.Out.Rise, self.Out.Fall, self.Out.Level = nan, nan, nan
}

// NOTE: first is the oldest point of the last Span: a point Span before the last one is of it.
func (self *Peak) first() synapse.ArrayIterator[synapse.Point] {
	iterator := self.In.In.First()
	if self.Conf.Span.Auto() {
		return iterator
	}
	last, span := self.In.In.Last().Time.Microsecond(), self.Conf.Span.Microsecond()
	for iterator.Count() > 1 && iterator.Get().Time.Microsecond()+span < last {
		iterator.Next()
	}
	return iterator
}

func (self *Peak) mean(iterator synapse.ArrayIterator[synapse.Point]) float64 {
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
