package transform

import (
	"errors"
	"fmt"
	"math"
	"math/cmplx"

	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/synapse"
)

// NOTE: Restore draws the price back from its waves. The waves of a window (Fourier, the Cycles
// of ArrayInfo 0) give the price of that window: Points values (auto: as many as In is expected to
// hold, at most 4096) evenly in time from the first point of In to the last one, the waves plus the
// line of the trend of the points (Trend, as the transform removed it; none without Line). A wave
// stands for the stretch of frequencies about it, so the waves of the harmonics of the window
// count once, as in a Fourier series, and filtered waves give the filtered price. In are the points
// the waves were computed from: the phase of a wave is taken at the last of them. The waves of
// fading wavelets (Wavelet, Cycles above 0) know the price at the last point only: every new
// spectrum gives a point at the time of the last point of In, the points of the span of In stay
// and the room grows with In. The waves and a fading line of the trend give the price back by
// weights solved by least squares once for the periods of the waves (Trend mean or a line, as the
// wavelet removed it): (2 * waves)^3 / 6 steps, once.
type Restore struct {
	Conf struct {
		Points synapse.AutoCount `default:"auto" min:"2" max:"4096"`
		Trend  Trend             `default:"ends"`
		Line   bool              `default:"true"`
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
	line    restoreLine
	cycles  float64
	waves   uint64
	points  uint64
}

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

var (
	_ synapse.Block     = &Restore{}
	_ synapse.Describer = &Restore{}
)

func (self *Restore) Init(init *synapse.Init) error {
	var err error
	self.Free()
	info := self.In.In.Info()
	self.cycles = float64(self.In.Waves.Info().Cycles)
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
	self.prepare(span, step)
	for index := range count {
		seconds, value := step*float64(index), 0.0
		for offset := range self.terms {
			term := &self.terms[offset]
			value += real(term.value)
			term.value *= term.turn
		}
		if self.Conf.Line {
			value += mean + slope*(seconds-span/2)
		}
		output.Push(synapse.Point{Time: quote.NewTime(start+uint64(math.Round(seconds*1e6)), 0),
			Price: synapse.Double(value)})
	}
	return nil
}

func (self *Restore) Free() {
	self.Out.Out, self.terms, self.weights, self.periods = synapse.Array[synapse.Point]{}, nil,
		nil, nil
	self.line, self.cycles, self.waves, self.points = restoreLine{}, 0, 0, 0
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
	switch self.Conf.Trend {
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
// window count once, as in a Fourier series.
func (self *Restore) prepare(span, step float64) {
	waves := self.In.Waves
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
			value: wave.Value * complex(span*width/(2*math.Pi), 0) * complex(cos, sin),
			turn:  complex(turnCos, turnSin)})
	}
}

// NOTE: follow gives the price of the waves of wavelets at the time of the last point of In: the
// weights are solved again for new periods, the line of the trend takes every new point, the
// points older than the first one of In leave.
func (self *Restore) follow() error {
	waves, input, output := self.In.Waves, self.In.In, &self.Out.Out
	if input.Length() == 0 {
		self.line.started, self.points = false, input.Version()
		output.Reset()
		return nil
	} else if waves.Length() != 0 && !self.known(waves) {
		if err := self.solve(waves); err != nil {
			return fmt.Errorf("failed to solve weights of %v waves: %w", waves.Length(), err)
		}
	}
	if input.Version() != self.points && self.line.decay > 0 {
		self.points = input.Version()
		self.line.follow(input)
	}
	if waves.Version() == self.waves || waves.Length() == 0 || !self.line.started {
		return nil
	}
	self.waves = waves.Version()
	value, now := 0.0, input.Last().Time
	if self.Conf.Line {
		value = self.line.level()
	}
	for index := range waves.Length() {
		value += real(self.weights[index] * waves.Get(index).Value)
	}
	output.Reserve(input.Capacity())
	edge, gone := input.Get(0).Time.Microsecond(), 0
	for gone < output.Length() && output.Get(gone).Time.Microsecond() < edge {
		gone++
	}
	if output.Drop(gone); output.Length() == 0 ||
		output.Last().Time.Microsecond() < now.Microsecond() {
		output.Push(synapse.Point{Time: now, Price: synapse.Double(value)})
	}
	return nil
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

// NOTE: solve finds the weights of the waves by least squares: for the frequencies from a tenth
// of the one of the longest wave to the one of the shortest, the waves so weighed and the fading
// line of the trend give a sine of the price back. A wave answers a sine as a wavelet of its
// period and Cycles does (answer), the line fades twice as fast as the longest wave turns.
func (self *Restore) solve(waves *synapse.Array[synapse.Wave]) error {
	count := waves.Length()
	self.periods, self.weights = self.periods[:0], make([]complex128, count)
	lowest, highest := math.Inf(1), 0.0
	for index := range count {
		period := waves.Get(index).Period
		self.periods = append(self.periods, period)
		if seconds := period.Seconds(); seconds > 0 {
			lowest, highest = min(lowest, 2*math.Pi/seconds), max(highest, 2*math.Pi/seconds)
		}
	}
	self.line, self.points = restoreLine{decay: 2 * lowest}, 0
	if highest == 0 {
		self.line.decay = 0
		return nil
	}
	size, samples, bottom := 2*count, 2*count, lowest/10
	matrix, vector := make([]float64, size*size), make([]float64, size)
	realRow, imaginaryRow := make([]float64, size), make([]float64, size)
	for sample := range samples {
		frequency := bottom * math.Pow(highest/bottom,
			float64(sample)/float64(max(samples-1, 1)))
		target := 1 - self.line.answer(frequency)
		for index := range count {
			own, cross := complex(0, 0), complex(0, 0)
			if seconds := self.periods[index].Seconds(); seconds > 0 {
				ahead := cmplx.Conj(self.answer(seconds, -frequency))
				behind := self.answer(seconds, frequency)
				own, cross = (ahead+behind)/2, (ahead-behind)*complex(0, 0.5)
			}
			realRow[index], imaginaryRow[index] = real(own), imag(own)
			realRow[count+index], imaginaryRow[count+index] = real(cross), imag(cross)
		}
		for row := range size {
			for column := row; column < size; column++ {
				matrix[row*size+column] += realRow[row]*realRow[column] +
					imaginaryRow[row]*imaginaryRow[column]
			}
			vector[row] += realRow[row]*real(target) + imaginaryRow[row]*imag(target)
		}
	}
	if result, err := solveNormal(matrix, vector, size); err != nil {
		return err
	} else {
		for index := range count {
			self.weights[index] = complex(result[index], result[count+index])
		}
		return nil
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
	if self.Conf.Trend != TrendMean {
		level, slope = 2*first-first*first, complex(decay, 0)*(first-first*first)
	}
	return complex(2*decay, 0) * (1/(speed+rate) - (level-slope/speed)/speed)
}

func (self *Restore) Description() string {
	return "The price built back from waves: the trend line plus the waves, over the window " +
		"(Fourier) or point by point (Wavelet)."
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

// NOTE: level is the line at the last point: the level and the slope of the price held, weighed
// by the fading of decay.
func (self *restoreLine) level() float64 {
	level := self.decay * self.mean
	return 2*level - self.decay*self.decay*self.moment
}

// NOTE: answer is how the level of the line answers e^(i f t): 2 g - g^2 for g = l / (l + i f).
func (self *restoreLine) answer(frequency float64) complex128 {
	ratio := complex(self.decay, 0) / complex(self.decay, frequency)
	return 2*ratio - ratio*ratio
}

// NOTE: solveNormal solves the normal equations of least squares (the upper triangle of the
// matrix) by Cholesky, a millionth of the mean of the diagonal added to it, so that waves that
// answer alike do not swing the weights.
func solveNormal(matrix, vector []float64, size int) ([]float64, error) {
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
				return nil, errors.New("matrix is not positive definite")
			} else {
				matrix[row*size+row] = math.Sqrt(sum)
			}
		}
	}
	result := make([]float64, size)
	for row := range size {
		sum := vector[row]
		for inner := range row {
			sum -= matrix[inner*size+row] * result[inner]
		}
		result[row] = sum / matrix[row*size+row]
	}
	for row := size - 1; row >= 0; row-- {
		sum := result[row]
		for inner := row + 1; inner < size; inner++ {
			sum -= matrix[row*size+inner] * result[inner]
		}
		result[row] = sum / matrix[row*size+row]
	}
	return result, nil
}
