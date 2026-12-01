# Synapse: function block engine (`pkg/synapse`)

Synapse runs trading logic as a function block diagram (FBD, IEC 61131-3): small blocks
connected by pointers into chains. Blocks are written in Go; a scheme decides which blocks
exist and how they are wired.

## Block

Every block is a struct with three groups of fields:

- `Conf` - configuration set by the user (sizes, periods, thresholds).
- `In` - inputs. An input is a pointer to an output of another block (`In *T`), unless
  stated otherwise. Inputs own no memory. An input may be optional: it is `nil` when it is
  not linked, and a field of `Conf` named like it (`B` of the math blocks, `Period` of
  `Filter`) stands in for it.
- `Out` - outputs. Outputs are static: the value lives inside the block (`Out T`), so other
  blocks can point at it. Memory an output needs (for example a ring buffer) is allocated in
  `Init` from the shared arena.

Fields of a group are named after the port: `Bid.Out.Bid`, `Tick.Out.Tick`, `Accum.In.In`,
`Accum.Out.Out`.

```go
type Block interface {
	Init(init *Init) error
	Run() error
}
```

- `Init(init *Init)` checks `Conf` and the wiring, then allocates output memory from
  `init.Arena`. Everything `Init` needs is a field of `synapse.Init`: `Arena`, `API` (the
  terminal of the robot, `mt5.API`), `Settings` (symbol, timeframe, magic, journal, chart of
  the robot), `Tick` (the tick of the current run, written by the engine) and `Name` (the id
  of the block on the scheme). A block alone, in a test, gets only what it needs.
- `Run()` reads inputs through their pointers and writes outputs. It must not allocate.
- `Free()` drops what the block points to in the arena; then the arena itself is dropped.

## Life of a scheme (`synapse.Engine`)

1. `NewEngine(registry, scheme)` creates every block of the scheme by its `type`, decodes its
   `conf` over the defaults and wires the links: the input field (`*T`) gets the address of
   the output field (`T`), checked by reflection. A block that runs after the blocks it reads:
   the run order is a stable topological sort of the links (blocks that do not depend on each
   other keep the order of the scheme); a loop is refused.
2. `Engine.Init(init)` creates one `Arena` and calls `Init` of every block in run order, with
   `Arena`, `Tick` and `Name` of its own. A failed `Init` frees what was made.
3. `Engine.Run(tick)` writes the tick and runs every block in order. No reflection, no
   allocation.
4. `Engine.Free()` calls `Free` of every block backwards, then drops the arena.

History: a block that wants past ticks before it trades implements `synapse.Historian`
(`History() int`: how many ticks, `Primed(copied int)`: they were given). `Engine.History()`
is the largest wish, `Engine.Replay(tick)` runs one past tick with `*Init.Replay` true (a
block does not trade, draw zones or tell its status then), `Engine.Primed(copied)` tells every
historian how many came.

## Memory

- One `synapse.Arena` serves the whole scheme: it is created before `Init`, passed to every
  block in `synapse.Init`, and dropped as a whole after `Free` of every block.
- The arena only allocates: it takes big chunks (1 MiB by default) from Go and hands out
  8-byte aligned pieces one after another. There is no free of a single piece.
  `Arena.Free()` forgets all chunks at once. Requests bigger than a chunk get a chunk of
  their own. Memory is zeroed.
- Arena memory is not scanned by the garbage collector for pointers, so only types without
  Go pointers live there; `NewArray` refuses others. A block that still points into a
  dropped arena keeps that chunk alive (Go memory), it never reads freed memory.
- `synapse.Array[T]` is a ring buffer of `capacity` items in arena memory: `Push` overwrites
  the oldest item when full; `Get`, `Last`, `Copy` and `First` (an `ArrayIterator`) read it.
  Access goes through `utils.Pointer[T]` without bounds checks, on purpose.

## Registry

Go cannot instantiate a generic type at run time, so every generic block is instantiated
in code for each supported type. `synapse.Registry` keeps the supported block types as a
list of `reflect.Type` (`reflect.TypeFor[generic.Accum[synapse.Double]]()`), checks that
`*T` implements `Block`, and creates blocks by name with `reflect.New`. The name is the Go
type name without package paths: `generic.Accum[quote.Double]`.

`blocks.NewRegistry()` (`pkg/synapse/blocks`) builds the registry from two short lists
instead of a "blocks x types" table:

- group functions, one per type constraint (`plain[T any]`, later `number[T Number]`), list
  every block of the group once: `add[generic.Accum[T]](registry)`;
- `NewRegistry` calls each group once per supported type: `plain[synapse.Double]`, ...

`Registry.Catalog()` describes the blocks for the scheme editor (`GET /api/synapse/blocks`):
one entry per block, a generic block is one entry too (`generic.Accum`, the name without
`[...]`), with the list of its registered variants (`generic.Accum[quote.Point]`, ...). A
variant lists the fields of `Conf`, `In` and `Out` with their types (package paths cut) and
kinds. On a scheme a dropped generic block stays open: every link keeps only the variants
whose port fits (an input fits an output when its type is `"*"` + the type of the output);
no variant left means the link is refused (there is no such instantiation in the registry).

## Configuration defaults

A value of a `Conf` field comes from three layers:

1. Factory: struct tags of the field, `` Waves int `default:"64" min:"1" max:"1024"` ``. The
   text of a tag is parsed like a value from the UI: `encoding.TextUnmarshaler` when the type has
   it (`Period` "10m", `Trend` "ends"), else by the kind (`int`, `uint`, `float`, `bool`,
   `string`). `Registry.Register` parses every tag, so a typo fails the registry test.
   `Registry.Create` and `synapse.ResetConf(block)` fill `Conf` from these tags.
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
`Conf` encodes them.

`add[B, P interface{ *B; Block }]` checks at compile time that `*B` implements `Block`, so a
block that misses a method of an extended `Block` does not build. Ports (`Conf`, `In`,
`Out`) are read from the type by reflection when a scheme is built; `Run` never uses
reflection.

## Fourier block

`transform.Fourier` turns a ring of ticks (`Array[Point]`) into amplitudes of `Conf.Waves`
periods spread on a log scale from `PeriodMin` to `PeriodMax` (`Array[Wave]`).

- Ticks are uneven, so the price is a step: it holds from its tick to the next one. The
  transform of each step is exact: `p * (e^(-iwa) - e^(-iwb)) / (iw)`.
- Sliding DFT: a new tick adds the step of the previous price, the tick that left the ring
  subtracts its step. Each bin keeps `e^(-iwt)` of the first and last tick, so one tick
  costs two `sincos` per bin and the ring is never repacked (about 6 us for 64 waves).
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

## Wavelet block

`transform.Wavelet` has the same ports as `Fourier` (`Array[Point]` in, `Array[Wave]` out,
`Conf.Waves`, `PeriodMin`, `PeriodMax`) and `Conf.Cycles`: how many periods the memory of
a wave lasts.

- Each period is a fading complex resonator: a wavelet with a one-sided exponential
  envelope that looks only into the past, `e^(-(l + iw) s)`, `l = 1 / (Cycles * Period)`.
  A longer period remembers longer, so the time and frequency resolution scale together.
- A step of price `p` that held for `d` seconds is added exactly:
  `S = S e^(-(l + iw) d) + p (1 - e^(-(l + iw) d)) / (l + iw)`. Nothing is recounted and no
  error piles up; when `d` repeats (even ticks), the rotations are reused.
- `Conf.Trend` `TrendMean` removes a fading mean `M` with the same `l`; `TrendFit` removes
  a fading least squares line (level `L = 2 l M - l^2 M1`, slope `s = l^2 M - l^3 M1`,
  `M1` is the fading moment `p * age`, Brown's double smoothing). The response of the line
  is exact: `Wave.Value = 2 l (S - (L - s / (l + iw)) / (l + iw))`, the phase is at the last
  tick. `TrendEnds` has no meaning here and is refused.
- The ring is not read back: only new ticks are added, so the window is not the ring length
  but the fading memory (`Cycles` periods). Relative bandwidth is `1 / (pi * Cycles)`.
- About 1.7 us per tick for 64 waves, nothing is allocated.

## Filter and Restore

- `transform.Filter`: `Array[Wave]` in (any waves: `Fourier`, `Wavelet`, another `Filter`),
  `Array[Wave]` out. Every wave gets a real gain, so the phase is kept and the restored price
  does not lag. `Conf.Pass` is `lowpass` (periods longer than `Period`), `highpass` (shorter),
  `bandpass` (between `Period` and `Upper`) or `bandstop` (the others); `Conf.Order` 0 cuts
  sharp, more is the gain of a Butterworth filter of that order,
  `1 / sqrt(1 + (Period / T)^(2 Order))` for a low pass. The optional input `Period`
  (`Double`, seconds, for example from `cycles.Dip`) replaces `Conf.Period`; a period that is
  not above zero (NaN, 0) passes every wave. The waves are filtered again when the input
  array changed (`Array.Version()`) or the period did.
- `transform.Restore`: `Waves` (`Array[Wave]`) and `In` (`Array[Point]`, the points the waves
  were computed from) in, `Array[Point]` out: `Conf.Points` values (512) evenly in time from
  the first point to the last one. The value is the line of the trend of the points
  (`Conf.Trend` as `Fourier` removed it: `mean`, `ends` or `fit`; none when `Conf.Line` is
  false) plus the waves, see Restored curve. Recomputed when either input changed: 512 points
  of 64 waves are 32 768 complex products, the rotation of a wave goes by one product a step.

## Math blocks

The group Math (`pkg/synapse/blocks/math`, names as in IEC 61131-3 where it has them) works on
an `Operand`: a number (`Double`) or a series (`Array[Point]`).

- Two operands: `Add`, `Sub`, `Mul`, `Div`, `Mod` (remainder with the sign of A), `Pow` (A to
  the power of B), `Min`, `Max`. Inputs `A` and `B`, output `Out` of the type of `A`. Three
  variants each: `[Array[Point], Double]` (the first, shown while the block is open),
  `[Double, Double]` and `[Array[Point], Array[Point]]`. `B` not linked is `Conf.B` (0 for
  Add, Sub, Min, Max; 1 for Mul, Div, Mod; 2 for Pow). Division by zero gives what the floats
  give (infinity, NaN).
- One operand: `Neg`, `Abs`, `Sign`, `Sqrt`, `Ln`, `Log` (decimal), `Exp`, `Floor`, `Ceil`,
  `Round` (half away from zero), `Trunc`, `Sin`, `Cos`, `Tan`, `Asin`, `Acos`, `Atan`
  (radians). Input `In`, output `Out`; variants `Array[Point]` and `Double`.
- `Const`: `Conf.Value` as a `Double` output.
- A series gives a point for every point of `A`, at its time. A second series gives the
  value it had at that time (its last point not later; its first point before it starts);
  an empty second series gives an empty result. A number `B` is taken as it is now. A series
  is computed again only when an input changed (`Array.Version()`, the value of `B`): a full
  pass, O(n + m).

## Chart blocks and panes

The group Chart draws on the chart of the robot; its blocks have no outputs except `Pane`.

- `chart.Pane`: `Out.Pane` (`synapse.Pane`) names a pane under the prices: `Conf.Title`, or
  the id of the block when it is empty. Every chart block has an optional input `Pane`; the
  blocks linked to one Pane draw in that pane together (panes of one title are one pane).
  This is how indicators are combined in one window: link them to the same Pane block.
- `chart.Line`: `Double` in, a line keyed by the id of the block, titled `Conf.Title` (the id
  when empty). Over the prices, or in the linked pane. A point is added when the value
  changes, NaN draws nothing.
- `chart.Curve`: `Array[Point]` in, a whole line of the moment (`robot.Curve`):
  `Conf.Points` values (512) evenly in time over the series, each the price of the last point
  not later. Over the prices, or in the linked pane; in a pane with a spectrum it is drawn as
  the window of the spectrum (fitted to the height of the pane), as Minimax draws its window.
  Drawn again when the series changed.
- `chart.Spectrum`: `Array[Wave]` in (`Fourier`, `Wavelet`, `Filter`), optional `Pane` and
  `Period` (`Double`, seconds: marked with a dashed line, `cycles.Dip` gives one). The
  amplitudes `|Value|` go to `robot.Spectrum` from the longest period to the shortest one on a
  log scale; the chart labels the periods in time and shows dB below the strongest wave. Its
  own pane, named by its title, when no Pane is linked. A run counts a version; the chart can
  also copy the waves with `Snapshot(target)` between the runs. `Conf.Scale` and `Conf.Floor`
  are kept for that copy, the robot chart always draws dB down to -60.

## Blocks of MA Cross

- `series.Bars`: `Point` in, `Array[Point]` out: the close of a bar is pushed when the first
  price of the next bar comes, the time of the point is the start of the bar. `Conf.Timeframe`
  is `chart` (the timeframe of the robot) or `m1` ... `d1`.
- `average.SMA`: `Array[Point]` in, `Double` out, NaN until `Conf.Period` values came. It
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
`GET /api/synapse/standard` lists `{name, key, robot, description, blocks}`,
`GET /api/synapse/standard/{name}` reads one. `MA Cross` repeats the robot MA Cross: the test
`TestScheme_MaCross` runs both on the same ticks and gets the same deals, balance, journal and
lines. `Minimax` (6 blocks, 10 links) repeats the robot Minimax with its default inputs.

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
The frequencies below the longest wave are lost: the longest period must be 2-4 times the
window. Check (600 s of ticks every second, a wave of 300 s plus one of 20 s, low pass at
60 s): with the longest period equal to the window the slow price is off by 19% of its
amplitude, at 4 windows by 4%; the number of waves (64 or 256) hardly matters. `ends` keeps
the edges of the window right, `fit` rings there 2-3 times more.
The waves of `Wavelet` fade with time (`Cycles` periods), so the curve restored from them is
right only near the last point. A low-pass curve keeps the line; a cycle (band) leaves it out
(`Conf.Line` false).

## Schemes and the editor

A scheme is a JSON file `~/.config/metabox/synapse/schemes/<name>.json` (`synapse.Scheme`):

```json
{
	"blocks": [
		{"id": "bid1", "block": "market.Bid", "type": "market.Bid", "conf": {}, "x": 40, "y": 40},
		{"id": "accum1", "block": "generic.Accum", "type": "generic.Accum[quote.Point]",
			"conf": {"Capacity": 4096}, "x": 300, "y": 40}
	],
	"links": [{"from": "bid1.Out.Bid", "to": "accum1.In.In"}]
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

The editor in the web UI (`pkg/gui/web/synapse.js`, AntV X6 and dagre in `vendor`):

- The side view Blocks (`Ctrl+Alt+6`) lists the saved schemes and the catalog by group; a
  block is dragged from there onto a scheme, a click adds it to the open scheme.
- A link is drawn from an output to an input. It is allowed when the input type is `"*"` +
  the output type of some variant; a generic block takes the variant of its first link
  (`Accum[T]` becomes `Accum[Point]`) and is open again when its last link is removed.
- A double click on a block opens its configuration: limits and choices of the catalog,
  Factory Values, Save as Defaults (the user layer above).
- A block head is one line: the type in bold, the id next to it in the mono font (cut with
  "…" when it does not fit).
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
- Generic blocks: a block with several variants (`Accum`, the math blocks) is dropped open,
  its ports show the parameters of its type as T, U (`Sub[T, U]`: `A *T`, `B *U`, `Out T`).
  A link takes the variant that fits all the links of the block: the one it has, else the
  first that fits; the linked outputs keep their types. `Sub` linked from a series becomes
  `Sub[Array, Double]` (the first variant), a second series on `B` makes it
  `Sub[Array, Array]`. The title names each parameter without its own parameters; the ports
  tell the whole type by their colors. A block that lost all its links is open again.
- The section Standard lists the standard schemes: one opens read-only (no moves, links,
  values or saves; the configuration is shown), Copy to My Schemes writes it as a scheme of
  the user, which opens to be changed. A new or copied scheme shows up among the robots.

## Packages

- `pkg/synapse` - types (aliases of `quote` types, `Array`, `Block`, `Init`), arena, array,
  registry and catalog, configuration defaults, schemes (`scheme.go`), engine (`engine.go`).
- `pkg/synapse/blocks` - registry of all blocks (`NewRegistry`).
- `pkg/synapse/blocks/<group>` - blocks: `market` (`Bid`, `Ask`, `Tick`: sources, they read
  the tick of the run), `generic` (`Accum`), `series` (`Bars`), `average` (`SMA`), `transform`
  (`Fourier`, `Wavelet`, `Filter`, `Restore`), `logic` (`Cross`), `cycles` (`Samples`, `Dip`,
  `Lowpass`, `Noise`: the parts of Minimax), `trade` (`Trade`, `Trail`, `Swing`), `math`
  (`Const`, the blocks of two operands, the functions), `chart` (`Pane`, `Line`, `Curve`,
  `Spectrum`: the chart of the robot). Blocks import `synapse`; `synapse` never imports
  blocks.
- `pkg/synapse/standard` - the standard schemes.
- `pkg/robots/scheme` - a scheme as a robot.

## Open questions

- Feedback loops (a value of the previous run as an input).
- Inputs of a scheme robot in the Attach Robot dialog (now the values are in the scheme).
- A detour runs along one straight channel; a channel that jogs in the gaps of the columns
  would keep long links nearer to the blocks they join.
- A pane holds one spectrum: a second `chart.Spectrum` linked to the same Pane is not drawn,
  and a `chart.Line` in a pane with a spectrum is not drawn either (curves are, as its window).
- The robot chart ignores `Scale` and `Floor` of `chart.Spectrum`.
- Not yet blocks: comparisons (`Gt`, `Lt`, ...), `Limit`, the even resampling of ticks by the
  clock, the average of spectra, the first dip of a spectrum, the noise band and the Schmitt
  trigger as separate small blocks (now inside `cycles`).
