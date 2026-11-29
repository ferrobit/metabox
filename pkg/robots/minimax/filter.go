package minimax

import (
	"math"
	"math/cmplx"
)

type Family int

// NOTE: A section is [b0, b1, b2, a1, a2] with the gain of 1 at zero frequency. A real pole gives
// NOTE: a section of the first order (b2 = a2 = 0).
type section [5]float64

// NOTE: Filter is a causal low-pass filter of the price: the same sections as the chart filter of
// NOTE: the Fourier spectrum, run forward only. A live robot cannot look into the future, so the
// NOTE: line lags behind the price (the chart runs the sections forward and backward, without lag).
type Filter struct {
	sections [MaxOrder/2 + 1]section
	states   [MaxOrder/2 + 1][2]float64
	count    int
	period   float64
	ready    bool
}

// NOTE: Spectrum is the amplitude spectrum of a window of prices, computed like the chart indicator
// NOTE: "Fourier Spectrum of the Window": the line through the first and the last price is taken
// NOTE: away, the window is averaged down to SpectrumSamples points and weighted by a Hann window,
// NOTE: the amplitude is sampled at Points frequencies from 1 to Top waves per window on a log scale.
type Spectrum struct {
	Amplitude []float64
	Top       int
	Length    int
	residual  []float64
	counts    []float64
}

const (
	FamilyBessel Family = iota
	FamilyButterworth
	FamilyChebyshev
)

const (
	MaxOrder        = 8
	ChebyshevRipple = 0.5
	SpectrumSamples = 4096
	SpectrumPoints  = 600
	SpectrumLeast   = 8
	BesselRounds    = 500
	CutoffRounds    = 100
	PoleTolerance   = 1e-9
)

var familyNames = []string{"Bessel", "Butterworth", "Chebyshev"}

func FamilyName(family Family) string {
	if family < 0 || int(family) >= len(familyNames) {
		return "unknown"
	}
	return familyNames[family]
}

func MakeSpectrum(window int) Spectrum {
	samples := min(max(window-1, 1), SpectrumSamples)
	return Spectrum{Amplitude: make([]float64, 0, SpectrumPoints), residual: make([]float64, samples),
		counts: make([]float64, samples)}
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

// NOTE: Design moves the poles of the analog prototype to the cut-off of the period (in bars) and
// NOTE: turns them into digital sections by the bilinear transform with prewarping.
func (self *Filter) Design(family Family, order int, period float64) bool {
	var poles [MaxOrder]complex128
	if order < 1 || order > MaxOrder || family < FamilyBessel || family > FamilyChebyshev ||
		!(period > 2) {
		self.ready = false
		return false
	}
	analogPoles(family, order, &poles)
	warped := 2 * math.Tan(math.Pi/period)
	self.count, self.period = 0, period
	for index := range order {
		if pole := poles[index]; imag(pole) < -PoleTolerance {
			continue
		} else if real := real(pole) * warped; math.Abs(imag(pole)) <= PoleTolerance {
			base := 2 - real
			self.sections[self.count] = section{-real / base, -real / base, 0, (-real - 2) / base, 0}
			self.count++
		} else {
			imaginary := imag(pole) * warped
			square := real*real + imaginary*imaginary
			base := 4 - 4*real + square
			self.sections[self.count] = section{square / base, 2 * square / base, square / base,
				(2*square - 8) / base, (4 + 4*real + square) / base}
			self.count++
		}
	}
	self.ready = true
	return true
}

// NOTE: Reset puts every section into the steady state of a constant price.
func (self *Filter) Reset(value float64) {
	for index := range self.count {
		target := &self.sections[index]
		self.states[index] = [2]float64{value * (1 - target[0]), value * (target[2] - target[4])}
	}
}

func (self *Filter) Step(value float64) float64 {
	for index := range self.count {
		target, state := &self.sections[index], &self.states[index]
		output := target[0]*value + state[0]
		state[0] = target[1]*value - target[3]*output + state[1]
		state[1] = target[2]*value - target[4]*output
		value = output
	}
	return value
}

func (self *Spectrum) Compute(values []float64, harmonics int) bool {
	size := len(values)
	length := size - 1
	samples := min(length, len(self.residual))
	top := min(harmonics, samples/2)
	self.Amplitude, self.Top, self.Length = self.Amplitude[:0], top, length
	if size < SpectrumLeast || top < 2 {
		return false
	}
	slope := (values[length] - values[0]) / float64(length)
	residual, counts := self.residual[:samples], self.counts[:samples]
	clear(residual)
	clear(counts)
	for index := range length {
		bin := index * samples / length
		residual[bin] += values[index] - values[0] - slope*float64(index)
		counts[bin]++
	}
	weights := 0.0
	for index := range samples {
		weight := 0.5 - 0.5*math.Cos(2*math.Pi*float64(index)/float64(samples))
		residual[index] = residual[index] / counts[index] * weight
		weights += weight
	}
	points := min(size, SpectrumPoints)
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

func (self *Spectrum) Frequency(point int) float64 {
	return math.Pow(float64(self.Top), float64(point)/float64(len(self.Amplitude)-1))
}

// NOTE: FirstDip finds the first local minimum of the spectrum from the long waves on the left,
// NOTE: the dip a trader sees first on the chart, and returns its period in bars.
func (self *Spectrum) FirstDip() (float64, int, bool) {
	for point := 1; point+1 < len(self.Amplitude); point++ {
		if amplitude := self.Amplitude[point]; amplitude < self.Amplitude[point-1] &&
			amplitude <= self.Amplitude[point+1] {
			return float64(self.Length) / self.Frequency(point), point, true
		}
	}
	return 0, -1, false
}
