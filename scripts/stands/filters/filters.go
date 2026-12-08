package main

import (
	"errors"
	"flag"
	"fmt"
	"math"
	"math/cmplx"
	"math/rand/v2"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

type options struct {
	work    string
	day     string
	period  float64
	samples int
	moments int
	ticks   int
	at      float64
}

type tick struct {
	microsecond uint64
	bid         float64
}

type causal struct {
	name  string
	note  string
	class string
	curve []float64
	miss  float64
	lag   float64
}

type stand struct {
	options  options
	name     string
	count    int
	start    uint64
	day      uint64
	step     float64
	values   []float64
	smooth   []float64
	sharp    []float64
	first    int
	last     int
	noise    float64
	rough    float64
	backs    []float64
	misses   [][]float64
	filters  []causal
	checks   []check
	failures int
}

type check struct {
	passed bool
	text   string
}

type transformer struct {
	size   int
	roots  []complex128
	buffer []complex128
	curve  []float64
}

const (
	Microsecond = 1e6
	Day         = 86400 * Microsecond
	Reach       = 12
	Hour        = 3600.0
)

func main() {
	start := time.Now()
	options, files, err := parseOptions()
	if err != nil {
		fmt.Fprintf(os.Stderr, "filters: %v\n", err)
		os.Exit(2)
	}
	stand := &stand{options: options, backs: []float64{0, 0.25, 0.5, 1, 2, 3}}
	if err = stand.run(files); err != nil {
		fmt.Fprintf(os.Stderr, "filters: %v\n", err)
		os.Exit(2)
	}
	fmt.Printf("done in %.1f s, %v failed\n", time.Since(start).Seconds(), stand.failures)
	if stand.failures != 0 {
		os.Exit(1)
	}
}

func parseOptions() (options, []string, error) {
	result := options{at: -1}
	period, at := "", ""
	flag.StringVar(&result.work, "work", filepath.Join(os.TempDir(), "metabox-filters"),
		"folder for the report")
	flag.StringVar(&result.day, "day", "", "day of the moments, 2006-01-02 (default: the last "+
		"day of the file that has ticks of the day before it)")
	flag.StringVar(&period, "period", "5m", "cut period: shorter waves are taken away")
	flag.IntVar(&result.samples, "samples", 131072, "grid points of the window of 24 hours, "+
		"a power of two")
	flag.IntVar(&result.moments, "moments", 720, "moments of 'now' the edge is measured at")
	flag.IntVar(&result.ticks, "ticks", 500000, "synthetic ticks when no file is given")
	flag.StringVar(&at, "at", "", "time of the day in the middle of the charts, 15:04 (default: "+
		"the strongest move of the day)")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "usage: filters [options] [file]\n"+
			"Takes the short waves out of the ticks of a file (any import format, e.g. MetaTrader 5\n"+
			"tkc) by a Fourier transform of a window of 24 hours and by filters of the past only,\n"+
			"measures the error at the right edge and the lag, and writes a report with charts.\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	var err error
	if result.period, err = parsePeriod(period); err != nil {
		return options{}, nil, fmt.Errorf("failed to parse period '%v': %w", period, err)
	} else if result.samples < 1024 || result.samples&(result.samples-1) != 0 {
		return options{}, nil, fmt.Errorf("invalid samples (%v), expected a power of two from 1024",
			result.samples)
	} else if result.moments < 2 || result.ticks < 1000 || flag.NArg() > 1 {
		return options{}, nil, errors.New("expected at least 2 moments, 1000 ticks, one file")
	} else if moment, err := time.Parse("15:04", at); at != "" && err != nil {
		return options{}, nil, fmt.Errorf("failed to parse time '%v': %w", at, err)
	} else if at != "" {
		result.at = float64(moment.Hour()*3600 + moment.Minute()*60)
	}
	if step := 86400 / float64(result.samples); result.period < 8*step ||
		result.period > Hour {
		return options{}, nil, fmt.Errorf("invalid period (%v s), expected %.0f s to 1 h",
			result.period, 8*step)
	}
	return result, flag.Args(), nil
}

func syntheticTicks(count int) []tick {
	random := rand.New(rand.NewPCG(7, 11))
	result := make([]tick, count)
	microsecond, bid := uint64(1796083200*Microsecond), 1.085
	for index := range result {
		microsecond += uint64(random.ExpFloat64() * 0.4 * Microsecond)
		bid += random.NormFloat64() * 1.4e-5
		result[index] = tick{microsecond: microsecond, bid: bid}
	}
	return result
}

func (self *stand) run(files []string) error {
	var err error
	ticks, started := syntheticTicks(self.options.ticks), time.Now()
	if self.name = "synthetic random walk"; len(files) != 0 {
		if ticks, self.name, err = readTicks(files[0]); err != nil {
			return fmt.Errorf("failed to read ticks: %w", err)
		}
	}
	if !slices.IsSortedFunc(ticks, compareTicks) {
		slices.SortStableFunc(ticks, compareTicks)
	}
	fmt.Printf("read %v: %v ticks in %.1f s\n", self.name, len(ticks),
		time.Since(started).Seconds())
	if err = self.lay(ticks); err != nil {
		return fmt.Errorf("failed to lay the ticks on a grid: %w", err)
	}
	self.measure()
	path := filepath.Join(self.options.work, "report.html")
	if err = os.MkdirAll(self.options.work, 0o755); err != nil {
		return fmt.Errorf("failed to create work folder '%v': %w", self.options.work, err)
	} else if err = os.WriteFile(path, self.page(), 0o644); err != nil {
		return fmt.Errorf("failed to write report '%v': %w", path, err)
	}
	fmt.Printf("report: %v\n", fileLink(path))
	return nil
}

// NOTE: fileLink is the path of a file as a link that a terminal opens by a click.
func fileLink(path string) string {
	if absolute, err := filepath.Abs(path); err == nil {
		path = absolute
	}
	link := url.URL{Scheme: "file", Path: filepath.ToSlash(path)}
	return link.String()
}

func compareTicks(left, right tick) int {
	if left.microsecond < right.microsecond {
		return -1
	} else if left.microsecond > right.microsecond {
		return 1
	}
	return 0
}

// NOTE: lay puts the bid held between the ticks on an even grid of two windows of 24 hours: the
// day before the day of the moments and that day. A moment of "now" needs a whole window before
// it and Reach periods (an hour at least) of ticks after it for the line known afterwards.
func (self *stand) lay(ticks []tick) error {
	samples := self.options.samples
	day, err := self.pick(ticks)
	if err != nil {
		return err
	}
	self.day, self.start, self.step = day, day-Day, 86400/float64(samples)
	self.values, self.count = make([]float64, 2*samples), 0
	offset, held := 0, ticks[0].bid
	for index := range self.values {
		moment := self.start + uint64(float64(index)*self.step*Microsecond)
		for ; offset < len(ticks) && ticks[offset].microsecond <= moment; offset++ {
			held = ticks[offset].bid
			if ticks[offset].microsecond >= self.start {
				self.count++
			}
		}
		self.values[index] = held
	}
	final := len(self.values) - 1
	if tail := ticks[len(ticks)-1].microsecond; tail <= day {
		return fmt.Errorf("no ticks on the day %v",
			time.UnixMicro(int64(day)).UTC().Format(time.DateOnly))
	} else if tail < self.start+2*Day {
		final = int(float64(tail-self.start) / Microsecond / self.step)
	}
	reserve := int(math.Ceil(max(Reach*self.options.period, Hour) / self.step))
	if self.first, self.last = samples, final-reserve; self.last-self.first < 4*reserve {
		return fmt.Errorf("too few ticks after the start of the day %v",
			time.UnixMicro(int64(day)).UTC().Format(time.DateOnly))
	}
	return nil
}

func (self *stand) pick(ticks []tick) (uint64, error) {
	if self.options.day != "" {
		date, err := time.Parse(time.DateOnly, self.options.day)
		if err != nil {
			return 0, fmt.Errorf("failed to parse day '%v': %w", self.options.day, err)
		}
		return uint64(date.UnixMicro()), nil
	}
	counts := map[uint64]int{}
	for _, item := range ticks {
		counts[item.microsecond/Day]++
	}
	tail := ticks[len(ticks)-1].microsecond
	for day := tail / Day; day > 0 && day >= ticks[0].microsecond/Day; day-- {
		if counts[day] >= 1000 && counts[day-1] >= 1000 && tail-day*Day >= 6*Hour*Microsecond {
			return day * Day, nil
		}
	}
	return 0, errors.New("no day with 6 hours of ticks and ticks of the day before it")
}

func (self *stand) measure() {
	samples, period, step := self.options.samples, self.options.period, self.step
	whole := makeTransformer(2 * samples)
	for index, value := range self.values {
		whole.buffer[index] = complex(value, 0)
	}
	whole.forward()
	whole.inverse()
	worst := 0.0
	for index, value := range self.values {
		worst = max(worst, math.Abs(real(whole.buffer[index])-value))
	}
	self.check(worst < 1e-9, "the inverse transform gives the grid back: worst difference %.1e",
		worst)
	self.smooth, self.sharp = make([]float64, 2*samples), make([]float64, 2*samples)
	whole.lowpass(self.values, self.smooth, step, period, false)
	whole.lowpass(self.values, self.sharp, step, period, true)
	self.noise = self.distance(self.values, self.smooth, 0)
	self.rough = self.distance(self.values, self.sharp, 0)
	limit := int(period / step)
	shift := float64(self.shift(self.smooth, self.values, limit)) * step
	self.check(math.Abs(shift) <= period/50, "inside the window the line has no lag: best shift "+
		"against the price %.1f s", shift)
	self.misses = [][]float64{self.edge(self.smooth, false), self.edge(self.sharp, true)}
	self.check(self.misses[0][0] > 0.5, "the last point knows no future: its error is %.2f of "+
		"the noise taken away (above 0.5)", self.misses[0][0])
	self.check(self.misses[0][3] < 0.05, "a period back from the edge the smooth cut has "+
		"settled: error %.3f of the noise (below 0.05)", self.misses[0][3])
	self.filters = []causal{
		{name: "EMA", note: "exponential average", curve: self.average(1, false)},
		{name: "Butterworth 2", note: "smooth, late", class: "two", curve: self.butterworth()},
		{name: "Brown line", note: "2 EMA - EMA of EMA: lead, overshoot", class: "three",
			curve: self.average(brownRate(), true)}}
	for index := range self.filters {
		filter := &self.filters[index]
		filter.miss = self.distance(filter.curve, self.smooth, 0) / self.noise
		filter.lag = float64(self.shift(filter.curve, self.smooth, limit)) * step
	}
	lag := self.filters[1].lag
	self.check(math.Abs(lag-0.225*period) < 0.25*0.225*period, "Butterworth 2 of the past only "+
		"is late by %.0f s (theory %.0f s)", lag, 0.225*period)
	self.print()
}

func (self *stand) check(passed bool, format string, arguments ...any) {
	mark := "ok  "
	if !passed {
		mark = "FAIL"
		self.failures++
	}
	text := fmt.Sprintf(format, arguments...)
	self.checks = append(self.checks, check{passed: passed, text: text})
	fmt.Printf("%v %v\n", mark, text)
}

func (self *stand) print() {
	point := math.Pow(10, -float64(self.digits()))
	fmt.Printf("\n%v ticks in two days, grid of %.3f s, cut period %.0f s, %v moments of %v\n",
		self.count, self.step, self.options.period, self.options.moments,
		time.UnixMicro(int64(self.day)).UTC().Format(time.DateOnly))
	fmt.Printf("noise taken away: %.2f points (smooth cut), %.2f points (sharp cut)\n",
		self.noise/point, self.rough/point)
	fmt.Printf("\nerror of the Fourier line against the line known afterwards, in parts of "+
		"the noise\n%-22v", "back from now")
	for _, back := range self.backs {
		fmt.Printf("%8.0f s", back*self.options.period)
	}
	for index, name := range []string{"smooth cut", "sharp cut"} {
		fmt.Printf("\n%-22v", name)
		for _, miss := range self.misses[index] {
			fmt.Printf("%10.2f", miss)
		}
	}
	fmt.Printf("\n\nfilters of the past only\n%-22v%12v%10v\n", "filter", "error now", "lag s")
	for _, filter := range self.filters {
		fmt.Printf("%-22v%12.2f%10.0f\n", filter.name, filter.miss, filter.lag)
	}
	fmt.Println()
}

// NOTE: digits is the number of decimal digits of the prices: 3 for prices above 20 (JPY pairs),
// 5 otherwise.
func (self *stand) digits() int {
	if self.values[self.first] > 20 {
		return 3
	}
	return 5
}

func (self *stand) moment(index int) int {
	return self.first + (self.last-self.first)*index/(self.options.moments-1)
}

func (self *stand) clock(index int) float64 {
	return float64(index-self.options.samples) * self.step
}

// NOTE: distance is the root mean square of left shifted by shift against right over the moments.
func (self *stand) distance(left, right []float64, shift int) float64 {
	sum := 0.0
	for index := self.first; index <= self.last; index++ {
		difference := left[index+shift] - right[index]
		sum += difference * difference
	}
	return math.Sqrt(sum / float64(self.last-self.first+1))
}

// NOTE: shift is how many grid points left runs behind right: the shift of the least distance.
func (self *stand) shift(left, right []float64, limit int) int {
	result, least := 0, math.Inf(1)
	for shift := -limit; shift <= limit; shift++ {
		if distance := self.distance(left, right, shift); distance < least {
			result, least = shift, distance
		}
	}
	return result
}

// NOTE: edge is the error of the line of a window that ends at a moment against the line known
// afterwards, at every distance of backs from the moment, in parts of the noise taken away at
// the same moments.
func (self *stand) edge(reference []float64, sharp bool) []float64 {
	samples, period, moments := self.options.samples, self.options.period, self.options.moments
	squares := make([]float64, moments*len(self.backs))
	self.parallel(moments, func(worker *transformer, index int) {
		now := self.moment(index)
		worker.lowpass(self.values[now-samples+1:now+1], worker.curve, self.step, period, sharp)
		for offset, back := range self.backs {
			shift := int(math.Round(back * period / self.step))
			difference := worker.curve[samples-1-shift] - reference[now-shift]
			squares[index*len(self.backs)+offset] = difference * difference
		}
	})
	result, noise := make([]float64, len(self.backs)), 0.0
	for index, square := range squares {
		result[index%len(self.backs)] += square
	}
	for index := range moments {
		difference := self.values[self.moment(index)] - reference[self.moment(index)]
		noise += difference * difference
	}
	for index := range result {
		result[index] = math.Sqrt(result[index] / noise)
	}
	return result
}

func (self *stand) parallel(count int, workFunc func(worker *transformer, index int)) {
	var group sync.WaitGroup
	var next atomic.Int64
	for range min(runtime.GOMAXPROCS(0), count) {
		group.Add(1)
		go func() {
			defer group.Done()
			worker := makeTransformer(self.options.samples)
			for index := int(next.Add(1)) - 1; index < count; index = int(next.Add(1)) - 1 {
				workFunc(worker, index)
			}
		}()
	}
	group.Wait()
}

// NOTE: average is an exponential average of the price held (rate times the rate of the cut
// period), or the line of Brown of two such averages: twice the first less the second.
func (self *stand) average(rate float64, line bool) []float64 {
	share := -math.Expm1(-self.step * rate * 2 * math.Pi / self.options.period)
	result := make([]float64, len(self.values))
	first, second := self.values[0], self.values[0]
	for index, value := range self.values {
		first += share * (value - first)
		second += share * (first - second)
		if result[index] = first; line {
			result[index] = 2*first - second
		}
	}
	return result
}

// NOTE: brownRate is the rate of the averages of the line of Brown that passes 71% of the wave of
// the cut period, in rates of that period.
func brownRate() float64 {
	low, high := 0.01, 100.0
	for range 100 {
		middle := math.Sqrt(low * high)
		gain := 1 / complex(1, 1/middle)
		if cmplx.Abs(2*gain-gain*gain) > math.Sqrt(0.5) {
			high = middle
		} else {
			low = middle
		}
	}
	return low
}

func (self *stand) butterworth() []float64 {
	warp := math.Tan(math.Pi * self.step / self.options.period)
	norm := 1 / (1 + math.Sqrt2*warp + warp*warp)
	gain := warp * warp * norm
	first, second := 2*(warp*warp-1)*norm, (1-math.Sqrt2*warp+warp*warp)*norm
	result := make([]float64, len(self.values))
	before, earlier := self.values[0], self.values[0]
	output, older := self.values[0], self.values[0]
	for index, value := range self.values {
		next := gain*(value+2*before+earlier) - first*output - second*older
		earlier, before, older, output = before, value, output, next
		result[index] = next
	}
	return result
}

func makeTransformer(size int) *transformer {
	result := &transformer{size: size, roots: make([]complex128, size/2),
		buffer: make([]complex128, size), curve: make([]float64, size)}
	for index := range result.roots {
		sin, cos := math.Sincos(-2 * math.Pi * float64(index) / float64(size))
		result.roots[index] = complex(cos, sin)
	}
	return result
}

func (self *transformer) forward() {
	buffer, size := self.buffer, self.size
	for index, target := 1, 0; index < size; index++ {
		bit := size >> 1
		for ; target&bit != 0; bit >>= 1 {
			target ^= bit
		}
		if target ^= bit; index < target {
			buffer[index], buffer[target] = buffer[target], buffer[index]
		}
	}
	for length := 2; length <= size; length <<= 1 {
		half, stride := length>>1, size/length
		for start := 0; start < size; start += length {
			for index := range half {
				even, odd := buffer[start+index], buffer[start+index+half]*self.roots[index*stride]
				buffer[start+index], buffer[start+index+half] = even+odd, even-odd
			}
		}
	}
}

func (self *transformer) inverse() {
	for index, value := range self.buffer {
		self.buffer[index] = cmplx.Conj(value)
	}
	self.forward()
	scale := complex(1/float64(self.size), 0)
	for index, value := range self.buffer {
		self.buffer[index] = cmplx.Conj(value) * scale
	}
}

// NOTE: lowpass takes the waves shorter than the period out of the source: the line through its
// ends is removed (the window has no seam then), the spectrum is multiplied by a gain that shifts
// no phase, the line is added back. The sharp gain drops the harmonics above the cut; the smooth
// one is a Butterworth filter of order 2 run forth and back.
func (self *transformer) lowpass(source, target []float64, step, period float64, sharp bool) {
	size := self.size
	base, slope := source[0], (source[size-1]-source[0])/float64(size-1)
	for index, value := range source {
		self.buffer[index] = complex(value-base-slope*float64(index), 0)
	}
	self.forward()
	for index := range self.buffer {
		ratio := float64(min(index, size-index)) / (float64(size) * step) * period
		gain := 1 / (1 + ratio*ratio*ratio*ratio)
		if sharp && ratio <= 1 {
			gain = 1
		} else if sharp {
			gain = 0
		}
		self.buffer[index] *= complex(gain, 0)
	}
	self.inverse()
	for index := range target {
		target[index] = real(self.buffer[index]) + base + slope*float64(index)
	}
}
