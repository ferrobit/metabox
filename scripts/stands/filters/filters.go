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
	"strings"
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
	cuts    []float64
}

type tick struct {
	microsecond uint64
	bid         float64
}

type follower struct {
	name  string
	note  string
	kind  string
	class string
	brief bool
	curve []float64
	miss  float64
	lag   float64
	left  float64
}

type cut struct {
	period  float64
	smooth  []float64
	noise   float64
	floor   float64
	filters []follower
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
	filters  []follower
	floor    float64
	cuts     []cut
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
	Faint       = 1e-5
	Long        = 4096
	Plain       = "Fourier, smooth cut"
	Held        = "Fourier, last price held"
	Window      = "window drawn anew"
	Past        = "past only"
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
	period, at, cuts := "", "", ""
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
	flag.StringVar(&cuts, "cuts", "", "one or two longer cut periods the last point of the "+
		"window is measured at too, 15m,1h (default: 3 and 12 cut periods)")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "usage: filters [options] [file]\n"+
			"Takes the short waves out of the ticks of a file (any import format, e.g. MetaTrader 5\n"+
			"tkc) by a Fourier transform of a window of 24 hours and by filters of the past only,\n"+
			"measures the error at the right edge and the lag, compares the last points of a\n"+
			"dozen of filters and of longer cut periods, and writes a report with charts.\n")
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
	if result.cuts = []float64{3 * result.period, Reach * result.period}; cuts != "" {
		result.cuts = nil
		for _, text := range strings.Split(cuts, ",") {
			longer, err := parsePeriod(strings.TrimSpace(text))
			if err != nil {
				return options{}, nil, fmt.Errorf("failed to parse cut period '%v': %w", text, err)
			} else if longer <= result.period || longer > Reach*result.period {
				return options{}, nil, fmt.Errorf("invalid cut period '%v', expected above %v s to %v s",
					text, result.period, Reach*result.period)
			}
			result.cuts = append(result.cuts, longer)
		}
		if slices.Sort(result.cuts); len(result.cuts) > 2 {
			return options{}, nil, fmt.Errorf("too many cut periods (%v), expected 1 or 2",
				len(result.cuts))
		}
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
	paths, gaps := [][]float64{self.ends(period, false), self.ends(period, true)}, []float64{0, 0}
	self.misses = make([][]float64, 2)
	self.misses[0], gaps[0] = self.edge(self.smooth, paths[0], false)
	self.misses[1], gaps[1] = self.edge(self.sharp, paths[1], true)
	self.check(max(gaps[0], gaps[1]) < 1e-3*self.noise, "the sliding transform gives the last "+
		"points of the windows: worst difference %.1e of the noise (below 1e-03)",
		max(gaps[0], gaps[1])/self.noise)
	self.check(self.misses[0][0] > 0.5, "the last point knows no future: its error is %.2f of "+
		"the noise taken away (above 0.5)", self.misses[0][0])
	self.check(self.misses[0][3] < 0.05, "a period back from the edge the smooth cut has "+
		"settled: error %.3f of the noise (below 0.05)", self.misses[0][3])
	self.filters = self.build(paths)
	self.floor = self.rate(self.filters, self.smooth, self.noise, period)
	held, late := self.find(Held), self.find("Butterworth 2")
	self.check(held.miss < 0.85, "the last price held past the edge gives the best last point: "+
		"error %.2f of the noise (theory for a random walk 0.71)", held.miss)
	self.check(math.Abs(late.lag-0.225*period) < 0.25*0.225*period, "Butterworth 2 of the past "+
		"only is late by %.0f s (theory %.0f s)", late.lag, 0.225*period)
	self.cuts = []cut{{period: period, smooth: self.smooth, noise: self.noise, floor: self.floor,
		filters: []follower{*self.find(Plain), *held}}}
	for _, longer := range self.options.cuts {
		item := cut{period: longer, smooth: make([]float64, 2*samples)}
		whole.lowpass(self.values, item.smooth, step, longer, false)
		item.noise = self.distance(self.values, item.smooth, 0)
		item.filters = []follower{{name: Plain, curve: self.ends(longer, false)},
			{name: Held, curve: self.weigh(self.edgeTaps(longer, true))}}
		item.floor = self.rate(item.filters, item.smooth, item.noise, longer)
		self.cuts = append(self.cuts, item)
	}
	short, long := self.cuts[0], self.cuts[len(self.cuts)-1]
	self.check(long.filters[1].lag > short.filters[1].lag, "a longer cut period makes the last "+
		"point later: %.0f s at %v, %.0f s at %v", short.filters[1].lag, span(short.period),
		long.filters[1].lag, span(long.period))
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
	fmt.Printf("\n\nthe last point of the filters\n%-26v%-20v%10v%8v%18v\n", "filter", "kind",
		"error now", "lag s", "short waves left")
	fmt.Printf("%-26v%-20v%10.2f%8.0f%18.2f\n", "price itself", "", 1.0, 0.0, 1.0)
	fmt.Printf("%-26v%-20v%10.2f%8.0f%18.2f\n", "line known afterwards", "", 0.0, 0.0, self.floor)
	for _, filter := range self.filters {
		fmt.Printf("%-26v%-20v%10.2f%8.0f%18.2f\n", filter.name, filter.kind, filter.miss,
			filter.lag, filter.left)
	}
	fmt.Printf("\nthe last point of the Fourier window at longer cut periods\n%-8v%-26v%14v"+
		"%10v%8v%8v%8v%18v\n", "cut", "last point of", "noise points", "error now", "points",
		"lag s", "lag %", "short waves left")
	for _, item := range self.cuts {
		for _, filter := range item.filters {
			fmt.Printf("%-8v%-26v%14.2f%10.2f%8.2f%8.0f%8.1f%18.2f\n", span(item.period),
				filter.name, item.noise/point, filter.miss, filter.miss*item.noise/point, filter.lag,
				100*filter.lag/item.period, filter.left)
		}
	}
	fmt.Println()
}

func (self *stand) find(name string) *follower {
	for index := range self.filters {
		if self.filters[index].name == name {
			return &self.filters[index]
		}
	}
	return &follower{name: name}
}

// NOTE: span is a period in words: 90 s, 5 min, 1 h.
func span(seconds float64) string {
	if seconds >= 3600 && math.Mod(seconds, 1800) == 0 {
		return fmt.Sprintf("%g h", seconds/3600)
	} else if seconds >= 120 && math.Mod(seconds, 60) == 0 {
		return fmt.Sprintf("%g min", seconds/60)
	}
	return fmt.Sprintf("%g s", seconds)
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
// It is looked for with a coarse pace first, then point by point around the best.
func (self *stand) shift(left, right []float64, limit int) int {
	result, least, pace := 0, math.Inf(1), max(limit/128, 1)
	for shift := -limit; shift <= limit; shift += pace {
		if distance := self.distance(left, right, shift); distance < least {
			result, least = shift, distance
		}
	}
	for shift, last := max(result-pace, -limit), min(result+pace, limit); shift <= last; shift++ {
		if distance := self.distance(left, right, shift); distance < least {
			result, least = shift, distance
		}
	}
	return result
}

// NOTE: edge is the error of the line of a window that ends at a moment against the line known
// afterwards, at every distance of backs from the moment, in parts of the noise taken away at
// the same moments, and the worst difference of the last points of the windows from the path.
func (self *stand) edge(reference, path []float64, sharp bool) ([]float64, float64) {
	samples, period, moments := self.options.samples, self.options.period, self.options.moments
	squares, gaps := make([]float64, moments*len(self.backs)), make([]float64, moments)
	self.parallel(samples, moments, func(worker *transformer, index int) {
		now := self.moment(index)
		worker.lowpass(self.values[now-samples+1:now+1], worker.curve, self.step, period, sharp)
		gaps[index] = math.Abs(worker.curve[samples-1] - path[now])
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
	return result, slices.Max(gaps)
}

// NOTE: ends is the last point of the window of 24 hours that ends at every grid point of the
// second day, the price itself before it. The spectrum of a window comes from the spectrum of
// the window one point earlier (a sliding transform): the oldest point leaves, the new one
// comes, every harmonic turns by its angle. The line through the ends of the window is taken
// out of the harmonics by its known spectrum. The harmonics with a gain below Faint are left out.
func (self *stand) ends(period float64, sharp bool) []float64 {
	samples, values, step := self.options.samples, self.values, self.step
	result, start := slices.Clone(values), makeTransformer(samples)
	for index := range start.buffer {
		start.buffer[index] = complex(values[index]-values[0], 0)
	}
	start.forward()
	count, total := 0, real(start.buffer[0])
	for count+2 < samples/2 && start.gain(count+1, step, period, sharp) >= Faint {
		count++
	}
	for now := samples; now < 2*samples; now++ {
		total += values[now] - values[now-samples]
		result[now] = values[0] + total/float64(samples) + (values[now]-values[now-samples+1])/2
	}
	var group sync.WaitGroup
	var lock sync.Mutex
	var next atomic.Int64
	for range min(runtime.GOMAXPROCS(0), count) {
		group.Add(1)
		go func() {
			defer group.Done()
			partial := make([]float64, samples)
			for wave := int(next.Add(1)); wave <= count; wave = int(next.Add(1)) {
				sin, cos := math.Sincos(2 * math.Pi * float64(wave) / float64(samples))
				rotor, back := complex(cos, sin), complex(cos, -sin)
				ramp := -complex(float64(samples), 0) / (1 - back)
				weight := back * complex(2*start.gain(wave, step, period, sharp)/float64(samples), 0)
				value := start.buffer[wave]
				for now := samples; now < 2*samples; now++ {
					value = (value + complex(values[now]-values[now-samples], 0)) * rotor
					slope := (values[now] - values[now-samples+1]) / float64(samples-1)
					partial[now-samples] += real((value - complex(slope, 0)*ramp) * weight)
				}
			}
			lock.Lock()
			for index, value := range partial {
				result[samples+index] += value
			}
			lock.Unlock()
		}()
	}
	group.Wait()
	return result
}

// NOTE: build is the filters of the comparison of the last points. Every filter of the past only
// is set to pass 71% of the wave of the cut period.
func (self *stand) build(paths [][]float64) []follower {
	values, step, period := self.values, self.step, self.options.period
	mean, slant, bell := self.tune(meanTaps), self.tune(slantTaps), self.tune(bellTaps)
	hull, fit := self.tune(hullTaps), self.tune(fitTaps)
	length := func(taps []float64) string {
		return fmt.Sprintf("%.0f s", float64(len(taps))*step)
	}
	return []follower{
		{name: Plain, kind: Window, curve: paths[0],
			note: "last point of the window of 24 hours, the gain falls smoothly"},
		{name: "Fourier, sharp cut", kind: Window, curve: paths[1],
			note: "last point of the window of 24 hours, the harmonics above the cut are dropped"},
		{name: Held, kind: Window, curve: self.weigh(self.edgeTaps(period, true)),
			note: "smooth cut of a window continued past its edge by the last price: half the " +
				"price now, half an average of the past; the best guess for a random walk"},
		{name: "Fourier, mirrored window", kind: Window, curve: self.weigh(self.edgeTaps(period, false)),
			note: "smooth cut of a window continued past its edge by its mirror image"},
		{name: "EMA", kind: Past, brief: true, curve: self.average(1, 1),
			note: "exponential average (also the Kalman filter of a level)"},
		{name: "SMA", kind: Past, curve: self.weigh(mean),
			note: "plain average of the last " + length(mean)},
		{name: "WMA", kind: Past, curve: self.weigh(slant),
			note: "average of the last " + length(slant) + ", the weights fall in a line"},
		{name: "Gauss", kind: Past, curve: self.weigh(bell),
			note: "average of the last " + length(bell) + ", the weights are a bell"},
		{name: "Butterworth 2", kind: Past, brief: true, class: "two",
			curve: self.section(values, math.Sqrt2), note: "smooth, late"},
		{name: "Butterworth 4", kind: Past, note: "smoother, later",
			curve: self.section(self.section(values, 0.7653668647), 1.8477590650)},
		{name: "Brown line", kind: Past, brief: true, class: "three",
			curve: self.average(leadRate(2), 2), note: "2 EMA - EMA of EMA: lead, overshoot"},
		{name: "TEMA", kind: Past, curve: self.average(leadRate(3), 3),
			note: "3 EMA - 3 EMA of EMA + EMA of EMA of EMA: more lead, more overshoot"},
		{name: "Hull", kind: Past, curve: self.weigh(hull),
			note: "2 WMA of a half - WMA of the whole, averaged again; " + length(hull)},
		{name: "Line fit", kind: Past, curve: self.weigh(fit),
			note: "end of a straight line fitted to the last " + length(fit)}}
}

// NOTE: rate measures every filter against the line known afterwards of the cut period: the
// error now and the lag, and the short waves left: the distance of the line from its own smooth
// cut, in parts of the noise taken away from the price. The result is the floor: the short waves
// left in the line known afterwards.
func (self *stand) rate(filters []follower, reference []float64, noise, period float64) float64 {
	count, step, floor := len(filters), self.step, 0.0
	self.parallel(2*self.options.samples, count+1, func(worker *transformer, index int) {
		if index == count {
			worker.lowpass(reference, worker.curve, step, period, false)
			floor = self.distance(reference, worker.curve, 0) / noise
			return
		}
		filter := &filters[index]
		worker.lowpass(filter.curve, worker.curve, step, period, false)
		filter.left = self.distance(filter.curve, worker.curve, 0) / noise
		filter.miss = self.distance(filter.curve, reference, 0) / noise
		filter.lag = float64(self.shift(filter.curve, reference, int(period/step))) * step
	})
	return floor
}

// NOTE: tune is the weights of the length that passes 71% of the wave of the cut period.
func (self *stand) tune(tapsFunc func(length int) []float64) []float64 {
	turn := 2 * math.Pi * self.step / self.options.period
	low, high := 2, int(16*self.options.period/self.step)
	for high-low > 1 {
		middle, sum := (low+high)/2, complex(0, 0)
		for index, tap := range tapsFunc(middle) {
			sum += complex(tap, 0) * cmplx.Rect(1, -turn*float64(index))
		}
		if cmplx.Abs(sum) > math.Sqrt(0.5) {
			low = middle
		} else {
			high = middle
		}
	}
	return tapsFunc(low)
}

// NOTE: weigh is the sum of the newest prices with the weights, the newest price first. Many
// weights go through a transform of the whole grid; the head of the result, where they would
// reach before the grid, is the price itself then.
func (self *stand) weigh(taps []float64) []float64 {
	values := self.values
	if len(taps) > Long {
		kernel, whole := makeTransformer(len(values)), makeTransformer(len(values))
		for index, tap := range taps {
			kernel.buffer[index] = complex(tap, 0)
		}
		for index, value := range values {
			whole.buffer[index] = complex(value, 0)
		}
		kernel.forward()
		whole.forward()
		for index, gain := range kernel.buffer {
			whole.buffer[index] *= gain
		}
		whole.inverse()
		result := slices.Clone(values)
		for index := len(taps); index < len(values); index++ {
			result[index] = real(whole.buffer[index])
		}
		return result
	}
	result := make([]float64, len(values))
	split(len(values), func(from, to int) {
		for index := from; index < to; index++ {
			sum := 0.0
			if index >= len(taps) {
				for offset, tap := range taps {
					sum += tap * values[index-offset]
				}
			} else {
				for offset, tap := range taps {
					sum += tap * values[max(index-offset, 0)]
				}
			}
			result[index] = sum
		}
	})
	return result
}

// NOTE: edgeTaps is the weights of the last point of the smooth cut of a window that goes on
// past its edge: as its mirror image (the future half of the weights folds onto the past half),
// or as the last price held (the future half of the weights goes to the last price).
func (self *stand) edgeTaps(period float64, hold bool) []float64 {
	samples, step := self.options.samples, self.step
	kernel := makeTransformer(samples)
	for index := range kernel.buffer {
		kernel.buffer[index] = complex(kernel.gain(index, step, period, false), 0)
	}
	kernel.inverse()
	result := make([]float64, min(int(6*period/step), samples/2))
	for index := range result {
		result[index] = 2 * real(kernel.buffer[index])
	}
	result[0] /= 2
	if normal(result); hold {
		for index := range result {
			result[index] /= 2
		}
		result[0] += 0.5
	}
	return result
}

func split(count int, workFunc func(from, to int)) {
	var group sync.WaitGroup
	parts := runtime.GOMAXPROCS(0)
	for part := range parts {
		group.Add(1)
		go func() {
			defer group.Done()
			workFunc(count*part/parts, count*(part+1)/parts)
		}()
	}
	group.Wait()
}

func normal(taps []float64) []float64 {
	sum := 0.0
	for _, tap := range taps {
		sum += tap
	}
	for index := range taps {
		taps[index] /= sum
	}
	return taps
}

func meanTaps(length int) []float64 {
	result := make([]float64, length)
	for index := range result {
		result[index] = 1
	}
	return normal(result)
}

func slantTaps(length int) []float64 {
	result := make([]float64, length)
	for index := range result {
		result[index] = float64(length - index)
	}
	return normal(result)
}

func bellTaps(length int) []float64 {
	result := make([]float64, length)
	for index := range result {
		place := (float64(index) - float64(length-1)/2) / (float64(length) / 6)
		result[index] = math.Exp(-place * place / 2)
	}
	return normal(result)
}

// NOTE: hullTaps is the average of Hull: twice the slanted average of a half of the length less
// the slanted average of the whole, averaged again over the square root of the length.
func hullTaps(length int) []float64 {
	half, whole := slantTaps(max(length/2, 1)), slantTaps(length)
	last := slantTaps(max(int(math.Round(math.Sqrt(float64(length)))), 1))
	result := make([]float64, length+len(last)-1)
	for index, tap := range whole {
		lead := -tap
		if index < len(half) {
			lead += 2 * half[index]
		}
		for offset, weight := range last {
			result[index+offset] += lead * weight
		}
	}
	return result
}

// NOTE: fitTaps is the end of the straight line of least squares through the last points.
func fitTaps(length int) []float64 {
	result := make([]float64, length)
	for index := range result {
		result[index] = 2 * float64(2*length-1-3*index) / float64(length*(length+1))
	}
	return result
}

func (self *stand) parallel(size, count int, workFunc func(worker *transformer, index int)) {
	var group sync.WaitGroup
	var next atomic.Int64
	for range min(runtime.GOMAXPROCS(0), count) {
		group.Add(1)
		go func() {
			defer group.Done()
			worker := makeTransformer(size)
			for index := int(next.Add(1)) - 1; index < count; index = int(next.Add(1)) - 1 {
				workFunc(worker, index)
			}
		}()
	}
	group.Wait()
}

// NOTE: average is an exponential average of the price held (rate times the rate of the cut
// period) of order 1, or the line of two or three such averages one of another that leads: twice
// the first less the second (Brown), or three times the first less three times the second plus
// the third.
func (self *stand) average(rate float64, order int) []float64 {
	share := -math.Expm1(-self.step * rate * 2 * math.Pi / self.options.period)
	result := make([]float64, len(self.values))
	first, second, third := self.values[0], self.values[0], self.values[0]
	for index, value := range self.values {
		first += share * (value - first)
		second += share * (first - second)
		third += share * (second - third)
		if result[index] = first; order == 2 {
			result[index] = 2*first - second
		} else if order == 3 {
			result[index] = 3*first - 3*second + third
		}
	}
	return result
}

// NOTE: leadRate is the rate of the averages of the leading line of the order that passes 71% of
// the wave of the cut period, in rates of that period.
func leadRate(order int) float64 {
	low, high := 0.01, 100.0
	for range 100 {
		middle := math.Sqrt(low * high)
		gain := 1 / complex(1, 1/middle)
		line := 2*gain - gain*gain
		if order == 3 {
			line = 3*gain - 3*gain*gain + gain*gain*gain
		}
		if cmplx.Abs(line) > math.Sqrt(0.5) {
			high = middle
		} else {
			low = middle
		}
	}
	return low
}

// NOTE: section is a low pass filter of the past only of order 2 with the damping: the square
// root of 2 gives the filter of Butterworth, two sections one after another its order 4.
func (self *stand) section(source []float64, damping float64) []float64 {
	warp := math.Tan(math.Pi * self.step / self.options.period)
	norm := 1 / (1 + damping*warp + warp*warp)
	gain := warp * warp * norm
	first, second := 2*(warp*warp-1)*norm, (1-damping*warp+warp*warp)*norm
	result := make([]float64, len(source))
	before, earlier := source[0], source[0]
	output, older := source[0], source[0]
	for index, value := range source {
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

// NOTE: gain is the gain of a harmonic that shifts no phase. The sharp gain drops the harmonics
// above the cut; the smooth one is a Butterworth filter of order 2 run forth and back.
func (self *transformer) gain(index int, step, period float64, sharp bool) float64 {
	ratio := float64(min(index, self.size-index)) / (float64(self.size) * step) * period
	if sharp && ratio <= 1 {
		return 1
	} else if sharp {
		return 0
	}
	return 1 / (1 + ratio*ratio*ratio*ratio)
}

// NOTE: lowpass takes the waves shorter than the period out of the source: the line through its
// ends is removed (the window has no seam then), the spectrum is multiplied by the gain, the line
// is added back.
func (self *transformer) lowpass(source, target []float64, step, period float64, sharp bool) {
	size := self.size
	base, slope := source[0], (source[size-1]-source[0])/float64(size-1)
	for index, value := range source {
		self.buffer[index] = complex(value-base-slope*float64(index), 0)
	}
	self.forward()
	for index := range self.buffer {
		self.buffer[index] *= complex(self.gain(index, step, period, sharp), 0)
	}
	self.inverse()
	for index := range target {
		target[index] = real(self.buffer[index]) + base + slope*float64(index)
	}
}
