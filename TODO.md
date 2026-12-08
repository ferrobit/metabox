# metabox TODO

## Work queue

The running plan of the current work: every request and every remark found
on the way goes here first. Done items stay until the next commit, then
move to the sections below.

### Now: stand of the filters of short waves (2026-12-08)

Asked (2026-12-08 17:00-17:03 UTC): how to cut the high frequencies so that the low ones left do
not lag; charts of the difference on real data; a stand with data on the computer of the user.

- [x] Stand `scripts/stands/filters` (`make filters`): Fourier window of 24 hours with a smooth
      and a sharp cut, error at the right edge by the distance from "now", EMA, Butterworth 2
      and the line of Brown of the past only, 5 checks, report with 5 charts in
      `../metabox-build/filters/report.html`. Options `-day`, `-at`, `-period`, `-samples`,
      `-moments`; `docs/stands.md`.
- [x] In the cloud on EURUSD 202612.tkc (4 days, 874 000 ticks): 5 checks ok in 8 s; the last
      point is 0.92 of the noise taken away, 0.16 a quarter of the period back, 0.01 a period
      back; EMA 0.96, Butterworth 1.46 (late by 71 s), Brown 1.05.
- [x] `make filters` on the computer of the user: 5 checks ok in 1.5 s, the same numbers as
      in the cloud (commit 92159b7).
- [x] Asked (17:23 UTC): the stand prints the report as a link (`report: file:///...`) that a
      terminal opens by a click.
- [x] Asked (17:30 UTC): only the last point matters (a robot has nothing else); at the foot
      of the report the same chart for different filters. Done: 14 filters (window of 24 hours:
      smooth, sharp, last price held, mirror; past only: EMA, SMA, WMA, Gauss, Butterworth 2
      and 4, Brown, TEMA, Hull, line fit), for each the error now, the lag, the short waves
      left and a chart; the last point of every window by a sliding transform; 7 checks.
- [x] In the cloud on EURUSD 4 December: the last point of the Fourier window is half the
      price, half an average of the past, plus a trace of the other end of the window: error
      0.82, lag 18 s, 0.67 of the short waves left. The last price held past the edge: 0.69
      (theory for a random walk 0.71, the least a filter of the past can have), 18 s, 0.60.
      EMA 0.96, 43 s, 0.42; Butterworth 2: 1.46, 71 s, 0.33.
- [x] Asked (18:00 UTC): how the Fourier line behaves when more is cut (a lower cut
      frequency), on the chart and in numbers. Done: option `-cuts` (default 3 and 12 cut
      periods), table, one chart with all the cut periods and a chart for each, 8 checks. EURUSD
      4 December, the last price held: 5 min 0.69 of the noise (4.7 points), late by 18 s; 15
      min 0.73 (8.1 points), 57 s; 1 h 0.72 (18.0 points), 237 s. The lag is 6-7% of the cut
      period, the error stays 0.7 of the noise taken away, the noise grows as the square root
      of the cut period.
- Remark: Wavelet `Waves` "auto" (pi * Cycles * ln of the ratio of the periods) is too sparse
  for Restore: a wave comes back 0.80-1.55 of itself near the shortest period, rms 28% (1-3
  shortest periods), 14% (3-10), 5% above. Twice the waves: 7%, 3%, 0.9%. Waits for the user.
- Remark: `chart.Curve` `Points` "auto" is 1024 (the capacity of History): a step of 0.59 s
  for 10 minutes, 1.17 s for 20; waves shorter than two steps are not drawn.
- Remark: a block of an FFT low-pass over a long History (a day) does not exist: the Fourier
  block has at most 1024 waves. Waits for the user.

### Now: days and weeks in the fields of time (2026-12-08)

Asked (2026-12-08 12:28 UTC): the fields of time of schemes (`Span` of History and the others)
take days and weeks besides s, m and h; no months (their days differ). 12:41 UTC: a control or
a class of its own for time.

- [x] Go: `quote.ParsePeriod` (own parser: ns, us, ms, s, m, h, d, w; spaces between parts)
      and `Period.MarshalText` (largest units first: `1w2d`, `1h5s`) instead of
      `time.ParseDuration`; configurations, `.msh` files, defaults and limits go through it.
- [x] Web: `parsePeriod`, `formatPeriodText`, `checkPeriod`, `formatPeriodShort` in `app.js`,
      the same results as Go (60 texts compared); the control `periodInput` in `dialogs.js`
      (red with the reason, writes the text back as the server keeps it); Configure Block and
      the edit in place use them; the inspector shows spans in days and weeks.
- [x] Tests `TestParsePeriod_*`, `TestPeriod_MarshalText`, `TestAutoPeriod_Values`,
      `TestHistory_Run`; scene `scheme-conf-days`; stand 531 scenes clean.
- [ ] `make test` on the computer of the user.
- Remark: `parseDuration` of `chart.js` (window `Custom` of the spectrum) stays its own lenient
  parser: it takes timeframe names and months (the window `MN1`).

### Now: an error in the card of a scheme on a chart (2026-12-08)

Asked (2026-12-08 12:40 UTC): "Window error: TypeError: Cannot read properties of undefined
(reading 'length') at TimeGaps.below ... at robotCurve ... at openIndicatorPopover" when the chip
of a scheme robot is clicked on its chart.

- [x] Cause: the card computes the indicator on an empty source to learn whether a line is
      colored by its direction; that source had no `time`, and `robotCurve` (a restored price
      over the prices) reads the times before it looks at the count.
- [x] `emptySource()` in `chart.js` has every field of the source of a chart; the card uses it.
- [x] Scene `chart-test-wavelet-overlay-card`: clicks the chip `wavelet-filter` and checks that
      every indicator and robot computes on an empty source; a page error before the fix, none
      after.
- [ ] Not checked: the real program on the computer of the user.

### Now: `make up` stops, makes and starts MetaBox (2026-12-08)

Asked (2026-12-08 12:33 UTC): `make up` stops the running MetaBox, does what `make` does (build,
commit, push) and then starts MetaBox like `make run`; documented where the targets are.

- [x] Target `up` in `scripts/makefile.mk`: `stop`, `make all`, `start` like `run`; a failed step
      of `make` leaves MetaBox stopped.
- [x] `docs/build.md` (Targets, Build folder) and `README.md` (Build).
- [x] Checked on a copy of the rules with a fake `all` and a fake metabox: start, restart over a
      running one, failed `make`.
- [ ] Not checked: `make up` on the computer of the user with the real MetaBox.

### Now: downloads start while the list of archives is read (2026-12-08)

Asked (2026-12-08 11:32 UTC): in Import from Web the list of files is prepared by a thread of
its own and the downloads go at the same time, so the list never holds the downloads back.

- [x] `pkg/catalog`: the list is a producer thread (`downloadRun.list`) that hands every archive
      to a growing queue (`archiveQueue`); the threads download from it at once, the import keeps
      the order symbol, then date; slots, queue, retries and stop on error stay as they were.
- [x] `download.StreamSource`: HistData hands over the archives of a year as soon as its page is
      read (years from the oldest); `Archives` uses the same walk. An archive out of date order
      is an error of its symbol.
- [x] A streamed symbol reads its coverage first and closes its database (`downloadRun.freeze`):
      the import may write it while the list goes on. Duplicate symbols of a request dropped.
- [x] Status `listing`; the dialog shows `listing <symbol>…` under Archives and the symbol in the
      line of the state. Tests `TestStartDownload_Listing`, `TestSource_Stream`.
- [ ] Not checked: a real download on the computer of the user.
- [x] Found on the way, fixed 12:28 UTC: a data race in `TestSource_Fetch` of Dukascopy (`-race`):
      the test changed the fake feed while a request of the previous fetch was served; now under
      its mutex (`fakeFeed.update`).

### Now: history and autocomplete of every field (2026-12-08)

Asked (2026-12-08 08:20 UTC): every dialog keeps the state of its controls; a plain field keeps a
history of its last values (5 by default, a setting), a click lists them, typing completes from
them. 08:23 UTC: not only dialogs, every control where something is typed (settings, schemes).

- [x] `fields.js`: the history of every text field of every window (dialogs, Settings, views,
      schemes, popovers): the list under the field, narrowed while typing, keys, a datalist
      shown under the history.
- [x] Dialogs open with the values they were closed with (`fields.restore`, `fields.keep`); a
      value taken from what the dialog is opened for stays; `remember: false` for Settings and
      the dialogs that edit a terminal, a provider, the inputs of a robot, a block.
- [x] Settings → Interface → Fields: Field History (Off to 20, 5), Remember Dialog Values,
      Clear History; defaults `interface.fieldHistory`, `interface.dialogMemory`.
- [x] Scenes `fields-*`, `settings-interface-fields`; all 530 scenes of uishots pass.
- [ ] Not checked: the list in the windows of dialogs of Electron and in WebKitGTK.
- [ ] Controls built after a dialog opened (the inputs of another robot picked by hand) get no
      value back the next time.
- [ ] A `textarea` has no list of values (its values have many lines).

### Now: Binance, Bybit and OKX in Import from Web (2026-12-08)

Asked (2026-12-08 07:53 UTC): which providers publish free tick data on their sites, which of
them rank first, save the list, build the import from the site of the first one. 08:03 UTC:
"build the first".

- [x] Ranking in `docs/data-sources.md`: Binance first (free, no account, the largest crypto
      exchange), then Bybit, OKX, Kraken, Tardis, Axiory, FXCM; TrueFX needs a free account.
- [x] `binance.Source` (`providers/binance/download.go`): trades and one-minute klines of the
      spot symbols of `data.binance.vision`; symbols and months from the listing of its S3
      bucket; a month without a file of its own is packed from the files of its days. Tests
      `TestSource_Archives`, `_Fetch`, `_Info`, `_Symbols` (coverage 95%).
- [x] Live on the computer of the user: 3776 symbols, BTCUSDT candles of 2026 imported (12
      archives, 491 040 candles, 0 errors, 169 s); commits 6526666, 01d257b (test of the list).
- [x] 08:25 UTC "add the next one": Bybit. `bybit.Source` (`providers/bybit/download.go`,
      `download.PartsSource`): trades of the derivatives of `public.bybit.com/trading/`, a
      `csv.gz` a day; the workers fetch the days of a month into temporary files, the days are
      unpacked into one zip archive. Tests `TestSource_*` (coverage 95%).
- [x] Live: 1315 symbols; POLYXUSDT 2026-11 packed (30 days, 4.4 MB, 16 s); MCDUSDT of 2026
      imported (5 archives, 362 165 ticks, 0 errors, 35 s); commit 155d520.
- [x] Through the proxy of the user HTTP/2 put all 8 workers on one connection (about twice as slow
      for big files): `bybit.NewClient` speaks HTTP/1.1, a connection a worker. Test
      `TestNewClient`.
- [x] 4444a55 broke the client (the clone of the default transport still offered h2 in TLS):
      fixed in ecdc4fb, `TestNewClient` keeps the TLS settings of the client.
- [x] OKX: trades and 1m candles of spot and swaps; monthly archives, the last months packed
      from days (UTC+8).
- [x] Forex sources checked (docs/data-sources.md, Forex); next for forex: TrueFX (login) or FXCM
      M1 (bid and ask).
- [ ] Next: Kraken; days of a Binance month in parallel (now about 2 s a day, one after
      another).

### Now: every list in alphabetical order (2026-12-08)

Asked (2026-12-08 16:50 UTC): providers and file formats in alphabetical order, every other list
too; Supported Import Formats with the formats of one provider together; a copy of a scheme is
"Copy of <name>"; the robots of the Add Robot dialog by name, in groups. 16:56 UTC: the sections
of toolbars and panels keep their order.

- [x] Browser: `sortByName` / `compareNames` (`app.js`); providers of the test data tree and of
      the dialogs by the name people read, the provider catalog (`desk.js`), Market Watch and
      Terminals, terminals of Settings, attached robots, the robot library, My Schemes,
      Standard and Test schemes, themes.
- [x] Supported Import Formats: a caption per provider (its name of the catalog), the formats of
      a provider together, by title.
- [x] Add Robot (and the robot library): groups Robots, My Schemes, Standard Schemes, Test
      Schemes, Demo; names in alphabetical order. Server: `Program.Group`, `robots.Catalog`
      sorted by group and name. Tests `TestCatalog_Programs`, `TestCatalog_Schemes`.
- [x] Server: `/api/import/formats` by provider and title, `/api/import/web` sources by title.
- [x] Copy of a scheme: "Copy of <name>", then "Copy 2 of <name>".
- [x] The symbols of the test run dialog in alphabetical order (missed before).
- [x] uishots: 532 scenes in the cloud, 4 fixed for the new order (57b21d3).
- [x] 17:40 UTC: the blocks of the palette keep the order of their meaning; a copy of a provider
      is "Copy of <name>" too.

### Now: symbols in alphabetical order everywhere (2026-12-08)

Asked (2026-12-08 07:58 UTC): every list of symbols in alphabetical order (import, catalog,
ticks, everywhere); Import from Web imports the symbols in alphabetical order too.

- [x] Server: `catalog.CompareSymbols` (case does not matter; the databases of one symbol stay
      together: the default one, the separate ones by date; ticks, then candles by the length
      of the timeframe). Sorted: the symbols of providers, the symbols of a site, the symbols
      of an Import from Web request (the import goes in this order), the groups of the import
      plan (groups without a symbol last). Test `TestCompareSymbols_Order`.
- [x] Browser: `compareSymbols` / `sortSymbols` in `app.js`, the same order: the test data
      tree, Market Watch, the symbols of the order and robot dialogs, test run and emulator
      sources, the symbols of a site, the symbols of import results, the symbol dictionary.
- [ ] Not changed: the order of the symbols inside a terminal (its first symbol is the symbol
      of a test run).
- [x] Asked (08:18 UTC): the import from disk in the same order, with or without a plan. The
      files of a folder are listed first (`walker.WalkOrdered`), then imported by symbol, the
      files of one symbol by name; an archive keeps its own order and stands at its first symbol
      of the plan (automatic import: the symbol of its name); our own databases go by symbol
      too. Tests `TestWalkOrdered_Names`, `TestStartImport_Order`.
- [x] `TestNewHandler_Web` knows the source `binance`.

### Now: the price restored from wavelets over the window of the wavelet (2026-12-08)

Asked (2026-12-08 06:05 UTC): the restored price of the scheme wavelet, filter, inverse
transform must lie on the main chart over the window the wavelet is shown for (the lane of its
pane), and stand out: thicker, dashed or dotted, whatever reads best.

- [x] Cause: `Restore` of wavelet waves kept its points only for the span of `In`: in
      `wavelet-filter.msh` the History keeps 1 min, the lane of the pane Waves is 10 min (the
      longest wave), so the curve was a short piece at the right edge. And the curve over the
      prices was a thin dashed line under the price, in the color of the ask (#ff8a65 against
      #f48771): it was not seen at all.
- [x] `Restore.follow` keeps the points for the longest wave too (`reach`), the room doubles
      while its oldest point is needed (at most 2^20). Tests `TestRestore_Stretch` and the
      sample check in `TestParseScheme_Samples` (curve and spectrum both 600 000 ms; 60 000
      before the change).
- [x] Look: 5 variants shot (thin dashed, thick, dashed, dotted, line with a pale stroke under
      it); built the last one: solid 2 px over the price, stroke 9 px under it. The color moves
      on from the colors of the bid, the ask and the middle (`elementColor`). Rule in
      `docs/ui-guidelines.md`.
- [x] Stand: mock robot `wavelet-filter`, scenes `chart-test-wavelet-overlay` (`-light`,
      `-linked`), check `curveOverLane` (the curve lies over the lane of the pane within a pixel,
      in the look of a restored price). Full stand: 518 scenes, `keys-debug` failed once (known,
      passes alone).
- [ ] Not checked: the real program with live ticks on the computer of the user; a scheme of the
      user saved before 2026-12-03 still draws its restored price in the pane (the old sample
      linked the Curve to the Pane).

### Now: parallel download in Import from Web (2026-12-08)

Asked (2026-12-08 05:35-05:53 UTC): a checkbox `Parallel download` with the number of threads
(on, 8, 1 to 16); ticks and candles only when there are any; the counters as tiles, not one long
line; the list of symbols never squeezed by texts or errors; the database written in date order;
a table of the downloads as in pacman; the average speed. 06:56: this goes before the memory.

- [x] Server: `DownloadRequest.Threads` (1 to 16): archives are downloaded ahead of the import
      and imported in the order of the list (symbol, then date). A site that builds an archive
      from many files (Dukascopy, `download.PartsSource`) gets all threads for one archive.
      Status: `threads`, `active` (archive, bytes, size, speed) in the order of the import,
      `speed` (average over the time when something was downloaded).
- [x] Exness against HistData: an archive is complete only when the site made it (the newest
      time of its files) a day (`CompleteDelay`) after its period; Exness updates the running
      month every day, so an earlier copy is downloaded again.
- [x] Dialog: `Parallel download` and threads (`import.parallel`, `import.threads` in
      `defaults.json`), a hint for Dukascopy; tiles instead of the line (Archives, Downloaded,
      Speed, Ticks, Candles, Failed, No archive; the import from disk: Files, Read, Ticks,
      Candles, Skipped, Failed, Symbols); the state in the head of the group; the pacman table;
      the list of symbols at least 240 px high; no empty error list; the log line without zero
      counts.
- [x] Tests: `TestStartDownload_Threads` (the order of `active` was the order of the start, so
      the test failed now and then); stand scenes `dialog-web-serial`, `dialog-web-threads`,
      `dialog-web-parts`; 26 scenes of the dialog, 0 problems.
- [x] 07:13-07:14 UTC: the table keeps a row for every thread (free rows too) and does not
      shrink: a downloaded archive keeps its row until the next one needs it, the rows below
      move up, the new one comes at the bottom; the state of every archive (downloading, waits
      for import, importing, imported, failed, no archive). With 8 threads only 3 downloaded:
      a downloaded archive held its thread until its import was over, and the import is slower.
      Now a thread takes the next archive at once; tile Queue. Test `TestStartDownload_Queue`.
- [x] 07:52 UTC: as many archives may wait for the import as are downloaded at once, so at most
      twice as many archives as threads (no setting of its own; `downloadQueue` 64 removed).
- [ ] Not checked: a real download on the computer of the user.
- [ ] Offer: import of different symbols at once (each symbol has its own database).
- [x] 08:17 UTC: `retries` next to the threads (default 3, 0 to 10) and the checkbox `Stop the
      import on a download error` (on, user 08:22): `DownloadRequest.Retries`, `StopOnError`;
      the rule "3 failures in a row stop the job" is gone. The table shows `retry N of M`. Every
      tile of the dialog is there from the start and the tiles fill the width (`auto-fit`).

### Now: memory that the program does not give back (2026-12-08)

Asked (2026-12-08 05:52 UTC): after an import of several files MetaBox holds 18.5 GB and keeps
it; 10 GB right after the start with many databases, 98 MB without them; it can kill the system.

- [x] Cause: `RssAnon` 11.3 GB, `RssFile` 26 MB; smaps: 11055 MB `[anon: Go: heap]`, 10 MB of
      malloc. The catalog never closed a database it had opened, and each keeps its unpacked
      files and buffers. (First guess, glibc arenas, was wrong for this number.)
- [x] `pkg/app/malloc_linux.go`: 4 arenas, mmap threshold 32 MiB, trim threshold 16 MiB, set by a
      C constructor; `app.ReleaseMemory` when an import, a download or a benchmark ends.
      Removed again (user 06:50-06:54: no `mallopt`, no `malloc_trim`, "do not interfere with
      the memory manager of the system"): `app.ReleaseMemory` is Go `FreeOSMemory` only.
- [x] Stand `scripts/stands/importmem`, `make importmem`: 2 imports of 6 million ticks and 100
      readers, 20 threads: 504 MB anonymous after the imports before, 16 MB after; 433 MB after
      the databases are closed before, 17 MB after; reading speed the same.
- [x] Catalog: readers are counted; a look at a database closes it at once, a chart's database
      after `databaseIdleSeconds` (60) without reads; a writer waits for the readers.
- [x] go-series: the pools of free and packed buffers stay within the cache and the read-ahead
      (one database after 20 parallel readers: 145 MB of Go heap before, 85 MB after).
- [x] One pool of memory for all databases in go-series (agreed 06:40, again 07:07: "else we eat
      the memory when we work with several databases at once"): `series.SetMemoryLimit`,
      `series.Memory`, `databaseMemory` in `defaults.json` (1 GiB). A database keeps its share
      of the limit, at least two files; free and packed buffers and the packing slots are
      shared. Stand: `make importmem IMPORTMEM="-symbols 8 -memory 128"`.
- [x] 2.7 GB of Go heap after a start with many databases (06:53): the peak that Go keeps; the
      user saw it fall to about 100 MB after a while (07:07). No `/debug/pprof` for now.
- [ ] Not checked: the real program on the computer of the user. Postponed by the user 06:56:
      the parallel download first.

### Now: an error under the pointer of a chart (2026-12-07)

Asked (2026-12-07 08:40 UTC): "Window error: TypeError: Cannot read properties of undefined
(reading 'toFixed') at ChartStudy.updateValues ... at ChartStudy.setHover" comes now and then
when the pointer moves over a chart.

- [x] Cause: a view empties its records when it reads them again (another timeframe or mode,
      Reload, pauses switched) and fills them after the answer of the server. The chart still
      shows the old records; the pointer took its place from them but read the values from the
      empty records of the view (`view.record`, `view.candles`).
- [x] `ChartStudy` keeps the records it was drawn of (`source.data`, `digits`, `timeframe`);
      the values of the legend, the tooltip, the labels of the time axis and the handles read
      only them (`record`, `formatKey`, `timeLabel`). `seriesRecord`, `seriesKey` (app.js) are
      shared with `SymbolView`; `SymbolView.candleLabel` is gone.
- [x] Scene `chart-hover-reload`: holds the request of the H1 candles, moves the pointer over the
      M15 chart, then over the H1 chart; 10 page errors before the fix, none after. Rule:
      `docs/ui-development.md`, section 11.
- [x] 2026-12-08: the scene failed about 1 run in 9 with an empty legend: a redraw while the view
      reloads (the chart changes size, a theme) drew the emptied records. A view that reloads
      keeps its old picture (`SymbolView.reloading`, `ChartStudy.draw`); the scene redraws the
      chart while the H1 candles are held, 20 runs of 20 pass.
- [ ] Not checked: the real program on the computer of the user.

### Now: a wave over the panel a link leads to (2026-12-07)

Asked (2026-12-07 03:24 UTC): a link that brings a panel up (Home, card Terminals, Manage) shows
nothing when the panel is open already; run a wave over the panel so that the eye finds it; the
same for other switches to a panel; two switches in Settings, section Interface.

- [x] `panelWave` (workbench.js): a crest from the side of the press and a frame that fades;
      `showSide`, `showBottom`, `openPage`, `openSymbol` run it. No wave: a click on a tab,
      Ctrl+B, Ctrl+J, a page opened anew, a panel in the group of the press.
- [x] Settings, Interface: "Animate on Panel Activation" (menu, key, activity bar),
      "Animate on Navigation to a Panel" (link in a panel, status bar), a preview with buttons.
- [x] Scenes `main-wave-*` (11) and `settings-interface*` (3); the stand holds the wave with
      `playbackRate` 0 and sets its time later (Chromium does not draw a time set at the start).
- [x] Rules: `docs/ui-guidelines.md` (sections 1 and Motion), `docs/ui-development.md`, AGENTS.md.
- [x] Asked (2026-12-07 03:55 and 03:57 UTC): a third switch, on by default: animate only when
      nothing switched ("a wave on every click is unpleasant"). Built as "Animate Only When
      Nothing Switches" (`waveStill`): a wave only over a panel that was in front already
      (`panelWave.front()` before the call, `panelWave.play(panel, before)`); a panel that comes
      to the front gets none. Scene `main-wave-switched`.
- [ ] Not checked: the WebKitGTK window, a window of a dock group (`panelWave.watch`), the real
      program on the computer of the user.
- [ ] Remark: scenes `keys-debug` ("F5, F10, F11 and F2 must drive the replay") and
      `dialog-about-slim` ("Element is not attached to the DOM") fail now and then, also without
      this change (3 of 6 runs of `keys-debug` on the tree before it).

### Now: codecs that unpack fastest (2026-12-07)

Asked (2026-12-07 01:36 UTC): study codecs for the pages of the database (UCL of UPX, the LZ77
family and others): better ratio with fast decompression; compression time does not matter.
Pages with filters and without, one table sorted by decompression speed, with ratio and
compression speed. Run on the computer of the user (the files are big).

- [x] Stand `scripts/stands/codecs`, `make codecs CODECBENCH="<files>"`; `make lzbench` builds
      lzbench (C codecs) into `../metabox-build/lzbench`.
- [x] Run on USDJPY ticks and EURUSD candles of `../metabox-build/inspect`, table in the reply;
      the report is `lib/go-series/docs/codecs.md`, linked from the README of go-series.
- [x] Choose the codecs for go-series by the table: misa77ec level 13, then misa77 level 6.
- [x] misa77 0.9.0 (C++, MIT) through cgo in `lib/go-series/internal/misa77` (sources frozen in
      `upstream/`); codecs `misa77ec` (levels 11, 12, 13) and `misa77` (1, 3, 5, 6); the default
      codec is misa77ec at `best`; S2 and zstd stay Go (user 2026-12-07 02:39).
- [x] Filters f1 and f2 in C through cgo (`latest/filter.c`), Go without cgo.
- [x] Windows builds name `x86_64-w64-mingw32-g++` (`WINCXX`, `MT5CXX`).
- [x] `make dbfilter` with misa77 on EURUSD 202610.tkc and 2025.hcc (6 min 33 s): misa77ec
      `best` ticks f2 11.92x, read 3.7 GB/s, write 3 MB/s; rows of misa77 in the speed table of
      the README of go-series. The stand skips format 5 for codecs it does not know.
- [x] Filter 2 is the default of ticks (misa77ec `best` 11.92x against 11.12x with f1), user
      2026-12-07 03:40; candles keep filter 1.
- [x] go-series packs full files in parallel (user 03:40): a full file at the end is packed in
      its own goroutine while the next fills, up to `CacheFiles` at once (not more than cores);
      writes into it, eviction, `Sync` and `Free` wait. Cloud, 4 cores, 100 MB of ticks:
      misa77ec `best` 2.0 -> 8.1 MB/s, `fastest` 60 -> 206 MB/s. About 90 MB of memory for
      each file packed at once with misa77ec `best`.
- [x] misa77ec `fastest` is the default level of misa77ec (user 2026-12-07 04:03).
- [x] Built-in settings in one file, `pkg/config/defaults.json` (user 04:04): `config` embeds
      and checks it, the web gets the defaults through the settings API; no copy of a default
      left in `config`, `catalog`, `settings.js` or the tests.
- [x] All defaults in one file, `pkg/defaults/defaults.json` (user 04:49, 04:54): Settings
      (theme, interface, charts, schemes, demo), keys of commands, window size, emulator,
      dialogs (test run, order, import), robot inputs, block configurations. Go reads it
      through `pkg/defaults`, the web through the generated `defaults.js` (`make defaults`).
- [ ] Left in the code (offer): server address, options of the synthetic generator, specs of
      virtual symbols, proxy and remote configs, flags of `mt5run`.
- [ ] Measure an import of real ticks with parallel packing.
- [ ] Offer: tag go-series v0.6.1 (new codecs, format 6 unchanged).

### Now: compression levels of S2 and Zstandard (2026-12-07)

Asked (2026-12-07 01:00 UTC): every level of S2 and Zstandard. The level list under the codec
shows the levels of that codec (fast, normal, slow, as many as it has), in Settings too.

- [x] `go-series` `Levels(compression)`: S2 `fastest`, `better`, `best` (`Encode`,
      `EncodeBetter`, `EncodeBest`); Zstandard `fastest`, `default`, `better`, `best` (about
      zstd levels 1, 3, 7, 11). A level of another codec fails; S2 `default` is `fastest`.
- [x] metabox: `Options().Levels` per codec, `Validate` checks the level of the codec; S2
      `default` of an older `database.toml` loads as `fastest`.
- [x] Settings → Database and the database tab of the import dialog: the level list follows
      the codec, hidden without compression, every codec keeps its level, a line under the
      title tells what the level does. Scenes `settings-database-levels-s2`, `-zstd`,
      `dialog-disk-database-levels`.
- [x] `make dbfilter DBFILTER="-codecs all <files>"`: every level of every codec.
- [ ] Remark: Settings → Database puts "Window error: ResizeObserver loop completed with
      undelivered notifications" into the status bar: the observer of the benchmark chart
      (`settings.js`, `bench.observer`) resizes the chart inside its own callback. Wrapped in
      `requestAnimationFrame` the error is gone (checked in uishots, not changed yet).
- [x] Remark: with filter 1 Zstandard `better` packs ticks worse than `default` (real USDJPY
      6.73x against 7.26x, synthetic 5.93x against 6.26x), candles a little better (8.41x
      against 8.22x). The hint says "not always smaller"; `default` stays the default.
- [x] `make dbfilter -codecs all` on USDJPY 202609/202610.tkc and EURUSD 2025.hcc: `best`
      writes 12-18 times slower in S2 and about 3 times in Zstandard; the hints tell it.

### Now: delta filters of the database, format 6 (2026-12-07)

Asked (2026-12-07 00:01 local): pack the database better. `series.toml` names the data type
and a filter, the header of every packed page tells both; filter 1 = columns of differences
(all times, then all asks, then all bids). 00:01: the old format stays readable. 00:05: filter
2 = a column of time differences, then ask, bid, ask, bid… as differences. 00:07: Settings →
Database: a list of filters for every data type we write. 00:08: a card that shows what the
chosen filter does; a database is created with one type and one filter, both checked on open.

- [x] `go-series` format 6: `type` and `filter` in `series.toml`, a 56-byte page header (magic,
      count, UUID, filter, type), filters 1 and 2 on 8-byte fields; floats are subtracted as
      integers, nothing is lost. Raw pages keep the records as they are.
- [x] Format 5 frozen in `series/v5`, read and written as before; formats before 5 obsolete.
- [x] metabox: `[filters]` of `database.toml` (ticks 1, candles 1), `Database.Create(data,
      recordSize)`, the type checked against the record size on open, filter and type in the
      Info of a symbol (`Filter`, `Format`).
- [x] Settings → Database → Filters: a list for ticks and candles and a card under each: the
      page before and after the filter, the codec of the page, a legend. The same lists in the
      database tab of the import dialog. Scenes `settings-database-filters`,
      `settings-database-filter-key`, `settings-database-filter-off`.
- [x] Stand `make dbfilter DBFILTER="<files>"` (`scripts/stands/dbfilter`): ratio, write and
      read speed of format 5 and of every filter, every record read back and compared.
- [x] Choose the default filters from `make dbfilter` on the real tick and candle files: ticks 1,
      candles 1 kept (2026-12-07 00:46 UTC).
- [ ] Remark: databases made before stay in format 5 without a filter, records added to them
      too. Only new databases get a filter; nothing rewrites an old one in place.

### Now: charts follow the connection of their terminal (2026-12-07)

Asked (2026-12-07 00:16 local): after a restart of the program a chart of a MetaTrader 5
terminal stays "Symbol is not available" though the terminal connects again; only Reload by
hand helps. 00:17: for every open chart; show the state of the connection on the charts.

- [x] Cause: a chart is made before the terminal has told its symbols and never asked again.
- [x] `SymbolView.followLink` (desk event `terminals`, `desk.link`): a chart opened before the
      symbols opens when they come; after a lost connection it reads its history when it has
      none, else the records it missed. Charts and quotes tables, every open one.
- [x] Marks while not connected: the icon and the hint of the tab, the badge `no connection`,
      a pill next to the title of the chart, the reason in words on an empty chart; no trade
      buttons. A chart whose panel is not in the window yet is drawn when it gets there.
- [x] Scenes `chart-metatrader-lost`, `chart-metatrader-waiting` and the check
      `chart-metatrader-back` (four ways to come back, with a start of the program).
- [x] Checked: all 493 scenes, 0 problems.
- [x] Asked 00:40: a nice picture on the chart that waits, 00:41: with animation.
      `ChartStudy.renderWaiting`: the windows of the terminal and of the program, an unplugged
      wire between them, the reason, "loads by itself". The plug reaches for the socket and
      falls back, dashes run along the wire: only with the animation of charts on, never
      with reduced motion. A low chart has the words alone. Checked: 119 scenes of Chart.
- [ ] Not checked: a real MetaTrader 5 terminal (the stand mocks the server).
- [ ] Not measured: the processor load of the moving picture in WebKitGTK.
- [ ] Remark: a chart that has more pages to read (opened from a time by hand) reads nothing
      after a lost connection, as it takes no live ticks either.
- [ ] Remark: a history request that hangs while the connection comes back is not asked
      again; the next tick of the symbol reads it.

### Now: series written as in Go (2026-12-06)

Asked (2026-12-06 22:39 local): write arrays as in Go, `[]Point`, every type of array.

- [x] `synapseShort`: `synapse.Array[quote.Point]` is written `[]Point`, `[]Wave`, `[]Tick`,
      a series of series `[][]Point`: on the links, in the legend, the hints, the palette, the
      inspector, the titles of generic blocks (`Sub[[]Point, Double]`).
- [x] Checked: all 490 scenes.
- [x] The server writes the same: `synapse.TypeName` (no packages, no pointer, `[]Point`) in
      the errors of a link (`input '[]Point' does not take '[]Wave'`), of bounds and of an
      unsupported type. `docs/synapse.md` writes series as `[]Point` too.
- [ ] Remark: the files of schemes and the catalog keep the Go names
      (`math.Add[synapse.Array[quote.Point],quote.Double]`): they are keys. The errors of a
      choice keep the package (`invalid transform.Pass (4)`).

### Now: types beside the links of a scheme (2026-12-06)

Asked (2026-12-06 22:13 local): with the types shown, a type lies right on the lines of a
scheme and looks bad: make footnotes or put it beside.

- [x] `SchemeView.relabel`: the type is a pill beside its link, 6 px off the line: next to the
      output when all types are shown, next to the middle of the link under the mouse.
- [x] No room beside the link (a narrow gap between blocks): the pill stands off the link, up to
      90 px, with a thin leader in the color of the link.
- [x] A pill lies on no link, no block, no other pill, no value of a watched robot; a moved
      block and a value that changed its length place the pills again.
- [x] Checked: 6 new scenes (`scheme-link-types-beside`, `-crowded`, `-large`, `-moved`,
      `scheme-link-type-hover`, `scheme-watch-types`) with the check `schemeLabels`; all 490
      scenes.
- [ ] Remark: a pill never moves along a leader sideways: between two blocks closer than the
      pill is wide the leader may be 50 px long.

### Now: copy from the Output panel (2026-12-06)

Asked (2026-12-06 21:17 local): copy in the context menu of Output; later copy in every place
with text input, as a task of its own.

- [x] Output: Copy (the selected text, Ctrl+C), Copy Line (the line under the mouse), Copy All;
      a line is copied as "time text". The log says only how many lines were copied.
- [x] Checked in headless Chrome: items off without a selection, a line or lines; texts of
      Copy, Copy Line and Copy All in the clipboard.

### Now: the menu of text fields (2026-12-06)

Asked (2026-12-06 21:19 local): every text field of the UI, a read-only one too, gets the usual
context menu: copy, select all, and cut, paste, delete where the text can be edited.

- [x] `menu.js`: a text field (input, textarea, editable element) gets Undo, Redo, Cut, Copy,
      Paste, Delete, Select All with the keys; a field that cannot be changed gets Copy and
      Select All. In the main window, in the windows of dialogs and of dock groups.
- [x] Text that is only read (`pre`, class `text-block`: examples of Import Formats, server
      messages, problems of a scheme file): Copy and Select All. Selected text gets Copy under
      the pointer: in a dialog, and as the first row of the menu of a view (Journal, tables).
- [x] A menu opened inside a modal dialog is a child of the dialog (it was dead and hidden
      there); a menu is drawn above the command palette; a menu taller than its window scrolls.
- [x] The page draws the menu of a field only in the Electron window (it has none). WebKitGTK,
      WebView2 and a browser keep their own menu of a field: there a page may not read the
      clipboard without a question to the user.
- [x] Checked: 8 scenes `menu-text-*`; all 484 scenes; `scripts/stands/textmenucheck.js` in
      Electron 45.6.1 under Xvfb with the clipboard of the system (28 checks).
- [ ] Not checked on Windows (WebView2) and in the WebKitGTK window: only the menu of read text
      is new there. Our menu of a field there needs the clipboard without a question:
      `PermissionRequested` in `gui_windows.c`, `javascript-can-access-clipboard` in `gui.c`.
- [ ] Remark: the menu of Output types its key (`"Ctrl+C"`) instead of `keybindings.format`.
- [ ] Remark: the scene `keys-debug` fails about once in 12 runs in the cloud, without this
      change too (F5, F10, F11, F2 pressed before the replay strip is ready?).

### Now: tick files that failed CRC32, charts of imported MT5 symbols (2026-12-06)

Asked (2026-12-06 19:5x local): the folders `ticks/EURUSD`, `NZDUSD`, `USDJPY` of the terminal
import with 62 of 181 files failed (CRC errors); check the yen (3 digits). 20:01: after an import
of these files a click on the symbol opens no chart.

- [x] Cause of the CRC errors: in some files the CRC32 of the time column is taken over the
      absolute times, not over the stored deltas (USDJPY 2019.12: all days). Both are accepted;
      the times are summed up in place while checking.
- [x] USDJPY 2011.12, 2014.06, 2019.12, 2026.12 read: 77.7, 101.8, 109.5, 159.6 yen.
- [x] A click on an imported symbol opens no chart. Errors of the window now go to
      `metabox.log` (`window` error and `unhandledrejection` in `app.js`); the log of the user
      showed the cause: `desk.bench` (`desk.js`) read `settings.sources` of a MetaTrader
      terminal that has none, and the chart panel failed. Fixed by the task about scheme robots.
- [x] A request of the window without an answer for 15 s is logged, and so is its late answer
      (`watchRequest` in `app.js`, `series.js`).
- [ ] Remark: `ticks.dat` in every `ticks/<symbol>` folder is another MT5 file (header 0x1FC,
      MetaQuotes copyright): skipped as unknown.

### Now: packed history of MetaTrader 5, hcs files (2026-12-06)

Asked (2026-12-06 13:21): study the `.hcs` file of the terminal (M1 bars) and import it. There
are no public docs and no export of bars to compare with; the user gave a second file (2026) and
a Market Watch export.

- [x] Layout found on `2003.hcs` and `2026.hcs` (EURUSD): the hcc header with version 501, days
      as bit streams of commands and short numbers in points: `docs/tick_samples/README.md`, 4.4.
- [x] `metatrader5.HCSImporter` (format `metatrader5-hcs`, M1 bars): symbol from the header, the
      folder when the header has none; no allocations while reading.
- [x] Checked on the user's files: 367 790 bars of 2003 and 346 398 bars of 2026, bar for bar
      as the reference decoder; D1 bars of all 502 days match; the last close of 2026 (1.08271)
      equals the bid of the Market Watch export.
- [x] Candle sample 10 (the bars of sample 09), Help shows it as text; hints of the import
      dialog; mock formats of the stand.
- [ ] Remark: prices are points / 10^digits (block offset 93); only EURUSD (5 digits) checked.
- [ ] Remark: real volume is not in hcs (0 after import); the code at 66 and the `int32` at 125
      of a block are not known.

### Now: import of our own databases from a folder (2026-12-06)

Asked (2026-12-06 12:47): open an existing folder, read our own databases there and import them.
12:59: the card File takes `series.toml` and imports the database of its folder.

- [x] Cause: a folder walk read the files of a database (`series.toml`, `00000001`, …) as files
      of quotes and skipped them all as unknown.
- [x] `pkg/catalog/databases.go`: find databases (`series.toml`), plan groups of format
      `series`, read them read-only through `go-series`, write through the import pipe; merge
      into an existing symbol or a separate `@date` database; provider from the dialog, then
      `series.toml`, then the parent folder.
- [x] `walker.WalkSkipping`: folders of databases stay out of the walk of files.
- [x] Dialog: hints of File and Folder, the plan counts databases, names with `@date` are
      valid, the path list marks a database; uishots scenes `dialog-disk-databases`,
      `dialog-disk-series-file`, `dialog-disk-databases-done`.
- [x] Tests: `TestScan_Databases`, `TestStartImport_Databases`,
      `TestNewHandler_ImportDatabase`, `TestWalkSkipping_Folders`.
- [ ] Remark: databases inside archives (zip of a data folder) are not read.
- [ ] Remark: the read-only open writes `series.lock`: a database on a read-only disk or share
      fails to open. Needs a lock-free read mode in `go-series`.
- [ ] Remark: the kind is the one of the dialog; `realtime` databases of another computer
      become test data. Not checked with a real data folder of another computer.

### Now: every package of the build in one list (2026-12-06)

Asked (2026-12-06 09:23): a file `docs/prerequisites.txt` with every package that has to be
installed for the build to pass; at least the one of the virtual screen seemed missing.

- [x] `docs/prerequisites.txt`: `<group> <package> <what needs it>`, 47 packages in 8 groups (new
      group base: tools of the scripts and `sudo`, always installed); `scripts/prerequisites.sh`
      reads it instead of its own list.
- [x] Missing before: stands had no Electron, Xvfb, openbox, ImageMagick, xdg-utils and no
      libraries of the Chromium of Playwright; mt5 had no gnutls (HTTPS of Wine), no ImageMagick.
- [x] Wine, wine-mono, wine-gecko are in `[extra]` since the WoW64 Wine of Arch (2025), not in
      `[multilib]`: the message of the script and `docs/prerequisites.md` say so now.
- [ ] Check in the device container: every name by `pacman -Si`, `make prerequisites
      PREREQUISITES="build mt5"`, `make` with MetaEditor on Xvfb.

### Now: instant answer of the MT5 connector to the ping (2026-12-06)

Asked (2026-12-06 08:45): threads inside an MQL5 program; a thread that calls no function of the
terminal answers the ping of metabox at once, not in the timer of the expert. 08:46: a standard
way to start threads is better.

- [x] Research: MQL5 has no API for threads (one thread per expert, script or service; the
      indicators of a symbol share one), its sockets are TCP clients only, timer events come
      not more often than every 10-16 ms, `[StartUp]` has no key for a service. So: a DLL thread.
- [x] `metabox_udp.dll` (`pkg/ports/mql5/dll/udp.c`, `make mql5dll`): its thread answers pings
      at once; an expert silent for `InpSilence` (5 s) gets no pongs.
- [x] `remote.mqh` on the DLL instead of `ws2_32`, the installer copies the DLL, stand
      `make udpcheck` (Wine): 8 ok, idle pong median 0.39 ms; commit 628106a.
- [x] Asked 09:19: the pong tells how long the connector is in its current event
      (`MetaboxUdpBegin`/`End`, Status of the record, `Health.Busy`, `Monitor.Busy`); Settings
      row Ping "in an event for 35 ms", a list from 1 s on "busy 2.3 s".
- [ ] Not checked in a real terminal: MT5 loads the DLL from the folder of the connector, the
      ping in Settings → MetaTrader (about 1 ms expected instead of up to 250 ms).

### Now: provider catalog out of the Terminals side view (2026-12-06)

Asked (2026-12-06 08:55): remove the section "Provider catalog" at the bottom of the Terminals
side view (under Connections); the catalog belongs to the Tools menu, add it there if missing.

- [x] Tools → Provider Catalog… was already there (`terminals.providers`, Settings → Providers).
- [x] The side view shows only Connections; the icon "Provider Catalog…" in its header stays.
- [x] Scenes `main-terminals` (only Connections) and `menu-tools` (the command in Tools); the
      old code fails `main-terminals`. Full stand: 471 scenes, 0 problems, 171 s.

### Now: history of MetaTrader 5 from its hcc and tkc files (2026-12-06)

Asked (2026-12-06 03:20, 08:33): import the history of the terminal from its own files (`.hcc`,
`.tkc`), one file or a whole folder; add them to Help → Supported Import Formats and to the
reference of the formats. 08:53: the symbol is read from the file header; the folder only when
the header has none.

- [x] Layout found on the user's files (`2025.hcc` EURUSD, `201202.tkc` USDCHF):
      `docs/tick_samples/README.md`, section 4.4.
- [x] `metatrader5.HCCImporter` (M1 bars) and `TKCImporter` (bid and ask): new
      `imports.BinaryImporter`, detected by version and title before the text formats; tkc
      columns unpacked with a CRC32 check; no allocations while reading.
- [x] The catalog gives importers the whole path of a file (folder, archive, one file).
- [x] Samples tick 20 (tkc) and candle 09 (hcc), written by a script after the layout; Help
      shows their records as text (`scripts/websamples.js`); hints of the import dialog; scene
      `dialog-formats-binary`.
- [x] Checked on the user's files: 370 639 bars of `2025.hcc` (low and high as the market),
      1 362 639 ticks of `201202.tkc`.
- [ ] Remark: `cache/*.hc` (bars of other timeframes) are not read: their layout is not checked.
- [ ] Remark: last and volume of exchange symbols in tkc are not stored (`quote.Tick` has bid and
      ask only); ticks with a zero bid or ask are skipped, as with the text export.
- [ ] Remark: every server goes to the provider `metatrader5`; the name of the server
      (`Bases/<server>`) could become the provider.
- [ ] Not checked: an import of the real `Bases` folder of the user's terminal in the window.

### Now: drag multiplier of a chart (2026-12-06)

Asked (2026-12-06): Settings → Charts → Behavior, first row "Drag Multiplier": a drag moves the
time scale by the way of the mouse times a factor; a slider 1 to 10, always shown, 1 is the old
drag. The dictated message was cut off at the end ("and ..."): the rest may follow.

- [x] Own drag of a chart, `dragWindow` in `chart.js`, instead of the `inside` zoom of ECharts;
      the factor is `chartOptions.dragMultiplier` (default 1).
- [x] Row "Drag Multiplier" first in Behavior (slider 1x to 10x); the preview of Settings is
      dragged the same way.
- [x] Stand scenes `chart-drag` (1x: the way of the mouse; the old drag of ECharts passes it
      too), `chart-drag-multiplier` (4x), `chart-drag-ticks` (3x), `settings-charts-drag` (3x
      in the preview). The old code fails the three scenes with a factor.
- [ ] Remark: the scene `keys-debug` failed once in a full run of the stand ("F5, F10, F11 and F2
      must drive the replay of the chart") and passed alone and in the next full run, with the
      old code too: it depends on timing.
- [x] Asked 2026-12-06 09:15: three times more random candles in the preview of Settings → Charts
      (`PREVIEW_CANDLES` 140 to 420, the visible part stays 48) and Drag Multiplier 3x by
      default; scene `chart-drag-default`. A multiplier saved before keeps its value.
- [ ] Remark: Settings → Charts opens with the focus on the slider Drag Multiplier (the first
      input of the page, `focus()` of `dialogs.js`), so the arrow keys move it; a range input
      could be left out of the first focus.

### Now: MetaTrader 5 terminals of this computer (2026-12-06)

Asked (2026-12-05): find the installed MetaTrader 5 terminals (`terminal64.exe` in the Wine
prefixes), a button "Import from System" in the list of terminals, the list kept; start a
terminal with our UDP script on EURUSD, every terminal on its own port; read the symbols and the
ticks of all symbols on every tick; a chart of every symbol of the real terminal; add a
terminal by hand (IP address and UDP port); a pool of ports 8900-8999 and the search paths in
Settings; a separate connector script.

- [x] `launcher.Scan` and `DefaultPaths`: `terminal64.exe` in Wine prefixes (drive_c) and
      Windows folders, `~`, variables and globs.
- [x] `config.MetaTrader` (`metatrader.toml`): ports, search paths, start symbol, timer, wine;
      Settings → MetaTrader.
- [x] Expert `metabox\connector`: inputs `InpServer`, `InpServerPort`; quiet retries.
- [x] Terminal kind `mt5` in `pkg/desk`: import, start with the connector, symbols, ticks of all
      symbols, account, journal; charts through `CopyTicks`; Add Terminal with "UDP connector".
- [x] Data folder of a terminal: the one with the newest journal (`logs/*.log`). Under Wine the
      terminal in Program Files keeps its data there, AppData has only updates, and LiveUpdate
      starts it again with `/portable`: the connector was compiled into AppData, "not found".
- [x] MetaEditor: `/portable` for a terminal with its data in its folder, one more run when it
      wrote no log; the screen of MetaEditor in Settings → MetaTrader (Auto, This screen,
      Virtual); the details of a start and the journal of the terminal go to Output.
- [x] MetaEditor compiled nothing in `C:\Program Files\MetaTrader 5`: Wine quotes a whole
      argument with a space, MetaEditor sees no `/compile:`. Now relative paths from the data
      folder; the `run:` line in Output is ready for a shell.
- [x] Log file `metabox.log` next to the program (Settings → Miscellaneous: on by default, path,
      Default): loggers, server messages, Output of the window.
- [x] Wine Debug Mode in Settings → Miscellaneous, off by default.
- [x] The terminal started without the expert and asked about DLL: `/config:C:\Program Files\...`
      was quoted whole by Wine too, the terminal read no start config. Now a path without spaces
      (`/config:config\metabox.ini` from the terminal folder).
- [x] Checked by the user (03:03): the terminal in `~/.wine` started with the connector.
- [x] Stands moved to `scripts/stands/` (user 03:06).
- [x] Monitor of a real terminal (user 03:03): a ping every second (Ping and Pong in the remote
      protocol, version 2; `Poll` in the connector), the processes of `terminal64.exe` (PID,
      arguments, started by metabox or not, the Wine prefix), "not running", the events of a
      connector of another version refused; Settings → Terminals: Process and Ping, the ping in
      the lists, lines in the journal. Scenes `main-metatrader-monitor`,
      `settings-terminals-mt5-monitor`, `settings-terminals-mt5-monitor-end`.
- [x] Wine shows a Windows program in `/proc/<pid>/cmdline` by its Windows path, then its
      arguments and empty fields (checked in the container with `ping.exe`).
- [x] Restart of a running terminal compiles the connector too (a connector of another version).
- [ ] Not checked on the user's host: the ping of the real connector; whether the terminal reloads
      the connector compiled while it runs.
- [ ] Remark (user not sure, "separately"): restart of a `terminal64.exe` that runs without the
      start config of metabox (close it and start it with the connector).
- [ ] Remark: the home page scrolls by 6 px at 1400x1000 with four MetaTrader terminals behind
      the Settings window.
- [ ] Remark: `go test -race` finds a race in `TestRemote_Scenario` (also before the ping): the test
      reads what the handler wrote in the goroutine of the server; only the UDP orders them.
- [ ] Remark: robots, orders and positions on a MetaTrader terminal are not there yet.
- [ ] Remark: `CopyRates` is not in the bridge: long candles are made of at most 262144 ticks.
- [ ] Remark: `TestManager_Demo` failed once under `-race` with all packages at once (balance
      24970 instead of 25000); alone and in its package it passes.

### Now: short README and GitHub social preview (2026-12-05)

Asked (2026-12-05 14:36): a very short README, "one page", and a social preview picture for
GitHub.

- [x] `README.md`: one page: what MetaBox is, five features, the make commands, links to `docs/`.
- [x] `docs/assets/social-preview.png`: 1280x640, 290 KB: the name, one line about the program,
      the desk (scene `main-desk`) and a scheme (scene `scheme-page`) shot by
      `scripts/stands/uishots.js`; it is also the picture at the top of the README.
- [ ] Remark: the picture is put together by hand (an HTML page over two shots of the stand);
      after a big change of the interface it has to be redrawn, a `make` target could do it.
- [ ] Remark: GitHub takes the picture only by hand: Settings, Social preview, Edit.

### Now: one command installs the programs of the build (2026-12-05)

Asked (2026-12-05 16:09-16:17): a script with every command that installs the tools, it updates
what is there and never installs again; `make prerequisites`; the script in `scripts/`; no list
of what was installed in the document; Manjaro, not Ubuntu.

- [x] `scripts/prerequisites.sh`: groups build, push, lint, dist, stands, desktop, mt5;
      `pacman -Syu --needed`, npm update or install, golangci-lint only when newer, MetaTrader 5
      by `mt5setup.exe /auto` only when MetaEditor is missing.
- [x] `make prerequisites` (`PREREQUISITES` names groups); `make lint` points to it.
- [x] `docs/prerequisites.md`: Manjaro packages by group, the list of installed programs gone.
- [ ] Remark: `mt5setup.exe /auto` starts the terminal after the install (not checked).
- [x] Run of the user: pacman database locked; the script now names who holds the lock or how
      to remove a stale one, and skips MetaTrader 5 without wine; no npm update notice.
- [x] pacman shows its download progress also under `| tee`: it runs on a pseudo-terminal
      (`script`).
- [x] `make sysconfig`: `ParallelDownloads = 8` and `Color` in `/etc/pacman.conf`; on Manjaro
      the 5 fastest mirrors (`pacman-mirrors --fasttrack 5`, `MIRRORS`), then `pacman -Syy`.
- [x] Run of the user: Wine failed to make `~/.wine` (`could not load kernel32.dll`, an X error
      of MIT-SHM before it). Asked (19:34): background mode on the server through Xvfb; (20:45)
      only the compiler, never the terminal without a screen. The install of the group mt5,
      `make ex5` and MetaEditor of `mt5run` (`-xvfb`) run on a virtual screen of Xvfb;
      `XVFB=no` shows the windows. The terminal that the installer starts is stopped.
- [x] Cause of `kernel32.dll`: the failed run left `~/.wine` with `.update-timestamp`, so Wine
      took it for finished; the script removes that file when `kernel32.dll` is missing.
- [x] Every Wine step of the install has a timeout; a failed step saves the virtual screen.
- [x] No WebView2 (the compiler needs none; behind a proxy its updater timed out after 9 min).
      The proxy of the environment goes into the Internet Settings of the prefix: without it
      `mt5setup.exe` waited in its proxy dialog on the virtual screen.
- [x] Run of the user (21:53): MetaTrader 5 installed (MetaEditor64.exe there), but
      `mt5setup.exe /auto` ended with 1 after 786 s; the proxy reached Wine. Now MetaEditor64.exe
      tells the result, the limit is 30 min.
- [x] Asked (21:55): no second download; a cache in the home folder: `~/.cache/metabox/downloads`
      keeps `mt5setup.exe` and the `WebInstall` files of the installer (about 120 MB).
- [ ] Remark: not checked whether `mt5setup.exe` uses the `WebInstall` files it finds.
- [x] Asked (21:59): no warnings of Mesa (DRI2, DRI3) unless a step fails: on Xvfb Mesa draws in
      software (`LIBGL_ALWAYS_SOFTWARE=1`, `EGL_LOG_LEVEL=fatal`); the standard error of Wine
      shows only when its step fails.
- [x] Asked (22:03): every step line of make as on the screenshot: the label white, the time
      blue, the rest gray (`finish` of `scripts/makefile.sh`).
- [x] Asked (22:05): Xvfb only where there is no screen (a virtual machine without a graphics
      card): `XVFB=auto` by default (`xvfbneeded`), `mt5run -xvfb` defaults to `xvfb-run` only
      without `DISPLAY` and `WAYLAND_DISPLAY`.
- [x] npm 12 warned about blocked install scripts of other global packages on every update of
      playwright; `--ignore-scripts` (checked with npm 12.2.3).
- [ ] Remark: `--noconfirm` picks the default provider: wine needs `NTSYNC-MODULE`, so pacman
      installed the kernel `linux618` with `mkinitcpio` (log of 16:39).
- [x] `docs/prerequisites.md`: `go` 1.27.4 among the programs installed on the build machine
      (it was missing at the commit of the README, with `clang` and `mingw-w64-gcc`).

### Now: demo terminals of MetaTrader are real emulators (2026-12-05)

Asked (2026-12-05 05:44): attach our robots to the trade emulator of the demo, "now it is
impossible"; (05:46) the MetaTrader terminals of the demo must be a full emulator that makes
its own ticks, and all our robots must run on it, "not just a demo".

- [x] `pkg/desk`: kind `demo` (`generated.go`): ticks of `pkg/market/synthetic` by the clock
      from `Origin` (a day before `Start`), 13 symbols, a mark every 65536 ticks;
      `Manager.Demo` adds MT5 Main and MT5 Hedge with MA Cross, Minimax, MA Cross Scheme.
- [x] `pkg/market/synthetic`: `Nonstop` (no weekend), `Pull` (the pull to the first price by
      the share of the price), `Clone`.
- [x] Charts of a terminal: `GET /api/desk/terminals/{id}/symbols/{symbol}` (`/quotes`,
      `/candles`), cut at the place of the replay; `POST /api/desk/demo`.
- [x] Web: the generated MetaTrader terminals give way to the demo terminals of the server
      (the same ids `mt5-main`, `mt5-hedge`); Add Terminal of MetaTrader in the demo mode
      makes a demo terminal; Edit shows only the account; without the demo they are hidden.
- [x] Stand: 7 scenes (`main-demo-terminals*`, `main-no-demo-server`, `chart-demo-terminal*`,
      `dialog-terminal-demo-edit`, `dialog-attach-demo`); deskcheck checks the demo terminals.
- [ ] Remark: the mock of the stand has no demo terminals by default, so most scenes still
      show the generated MetaTrader terminals.
- [ ] Remark: a demo terminal stopped for days plays every missed tick at the next start
      (about 170 000 a day per symbol); Restart cuts it.
- [ ] Remark: MA Cross makes its bars from live ticks: on M1 with `slow` 48 it trades after
      about 48 minutes of the clock; Minimax and the schemes take the history.
- [ ] Remark: Step on a demo terminal plays ticks ahead of the clock, then it waits for it.
- [ ] Remark: deskcheck fails 12 checks of scheme robots (Minimax Scheme, Fourier Filter,
      Wavelet Filter and Restore) on the code before this change too.

### Now: a launcher of MetaTrader 5 for the UDP experts (2026-12-05)

Asked (2026-12-05 05:44): a separate program that finds MetaEditor (on Linux, on Windows too)
and runs it with our small MQL5 programs; (05:44) they talk over UDP, not one starting the
other; (05:45) the UDP part is there, only find how to start the terminal with it.

- [x] `cmd/mt5run` and `pkg/market/providers/mt5/launcher`: finds MetaTrader 5 (Wine
      prefixes, Windows), installs `*/metabox` into its data folder, compiles them with
      MetaEditor, starts `terminal64.exe /config:` with `metabox\remote` and answers it over
      UDP; `make mt5` (`docs/build.md`).
- [ ] Not checked on a live terminal: that `[StartUp]` attaches the expert with DLL imports
      allowed and without a dialog, and that the terminal reads the UTF-16LE `.set` file.
- [ ] Remark: `make ex5` compiles the same programs with the fixed `METAEDITOR`; it could ask
      mt5run where MetaEditor is.

### Now: AGENTS.md much shorter (2026-12-05)

Asked (2026-12-05 05:59): make AGENTS.md much shorter, "not a single extra letter".

- [x] AGENTS.md from 122 lines (7471 characters) to 80 (3879): the same rules in short lines,
      no repeats; generated files are known by their first line, not listed.
- [x] Leftover worktrees and branches claude/* removed; make prune does it after every commit.

### Now: the noise itself, its level and the inspector of a scheme (2026-12-04)

Asked (2026-12-04 02:59): "I want to see the noise between what was made and what was
restored, that very noise", and a block that rates it: "the maximum, the minimum over a
period; an array in, the level of the noise out". Asked (03:00): how the values of a running
scheme reach the window; and the scheme of a chart at the right side, "as in Delphi 1.0, so
that one sees where which data is".

- [x] `transform.Peak`: `Conf.Span` (the last stretch of the series, `auto`: all of it) and
      the outputs `Max`, `Min`, `Level` (the larger of `Rise` and `Fall`).
- [x] `noise-peaks.msh`: the line "Noise level" (`Level` tick by tick) in its own pane; the
      noise itself is the curve of the pane Noise. Small numbers of a pane keep two digits
      (the axis showed 0.0).
- [x] The state of a scheme tells its blocks: class, settings, the output of every input;
      an array tells its first value too.
- [x] Side view Inspector (`Ctrl+Alt+8`) at the right edge: the blocks of the scheme of the
      chart in front, their settings, inputs and outputs, read once a second. Stand: scenes
      `chart-inspector`, `-light`, `-block`, `-folded`, `-empty`.
- [x] `scripts/stands/deskcheck.js` runs robots of schemes (`--robots standard:noise-peaks`): no
      input `lots` for them, a curve of a pane is not held against the prices.
- [ ] Remark: the inspector shows values, it does not change them; a click on a block does
      not show it on the scheme page or on the chart yet.
- [ ] Remark: the level of the noise jitters from tick to tick (the restored line is fitted
      anew every tick, its ends move); a mean or a median of `Level` would be calmer.

### Now: no text line over 100 characters (2026-12-04)

Asked (2026-12-04 03:12): no line of a text document (README, AGENTS.md, docs and the like) may
be longer than 100 characters, under any conditions. Asked (03:12): write the rule into AGENTS.md
and shorten AGENTS.md: much of it does not concern us.

- [x] 152 long lines in 13 Markdown files: paragraphs rewrapped; table rows shortened or split,
      wide tables turned into lists; long links made reference links or shorter URLs.
- [x] Rule "Text width" in AGENTS.md; `make textwidth` (in `all`, before `commit`) fails on a
      line over 100 characters of any `.md` file of the project and of `lib/`.
- [x] AGENTS.md from 364 to 122 lines: the descriptions moved to `docs/build.md`,
      `docs/desktop.md` and `docs/stands.md`, the examples of "Questions" dropped.
- [ ] Remark: two NinjaTrader forum threads have no URL under 100 characters (112 and 115; no
      shorter working form found); `docs/tick_samples/README.md` names them by number and links
      the help guide instead.

### Now: peaks of the noise and the stretch of a block on the chart (2026-12-03)

Asked (2026-12-03 22:03): a block "Pick" that counts the peaks of the noise against its mean:
History, Fourier or Wavelet, a filter, Restore, the one less the other (a series less a
series), "the price without the noise". Asked (23:56): a block, History or any other, shows on
the big chart the stretch its picture is made from ("a square, its name in a corner, or
stripes"); several variants to choose from.

- [x] `transform.Peak`: a series in, `Mean` (by time), `Rise` and `Fall` out, NaN while empty.
      `Sub` of two series was there already.
- [x] Test scheme `docs/scheme_samples/noise-peaks.msh`: the price without noise over the
      prices, the noise (History less Restore) in the pane Noise, the levels of its peaks
      around the restored price. Stand: scene `scheme-test-noise`.
- [x] The stretch of a pane on the main chart: four mock-ups shown (frame, band, lanes, lanes
      with a frame and a link on hover). No pick came, the advised last one is built
      (2026-12-04): a lane at the foot of the prices for every still pane of a robot and for a
      History (it replaces the dashed mark), the same stripe along the top of the pane; the
      pointer in the pane, on its chip or on its lane shows a dashed frame around the prices
      with the name in the corner and a funnel down to the pane. Switch "Stretches of Robot
      Panes". Stand: scenes `chart-stretch-lanes`, `-pane`, `-pane-light`, `-history`, `-lane`,
      `-edge`, `-two`, `-off`.
- [ ] Remark: a block without a pane and without a History (Fourier, Filter, Peak) has no
      lane of its own: its stretch is the one of the pane or of the History it feeds.
- [ ] Remark: the lane of a spectrum is as long as its longest wave (what `Spectrum` tells as
      its span): the span of the history by default, shorter when the longest period of the
      transform is set shorter than the history.
- [ ] Remark: no switch hides the price itself on a chart (only the restored line is wanted
      there); asked, no answer yet.
- [ ] Remark: the main chart of the stand scene `chart-pane-waves` is 211 px high with three
      panes: the lines of two robots and the prices are hard to tell apart there.

### Now: palette of blocks in a wide side bar (2026-12-03)

Asked (2026-12-03 13:12): the panel Blocks breaks its layout when the side bar is widened (the
filter stays on the left, the stencils float to the right).

- [x] The palette marked its tiles mode with the class `tiles`, which desk.css lays out as a
      grid of cards: the filter and the stencils stood in its columns. Now the class is
      `tiled`; the 12 px gap under the filter in a narrow bar is gone too. Stand: scene
      `scheme-blocks-wide`.
- [ ] Remark: desk.css styles bare classes (`.tiles`, `.tile`, `.card`) for the whole page; a
      new component with such a class gets the desk look. Scope them to the desk pages.

### Now: test schemes in the Schemes view (2026-12-03)

Asked (2026-12-03 12:07): put our test schemes into the side view Schemes, in a new group
Test at the bottom.

- [x] `pkg/synapse/standard` lists the files of `docs/scheme_samples` (embedded by
      `docs/scheme_samples/samples.go`) after the standard schemes, group `test`, name from
      the file (`fourier-filter.msh` is "Fourier Filter"), description = blocks and file.
      They open read-only, are copied to My Schemes and run as robots
      (`standard:fourier-filter`).
- [x] Side view Schemes: section Test at the bottom (beaker mark); tab "<name> · Test";
      copy dialog and hints say "test scheme". Stand: scenes `scheme-schemes-test`,
      `scheme-schemes-test-hint`, `scheme-test`, `scheme-test-copy`; the mock reads the
      folder like the server.
- [ ] Remark: a chart chip of a running test scheme robot still says "standard scheme" and
      shows the library mark (chart.js `robotIndicator`, chip mark).
- [ ] Remark: the beaker of the group Test is the same picture as the tester in the
      activity bar.
- [ ] Remark: the mock list of robots (`/api/desk/robots`) has no test scheme robots.

### Now: main menu in order (2026-12-03)

Asked (2026-12-03 12:01): the main menu is a mess, nothing can be found; make it as in normal
programs.

- [x] Ten menus File, Edit, View, Chart, Trade, Robots, Tester, Tools, Window, Help; a command
  stands in one menu only (eight commands stood in two or three menus).
- [x] New menus Edit (scheme: Undo, Redo, Delete, Rename, Select All, Arrange), Chart (was a
  submenu of View) and the replay commands in Tester (were in no menu); Terminals went to Trade.
- [x] Settings, Keyboard Shortcuts and Theme at the end of Tools; Demo Mode with a check mark.
- [x] Commands that need a scheme or a replay are disabled, not hidden.
- [x] Stand: scenes of every menu and `menu-rules` (order, repeats, commands with keys).
- [x] Rules in docs/ui-guidelines.md section 1 and docs/ui-development.md.

Remarks found on the way:

- F2 is both Restart Replay and Rename Block (different `when`); on a scheme page next to a
  replay chart the scheme wins only by focus.
- No Exit command in File: the window closes by its button only.
- No Cut, Copy, Paste of blocks in the scheme editor: Edit has no such items yet.
- `chart.smoothing` and `chart.marks` are only in the palette (the Chart menu has the full lists).

### Now: restored price over the price chart (2026-12-03)

Asked (2026-12-03 05:00-05:11): the restored price "does not look like the chart at all";
a spectrum is computed all the time, the garbage is taken out, the price is restored and
laid over the price chart, and the two must differ only by the high frequencies that were
dropped. No shift by `Lag` that nobody asked for; History marks on the chart where it
begins. Then commit.

- [x] Diagnosis (probe on a random walk, 3.5 hours): the engine follows the price within
      0.6-0.9 points; the curve looked wrong because a curve in a pane with a spectrum is a
      still picture stretched across the pane, and by traps of the configuration.
- [x] `Restore.Conf.Trend` `auto` (default): the trend from the waves (`ArrayInfo.Trend`, set
      by Wavelet and Fourier, passed on by Filter and Hann). Wavelet `mean` with the old
      default: 19-21% RMS of the swing, now 4.4-5% as with both `mean`.
- [x] `Restore.Conf.Delay` (off by default): the point of filtered wavelet waves stands at
      the last tick; `Lag` only with `Delay` on.
- [x] `Restore.Conf.Detail` (on): the price faster than the shortest wave stays when no
      filter cuts it (floor term; the window path too): without filters the curve is the
      price.
- [x] `series.History` asks for its span of the past (`synapse.Lookback`): a scheme robot
      replays the ticks of that stretch (`CopyTicksRange`) before its first tick.
- [x] `series.History` marks its oldest point on the main chart (`robot.KindMark`): a dashed
      vertical line titled `history · 20m`, an element with a switch.
- [x] Samples: the restored price over the prices at its own times, the spectra in a pane;
      new `fourier-filter.msh` (window, low pass 1 min, no delay). The stand keeps the old
      layout of one pane as the mock scheme `waves-pane`; new scenes
      `chart-test-scheme-overlay` (also `-light`, `-elements`).
- [ ] Remark: without `Delay` the filtered wavelet price at the last tick is farther from
      the filtered price (5.1 points RMS) than the price itself (2.7): a filter of fading
      waves can not give the filtered price of now. Fourier over a window gives it inside
      the window (0.02 points), its last point is a guess (2.7 points) that later ticks move.
- [ ] Remark: a warning in the journal when an own `Waves` of Wavelet leaves gaps (64 waves
      over 2 s - 20 min miss by 12-16%, 32 by 16-20%).
- [ ] Remark: the schemes of the owner were not on the build machine; the probe ran the
      samples only. The probe (a random walk through a sample, the miss by the time since the
      start, the shift by cross-correlation) is not a stand yet: it belongs in `scripts/` or
      behind a switch of `go test`.
- [ ] Remark: `node scripts/stands/deskcheck.js` with all robots stops on main too: it gives
      `lots=0.01` to every robot and `standard:ma-cross` has no inputs ("robot
      'standard:ma-cross' has no input 'lots'"); `--robots minimax,ma-cross` passes.

### Now: tests without foreign error texts (2026-12-03)

Asked (2026-12-03 01:51): rework all the Go tests. An error is checked by
`require.ErrorContains` with a short piece of our own text: never a whole
text, never a text of a library or of another level, and `ErrorIs` is not
the replacement.

- [x] All 43 test files read (21 124 lines, 206 `ErrorContains`).
- [x] 15 test files changed (42 places). A chain of wrapped errors is cut
      into pieces of one level each (`"series.New failed"` and `"failed to
      read config"` in two lines). Texts of libraries are gone: `zip:
      checksum error`, `exit status 3`, `503 Service Unavailable`,
      `403 Forbidden`, the two texts of encoding/json.
- [x] Lists of problems and of errors are checked by the place and by
      pieces of the text (`testProblems` and `testCheck` with many texts
      in pkg/synapse/blocks/blocks_test.go), not by `require.Equal`.
- [x] `ParseScheme`: a syntax error of JSON starts with our `invalid
      JSON:` (pkg/synapse/file.go, the mock of the stand too).
- [x] `make test` on the device (Go 1.27.4): 29 packages of metabox and
      3 of lib/go-series ok, 0 FAIL; lib/go-setjmp `go test ./...` ok.

### Now: scheme editor and palette like Visio (2026-12-02)

Asked (2026-12-02 18:41): polish the scheme editor and the palette like
Microsoft Visio: hints everywhere, edits in place, shadows and round
corners, the type of the data on the wires, a palette with pictograms,
schemes apart from the palette, toolbar buttons in groups, block shapes by
kind. Answers (18:53): schemes in a panel of their own, shapes at once,
the type on hover plus a switch in Settings, Schemes; a double click keeps
opening the dialogs.

- [x] Side view Schemes (`Ctrl+Alt+7`): My Schemes and Standard; a scheme
      is renamed in place (F2, the pencil, the menu). The Blocks view is
      the palette only.
- [x] Palette: stencils of tiles with pictograms (`SYNAPSE_ICONS`), a list
      with details by the button of the header, the filter searches the
      descriptions too.
- [x] Hint card (`hintCard`): tiles, blocks, ports, values, links, rows of
      schemes; no native titles there.
- [x] Shapes by kind: gate (math, logic), tag (sources), pill (Const),
      card with a round right side (no outputs), card; shadows, round
      corners, a pictogram in the head.
- [x] Links: color of the type, thick for a series, the type on the link
      under the mouse or on every output (button Types), the legend.
- [x] In place: a click on a value (field, list, switch; Enter, Escape,
      Tab, the reason of a refusal), the name of a block (F2, the button,
      the menu, a click on the name of the selected block).
- [x] Toolbar in groups: Palette, File, Edit, Block, View.
- [x] Settings, Schemes: six switches (`metabox.scheme.options`).
- [x] Stand: 51 new scenes (palette, Schemes, hints, edits in place,
      settings), 3 old ones rewritten; docs/synapse.md, ui-guidelines.md,
      ui-development.md.
- [x] `make test` on the device (2026-12-03) failed in
      `TestParseScheme_Broken`: Go 1.27 names the index of an element in
      the path of a JSON field (`blocks.0.x`), the test was written with
      Go 1.24 (`blocks.x`). `jsonField` of pkg/synapse/file.go drops the
      indexes, two more cases in the test. Go tests in the cloud run with
      `GOTOOLCHAIN=go1.27.4` from now on.
- [ ] Not checked: WebKitGTK and WebView2 (the cost of the shadows there
      is not measured).
- [ ] A value left at zero by default and an empty text are not shown on
      a block: they are changed in Configure Block only.
- [ ] A block without outputs is a card with a round right side, not a
      shape of its own (its three inputs and its values need the card).
- [ ] The name of a block: the web takes a letter or an underscore, then
      letters, digits and underscores, up to 32; the server does not
      check it yet (`Scheme.Check` only refuses a taken id).
- [ ] Renaming a block does not follow into what names it elsewhere (the
      switches of the chart kept in the browser by the id of the block).

### Now: no lag of a Filter of wavelet waves (2026-12-02)

Asked (2026-12-02 00:40): take away the 15 s lag of Filter; Restore takes
the gains of the filter directly.

- [x] `ArrayInfo.Source`, `ArrayInfo.Gains`: Filter tells the waves before
      the filters and the gains of all of them (a row of filters
      multiplies); Hann drops them.
- [x] Restore of filtered wavelet waves: weights solved for the filtered
      price `Lag` seconds back (the price itself and the line by whole
      shares); the point stands at that time. `Conf.Lag` auto = the time
      the filter looks ahead (1% of the energy of its response left).
- [x] `wavelet-filter.msh`: `Lag` 16.85 s, miss 0.9% RMS, 1.7% at worst
      of the slow wave against the filtered price at that time (was 38%).
- [x] Tests (Filter gains, chain, Hann info, Restore low and high pass,
      own Lag, pass-all filter), docs/synapse.md "Filtered price of
      wavelets", mock catalog.
- [ ] The last `Lag` seconds of the filtered price are not drawn: they
      need the price after now (a prediction is not tried).

### Now: periods and counts "auto", Restore of wavelet waves (2026-12-02)

Asked (2026-12-01 23:19, started 2026-12-02 00:00): blocks take the span
of History; an array carries a period in seconds and the size it expects;
a value "auto" takes them from the source, an own value is kept (a count:
the larger of its own and the source's). Restore must work with wavelets.

- [x] `synapse.ArrayInfo` (`Span`, `Size`, `Cycles`) on every array:
      `Array.Info`, `SetInfo`; History, Bars, Wavelet, Fourier, Restore
      set it, Filter, Hann and the math of series pass it on.
- [x] `synapse.AutoPeriod`, `synapse.AutoCount` ("auto" in JSON and in
      tags, min/max skip it, `Resolve`); auto by default: History
      `Capacity`, `Limit`; Wavelet `Waves`, `PeriodMin`, `PeriodMax`;
      Fourier `PeriodMin`, `PeriodMax`; Restore and Curve `Points`.
- [x] Wavelet: `PeriodMax` = span of In, `PeriodMin` = a 600th of it,
      `Waves` = `pi * Cycles * ln(ratio) + 1` (at most 256); the phase
      turns as the one of Fourier (conjugate).
- [x] Restore of wavelet waves (`Cycles` above 0): one point per new
      spectrum, complex weights by least squares, a fading line of the
      trend; `wavelet-restore.msh` 3% RMS of the swing (was 213%).
- [x] Configure Block takes "auto" ("count or auto", "period or
      auto"); scenes `scheme-conf-auto`, `scheme-conf-auto-error`; mock
      catalog regenerated.
- [x] Samples: `wavelet-restore.msh` all auto, `wavelet-filter.msh`
      `Waves`, `Points`, `Capacity`, `Limit` auto, Restore `Trend` fit.
- [x] docs/synapse.md: Span, size and auto values; Restored curve.
- [x] A Filter of wavelet waves lags as a causal filter (15 s for a low
      pass at 1 min): Restore solves its weights with the gains of the
      filter (see "Now: no lag of a Filter of wavelet waves").

### Now: a scheme wavelet 20 min, spectrum and restored price (2026-12-01)

Asked: Bid, a wavelet of 20 min, its spectrum, then the restored signal in
the same pane as the spectrum (or a pane of its own).

- [x] `docs/scheme_samples/wavelet-restore.msh`: History 20 min, Wavelet
      1 s - 20 min (`Cycles` 8), Restore; pane Wavelet: spectrum,
      restored price, price (off).
- [x] Check in `TestParseScheme_Samples`: one pane, 512 points over
      20 min.
- [x] The restored price from wavelet waves was 3 times the swing of the
      price off: `Restore` fixed for fading waves (see above).

### Now: many elements in one pane, switched on and off (2026-12-01)

Asked: the restored price across the whole width of the pane; the
original price, the spectra and other elements in the same pane; a
toolbar button with a drop-down of switches turns each on and off; the
state is kept in the scheme of the robot.

- [x] A pane of spectra or curves is a still picture: curves across the
      whole width by their times; several spectra in dB below the loudest
      one, on the scale of the first; curves alone are drawn in prices.
- [x] `Conf.Shown` (default true) of `chart.Line`, `Curve`, `Spectrum`.
- [x] Chip button Elements (layers): a popover with a switch for every
      line, band, spectrum and curve; a scheme robot writes `Shown` into
      the scheme (through its open page or GET + PUT), other robots and
      standard schemes keep `off` in `metabox.chart.robots`.
- [x] Sample `wavelet-filter.msh`: one pane Waves with both spectra, the
      price and the restored price.
- [x] Stand scenes: `chart-pane-waves*`, `chart-pane-elements*` (8).
- [ ] Lines over time and still pictures in one pane (a `chart.Line`
      next to a spectrum is not drawn).
- [ ] The chart reads the switches of a scheme once: a scheme changed in
      another window (or on disk) shows its switches after a reload.

### Now: titles and order of the panes under the chart (2026-12-01)

Asked: a pane under the prices names the robot, the title of the
indicator and the scheme when there is one; panes are moved up and down
(look how others do it, take the simplest).

- [x] Chip of a robot pane: `Robot · title of the pane`; a robot of a
      scheme has the mark of the scheme (icon of the Blocks view).
- [x] The name of a pane chip drags the pane (shade and a line of the
      gap, like TC2000); arrows Move the pane up / down in the chip.
- [x] A pane of a robot keeps its place (`order` in
      `metabox.chart.robots`) and comes back to it.
- [x] Stand scenes `chart-pane-*` (6): titles, arrows, drag, kept order.
- [ ] A pane cannot be dragged over the prices (or an indicator from
      the prices into a pane): the settings popover does that.

### Now: windows of dock panels (2026-12-01)

Asked: a tab or panel dragged outside the window opens in a new window; a
window dragged onto the main window or onto another window docks there;
all windows are saved on close and come back with their content at start.

- [x] Tab or tab strip dropped outside: a window of its own (dockview
      popout, frameless child of the main window in Electron).
- [x] The tab strip of the window is its title bar; over another window
      the drop place is marked, release docks all its panels there; Ctrl
      keeps it floating.
- [x] A tab dragged from a window into another window or back to the
      main window; an empty window closes.
- [x] Menu items "Move to New Window" and "Move to Main Window".
- [x] Theme, title, window buttons, shortcuts and menus in the windows.
- [x] Windows saved in the layout and restored at start with content;
      without window support they become floating groups.
- [x] Stand: scripts/stands/windowcheck.js.
- [ ] Windows (WebView2): popout.html in NewWindowRequested of
      gui_windows.c and docking on WM_EXITSIZEMOVE.
- [ ] Check on the real KDE desktop of the user (X11 and XWayland).
- [x] Remark (user, KDE Wayland): windows do not snap to the screen
      edges. Only a move by the window manager snaps (empty title bar of
      the main window, frames of dialogs); our own move (tab strip of a
      dock window, press on a title bar button) does not. Kept as is
      (user): docking a window by moving it matters more.

### Now: keys of the debug toolbar (2026-12-01)

Asked: keys for the debug toolbar of the test data chart: F5 Start and
Pause, F10 Step, F11 a large step of 10 ticks, F2 Restart Replay, in the
section Debug (not Chart); the other actions of the toolbar and of its
menu are Debug commands too, without keys.

- [x] Commands `debug.*` with `when: "replayChart"` (the active chart of
      test data with a replay terminal, else the first such chart).
- [x] Start From Here, Breakpoints, From the Beginning, Remove All
      Breakpoints, Attach Robot, Edit and Remove Terminal: commands
      without keys.
- [x] Hints of Start, Step, Start From Here and Breakpoints and the menu
      "…" show the keys and follow a change of them.
- [x] Stand: scenes keys-debug, keys-debug-menu, keys-debug-editor.
- [ ] Check F5 and F11 in the desktop windows (WebView2, WebKitGTK): a
      browser may keep F11 for full screen; the stand checks Chromium only.

### Now: keyboard shortcuts editor (2026-12-01)

Asked: an editor of the shortcuts in Settings as in VS Code: remove a
key, give a new one by pressing it, a search by the name of the command
and by the keys, icons and scrolling as in the other dialogs; the keys
apply at once and more of them come later.

- [x] `keybindings.js`: one registry of keys (default `shortcut` and
      `when` of a command, chords, rules of the user as keybindings.json
      in `metabox.keybindings`, the last rule wins), the dispatcher.
- [x] Menus, palette, watermark, home page, the scheme editor (Undo,
      Redo, Delete, Select All are commands now) read the keys from it.
- [x] Settings → Keyboard: table with icons, search by name and by keys,
      Record Keys, filters All / With Keys / Changed / Conflicts, change,
      add, remove, reset, Reset All with Undo, the field that listens to
      the keys with the conflicts and the keys a browser keeps.
- [x] Stand: 22 scenes of the group Keys (`make shots SHOTS="keys"`).
- [ ] Change When Expression in the editor (VS Code has it); now only the
      `when` of the default is used.
- [ ] Keys of the chart (zoom, crosshair) and of the lists are not
      commands yet: they cannot be changed.

### Now: sample scheme wavelet, filter, restore (2026-12-01)

Asked: a scheme file that takes the bid, its wavelet, filters the waves,
restores the price into a pane under the prices and shows the spectrum of
the wavelet and the filtered one on the same chart.

- [x] `docs/scheme_samples/wavelet-filter.msh`: 9 blocks, 9 links, places
      of Arrange; History 1 min, Wavelet Cycles 8, low pass 1 min.
- [x] `TestParseScheme_Samples`: every sample opens without problems and
      runs; the restored last point of the sample stays within 15% of a
      slow wave of 300 s.
- [ ] A pane draws one spectrum: the two spectra take two panes.
- [ ] The curve restored from wavelets is right near the last point only:
      over 10 min it is off by 50-70% of the slow wave (docs, Restored
      curve). A block `Last` (`Array[Point]` to `Double`) would draw the
      right point as a line over time.

### Now: scheme files .msh (2026-12-01)

Asked: a button to open a scheme file (the format of MetaBox, extension
.msh), Save and Load on the scheme page in the same JSON, a dialog with
the errors when a file does not load.

- [x] `synapse.ParseScheme` (`pkg/synapse/file.go`): the scheme the editor
      can take and the list of problems (line and column when it is not
      JSON); `POST /api/synapse/parse`.
- [x] Open Scheme File (Blocks view, menus File and Robots): the file
      becomes a scheme of the user named after it.
- [x] Save and Load on the scheme page; Load is one step of Undo; a
      standard scheme has Save only.
- [x] Dialogs Scheme Not Loaded and Problems in the Scheme File (Open or
      Load Anyway, Cancel).
- [x] Electron saves through the dialog of the system (`metaboxGui.saveFile`,
      IPC `metabox:save`); Chrome, Edge and WebView2 ask with
      `showSaveFilePicker`; WebKitGTK and Firefox download the file.
- [x] Stand scenes `scheme-file-*` (6); the stand passes the body of a
      request to the mock.
- [ ] Not checked here: the save dialog of Electron and `pkg/server` (no
      build in the cloud).

### Now: simpler synapse blocks, values on the scheme (2026-12-01)

Asked: do everything the review of the blocks proposed.

- [x] State of the blocks for the web: `Engine.State()` (`pkg/synapse/state.go`),
      `scheme.Robot.State`, `robots.State`, `Emulator.State` under its mutex,
      `Manager.State`, `GET /api/desk/terminals/{id}/robots/{robot}/state`.
      The scheme page watches a running robot of its scheme (list Watch in the
      toolbar) and writes the values next to the output ports once a second;
      stand scene `scheme-watch`.
- [x] The engine checks every block once (`synapse.CheckBlock`): `min`,
      `max`, `choices`, the names of a choice, linked inputs (tag
      `optional:"true"` for the optional ones, `optional` in the catalog).
      The blocks lost their own checks of these, of the arena and of the
      tick; user defaults are checked too.
- [x] `chart.Spectrum`: `Snapshot`, `version`, `Scale` and `Floor` removed
      (the chart draws dB down to -60).
- [x] Choice types: `synapse.Choice`, `MarshalChoice`, `UnmarshalChoice`.
- [x] Math: one block `math.Function` with `Conf.Function` instead of 17
      (catalog 50 to 34, mock catalog of the stand made again).
- [x] Arena removed: `Array` on a plain `[]T`; `Array.Mark`/`Added` let a
      reader see a reset (SMA, Fourier and the math of series no longer stay
      stale after a reset of their source).
- [x] Math on series computes only the new points and the first one.
- [x] `BlockName` without a regular expression.
- [x] One `NOTE:` per note in `cycles` and `trade`.
- [ ] Later: `cycles` and `trade.Swing` go once the small blocks do what
      Minimax should.
- [ ] Not checked here: `pkg/desk` and `pkg/server` do not build in the
      cloud (no `lib/go-series`); `make` checks them.
- [ ] Saved schemes with `math.Abs` and the other one-operand blocks show a
      missing block: replace by `math.Function`.

### Now: what a block does, in the palette and the dialog (2026-12-01)

- [x] `synapse.Describer`: every block of `pkg/synapse/blocks` tells in a
      sentence what it does; `Catalog()` gives it as `description`.
- [x] Blocks side view: the description under the ports, cut to one line,
      the whole text in the tooltip; Configure Block: under the title.
- [x] `TestNewHandler_Synapse` (pkg/server) still counted 13 blocks and
      `generic.Accum`; now 50 blocks, `series.History`, Fourier `Trend`.
- [x] Stand: `scheme-blocks-about`.
- [ ] The filter of the palette does not search the descriptions.
- [ ] Not checked: `go test ./pkg/server` on the device.

### Faster make: pushes and MQL5 builds (2026-12-01)

- [x] `make push` skips a remote whose branch in `refs/remotes` already has
      the HEAD; when no remote needs a push, one line `✔ Push main · nothing
      new` without URLs.
- [x] `mql5gen` prints no hash in its summary line.
- [x] `make ex5` skips MetaEditor when every EX5 is in place and the MD5 of
      name, size and mtime of the files of `scripts/mql.depends` (globs)
      and of MetaEditor equals `../metabox-build/mql5/mql.md5`.
- [x] `mql5gen` and `mql5consts` format their text with clang-format and
      write only changed files: before, every `make` rewrote 10 files and
      clang-format 7 of them, so the mtime changed each time.
- [x] Stands: fake wine (11 cases of `make ex5`), local bare repositories
      (6 cases of `make push`), generators run twice in the cloud.
- [ ] Not checked: `make` on the device with the real wine and MetaEditor.
- [ ] A push to a single URL (a remote with a URL commented out in
      `scripts/repo.list`) does not move `refs/remotes`, so it is tried on
      every `make push` (git says "Everything up-to-date").
- [ ] Old `.ex5` of 2026-11-26 lie in `pkg/ports/mql5/experts/metabox`
      (ignored by git); `make ex5` copies them into the build copy before
      it compiles. They can go.

### Now: small blocks of Minimax, panes, math (2026-12-01)

- [x] `transform.Restore`: waves back to points (the trend line plus every
      wave weighted by its share of the inverse transform).
- [x] `transform.Filter`: low, high, band pass and stop of waves without a
      shift of phase (sharp or Butterworth gain), period by hand or linked.
- [x] Group Math: `Const`, `Add`, `Sub`, `Mul`, `Div`, `Mod`, `Pow`, `Min`,
      `Max` (number or series, three variants), 17 functions (`Neg` ...
      `Atan`); `Array.Version()` tells a block whether an input changed.
- [x] Indicators in one window: `chart.Pane` and an optional input `Pane`
      of `Line`, `Curve` (new: a series as a whole line) and `Spectrum`
      (now drawn on the chart of the robot, any waves, marked period).
- [x] Editor: open blocks of several parameters (`Sub[T, U]`), the variant
      that fits all links; palette group Math. Stand: `scheme-blocks-math`,
      `scheme-math-link`, `scheme-waves-lab*` (mock scheme Waves lab).
- [x] `series.History` instead of `generic.Accum`: the points of the last
      span of time (10m), the oldest at the far edge, the room doubles up
      to `Limit` (`Array.Grow`, `Array.Reserve`; math, Filter, Hann and
      Spectrum grow with their input).
- [x] Fourier `Grid` = `window` (harmonics of the window, default) | `log`;
      the window start slides with the first point (5 us per tick).
- [x] `transform.Hann` (Hann window on the harmonics) and `transform.Dip`
      (first dip, period in seconds, NaN while none). Spectrum draws any
      grid. Mock Waves lab: History, Fourier, Hann, Dip, Filter, Restore.
- [ ] Not yet blocks: comparisons, `Limit`, resampling by the clock, the
      average of spectra, noise band, Schmitt trigger.
- [ ] A pane shows one spectrum and no lines beside it; the robot chart
      ignores `Scale` and `Floor` of `chart.Spectrum`.
- [ ] The restored price bends at the ends of the window: the last point
      is off by 10-20% of a slow wave that is not a harmonic (kink at the
      seam, cut by the low pass). Ideas: trend `fit` plus a mirrored
      window, the value half a window back, a causal filter.
- [ ] `History` has no output "whole": blocks after it start from the
      first points, a trade should wait for the whole span.
- [ ] `cycles.Dip` gives its period in samples without the clock (the 1:1
      copy of Minimax stays as it is).
- [ ] Not checked: `make` on the device, a running scheme on a real chart.

### Keep the editor area when its last tab closes (2026-12-01)

- [x] The last group of editors keeps its place and size when its last tab
      is closed, dragged into another group or floated; it shows the
      watermark: the sign of the program and the commands to start with.
- [x] Stand: scenes `main-no-panels*` and `main-floating-closed` fail when
      the editor area moves or changes its size.

### Drag the window by any part of the title bar (2026-12-01)

- [x] Press and move on a menu, a tool or a window button of the own title
      bar drags the window; a plain click stays a click (Electron, WebKitGTK).
- [x] Stand `scripts/stands/dragcheck.js` (Electron under X11).
- [ ] Not checked: WebKitGTK window, KWin on the user's desktop.

### Now: Minimax as a scheme, lanes of long links, demo robots apart (2026-12-01)

- [x] Blocks of the group Cycles `cycles.Samples`, `cycles.Dip`,
      `cycles.Lowpass`, `cycles.Noise` and `trade.Swing`: Minimax taken
      apart; `Array.Drop` lets the oldest samples go.
- [x] History of a scheme: `synapse.Historian`, `Engine.History/Replay/
      Primed`, `Init.Replay`; the scheme robot copies the ticks and asks
      again 3 times as Minimax does.
- [x] Standard scheme Minimax (6 blocks, 10 links, laid out by Arrange):
      the same deals, balance, positions, trade journal and lines as the
      robot for the defaults and 5 variants (`TestScheme_Minimax`).
- [x] Long links and links back take a detour: a gap after the output, a
      channel free of blocks, a gap before the input; channels get lanes as
      trunks do (stands `scheme-standard-minimax`,
      `scheme-standard-minimax-arrange`, `scheme-detour-backward`; the
      route check also fails a link over a block).
- [x] Attach Robot and New Test Run: the robots of the server and the
      sample robots of the demo are two groups of the list
      (`dialog-attach-groups`, `dialog-attach-no-demo`).
- [x] Palette group Cycles (`scheme-blocks-cycles`).
- [x] An input just right of its output (a gap under 32 px) took a detour
      around the blocks: now one trunk in the middle of the narrow gap
      (`scheme-narrow-gap`, the user's picture).
- [ ] Not checked: `make` on the device (`pkg/server`, `pkg/desk`).
- [ ] A detour runs along one straight channel; a channel that jogs in the
      gaps of the columns would keep long links nearer to their blocks.

### Now: synapse transform blocks (2026-11-30)

- [x] `quote.Time` holds real Unix microseconds (56 bits, 8 bits of flags).
- [x] Fourier and Wavelet remove the slope of the price, not only the mean
      (`Conf.Trend`: Fourier line through the ends or least squares;
      Wavelet fading line). The restored curve adds the line back.
- [x] Inverse transform: a block that restores the curve from the waves
      (`transform.Restore`, 2026-12-01).
- [x] Catalog of blocks for the scheme editor: `Registry.Catalog()`,
      `GET /api/synapse/blocks`; a generic block is one entry with variants.
- [x] Drawing library for the scheme: AntV X6 3.1.8 (MIT, SVG, palette,
      undo, minimap in core) + dagre 3.1.4 (MIT) for auto layout; checked
      on a prototype (drop from the palette, typed links, two themes).
- [x] Web UI: side view "Blocks" (saved schemes, palette by group, filter,
      drag onto a scheme), page "Scheme" (X6: typed links, a generic block
      takes the variant of its first link, Arrange by dagre, undo, minimap),
      dialog of the configuration with Factory Values and Save as Defaults.
- [x] Schemes saved by the server: `synapse.Scheme`, `GET/PUT/DELETE
      /api/synapse/schemes[/{name}]`, files in `~/.config/metabox/synapse/schemes`;
      market blocks `Bid`, `Ask`, `Tick` registered as sources.
- [x] Build a saved scheme with the registry and reflection, run order by
      the links: `synapse.Engine` (`NewEngine`, `Init`, `Run`, `Free`);
      `synapse.Init` carries the terminal, the robot settings, the tick and
      the block name.
- [x] Defaults of `Conf`: tags `default`, `min`, `max`, `choices`; names of
      choices from `synapse.Chooser`; user defaults in
      `~/.config/metabox/synapse/defaults.json` (`PUT`/`DELETE
      /api/synapse/blocks/{name}/defaults`); `Period` and `Trend` as text.
- [x] `Accum.Conf.CapacityMin` and `CapacityMax` removed: limits of a value
      are the tags `min` and `max` of its field.
- [x] Block `chart.Spectrum` (group Chart, palette "Chart"): indicator in a
      pane below the price, input `Array[Wave]` from Fourier or Wavelet,
      `Conf.Scale` decibel or linear, `Conf.Floor` -60 dB; `Snapshot` copies
      the waves for the chart.
- [ ] Draw `chart.Spectrum` in a pane of the chart: needs a running scheme,
      waves sent to the web in binary.

### Now: links and Arrange of a scheme (2026-12-01)

- [x] Both ends of a link are the same length: router `scheme` turns once
      in the middle of the gap between the columns.
- [x] Links of different outputs no longer lie on each other: own lanes
      12 px apart, order with the fewest crossings (stand
      `scheme-standard-routes`).
- [x] Arrange: columns by dagre, order by the ports of the links, blocks
      pulled to their links without overlap (`scheme-standard-arrange`,
      `scheme-arrange-minimax`); before, blocks stuck to each other.
- [x] The link under the mouse and its arrow turn amber
      (`scheme-link-hover`).
- [x] Block head on one line: bold type, id next to it.
- [x] Long links that cross a column take a detour with lanes (see the
      Minimax section above).

### Now: moving around a scheme (2026-12-01)

- [x] A scheme opened behind another page was drawn in a dot (scale 0.01):
      the fit waits until the page has a size (stand `scheme-standard-behind`).
- [x] Zoom controls in the bottom right corner (25% to 200%, the percent and
      the button 1:1 set 100%); as in Blender, the wheel zooms at the mouse,
      Shift+wheel scrolls up and down, Ctrl+wheel left and right.
- [x] Scroll bars of the scheme that fade out a second after a move.
- [x] A drag over the blank moves the scheme; the rubberband needs Shift.
- [x] The minimap opens on hover of its button, a click keeps it open.

### Now: MA Cross as a scheme, standard schemes (2026-12-01)

- [x] Blocks `series.Bars`, `average.SMA`, `logic.Cross`, `trade.Trade`,
      `trade.Trail`, `chart.Line`; `Array.Pushed()` counts all pushes.
- [x] A scheme is a robot (`pkg/robots/scheme`): `scheme:<name>` for the
      user's schemes, `standard:<key>` for the standard ones.
- [x] Standard scheme MA Cross (`pkg/synapse/standard`), same deals,
      balance, journal and lines as the robot MA Cross (`TestScheme_MaCross`).
- [x] `GET /api/synapse/standard[/{name}]`; section Standard in Blocks, the
      scheme opens read-only, Copy to My Schemes makes an editable copy.
- [x] Minimax as a scheme (see the section above).
- [ ] Inputs of a scheme robot in the attach dialog (now its values are only
      in the scheme).
- [ ] `chart.Line` adds a point only when the value changes (MA Cross adds
      one every bar): same picture, fewer points.
- [ ] Check `pkg/desk` and `pkg/server` with `make` on the device.

### Now: chart of test data, replay debugging, Minimax (2026-11-29)

- [x] Minimax pane shows what the robot itself had: the prices of its
      window (thin line, fitted to the pane) and over them the spectrum
      computed from exactly these prices (Fourier or wavelets).
- [x] Robot strip: control buttons on the left, the inputs are not written
      in the strip (they are in the hint of the Inputs button).
- [x] Balance and equity stand in the line of the replay buttons, not in a
      line of their own.
- [x] Calm breakpoint icon (outline circle, no red); breakpoints on a chart
      are amber like the replay cursor.
- [x] Step of the replay is shown at once: no 500 ms redraw throttle and no
      wait for the next poll after a step; a click is never lost.
- [x] A chart scrolls by itself to the place of the replay after a step and
      to the breakpoint the replay stopped at.
- [x] Breakpoints and the Start mark are dragged over the chart.
- [x] A hint bar over a breakpoint and the Start mark with their time and a
      button that takes them away.
- [x] Minimax: the spectrum window is given as a span of time, not as a
      number of samples: inputs `window` (seconds, 600; 0 is the old way),
      `samples` (the room, 4096), `least` (share of the window before the
      robot begins, %). The history is still asked by the number of ticks
      (`samples` x `ticks`), the window keeps what is inside its time.
- [x] Stand scenes, `deskcheck` checks, docs for all of the above.

### Now: make output (2026-11-29)

- [x] A step is one terminal line: `▶ <step>…` becomes `✔ <step> <time>`
      when done, no second line; the ellipsis goes away at the end.
- [x] Shell functions of the make rules in scripts/makefile.sh.
- [x] Colors of a step: blue `▶ <step> …` while running, white `✔ <step> · <N>s`
      when done, yellow `⚠` with the remarks (standard error), red `✘` on failure.
- [x] `make ex5`: compile the MQL5 programs with MetaEditor under wine when both are
      installed; EX5 and logs in ../metabox-build/mql5.
- [x] Check `make ex5` with the real MetaEditor: it works.
- [x] `PositionCommission` is commented out (deprecated in MQL5, warning 89).
- [x] Done steps in the default color of the terminal, not white.
- [x] Results on the step line in gray: `✔ <step> · <N>s · <result>`; generators print a
      short summary without their name, built files without parentheses.
- [x] After a commit `make` pushes the current branch to every remote (libraries too).
- [x] Push goes to origin first; git never asks for a password (fails instead).
- [x] Push without rights: install libsecret (Arch/Manjaro, Fedora, openSUSE, Debian/Ubuntu),
      set credential.helper if none, push again asking the name and password.
- [x] `make push`: push the libraries and the project without a commit.
- [x] `make commit` pushes only after a new commit; a failed push stays pending.
- [x] GitHub sign-in: the owner of the remote is the user name, only the token is asked, the link
      to make the token is printed.
- [x] scripts/repo.list: push URLs from git; a new one is added and pushed, `#<url>` is skipped.
- [x] `make lint`: golangci-lint, issues in yellow; not in `all` yet.
- [x] `.golangci.yml`: staticcheck ST1006 off (receivers are `self`).
- [x] `make lint` issues fixed in the code (75 → 0), no exclusions in `.golangci.yml`.
- [ ] Check the libsecret sign-in on the real desktop (only Ubuntu build and a fake server tried).

### Now: Minimax late start, its window on the chart, calm panes (2026-11-29)

- [x] "Trading does not start at once": found on the real server. With
      `history` 0 the window (512 s) must fill first, then the robot waits
      for a dip of `depth` dB: 20 dB never comes in a smooth spectrum of
      wavelets (0 trades in 60000 ticks; `depth` 3: line after 513 s,
      first deal after 715 s).
- [x] A robot tells what it waits for (`robot.Status`): amber pill "Waits
      for ..." in its strip; `first` of a robot record is the time of its
      first deal.
- [x] The window Minimax works on is a shaded area of the chart from its
      oldest sample to the tick it works on (`robot.Area`), moving with
      every tick.
- [x] A zoom or a scroll of the prices does not touch the panes of the
      spectra (FT indicator, pane of a robot): they have their own axis;
      the pictures of a robot show its last state.
- [x] Short descriptions of the FT indicator and of Minimax.
- [x] Robot Inputs shows an input only when its mode uses it (`cycles`
      with wavelets, `clock` with ticks, `least` with a window in time).
- [x] Rule in AGENTS.md "Stands": a check needed more than once is saved
      as a stand. `deskcheck` prints `start <robot>: ...` for any inputs
      and no longer fails on a robot that waits.
- [x] Minimax without a filter looked at its spectrum on every tick (a
      waiting robot with wavelets: the replay of 60000 ticks took 40 s
      instead of 3 s): now every `refit` samples.

### Now: short chips of indicators and robots, remove buttons (2026-11-29)

- [x] A chip of the legend is short, in a pane and over the prices: a
      short name and the values (`FT 2h -41 dB 6.1 min`, `Minimax -33 dB
      1.08825 8 s · filter 53 s`); the rest is in the hints of the name
      and of the values.
- [x] Remove button (trash) on the chip of an indicator and of a robot
      and in the strip of a robot; removing asks first, an indicator too.

### Now: order in the inputs of Minimax (2026-11-29)

- [x] Robot Inputs and Attach Robot show the inputs of Minimax in sections
      (Window, Spectrum, Smoothing, Trading; `robot.Input.Group`), each
      with the number of the inputs in use.
- [x] Fourier or wavelets is one choice at the head of Spectrum; the
      inputs of the chosen transform follow it.
- [x] Smoothing is a section of its own; filter "No smoothing" (`family`
      3, `FamilyNone`): the robot trades the turns of the price itself and
      begins at once.
- [x] The chip of a robot on a chart has a button "Inputs of the robot".

### Now: noise band of Minimax, a Schmitt trigger (2026-11-29)

- [x] Noise of the window: its prices without the restored price; the
      largest rise and fall, times the input `band` (1.2), are the levels
      over and under the filtered line.
- [x] The entry is a Schmitt trigger: the price over the upper level or
      under the lower one switches the robot, the turn of the line trades
      only with `band` 0. Ask for a buy, bid for a sell.
- [x] Input `entry`: 0 follows the breakout, 1 trades the return.
- [x] The window of the robot on the chart is two lines at the levels
      (`Area.Set(time, start, upper, lower)`), shaded only without a band.
- [x] Status "Waits for the price to leave the noise band"; stands:
      scenes `chart-test-robot-band*`, deskcheck checks the band.

### Now: levels of Minimax as lines, filled band, stops (2026-11-29)

- [x] The upper and the lower level are two lines over time (a point with
      every sample), they run with the trading (`Plot.Fill`).
- [x] The space between the levels is filled along the whole chart; the
      window of the robot is the stretch of the band in another color.
- [x] Stop loss by a multiplier of the noise (`guard` 0.5) from the entry
      price: `stops` none, fixed or trailing (default).
- [x] Take profit `takes`: none, fixed or trailing (default): target
      `take` 2 x noise, then the stop follows at `back` 0.25 x noise.
- [x] Entry after a stop is a mode (`again`): back inside the band
      (default), the other side only, at once.
- [x] Inputs dialog: section Protection.

### Now: speed of the animation of charts and Market Watch (2026-11-29)

- [x] Settings → Charts gets the group Animation before Market Watch:
      Speed Off / Slow (old times) / Normal (twice as fast, default) /
      Fast / Custom; the sliders Appearing (450 ms before), Moving
      (120 ms), Price Scale (glide, 160 ms) show only for Custom; Easing.
- [x] Market Watch quote highlight gets the same list of speeds; Stays Lit
      and Fades show only for Custom.

### Remarks found on the way

- [ ] lib/go-setjmp/example_test.go prints the whole text of an error in
      `// Output:` (`setjmp.Set failed: captured frames ...`): kept, it is
      the documentation of the library and both levels are its own text.
- [ ] Reasons of skipped files (`unknown file format`, `symbol is not
      recognized`) and lines of a journal are compared as whole texts in
      the tests: they are constants of the same package, not errors.
- [ ] X6 (scheme editor): the shape "rect" gives every `<text>` of a node the
      attributes of its selector `text` (refX and refY 0.5, anchor middle), so
      the texts of a block are placed with `refX`/`refY`, never `x`/`y`; the
      tool `node-editor` of X6 does not open here (the field of an edit in
      place is our own HTML over the canvas); the minimap draws a copy of the
      scheme, so a selector of a test must start at `.scheme-surface`.
- [ ] A theme writes `document.body.className` anew: a class that is not of
      the theme lives on the root element (`.scheme-flat`).
- [ ] Stand: `keys-debug` failed once in a full run and passed alone three
      times (a race under load, not looked into).
- [ ] Keys: menus of menu.js open in the document of their target now,
      but a modal dialog (its own window or not) stays in the top layer
      above them. The keyboard editor uses buttons on the rows.
- [ ] Dock windows: WebKitGTK has no window.open, so no windows there; a
      browser may block a window opened by a drag (no user activation).
- [ ] Dock windows: they are children of the main window (always above
      it, minimized with it); independent windows are an option.
- [ ] Dock windows: the drop zones of a window moved over another one are
      25% of the group (workbench.dropPlace), not the dockview overlay.
- [ ] Dock windows: charts in a window while the main window is
      minimized (requestAnimationFrame of the main page) not checked.
- [ ] Keys: the commands of the scheme (Undo, Redo, Delete Selected,
      Select All) are in the palette too and act on the last scheme.
- [ ] Keys: no export or import of the rules of the user (the JSON view
      of VS Code); they live in the storage of the browser only, so the
      desktop window and a browser keep their own keys.
- [ ] Keys: Cmd of a Mac is not read as Ctrl (X6 had meta+z); the program
      runs on Linux and Windows.

- [ ] Minimax stop of 0.5 x noise is knocked out by the noise itself on
      the stand's ticks (1208 trades, -11, against 479 trades, +197
      without stops). Tune `guard` on real ticks with the user.
- [ ] The stops of Minimax are not drawn by the robot: the chart shows
      the stop of an open position only as its position line.
- [ ] Minimax with a band closes a position only by the opposite switch
      or the stop loss. Ask the user whether the turn of the line or the
      return into the band should close it too.
- [x] The chart shows the levels of the band over time: two lines of the
      robot, `Area.Set` takes no levels any more.
- [ ] The filled band is one polygon per bar: at a dense zoom the window
      stretch looks striped. One polygon per stretch would be calmer.
- [ ] The restored price of Minimax is an inverse Fourier transform in
      both modes: there is no inverse of the running wavelets. With
      wavelets and a band the robot computes both spectra.
- [ ] Robots saved before Minimax 2.2 get `band` 1.2 by default and trade
      by the band, not by the turns: set `band` 0 to keep the old trading.
- [ ] No band of the noise with "No smoothing" (no filter period, so no
      restored price): a band in points could serve there.
- [x] Minimax started at the very beginning of the test data has no history
      to take (`0 ticks of the history taken`) and waits for its window:
      the input `least` lets it begin on a part of the window (50: a half).
- [ ] Desks saved before 2026-11-29 keep the Minimax input `window` as a
      number of samples: it is read as seconds now (512 samples became
      512 s). Check the saved robots once, or reset their inputs.
- [ ] Robot inputs are plain numbers: a span of time is typed in seconds.
      Let an input have a kind "duration" and take `10m`, `1h` like the
      FT indicator does.
- [ ] Minimax asks for the history by the number of ticks. A calm market
      needs fewer ticks than asked, a busy one more than `samples`: ask by
      time (`CopyTicksRange`) when the robot knows the time of the terminal
      before the first tick (`TimeCurrent` is not bridged).
- [ ] The spectrum of Minimax costs about 57 us per tick (600 frequencies
      x 512 cells every 16 samples): the replay at full speed is bound by
      it. An FFT over the cells or fewer points would make it several
      times cheaper.
- [ ] Minimax with a full window still waits for the first turn of its
      filtered line (151 ticks at a filter period of 205 s). Idea: an
      input "first trade at once by the direction of the line".
- [ ] `desk.Manager.Step` saves `desk.toml` and the replay file on every
      step (3-4 ms now, grows with the journal of events); the keeper saves
      the replay every 5 s anyway.
- [ ] A redraw of a chart after a step takes 60-190 ms in Chromium (every
      indicator is computed again, `deskcheck` allows 400 ms); a step
      itself answers in 3-4 ms. Compute only the tail of the indicators.
- [ ] A snapshot of a terminal is about 93 KB of JSON per step and per
      poll (journal and deals of 200 lines each): send changes only.
- [ ] A running replay does not keep its cursor on the screen; only a
      replay that stands is brought into the window.
- [ ] Keyboard shortcuts of the replay (step, start, pause) are missing.
- [ ] `TestRemote_Scenario` has a data race under `-race` (fields of the
      test are read across goroutines).
- [ ] `CopyRates` and the other Timeseries functions are not bridged; the
      MQL5 side of `CopyTicks` is not compiled in MetaEditor yet.
- [ ] `catalog.ReadQuotes` allocates a few strings per call, so a history
      read of an emulator is not free of allocations.
- [ ] Which inputs show in "Robot Inputs" and their choices are written
      in the UI (`INPUT_WHEN`, `INPUT_CHOICES` of `deskdialogs.js`): the
      `Program` of a robot should tell them.
- [ ] The emulator still keeps the spectra of the past and answers
      `/spectra?at=`; the chart no longer asks. Remove it, or give the
      past state a button of its own ("show the robot at this moment").
- [ ] The FT indicator with a fixed window (not "screen") still follows
      the right edge of the screen, so a scroll changes it (a zoom about
      the right edge does not).
- [ ] Default `depth` 0 fits wavelets; a `depth` over about 6 dB with
      wavelets waits very long. Warn in the dialog or in the journal.
- [ ] Stand scene `chart-test-robot-waits`: the mocked pane still shows a
      picked period although the robot waits for a dip.
- [ ] `scripts/stands/deskcheck.js`, `scripts/stands/uishots/mock.js` have a few lines
      longer than 120 characters from before.
- [ ] The still panes and the shaded window are checked in Chromium of the
      stands only, not in WebKitGTK and Electron.
- [ ] The chip of the FT indicator with the window of the screen reads
      "FT Visible area": a shorter word for that window ("screen")?
- [ ] A robot with two panes has two chips with the same name; only the
      hint tells the panes apart.
- [ ] Hints of the chips are plain `title` texts: they show after a delay
      and not on a touch screen.
- [ ] Minimax without smoothing on every tick makes a deal at nearly every
      turn of the bid (19743 trades in 60000 ticks of the stand, the spread
      is paid each time). A dead band in points for the turn of the price?
- [ ] The choices and the conditions of the inputs are still tables of the
      UI (`INPUT_CHOICES`, `INPUT_WHEN`, `MINIMAX_PLAIN`); only the group
      comes from the program.
- [ ] The chart indicator FT has three filters; "No smoothing" exists only
      in Minimax (a new robot takes the filter of FT, never 3).

## Series database (`pkg/database/series`)

### Engine

- [ ] Store fixed-size records. The record size is set when the database is
      created; by default a record is `quote.Tick` (time stamp + Ask/Bid
      price), but it may be any other fixed-size structure.
- [ ] Every record starts with an 8-byte native-endian `uint64` key (time
      stamp in microseconds); keys are compared as numbers, not bytes.
- [ ] Optimize for sequential write and sequential read; incoming records
      are usually already sorted by key.
- [x] Inserts into the middle of the database are rare; supported since
      version 2 (see "Step 5").

### Storage layout

- [ ] Create a database in a given directory.
- [ ] Store data in files inside that directory.
- [ ] Keep a database config file in TOML format in the directory, with all
      database parameters as keys (file size, record size, ...).
- [ ] Name each data file by the key of its first record in microseconds,
      decimal, zero-padded so that all file names have the same length
      (e.g. 20 digits for `uint64`).

### Parameters

- [ ] Data file size is set when the database is created.
- [ ] Default data file size is 2 MiB; it is also the maximum file size.
- [ ] Record size is set when the database is created; default is
      `quote.Tick` size.

### Step 1: Write (append)

- [ ] `Write(records)` takes a slice of records with increasing keys.
- [ ] The engine picks the target file itself: maps the last file, grows it,
      copies records in.
- [ ] When a file reaches the size limit (2 MiB by default), start a new file
      named by the key of its first record.

### Step 2: Index and seek

- [ ] Build an in-memory index of all data files in the database:
  - start key from the file name;
  - record count from the file size divided by record size.
- [ ] `Seek` finds the data file for a given key by binary search over the
      index.

### Step 3: Read

- [ ] `Read(key, buffer)` takes a `uint64` key and a caller-provided buffer.
- [ ] Find the file by the index, then binary search inside the mapped file
      for the first record with key greater than or equal to the given key.
- [ ] Copy as many records as fit into the buffer, continuing into the next
      files if needed.
- [ ] Return the number of records read; it may be less than requested at the
      end of the database.
- [ ] Map data files into memory (mmap) instead of `read` calls and extra
      allocations.
- [ ] TODO: Later consider returning mapped regions directly (zero copy),
      including a list of regions when the range spans several files.

### Step 4: Open flags and locking

- [x] One constructor `New(path, mode, config)` instead of `Create` and
      `Open`; `Mode` constants alias `os.O_*` (`ModeReadOnly`,
      `ModeWriteOnly`, `ModeReadWrite`, `ModeCreate`, `ModeExclusive`,
      `ModeTruncate`).
- [x] Read-only databases cannot be created or truncated; `Write` fails on a
      read-only database and `Read` fails on a write-only one.
- [x] `ModeTruncate` removes all data files and keeps the config.
- [x] Exclusive lock file `series.lock` (`flock`): one owner at a time;
      the kernel releases it if the process dies; `Free` removes it.
- [ ] Shared lock mode: many readers at once, or a single writer and no
      readers.

### Step 5: Middle writes and compaction

- [x] Database version 2 (`version` key in `series.toml`): every data file
      starts with a 16-byte header (magic `mboxseq1`, index of the first live
      record). Version 1 databases open read-only as is and are upgraded on
      the first writable open.
- [x] Data files are preallocated to `file_size` at once (sparse, zero
      filled by the OS); the record count is not stored: on open it is found
      by binary search, a record with key 0 is empty. Key 0 is therefore
      not allowed in `Write`; a shrunk file gets its tail zeroed.
- [x] A write whose first key is not greater than the last key is merged into
      the database: equal keys replace records in place; a file is split in
      two when new records fall inside it (the tail is copied to a new file);
      records from the head of the next file are moved into the previous file
      when they fit, and the next file is trimmed by moving the header offset
      (no data shift). A trimmed file is renamed to its new first key.
- [x] Recovery on open: files are ordered by their first live key; records
      that repeat the previous file are trimmed, empty files and `*.tmp` files
      are removed.
- [x] Compaction runs in a background goroutine 5 s after the last write
      (`CompactDelay`); `Compact()` runs it synchronously. It merges runs of
      adjacent small files whose records fit into one file (`file_size`) and
      leaves the rest alone. Each group is built under the read lock into a
      `*.tmp` file and swapped under the write lock; the group is dropped if a
      write happened in between.
- [x] `Check()` verifies the in-memory index against the files (order, header,
      size, writer).
- [x] Stress test (`make stress`, tmpfs, `-stress.duration`, `-stress.seed`)
      compares the database with an in-memory model under concurrent readers,
      inserts, overwrites, reopens and compaction.
- [x] `Sync()` flushes dirty files (`msync` for mapped files, store and
      `fsync` for packed files) and the directory.
- [x] Optional write batch: `NewBatch()` allocates a fixed buffer
      (`batch_size`, one file by default); `WriteBatch`/`ReadBatch` take it,
      `Write`/`Read` pass nil. The buffer is flushed when it is full, after
      `batch_count` records, after `batch_timeout` (1 s), before the last file
      overflows and before a read through the same batch.
- [x] Compression (`compression = "zstd"` or `"s2"`, `none` by default):
      data files are kept packed on disk (header `mobxzstd` for zstd or
      `mobxs2s2` for S2: count, first key, last key, raw size, then the raw
      records compressed as is; the database knows nothing about the record
      format) and unpacked into memory buffers on demand. Writes go to the
      buffer and mark it dirty; dirty files are packed and written
      `compression_delay` (5 s) after the last write, on `Sync()` and on
      `Free()`. At most `cache_files` (16) buffers stay in memory (LRU).
      `compression_level`: `fastest` (default), `default`, `better`, `best`.
      Each file keeps its own algorithm, so switching it is lazy; a writable
      open packs mapped files or unpacks packed ones when compression is
      turned on or off. zstd compresses better, S2 is about 2x faster.
- [x] The record size is set explicitly in `Config.RecordSize`: it is
      required on create, 0 on open takes the stored size, a different size
      is an error. The database knows nothing about the record format.
- [x] Optional journal (`journal = "sync"`, `none` by default): every write
      is appended to `series.journal` as a block (magic `jrnl`, length,
      CRC32C, records) and fsynced before the data files change. Records
      moved between files by middle writes are journaled too. A checkpoint
      (`Sync()`, `Free()`, `compression_delay` after the last write, or a
      journal over `journal_size`, 64 MiB) syncs data files and empties the
      journal. On open the journal is replayed up to the first bad block;
      mapped files are scanned linearly for torn tails first. A read-only
      open refuses a non-empty journal. Compaction syncs the merged file and
      the directory before removing sources when the journal is on.
- [x] Sequential reads prefetch the next `Config.Prefetch` files (runtime
      option: 0 is off, N files, `PrefetchAuto` = -1 picks by codec: none 2,
      zstd 3, s2 min(NumCPU, 8)). Raw files get `madvise(MADV_WILLNEED)`,
      packed files are decoded by background goroutines into the cache.
      Readers wait for a file being decoded; writers wait for prefetchers.
      Measured on 20 cores: S2 cold reads 1.6 -> 8.6 GB/s at depth 8.
- [x] New databases use S2 compression by default (`compression = "default"`).
- [x] Database version 3 (lazy open): `New` only lists file names; a file
      is opened (header read, mapped or queued for decoding) on its first
      access. A file name is the lower bound of its keys; reads find the file
      by binary search over names and move the key past the last returned
      record, so duplicates left by a crash are skipped. Every data file
      starts with a 16-byte uncompressed header: codec magic (`mobxseq1`,
      `mobxzstd`, `mobxs2s2`) and, for packed files, the size of the live
      records. Raw files keep no offset: readers skip a head of `0xFF..FF`
      keys and stop at the zero tail; key `0xFF..FF` is reserved.
      Packed files store only live records. A database may mix codecs; the
      configured codec applies to new and compacted files.
- [x] `Count()` removed: nobody needs it and it read every file.
- [x] No repair scan on open: with the journal off, damaged files after a
      crash are accepted; with the journal on, recovery opens all files, cuts
      keys that reach into the next file and replays the journal.
- [x] Compaction checks only files touched by writes (a flag in the file
      entry) and their neighbours.
- [x] `series.toml` without `version` is refused as damaged, another
      version as unsupported; no upgrade code until the format settles.
- [ ] TODO: Region locks instead of the global lock, if compaction pauses
      become noticeable.
- [ ] TODO: Huge databases map every file; `vm.max_map_count` (65530 by
      default) limits a database to about 128 GiB with 2 MiB files.

### Step 6: Series, identity and log

- [x] The package is `pkg/database/series` (it was `sequence`); a database
      keeps `series.toml`, `series.lock` and `series.journal`.
- [x] Database version 4: `series.toml` holds `uuid` (made when the database
      is created), `provider` (short name) and `symbol` (in the letter case
      it was recognized with). A data file header is 32 bytes: codec magic,
      packed size, UUID of the database. The journal starts with a 24-byte
      header (magic `mobxjrnl`, UUID); the lock file holds the UUID as text.
- [x] A data file or a journal with another UUID is not ours. A writable
      database removes it and logs a warning (a data file is emptied and
      keeps its name, so the list of files of a reader stays valid); a
      read-only database skips it. The check runs when the file is first
      read, not when the database is opened.
- [x] A folder with the old `sequence.toml` is refused as the old format:
      remove it and import the data again.
- [x] `pkg/log`: `Logger` (`Debug`, `Info`, `Warn`, `Error`, `Panic`,
      `Enabled`), `NilLogger` and `NewLogger(writer, level)`. `Config.Log`
      passes it to a database: every error of the database API and of its
      background work (compaction, flush, prefetch, batch timer, `Free`)
      goes to the log. `Catalog.SetLog` hands it to every database; the
      program logs to stderr (`metabox.log`) from level `INFO`.
- [ ] TODO: Show warnings and errors of the log in the UI.

### Step 7: Record count and status

- [x] Database version 5: the second field of a data file header is the
      record count of the file (it was the packed size in bytes). A raw
      file updates it on every write; a packed file gets it when it is
      stored. The records stay the truth: when a file is opened for
      writing, a stale count (after a crash) is corrected. Version 4
      databases are refused: import the data again.
- [x] `Database.Status()` returns `Status` (path, files, packed files,
      skipped files, records, data size, file size, disk size, time of the
      last change). A background pass reads the directory and the file
      headers only and takes no lock of the database; callers that arrive
      during a pass share its result. Files that vanish or belong to
      another database are skipped; the numbers are approximate while the
      database is written (a packed file is counted after it is stored).
- [x] `Catalog.SymbolInfo` returns `count` and `database` (path, UUID,
      version, compression and level, record size, files, records, sizes,
      time of the last change). `POST
      /api/{kind}/providers/{provider}/symbols/{symbol}/folder` opens the
      folder of the database in the file manager (local server only).
- [x] UI: the Symbol block of the Test Data view shows the folder (a link
      that opens it), compression, ratio, size, files, time of the last
      change and the format.
- [ ] TODO: First and last key of a database in `Status`.

## Web interface (`pkg/gui/web`, `pkg/server`)

- [x] Serve the web interface from the `metabox` executable on HTTP port 8800.
- [x] Embed files from `pkg/gui/web/` into the binary; show a test page for now.
- [x] MetaTrader-like layout: navigator on the left with "Test data" and
      "Real-time" tabs, chart and quote table on the right.
- [x] Dialogs to create a test data provider and to import a symbol; the
      file format is detected automatically (see Import).
- [x] VS Code-like workbench on dockview 8.8.3 (MIT, vendored in
      `pkg/gui/web/vendor`, no npm build): draggable and dockable panels, splitters,
      floating windows, menu bar, context menus with split commands,
      command palette (F1), panel colors, themes, saved layout.
- [x] Demo mode switch (Settings → Miscellaneous, on by default): without
      the demo the desk shows only what the server has (test data, charts,
      terminal emulators and their robots); the generated terminals, robots,
      test runs, trades and chart marks are gone and the tester is hidden.
- [x] Delete test data: a symbol or a whole provider (`Delete…` in their
      menus and in the Symbol block). The dialog asks: delete all files
      (default) or remove from the list only, then the folder moves to
      `<data>/removed/<kind>/<provider>/<symbol>` (`catalog.RemoveSymbol`,
      `catalog.RemoveProvider`, `DELETE /api/{kind}/providers/{provider}
      [/symbols/{symbol}][?files=keep]`, loopback only).
- [x] Pauses and spikes on charts: a tick chart cuts out every pause of an
      hour or more (`TimeGaps`, `catalog.QuoteGaps`, `GET .../gaps?least=`),
      a pause is a notch on the time scale of tick and candle charts, the
      price scale ignores short spikes (`ChartStudy.calm`), a chart opens
      with the last month. Switches: Settings → Charts.
- [x] Import shows a table of what it writes: symbol, provider, format,
      data, files and records per database, the row of the current file is
      marked (`JobStatus.Entries`, `JobStatus.Active`).
- [ ] Real-time tab: real-time quote sources.
- [ ] Decide what else the web interface does.

## Import (`pkg/market/imports`)

- [x] `Factory.Detect(name, head)` passes the first 1 KiB of a file to every
      importer; an importer fits when it decodes those lines without errors.
      Several matches are shown to the user to choose from.
- [x] Each importer describes itself with `Info`: provider, website, markets,
      data kinds, delimiter, time format, time zone, documents and a format
      version (`v1` by default, see `quote.Version`).
- [x] Formats listed in `pkg/market/quote/import.go`: Dukascopy, HistData,
      TrueFX, MetaTrader 5, NinjaTrader 8, QuantConnect LEAN, Kibot,
      Polygon.io / Massive trades and quotes, Databento, Binance, Bybit,
      Kraken, Tardis.dev trades and quotes, Finam, MOEX order log.
- [x] Decoding does not allocate per line (`AllocsPerRun` test).
- [x] Web: the format is detected when a file is chosen; Help, Supported
      Import Formats shows all formats.
- [ ] Time zone option for MetaTrader 5 (broker time) and NinjaTrader
      (treated as UTC now).
- [ ] Old Bybit files in descending order; old 3-column Kraken files; LEAN
      quote ticks; Binance aggTrades; Finam files without a header.
- [ ] Read gzip and ZIP archives directly.

### Symbol dictionary (`pkg/market/imports/symbols`)

- [x] Recognition table like `mime.types`: currencies, metals, crypto assets,
      futures roots, CFDs and stocks in `~/.config/metabox/symbols.toml`. The
      built-in copy `defaults.toml` is embedded and written there on the first
      start. Origins: `builtin` (restored from the program on load),
      `download` (replaced by updates), `user` (kept as written).
- [x] `Classify(path)` splits the path into words, drops extensions,
      stopwords and broker suffixes, and recognizes currency and metal pairs,
      crypto pairs, futures (`ESZ4`, `Si-12.24`), CFDs with aliases and
      stocks. Score: file name 60, folders 40, 30, 20, 10 (4 levels), +20
      when found in several parts; stocks count half and only in the file
      name and the two nearest folders.
- [x] Updates: ISO 4217 list from SIX (currencies and metals), Binance
      `exchangeInfo` (crypto), NASDAQ Trader symbol directory (US stocks).
- [x] API: `GET /api/dictionary`, `GET /api/dictionary/symbols/{category}`,
      `POST /api/dictionary/symbols/{category}/update`,
      `GET /api/dictionary/classify?path=`, `POST /api/dictionary/reload`.
- [x] Web: Tools, Symbol Dictionary (Ctrl+Alt+D) with a tab per category,
      filter, Update button and a path check field. The import dialog fills
      the symbol from the dictionary when the decoder finds none.
- [ ] Check the Binance download from a real network (the
      `data-api.binance.vision` mirror was not reachable from the build
      environment).
- [x] Use `Classify` in the archive and directory import (`/api/import/scan`).

### Import from disk (`pkg/market/imports/walker`, `pkg/catalog`)

- [x] `walker.Walk` streams a folder, ZIP, TAR, gzip and bzip2 (nested up to
      4 levels; a ZIP inside a stream is copied to a temporary file). Hidden
      files and `__MACOSX` are skipped. Nothing is loaded into memory whole.
- [x] `Catalog.Scan` reads the first 1 KiB of every file, detects the format
      and the symbol (decoder symbol first, then `Classify` of the path, in
      the dictionary form) and groups files by symbol and format; a symbol
      that already exists in the provider (case-insensitive) is extended.
- [x] `Catalog.StartImport` runs one background job: files are written in
      batches of 4096 ticks, equal keys replace records, a failed file is
      reported and skipped; status and cancel by job id.
- [x] API: `GET /api/files?path=`, `POST /api/import/scan`,
      `POST /api/import/run`, `GET /api/import/jobs/{id}`,
      `POST /api/import/jobs/{id}/cancel`. The server listens on
      `127.0.0.1:8800` only, because `/api/files` lists the disk.
- [x] Automatic import (`"auto": true`, the default Import button): one pass
      as files lie in the folder or archive; each file is detected and
      written at once; unknown formats and symbols are skipped and listed.
- [x] Web: File, Import from Disk (Ctrl+Alt+F): folder browser, Import (one
      pass) or Preview (editable plan), progress with Stop.
- [x] Names (2026-11-27): a provider is kept by its short identifier and
      shown by its full name; a symbol is composed from the dictionary
      entries as they are spelled there (`symbols.Database.Spell`), a symbol
      the dictionary does not know is shown in upper case. The folder of a
      database is always lower case: `catalog.SymbolName` turns it back
      into the symbol.
- [x] Provider of an import (2026-11-27): every importer names its provider
      (`imports.Info.ProviderID`). An import without a provider (`"provider":
      ""`, the default "Detect automatically") files every symbol under the
      provider of its file format and creates the provider when needed;
      `PlanGroup.Provider`, `Plan.Stored`, `ImportGroup.Provider`,
      `JobStatus.Providers`.
- [x] Do not merge symbols (2026-11-27, `"separate": true`, off by
      default): data of a symbol that exists goes into a new database
      `<symbol>@<yyyymmdd>[-<n>][.<timeframe>]` (`catalog.VariantName`);
      otherwise it is added to the existing one, the single file upload
      too. The tree marks a database as `default` or by its import date.
- [x] Web: a provider is created by a form (name, identifier, kind,
      website, markets, description), also as a copy of an existing one;
      identifiers are unique. The catalog of user providers is still kept
      in the browser.
- [ ] Keep the cards of user providers on the server, not in the browser.
- [ ] Preview of a TAR.GZ archive reads it twice (scan and import).
- [ ] Choose the format in the plan when several importers fit a file.
- [ ] Upload from another computer (`webkitdirectory`) if the browser is not
      on the server.
- [ ] MOEX futures list from ISS; price level check to reject false
      candidates.

### Candles and ticks (`pkg/market/imports/candles.go`, `pkg/catalog`, `pkg/gui/web`)

- [x] Data is stored in the type of its format: ticks as `quote.Tick`
      (24 bytes), candles as `quote.MqlRate` (64 bytes, key = bar open time in
      seconds). Candles are never turned into ticks and back.
- [x] `TickImporter` / `RateImporter`; `Stream.Read` for ticks,
      `Stream.ReadRates` for candles (equal or older bars are skipped).
- [x] Candle formats: MetaTrader 5 bars (also `<DATETIME>`), MetaTrader 4
      history CSV and HistData MetaTrader M1, HistData ASCII M1 (also
      NinjaTrader minute bars), Finam and Stooq `<TICKER>,<PER>,...` bars,
      Dukascopy candles (GMT and local time), Binance klines, Kibot bars,
      generic OHLC CSV with a header (Yahoo, Stooq).
- [x] Timeframe is detected from the smallest step between bars; a candle
      database is named `<symbol>.<timeframe>` (`eurusd.m1`, `spy.d1`).
- [x] API: `GET .../symbols/{symbol}` (data, timeframe, count, first key),
      `GET .../symbols/{symbol}/candles?from=<seconds>&count=`.
- [x] Chart on Apache ECharts 6.1.0 (`pkg/gui/web/vendor/echarts.min.js`, Apache
      2.0): candlesticks for candles, bid and ask lines for ticks, crosshair
      with tooltip, wheel zoom, drag, slider, next page loads at the right
      edge; the quotes table shows OHLC or bid and ask.
- [x] Candles from ticks on the fly (`pkg/market/bars`): the client asks
      `.../candles?timeframe=m5`, the server builds bars from bid while it
      reads ticks (open first, high max, low min, close last, TickVol =
      tick count); nothing is written to disk. Timeframes m1, m5, m15, m30,
      h1, h4, d1, w1 (week starts on Sunday), mn1 (calendar month). A
      candle database returns only its own timeframe.
- [x] Binary quotes over HTTP: little-endian `float64` records ready for
      ECharts (`Float64Array` in the browser, no parsing). Ticks
      `time_ms,bid,ask` (24 bytes), candles `time_ms,index,open,close,low,
      high` (48 bytes, `index` comes from `&index=`); header
      `X-Record-Fields`; `&format=json` keeps the old JSON for debugging.
- [x] Chart toolbar: Ticks | Candles toggle for tick databases and an
      interval list (M1 ... MN1); the choice is kept in the panel layout.
      Candles use an index axis, so weekends leave no gaps.
- [ ] WebSocket stream for real-time ticks (binary frames).
- [x] Candle renderer of our own (ECharts custom series): one width for
      all candles, edges snapped to device pixels, no update animation on
      zoom, so the chart does not jitter. Tick lines use minmax sampling.
- [x] Candle styles: Gradient (default), Classic, Hollow, Wick Caps, OHLC
      Bars, Neon, Glass, Capsule, Outline, Pastel, Monochrome.
- [x] Settings dialog (File → Settings…, Ctrl+,; `pkg/gui/web/settings.js`,
      `pkg/gui/web/settings.css`): sections on the left (Appearance, Charts,
      Keyboard), editor on the right; Charts shows a live preview of the
      candle style on random data.
- [x] Settings → Database: database folder with Browse (saved to
      `data_path`, switched at runtime), defaults for new databases (page
      size, cache, prefetch, compression, level, delay, journal) in
      `~/.config/metabox/database.toml`; Save and Reset to Defaults.
- [x] Run Benchmark (`series.Benchmark` in the database folder, 2 GiB of
      synthetic ticks by default): pages 128 KB to 8 MB, prefetch a third
      of the steps past the fastest one, live chart of MB/s per prefetch,
      Cancel, Apply Result (cache = 2 × prefetch). Each page size's test
      database is removed right after it is measured. API:
      `GET/PUT /api/settings/database`, `GET/POST /api/database/benchmark`,
      `POST .../benchmark/cancel`.
- [x] Synthetic ticks (`pkg/market/synthetic`): fixed seed, so every run
      writes byte-identical data; Hawkes arrivals with intraday activity
      and weekend gaps, millisecond timestamps, 5-digit prices, one-sided
      quote updates, bid-ask bounce, volatility clustering, spread that
      widens at the 21:00 UTC rollover. About 150 ns per tick, no
      allocations.
- [ ] Synthetic ticks: news spikes, other symbols (JPY pairs, gold, crypto)
      and checking their compression against real MT5 exports.
- [x] Import dialogs have a New Database tab with the same fields; it is
      shown only when a database will be created and overrides the
      defaults for that import (`database` in the import request).
- [ ] Benchmark progress by polling every 300 ms; move to server-sent events
      if more live views appear.
- [ ] Tick chart is empty when the zoom window falls inside a weekend gap.
- [ ] Candle chart: load older candles when dragging to the left edge (a
      tick chart covers the whole history, see below).
- [x] Server-side thinning of ticks: `GET .../quotes?from&to&step` gives the
      first, the last, the lowest and the highest tick (bid and ask) of
      every bucket of `step` microseconds (`catalog.ReduceQuotes`, 148
      million ticks a second on packed data); `GET .../range` gives the first
      and the last key (`catalog.QuoteRange`). The tick chart asks for
      buckets of about one pixel in tiles of 512 buckets, its time axis
      covers the whole history (`TickDetail` in `pkg/gui/web/series.js`).
- [x] Cache of quotes in the browser (`seriesCache` in `pkg/gui/web/series.js`,
      64 MB, least recently used, keyed by the version of the database):
      tiles of ticks, pages of the table and of candles are asked once.
- [ ] Indicators of a tick chart are computed from the thinned ticks, so a
      period counts points of the screen, not ticks.
- [ ] Reduced candles for a wide window (the timeframe is chosen by hand).
- [ ] Trade markers, text labels and clickable objects with pop-ups.
- [ ] Several charts in one view with linked crosshairs.
- [ ] Candle icon for candle databases in the navigator.
- [ ] Volumes are imported into `MqlRate` but not shown.

## MetaTrader 5 provider (`pkg/market/providers/mt5`)

- [x] Package `mt5` (`interfaces.go`): only `API`, `Handler` and their stubs.
- [x] Package `types` (`mt5/types`): MQL5 types, constants, enumerations,
      structures, `Vector` and `Matrix` from `pkg/ports/mql5/include/mql5book.mqh`.
- [x] `API`: all terminal functions in 30 group interfaces, one file per
      group (`strings.go`, `arrays.go`, `timeseries.go`, `trading.go`, ...).
- [x] `Handler`: event handlers called by the terminal (`OnInit`, `OnTick`,
      `OnCalculate`, ...).
- [x] Types live in the file of the interface that uses them most;
      `vector.go` and `matrix.go` hold the generic `Vector` and `Matrix`.
- [x] `XStub` for every interface: each method panics with
      `types.X.Method is not implemented`; `APIStub` embeds all groups.
- [x] Compile-time checks `var _ X = XStub{}` (rule in `AGENTS.md`).
- [x] Real numeric values for all constants: `types/constants.go`, exported
      from MetaTrader 5 build 6332 by `experts/metabox/constants.mq5`.

## Virtual trading terminal (`pkg/market/providers/mt5/virtual`)

`virtual.Virtual` embeds `mt5.APIStub` and implements `Trading`,
`Account` and `GetLastError`/`ResetLastError`/`SetUserError`. Ticks come from
`Tick(symbol, *MqlTick)`, market depth from `Book(symbol, items)`, trade events
go to the handler set by `SetHandler` and are delivered by `Dispatch()`.

Stage 1. Account, symbols, quotes, selection:
- [x] `Config` (balance, leverage, netting/exchange/hedging, stop out, order
      limit, FIFO) and `Symbol` (digits, tick size/value, contract, volumes,
      stops/freeze levels, calc mode, trade mode, execution, filling,
      expiration and order flags, margin rates, commission, swaps).
- [x] `DefaultSymbol(name)`: FX symbol with market execution.
- [x] Initial deposit as a `DEAL_TYPE_BALANCE` deal; `Deposit(amount)`.
- [x] `OrderSelect`/`OrderGet*`, `PositionSelect*`/`PositionGet*` (copies, as
      in MT5), `HistorySelect`, `HistorySelectByPosition`,
      `HistoryOrderSelect`, `HistoryDealSelect`, `History*Get*`.
- [x] `GetLastError` codes: 4003, 4301, 4751-4758.

Stage 2. Market orders (`TRADE_ACTION_DEAL`), netting and hedging:
- [x] Netting: in, increase (weighted price), out, reversal (`DEAL_ENTRY_INOUT`,
      the identifier stays, the ticket changes).
- [x] Hedging: a new position per deal, close by `position` ticket, partial
      close, `INVALID_CLOSE_VOLUME`, FIFO rule.
- [x] `TRADE_ACTION_CLOSE_BY` with two `DEAL_ENTRY_OUT_BY` deals.
- [x] Execution modes: instant/request (price + deviation, requote),
      market/exchange (server price, optional deviation limit for depth).
- [x] Filling: FOK, IOC, RETURN, BOC by execution mode and symbol flags.
- [x] Market depth: fills walk the book by price; FOK rejects, IOC fills
      partially (`DONE_PARTIAL`); consumed volume is kept until next `Book`.
- [x] Checks: trade mode (disabled, long/short/close only), order flags,
      volume min/max/step, `SYMBOL_VOLUME_LIMIT`, stops level, money.

Stage 3. Pending orders, SL/TP, expiration:
- [x] Limit, stop and stop-limit orders with stops level checks; `MODIFY`,
      `REMOVE`, freeze level (`FROZEN`), `NO_CHANGES`.
- [x] Activation on ticks: buy by Ask, sell by Bid; limit fills at its price,
      stop at market; stop-limit turns into a limit order with the same
      ticket.
- [x] SL by market price, TP by its price; `ORDER_REASON_SL/TP` close orders.
- [x] Expiration: GTC, DAY, SPECIFIED, SPECIFIED_DAY.
- [x] `ACCOUNT_LIMIT_ORDERS`.

Stage 4. Money:
- [x] Margin by calc mode (Forex, CFD, CFD index/leverage, stocks, futures,
      bonds), margin rates by order type, `SYMBOL_MARGIN_INITIAL`, hedged
      margin (`SYMBOL_MARGIN_HEDGED`, longest leg).
- [x] Profit by calc mode, conversion to the account currency through FX
      symbols (direct by Bid, inverse by 1/Ask).
- [x] `OrderCalcMargin`, `OrderCalcProfit`, `OrderCheck` (balance, equity,
      profit, margin, free margin, level after the operation).
- [x] Stop out (percent or money): closes the most losing position first.
- [x] Swaps at day rollover: points, currencies, interest; triple day.
- [x] Commission per lot per deal.

Stage 5. Events:
- [x] `OnTradeTransaction`: ORDER_ADD, DEAL_ADD, ORDER_DELETE, HISTORY_ADD,
      ORDER_UPDATE, POSITION, REQUEST; `OnTrade` once per batch.
- [x] `OrderSendAsync` returns `PLACED` and `request_id`.
- [x] Tick processing without heap allocations (`TestTick_Allocations`).

Next stages:
- [ ] Trading sessions and `MARKET_CLOSED`; `SYMBOL_ORDER_GTC_MODE`.
- [ ] Pending limit orders filled against the depth; RETURN remainder stays
      in the book; order queue position.
- [ ] Execution delay and slippage model; `ORDER_STATE_REQUEST_*` states for
      async requests.
- [ ] Maintenance margin, margin call event, FORTS specifics.
- [ ] Swap modes with position reopen; commission modes (percent, daily,
      monthly) and `DEAL_FEE`.
- [ ] `LIMIT_POSITIONS`, `CLOSE_ORDER_EXIST`.
- [x] `Symbols` on `Virtual`: `SymbolsTotal`, `SymbolName`, `SymbolSelect`,
      `SymbolInfoTick`, `SymbolInfoInteger`, `SymbolInfoDouble`,
      `SymbolInfoString`.
- [ ] `MarketBook` and the rest of `Symbols` on `Virtual`.
- [x] Replay loop: read test data from the catalog, call the handler
      (`OnTick`, `OnTrade`, `OnTradeTransaction`) - `pkg/desk`.
- [ ] Check against a real terminal: `HistorySelect` selects orders by
      `ORDER_TIME_SETUP`; close-by deal prices; TP fill price.

## Terminal bridge (`proxy`, `direct`, `remote`, `terminal`)

Design and packing rules: `docs/architecture.md`.

- [x] Wire format: header, records, texts, kinds, protocol hash.
- [x] `proxy`: batched calls, deferred results, events, Done packet.
- [x] 45 Trading, 3 Account, 3 Environment, 7 Symbols functions and
      13 events.
- [x] `cmd/mql5gen`: MQL5 side generated from the Go sources (`make mql5`).
- [x] `direct`: DLL entry point with `go-setjmp`; checked from C through cgo.
- [x] `remote`: UDP server without stack switching.
- [x] `terminal`: Go emulator of the MQL5 side on `virtual.Virtual`, direct, UDP and
      loopback (in-process) links.

### Next steps

- [ ] Compile the MQL5 includes and experts in MetaEditor, fix what it reports.
- [ ] Build `metabox.dll` (`make mt5expert`, needs mingw-w64) and run it in a terminal.
- [ ] Check `go-setjmp` on Windows.
- [ ] Generate the Go glue (`Defer`/`Get`, terminal executors) with `mql5gen` too.
- [ ] Split packets larger than one UDP datagram; retry on loss.
- [ ] Add the other interfaces (MarketBook, Timeseries, the rest of Symbols) to the proxy.
- [ ] Recompile the MQL5 experts after the Symbols group: the protocol hash changed.
- [ ] Map `OnCalculate` arrays.

## Robots and terminal emulators (`pkg/robots`, `pkg/desk`)

Design and the HTTP API: `docs/architecture.md`.

- [x] `pkg/robots`: library of robots (`Catalog`, `Find`, `New`), inputs with
      defaults, a journal interface.
- [x] Robot `ma-cross`: two moving averages on its own bars, open with stop
      loss and take profit, close on the opposite signal, trailing stop.
- [x] `desk.Emulator`: virtual trade server + replay of test data + robots
      behind a loopback bridge; model clock with a speed; no allocation per
      tick.
- [x] Test data of a terminal is chosen at creation: providers and symbols
      (`Source`); ticks and candles (four ticks per candle).
- [x] `desk.Manager`: several terminals, stored in `terminals.toml`.
- [x] HTTP API `/api/desk`: terminals, manual trades, robots.
- [x] Web: "Terminal emulator" in the Add Terminal dialog with a choice of
      providers and symbols; quotes, positions, orders, deals, robots,
      journal and charts of an emulator come from the server.

- [x] State over a restart: `replay.toml` keeps the played ticks and the
      events of every terminal (`desk.Replay`, `Emulator.Resume`), a
      restarted terminal replays up to its tick and goes on.
- [x] Start of the replay at a chosen moment (`Settings.Start`).
- [x] Web: robot strip on a chart (state, inputs, profit, equity, stop and
      start); on a chart of test data a bench terminal with "Start From
      Here", Start/Pause, speed, deals and replay cursors.

### Next steps

- [ ] "Start From Here" for charts of ordinary terminals (ticks come from
      outside).
- [ ] Test runs of the Tester view on top of `desk.Emulator` at the maximum
      speed, with a report (the runs of the web interface are a demo).
- [ ] Symbol specifications (contract size, margin, currencies) from the
      symbol dictionary instead of the guess by name.
- [ ] Per-robot selection state in `virtual.Virtual` (`PositionSelect` is
      shared by all robots of a terminal).
- [ ] More robots; the other robots of the web library are a demo.
- [ ] Swaps and commissions of an emulator.

## Configuration (`pkg/config`)

- [x] Keep config in `~/.config/metabox/config.toml`.
- [x] `data_path` points to quote data; default is `data` next to the config.
- [x] Data layout: `<data>/<kind>/<provider>/<symbol>/` with lowercase names,
      where kind is `test` or `realtime`, provider is its short identifier
      and each symbol is a series database; a separate import of a symbol
      is `<symbol>@<yyyymmdd>[-<n>]`.
- [x] `database.toml` next to `config.toml` holds the defaults for new
      databases; `catalog.SaveRoot` changes `data_path` and closes open
      databases (refused while an import or a benchmark runs).
- [x] Fix `quote.Time`: `TimeBits = 56` (microseconds up to year 4253, the
      top 8 bits are flags); the catalog still reads the raw 64-bit key.
