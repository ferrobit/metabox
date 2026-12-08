package transform

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"math/cmplx"
	"slices"
	"sort"

	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Restore draws the price back from its waves. The waves of a window (Fourier, the Cycles of
// ArrayInfo 0) give the price of that window: Points values (auto: as many as In is expected to
// hold, at most 4096) evenly in time from the first point of In to the last one, the waves plus the
// line of the trend of the points (Trend: auto takes the one the transform removed, as its waves
// tell; none without Line). A wave stands for the stretch of frequencies about it, so the waves of
// the harmonics of the window count once, as in a Fourier series, and filtered waves give the
// filtered price. Detail keeps the price faster than the shortest wave when no filter cuts it: the
// curve is the price less only what the filters took. In are the points the waves were computed
// from: the phase of a wave is taken at the last of them. The waves of fading wavelets (Wavelet,
// Cycles above 0) know the price at the last point only: every new spectrum gives a point, the
// points of the stretch of the waves stay (the longest period, the span of In when it is longer),
// so that the curve covers the window the spectrum of the waves shows on the chart; the room grows
// with In and doubles when the stretch holds more points, up to restoreLimit. The waves and a
// fading line of the trend give the price back by weights solved by least squares once for the
// periods of the waves (Trend mean or a line, as the wavelet removed it): (2 * waves)^3 / 6 steps,
// once. Filtered waves of wavelets are taken before the filters with the gains of the filters
// (ArrayInfo): the weights give the filtered price at the last point. A filter that shifts no phase
// needs the price after the time it gives: with Delay the weights give it Lag seconds before the
// last point and the point stands at that time; Lag "auto" is the time the filter looks ahead (99%
// of the energy of its response), 17s for a lowpass of 1m of order 2, 0 without filters. The
// weights are solved again when the gains change: 5 ms for 162 waves.
type Restore struct {
	Conf struct {
		Points synapse.AutoCount `min:"2" max:"4096"`
		Trend  Trend
		Line   bool
		Detail bool
		Delay  bool
		Lag    synapse.AutoPeriod
	}
	In struct {
		Waves *synapse.Array[synapse.Wave]
		In    *synapse.Array[synapse.Point]
	}
	Out struct {
		Out synapse.Array[synapse.Point]
	}
	terms   []restoreTerm
	weights []complex128
	periods []synapse.Period
	factor  []float64
	nodes   []restoreNode
	line    restoreLine
	removed Trend
	cycles  float64
	floor   float64
	share   float64
	lag     float64
	reach   uint64
	waves   uint64
	points  uint64
	gains   uint64
	aimed   bool
}

// NOTE: restoreLimit is the most points the curve of wavelets keeps: the oldest ones leave past it.
const restoreLimit = 1 << 20

type restoreTerm struct {
	value complex128
	turn  complex128
}

// NOTE: restoreLine is the fading line of the trend of the points that Restore adds to the waves of
// wavelets: the price the points held weighed by decay, as a wavelet weighs it.
type restoreLine struct {
	decay   float64
	mean    float64
	moment  float64
	last    synapse.Point
	started bool
}

// NOTE: restoreNode is the gain of the filters at the frequency of a wave: the gain between two
// waves changes along a line.
type restoreNode struct {
	frequency float64
	gain      float64
}

var (
	_ synapse.Block     = &Restore{}
	_ synapse.Describer = &Restore{}
)

func (self *Restore) Init(init *synapse.Init) error {
	var err error
	self.Free()
	info := self.In.In.Info()
	self.cycles, self.removed = float64(self.In.Waves.Info().Cycles), self.Conf.Trend
	if self.removed == TrendAuto {
		self.removed = TrendEnds
		if text := self.In.Waves.Info().Trend; text != "" {
			if err := self.removed.UnmarshalText([]byte(text)); err != nil {
				return fmt.Errorf("failed to take the trend of the waves: %w", err)
			}
		}
	}
	points := self.Conf.Points.Resolve(info.Size, 512)
	if self.cycles == 0 {
		points = min(points, 4096)
	}
	if self.Out.Out, err = synapse.NewArray[synapse.Point](points); err != nil {
		return fmt.Errorf("failed to create restored points: %w", err)
	}
	self.Out.Out.SetInfo(synapse.ArrayInfo{Span: info.Span, Size: points})
	self.terms = make([]restoreTerm, 0, self.In.Waves.Capacity())
	return nil
}

func (self *Restore) Run() error {
	if self.cycles > 0 {
		return self.follow()
	}
	waves, input, output := self.In.Waves, self.In.In, &self.Out.Out
	if waves.Version() == self.waves && input.Version() == self.points {
		return nil
	}
	self.waves, self.points = waves.Version(), input.Version()
	output.Reset()
	if input.Length() < 2 {
		return nil
	}
	start, end := input.Get(0).Time.Microsecond(), input.Last().Time.Microsecond()
	if end <= start {
		return nil
	}
	span, count := float64(end-start)/1e6, output.Capacity()
	step := span / float64(count-1)
	mean, slope := self.trend(span)
	floor := self.edge()
	self.prepare(span, step, floor)
	iterator, held := input.First(), 0.0
	for index := range count {
		seconds, value := step*float64(index), 0.0
		for offset := range self.terms {
			term := &self.terms[offset]
			value += real(term.value)
			term.value *= term.turn
		}
		line, moment := mean+slope*(seconds-span/2), start+uint64(math.Round(seconds*1e6))
		if self.Conf.Line {
			value += line
		}
		for floor != 0 && iterator.Valid() && iterator.Get().Time.Microsecond() <= moment {
			held = float64(iterator.Get().Price)
			iterator.Next()
		}
		output.Push(synapse.Point{Time: quote.NewTime(moment, 0),
			Price: synapse.Double(value + floor*(held-line))})
	}
	return nil
}

// NOTE: edge is the share of the price faster than the shortest wave of a window that the curve
// keeps (Detail): 1 when the filters pass the shortest wave more than half or there are none.
func (self *Restore) edge() float64 {
	waves, gains := self.In.Waves, self.In.Waves.Info().Gains
	shortest, gain := 0, 1.0
	for index := range waves.Length() {
		if waves.Get(index).Period.Microsecond() < waves.Get(shortest).Period.Microsecond() {
			shortest = index
		}
	}
	if !self.Conf.Detail || waves.Length() == 0 {
		return 0
	} else if gains != nil && shortest < gains.Length() {
		gain = float64(gains.Get(shortest))
	}
	return math.Round(min(max(gain, 0), 1))
}

func (self *Restore) Free() {
	self.Out.Out, self.terms, self.weights, self.periods = synapse.Array[synapse.Point]{}, nil,
		nil, nil
	self.factor, self.nodes, self.line, self.cycles = nil, nil, restoreLine{}, 0
	self.removed = TrendEnds
	self.floor, self.share, self.lag, self.aimed = 0, 0, 0, false
	self.reach, self.waves, self.points, self.gains = 0, 0, 0, 0
}

// NOTE: trend is the line the transform removed: the mean of the price held between the points,
// the slope through the ends or the slope of least squares, as Fourier counts them.
func (self *Restore) trend(span float64) (float64, float64) {
	input := self.In.In
	area, moment, origin := 0.0, 0.0, input.Get(0).Time.Microsecond()
	iterator := input.First()
	previous := *iterator.Get()
	for iterator.Next(); iterator.Valid(); iterator.Next() {
		point := *iterator.Get()
		start := float64(previous.Time.Microsecond()-origin) / 1e6
		end := float64(point.Time.Microsecond()-origin) / 1e6
		area += float64(previous.Price) * (end - start)
		moment += float64(previous.Price) * (end*end - start*start) / 2
		previous = point
	}
	switch self.removed {
	case TrendEnds:
		return area / span, float64(input.Last().Price-input.Get(0).Price) / span
	case TrendFit:
		return area / span, (moment - span/2*area) * 12 / (span * span * span)
	}
	return area / span, 0
}

// NOTE: prepare turns every wave into a term that starts at the first point and turns by one step:
// a wave counts span / 2 pi times the stretch of frequencies it stands for (half the way to each
// neighbour, the whole way to the only one at the ends), so that the waves of the harmonics of the
// window count once, as in a Fourier series. The share floor of the waves before the filters is
// taken out of every wave: the price itself stands for it (Detail).
func (self *Restore) prepare(span, step, floor float64) {
	waves, source := self.In.Waves, self.In.Waves.Info().Source
	if source == nil || source.Length() != waves.Length() {
		source = waves
	}
	self.terms = self.terms[:0]
	count := waves.Length()
	omega := func(index int) float64 {
		return 2 * math.Pi / waves.Get(index).Period.Seconds()
	}
	for index := range count {
		wave := waves.Get(index)
		if wave.Period.Microsecond() == 0 {
			continue
		}
		width := 2 * math.Pi / span
		if count > 1 {
			low, high := max(index-1, 0), min(index+1, count-1)
			width = math.Abs(omega(high)-omega(low)) / float64(high-low)
		}
		speed := omega(index)
		sin, cos := math.Sincos(-speed * span)
		turnSin, turnCos := math.Sincos(speed * step)
		self.terms = append(self.terms, restoreTerm{
			value: (wave.Value - complex(floor, 0)*source.Get(index).Value) *
				complex(span*width/(2*math.Pi), 0) * complex(cos, sin),
			turn: complex(turnCos, turnSin)})
	}
}

// NOTE: follow gives the price of the waves of wavelets Lag seconds before the last point of In:
// the weights are solved again for new periods and aimed again for new gains of the filters, the
// line of the trend takes every new point, the points older than the first one of In and than the
// longest wave leave. A full room doubles (an allocation, rare) while its oldest point stays.
func (self *Restore) follow() error {
	waves, input, output := self.In.Waves, self.In.In, &self.Out.Out
	source, gains := waves, (*synapse.Array[synapse.Double])(nil)
	if info := waves.Info(); info.Source != nil {
		source, gains = info.Source, info.Gains
	}
	if input.Length() == 0 {
		self.line.started, self.points = false, input.Version()
		output.Reset()
		return nil
	} else if source.Length() != 0 && !self.known(source) {
		if err := self.solve(source); err != nil {
			return fmt.Errorf("failed to solve weights of %v waves: %w", source.Length(), err)
		}
	}
	if self.factor != nil && (!self.aimed || gains != nil && gains.Version() != self.gains) {
		self.aim(gains)
	}
	if input.Version() != self.points && self.line.decay > 0 {
		self.points = input.Version()
		self.line.follow(input)
	}
	if waves.Version() == self.waves || source.Length() == 0 || !self.line.started {
		return nil
	}
	self.waves = waves.Version()
	now, first := input.Last().Time.Microsecond(), input.Get(0).Time.Microsecond()
	lag := min(uint64(math.Round(self.lag*1e6)), now)
	value := 0.0
	if self.floor != 0 {
		value = self.floor * self.held(input, now-lag)
	}
	if self.Conf.Line {
		value += self.share * self.line.level(self.lag)
	}
	for index := range min(source.Length(), len(self.weights)) {
		value += real(self.weights[index] * source.Get(index).Value)
	}
	output.Reserve(input.Capacity())
	edge, gone := min(first, now-min(self.reach, now)), 0
	edge -= min(lag, edge)
	for gone < output.Length() && output.Get(gone).Time.Microsecond() < edge {
		gone++
	}
	if output.Drop(gone); output.Length() == 0 || output.Last().Time.Microsecond() < now-lag {
		if output.Length() == output.Capacity() && output.Capacity() < restoreLimit {
			output.Reserve(min(2*output.Capacity(), restoreLimit))
		}
		output.Push(synapse.Point{Time: quote.NewTime(now-lag, 0), Price: synapse.Double(value)})
	}
	return nil
}

// NOTE: held is the price the points held at the time: the one of the last point not after it,
// the first one before them.
func (self *Restore) held(input *synapse.Array[synapse.Point], microsecond uint64) float64 {
	index := input.Length() - 1
	for index > 0 && input.Get(index).Time.Microsecond() > microsecond {
		index--
	}
	return float64(input.Get(index).Price)
}

func (self *Restore) known(waves *synapse.Array[synapse.Wave]) bool {
	if waves.Length() != len(self.periods) {
		return false
	}
	for index, period := range self.periods {
		if waves.Get(index).Period != period {
			return false
		}
	}
	return true
}

// NOTE: solve finds the normal equations of least squares for the periods of the waves and factors
// them: for the frequencies from a tenth of the one of the longest wave to the one of the shortest,
// the weighed waves and the fading line of the trend give a sine of the price back (aim). A wave
// answers a sine as a wavelet of its period and Cycles does (answer), the line fades twice as fast
// as the longest wave turns.
func (self *Restore) solve(waves *synapse.Array[synapse.Wave]) error {
	count := waves.Length()
	self.periods, self.weights = self.periods[:0], make([]complex128, count)
	self.factor, self.aimed, self.reach = nil, false, 0
	for index := range count {
		self.periods = append(self.periods, waves.Get(index).Period)
		self.reach = max(self.reach, waves.Get(index).Period.Microsecond())
	}
	lowest, highest := self.bounds()
	self.line, self.points = restoreLine{decay: 2 * lowest}, 0
	if highest == 0 {
		self.line.decay = 0
		return nil
	}
	size := 2 * count
	matrix := make([]float64, size*size)
	realRow, imaginaryRow := make([]float64, size), make([]float64, size)
	for sample := range size {
		self.rows(self.sample(sample, lowest, highest), realRow, imaginaryRow)
		for row := range size {
			for column := row; column < size; column++ {
				matrix[row*size+column] += realRow[row]*realRow[column] +
					imaginaryRow[row]*imaginaryRow[column]
			}
		}
	}
	if err := factorNormal(matrix, size); err != nil {
		return err
	}
	self.factor = matrix
	return nil
}

// NOTE: aim solves the weights for the gains of the filters (all 1 without filters): a sine of the
// price comes back by the gain between the waves Lag seconds late, less the share of the price
// itself (floor) and the share of the line. The shares are whole, as the filters pass the shortest
// and the longest periods whole or not at all: the floor is 1 when the shortest wave passes more
// than half, the line 1 when the longest one does, less the floor.
func (self *Restore) aim(gains *synapse.Array[synapse.Double]) {
	self.aimed, self.nodes = true, self.nodes[:0]
	if gains != nil {
		self.gains = gains.Version()
	}
	for index, period := range self.periods {
		if seconds := period.Seconds(); seconds > 0 {
			gain := 1.0
			if gains != nil && index < gains.Length() {
				gain = float64(gains.Get(index))
			}
			self.nodes = append(self.nodes, restoreNode{frequency: 2 * math.Pi / seconds,
				gain: gain})
		}
	}
	slices.SortFunc(self.nodes, func(left, right restoreNode) int {
		return cmp.Compare(left.frequency, right.frequency)
	})
	self.floor, self.lag = 0, 0
	if self.Conf.Detail {
		self.floor = math.Round(min(max(self.nodes[len(self.nodes)-1].gain, 0), 1))
	}
	self.share = math.Round(min(max(self.nodes[0].gain, 0), 1)) - self.floor
	if self.Conf.Delay && !self.Conf.Lag.Auto() {
		self.lag = self.Conf.Lag.Seconds()
	} else if self.Conf.Delay && gains != nil {
		self.lag = self.delay()
	}
	count := len(self.periods)
	size := 2 * count
	vector := make([]float64, size)
	realRow, imaginaryRow := make([]float64, size), make([]float64, size)
	lowest, highest := self.bounds()
	for sample := range size {
		frequency := self.sample(sample, lowest, highest)
		self.rows(frequency, realRow, imaginaryRow)
		target := complex(self.gain(frequency)-self.floor, 0)*cmplx.Rect(1, -frequency*self.lag) -
			complex(self.share, 0)*self.line.answer(frequency, self.lag)
		for row := range size {
			vector[row] += realRow[row]*real(target) + imaginaryRow[row]*imag(target)
		}
	}
	result := solveFactor(self.factor, vector, size)
	for index := range count {
		self.weights[index] = complex(result[index], result[count+index])
	}
}

// NOTE: delay is the time the filters look ahead: the response of a filter that shifts no phase
// lies on both sides of the time it gives, the one after it is the price not known yet. Lag is
// the time after which 1% of the energy of the response is left (by the gains between the waves
// less the gain of the shortest one); at most Cycles times the longest period.
func (self *Restore) delay() float64 {
	nodes := self.nodes
	floor := nodes[len(nodes)-1].gain
	last := len(nodes) - 1
	energy, area := (nodes[0].gain-floor)*(nodes[0].gain-floor)*nodes[0].frequency,
		(nodes[0].gain-floor)*nodes[0].frequency
	turns, before := make([]float64, len(nodes)), 0.0
	for index := range last {
		low, high := nodes[index].gain-floor, nodes[index+1].gain-floor
		width := nodes[index+1].frequency - nodes[index].frequency
		energy += width * (low*low + low*high + high*high) / 3
		area += width * (low + high) / 2
		slope := 0.0
		if width > 0 {
			slope = (high - low) / width
		}
		turns[index], before = before-slope, slope
	}
	turns[last] = before
	if energy /= 2 * math.Pi; !(energy > 0) {
		return 0
	}
	limit := self.cycles * 2 * math.Pi / nodes[0].frequency
	step := max(math.Pi/(8*nodes[last].frequency), limit/65536)
	head, previous := 0.0, area/math.Pi
	for seconds := step; seconds < limit; seconds += step {
		value := 0.0
		for index, node := range nodes {
			value += turns[index] * math.Cos(node.frequency*seconds)
		}
		value /= math.Pi * seconds * seconds
		if head += step * (previous*previous + value*value) / 2; energy-head <= 0.01*energy {
			return seconds
		}
		previous = value
	}
	return limit
}

// NOTE: gain is the gain of the filters at the frequency: along a line between the waves, the one
// of the nearest wave outside them.
func (self *Restore) gain(frequency float64) float64 {
	nodes := self.nodes
	index := sort.Search(len(nodes), func(index int) bool {
		return nodes[index].frequency >= frequency
	})
	if index == 0 {
		return nodes[0].gain
	} else if index == len(nodes) {
		return nodes[len(nodes)-1].gain
	}
	low, high := nodes[index-1], nodes[index]
	return low.gain + (high.gain-low.gain)*(frequency-low.frequency)/(high.frequency-low.frequency)
}

// NOTE: bounds are the lowest and the highest frequency of the waves.
func (self *Restore) bounds() (float64, float64) {
	lowest, highest := math.Inf(1), 0.0
	for _, period := range self.periods {
		if seconds := period.Seconds(); seconds > 0 {
			lowest, highest = min(lowest, 2*math.Pi/seconds), max(highest, 2*math.Pi/seconds)
		}
	}
	return lowest, highest
}

// NOTE: sample is the frequency of a sine of least squares: evenly on a log scale from a tenth of
// the lowest frequency to the highest one, twice as many as the waves.
func (self *Restore) sample(index int, lowest, highest float64) float64 {
	bottom, count := lowest/10, 2*len(self.periods)
	return bottom * math.Pow(highest/bottom, float64(index)/float64(max(count-1, 1)))
}

// NOTE: rows are how the real and the imaginary part of the weight of every wave answer a sine of
// the frequency: the real part of the sum, then the imaginary one.
func (self *Restore) rows(frequency float64, realRow, imaginaryRow []float64) {
	count := len(self.periods)
	for index, period := range self.periods {
		own, cross := complex(0, 0), complex(0, 0)
		if seconds := period.Seconds(); seconds > 0 {
			ahead := cmplx.Conj(self.answer(seconds, -frequency))
			behind := self.answer(seconds, frequency)
			own, cross = (ahead+behind)/2, (ahead-behind)*complex(0, 0.5)
		}
		realRow[index], imaginaryRow[index] = real(own), imag(own)
		realRow[count+index], imaginaryRow[count+index] = real(cross), imag(cross)
	}
}

// NOTE: answer is how a wavelet of the period and the Cycles of the waves answers e^(i f t) at the
// time t, less its line (or mean, Trend mean) as the wavelet takes it: 2 l (1/(s + i f) - (level -
// slope / s) / s) for s = l + i w.
func (self *Restore) answer(seconds, frequency float64) complex128 {
	decay := 1 / (self.cycles * seconds)
	speed, rate := complex(decay, 2*math.Pi/seconds), complex(0, frequency)
	first := complex(decay, 0) / (complex(decay, 0) + rate)
	level, slope := first, complex(0, 0)
	if self.removed != TrendMean {
		level, slope = 2*first-first*first, complex(decay, 0)*(first-first*first)
	}
	return complex(2*decay, 0) * (1/(speed+rate) - (level-slope/speed)/speed)
}

func (self *Restore) Description() string {
	return "The price built back from waves: over the window (Fourier) or point by point " +
		"(Wavelet), filtered waves Lag seconds back."
}

func (self *restoreLine) follow(input *synapse.Array[synapse.Point]) {
	length, added := input.Length(), 0
	for added < length && (!self.started ||
		input.Get(length-1-added).Time.Microsecond() > self.last.Time.Microsecond()) {
		added++
	}
	for index := length - added; index < length; index++ {
		self.add(input.Get(index))
	}
}

func (self *restoreLine) add(point synapse.Point) {
	if !self.started {
		self.last, self.started = point, true
		self.mean = float64(point.Price) / self.decay
		self.moment = self.mean / self.decay
		return
	}
	elapsed := float64(int64(point.Time.Microsecond())-int64(self.last.Time.Microsecond())) / 1e6
	price := float64(self.last.Price)
	if self.last = point; !(elapsed > 0) {
		return
	}
	fall := self.decay * elapsed
	fade, rise := math.Exp(-fall), -math.Expm1(-fall)
	self.moment = (self.moment+elapsed*self.mean)*fade +
		price*(rise-fall*fade)/(self.decay*self.decay)
	self.mean = self.mean*fade + price*rise/self.decay
}

// NOTE: level is the line lag seconds before the last point: the level and the slope of the price
// held, weighed by the fading of decay.
func (self *restoreLine) level(lag float64) float64 {
	level, moment := self.decay*self.mean, self.decay*self.decay*self.moment
	return 2*level - moment - lag*self.decay*(level-moment)
}

// NOTE: answer is how the line lag seconds back answers e^(i f t): 2 g - g^2 - lag l (g - g^2) for
// g = l / (l + i f).
func (self *restoreLine) answer(frequency, lag float64) complex128 {
	ratio := complex(self.decay, 0) / complex(self.decay, frequency)
	return 2*ratio - ratio*ratio - complex(lag*self.decay, 0)*(ratio-ratio*ratio)
}

// NOTE: factorNormal factors the normal equations of least squares (the upper triangle of the
// matrix) by Cholesky in place, a millionth of the mean of the diagonal added to it, so that waves
// that answer alike do not swing the weights.
func factorNormal(matrix []float64, size int) error {
	trace := 0.0
	for index := range size {
		trace += matrix[index*size+index]
	}
	ridge := 1e-6 * trace / float64(size)
	for index := range size {
		matrix[index*size+index] += ridge
	}
	for row := range size {
		for column := row; column < size; column++ {
			sum := matrix[row*size+column]
			for inner := range row {
				sum -= matrix[inner*size+row] * matrix[inner*size+column]
			}
			if column != row {
				matrix[row*size+column] = sum / matrix[row*size+row]
			} else if sum <= 0 {
				return errors.New("matrix is not positive definite")
			} else {
				matrix[row*size+row] = math.Sqrt(sum)
			}
		}
	}
	return nil
}

func solveFactor(factor, vector []float64, size int) []float64 {
	result := make([]float64, size)
	for row := range size {
		sum := vector[row]
		for inner := range row {
			sum -= factor[inner*size+row] * result[inner]
		}
		result[row] = sum / factor[row*size+row]
	}
	for row := size - 1; row >= 0; row-- {
		sum := result[row]
		for inner := row + 1; inner < size; inner++ {
			sum -= factor[row*size+inner] * result[inner]
		}
		result[row] = sum / factor[row*size+row]
	}
	return result
}
