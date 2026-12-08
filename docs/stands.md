# Stands

A stand is a saved check, reproduction or measurement in `scripts/stands/`. The rules for stands
are in `AGENTS.md` ("Stands").

## The stands

- `scripts/stands/uishots.js`: every screen of the UI with a mocked API, scenes in
  `scripts/stands/uishots/scenes.js`, mocks in `scripts/stands/uishots/mock.js`, `make shots`.
  It shoots into `/tmp/metabox-ui/shots` and builds a gallery there (`index.html`). Shoot a set
  before the change with `--tag before`; keys 1-9 in the gallery switch between the sets.
  `node scripts/stands/uishots.js <filter>` shoots some scenes, `--serve` opens the UI with
  mocked data.
- `scripts/stands/deskcheck.js`: robots, replay and chart on the real server, `make deskcheck`
  (below).
- `scripts/stands/uiaudit.js`: prints the heights, paddings, radii and font sizes of the controls.
- `scripts/stands/dragcheck.js`: drag of the window by its title bar (X11, xdotool, Electron).
- `scripts/stands/windowcheck.js`: windows of dock groups: tear-off, docking, restore (X11, xdotool,
  Electron).
- `scripts/stands/textmenucheck.js`: the menu of text in the Electron window with the clipboard
  of the system: a field of the main window, of the window of a dialog and of the window of a
  dock group (cut, copy, paste, undo, redo, delete, select all), selected text, text that is only
  read (X11, Electron; `--shots DIR`).
- `scripts/stands/udpcheck`: `metabox_udp.dll` under Wine, `make udpcheck`. It builds the C expert
  of the stand (`expert/expert.c`, MinGW-w64), which loads the library from its own folder as the
  connector does, and pings it every 50 ms over UDP. It prints the round trips of an idle expert
  (median must be at most 10 ms) and checks that an expert waiting in a long exchange answers and
  tells its time in the event, that an idle one tells none, that a silent one (no event for its
  silence) and a closed link do not answer, and that a late answer is dropped. Work folder
  `/tmp/metabox-udpcheck`; `-dll`, `-silence`, `-idle`, `-period` change the run.
- `scripts/stands/dbfilter`: the filters of the database, `make dbfilter`. It writes every file
  of `DBFILTER` (ticks or candles of any import format, e.g. MetaTrader 5 `tkc` and `hcc`; no
  file: synthetic EURUSD ticks, `-ticks`) into a database of format 5 and of the current
  format with every filter, for every codec of `-codecs` (`s2:fastest,s2:better,zstd:fastest,
  zstd:default`; `all` takes every level of S2 and Zstandard). It prints the ratio, the size on
  disk, the write and the read speed (median of `-passes`, warm page cache) and how much smaller
  and faster each filter is than format 5; every record is read back and compared (`ok` /
  `FAIL`). Work folder `/tmp/metabox-dbfilter`, emptied after each run unless `-keep`; `-page`
  sets the page size.
- `scripts/stands/importmem`: the memory of an import, `make importmem`. It writes `-files`
  synthetic HistData tick files (`-ticks` each) for `-symbols` symbols (1 to 28), imports them
  `-rounds` times into a catalog with the default database settings (`-compression`, `-level`
  change the codec), then `-readers` goroutines read the databases `-reads` times, as open charts
  do. `-memory` sets the limit of the shared pool of the databases in MB (0: `databaseMemory`).
  It prints the memory of the process at every step (peak, end, after `-idle`, after a garbage
  collection, after Go gives memory back, after the databases are closed): threads, RSS,
  anonymous and file pages, what Go holds and uses, what malloc holds, and what the pool holds.
  Set `GOMAXPROCS` to the cores of the computer to check (`IMPORTMEM="..."` passes options).
  `-heap FILE` writes the heap profile after the reads (`go tool pprof -top FILE`). Work folder
  `/tmp/metabox-importmem`.
- `scripts/stands/codecs`: codecs for the pages of the database, `make codecs`. It cuts every
  file of `CODECBENCH` (ticks or candles of any import format; no file: synthetic ticks) into
  pages of the database (`-page`), takes `-limit` MB of them spread over the file, applies every
  filter of `-filters` (`none`, `f1`, `f2` of go-series; hypotheses: `s1` is `f1` with zigzag
  deltas in byte planes, `d1` is `s1` over prices as whole numbers of their decimal step, `d2` is
  `d1` without byte planes) and packs every page with the Go codecs of `-go` (S2 and Zstandard of
  klauspost; `zstd-c19`, `zstd-c22`: frames of the `zstd` program read in Go; LZ4, Brotli,
  Deflate, LZMA) and with the C codecs of lzbench (`-c`: UCL NRV2B/2D/2E, LZ4HC, Lizard, zstd up
  to 22, xz, OpenZL and others; `make lzbench` builds it into `../metabox-build/lzbench`). One
  table per file, sorted by decompression speed: ratio, compression and decompression speed, read
  speed with the filter, `*` on the front (no row packs smaller and unpacks faster). Every page
  is unpacked and compared (`ok` / `FAIL`). Report: `/tmp/metabox-codecs/report.md`.
- `scripts/stands/filters`: short waves taken out of the price, `make filters`. It reads the
  ticks of a file (any import format; `FILTERS` holds the options and the file, by default the
  newest `../metabox-build/inspect/EURUSD/*.tkc`; no file: a synthetic random walk, `-ticks`),
  lays the bid on an even grid (`-samples` points in 24 hours) and takes the waves shorter than
  `-period` (5m) out by a Fourier transform of a window of 24 hours: a gain that shifts no
  phase, smooth (Butterworth of order 2 forth and back) or sharp (harmonics dropped). The line
  of the window that ends at a moment of "now" (`-moments` of them on `-day`) is compared with
  the line known afterwards, 0 to 3 periods back from the moment, and so are filters of the past
  only (EMA, Butterworth 2, the line of Brown): error in parts of the noise taken away, lag in
  seconds. It checks that the inverse transform gives the grid back, that the line has no lag
  inside the window, that the last point is no better than the price (no future leaks into
  it), that the smooth cut has settled a period back and that Butterworth is late as theory
  says (`ok` / `FAIL`). The last part compares the last point, all a robot has in real time, of
  14 filters: the window of 24 hours (smooth, sharp, continued past its edge by the last price
  held or by its mirror image; its last point at every point of the grid comes from a sliding
  transform, checked against the windows) and filters of the past only set to one cut (EMA,
  SMA, WMA, Gauss, Butterworth 2 and 4, the line of Brown, TEMA, Hull, the end of a fitted
  line). For each: error now, lag, the short waves left in the line, and a chart of the price,
  the line known afterwards and the last points. It checks that the last price held gives the
  best last point (0.71 of the noise for a random walk). The part after it cuts more: the last
  point of the window (smooth cut, and with the last price held) at longer cut periods
  (`-cuts`, by default 3 and 12 cut periods: 15m and 1h), each against its own line known
  afterwards: noise taken away, error now in parts of it and in points, lag in seconds and in
  percent of the cut period, short waves left; one chart with all the cut periods and a chart
  for each. It checks that a longer cut period makes the last point later. Report with charts
  (hover for values): `report.html` in
  `../metabox-build/filters`, printed as a `file://` link that a terminal opens by a click; the
  charts lie around the strongest move of the day or around the time `-at` (15:04).
- The Go tests and benchmarks: `make test`, `make stress`, `make profile`.
- `make textwidth`: no line of a Markdown file is longer than 100 characters.

## Check stand of the robots

`scripts/stands/deskcheck.js` is the repeatable check of robots on the real server; run it after
every change of a robot, of `pkg/desk`, of `/api/desk` or of the robot lines on the chart,
before reporting the change.

- Build first: `go build -o /tmp/metabox ./cmd/metabox` (needs `pkg/gui/icon.png`), then
  `node scripts/stands/deskcheck.js --binary /tmp/metabox`. On the computer of the user
  `make deskcheck` does both. Playwright is found as in `scripts/stands/uishots.js`.
- It starts the server on its own port (8820, `--address` of `metabox --serve`) with its own
  config folder under `/tmp/metabox-deskcheck` (`--work`), so a running metabox and the data of
  the user are not touched. Nothing is written into the source tree.
- It imports synthetic ranging ticks of EURUSD (`--ticks`, or a MetaTrader 5 tick file with
  `--file`, `--symbol`), makes an emulator of that one symbol, attaches every robot of the
  catalog (`--robots minimax,ma-cross`; a name twice gives two instances; `--input
  minimax.lots=0.01`), plays the data at full speed and prints one line per check:
  the replay ended, every tick was played, every robot is still running, no errors in the
  journal, every line has points in the order of time inside the replay, a price line stays
  near the prices and has no jumps, a spectrum has levels, a picked period inside it and the
  time its window covers, the spectra of the start, the middle and the end of the replay are
  of those moments. Then it opens the chart of the test data in headless Chromium and checks
  that every group of lines is on it, that a zoom of the prices leaves the pictures of the
  panes point for point where they were, that the shaded window of the robot ends at its last
  tick, that the switch "Lines of Robots" takes the lines away and brings them back, and that
  the page logs no errors. The pane of a robot shows its last state, not the moment at the
  right edge of the screen.
- At the end it asks for the demo terminals (`POST /api/desk/demo`) and checks that both play
  by the clock, that their robots run, that a chart reads a day of their ticks and that a
  manual order is executed.
- It also prints one line `start <robot>: ...` per robot: how long after its first tick the
  robot drew its line, when its first deal came, how many trades it made and what it still
  waits for. This is the answer to "why does the robot not trade at once": run the stand with
  the inputs of the user (`--input minimax.depth=20 --input minimax.history=0`), do not write a
  script for it.
- Read the output: `ok` / `FAIL` per check, exit code 0 / 1 (2: the stand could not run, see
  `server.log` in the work folder). Look at `shots/chart.png`, `shots/chart-zoom.png` and
  `shots/chart-lines-off.png` in the work folder before reporting: the lines must follow the
  prices and end at the place of the replay.
- `--keep` leaves the server running for a look by hand or with Playwright; kill the printed pid
  afterwards. `--no-shots` skips the browser.
- A new robot needs no change of the stand. A new kind of thing a robot gives to the window
  gets its check in `run` or `shoot` of the script in the same change. The static look of the
  lines (two robots on one chart, the switch off) is in the scenes `chart-test-robots-two`,
  `chart-test-robot-lines-off` of `scripts/stands/uishots/scenes.js`.
- `docs/robots.md` tells how to change MA Cross and how to add a robot; keep it short and current.
