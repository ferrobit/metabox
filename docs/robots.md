# Robots: how to change MA Cross or add your own

A robot is a Go file in `pkg/robots` or a package of its own in `pkg/robots/<name>`. It trades only
through the MetaTrader 5 API (`mt5.API`), so the same code runs on a terminal emulator and on a real
terminal.

## Where things are

| What | Where |
|---|---|
| The robot MA Cross | `pkg/robots/macross.go` |
| The robot Minimax | `pkg/robots/minimax` |
| List of robots (`registry`) | `pkg/robots/robots.go` |
| `Program`, `Settings`, `Journal`, `Chart`, `Line`, `Plot` | `pkg/robots/robot` |
| Their aliases in package `robots` | `pkg/robots/types.go` |
| Tests of the robot | `pkg/robots/robots_test.go` |
| Terminal emulator that runs robots on test data | `pkg/desk` |
| Check stand: robots on the real server, their lines on the chart | `scripts/deskcheck.js` |

## MA Cross in five lines

1. `OnInit` reads the symbol (point, digits, volume limits) and fails if the symbol is missing.
2. `OnTick` reads the tick and calls `update`: it builds bars of the timeframe from the bid and
   keeps two moving averages. A cross gives a signal: `1` buy, `-1` sell, `0` nothing.
3. `open` sends a market order with a stop loss and a take profit.
4. `close` closes the position on the opposite signal.
5. `follow` moves the stop loss behind the price (trailing stop).

## Minimax in five lines

1. `update` takes a sample of the bid: every N-th tick (input `ticks`, default 1) or, with
   `ticks` 0, the close of a bar of the timeframe; `add` keeps the samples of the last `window`
   seconds and the time of each (`take`). A price is a step: it stands until the next tick.
2. Input `clock` 1 (default, ticks only): the samples stand at their real time and every period is
   in seconds. `clock` 0 or bars: a sample is one step and periods are in samples, as in 1.2.
3. Every `refit` samples `fit` takes the spectrum of the window. `method` 0 is the Fourier
   spectrum, the same as the chart indicator FT (`Spectrum.Compute`: with the times it cuts the
   window into even cells of time, a cell is the mean of the prices by the time each of them
   stood), blended into the average of the last `memory` windows (`Spectrum.Average`). `method` 1
   is the running wavelet spectrum (`Scalogram`): 120 waves that fade into the past, `cycles`
   periods long, each tick adds its change of the price to all of them; nothing is computed again
   and an old error fades with the wave. `FirstDip` finds the first dip from the long waves
   (deeper than `depth` dB). Input `period` gives the period by hand instead.
4. The dip is the period the filter is wanted at. It changes only when the dip moved by more
   than `change` percent. The filter of the chosen `family` and `order` (`Filter.Design`) is one
   for the whole run: its period glides to the wanted one by `glide` percent per sample
   (`Filter.Tune`), so the line has no jumps. With the clock the filter runs over the time between
   two ticks with the price that stood there (`Filter.Advance`): a pause moves the line to the
   price as far as the pause was long.
5. The entry is a Schmitt trigger over the band of the noise (`gauge`, `trigger`). The noise is
   the window without its restored price (`Spectrum.Restore`, an inverse Fourier transform in
   both modes of the spectrum). Its largest rise and its largest fall over the window, each
   times the input `band` (1.2), are the levels over and under the filtered line. The price over
   the upper level switches the robot up, under the lower one down; between them it stays as it
   is. A switch closes the position and opens the other one: with `entry` 0 (breakout) up is a
   buy, with `entry` 1 (return) up is a sell. The price held against a level is the price of
   the trade: the ask for a buy, the bid for a sell.
6. `band` 0 is Minimax 2.1: the filtered line turns up: buy `lots`; turns down: sell; the
   opposite turn closes the position.
7. Protection (`protect`, `reserve`, `noise`). The stop loss (`stops`: 0 none, 1 fixed, 2
   trailing) stands at the noise against the position (the largest fall for a buy, the largest
   rise for a sell) times `guard` (0.5) from the price of the entry; the trailing one follows the
   price at that distance, only towards the profit, by a tenth of the distance at least. The
   target (`takes`: 0 none, 1 fixed, 2 trailing) is the noise with the position times `take`
   (2) from the open price: a fixed take profit closes there; with a trailing one the stop
   follows the price at the noise times `back` (0.25) from then on. A robot whose position was
   closed by a stop or at its target trades again as `again` tells: 0 after the price has come
   back inside the band, 1 only on the other side of the band, 2 at once (while the price is
   still beyond the band: a new position with every stop). Without a band the stop is `stop`
   points, fixed or trailing, and there is no target.

The window of the spectrum is a span of time, not a number of samples: input `window`, seconds
(600 by default). A busy market puts many ticks into it, a calm one few; the periods the robot
finds stay comparable. Input `samples` (4096) is the room for them: when the window holds more
ticks than that, the window is the last `samples` samples, shorter than asked for, and the
journal says so once ("4096 samples cover 205 s of the window of 600 s"); more `samples` or more
`ticks` per sample make it whole. The oldest sample stays in the window until the next one is as
old as the window is long: it is the price that stood at its far edge. `window` 0 is the window
of 1.x: the last `samples` samples, whatever time they cover. With bars the window must hold 32
bars at least.

Minimax begins when the window is whole: it covers `least` percent of its time (100 by default)
with 8 samples or more, or it is full of samples. Once begun it goes on. After a pause of the
market longer than the window the window holds the last price before the pause and the new
ticks: the filter keeps its period and runs on, the spectrum is looked at again from the 8th
sample.

The window does not wait for the ticks to come. In `OnInit` Minimax asks the terminal for the
last ticks of the history (`prime`: `CopyTicks(symbol, &ticks, COPY_TICKS_INFO, 0, count)`) and
takes them as if they had come one by one: the window is full, the filter stands and the spectrum
is on the chart before the first tick of the trading. No turn of the past is traded. With ticks
as samples it asks for `samples` x `ticks` ticks (all the window can hold), with bars for as
many as the input `history` allows (100000 by default, 0 switches the history off); the journal
tells what came: "4096 ticks of the history taken: the window covers 600 of 600 s, 1873 samples". A
real terminal may still be loading its history at the start and refuse: Minimax then asks again on
the next three ticks. In an emulator the history is the test data before the place of the replay, so
a robot attached at the very beginning of the data has none and waits for its window: `window`
seconds of the data, or less with a smaller `least` (50: it begins with a half of the window and a
spectrum of that half).

The filter runs forward only: a live robot cannot look ahead, so the line lags by about 0.22 of
the period (Bessel of order 2). No setting removes that lag: a shorter period lags less and
lets more noise through. With `restore` 1 Minimax also draws the price restored from the window
with hindsight (`Spectrum.Restore`: the waves of the window up to the first dip, put back
together): a dashed line over the last window that has no lag and is drawn anew with every
fit. It shows what the filter is after; nobody can trade by it, its right end moves.

Minimax draws what it looks at. Over the prices: the filtered price, the dashed restored price
and the band of the noise: two lines, the upper level and the lower one, a point with every
sample, so they run with the trading. The space between them is filled along the whole chart;
the window of the robot, from its oldest sample to the tick it works on, is the stretch of the
band in another color. Without a band (`band` 0, no smoothing, no filter yet) the window is a
shaded stretch of the prices. It moves with every tick and grows while the window fills. In a pane:
its last spectrum, in dB, long waves on the left, with a dashed line and a label at the period of
its filter. The periods are told in time (the window of the robot is the last `window` seconds, not
the screen), so they compare with the indicator FT.

Why Minimax does not trade at once. It tells what it waits for (`robot.Status`, the amber pill
"Waits for ..." in its strip): "its window to fill" (no history, so `window` seconds of ticks
must come first: give it `history` or a smaller `least`), "a dip in the spectrum" (no dip of
`depth` dB yet: the pane says "no filter"; a spectrum of wavelets is smooth,
so a `depth` of 20 dB may never come, take 0 to 3), "the price to leave the noise band" (a
larger `band` waits longer) or, with `band` 0, "a turn of the filtered price". The stand
prints it for any inputs: `node scripts/deskcheck.js --robots minimax --input minimax.depth=20`
prints a line `start Minimax ...: no line, no deals, 0 trades, still waits for a dip in the
spectrum` (with `depth` 3: `line 513 s after its first tick, ... 2302 trades`).

Wavelets need one input of their own, `cycles`: how many periods a wave remembers. A Fourier
window gives every frequency the same stretch of time (the window); a wavelet gives every
frequency its own, `cycles` periods long, so short waves react fast and long ones slowly. More
cycles: sharper in frequency, slower in time.

The inputs stand in four sections of the dialog (`Input.Group`): Window (what the robot looks
at), Spectrum (the transform: Fourier of the window or running wavelets, one at a time),
Smoothing (the filter the price is smoothed with) and Trading. The dialog shows an input only
when it is in use (`INPUT_WHEN` of `deskdialogs.js`): `cycles` with wavelets, `clock` with ticks,
`least` with a window in time, the numbers of the filter and `band` with a filter, `entry`,
`guard`, `takes`, `take`, `back` and `again` with a band, `stop` without one. The fifth section,
Protection, holds the stop loss, the take profit and the entry after a stop.

Smoothing can be switched off: `family` 3 ("No smoothing", `FamilyNone`). The robot then trades
the turns of the price itself: the line it draws is the price of every sample, it needs no dip
and no whole window and begins with the second sample; the spectrum is still drawn in its pane,
without a period. On raw ticks that is a trade at nearly every tick: take more `ticks` per
sample. There is no band of the noise then: without a filter there is no restored price.

Do not put the filter back into sections `[b0, b1, b2, a1, a2]`: their state is a mix of the
coefficients and of the price level, a change of the period then throws the line by points. The
state of a section of `Filter` is its own output and the speed of it.

Attach Robot… takes the filter, the order and the waves of the FT indicator saved with the charts.
1 lot of EURUSD needs about 220 USD of margin at 1:500: with a balance of 1000 USD use a leverage
of 1:200 or more.

## Change the numbers (no code)

Every number of a robot is an input. Set them in the window: Robots → Attach Robot… →
[Inputs]. The defaults are in `maCrossProgram.Inputs` and `minimax.Program.Inputs`. An input
names the section of the dialog it stands in (`Group`); inputs without a group share the section
"Inputs".

A robot that works already: the inputs button on its strip under the chart toolbar, the same
button on its chip in the legend of the chart (or "Inputs" on the page of the robot) opens
"Robot Inputs". "Apply" starts the robot again with the new numbers in
its place (`Emulator.SetRobotInputs`, `PUT /api/desk/terminals/{id}/robots/{robot}`); on test
data the replay may start again from its beginning at once, so the whole test shows them. The
change is an event of the replay (`EventInputs`) and comes back after a restart of metabox.

## Change the logic

| I want to change | Edit |
|---|---|
| When to enter (the signal) | `update` |
| Order, stop loss, take profit | `open` |
| When to leave | `OnTick` and `close` |
| Trailing stop | `follow` |
| Checks of the inputs | `makeMaCross` |

Rules:

- Call the terminal only through the methods of the API: `self.SymbolInfoTick`, `self.OrderSend`,
  `self.PositionGetDouble` and so on. Never import `virtual` or `desk`.
- Do not allocate memory in `OnTick`: keep requests, results and buffers in the fields of the
  robot. `fmt.Sprintf` is fine only next to a trade (a journal line), not on every tick.
- Find your position by `self.magic` (see `position`): other robots and manual orders share the
  account.
- Round every price with `self.normalize` before it goes into a request.
- Write to the journal with `self.journal.Record(LevelInfo, text)`; the window shows it in the
  log of the robot.
- Raise `Version` in `maCrossProgram` when the behaviour changes.

## Example: a new input "do not enter on a wide spread"

1. Add the input to `maCrossProgram.Inputs`:
   `{Key: "spread", Title: "Max spread, points", Value: 30}`
2. Add the field `spread types.Double` to `maCross` and fill it in `makeMaCross`:
   `spread: types.Double(inputs["spread"])`
3. Add the rule and use it in `OnTick` (`if !found && signal != 0 && self.calm() {`):

```go
func (self *maCross) calm() bool {
	return self.spread <= 0 || (self.tick.Ask-self.tick.Bid)/self.point <= self.spread
}
```

4. `TestCatalog_Programs` counts the inputs: change 6 to 7. Add a case to
   `TestMaCross_Trading`.

## Add your own robot

1. Copy `macross.go` to a new file, rename the type, the id and the `Program`.
2. Keep `expert.NilHandler` embedded: it gives the robot the API and empty event handlers.
3. Add one line to `registry` in `robots.go`: `{program: myProgram, factory: makeMyRobot}`.
   A robot in its own package imports `pkg/robots/robot`, not `pkg/robots` (see Minimax).
4. Keep the compile-time checks `var _ mt5.Handler = &myRobot{}`.

The window and `/api/desk/robots` pick the new robot up by themselves.

## Show what the robot looks at (lines on the chart)

A robot may draw its own lines on the chart of its symbol: averages, a filtered price, a level,
anything it decides by. The chart adds them by itself while the robot is attached and updates
them as the replay goes; several robots on one chart draw each its own.

1. When the robot is created, ask for every line once: `settings.Chart.Line(robot.Plot{Key: "fast",
   Title: "Fast average 12", Format: robot.FormatPrice})`. Keep the returned `robot.Line`.
2. In `OnTick`, when the value changes, call `line.Add(int64(tick.TimeMsc), value)`. It does not
   allocate. The line holds its value until the next point, so add a point only on a change.
3. `Plot.Pane` empty: the line lies over the prices. Lines with the same `Pane` share one pane
   under the prices and `Pane` is its title ("Filter period"). `Format`: `FormatPrice` (digits of
   the symbol), `FormatPoints`, `FormatNumber`.
4. A single line over the prices is colored by its direction; several lines get colors of their own.
5. A spectrum is not a line over time: ask for it with `settings.Chart.Spectrum(robot.Plot{Key:
   "spectrum", Title: "Amplitude", Pane: "Fourier spectrum", Unit: "ticks"})` and show a new one
   with `Set(time, levels, top, window, picked, span)`: the amplitudes at frequencies from 1 to
   `top` waves per window on a log scale, the length of the window in samples, the period the
   robot picked (0: none) and the time the window covers in milliseconds. The pane is drawn like
   the chart indicator FT, marks the picked period and tells the periods in time.

6. A curve is a whole line for one moment, drawn anew each time (a forecast, a price restored
   with hindsight): `settings.Chart.Curve(robot.Plot{Key: "restored", Title: "Restored price",
   Format: robot.FormatPrice})`, then `Draw(time, span, values)`: the values lie evenly in time
   over `span` milliseconds that end at `time`. The chart draws the last one dashed over the
   prices.
   A curve with the `Pane` of a spectrum is the window that spectrum was computed from (Minimax:
   `Key: "window"`, `Title: "Price in the window"`): the chart lays it over the whole width of
   that pane, fitted to its height, under the spectrum, and the legend tells its real price
   under the cursor. So the pane shows what the robot had, not what the screen holds.
7. An area is a stretch of time the robot works on, shaded on the chart: `settings.Chart.Area(
   robot.Plot{Key: "zone", Title: "Window"})`, then `Set(time, start)` on every tick: the
   stretch from `start` to `time`, both in milliseconds. The chart shades the last one. An area
   of `Kind: robot.KindMark` is drawn as a lane at the foot of the prices: a stripe as long as
   its stretch with its title (the History of a scheme tells the stretch it keeps so).
   A band is two lines, one of them names the other: `robot.Plot{Key: "upper", ..., Fill:
   "lower"}`. The chart fills the space between them along the whole chart; a robot with a band
   and an area has its area as the stretch of the band in another color, not as a shaded
   stretch.
8. Tell what the robot waits for before its first trade: `settings.Status.Wait("its window to
   fill")`, the text goes on "Waits for"; `Wait("")` when it waits for nothing. Call it only when
   the text changes. The strip of the robot shows it while the robot has not traded.

The emulator keeps the last 4096 points of a line as they came and a thinned history (131072
points at most), breaks the line where the robot was stopped and gives the lines with the last
spectrum to the window through `GET /api/desk/terminals/{id}/plots?epoch=&after=`. The pictures
of a robot (spectrum, curve, area) show its last state and do not follow the screen: a zoom or
a scroll of the prices leaves them as they are. The emulator keeps the spectra of the past too
(the last 64 and a thinned history of 1024, `GET /api/desk/terminals/{id}/spectra?at=<ms>`); the
chart does not ask for them now. The switch "Lines of Robots" (chart menu and Settings → Charts)
takes all of them away; the eye of a chip in the legend hides one.

## Check the change

1. `go test ./pkg/robots/... ./pkg/desk/`
2. `node scripts/deskcheck.js` plays every robot on the real server with synthetic ticks, checks
   states, journal errors and lines and shoots the chart (see `docs/stands.md`).
3. `make run`, then Terminals → Add Terminal… → Terminal emulator: choose the test data and the
   speed, then Robots → Attach Robot….
4. Watch the page of the robot (balance and equity of the run, profit, trades, log), the tabs
   Positions, History and Journal, and the deals on the chart of the emulator ("Chart to the
   Side" on the robot page): entries, exits linked to them, stop losses.
5. Live: in the demo mode MT5 Main and MT5 Hedge are demo terminals of the server; they make
   their own ticks by the clock, and a robot attached there trades on them as on a real one.

## Good to know

- An emulator account is netting by default: one position per symbol. A manual order on the
  symbol of a robot changes the position of the robot. Use another symbol or switch hedging on.
- A stop loss is filled at the first price beyond it. A spike in the test data closes the
  position at the price of the spike, as a real server does on a gap.
- The replay is exact: the same data and inputs give the same deals after every restart.
- The replay stops when the money is over: the server refused an order of a robot with "Not
  enough money", or the equity is gone. The terminal is paused, `Snapshot.Halt` holds the reason
  (the strip shows "No money", the chart a red line at that moment and the error of the robot at
  its time). "Start" plays on to the next refusal. An order sent by hand ends nothing.
- "Restart" drops the journal with the account: the chart shows the errors of the current replay
  only.
- A terminal keeps its state over a restart of metabox. `replay.toml` next to `terminals.toml`
  holds how many ticks every terminal has played and what was done to it on the way (robots
  attached, removed, started, stopped, manual trades). After a start the terminal plays its data
  again up to that tick at full speed (state `restoring`) and goes on from there: the account,
  the deals and the robots come out as they were. The file is written every few seconds and
  when metabox closes.
- A robot on the chart. The button "Robot" in the toolbar of a chart attaches a robot to it; a
  strip under the toolbar then shows the robot: the buttons to stop and start it and to change
  its inputs on the left, then its name, state and profit. The inputs are not written in the
  strip: they are in the hint of the Inputs button. Balance and equity stand in the line of the
  replay buttons.
- A robot on a chart of test data runs on the bench of that chart: a terminal emulator that
  replays this symbol alone (1000 USD, leverage 1:500, made by the first "Robot" click). "Start
  From Here" and a click on the chart set the moment the replay starts from (`Settings.Start`,
  milliseconds; the account starts anew), "Start" feeds the ticks to the robot from there. The
  chart shows the start, the place of the replay and the deals.
- Breakpoints. The circle on the strip of a test data chart switches the mode on: every click
  on the chart sets a breakpoint, a click on one takes it away (`Settings.Breaks`, `PUT
  /api/desk/terminals/{id}/breaks`). The replay stops before the first tick at or after a
  breakpoint (`Snapshot.Break`, pill "Breakpoint"). "Step" plays one tick and pauses (`POST
  .../step?ticks=N`, Shift: 10 ticks), "Start" plays on to the next breakpoint. Breakpoints are
  kept with the terminal and survive a restart of the replay and of metabox.
- Debugging by hand. A step is shown at once: the chart and the lines of the robots do not wait
  for the next poll (`desk` event `urgent`). A replay that stands at a new place (a step, a
  breakpoint, a pause) is brought into the window of its chart when it is out of it. A
  breakpoint and the Start mark have a handle at the foot of their line: it is dragged to
  another moment, and under the pointer it shows a bar with its time and a button that takes
  the mark away.
- Ticks of the past. A robot may ask the terminal for them: `CopyTicks(symbol, &ticks, flags,
  from, count)` gives the last `count` ticks (`from` 0) or the first `count` ticks since `from`
  (milliseconds), `CopyTicksRange(symbol, &ticks, flags, from, to)` the ticks of a span. The
  slice is filled anew and its memory is used again; the result is the number of ticks, -1 on an
  error (`GetLastError`). An emulator answers with the test data before the place of the replay
  and never with a tick it has not played yet; a candle of test data is four ticks there too.
  Rates (`CopyRates` and the like) are not there yet.
- Of the robots in the library of the window only MA Cross and Minimax run on the server; the
  others are a demo of the window.
