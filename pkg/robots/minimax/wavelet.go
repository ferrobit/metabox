package minimax

import (
	"math"
)

// NOTE: Scalogram is a spectrum that is never computed as a whole: it is kept up with every new
// NOTE: sample. Each of its points is a wave of one period that fades into the past (a causal
// NOTE: wavelet, `cycles` periods long): a sample adds its change of the price to every wave, the
// NOTE: time since the sample before turns and fades them. So the cost of a sample is one pass
// NOTE: over the points, the pauses between ticks are taken as they are, and an old error fades
// NOTE: with the wave instead of piling up: nothing has to be computed again from time to time.
// NOTE: The points stand at the frequencies of a Spectrum, from 1 to Top waves per Span. A wave
// NOTE: of a longer period is longer in time too, so long waves are measured exactly and short
// NOTE: ones fast: against the spectrum of a window the level falls slower to the short waves.
type Scalogram struct {
	speeds    []float64
	decays    []float64
	real      []float64
	imaginary []float64
	turnCos   []float64
	turnSin   []float64
	elapsed   float64
	last      float64
	started   bool
	span      float64
	top       int
}

const (
	ScalogramPoints = 120
	MinCycles       = 0.5
	MaxCycles       = 64
)

func MakeScalogram() Scalogram {
	return Scalogram{speeds: make([]float64, 0, ScalogramPoints),
		decays: make([]float64, 0, ScalogramPoints), real: make([]float64, ScalogramPoints),
		imaginary: make([]float64, ScalogramPoints), turnCos: make([]float64, ScalogramPoints),
		turnSin: make([]float64, ScalogramPoints)}
}

func (self *Scalogram) Ready() bool {
	return len(self.speeds) > 0
}

// NOTE: Design puts the waves at the periods from span down to span/top and forgets what was.
func (self *Scalogram) Design(span float64, top int, cycles float64) bool {
	self.speeds, self.decays, self.started = self.speeds[:0], self.decays[:0], false
	if !(span > 0) || top < 2 || !(cycles >= MinCycles) || cycles > MaxCycles {
		return false
	}
	self.span, self.top, self.elapsed = span, top, -1
	clear(self.real)
	clear(self.imaginary)
	for point := range ScalogramPoints {
		frequency := math.Pow(float64(top), float64(point)/float64(ScalogramPoints-1)) / span
		self.speeds = append(self.speeds, 2*math.Pi*frequency)
		self.decays = append(self.decays, frequency/cycles)
	}
	return true
}

// NOTE: Add takes a sample that came `elapsed` after the one before. Ticks of one stream often
// NOTE: come at the same distance (stamps of whole seconds, bars), so the turns of that distance
// NOTE: are kept for the next sample.
func (self *Scalogram) Add(value, elapsed float64) {
	if !self.started {
		self.last, self.started = value, true
		return
	}
	change := value - self.last
	self.last = value
	if !(elapsed > 0) {
		for point := range self.speeds {
			self.real[point] += change
		}
		return
	}
	if elapsed != self.elapsed {
		self.elapsed = elapsed
		for point, speed := range self.speeds {
			fade := math.Exp(-self.decays[point] * elapsed)
			sin, cos := math.Sincos(speed * elapsed)
			self.turnCos[point], self.turnSin[point] = fade*cos, fade*sin
		}
	}
	for point := range self.speeds {
		real, imaginary := self.real[point], self.imaginary[point]
		self.real[point] = real*self.turnCos[point] + imaginary*self.turnSin[point] + change
		self.imaginary[point] = imaginary*self.turnCos[point] - real*self.turnSin[point]
	}
}

// NOTE: Fill gives the waves to a spectrum as its last amplitudes: Average and FirstDip go on from
// NOTE: there as after Compute.
func (self *Scalogram) Fill(target *Spectrum, length int) bool {
	target.Amplitude = target.Amplitude[:0]
	if !self.Ready() {
		return false
	}
	target.Top, target.Length, target.Span = self.top, length, self.span
	for point := range self.speeds {
		target.Amplitude = append(target.Amplitude,
			math.Hypot(self.real[point], self.imaginary[point]))
	}
	return true
}
