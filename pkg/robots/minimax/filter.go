package minimax

import (
	"math"
	"math/cmplx"
)

type Family int

// NOTE: A section is a pair of poles of the analog prototype (cut-off at 1 rad/s): speed is the
// NOTE: natural frequency of the pair, damping is 1/Q. A real pole gives a section of the first
// NOTE: order (pair is false, speed is the pole). The rates are the section at the period in use.
type section struct {
	speed   float64
	damping float64
	pair    bool
	rates   [3]float64
}

// NOTE: Filter is a causal low-pass filter of the price: the same transfer function as the chart
// NOTE: filter of the Fourier spectrum, run forward only. A live robot cannot look into the future,
// NOTE: so the line lags behind the price (the chart runs the sections forward and backward,
// NOTE: without lag). The sections are state variable filters with trapezoidal integrators: the
// NOTE: state of a section is its own output and the speed of it, not a mix of coefficients, so
// NOTE: Tune moves the cut-off while the filter runs and the line goes on without a jump. The
// NOTE: rates of the sections are those of one step of the length stride, in the units of the
// NOTE: period: Step takes a step of 1, Advance a step of any length (see there).
type Filter struct {
	sections [MaxOrder/2 + 1]section
	states   [MaxOrder/2 + 1][2]float64
	count    int
	period   float64
	stride   float64
	output   float64
	ready    bool
}

// NOTE: Spectrum is the amplitude spectrum of a window of prices, computed like the chart indicator
// NOTE: "Fourier Spectrum of the Window": the line through the first and the last price is taken
// NOTE: away, the window is averaged down to SpectrumSamples points and weighted by a Hann window,
// NOTE: the amplitude is sampled at Points frequencies from 1 to Top waves per window on a log
// NOTE: scale. Level is the spectrum averaged over the recent windows (see Average): one window
// NOTE: of a noisy price has ripples that move with every new sample, the average keeps what
// NOTE: lasts. Length is the number of steps between the samples of the window, Span is the time
// NOTE: the window covers: Length when the samples have no moments, else the time between the
// NOTE: first and the last one.
type Spectrum struct {
	Amplitude []float64
	Level     []float64
	Top       int
	Length    int
	Span      float64
	residual  []float64
	counts    []float64
	power     []float64
	plain     []float64
	first     float64
	rise      float64
	points    int
	blended   int
}

const (
	FamilyBessel Family = iota
	FamilyButterworth
	FamilyChebyshev
	FamilyNone
)

const (
	MaxOrder        = 8
	ChebyshevRipple = 0.5
	SpectrumSamples = 4096
	SpectrumPoints  = 600
	SpectrumLeast   = 8
	AdvanceShare    = 32.0
	AdvanceSteps    = 4096
	BesselRounds    = 500
	CutoffRounds    = 100
	PoleTolerance   = 1e-9
)

var familyNames = []string{"Bessel", "Butterworth", "Chebyshev", "None"}

func FamilyName(family Family) string {
	if family < 0 || int(family) >= len(familyNames) {
		return "unknown"
	}
	return familyNames[family]
}

func MakeSpectrum(window int) Spectrum {
	samples := min(max(window-1, 1), SpectrumSamples)
	return Spectrum{Amplitude: make([]float64, 0, SpectrumPoints),
		Level: make([]float64, 0, SpectrumPoints), residual: make([]float64, samples),
		counts: make([]float64, samples), power: make([]float64, 0, SpectrumPoints),
		plain: make([]float64, 0, samples), points: min(max(window, 2), SpectrumPoints)}
}

func analogPoles(family Family, order int, target *[MaxOrder]complex128) {
	switch family {
	case FamilyBessel:
		besselPoles(order, target)
	case FamilyButterworth:
		for index := range order {
			angle := math.Pi * float64(2*index+order+1) / float64(2*order)
			target[index] = complex(math.Cos(angle), math.Sin(angle))
		}
	default:
		epsilon := math.Sqrt(math.Pow(10, ChebyshevRipple/10) - 1)
		spread := math.Asinh(1/epsilon) / float64(order)
		scale := math.Cosh(math.Acosh(1/epsilon) / float64(order))
		for index := range order {
			angle := math.Pi * float64(2*index+1) / float64(2*order)
			target[index] = complex(-math.Sinh(spread)*math.Sin(angle)/scale,
				math.Cosh(spread)*math.Cos(angle)/scale)
		}
	}
}

// NOTE: The roots of the reverse Bessel polynomial (Durand-Kerner), scaled to -3 dB at 1 rad/s.
func besselPoles(order int, target *[MaxOrder]complex128) {
	var coefficients [MaxOrder + 1]float64
	for power := 0; power <= order; power++ {
		coefficients[power] = factorial(2*order-power) / (math.Pow(2, float64(order-power)) *
			factorial(power) * factorial(order-power))
	}
	for index := range order {
		target[index] = complex(0.4*math.Cos(2.1*float64(index)+0.3)-0.9,
			0.9*math.Sin(2.1*float64(index)+0.3))
	}
	for range BesselRounds {
		for index := range order {
			value := complex(coefficients[order], 0)
			for power := order - 1; power >= 0; power-- {
				value = value*target[index] + complex(coefficients[power], 0)
			}
			divisor := complex(coefficients[order], 0)
			for other := range order {
				if other != index {
					divisor *= target[index] - target[other]
				}
			}
			target[index] -= value / divisor
		}
	}
	gain := func(frequency float64) float64 {
		result := 1.0
		for index := range order {
			result *= cmplx.Abs(target[index]) / cmplx.Abs(complex(real(target[index]),
				frequency-imag(target[index])))
		}
		return result
	}
	low, high := 0.0, 10.0
	for range CutoffRounds {
		if middle := (low + high) / 2; gain(middle) > math.Sqrt2/2 {
			low = middle
		} else {
			high = middle
		}
	}
	for index := range order {
		target[index] /= complex(low, 0)
	}
}

func factorial(count int) float64 {
	result := 1.0
	for index := 2; index <= count; index++ {
		result *= float64(index)
	}
	return result
}

func (self *Filter) Period() float64 {
	return self.period
}

func (self *Filter) Ready() bool {
	return self.ready
}

// NOTE: Design takes the poles of the analog prototype of the family and puts the cut-off at the
// NOTE: period (in samples). The state is kept.
func (self *Filter) Design(family Family, order int, period float64) bool {
	var poles [MaxOrder]complex128
	if order < 1 || order > MaxOrder || family < FamilyBessel || family > FamilyChebyshev ||
		!(period > 2) {
		self.ready = false
		return false
	}
	analogPoles(family, order, &poles)
	self.count = 0
	for index := range order {
		if pole := poles[index]; imag(pole) < -PoleTolerance {
			continue
		} else if math.Abs(imag(pole)) <= PoleTolerance {
			self.sections[self.count] = section{speed: -real(pole)}
			self.count++
		} else {
			speed := cmplx.Abs(pole)
			self.sections[self.count] = section{speed: speed, damping: -2 * real(pole) / speed,
				pair: true}
			self.count++
		}
	}
	self.ready = true
	return self.Tune(period)
}

// NOTE: Tune moves the cut-off to another period: the bilinear transform with prewarping of every
// NOTE: section. The state is kept, so the output goes on from where it is.
func (self *Filter) Tune(period float64) bool {
	if !self.ready || !(period > 2) {
		return false
	}
	self.period, self.stride = period, 0
	self.pace(1)
	return true
}

// NOTE: pace sets the rates of the sections for steps of the given length.
func (self *Filter) pace(stride float64) {
	if stride == self.stride {
		return
	}
	warped := math.Tan(math.Pi * stride / self.period)
	self.stride = stride
	for index := range self.count {
		target := &self.sections[index]
		if rate := target.speed * warped; target.pair {
			first := 1 / (1 + rate*(rate+target.damping))
			target.rates = [3]float64{first, rate * first, rate * rate * first}
		} else {
			target.rates = [3]float64{rate / (1 + rate), 0, 0}
		}
	}
}

// NOTE: Reset puts every section into the steady state of a constant price.
func (self *Filter) Reset(value float64) {
	self.output = value
	for index := range self.count {
		if self.sections[index].pair {
			self.states[index] = [2]float64{0, value}
		} else {
			self.states[index] = [2]float64{value, 0}
		}
	}
}

func (self *Filter) Step(value float64) float64 {
	self.pace(1)
	self.output = self.run(value)
	return self.output
}

// NOTE: Advance runs the filter over a stretch of time in which the price stood at `value`: the
// NOTE: time between two ticks, in the units of the period. Ticks do not come evenly, so the
// NOTE: stretch is any: none leaves the line where it is, a long one is cut into steps of at most
// NOTE: 1/AdvanceShare of the period (a section takes its input as a slope from the price before
// NOTE: to this one over a step, so a step must be short against the period), and after
// NOTE: AdvanceSteps of them the line has come to the price anyway.
func (self *Filter) Advance(value, elapsed float64) float64 {
	if !(elapsed > 0) {
		return self.output
	}
	limit := self.period / AdvanceShare
	steps := min(max(int(math.Ceil(elapsed/limit)), 1), AdvanceSteps)
	self.pace(min(elapsed/float64(steps), limit))
	for range steps {
		self.output = self.run(value)
	}
	return self.output
}

func (self *Filter) run(value float64) float64 {
	for index := range self.count {
		target, state := &self.sections[index], &self.states[index]
		if target.pair {
			rest := value - state[1]
			band := target.rates[0]*state[0] + target.rates[1]*rest
			value = state[1] + target.rates[1]*state[0] + target.rates[2]*rest
			state[0], state[1] = 2*band-state[0], 2*value-state[1]
		} else {
			change := (value - state[0]) * target.rates[0]
			value = state[0] + change
			state[0] = value + change
		}
	}
	return value
}

// NOTE: Compute takes the samples of the window and the moments they came at: nil when the samples
// NOTE: are even (bars, or ticks counted by number). Ticks do not come evenly, and a price stands
// NOTE: until the next tick: the window is cut into even cells of time and a cell gets the mean
// NOTE: of the standing price over it, the exact integral, whatever the pauses between the ticks.
func (self *Spectrum) Compute(moments, values []float64, harmonics int) bool {
	size := len(values)
	length := size - 1
	samples := min(length, len(self.residual))
	top := min(harmonics, samples/2)
	self.Amplitude, self.Top, self.Length, self.Span = self.Amplitude[:0], top, length, 0
	self.plain = self.plain[:0]
	if size < SpectrumLeast || top < 2 {
		return false
	}
	span, origin := float64(length), 0.0
	if moments != nil {
		span, origin = moments[length]-moments[0], moments[0]
	}
	if !(span > 0) {
		return false
	}
	slope, cell := (values[length]-values[0])/span, span/float64(samples)
	residual, counts := self.residual[:samples], self.counts[:samples]
	clear(residual)
	clear(counts)
	for index := range length {
		from, to := float64(index), float64(index+1)
		if moments != nil {
			from, to = moments[index]-origin, moments[index+1]-origin
		}
		for bin := min(int(from/cell), samples-1); from < to; bin++ {
			edge := to
			if bin < samples-1 {
				edge = min(float64(bin+1)*cell, to)
			}
			if edge > from {
				residual[bin] += (values[index] - values[0] - slope*from) * (edge - from)
				counts[bin] += edge - from
				from = edge
			}
		}
	}
	weights := 0.0
	for index := range samples {
		weight := 0.5 - 0.5*math.Cos(2*math.Pi*float64(index)/float64(samples))
		if counts[index] > 0 {
			residual[index] /= counts[index]
		}
		self.plain = append(self.plain, residual[index])
		residual[index] *= weight
		weights += weight
	}
	self.Span, self.first, self.rise = span, values[0], values[length]-values[0]
	points := self.points
	for point := range points {
		frequency := math.Pow(float64(top), float64(point)/float64(points-1))
		step := 2 * math.Pi * frequency / float64(samples)
		turnCos, turnSin := math.Cos(step), math.Sin(step)
		cos, sin, real, imaginary := 1.0, 0.0, 0.0, 0.0
		for index := range samples {
			real += residual[index] * cos
			imaginary += residual[index] * sin
			cos, sin = cos*turnCos-sin*turnSin, sin*turnCos+cos*turnSin
		}
		self.Amplitude = append(self.Amplitude, 2*math.Hypot(real, imaginary)/weights)
	}
	return true
}

// NOTE: Restore rebuilds the prices of the last window without its short waves: the Fourier
// NOTE: series of the window is cut after `waves` waves per window and turned back into prices,
// NOTE: len(target) of them, evenly in time from the first sample of the window to the last. The
// NOTE: last kept wave fades in with the fraction of `waves`, so the curve does not jump when
// NOTE: the cut moves. This is hindsight: every point knows the prices on both sides of it, and
// NOTE: the ends are tied to the first and the last price of the window.
func (self *Spectrum) Restore(waves float64, target []float64) bool {
	samples := len(self.plain)
	if samples < 2 || len(target) < 2 || !(waves >= 0) {
		return false
	}
	mean := 0.0
	for _, value := range self.plain {
		mean += value
	}
	mean /= float64(samples)
	for index := range target {
		target[index] = self.first + self.rise*float64(index)/float64(len(target)-1) + mean
	}
	for wave := 1; wave <= min(int(waves)+1, samples/2); wave++ {
		weight := min(waves-float64(wave-1), 1)
		if !(weight > 0) {
			break
		}
		step := 2 * math.Pi * float64(wave) / float64(samples)
		turnCos, turnSin := math.Cos(step), math.Sin(step)
		cos, sin, real, imaginary := math.Cos(step/2), math.Sin(step/2), 0.0, 0.0
		for _, value := range self.plain {
			real += value * cos
			imaginary += value * sin
			cos, sin = cos*turnCos-sin*turnSin, sin*turnCos+cos*turnSin
		}
		scale := weight * 2 / float64(samples) * (step / 2) / math.Sin(step/2)
		step = 2 * math.Pi * float64(wave) / float64(len(target)-1)
		turnCos, turnSin, cos, sin = math.Cos(step), math.Sin(step), 1, 0
		for index := range target {
			target[index] += scale * (real*cos + imaginary*sin)
			cos, sin = cos*turnCos-sin*turnSin, sin*turnCos+cos*turnSin
		}
	}
	return true
}

func (self *Spectrum) Frequency(point int) float64 {
	return math.Pow(float64(self.Top), float64(point)/float64(len(self.Amplitude)-1))
}

// NOTE: Average blends the last spectrum into Level with the given share (1 takes it alone). The
// NOTE: powers are blended, each spectrum scaled to the mean power of 1, so a calm window weighs
// NOTE: as much as a wild one.
func (self *Spectrum) Average(share float64) {
	total := 0.0
	for _, amplitude := range self.Amplitude {
		total += amplitude * amplitude
	}
	if len(self.power) != len(self.Amplitude) || self.blended != self.Top {
		self.power, self.blended, share = self.power[:len(self.Amplitude)], self.Top, 1
	}
	scale := 0.0
	if total > 0 {
		scale = float64(len(self.Amplitude)) / total
	}
	self.Level = self.Level[:len(self.Amplitude)]
	for index, amplitude := range self.Amplitude {
		self.power[index] += share * (amplitude*amplitude*scale - self.power[index])
		self.Level[index] = math.Sqrt(self.power[index])
	}
}

// NOTE: FirstDip finds the first dip of Level from the long waves on the left, the dip a trader
// NOTE: sees first on the chart, and returns its period in the units of Span. A dip counts when
// NOTE: the level falls into it by `depth` dB from the peak before it and rises by `depth` dB
// NOTE: after it: 0 takes the first local minimum, however shallow.
func (self *Spectrum) FirstDip(depth float64) (float64, int, bool) {
	if len(self.Level) < 3 {
		return 0, -1, false
	}
	ratio := math.Pow(10, depth/20)
	peak, low, place := self.Level[0], self.Level[0], 0
	for point := 1; point < len(self.Level); point++ {
		if level := self.Level[point]; level < low {
			low, place = level, point
		} else if low < peak && level >= low*ratio && peak >= low*ratio {
			return self.Span / self.Frequency(place), place, true
		} else if level > peak {
			peak, low, place = level, level, point
		}
	}
	return 0, -1, false
}
