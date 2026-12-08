# Synapse: function block engine (`pkg/synapse`)

Synapse runs trading logic as a function block diagram (FBD, IEC 61131-3): small blocks
connected by pointers into chains. Blocks are written in Go; a scheme decides which blocks
exist and how they are wired.

## Block

Every block is a struct with three groups of fields:

- `Conf` - configuration set by the user (sizes, periods, thresholds).
- `In` - inputs. An input is a pointer to an output of another block (`In *T`), unless
  stated otherwise. Inputs own no memory. An input may be optional (tag `optional:"true"`):
  it is `nil` when it is not linked, and a field of `Conf` named like it (`B` of the math
  blocks, `Period` of `Filter`) stands in for it, or the block works without it (`Pane`).
- `Out` - outputs. Outputs are static: the value lives inside the block (`Out T`), so other
  blocks can point at it. Memory an output needs (for example a ring buffer) is made in
  `Init`.

Fields of a group are named after the port: `Bid.Out.Bid`, `Tick.Out.Tick`, `History.In.In`,
`History.Out.Out`.

```go
type Block interface {
	Init(init *Init) error
	Run() error
}
```

- `Init(init *Init)` makes the output memory and checks only what the tags cannot tell
  (a capacity over the limit, periods in the wrong order, a missing terminal). Everything
  `Init` needs is a field of `synapse.Init`: `API` (the terminal of the robot, `mt5.API`),
  `Settings` (symbol, timeframe, magic, journal, chart of the robot), `Tick` (the tick of the
  current run, written by the engine), `Replay` and `Name` (the id of the block on the
  scheme). `init.Journal()`, `Chart()` and `Status()` give the ones of the robot or quiet
  ones when it has none. A block alone, in a test, gets only what it needs.
- `Run()` reads inputs through their pointers and writes outputs. It must not allocate.
- `Free()` drops the memory of the outputs.
- `Description()` (optional interface `synapse.Describer`) tells in one sentence what the
  block does. Every block of `pkg/synapse/blocks` has one: the catalog gives it to the editor,
  which shows it in the palette and in Configure Block. A generic block has one text for all
  its types.

## Life of a scheme (`synapse.Engine`)

1. `NewEngine(registry, scheme)` creates every block of the scheme by its `type`, decodes its
   `conf` over the defaults and wires the links: the input field (`*T`) gets the address of
   the output field (`T`), checked by reflection. Then every block is checked once
   (`synapse.CheckBlock`): every value of `Conf` within its tags `min`, `max` and `choices`, a
   choice one of its names, every input linked unless it is `optional:"true"`. The blocks do
   not repeat these checks. A block that runs after the blocks it reads:
   the run order is a stable topological sort of the links (blocks that do not depend on each
   other keep the order of the scheme); a loop is refused.
2. `Engine.Init(init)` calls `Init` of every block in run order, with `Tick`, `Replay` and
   `Name` of its own. A failed `Init` frees what was made.
3. `Engine.Run(tick)` writes the tick and runs every block in order. No reflection, no
   allocation.
4. `Engine.Free()` calls `Free` of every block backwards.
5. `Engine.State()` reads the outputs of every block as plain values (see State of the blocks);
   the caller reads it between two runs.

History: a block that wants past ticks before it trades implements `synapse.Historian`
(`History() int`: how many ticks, `Primed(copied int)`: they were given). `Engine.History()`
is the largest wish, `Engine.Replay(tick)` runs one past tick with `*Init.Replay` true (a
block does not trade, draw zones or tell its status then), `Engine.Primed(copied)` tells every
historian how many came.

## Memory

- The outputs live in Go memory: `synapse.Array[T]` is a ring buffer on a plain `[]T` of
  `capacity` items, made in `Init` (`NewArray`) and dropped in `Free`. `Push` overwrites the
  oldest item when full; `Get`, `Last`, `Copy` and `First` (an `ArrayIterator`) read it. A run
  allocates nothing.
- For a person a series is written as a slice of Go, without packages: `[]Point` is
  `synapse.Array[quote.Point]`, `[]Wave` is `synapse.Array[synapse.Wave]`. The editor
  (`synapseShort`), the texts of the server (`synapse.TypeName`) and this document write it so.
  The files of schemes and the catalog keep the Go name (`synapse.BlockName`).
- `Array.Grow(capacity)` moves the values into a new room: the blocks that point at the array
  see the new room, `Pushed` stays, `Version` counts the move. `Array.Reserve(capacity)` grows
  only when the room is smaller: a block whose output is sized by its input (math, `Filter`,
  `Hann`) calls it on every change.
- A reader of an array keeps `Array.Mark()` and asks `Array.Added(mark)` how many values came
  since: false after a `Reset` (or when the count went back), then it takes all values again.
  `SMA`, `Fourier` and the math of series read their inputs so, a `Reset` of the source (a
  replay started again) does not leave them stale.
- An array tells what it holds (`Array.Info()`, `synapse.ArrayInfo`): `Span`, the time its
  values cover (0: not known), `Size`, the number of values it is expected to hold (0: not
  known), and for waves `Cycles`, how they were measured (0: over a window, else fading
  wavelets), for filtered waves `Source` (the waves before the filters) and `Gains` (the gain
  of all the filters for every wave, by its index). A block sets the info of its output in
  `Init` (`Array.SetInfo`); the engine inits the blocks in the order of the run, so a block
  after it reads the info in its own `Init`.

## Span, size and auto values

The user works with time, not with counts of ticks: a `History` of 20 minutes tells every block
after it that its data covers 20 minutes (`ArrayInfo.Span`) and how many points it starts with
(`ArrayInfo.Size`). A value of the configuration that follows from them is "auto" by default:

- `synapse.AutoPeriod` (a period, "auto" is the zero period) and `synapse.AutoCount` (a count,
  "auto" is 0) are written as `"auto"` in JSON and in the `default` tags; the checks of `min`
  and `max` skip an auto value. The catalog gives their type (`synapse.AutoPeriod`,
  `synapse.AutoCount`), the dialog Configure Block takes "auto" or a value
  ("count or auto", "period or auto" under the field).
- An auto period is the span of the input (`AutoPeriod.Resolve`); an own period is taken as
  it is: a period shorter than the span is a choice (a spectrum of the short waves only).
- An auto count is the size the input expects, or the block's fallback when the input does not
  tell one (`AutoCount.Resolve`); an own count takes the larger of its own and that size, so a
  block never holds less than its input brings.
- The blocks that pass an array on (`Filter`, `Hann`, the math of series) copy the info of
  their input; `Filter` adds its gains, `Hann` drops them. `Bars` tells the span of `Capacity`
  bars.

- `Capacity`, `Limit` of `History`, auto: 1024 points to start with (at most `Limit`); no limit but
  16 777 216
- `PeriodMax`, `PeriodMin` of `Wavelet`, auto: the span of `In`; a 600th of `PeriodMax` (1 s for 10
  min)
- `Waves` of `Wavelet`, auto: as many as cover the periods without gaps:
  `pi * Cycles * ln(PeriodMax / PeriodMin) + 1`, at most 256
- `PeriodMax`, `PeriodMin` of `Fourier`, auto: as for `Wavelet` (the grid `log` only)
- `Points` of `Restore`, auto: the size of `In` (at most 4096 over a window; the room of the points
  of wavelets grows with `In`)
- `Trend` of `Restore`, auto: the line the transform took out, as its waves tell it
  (`ArrayInfo.Trend`); `ends` when they do not tell
- `Lag` of `Restore`, auto: with `Delay` on: the time the filters of wavelet waves look ahead (17 s
  for a low pass of 1 min, order 2); 0 without filters. `Delay` is off by default: no shift
- `Points` of `Curve`, auto: the size of `In`, at most 4096

An auto period without a span (a `History` with `Span` 0) stops `Init` with "auto PeriodMax
needs the span of the input": set the period then. Saved schemes keep their own values.

## Periods

A period of the configuration (`quote.Period`, `synapse.AutoPeriod`) is text in JSON, in the
`default`, `min` and `max` tags and in the fields of the editor: numbers with units, "30s",
"10m", "1h30m", "1.5d", "2d", "1w 3d". Units: `ns`, `us` (`µs`), `ms`, `s`, `m`, `h`, `d` (24
hours), `w` (7 days). There are no months: their days differ. Spaces may stand between the
parts; the largest period is about 292 years (`time.Duration`).

- Go reads a period by `quote.ParsePeriod` (`Period.UnmarshalText`) and writes it by
  `Period.MarshalText`: the largest units first, no unit that is zero ("1w2d", "1h5s",
  "1m0.5s"; below a second "250ms", "7µs"). `time.ParseDuration` is not used: it has no days.
- The web reads and writes periods by `parsePeriod`, `formatPeriodText` and `checkPeriod` of
  `app.js`, to the nanosecond as Go does; a field of a period is `periodInput` of `dialogs.js`
  (red with the reason in its title on a wrong text, writes a good one back as the server does:
  "36h" becomes "1d12h"). The inspector shows spans by `formatPeriodShort` ("1w 2d", "9m 59s").
- The stand scene `scheme-conf-days` checks the web against the same examples as the Go tests.

## Registry

Go cannot instantiate a generic type at run time, so every generic block is instantiated
in code for each supported type. `synapse.Registry` keeps the supported block types as a
list of `reflect.Type` (`reflect.TypeFor[series.History[synapse.Point]]()`), checks that
`*T` implements `Block`, and creates blocks by name with `reflect.New`. The name is the Go
type name without package paths: `series.History[quote.Point]`.

`blocks.NewRegistry()` (`pkg/synapse/blocks`) builds the registry from two short lists
instead of a "blocks x types" table:

- group functions list every block of the group once; a generic block is added once per
  supported type (`add[series.History[synapse.Point]]`, `add[series.History[synapse.Tick]]`);
- a group of generic blocks is a function of the type parameters (`operations[T, U]`,
  of the math blocks), `NewRegistry` calls it once per supported type.

`Registry.Catalog()` describes the blocks for the scheme editor (`GET /api/synapse/blocks`):
one entry per block, a generic block is one entry too (`series.History`, the name without
`[...]`), with its `description` (`Describer`, empty when the block has none) and the list of
its registered variants (`series.History[quote.Point]`, ...). A
variant lists the fields of `Conf`, `In` and `Out` with their types (package paths cut) and
kinds. On a scheme a dropped generic block stays open: every link keeps only the variants
whose port fits (an input fits an output when its type is `"*"` + the type of the output);
no variant left means the link is refused (there is no such instantiation in the registry).

## Configuration defaults

A value of a `Conf` field comes from three layers:

1. Factory: the entry of the block in `blocks` of `pkg/defaults/defaults.json`,
   `"transform.Fourier": {"Waves": 64}`, keyed by the name without `[...]`. A value is written
   like in JSON of a scheme: `Period` "10m", `Trend` "ends". The struct tags of a field keep only
   the limits, `` Waves int `min:"1" max:"1024"` ``; a `default:"64"` tag still works (blocks of
   tests use it) and the JSON entry is laid over it. `Registry.Create` and
   `synapse.ResetConf(block)` fill `Conf` from these values; a test fails when a field of a
   block has no value in the file or the file names a block or field that is gone.
2. User: `~/.config/metabox/synapse/defaults.json`, `{"transform.Fourier": {"Waves": 128}}`,
   keyed by the name without `[...]` and decoded over the factory values (missing fields
   stay factory). `PUT /api/synapse/blocks/{name}/defaults` sets them,
   `DELETE /api/synapse/blocks/{name}/defaults` returns to the factory values; both answer
   with the new catalog. Entries of blocks that are gone are kept in the file.
3. Scheme: a saved scheme keeps every value of every block, so new defaults never change a
   saved scheme silently.

Choices: a field type that implements `synapse.Chooser` (`Choices() []string`) gets its
names in the catalog; the index of a name is the value of the constant, and the type
marshals as text through `synapse.MarshalChoice` / `UnmarshalChoice` (`"fit"`, not `2`).
A tag `choices:"mean,fit"` narrows the list for one field. A catalog field carries
`default` (factory + user), `factory`, `min`, `max` and `choices`, values in JSON as the
`Conf` encodes them; an input of the catalog carries `optional`. A choice type is
`synapse.Choice` (`~int` and `Chooser`): its `MarshalText` and `UnmarshalText` are one line
each, `synapse.MarshalChoice(self)` and `synapse.UnmarshalChoice(self, text)`. User defaults
are checked against the tags when they are set.

`add[B, P interface{ *B; Block }]` checks at compile time that `*B` implements `Block`, so a
block that misses a method of an extended `Block` does not build. Ports (`Conf`, `In`,
`Out`) are read from the type by reflection when a scheme is built; `Run` never uses
reflection.

## History block

`series.History[T]` (`T` is `Point` or `Tick`) keeps the points of the last `Conf.Span` of
time (10m) in its output `[]T`; it replaced `generic.Accum`, which kept a number of
points.

- The oldest point stays until the next one is as old as the span and stands at the far edge
  (its time is moved there): its price is the one that stood at the edge, so a history that
  has points as old covers the span exactly. After a pause longer than the span the history
  is the price before the pause at the edge and the new points.
- The room starts with `Conf.Capacity` points (auto: 1024, at most `Limit`) and doubles
  (`Array.Grow`) when the span does not fit, up to `Conf.Limit` (auto: 16 777 216). A full room
  of `Limit` points drops the oldest ones: the history is shorter than the span, the journal
  tells it once.
- The output tells the span and the room it starts with (`ArrayInfo`).
- `Span` 0 keeps the last `Capacity` points, the room never grows.
- It asks for its span of the past (`synapse.Lookback`) while it is empty: a scheme robot
  copies the ticks of that stretch before its last tick (`CopyTicksRange`) and runs them through
  the scheme before its first tick (with `Replay` set), so the history and the curves after it
  cover the whole span from the start. When a block also asks for a number of ticks
  (`Historian`), the robot takes whichever gives more ticks.
- With a span it tells the main chart the stretch it keeps (`robot.Area` of the kind
  `robot.KindMark`, keyed by the id of the block): a lane at the foot of the prices from the
  time of its oldest point to its last one, titled by the id and the span (`history · 20m`); it
  moves as the history slides and is an element of the lines of the robot with a switch of its
  own. The pointer on the lane frames the prices of the stretch. A pane of chart blocks that is
  a still picture (Spectrum, Curve) has such a lane too, and the pointer in the pane shows the
  stretch it is made from (`docs/ui-guidelines.md`, "Stretches").
- Nothing is allocated per point (the time is read by a function that takes the value).

## Fourier block

`transform.Fourier` turns a series (`[]Point`) into the amplitudes and phases of
`Conf.Waves` waves (`[]Wave`, the shortest first). `Conf.Grid` chooses the periods:

- `window` (the default): the harmonics of the time the input covers, its whole length `L`,
  `L / 2`, ... `L / Waves`. The harmonics are a Fourier series of the window: `Restore` gives
  back the price with the weight 1 for each wave, `Hann` weighs them, `Dip` finds the dip on
  an even grid. `PeriodMin` and `PeriodMax` are not used.
- `log`: `Waves` periods evenly on a log scale from `PeriodMin` to `PeriodMax` (auto: the span
  of the input and a 600th of it).

- Ticks are uneven, so the price is a step: it holds from its tick to the next one. The
  transform of each step is exact: `p * (e^(-iwa) - e^(-iwb)) / (iw)`.
- Sliding DFT: a new tick adds the step of the previous price; the start of the window moves
  to the time of the first point and the stretch it left is taken away (the old first point
  held its price until the next one, that one holds its own when it became the first and was
  moved to the edge by `History`). Each bin keeps `e^(-iwt)` of the start and the last tick,
  so one tick costs two to three `sincos` per bin and the ring is never repacked (about 5 us
  for 64 harmonics of a `History` of 10 minutes of a tick every 300 ms).
- New points are counted by `Array.Pushed`. One new point slides the spectrum; more points,
  a point that came back in time, or another length of the window on the grid `window` (the
  harmonics change) take it again from all points (about 0.5 ms for 2000 points and 64
  waves). A `History` with a span keeps the length, so it is taken again only while it fills.
- `Conf.Trend` says what is taken out of the price before the transform (`X - mean * W0 -
  slope * W1`, `W0` and `W1` are the exact transforms of the window and of `t - middle`):
  `TrendMean` the time-weighted mean only; `TrendEnds` the line with the slope from the first
  to the last tick through the mean (the ends of the rest meet, the seam of the looped window
  is gone); `TrendFit` the least squares line (sums `p dt` and `p t dt` slide like the
  transform). Without it a slope `s` gives false waves of about `s * T / pi` at period `T`.
- `Wave.Value = 2 X e^(iwt) / span`, `t` is the last tick (`complex128`, two `float64`:
  real, imaginary); its modulus is the amplitude in price units, its argument is the phase
  at the last tick.
- Everything is counted again from the ring once per ring length (rounding drift), and when
  more than one tick came or left between two runs.

## Hann, Dip and Peak

- `transform.Hann`: harmonics of a window in (`Fourier` with the grid `window`), the same
  waves weighed by the Hann window out: `V(k) - V(k-1) / 2 - V(k+1) / 2`, the gain of the
  window (1/2) made up, `V(0)` is 0 (the transform takes the mean away). The spectrum is
  smoother and a price that does not meet itself at the ends of the window leaks less into
  the short waves, so a dip of the spectrum is the price's own. The shortest wave is left out
  (the harmonic after it is not known). Waves that are not harmonics of one window give
  nothing and a warning in the journal. The weighed waves are for `Spectrum` and `Dip`; the
  price restored from them is weighed too, so `Restore` and `Filter` take the waves of
  `Fourier` (as Minimax took the amplitudes with the window and the price without it).
- `transform.Dip`: waves in, `Period` (`Double`, seconds) out: the period of the bottom of
  the first dip of the amplitudes from the long waves to the short ones, the one the eye
  finds first. A dip counts when the amplitude falls into it from a peak and rises after it
  by `Conf.Depth` dB at least (0: any fall and rise). NaN while there is none, so `Filter`
  passes every wave then. The logic of `minimax.Spectrum.FirstDip`, on any grid and in
  seconds always (`cycles.Dip` gives samples without the clock).
- `transform.Peak`: a series in (`[]Point`), `Max`, `Min`, `Mean`, `Rise`, `Fall` and
  `Level` (`Double`) out, measured over the last `Conf.Span` of the series: the points not
  older than `Span` before its last point (`auto`: the whole series). `Max` and `Min` are the
  largest and the smallest price, `Mean` the mean by time (a point holds its price until the
  next one, as in `Fourier`; the plain mean when all points have one time), `Rise` the
  largest rise over the mean, `Fall` the largest fall under it (0 or more), `Level` the
  larger of the two. NaN while the series is empty; counted again when the series changes.
  The price less its filtered and restored line (`Sub` of two series) is the noise: `Level`
  is the level of the noise, and the levels `Restore + Rise` and `Restore - Fall` hold the
  price between them (as the band of Minimax without its multiplier; `Mul` gives one).

## Wavelet block

`transform.Wavelet` has the same ports as `Fourier` (`[]Point` in, `[]Wave` out,
`Conf.Waves`, `PeriodMin`, `PeriodMax`) and `Conf.Cycles`: how many periods the memory of
a wave lasts. By default all three are auto: `PeriodMax` is the span of the input (20 min for
a `History` of 20 min), `PeriodMin` a 600th of it, `Waves` as many as cover the periods
without gaps (a wave stands for `1 / (pi * Cycles)` of its frequency, so `pi * Cycles` waves
for a ratio of e of the periods: 162 for 2 s - 20 min with `Cycles` 8; at most 256, as the
weights of `Restore` cost the cube of it). The output tells the
span of the input, `Cycles` and the trend it took out (`ArrayInfo`), so `Restore` knows the
waves fade and which line to add back. `Fourier` tells its trend the same way.

- Each period is a fading complex resonator: a wavelet with a one-sided exponential
  envelope that looks only into the past, `e^(-(l + iw) s)`, `l = 1 / (Cycles * Period)`.
  A longer period remembers longer, so the time and frequency resolution scale together.
- A step of price `p` that held for `d` seconds is added exactly:
  `S = S e^(-(l + iw) d) + p (1 - e^(-(l + iw) d)) / (l + iw)`. Nothing is recounted and no
  error piles up; when `d` repeats (even ticks), the rotations are reused.
- `Conf.Trend` `TrendMean` removes a fading mean `M` with the same `l`; `TrendFit` removes
  a fading least squares line (level `L = 2 l M - l^2 M1`, slope `s = l^2 M - l^3 M1`,
  `M1` is the fading moment `p * age`, Brown's double smoothing). The response of the line
  is exact: `Wave.Value = 2 l conj(S - (L - s / (l + iw)) / (l + iw))`, the phase is at the
  last tick and turns as the one of `Fourier` (the resonator itself turns the other way, so it
  is conjugated). `TrendEnds` has no meaning here and is refused.
- The ring is not read back: only new ticks are added, so the window is not the ring length
  but the fading memory (`Cycles` periods). Relative bandwidth is `1 / (pi * Cycles)`.
- About 1.7 us per tick for 64 waves, nothing is allocated.

## Filter and Restore

- `transform.Filter`: `[]Wave` in (any waves: `Fourier`, `Wavelet`, another `Filter`),
  `[]Wave` out. Every wave gets a real gain, so the phase is kept and the price restored
  from the waves of a window does not lag (for the waves of `Wavelet` see Filtered price of
  wavelets). `Conf.Pass` is `lowpass` (periods longer than `Period`), `highpass` (shorter),
  `bandpass` (between `Period` and `Upper`) or `bandstop` (the others); `Conf.Order` 0 cuts
  sharp, more is the gain of a Butterworth filter of that order,
  `1 / sqrt(1 + (Period / T)^(2 Order))` for a low pass. The optional input `Period`
  (`Double`, seconds, for example from `transform.Dip`) replaces `Conf.Period`; a period that is
  not above zero (NaN, 0) passes every wave. The waves are filtered again when the input
  array changed (`Array.Version()`) or the period did. The output tells the waves before the
  filters (`ArrayInfo.Source`) and the gains of all the filters in a row (`ArrayInfo.Gains`,
  their product, by the index of the wave; rewritten only when a gain changes).
- `transform.Restore`: `Waves` (`[]Wave`) and `In` (`[]Point`, the points the waves
  were computed from) in, `[]Point` out. `Conf.Trend` `auto` (the default) takes the line
  the transform took out from the waves (`ArrayInfo.Trend`, passed on by `Filter` and `Hann`);
  an own value wins. `Conf.Detail` (on) keeps the price faster than the shortest wave when no
  filter cuts it (no filters, or the filters pass the shortest wave more than half): the
  curve is then the price less only what the filters took away, not a band-limited copy.
  How it works depends on `Cycles` of the waves (`ArrayInfo`):
  - The waves of a window (`Fourier`, `Hann`, a `Filter` of them): `Conf.Points` values (auto:
    the size of `In`, at most 4096) evenly in time from the first point to the last one. The
    value is the line of the trend of the points (`Conf.Trend` as `Fourier` removed it: `mean`,
    `ends` or `fit`; none when `Conf.Line` is false) plus the waves, see Restored curve. With
    `Detail` the waves before the filters are taken out of the filtered ones and the price
    held at the time stands for them, so the curve without filters is the price itself.
    Recomputed when either input changed: 512 points of 64 waves are 32 768 complex products,
    the rotation of a wave goes by one product a step.
  - The waves of `Wavelet` (`Cycles` above 0, also through a `Filter`): a fading wave knows the
    price at the last point only, so every new spectrum gives one point at the time of the
    last point of `In`; the points stay for the stretch of the waves (the longest period, or
    the span of `In` when it is longer), so the curve covers the same window as the lane of
    the spectrum on the chart (`wavelet-filter.msh`: 10 min, though its History keeps 1 min).
    The room grows with `In` and doubles when the stretch holds more points (at most 2^20).
    The value is a fading line of the trend plus the waves weighed by weights
    solved once for the periods, see Restored curve. The trend tells how the wavelet took
    its trend out (`mean`, else a line). With `Detail` and no filter the point is the price
    itself. Filtered waves give the filtered price at the last point; with `Conf.Delay` on,
    `Conf.Lag` seconds before it, and the point stands at that time (Filtered price of
    wavelets).

## Math blocks

The group Math (`pkg/synapse/blocks/math`, names as in IEC 61131-3 where it has them) works on
an `Operand`: a number (`Double`) or a series (`[]Point`).

- Two operands: `Add`, `Sub`, `Mul`, `Div`, `Mod` (remainder with the sign of A), `Pow` (A to
  the power of B), `Min`, `Max`. Inputs `A` and `B`, output `Out` of the type of `A`. Three
  variants each: `[[]Point, Double]` (the first, shown while the block is open),
  `[Double, Double]` and `[[]Point, []Point]`. `B` not linked is `Conf.B` (0 for
  Add, Sub, Min, Max; 1 for Mul, Div, Mod; 2 for Pow). Division by zero gives what the floats
  give (infinity, NaN).
- One operand: `Function`, the formula chosen by `Conf.Function`: `neg`, `abs`, `sign`,
  `sqrt`, `ln`, `log` (decimal), `exp`, `floor`, `ceil`, `round` (half away from zero),
  `trunc`, `sin`, `cos`, `tan`, `asin`, `acos`, `atan` (radians). Input `In`, output `Out`;
  variants `[]Point` and `Double`.
- `Const`: `Conf.Value` as a `Double` output.
- A series gives a point for every point of `A`, at its time. A second series gives the
  value it had at that time (its last point not later; its first point before it starts);
  an empty second series gives an empty result. A number `B` is taken as it is now. A series
  is computed again only when an input changed (`Array.Version()`, the value of `B`). With a
  number `B` that stayed the same, only the new points of `A` are computed and the first one
  again (a `History` moves the time of its oldest point): O(new points) per run. A reset
  of `A`, a new `B` or a second series compute the whole series, O(n + m).

## Chart blocks and panes

The group Chart draws on the chart of the robot; its blocks have no outputs except `Pane`.

- `chart.Pane`: `Out.Pane` (`synapse.Pane`) names a pane under the prices: `Conf.Title`, or
  the id of the block when it is empty. Every chart block has an optional input `Pane`; the
  blocks linked to one Pane draw in that pane together (panes of one title are one pane).
  This is how indicators are combined in one window: link them to the same Pane block.
- `chart.Line`: `Double` in, a line keyed by the id of the block, titled `Conf.Title` (the id
  when empty). Over the prices, or in the linked pane. A point is added when the value
  changes, NaN draws nothing.
- `chart.Curve`: `[]Point` in, a whole line of the moment (`robot.Curve`):
  `Conf.Points` values (512) evenly in time over the series, each the price of the last point
  not later. Over the prices at their times, or in the linked pane across its whole width (the
  curves of a pane lie by their times from the earliest start to the latest end). Over the
  prices a curve is a restored price: a solid line over the price with a wide pale stroke under
  it, in a color of the palette that is not near the colors of the price. In a pane
  with a spectrum the curves are fitted together to the height of the pane (the legend tells
  the prices), as Minimax draws its window; without one the pane is in prices with the times
  under it. Drawn again when the series changed.
- `chart.Spectrum`: `[]Wave` in (`Fourier`, `Wavelet`, `Filter`, `Hann`), optional `Pane`
  and `Period` (`Double`, seconds: marked with a dashed line, `transform.Dip` gives one). The
  amplitudes `|Value|` go to `robot.Spectrum` from the longest period to the shortest one on a
  log scale; waves on another grid (the harmonics) are drawn through, 8 levels between two
  waves on a straight line in the log of the period. The chart labels the periods in time and
  shows dB below the strongest wave, down to -60. Its own pane, named by its title, when no
  Pane is linked. A pane holds any number of spectra: all in dB below the loudest wave of them,
  on the period scale of the first one that is on (a spectrum of another window stands at its
  own periods); the first is filled, its `Period` is the marked one.
- `Conf.Shown` (`true`) of `Line`, `Curve` and `Spectrum` is for the chart only: the engine
  does not read it. The chip of a pane (or of the lines over the prices) with two elements or
  more has the button Elements: a switch for every line, band, spectrum and curve. A switch of
  a chart block of a scheme robot (`scheme:<name>`) writes `Shown` into the scheme (through
  its page when the page is open); other elements (Minimax, the blocks of `cycles`, standard
  schemes) keep the switch in the browser (`off` in `metabox.chart.robots`).

## Blocks of MA Cross

- `series.Bars`: `Point` in, `[]Point` out: the close of a bar is pushed when the first
  price of the next bar comes, the time of the point is the start of the bar. `Conf.Timeframe`
  is `chart` (the timeframe of the robot) or `m1` ... `d1`.
- `average.SMA`: `[]Point` in, `Double` out, NaN until `Conf.Period` values came. It
  finds the new values by `Array.Pushed()` (all pushes since the array was made or reset; a
  block that only needs to know whether an array changed keeps `Array.Version()`, which
  counts every push, drop and reset and is never reset) and
  keeps a running sum, the same arithmetic as the MA Cross robot.
- `logic.Cross`: `Fast` and `Slow` `Double` in, `Signal` `Int` out: 1 when the fast line goes
  above the slow one (or touches it), -1 below, 0 between the crosses and while a line is NaN.
- `trade.Trade`: `Signal` and `Tick` in, `Position` out. One position marked with the magic of
  the robot: a signal opens on its side, a position on the other side is closed first.
  `Conf.Lots`, `Stop` and `Take` in points (0: none). The journal says what MA Cross says.
- `trade.Trail`: `Position` and `Tick` in. `Conf.Trail` points behind the price, by steps of
  a tenth, only past the open price.
- `chart.Line`: `Double` in, a line on the chart of the robot (over the prices, or in the pane
  of a linked `chart.Pane`), keyed by the id of the block. A point is added when the value
  changes.

## Blocks of Minimax

The group Cycles (`pkg/synapse/blocks/cycles`) is the robot Minimax taken apart; the scheme
of the blocks trades as the robot does.

- `cycles.Samples`: `Tick` in, `Window` out: the window of samples. A sample is taken every
  `Conf.Ticks` ticks (0: the close of a bar of the robot), by the clock (`Clock` `clock`) or
  by number; the window keeps `Conf.Length` of time and at most `Conf.Samples` samples, it is
  whole when `Conf.Least` percent of the length is covered. `Conf.History` ticks of the past
  fill it before the robot trades (a historian). The robot shades the window on the chart.
- `cycles.Dip`: `Window` in, `Period` (`Double`) and `Spectrum` out. Every `Conf.Refit`
  samples the spectrum of the window (`Method` `fourier` or `wavelets`, `Conf.Waves`,
  `Cycles` of a wavelet) is averaged over `Conf.Memory` windows, the first dip
  (`Conf.Depth` dB) gives the period; a new period is taken when it moved more than
  `Conf.Change` percent; `Conf.Period` sets it by hand. Draws the spectrum pane.
- `cycles.Lowpass`: `Window` and `Period` in, `Line` and `Price` out: the low-pass filter
  (`Conf.Family` `bessel`, `butterworth`, `chebyshev` or `none`, `Conf.Order`) at the period;
  the filter glides to a new period by `Conf.Glide` percent of the period per sample at most
  (0: at once). `Line` has the filtered price, its turn
  (+1, -1) and the period; the line is drawn as "Filtered price".
- `cycles.Noise`: `Window`, `Spectrum` and `Line` in, `Band` out: on every fit the restored
  price is the inverse Fourier transform, the noise is the window less it, the band is the
  largest noise up and down times `Conf.Band` around the line (0: no band). Draws the
  restored curve and the levels with a fill between them.
- `trade.Swing`: `Tick`, `Line` and `Band` in, `Position` out: the Schmitt trigger of the
  band (`Conf.Entry` `breakout` or `return`), stops and take profit by the noise (`Stops`,
  `Guard`, `Takes`, `Take`, `Back`, `Again`) or `Conf.Stop` points without a band; without a
  band it trades the turns of the line. Journal and status say what Minimax says.

The deals, the balance, the positions, the trade journal and the lines are the same as of the
robot: `TestScheme_Minimax` runs both on the same ticks for the defaults and five variants
(short window, wavelets on bars and on ticks, turns without a band, a manual period with
Butterworth). Not the same: the journal of the period is written by the block `Dip` in its own
words, the comment of a deal is `synapse ...`.

## Schemes as robots

`pkg/robots/scheme` runs a scheme as a robot (`mt5.Handler`): the engine is built when the
robot is created, `OnInit` gives the blocks the terminal and the settings, `OnTick` converts
the `MqlTick` (microseconds from `TimeMsc`) and runs the scheme. When the scheme wants history
(`Engine.History()`), `OnInit` copies the ticks (`CopyTicks`) and replays them; when the
terminal has none yet, the next ticks ask again, 3 times, as Minimax does. `robots.Catalog()`
lists every
saved scheme as `scheme:<name>` (the server tells the folder with `robots.SetSchemeFolder`)
and every standard scheme as `standard:<key>`; such a robot has no inputs, its values are in
the scheme.

The standard schemes are embedded in the program (`pkg/synapse/standard`, `schemes/*.json`):
`GET /api/synapse/standard` lists `{name, key, robot, description, blocks, group}`,
`GET /api/synapse/standard/{name}` reads one. `MA Cross` repeats the robot MA Cross: the test
`TestScheme_MaCross` runs both on the same ticks and gets the same deals, balance, journal and
lines. `Minimax` (6 blocks, 10 links) repeats the robot Minimax with its default inputs.

The test schemes come after them with the group `test`: every `.msh` file of
`docs/scheme_samples` (embedded by `docs/scheme_samples/samples.go`) is one, the key is the
file name and the name its words (`fourier-filter.msh` is `Fourier Filter`, robot
`standard:fourier-filter`); the description names the blocks and the file. A file put there
is in the program after the next build; `TestCatalog_TestSchemes` checks that keys and names
stay unique and that every test scheme builds as a robot.

## Restored curve

The price is the removed line plus the waves:
`p(t) = L(t) + sum c Re(Value e^(iw (t - last)))` over the chosen waves. The weight
`c = span * dw / (2 pi)` is the share of the inverse Fourier transform of the window that a
wave stands for: `dw` is half the way to each neighbour in frequency (the whole way to the
only one at the ends). For the harmonics of the window (`dw = 2 pi / span`) `c` is 1, a
Fourier series. Waves on a log scale restore the band from the shortest period to the
longest one; they must lie closer than about `pi / span` in frequency there, or the curve
repeats itself in time. Check of `TestRestore_Run`: 128 waves from 0.25 s to 20 s over a
window of 10 s of ticks every 10 ms restore the price within 0.00015 inside the window (it
moves by 0.0002 between two ticks), a low pass at 3 s leaves the slow wave within 0.0003.
On a log grid the frequencies below the longest wave are lost: the longest period must be 2-4
times the window. Check (600 s of ticks every second, a wave of 300 s plus one of 20 s, low
pass at 60 s): with the longest period equal to the window the slow price is off by 19% of its
amplitude, at 4 windows by 4%; the number of waves (64 or 256) hardly matters. `ends` keeps
the edges of the window right, `fit` rings there 2-3 times more.
The grid `window` (64 harmonics of 600 s, the same check) restores the inside of the window
10 times better: the median error is 0.7-1.5% of the slow amplitude (slow waves of 300, 250
and 170 s), on the log grid 6-16%. The last point is worse on both: 1%, 13% and 21% on the
harmonics, 8%, 6% and 13% on the log grid. A slow wave that is not a harmonic leaves a kink
at the seam of the window (`ends` makes the ends meet, not their slopes), and a low pass
cuts the short harmonics that draw the kink: the restored price bends near both ends, at the
last point too, which is the one a trade looks at.
The waves of `Wavelet` fade with time (`Cycles` periods): they know the price at the last
point, not over the window. `Restore` takes them point by point (one point per new spectrum)
and needs other weights:
- A fading wave answers a sine of frequency `f` as `2 l (1 / (s + if) - (L - m / s) / s)`
  with `s = l + iw` (`L`, `m`: the level and the slope it removed): a peak `pi / (Cycles T)`
  wide with long tails (`1 / (f - w)`) that do not cancel on a log grid. Weights of a window
  (`span * dw / 2pi`) or of a lone peak (`dw * Cycles * T / pi`) miss by 100-200%.
- `Restore` solves complex weights by least squares once for the periods of the waves: for
  `2 * Waves` frequencies from a tenth of the longest wave to the shortest, the waves weighed
  so plus a fading line of the trend give a sine back. The line fades twice as fast as the
  longest wave turns and follows every point of `In`; its own answer is taken out of the sine.
  The normal equations (`2 * Waves` unknowns, Cholesky) are solved once: 9 ms for 82 waves,
  27 ms for 162, 0.2 s for 323, 19 s for 1024 (an own `Waves` that large).
- The waves must cover the periods without gaps (`Waves` auto): 64 waves of `Cycles` 8 over
  2 s - 20 min leave gaps and miss by 10-15%, 162 by 3-5%, 322 by 2-3%.
- The point of a new tick is the price held up to it: the step of the new tick has not held
  yet, so the curve is one tick behind the price.

With `Detail` (the default) and no filter the curve is the price itself; the checks below
are without `Detail`, the price from the waves alone. A `Restore` with an own `Trend` that is
not the one of the wavelet misses by 19-21% RMS and up to 61% (a `Wavelet` of `mean` and a
line, the old default `ends`, on the random walk below); `auto` takes the trend of the waves
and misses by 4.4-5% as with both `mean`.

Checks (the error in % of the RMS (root mean square) swing of the price, against the price of
the tick before): `wavelet-restore.msh` (History 20 min, `Cycles` 8, all auto: 162 waves of
2 s - 20 min; waves of 600, 90 and 20 s and a drift, a tick a second) gives 3% RMS and 7% at
worst over the 20 minutes (before: 213% over the window, 61% at the last point);
`TestRestore_Run` (History 2 min, `Cycles` 4, ticks every 100-140 ms) 2% RMS, 5% at worst,
with `Trend` `fit` or `mean`. The prototype with waves of 3000-8 s and a random walk gave
3-5%.

### Filtered price of wavelets

A filter that keeps the phase (a real gain for every wave) does not look only into the past:
its response lies on both sides of the time it gives, so the filtered price of now needs the
price after now. Before, `Restore` weighed the filtered waves as the whole ones: the price of
`wavelet-filter.msh` (a low pass at 1 min, a slow wave of 300 s plus one of 20 s) lagged 6-15 s
by the period (15 s at 300 s, 12 s at 120 s, 6 s at 20 min: the shape bent, not only shifted)
and let 25% of the wave of 20 s through (the filter: 11%).

A filter over the waves of `Wavelet` lags by its nature: the waves keep no window, only the
past, and the filtered price of a moment needs the price after it. A filter without a delay
is `Fourier` over a window (`fourier-filter.msh`, Filtered price over a window): it redraws
the whole window and its last point is the guess.

`Restore` takes the waves before the filters (`ArrayInfo.Source`) and their gains
(`ArrayInfo.Gains`) and solves the weights for the filtered price `Lag` seconds back.
`Conf.Delay` is off by default: `Lag` is 0, the point stands at the last tick and nothing is
held back. With `Delay` on, `Lag` is auto or an own value. The sine
the least squares give back is `(G(f) - floor) e^(-i f Lag) - share L(f)`: `G` the gain along a
line between the gains of the waves, `L` the answer of the line of the trend at that time
(`level - Lag * slope`). The shares are whole, as the filters pass the shortest and the longest
periods whole or not at all: `floor` (the price itself at the time, held) is 1 when the
shortest wave passes more than half (high pass, band stop), the line 1 when the longest one
does, less the floor (low pass 1, high pass -1, band pass and band stop 0).

- With `Delay`, `Lag` auto is the time after which 1% of the energy of the response of
  `G - G(shortest wave)` is left: the response is a sum of a cosine per wave (exact for a gain along
  lines), summed every eighth of the shortest period; 0 without filters or when they pass all; at
  most `Cycles` times the longest period.
- The point stands at `t - Lag`: the curve ends `Lag` seconds before the price. The filtered
  price of the last `Lag` seconds is not known without the price after it; an own `Lag`
  shorter than auto bends the curve and lets more of the cut waves through.
- The weights are aimed again when a gain changes (a period from `Dip`): the factored normal
  equations stay, the sines and the right side are new, about 5 ms for 162 waves (the first
  solve 32 ms, a tick 1-2 us).

Checks: `wavelet-filter.msh` (162 waves of 1 s - 10 min, `Cycles` 8), `Delay` on: `Lag`
16.85 s, the miss against the price filtered without shift at that time is 0.9% RMS and 1.7%
at worst of the slow amplitude (before: 38% at worst at the same time, 10% against the price
15 s back). `Delay` off (the default, the point at the last tick): 15% RMS and 32% at worst.
On a random walk (ticks every 0.1-0.4 s, steps of a point, 3.5 hours) against the price
filtered without shift (a low pass at 1 min of order 2): `Delay` off 5.1 points RMS at the
time of the point, the best match 6.75 s behind with 4.3 points; `Delay` on 0.42 points at
16.85 s back. The price itself is 2.7 points from its low pass: without `Delay` the filtered
waves of `Wavelet` are farther from the filtered price than the price is.
`TestRestore_Run` (History 2 min, `Cycles` 4, 82 waves, filters at 10 s of order 2): low pass
`Lag` 2.8 s, 2% RMS; high pass `Lag` 4.6 s, 2.5% RMS of the wave of 40 s.
The prototype (numpy, 162 waves of 1 s - 10 min, `Cycles` 8, RMS miss for a price whose swing
falls as `1 / f`; before: at the shift that suits it best):

| Filter (order 2 but where told) | `Lag` auto | Before | Now |
|---|---|---|---|
| low pass 60 s | 17 s | 20% | 3% |
| low pass 60 s, order 0 | 198 s | 24% | 7% |
| low pass 60 s, order 8 | 47 s | 21% | 5% |
| low pass 10 s | 3 s | 31% | 4% |
| low pass 300 s | 85 s | 44% | 4% |
| high pass 60 s | 28 s | - | 2% |
| band pass 60-300 s | 79 s | - | 10% |
| band stop 60-300 s | 79 s | - | 6% |

Lag 0 with the gains (the default now) misses by 10-40%: a causal filter that keeps the phase of the
slow waves lifts the waves at the edge of the band 1.3-10 times. A high pass at a large `Lag`
is limited by `Cycles`: a wave of period `T` remembers `Cycles * T`, shorter than `Lag` for the
short waves.

### Peaks of the noise

`noise-peaks.msh`: the chain of `fourier-filter.msh` (History 10 min, `Fourier`, a low pass at
1 min, `Restore`) gives the "Price without noise" over the prices. `Sub` of the two series
(the History less the restored price, point by point at the times of the History) is the
noise, drawn in the pane Noise; `Peak` takes its peaks, and `Add` and `Sub` of the restored
price and `Rise` / `Fall` are the curves "Upper peak of noise" and "Lower peak of noise" over
the prices. On a slow wave of 5 min and a fast one of 20 s (0.3 points) the noise mean is 0
and both peaks are 0.27-0.29 points: the part of the fast wave the filter cut, a little more
at the ends of the window.

The line "Noise level" in the pane of that name is `Level` of `Peak` tick by tick: unlike the
curves, which are pictures of the last window, it runs along the time of the chart. `Span` of
`Peak` is `auto` there (the 10 min of the History); an own period measures only the end of the
series. The level is a maximum, so it falls in a step when the largest swing leaves the
window.

### Filtered price over a window

`fourier-filter.msh`: History (10 min), `Fourier` (grid `window`, 64 harmonics, trend `ends`),
a low pass at 1 min of order 2, `Restore` (trend from the waves, line, `Detail`), the curve
"Filtered price" over the prices at its own times and both spectra in the pane Spectrum. Every
tick the whole window is restored: inside it the curve is the price less only the waves the
filter cut, the last point is the guess the window allows and moves with the next ticks.

- The curve reaches the last tick (no `Lag`).
- Random walk (ticks every 0.1-0.4 s, steps of a point, 3.5 hours; the RMS swing over 10
  min is 19.6 points), against the price filtered without shift: the middle of the window
  0.02 points RMS (0.1%), 0.08 at worst; the inner half the same; the last point 2.70 points
  RMS (13.7%), 9.1 at worst (46%). The price itself is 2.72 points RMS from its low pass: at the
  last point the filter cannot tell the short waves from a turn that has begun. 256 harmonics
  change nothing; trend `fit` makes the last point four times worse (10.8 points RMS).
- `TestParseScheme_Samples`: on waves of 300 and 20 s and a drift (a tick a second) the
  curve keeps the filtered price within 0.00002 in the middle and at the last point; with the
  filter passing everything it is the price itself (`Detail`), without `Detail` the 64
  harmonics keep it within 0.00007.

## Schemes and the editor

A scheme is a JSON file `~/.config/metabox/synapse/schemes/<name>.json` (`synapse.Scheme`):

```json
{
	"blocks": [
		{"id": "bid1", "block": "market.Bid", "type": "market.Bid", "conf": {}, "x": 40, "y": 40},
		{"id": "history1", "block": "series.History", "type": "series.History[quote.Point]",
			"conf": {"Span": "10m", "Capacity": 1024, "Limit": 1048576}, "x": 300, "y": 40}
	],
	"links": [{"from": "bid1.Out.Bid", "to": "history1.In.In"}]
}
```

- `id` is the name of the block on the scheme, `block` the name without `[...]`, `type` the
  registered variant; an open generic block (nothing linked yet) has `type` "".
- A link goes from `<id>.Out.<field>` to `<id>.In.<field>`; an input takes one link, an
  output feeds any number of inputs. `Scheme.Check` refuses unknown ids and a second link
  into one input; types are checked when the scheme is built.
- A name is 1 to 64 letters, digits, spaces, dots, dashes and underscores, not starting with
  a dot or a space (`CheckSchemeName`).
- `GET /api/synapse/schemes` lists `{name, modified, blocks}`, `GET`, `PUT` and `DELETE
  /api/synapse/schemes/{name}` read, write and remove one scheme.

### Scheme files (.msh)

A scheme file of MetaBox has the extension `.msh` and holds the same JSON as the scheme
folder (`synapse.SchemeFileExtension`); a `.json` of that folder opens too.

- Save on a scheme page writes the scheme to a file. The desktop window of Electron asks
  where with the dialog of the system and writes the file itself (`metaboxGui.saveFile`,
  IPC `metabox:save` of `pkg/gui/electron/main.js`; the folder is remembered in the
  browser). A browser with `showSaveFilePicker` (Chrome, Edge, WebView2) asks too, any other
  one (WebKitGTK, Firefox) downloads `<name>.msh`. A read-only standard scheme is saved too.
- Load on a scheme page puts the blocks of a file in place of its blocks in one step of the
  history (Undo brings them back); the scheme keeps its name and is saved as usual. A
  standard scheme has no Load.
- Open Scheme File (Schemes view, menus File and Robots) makes the file a scheme of the user
  named after the file (letters a name cannot hold become dashes, a taken name gets a
  number) and opens it.
- The page reads the file (an input of type file, the dialog of the system) and the server
  checks it: `POST /api/synapse/parse` with the text of the file answers
  `synapse.ParseScheme`: `{scheme, problems: [{place, text}]}`.
  - Not a scheme (empty, not JSON, a wrong type of a field): `scheme` is null, the place is
    the line and column. The dialog Scheme Not Loaded shows why; nothing changes.
  - Dropped with a problem: a block without an identity, with a taken identity or without a
    name; a link with a wrong end, to a port that is not there or of another type, a second
    link into an input, a link to a block the program does not know.
  - Kept with a problem: a block the program does not know (shown as a missing block), an
    unknown type, a wrong or unknown value of a configuration, a loop.
  - Unknown fields are ignored with a problem. Inputs that are not linked are no problem: a
    scheme being built has them.
  - A scheme with problems opens the dialog Problems in the Scheme File: the list, then
    Open Anyway (Load Anyway) or Cancel.
- Sample files lie in `docs/scheme_samples/`; `TestParseScheme_Samples` opens and runs each
  of them. The restored price of each lies over the prices of the main chart at its own times,
  the spectra stand in a pane. `fourier-filter.msh`: Bid, History (10 min), Fourier (window,
  64 harmonics), a low pass at 1 min, Restore; the pane Spectrum holds the spectra before and
  after the filter (Filtered price over a window). `wavelet-filter.msh`: Bid, History (1
  min), Wavelet (1 s - 10 min, `Cycles` 8, `Waves` auto), the same low pass, Restore with
  `Delay` off; the pane Waves holds both spectra. `wavelet-restore.msh`: Bid, History (20
  min), Wavelet (`Cycles` 8, periods and waves auto: 2 s - 20 min, 162 waves), Restore
  without a filter and without `Detail` (the price from the waves alone, "Price from the
  waves"); the pane Wavelet holds the spectrum. `noise-peaks.msh`: the chain of
  `fourier-filter.msh`, the noise (History less Restore), its `Peak`, the band of the peaks
  around the restored price and the line of the level of the noise (Peaks of the noise).

The editor in the web UI (`pkg/gui/web/synapse.js`, AntV X6 and dagre in `vendor`):

- Three things are kept apart. The side view Blocks (`Ctrl+Alt+6`) is the palette: only the
  catalog of blocks. The side view Schemes (`Ctrl+Alt+7`) lists the schemes: the section My
  Schemes (changed, renamed in place with F2, deleted), the section Standard (read-only,
  see below) and at the bottom the section Test: the test schemes of `docs/scheme_samples`,
  read-only like the standard ones, with their own mark (a beaker).
- The palette is made like the stencils of a drawing program: every group of the catalog is
  a stencil of tiles, a tile is the pictogram of a block (`SYNAPSE_ICONS`, drawn in the shape
  the block has on a scheme) and its name; a generic block shows the count of its types. A
  tile is dragged onto a scheme, a click adds it to the open scheme. The button of the header
  turns the tiles into a list with the ports, the types and the description in every row
  (remembered in the browser). The filter searches the names and the descriptions.
- Hints: one card (`hintCard`) opens next to what the mouse rests on for 450 ms and never
  takes the mouse. A tile and a block of a scheme tell what the block is, what it does, its
  inputs and outputs with their types (and, on a scheme, what each is linked to and what a
  watched robot holds there), its values and their factory values. A port tells its type and
  its links, a value its limits, a link its two ends and the type it carries. Configure Block
  shows the description under the title of the block, then its ports.
- The shape of a block tells its kind (`synapseKind`): a math or logic block of at most two
  inputs, one output and one value is a gate (flat on the left, round on the right) with its
  sign in the middle; a block without inputs and with one output is a tag that points to its
  output; `math.Const` is a pill with its value; a block without outputs is a card with a
  round right side; the rest are cards. Every block has a shadow and round corners. A block
  the program does not know stays a card with the note "missing block".
- A card shows its values under the ports, each one a text of its own. A value left at zero
  whose default is zero, and an empty text, are not shown: Configure Block has them.
- Editing in place: a click on a value opens a field over it (a list for a value with
  choices; a switch is turned at once). Enter takes the value, Escape leaves it, Tab takes
  it and goes to the next value; a value that cannot be taken stays in the field with the
  reason under it. F2, the button Rename of the toolbar, the menu of a block or a click on
  the name of the block that is selected already renames the block in place: a name is a
  letter or an underscore, then letters, digits and underscores, up to 32, and no two blocks
  share one. The links follow the new name. Each of these changes is one step of Undo.
- A link has the color of the type it carries (the color of its ports) and a link of a
  series (`[]Point`) is thicker. The link under the mouse shows its type in a pill beside it;
  the button Types of the toolbar writes the type beside the links of every output. A pill
  with no room beside its link stands off it with a leader. The legend in the lower left
  corner names the types of the scheme by their colors.
- The toolbar of a scheme has its buttons in groups by what they act on: the palette
  (Blocks), the file (Copy to My Schemes, Save, Load), the last change (Undo, Redo, Delete),
  the chosen block (Rename, Configure), the picture (Arrange, Fit, Types on the Links).
- Settings, Schemes (kept in the browser, `metabox.scheme.options`) switches: the types on
  the links, thick links for series, the legend, the shapes by kind (off: every block is a
  card; the open schemes are drawn again and lose their steps of Undo), the shadows, the
  hints.
- A link is drawn from an output to an input. It is allowed when the input type is `"*"` +
  the output type of some variant; a generic block takes the variant of its first link
  (`History[T]` becomes `History[Point]`) and is open again when its last link is removed.
- A double click on a block opens its configuration: limits and choices of the catalog,
  Factory Values, Save as Defaults (the user layer above).
- The head of a card is one line: the pictogram, the type in bold, the name of the block
  next to it in the mono font (cut with "…" when it does not fit). A gate, a tag and a pill
  have their name under the shape.
- Links use the router `scheme`: a link goes right, turns once in the gap between the
  columns and goes right again, so both ends are the same length. A long link that would
  cross a block, or a link that goes backwards, takes a detour: it turns in a gap after its
  output, runs along a channel free of blocks (between them, above or below them) and turns
  in a gap before its input; the shortest of the nearest gaps and all channels wins.
  Trunks and channels of different outputs that would lie on each other get their own lanes
  12 px apart (the order with the fewest crossings); links of one output share a lane. Only
  a link with no free detour goes by manhattan. The link under the mouse turns amber
  (`--warning-color`) together with its arrow; the hover never reaches the history or the
  saved scheme.
- Arrange lays the blocks out from left to right by their links: dagre gives the columns,
  then the order in a column is chosen by the ports of the links (barycenter sweeps from
  several starts, fewest crossings), and each block is pulled to the links it has (isotonic
  regression, so blocks never overlap). Every change is saved at once, Undo and Redo work on
  the page.
- Moving around: a drag over the blank moves the scheme, Shift and a drag draws the
  rubberband, a drag with the middle button moves it too. As in Blender, the wheel zooms at
  the mouse from 25% to 200%, Shift+wheel scrolls up and down, Ctrl+wheel left and right.
  The controls in the bottom right corner zoom in steps of 25%; the button 1:1 and a click
  on the percent set 100%. The scroll bars show while the scheme moves and fade out a
  second later. The minimap opens while the mouse is on its button; a click keeps it open
  (remembered in the browser). A scheme loaded while its page is hidden is fitted when the
  page is shown.
- Generic blocks: a block with several variants (`History`, the math blocks) is dropped open,
  its ports show the parameters of its type as T, U (`Sub[T, U]`: `A *T`, `B *U`, `Out T`).
  A link takes the variant that fits all the links of the block: the one it has, else the
  first that fits; the linked outputs keep their types. `Sub` linked from a series becomes
  `Sub[[]Point, Double]` (the first variant), a second series on `B` makes it
  `Sub[[]Point, []Point]`. The title names each parameter without its own parameters; the
  ports tell the whole type by their colors. A block that lost all its links is open again.
- The section Standard of the Schemes view lists the standard schemes: one opens read-only
  (no moves, links, values, names or saves; the configuration is shown), Copy to My Schemes
  writes it as a scheme of the user, which opens to be changed. A new or copied scheme shows up
  among the robots.

## State of the blocks

The web reads what the outputs of a running scheme robot hold:
`GET /api/desk/terminals/{id}/robots/{robot}/state` (emulators only) answers
`{"ready": true, "time": 1704164398500, "ports": [{"port": "sma.Out.Out", "value": 1.0843}],`
`"blocks": [{"name": "sma", "class": "average.SMA", "conf": [{"name": "Period", "value": 2}],`
`"inputs": [{"port": "In", "from": "bars.Out.Out"}]}]}`.
`Engine.State()` makes it by reflection over every block in run order. `ports` are the
values of the `Out` group: a number (null when it is NaN or infinite), a time in
milliseconds, a period in seconds, a wave by its amplitude, an array by `length`, `capacity`,
`pushed`, `first` and `last`, a structure by its exported fields (three levels deep).
`blocks` are the blocks themselves: the name on the scheme, the class, the configuration as a
scheme file writes it (`"10m"`, `"auto"`) and the output every input takes its value from
(empty: not linked). The emulator runs its robots under its mutex, so the state is read
between two ticks (`Emulator.State`, `Manager.State`, `robots.State`). A robot that is not a
scheme answers 400, an unknown one 404.

The scheme page watches a running robot of its scheme (`scheme:<name>`, or `standard:<key>`
for a standard scheme) by itself: the list Watch in the toolbar names the robots of the
scheme, Not Watched stops it. Once a second it writes the values next to the output ports,
over their links: a number as it is, an array as `[length] last`, a tick as bid/ask, a
position as side, volume and price; the tooltip has the whole value.

The side view Inspector (`Ctrl+Alt+8`, class `InspectorSide`) shows the same state as the
Object Inspector of Delphi shows a form. It stands at the right edge of the window and
follows the chart in front: the robots of schemes that work on its symbol (the chip of such
a robot on the chart opens the view with that robot). The blocks come in run order, every
block a table of names and values: its settings, its inputs (the output an input takes, as a
link to that block, and its value) and its outputs. The dot of an input or an output has the
color of its type, as the port on the scheme. An array of points tells the stretch of time
between its first and last value (`[1024] 1.09427 · 10m`), an array of waves its shortest and
longest period. The list at the top leaves one block; a head folds its block. The values are
read once a second while the view is shown.

## Packages

- `pkg/synapse` - types (aliases of `quote` types, `Array`, `Block`, `Init`), array,
  registry and catalog, configuration defaults and checks (`conf.go`), schemes
  (`scheme.go`), scheme files and their problems (`file.go`), engine (`engine.go`), state of
  the outputs (`state.go`).
- `pkg/synapse/blocks` - registry of all blocks (`NewRegistry`).
- `pkg/synapse/blocks/<group>` - blocks: `market` (`Bid`, `Ask`, `Tick`: sources, they read
  the tick of the run), `series` (`Bars`, `History`), `average` (`SMA`), `transform`
  (`Fourier`, `Wavelet`, `Filter`, `Restore`, `Hann`, `Dip`, `Peak`), `logic` (`Cross`), `cycles`
  (`Samples`, `Dip`, `Lowpass`, `Noise`: the parts of Minimax), `trade` (`Trade`, `Trail`,
  `Swing`), `math` (`Const`, the blocks of two operands, `Function`), `chart` (`Pane`,
  `Line`, `Curve`, `Spectrum`: the chart of the robot). Blocks import `synapse`; `synapse`
  never imports blocks.
- `pkg/synapse/standard` - the standard schemes and the test schemes of `docs/scheme_samples`.
- `pkg/robots/scheme` - a scheme as a robot.

## Open questions

- Feedback loops (a value of the previous run as an input).
- Inputs of a scheme robot in the Attach Robot dialog (now the values are in the scheme).
- A detour runs along one straight channel; a channel that jogs in the gaps of the columns
  would keep long links nearer to the blocks they join.
- Lines over time and still pictures do not share a pane: a `chart.Line` in a pane with a
  spectrum is not drawn, a curve in a pane with lines lies at its times, not across the pane.
- Saved schemes with the old one-operand math blocks (`math.Abs`, `math.Sqrt`, ...) show a
  missing block: replace it by `math.Function` with that formula.
- `cycles` and `trade.Swing` copy Minimax as it is; they go once the small blocks do its work.
- Not yet blocks: comparisons (`Gt`, `Lt`, ...), `Limit`, the even resampling of ticks by the
  clock, the average of spectra, the noise band and the Schmitt trigger as separate small
  blocks (now inside `cycles`).
- `History` does not tell whether it covers its span yet: a block after it computes from the
  first points (Minimax waited for a whole window), a trade should wait. A scheme robot fills
  it from the terminal at the start (`Lookback`); a terminal without the ticks of the past
  leaves it to the ticks to come.
- The restored price bends at the ends of the window (Restored curve): the last point, the
  one a trade uses, is off by 10-20% of a slow wave that is not a harmonic.
- The filtered price of wavelets at the last tick (`Delay` off) misses the filtered price by
  more than the price itself; with `Delay` it ends `Lag` seconds before the price (17 s for a
  low pass at 1 min). A prediction of the last seconds (the waves running on) is not tried.
- `Waves` auto stops at 256 (`Cycles` above 12 over a ratio of 600 leaves gaps): the weights of
  `Restore` cost the cube of the waves once (19 s for 1024 waves). A faster solve would use
  that the waves on a log grid are copies of one another.
- Saved schemes with `generic.Accum` show a block that is missing: replace it by `History`.
- No block takes the last point of a series (`[]Point` to `Double`): a restored price is
  only a curve of the moment (`Curve`), not a line over time (`Line`).
