package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"math"
	"strings"
	"time"
)

type chartLine struct {
	Name   string    `json:"name"`
	Class  string    `json:"class"`
	Xs     []float64 `json:"xs"`
	Ys     []float64 `json:"ys"`
	Quiet  bool      `json:"quiet"`
	dots   bool
	labels []string
}

type chart struct {
	Title  string      `json:"-"`
	Note   string      `json:"-"`
	Lines  []chartLine `json:"lines"`
	Clock  bool        `json:"clock"`
	Digits int         `json:"digits"`
	Left   float64     `json:"left"`
	Plot   float64     `json:"plot"`
	Width  float64     `json:"width"`
	From   float64     `json:"from"`
	To     float64     `json:"to"`
	axis   string
	level  float64
	remark string
}

type figure struct {
	Title  string
	Note   string
	Keys   []chartLine
	Image  template.HTML
	Source template.JS
}

type row struct {
	Name  string
	Cells []string
}

type report struct {
	Name    string
	Summary string
	Checks  []reportCheck
	Backs   []string
	Edges   []row
	Filters []row
	Figures []figure
	Lasts   []row
	Compare []figure
	Cuts    []row
	Longer  []figure
}

type reportCheck struct {
	Mark string
	Text string
}

const (
	ChartWidth  = 1100.0
	ChartHeight = 400.0
	ChartLeft   = 72.0
	ChartRight  = 16.0
	ChartTop    = 12.0
	ChartBottom = 44.0
	ChartPoints = 2400
	ChartBrief  = 1200
)

var pageTemplate = template.Must(template.New("page").Parse(pageText))

func (self *stand) page() []byte {
	period := self.options.period
	result := report{Name: self.name, Summary: fmt.Sprintf("%v ticks in two days, grid of %.3f s, "+
		"window of 24 hours, cut period %.0f s, %v moments of \"now\" on %v. Noise taken away: "+
		"%.2f points. Errors are parts of that noise: 1.00 means the filter gave nothing there.",
		self.count, self.step, period, self.options.moments,
		time.UnixMicro(int64(self.day)).UTC().Format(time.DateOnly),
		self.noise/math.Pow(10, -float64(self.digits())))}
	for _, item := range self.checks {
		mark := "ok"
		if !item.passed {
			mark = "FAIL"
		}
		result.Checks = append(result.Checks, reportCheck{Mark: mark, Text: item.text})
	}
	for _, back := range self.backs {
		result.Backs = append(result.Backs, fmt.Sprintf("%.0f s", back*period))
	}
	for index, name := range []string{"Smooth cut (Butterworth 2 forth and back)",
		"Sharp cut (harmonics dropped)"} {
		cells := []string{}
		for _, miss := range self.misses[index] {
			cells = append(cells, fmt.Sprintf("%.2f", miss))
		}
		result.Edges = append(result.Edges, row{Name: name, Cells: cells})
	}
	result.Lasts = []row{{Name: "Price itself", Cells: []string{"", "1.00", "0 s", "1.00"}},
		{Name: "Line known afterwards (not there in real time)",
			Cells: []string{"", "0.00", "0 s", fmt.Sprintf("%.2f", self.floor)}}}
	for _, filter := range self.filters {
		cells := []string{fmt.Sprintf("%.2f", filter.miss), fmt.Sprintf("%.0f s", filter.lag+0)}
		if filter.brief {
			result.Filters = append(result.Filters, row{Name: filter.name + " (" + filter.note + ")",
				Cells: cells})
		}
		result.Lasts = append(result.Lasts, row{Name: filter.name + ": " + filter.note,
			Cells: append([]string{filter.kind}, append(cells, fmt.Sprintf("%.2f", filter.left))...)})
	}
	point := math.Pow(10, -float64(self.digits()))
	for _, item := range self.cuts {
		for _, filter := range item.filters {
			result.Cuts = append(result.Cuts, row{Name: span(item.period), Cells: []string{
				filter.name, fmt.Sprintf("%.2f", item.noise/point), fmt.Sprintf("%.2f", filter.miss),
				fmt.Sprintf("%.2f", filter.miss*item.noise/point), fmt.Sprintf("%.0f s", filter.lag+0),
				fmt.Sprintf("%.1f%%", 100*filter.lag/item.period+0), fmt.Sprintf("%.2f", filter.left)}})
		}
	}
	from, to := self.stretch()
	result.Figures, result.Compare = figures(self.charts(from, to)), figures(self.compare(from, to))
	result.Longer = figures(self.longer((from + to) / 2))
	var buffer bytes.Buffer
	if err := pageTemplate.Execute(&buffer, result); err != nil {
		return []byte(err.Error())
	}
	return buffer.Bytes()
}

func figures(charts []chart) []figure {
	result := []figure{}
	for _, item := range charts {
		source, _ := json.Marshal(item)
		keys := []chartLine{}
		for _, line := range item.Lines {
			if !line.Quiet {
				keys = append(keys, line)
			}
		}
		result = append(result, figure{Title: item.Title, Note: item.Note, Keys: keys,
			Image: template.HTML(item.image()), Source: template.JS(source)})
	}
	return result
}

// NOTE: stretch is the 40 minutes of the charts around the strongest move of the line within the
// moments, or around the time of the option at.
func (self *stand) stretch() (int, int) {
	samples, step := self.options.samples, self.step
	half, around := int(self.options.period/2/step), int(20*60/step)
	center, strongest := self.first+around, 0.0
	for index := self.first + around; index <= self.last-around; index++ {
		if move := math.Abs(self.smooth[index+half] - self.smooth[index-half]); move > strongest {
			center, strongest = index, move
		}
	}
	if self.options.at >= 0 {
		center = samples + int(self.options.at/step)
		center = min(max(center, self.first+around), self.last-around)
	}
	return center - around, center + around
}

// NOTE: charts are the pictures of the report: the line inside the window, the tails of windows
// that end at five moments with the path of their last points, the filters of the past only, the
// error against the distance.
func (self *stand) charts(from, to int) []chart {
	samples, period, step, center := self.options.samples, self.options.period, self.step, (from+to)/2
	points := ChartPoints
	price := self.line("Price (bid)", "price", self.values, from, to, points)
	known := self.line("Line known afterwards (the future is there)", "one", self.smooth, from, to,
		points)
	inside := chart{Title: "Inside the window the Fourier line runs with the price, no lag",
		Note: "Every point has prices on both sides of it.", Lines: []chartLine{price, known}}
	tails := chart{Title: "At the right edge the line is drawn anew: the future is not there yet",
		Note: "Five windows that end 2 minutes apart: each tail clings to the last price and " +
			"moves to the blue line a period later.", Lines: []chartLine{price, known}}
	stride, tail := int(2*60/step), int(7*60/step)
	curves := make([][]float64, 5)
	self.parallel(samples, len(curves), func(worker *transformer, index int) {
		now := center + (index-2)*stride
		worker.lowpass(self.values[now-samples+1:now+1], worker.curve, step, period, false)
		curves[index] = append([]float64{}, worker.curve[samples-1-tail:]...)
	})
	ends := chartLine{Name: "Last points of the windows", Class: "two", Quiet: true, dots: true}
	for index, curve := range curves {
		now := center + (index-2)*stride
		line := chartLine{Name: "Line as seen at the moment (5 moments)", Class: "two",
			Quiet: index != 0}
		for offset, value := range curve {
			line.Xs = append(line.Xs, self.clock(now-tail+offset))
			line.Ys = append(line.Ys, value)
		}
		tails.Lines = append(tails.Lines, line)
		ends.Xs, ends.Ys = append(ends.Xs, self.clock(now)), append(ends.Ys, curve[tail])
		ends.labels = append(ends.labels, clockText(self.clock(now)))
	}
	tails.Lines = append(tails.Lines, ends)
	live := self.line("What a robot gets: the last point of every window", "two",
		self.filters[0].curve, from, to, points)
	path := chart{Title: "The last point alone is half the price with its noise, half a late average",
		Note: "A robot in real time has only the last point of each window. The other end of the " +
			"window adds a trace of its own to it.",
		Lines: []chartLine{price, known, live}}
	past := chart{Title: "Filters of the past only are not drawn anew, they pay otherwise",
		Note: "Butterworth is smooth and late; the line of Brown is less late and overshoots " +
			"at the turns.", Lines: []chartLine{price, known}}
	for _, filter := range self.filters {
		if filter.class != "" {
			past.Lines = append(past.Lines, self.line(filter.name+": "+filter.note, filter.class,
				filter.curve, from, to, points))
		}
	}
	result := []chart{inside, tails, path, past}
	for index := range result {
		result[index].Clock, result[index].Digits = true, self.digits()-1
	}
	edge := chart{Title: "The error lives only in a tail one cut period long",
		Note: "Error of the line of a window against the line known afterwards, in parts of the " +
			"noise taken away, by the distance from the moment.", Digits: 2,
		axis: "minutes back from the moment", level: 1,
		remark: "error = all the noise taken away: the filter gave nothing"}
	for index, name := range []string{"Smooth cut", "Sharp cut"} {
		line := chartLine{Name: name, Class: []string{"one", "two"}[index], dots: true}
		for offset, back := range self.backs {
			line.Xs = append(line.Xs, back*period/60)
			line.Ys = append(line.Ys, self.misses[index][offset])
			line.labels = append(line.labels, fmt.Sprintf("%.2f", self.misses[index][offset]))
		}
		edge.Lines = append(edge.Lines, line)
	}
	return append(result, edge)
}

// NOTE: compare are the pictures of the last points: one chart of the same kind for every filter.
func (self *stand) compare(from, to int) []chart {
	result := []chart{}
	price := self.line("Price (bid)", "price", self.values, from, to, ChartBrief)
	known := self.line("Line known afterwards (not there in real time)", "one", self.smooth, from,
		to, ChartBrief)
	for _, filter := range self.filters {
		result = append(result, chart{Title: filter.name + " (" + filter.kind + ")",
			Note: fmt.Sprintf("%v. Error now %.2f, lag %.0f s, short waves left %.2f.",
				strings.ToUpper(filter.note[:1])+filter.note[1:], filter.miss, filter.lag+0, filter.left),
			Lines: []chartLine{price, known, self.line(filter.name+": what a robot gets", "two",
				filter.curve, from, to, ChartBrief)}, Clock: true, Digits: self.digits() - 1})
	}
	return result
}

// NOTE: longer are the pictures of the longer cut periods: the last points of the window at
// every cut period on one chart, then a chart for every cut period, 8 cut periods wide.
func (self *stand) longer(center int) []chart {
	around := func(period float64) (int, int) {
		half := min(int(4*period/self.step), (self.last-self.first)/2)
		from := min(max(center-half, self.first), self.last-2*half)
		return from, from + 2*half
	}
	from, to := around(self.cuts[min(1, len(self.cuts)-1)].period)
	all := chart{Title: "The longer the cut period, the later and the smoother the last point",
		Note:  "Last point of the window of 24 hours (smooth cut) at every cut period.",
		Lines: []chartLine{self.line("Price (bid)", "price", self.values, from, to, ChartBrief)}}
	result := []chart{all}
	for index, item := range self.cuts {
		class := []string{"one", "two", "three"}[index%3]
		result[0].Lines = append(result[0].Lines, self.line("Last point, cut "+span(item.period),
			class, item.filters[0].curve, from, to, ChartBrief))
		from, to := around(item.period)
		plain, held := item.filters[0], item.filters[1]
		point := math.Pow(10, -float64(self.digits()))
		result = append(result, chart{Title: "Cut period " + span(item.period),
			Note: fmt.Sprintf("Noise taken away %.2f points. Window: error now %.2f (%.2f points), "+
				"lag %.0f s, short waves left %.2f. Last price held: error now %.2f (%.2f points), "+
				"lag %.0f s, short waves left %.2f.", item.noise/point, plain.miss,
				plain.miss*item.noise/point, plain.lag+0, plain.left, held.miss,
				held.miss*item.noise/point, held.lag+0, held.left),
			Lines: []chartLine{self.line("Price (bid)", "price", self.values, from, to, ChartBrief),
				self.line("Line known afterwards (not there in real time)", "one", item.smooth, from,
					to, ChartBrief),
				self.line("Last point of the window", "two", plain.curve, from, to, ChartBrief),
				self.line("Last point, the last price held", "three", held.curve, from, to,
					ChartBrief)}})
	}
	for index := range result {
		result[index].Clock, result[index].Digits = true, self.digits()-1
	}
	return result
}

func (self *stand) line(name, class string, values []float64, from, to, points int) chartLine {
	result := chartLine{Name: name, Class: class}
	for index := from; index <= to; index += max((to-from)/points, 1) {
		result.Xs = append(result.Xs, self.clock(index))
		result.Ys = append(result.Ys, values[index])
	}
	return result
}

func clockText(seconds float64) string {
	whole := int(math.Round(seconds))
	return fmt.Sprintf("%02d:%02d", whole/3600%24, whole/60%60)
}

// NOTE: niceStep is the step of an axis that gives about count marks: 1, 2 or 5 times a power of
// ten, or of minutes and hours for an axis of the clock.
func niceStep(span float64, count int, clock bool) float64 {
	rough := span / float64(count)
	if clock {
		for _, step := range []float64{60, 120, 300, 600, 900, 1800, 3600, 7200, 14400} {
			if step >= rough {
				return step
			}
		}
		return 21600
	}
	power := math.Pow(10, math.Floor(math.Log10(rough)))
	for _, factor := range []float64{1, 2, 5} {
		if factor*power >= rough {
			return factor * power
		}
	}
	return 10 * power
}

func (self *chart) image() string {
	low, high := math.Inf(1), math.Inf(-1)
	self.From, self.To = math.Inf(1), math.Inf(-1)
	for _, line := range self.Lines {
		for index := range line.Xs {
			self.From, self.To = min(self.From, line.Xs[index]), max(self.To, line.Xs[index])
			low, high = min(low, line.Ys[index]), max(high, line.Ys[index])
		}
	}
	if self.level != 0 {
		low, high = min(low, 0), max(high, 1.25*self.level)
	}
	margin := (high - low) * 0.06
	low, high = low-margin, high+margin
	if margin = (self.To - self.From) * 0.02; !self.Clock {
		self.From, self.To = self.From-margin, self.To+margin
	}
	self.Left, self.Width, self.Plot = ChartLeft, ChartWidth, ChartWidth-ChartLeft-ChartRight
	height := ChartHeight - ChartTop - ChartBottom
	across := func(value float64) float64 {
		return ChartLeft + (value-self.From)/(self.To-self.From)*self.Plot
	}
	down := func(value float64) float64 {
		return ChartTop + (high-value)/(high-low)*height
	}
	var text strings.Builder
	fmt.Fprintf(&text, `<svg viewBox="0 0 %.0f %.0f" role="img">`, ChartWidth, ChartHeight)
	step := niceStep(high-low, 6, false)
	for mark := math.Ceil(low/step) * step; mark <= high; mark += step {
		fmt.Fprintf(&text, `<line class="grid" x1="%.1f" x2="%.1f" y1="%.1f" y2="%.1f"/>`+
			`<text x="%.1f" y="%.1f" text-anchor="end">%.*f</text>`, ChartLeft, ChartWidth-ChartRight,
			down(mark), down(mark), ChartLeft-8, down(mark)+4, self.Digits,
			math.Round(mark/step)*step+0)
	}
	step = niceStep(self.To-self.From, 9, self.Clock)
	for mark := math.Ceil(self.From/step) * step; mark <= self.To; mark += step {
		label := fmt.Sprintf("%g", math.Round(mark*100)/100+0)
		if self.Clock {
			label = clockText(mark)
		}
		fmt.Fprintf(&text, `<line class="grid" x1="%.1f" x2="%.1f" y1="%.1f" y2="%.1f"/>`+
			`<text x="%.1f" y="%.1f" text-anchor="middle">%v</text>`, across(mark), across(mark),
			ChartTop, ChartTop+height, across(mark), ChartTop+height+18, label)
	}
	if self.axis != "" {
		fmt.Fprintf(&text, `<text x="%.1f" y="%.1f" text-anchor="middle">%v</text>`,
			ChartLeft+self.Plot/2, ChartHeight-6, self.axis)
	}
	if self.level != 0 {
		fmt.Fprintf(&text, `<line class="level" x1="%.1f" x2="%.1f" y1="%.1f" y2="%.1f"/>`+
			`<text x="%.1f" y="%.1f" text-anchor="end">%v</text>`, ChartLeft, ChartWidth-ChartRight,
			down(self.level), down(self.level), ChartWidth-ChartRight-8, down(self.level)-8,
			self.remark)
	}
	for _, line := range self.Lines {
		if len(line.Xs) > 1 && !(line.dots && line.Quiet) {
			fmt.Fprintf(&text, `<polyline class="%v" points="`, line.Class)
			for index := range line.Xs {
				fmt.Fprintf(&text, "%.1f,%.1f ", across(line.Xs[index]), down(line.Ys[index]))
			}
			text.WriteString(`"/>`)
		}
		for index := 0; line.dots && index < len(line.Xs); index++ {
			fmt.Fprintf(&text, `<circle class="%v" cx="%.1f" cy="%.1f" r="5"/>`, line.Class,
				across(line.Xs[index]), down(line.Ys[index]))
			if index < len(line.labels) {
				aside, rise := 0.0, -12.0
				if line.Class == "one" || line.Quiet {
					rise = 22
				}
				if index == 0 && !line.Quiet {
					aside, rise = 26, -8
					for _, other := range self.Lines {
						if len(other.labels) != 0 && other.Ys[0] > line.Ys[0] {
							rise = 16
						}
					}
				}
				fmt.Fprintf(&text, `<text class="value" x="%.1f" y="%.1f" text-anchor="middle">`+
					`%v</text>`, across(line.Xs[index])+aside, down(line.Ys[index])+rise,
					line.labels[index])
			}
		}
	}
	fmt.Fprintf(&text, `<line class="rule" y1="%.1f" y2="%.1f" x1="0" x2="0"/></svg>`, ChartTop,
		ChartTop+height)
	return text.String()
}

const pageText = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>Filters: {{.Name}}</title><style>
:root { color-scheme: light dark; --surface: #ffffff; --ink: #191919; --ink2: #666666;
  --grid: #e6e6e6; --price: #9c9c9c; --one: #257de0; --two: #f47230; --three: #00b894; }
@media (prefers-color-scheme: dark) { :root { --surface: #191919; --ink: #efefef;
  --ink2: #9c9c9c; --grid: #333333; --price: #777777; --one: #338ced; --two: #e76624;
  --three: #00a888; } }
body { background: var(--surface); color: var(--ink); font: 15px/1.45 system-ui, sans-serif;
  max-width: 1140px; margin: 24px auto; padding: 0 20px; }
h1 { font-size: 22px; } h1.part { margin-top: 56px; } h2 { font-size: 18px; margin: 36px 0 2px; }
p, figcaption, .keys { color: var(--ink2); margin: 2px 0 8px; }
table { border-collapse: collapse; margin: 8px 0 20px; }
th, td { padding: 4px 14px 4px 0; text-align: right; border-bottom: 1px solid var(--grid); }
th:first-child, td:first-child { text-align: left; white-space: normal; }
th, td { white-space: nowrap; } th { color: var(--ink2); font-weight: 500; }
.ok { color: var(--ink2); } .FAIL { font-weight: 700; } .checks td { text-align: left; }
figure { margin: 0; position: relative; } svg { width: 100%; height: auto; display: block; }
svg text { fill: var(--ink2); font-size: 12px; } svg text.value { fill: var(--ink); }
polyline { fill: none; stroke-linejoin: round; stroke-linecap: round; stroke-width: 2; }
.grid { stroke: var(--grid); stroke-width: 1; } .level { stroke: var(--price); stroke-width: 1.2; }
.rule { stroke: var(--ink2); stroke-width: 1; visibility: hidden; }
polyline.price { stroke: var(--price); stroke-width: 1; } polyline.one { stroke: var(--one); }
polyline.two { stroke: var(--two); } polyline.three { stroke: var(--three); }
circle { stroke: var(--surface); stroke-width: 2; } circle.one { fill: var(--one); }
circle.two { fill: var(--two); }
.keys span { margin-right: 18px; white-space: nowrap; }
.keys i { display: inline-block; width: 18px; height: 0; vertical-align: middle;
  margin-right: 6px; border-top: 2px solid; }
i.price { border-color: var(--price); border-top-width: 1px; } i.one { border-color: var(--one); }
i.two { border-color: var(--two); } i.three { border-color: var(--three); }
.tip { position: absolute; pointer-events: none; background: var(--surface); color: var(--ink);
  border: 1px solid var(--grid); border-radius: 6px; padding: 6px 10px; font-size: 13px;
  visibility: hidden; white-space: nowrap; }
</style></head><body>
<h1>Short waves taken out of the price: {{.Name}}</h1>
<p>{{.Summary}}</p>
<table class="checks">{{range .Checks}}<tr><td class="{{.Mark}}">{{.Mark}}</td>
<td>{{.Text}}</td></tr>{{end}}</table>
<h2>Error of the Fourier line by the distance from "now"</h2>
<table><tr><th>Back from the moment</th>{{range .Backs}}<th>{{.}}</th>{{end}}</tr>
{{range .Edges}}<tr><td>{{.Name}}</td>{{range .Cells}}<td>{{.}}</td>{{end}}</tr>{{end}}</table>
<h2>Filters of the past only</h2>
<table><tr><th>Filter</th><th>Error now</th><th>Lag</th></tr>
{{range .Filters}}<tr><td>{{.Name}}</td>{{range .Cells}}<td>{{.}}</td>{{end}}</tr>{{end}}</table>
{{range .Figures}}{{template "figure" .}}{{end}}
<h1 class="part">The last point of different filters</h1>
<p>A robot in real time has one point of a filter: the newest. Every chart below is the chart
of the last point above drawn for one filter: the price, the line known afterwards and the
points the filter gave at their moments. The filters of the past only are set to one cut: they
pass 71% of a wave of the cut period.</p>
<p>Error now: the distance to the line known afterwards, in parts of the noise taken away (1.00
is no better than the price). Lag: the shift back in time at which the line fits best. Short
waves left: the part of the waves the cut takes away that is still in the line (1.00 is all of
them, as in the price). No filter is good in all three. The numbers are taken at every point
of the grid of the day, the table of the distances above at its moments only, so they differ a
little.</p>
<table><tr><th>Filter</th><th>Kind</th><th>Error now</th><th>Lag</th><th>Short waves left</th>
</tr>{{range .Lasts}}<tr><td>{{.Name}}</td>{{range .Cells}}<td>{{.}}</td>{{end}}</tr>{{end}}
</table>
{{range .Compare}}{{template "figure" .}}{{end}}
<h1 class="part">The Fourier window when more is cut</h1>
<p>The same last point at longer cut periods: more waves are taken away. Every cut period has
its own line known afterwards and its own noise taken away. Error now is in parts of that noise
and in points of the price; the lag is in seconds and in percent of the cut period. A random
walk looks the same at every scale, so the picture only stretches: the error stays the same
part of the noise, the noise grows as the square root of the cut period, the lag grows in step
with it.</p>
<table><tr><th>Cut period</th><th>Last point of</th><th>Noise taken away, points</th>
<th>Error now</th><th>Error now, points</th><th>Lag</th><th>Lag, % of the period</th>
<th>Short waves left</th></tr>{{range .Cuts}}<tr><td>{{.Name}}</td>{{range .Cells}}
<td>{{.}}</td>{{end}}</tr>{{end}}</table>
{{range .Longer}}{{template "figure" .}}{{end}}<script>
for (const figure of document.querySelectorAll("figure")) {
  const data = JSON.parse(figure.querySelector("script").textContent);
  const image = figure.querySelector("svg"), tip = figure.querySelector(".tip");
  const rule = image.querySelector(".rule");
  const hide = () => { tip.style.visibility = rule.style.visibility = "hidden"; };
  const clock = (value) => new Date(value * 1000).toISOString().slice(11, 19);
  image.addEventListener("mouseleave", hide);
  image.addEventListener("mousemove", (event) => {
    const box = image.getBoundingClientRect(), scale = data.width / box.width;
    const place = (event.clientX - box.left) * scale;
    const value = data.from + (place - data.left) / data.plot * (data.to - data.from);
    if (value < data.from || value > data.to) { hide(); return; }
    const rows = [data.clock ? clock(value) : value.toFixed(2)];
    for (const line of data.lines) {
      let low = 0, high = line.xs.length - 1;
      while (high - low > 1) {
        const middle = (low + high) >> 1;
        if (line.xs[middle] <= value) { low = middle; } else { high = middle; }
      }
      const index = value - line.xs[low] <= line.xs[high] - value ? low : high;
      if (Math.abs(line.xs[index] - value) <= (data.to - data.from) / 40) {
        rows.push(line.name + ": " + line.ys[index].toFixed(data.digits + 1));
      }
    }
    tip.textContent = "";
    for (const text of rows) { tip.appendChild(document.createElement("div")).textContent = text; }
    rule.setAttribute("x1", place); rule.setAttribute("x2", place);
    const left = (event.clientX - box.left) + 16;
    tip.style.left = Math.min(left, box.width - tip.offsetWidth - 4) + "px";
    tip.style.top = (image.offsetTop + 8) + "px";
    tip.style.visibility = rule.style.visibility = "visible";
  });
}
</script></body></html>
{{define "figure"}}<h2>{{.Title}}</h2><figure><figcaption>{{.Note}}</figcaption>
<div class="keys">{{range .Keys}}<span><i class="{{.Class}}"></i>{{.Name}}</span>{{end}}</div>
{{.Image}}<div class="tip"></div><script type="application/json">{{.Source}}</script></figure>
{{end}}`
