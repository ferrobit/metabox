# Robots: how to change MA Cross or add your own

A robot is a Go file in `pkg/robots` or a package of its own in `pkg/robots/<name>`. It trades only through the MetaTrader 5 API (`mt5.API`),
so the same code runs on a terminal emulator and on a real terminal.

## Where things are

| What | Where |
|---|---|
| The robot MA Cross | `pkg/robots/macross.go` |
| The robot Minimax | `pkg/robots/minimax` |
| List of robots (`registry`) | `pkg/robots/robots.go` |
| `Program`, `Settings`, `Journal`, `Chart`, `Line`, `Plot` (aliases in `pkg/robots/types.go`) | `pkg/robots/robot` |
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
   `ticks` 0, the close of a bar of the timeframe; `add` keeps the last `window` samples.
2. Every `refit` samples `fit` computes the Fourier spectrum of the window, the same as the chart
   indicator FT (`Spectrum.Compute`), and finds its first dip from the long waves (`FirstDip`).
3. The period of the dip becomes the cut-off of the low-pass filter of the chosen family and
   order (`Filter.Design`: Bessel, Butterworth or Chebyshev 0.5 dB).
4. The filter runs forward only (`Filter.Step`): a live robot cannot look ahead, so the line lags.
   The chart runs the same sections forward and backward and has no lag.
5. The filtered line turns up: buy 1 lot; turns down: sell. The opposite turn closes the position,
   the stop loss closes it earlier. A refit that replaces the filter is not a turn by itself.

Minimax draws what it looks at. Over the prices: the filtered price (green while it rises, red
while it falls: a change of the color is a signal). In a pane: the Fourier spectrum it computed
at the last refit, in dB, long waves on the left, with a dashed line and a label at the period it
took for the filter.

Attach Robot… takes the filter, the order and the waves of the FT indicator saved with the charts.
1 lot of EURUSD needs about 220 USD of margin at 1:500: with a balance of 1000 USD use a leverage
of 1:200 or more.

## Change the numbers (no code)

Periods, volume, stop loss, take profit and trailing stop are inputs. Set them in the window:
Robots → Attach Robot… → [Inputs]. The defaults are in `maCrossProgram.Inputs`.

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
   with `Set(time, levels, top, window, picked)`: the amplitudes at frequencies from 1 to `top`
   waves per window on a log scale, the length of the window in samples and the period the robot
   picked (0: none). The pane shows the last one, like the chart indicator FT, and marks the
   picked period.

The emulator keeps the last 4096 points of a line as they came and a thinned history (131072
points at most), breaks the line where the robot was stopped, keeps the last spectrum and gives
all of it to the window
through `GET /api/desk/terminals/{id}/plots?epoch=&after=`. The switch "Lines of Robots" (chart
menu and Settings → Charts) takes all of them away; the eye of a chip in the legend hides one.

## Check the change

1. `go test ./pkg/robots/... ./pkg/desk/`
2. `node scripts/deskcheck.js` plays every robot on the real server with synthetic ticks, checks
   states, journal errors and lines and shoots the chart (see AGENTS.md, "Check stand of the
   robots").
3. `make run`, then Terminals → Add Terminal… → Terminal emulator: choose the test data and the
   speed, then Robots → Attach Robot….
4. Watch the page of the robot (balance and equity of the run, profit, trades, log), the tabs
   Positions, History and Journal, and the deals on the chart of the emulator ("Chart to the
   Side" on the robot page): entries, exits linked to them, stop losses.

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
  strip under the toolbar then shows the robot, its main inputs, profit, balance and equity,
  with buttons to stop and start it.
- A robot on a chart of test data runs on the bench of that chart: a terminal emulator that
  replays this symbol alone (1000 USD, leverage 1:500, made by the first "Robot" click). "Start
  From Here" and a click on the chart set the moment the replay starts from (`Settings.Start`,
  milliseconds; the account starts anew), "Start" feeds the ticks to the robot from there. The
  chart shows the start, the place of the replay and the deals.
- Of the robots in the library of the window only MA Cross and Minimax run on the server; the
  others are a demo of the window.
