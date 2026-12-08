# metabox architecture

## MetaTrader 5 bridge

The bridge lets Go code (an expert written against the `mt5` interfaces) run inside or
next to a MetaTrader 5 terminal. The terminal side is a small MQL5 expert; the Go side is a
`proxy.Proxy` that implements `mt5.API` by sending calls to the terminal.

### Packages

- `pkg/market/providers/mt5`: Package `mt5`: the `API` and `Handler` interfaces and their stubs.
- `pkg/market/providers/mt5/types`: Package `types`: types, constants and group interfaces generated
  from the MetaTrader 5 API.
- `pkg/market/providers/mt5/proxy`: Wire format, call packing and unpacking, deferred results, event
  dispatch. The single source of truth for everything shared with MQL5.
- `pkg/market/providers/mt5/direct`: Transport for a DLL loaded by the terminal. Switches between
  the terminal call and the Go handler with `go-setjmp`.
- `pkg/market/providers/mt5/remote`: Transport over UDP. Go is the server and answers the terminal's
  datagrams.
- `pkg/market/providers/mt5/launcher`: Finds MetaTrader 5 and MetaEditor (Wine prefixes, Windows),
  installs and compiles the MQL5 programs in the data folder of the terminal and starts it with an
  expert. `cmd/mt5run` is its command line (`docs/build.md`, `make mt5`). `Scan` finds every
  `terminal64.exe` in the search paths of the settings (`scan.go`).
- `pkg/market/providers/mt5/terminal`: Go emulator of the MQL5 side on top of any `mt5.API`
  (normally `virtual.Virtual`), with direct, UDP and loopback links. Used by tests and by the
  terminal emulators of `pkg/desk`. `functions.go`, `trading.go`, `account.go`, `environment.go`,
  `symbols.go` and `events.go` are generated; `terminal.go`, `links.go`, `types.go` and `ticks.go`
  (the manual functions) are hand-written.
- `cmd/mql5gen`: Generator: reads the Go sources with `go/ast` and writes the MQL5 side, the Go
  handlers of `terminal` and `proxy/hash.go`.
- `cmd/mt5expert`: Example DLL (`-buildmode=c-shared`) that exports `MetaboxEntry`.
- `pkg/ports/mql5/include/metabox`: MQL5 includes: generated `wire.mqh` (ids, header structs, enum
  converters), `structs.mqh`, `trading.mqh`, `account.mqh`, `environment.mqh`, `symbols.mqh`,
  `timeseries.mqh` (one per `proxy` file), `functions.mqh` (`MetaboxExecute` dispatcher) and
  `events.mqh`, hand-written `packet.mqh`, `bridge.mqh`, `direct.mqh`, `remote.mqh`, `expert.mqh`,
  `ticks.mqh` (the manual functions).
- `pkg/ports/mql5/experts/metabox`: Example experts: `direct.mq5` (DLL) and `remote.mq5` (UDP),
  and `connector.mq5`, the expert of the MetaTrader 5 terminals of the desk; `metabox_udp.dll`,
  the UDP link of `remote.mqh`, lies next to them (the terminal looks for a DLL in the folder of
  the program first).
- `pkg/ports/mql5/dll`: `udp.c`, the source of `metabox_udp.dll` (`make mql5dll`, MinGW-w64).
- `pkg/ports/mql5`: Package `mql5` embeds the connector, its library and the includes
  (`mql5.Sources`), so the server installs them into a terminal without the source tree.

### Source of truth and generation

Everything that must match on both sides lives in Go files of `proxy`, one file per interface:
`trading.go`, `account.go`, `environment.go`, `symbols.go`, `timeseries.go`, `events.go`, plus
`wire.go` (header, record, kinds, constants) and `structs.go` (wire forms of the `Mql*` structs).

- A function id is a `Function` constant: `Function<Method> Function = <number>`. The method
  name must exist in `Trading`, `Account`, `Environment`, `Symbols`, `Timeseries` (package
  `types`) or `Handler` (package `mt5`), or be a manual function.
- Ids: `1` is the return record, `10..` events, `100..` Trading, `200..` Account,
  `300..` Environment, `400..` Symbols, `500..` Timeseries. Values are explicit, so reordering
  never changes the protocol.
- A manual function is listed in `manual` of `cmd/mql5gen/mql5gen.go`: its wire structs, its id
  and its line in the two dispatchers are generated, the code that executes it is written by hand
  on both sides (`MetaboxCall<Method>` in the named `.mqh` file, the method of `Terminal` in the
  `.go` file of the same name). It is the way for a function that does not fit "arguments in,
  values out", and it may have no method of the API at all (`CopyTicksNext`).
- Arguments of a call are `<Method>Request`, results are `<Method>Response`, event arguments
  are `<Method>Message`. A field is the parameter name with the first letter in upper case;
  the return value is `Returned`.
- `make mql5` runs `cmd/mql5gen`. It checks the layout rules below, computes the protocol hash
  (FNV-1a 64 of all struct layouts, function ids, magic and version), writes `proxy/hash.go`,
  the MQL5 files and the call/event handlers of the Go emulator `terminal`. Run it after any change
  of a wire struct or an id.
- MQL5 names are derived: `OrderTypeFilling` becomes `order_type_filling`,
  `EnumOrderType` becomes `ENUM_ORDER_TYPE`, `FunctionOrderSend` becomes `METABOX_ORDER_SEND`.
  A method `XValue` is called as the MQL5 overload `X`.

### Packet

All integers are little-endian. A packet is 8-byte aligned and starts with a 24-byte header:

| Offset | Field | Type | Meaning |
|---:|---|---|---|
| 0 | `Hash` | uint64 | Protocol hash; both sides reject a mismatch. |
| 8 | `Magic` | uint32 | `0x3558424D` ("MBX5"). |
| 12 | `Size` | uint32 | Packet size in bytes, header included, multiple of 8. |
| 16 | `Count` | uint32 | Number of records. |
| 20 | `Version` | uint16 | `2` (ping added). |
| 22 | `Kind` | uint16 | `1` Event, `2` Calls, `3` Results, `4` Done, `5` Ping, `6` Pong. |

Each record has a 16-byte header, then the fixed part (one wire struct), then the dynamic part
(text bytes), padded with zeros to 8 bytes:

| Offset | Field | Type | Meaning |
|---:|---|---|---|
| 0 | `Function` | uint32 | Function or event id. |
| 4 | `Size` | uint32 | Record size, header included, multiple of 8. |
| 8 | `Sequence` | uint32 | Index of the call in its batch; a result repeats it. |
| 12 | `Status` | int32 | `GetLastError()` after the call (Results), error of the event (Done). |

### Packing rules

1. A wire struct is written and read in place, through an `unsafe.Pointer` cast in Go and
   `StructToCharArray`/`CharArrayToStruct` in MQL5. No reflection, no per-field encoding.
2. Fields are sorted by size, largest first: nested structs, then 8-byte, 4-byte, 2-byte,
   1-byte fields. Every field is then naturally aligned and there are no holes, so the layout
   is the same in Go and in MQL5 with any packing setting.
3. The tail is padded explicitly to a multiple of 8: `_ [n]byte` in Go, `uchar reserved[n]`
   in MQL5. `mql5gen` refuses a struct that breaks rules 2 or 3.
4. Sizes: `bool` 1; `Ushort` 2; `Int`, `Uint`, every `Enum*` 4; `Long`, `Ulong`, `Datetime`,
   `Double` 8; `Text` 8.
5. A string is a `Text{Offset, Length uint32}`. `Offset` is counted from the start of the
   record, the UTF-8 bytes follow the fixed part, without a terminating zero.
6. An enum travels as its Go value. MQL5 converts with the generated
   `MetaboxWire<Enum>`/`MetaboxNative<Enum>`; enums with documented values are cast as is.
   Integer properties that hold an enum (`ORDER_TYPE`, `POSITION_REASON`, `ACCOUNT_MARGIN_MODE`
   and others) are converted by `MetaboxWire<Property>Value`.
7. A pointer to an `Mql*` struct is an input (`MqlTradeRequest`) or an output (results). Its wire
   form (`TradeRequest`, `TradeResult`, ...) is nested into the request or response.
8. Buffer sizes are fixed at creation (`proxy.Config`): capacity in bytes and records. A call
   that does not fit flushes the batch first; a call larger than the buffer fails.
9. Strings of events and results are copied into a `utils.Pool` (`pkg/utils`) of the proxy:
   fixed blocks (`Config.Block` bytes, `Config.Blocks` allocated at once), 8-byte alignment, no
   heap allocation. `Proxy.Handle` calls `Free` at the start of every event, so such a string
   is valid until the next event; a robot that keeps one longer stores `strings.Clone(text)`.
   Outside events the robot calls `Proxy.Free` itself. `Proxy.Memory()` reports the current
   and peak usage (peak is updated by `Free`), grown blocks and oversized allocations.
   The emulator side (`terminal`, `virtual`) keeps ordinary interned strings.

### Exchange

1. The terminal packs an event (`OnTick`, `OnTradeTransaction`, ...) into an Event packet.
2. `Proxy.Handle` decodes it and calls the Go handler.
3. Every API call is appended to the Calls buffer and returns at once with a deferred result
   (`DeferX(...)` returns `XResult`). A synchronous method (`X(...)`) is `DeferX(...).Get(...)`.
4. The first `Get` of a pending result flushes the batch: the Calls packet goes to the
   terminal, which runs the calls in order and answers with a Results packet. All results of
   the batch become ready at once and stay valid until the next flush.
5. Void calls (`ResetLastError`, `SetUserError`) never flush. `GetLastError` is answered
   locally: it flushes pending calls and returns the status of the last executed call.
6. When the handler returns, the pending calls and a return record (`Return{Real, Integer}`)
   go to the terminal in a Done packet. The terminal runs the calls and returns the value
   from its event handler.

### Transports

- **direct**: the terminal calls `MetaboxEntry(data, size, capacity)` of the DLL with one
  buffer for input and output. `Direct.Entry` saves the entry point with `JMPBuf.Set` and
  runs the handler. `Direct.Exchange` saves the handler with another `JMPBuf`, jumps back to
  the entry point, and the DLL returns the Calls packet. The next `MetaboxEntry` call carries
  the results; `Entry` jumps back into the handler, which continues from `Exchange`. State that
  must survive a jump lives on the heap. Captured frames must not use `defer` inside loops.
- **remote**: `remote.Server` listens on UDP and accepts datagrams only from the configured
  terminal address. An Event datagram starts `Proxy.Handle`; `Exchange` sends Calls and
  blocks until the Results datagram arrives, so no stack switching is needed. A packet must fit
  into one datagram (65504 bytes); loss is reported as a timeout.
- **ping** (remote only): once a second (`remote.Config.Ping`) the server sends a Ping, a packet
  of one empty record whose `Sequence` is the number of the ping; the expert sends the same bytes
  back as a Pong, with the milliseconds it is in its current event in `Status` of the record (0
  between events; `proxy.SetBusy`, `proxy.ReadBusy`). Neither side checks the hash of a ping, so
  a connector of another version answers too (an old one tells 0).
- **link library** (remote only): MQL5 has no threads of its own (one thread per expert, script or
  service) and no UDP sockets, so `remote.mqh` imports `metabox_udp.dll`. Its thread waits in the
  socket (`WSAEventSelect`) and answers a Ping at once, also while the expert sleeps between its
  events: the round trip is the one of the network (it was up to the timer period, 250 ms, when the
  expert polled its socket in its timer). The thread calls no function of the terminal; the other
  datagrams of the server go to the expert waiting in `MetaboxUdpExchange`, a datagram nobody waits
  for (a late answer) is dropped. The connector marks each of its events by `MetaboxUdpBegin` and
  `MetaboxUdpEnd`: the pong tells how long it is in the current one. Silence: when the expert has
  not called the library for `InpSilence` (5 s) and does not wait in an exchange, the pings go
  unanswered, so a hung expert does not look alive. The thread holds a reference of the library and
  ends by `FreeLibraryAndExitThread`, so the terminal cannot unload its code under it;
  `MetaboxUdpClose` (in `OnDeinit`) stops it. `make udpcheck` checks all this under Wine
  (`docs/stands.md`). `remote.Server.Health` gives the pings sent, answered and lost, the last round
  trip, the time in an event the last pong told, the time of the last pong and why the last event
  was refused. The card of a terminal in Settings shows it in the row Ping ("in an event for 35
  ms"), a list from 1 s on ("busy 2.3 s").
- **loopback**: `terminal.NewLoopbackLink(proxy)` joins a `terminal.Terminal` and a `proxy.Proxy`
  inside one process, without a DLL and without a socket. The packets are the same, so a robot
  behind a loopback link goes through the whole protocol. Terminal emulators use it.

### Limits and status

- `go-setjmp` is tested on Linux amd64/arm64. The Windows build compiles but is not tested
  in a terminal yet.
- The MQL5 files are generated and written by hand without a MetaEditor build here; they need a
  compile check in MetaEditor.
- MQL5 has no UDP sockets (its sockets are TCP clients); `remote.mqh` imports
  `metabox_udp.dll`, so DLL imports must be allowed.
- Covered so far: 45 Trading functions, 3 Account functions, `GetLastError`,
  `ResetLastError`, `SetUserError`, 7 Symbols functions (`SymbolsTotal`, `SymbolName`,
  `SymbolSelect`, `SymbolInfoTick`, `SymbolInfoInteger`, `SymbolInfoDouble`, `SymbolInfoString`),
  2 Timeseries functions (`CopyTicks`, `CopyTicksRange`) and 13 events (no `OnCalculate`).

### Ticks of the history

An array of ticks does not fit into one packet (a UDP datagram holds about a thousand), so
`CopyTicks` and `CopyTicksRange` are a talk of several exchanges, hidden inside `proxy.Proxy`:

1. The proxy sends the request with `Limit`, the number of ticks it takes at once
   (`proxy.TicksChunk` = 512, less when its buffer is smaller). Calls deferred before it are
   flushed first, so the answer has a packet of its own.
2. The terminal side runs the native function into an array it keeps (`MetaboxTicks` in
   `ticks.mqh`, `Terminal.history` in Go) and answers with the result of the function and the
   first part: a block of `Tick` structures at the end of the record (`Text{Offset, Length}`,
   `Writer.Ticks`).
3. While it has fewer ticks than the result says, the proxy asks for the next part of the same
   array with `CopyTicksNext{Offset, Limit}`. Every part carries the error of the request.

The ticks replace the content of the slice of the caller and its memory is used again: a repeated
call does not allocate. `virtual.Virtual` has no ticks of its own: it asks a `virtual.History`
(`SetHistory`). In `pkg/desk` that is `archive` (`history.go`): a second stream reads the test
data of the symbol again, from an earlier moment up to the place of the replay (`stream.edge`)
and never beyond it, so a robot gets exactly the ticks a replay from the beginning would have
played. `virtual.Tape` is a history in memory for tests and tools.

## Robots and terminal emulators

A robot is ordinary Go code written against `mt5.API` and `mt5.Handler`. It does not know whether
it runs in a real MetaTrader 5 terminal or in an emulator: in both cases it sits behind a
`proxy.Proxy` and talks the bridge protocol.

### Packages

- `pkg/robots`: Library of robots. `Catalog()` lists the programs (`Program`: id, name, version,
  style, inputs), `New(id, settings)` builds an `mt5.Handler`. `Settings` carries the symbol, the
  timeframe in seconds, the magic number, the inputs and a `Journal`. `macross.go` is the first
  robot.
- `pkg/desk`: Terminal emulators and their manager. `Emulator` is one virtual terminal, `Manager`
  keeps several of them and stores them in `terminals.toml` next to `config.toml`.
- `pkg/server/desk.go`: HTTP API of the manager under `/api/desk`.

### Robot MA Cross

`ma-cross` builds its own bars of the chosen timeframe from the bid of `SymbolInfoTick`, keeps two
simple moving averages (inputs `fast`, `slow`) and trades their cross: it opens a position with a
stop loss and a take profit (`OrderSend`, `TradeActionDeal`), closes it on the opposite signal and
moves the stop loss behind the price (`TradeActionSltp`, input `trail`). Positions are found by the
magic number, so several robots and manual trades share one account. Nothing is allocated per tick.
How to change it or to add a robot: `docs/robots.md`.

### Terminal emulator

An emulator joins four things:

1. `virtual.Virtual`: the trade server (account, orders, positions, deals, margin, stop loss and
   take profit execution, symbols).
2. A feed of test data. At creation the emulator is told which test data it may show: a list of
   `Source{Provider, Symbols}`; an empty list of symbols means every symbol of the provider. Each
   symbol is read from the data catalog (`catalog.KindTest`) in chunks and replayed in time order
   over all symbols. A tick database gives its ticks; a candle database gives four ticks per
   candle (open, the two extremes, close) with the spread of the bar or 10 points.
3. Robots. Every robot has its own `terminal.Terminal`, `proxy.Proxy` and loopback link, so robots
   are isolated from each other exactly as experts on separate charts.
4. The model clock. `Speed` is the number of model seconds per real second (`SpeedMax` plays as
   fast as possible); the clock is the time of the last played tick.

A step is: take the earliest tick, `Virtual.Tick`, `Dispatch` (trade events reach the robots),
`OnTick` of the robots of that symbol, `Dispatch` again. One step allocates nothing
(`TestEmulator_TickAllocations`).

Symbol names of a terminal are the names of the test data as the symbol dictionary spells them
(the folder `eurusd` is the symbol `EURUSD`, `eurusd.m1` too; a symbol the dictionary does not
know is written in upper case); a second symbol with the same name gets the timeframe or the
provider as a suffix. A database that was imported without merging keeps its mark
(`EURUSD@20261127`). Digits are detected from the prices. The contract is guessed from the name: a
currency pair is 100000 units with forex margin, gold and silver are CFDs of 100 and 5000 units,
anything else is a CFD with the contract of 1. When no symbol converts the profit currency to the
account currency, the profit is taken one to one and the journal gets a warning.

### Demo terminal

A terminal of the kind `demo` is an emulator whose library is not the data catalog but the
generator of synthetic ticks (`pkg/desk/generated.go`, `pkg/market/synthetic`). Its symbols are
those of `desk.DemoSymbols()` (provider `demo`): currencies, metals, indices and oil, about two
ticks a second each, fewer at night, without weekends. The ticks start at `Origin`, a day before
`Start`; the day before `Start` is the history of the robots and of the charts. The replay goes
by the clock of the computer (speed 1 is forced): a terminal that was stopped first plays what it
missed at once. The ticks are the same every time for the same `Origin`, so the saved state of a
demo terminal is restored like that of any emulator. `Restart` and another account start a new
market from now.

`Manager.Demo` gives the demo terminals of the desk and adds the two terminals of the demo mode
when there is none: `mt5-main` (MA Cross on EURUSD, Minimax on GBPUSD) and `mt5-hedge` (MA Cross
Scheme on EURJPY). The web page asks for them when the demo mode is on: they take the place of
its generated MetaTrader terminals, and without the demo mode they are hidden and go on playing.

### MetaTrader 5 terminal

A terminal of the kind `mt5` (`pkg/desk/metatrader.go`) is a real MetaTrader 5 terminal with the
connector expert `metabox\connector`. It has its own UDP port; the server listens on it
(`remote.Server`) and answers the events of the connector.

- Import: `Manager.Import` runs `launcher.Scan` over the search paths and adds every new
  `terminal64.exe` as a stopped terminal `mt5-N` with a free port; a listed terminal whose file is
  gone shows an error. Settings → Terminals and Settings → MetaTrader have the button, the Trade
  menu has the command `terminals.import`.
- By hand: Add Terminal, provider MetaTrader 5, link "UDP connector": an IP address (empty: the
  first one that comes) and a port (empty: a free one of the range). The user starts the
  connector in that terminal with `InpServer` and `InpServerPort`.
- Settings: `metatrader.toml` in the folder of the settings (`config.MetaTrader`): the range of
  ports (8900-8999 by default, the web server is on 8800), the search paths, the start symbol
  (EURUSD), the timer of the connector (250 ms), the Wine program and the screen of MetaEditor
  (`auto`: Xvfb only without a desktop, `real`, `virtual`).
- Start: a terminal with a path is started like `cmd/mt5run` does: the sources are installed
  into its data folder, MetaEditor compiles the connector when they changed, and
  `terminal64.exe /config:` starts it on the start symbol, M1. The port goes in as an input of the
  `.set` file (`InpServerPort`); the expert sends from any port and the server learns its address
  from the first event (`remote.Server` with an empty or IP-only `Terminal`). MetaEditor gets
  `/portable` when the terminal keeps its data in its own folder; without a log it is run once
  more (a MetaEditor just replaced by LiveUpdate may only finish its update). MetaEditor runs in
  the data folder and gets paths relative to it (`/compile:MQL5\Experts\...`, `/include:MQL5`):
  Wine and Windows put an argument with a space in quotes whole, and MetaEditor sees no switch in
  `"/compile:C:\Program Files\..."`, exits with code 0 and compiles nothing.
- Wine Debug Mode (Settings → Miscellaneous, `wine_debug` of `metatrader.toml`, off by default):
  `WINEDEBUG=+process,+loaddll,warn+all` instead of `-all`; all that MetaEditor and the terminal
  print goes to Output.
- Output: the journal lines of the terminal and the details of a start (data folder, command
  lines ready for a shell, what MetaEditor printed, its exit code and log) go to the Output panel
  (`Manager.SetOutput`, a server message to the console) and to the log file.
- Data: on every tick and timer event the connector reads the account and `SymbolInfoTick` of all
  symbols of the market watch (64 a call); every 10 s it reads the list of symbols and their specs
  again. A chart of a symbol of the terminal reads its ticks through `CopyTicks`; candles are made
  of the ticks.
- The connector is quiet while the server is away: it tries again every 2 s and writes one line
  to the journal of the terminal.
- Monitor (every second, `MetaTrader.monitor`): the processes of `terminal64.exe` of the path
  (`launcher.Processes`: `/proc/<pid>/cmdline`, the Windows path of Wine or the path of the host,
  the Wine prefix from `WINEPREFIX` of the process; none on Windows: "unknown"), whether metabox
  started it (`/config:...\metabox.ini`), its arguments; the ping of the connector; the silence
  of its events. The snapshot has them in `monitor`, the card in Settings → Terminals shows
  Process and Ping, the lists show the ping. A terminal that does not run is shown disconnected
  ("Connect starts it"); the journal gets "runs", "exited", "does not answer ping", "answers
  ping again" and "refuses the events" (a connector of another version: Restart compiles it).

Limits: robots and orders do not run on a MetaTrader terminal yet; candles of a long period are
made of at most 262144 ticks (`CopyRates` is not in the bridge).

Limits: the selection state of `virtual.Virtual` (`PositionSelect`, `OrderSelect`, last error) is
shared by all robots of one terminal; the account of an emulator is not stored, so after a restart
of metabox the replay starts from the beginning.

### Log file

`log.File` (`pkg/log/file.go`) is the log file of metabox: `metabox.log` next to the program by
default, settings in `log.toml` (`config.LogFile`: `enabled`, on by default, and `path`, empty for
the default). It gets the lines of the loggers (with the standard error), every server message
(`server.Post`: Output and popups) and the Output lines of the window (`POST /api/log`, source
`window`). A file over 16 MB becomes `metabox.log.old` when it is opened. Settings →
Miscellaneous → Log File switches it and chooses the file (`GET`, `PUT /api/settings/log`); a file
that cannot be opened is not saved.

### HTTP API

- `GET /api/desk/kinds`: Kinds of terminals the server can create (`emulator`, `demo`, `mt5`).
- `POST /api/desk/import`: Find MetaTrader 5 terminals in the search paths: found, added, missing
  and the snapshots of all MetaTrader terminals.
- `GET`, `PUT /api/settings/metatrader`: The MetaTrader settings and their defaults.
- `GET`, `PUT /api/settings/log`: The log file settings, the default path and the open file;
  `POST /api/log` writes a line of the window (`level`, `text`) to the log file.
- `POST /api/desk/demo`: The demo terminals, added first when the desk has none.
- `GET /api/desk/robots`: Programs of `pkg/robots`.
- `GET /api/desk/terminals`: Snapshots of all terminals.
- `POST /api/desk/terminals`: Create a terminal from `desk.Settings` (name, sources, balance,
  currency, leverage, hedging, speed, from).
- `GET`, `PUT`, `DELETE /api/desk/terminals/{id}`: Read, change, remove. The name and the speed
  change on the fly; anything else rebuilds the emulator and restarts the replay.
- `POST /api/desk/terminals/{id}/start`, `/pause`, `/restart`: Run the clock, stop it, drop the
  account and replay from the beginning.
- `POST /api/desk/terminals/{id}/trade`: Manual trade (`desk.TradeRequest`: `open`, `close`,
  `modify`, `cancel`). A rejected request answers 409 with the return code.
- `POST /api/desk/terminals/{id}/robots`: Attach a robot (`desk.Robot`: program, symbol, timeframe,
  inputs).
- `DELETE /api/desk/terminals/{id}/robots/{robot}`, `POST .../start`, `.../stop`: Remove, start,
  stop a robot.
- `PUT /api/desk/terminals/{id}/robots/{robot}`: Give a robot other inputs (`{"inputs": {...}}`): it
  starts again with them in its place.
- `PUT /api/desk/terminals/{id}/breaks`: Set the breakpoints (`{"breaks": [ms, ...]}`): the replay
  stops before the first tick at or after each.
- `POST /api/desk/terminals/{id}/step?ticks=N`: Pause the replay and play N ticks (1 by default).
- `GET /api/desk/terminals/{id}/symbols/{symbol}`, `.../quotes`, `.../candles`: The data a chart
  of the terminal shows, as the routes of the test data give it (`from`, `count`, `timeframe`,
  `index`), cut at the place of the replay: ticks it has played and candles made of them.

A snapshot (`desk.Snapshot`) is the settings plus the state: clock, account, symbols with the last
quote, positions, orders, the last 200 deals and journal lines, robots with their statistics and
the curve of the closed profit. The web interface asks for the snapshots once a second
(`pkg/gui/web/desk.js`).

## Import from the web

`File → Import from Web…` downloads archives of a provider's site and imports them one by one
(the card `Web` of the dialog `Import Test Data`).

- `pkg/market/import/providers`: `NewFactory` lists the importers of all providers, `NewSources` the
  sites of the web import.
- `pkg/market/import/providers/<id>`: One folder per provider (`histdata`, `dukascopy`, `exness`,
  `binance`, `bybit`, `okx`, `metatrader5`, `generic`, …): `ticks.go` imports ticks, `bars.go`
  imports bars, `download.go` is the `download.Source` of the provider's site.
- `pkg/market/import/decode`: Shared code of the importers: `Decoder` (fields, symbol, time zone),
  `HeaderDecoder` (columns by header), parsing of prices, times and file names.
- `pkg/market/import/download`: `Source`: the symbols of a site, the archives of a symbol, the fetch
  of one archive. `StreamSource`: a site that hands over every archive as soon as its page is
  read (HistData). `CheckZip` checks a downloaded archive, `Buffer` checks the first bytes and
  reports progress, `ErrNoArchive` marks a period without archive.
- `pkg/catalog` (`download.go`): `StartDownload` runs one job: list, download, check, import, mark,
  delete or keep. `DownloadSymbols` adds what the databases hold.
- `pkg/server` (`download.go`): `GET /api/import/web`, `GET /api/import/web/{source}/symbols`,
  `POST /api/import/web/{source}`; the job is read and cancelled like an import job.

HistData.com is a chain of pages: symbols, years of a symbol, months of a year, the page of one
archive. That page holds a form with a token; a `POST` of the form to `/get.php` with the page
as the referer returns the zip file. Ticks come in monthly archives, one-minute bars in yearly
ones (the running year by months). A listed period without quotes has an empty token.

Dukascopy has no archives. `datafeed.dukascopy.com/datafeed/<SYMBOL>/<yyyy>/<mm>/<dd>/` holds
`<HH>h_ticks.bi5` (one hour of ticks) and `BID_candles_min_1.bi5` (one day of one-minute bars);
the month in the path counts from 0. A file is LZMA data of big-endian records: a tick is the
offset in milliseconds, ask, bid (integers in tenths of a pip) and two `float32` volumes (20
bytes); a bar is the offset in seconds, open, close, low, high and a `float32` volume (24
bytes). The list of instruments (`freeserv.dukascopy.com/2.0/?path=common/instruments`, JSONP,
wants the site as the referer) gives the file name, the pip value and the start of the history.
The source fetches the files of a month with several workers and packs them into one zip archive
with a CSV file in the format of the Dukascopy export; bars without volume (closed market) are
left out. A missing or empty file is a period without records; a failed file is asked for up to
six times, with a growing pause.

Exness keeps one zip file per symbol and month at
`ticks.ex2archive.com/ticks/<SYMBOL>/<yyyy>/<mm>/Exness_<SYMBOL>_<yyyy>_<mm>.zip`, since August
2015; the running month is updated every day. The CSV holds bid and ask with UTC times. The page
that lists the symbols does not answer programs, so the source knows the 28 major and cross FX
pairs itself; a month without a file (status 404) is a period without an archive.

Binance keeps the trades and the one-minute klines of every spot symbol at `data.binance.vision`:
`data/spot/monthly/trades/<SYMBOL>/<SYMBOL>-trades-<yyyy-mm>.zip` and
`data/spot/monthly/klines/<SYMBOL>/1m/<SYMBOL>-1m-<yyyy-mm>.zip`, since 2017. Until the file of a
month is made, the days of the month lie in `data/spot/daily/…` with `-<yyyy-mm-dd>.zip`. The
S3 bucket `s3-ap-northeast-1.amazonaws.com/data.binance.vision` lists the files (`prefix`,
`delimiter=/`, `marker`; XML, a thousand names a page): the folders of a kind of data give the
symbols, the folder of a symbol its months. A month without a file of its own is packed from
the files of its days, entries copied as they are; the page of such an archive is the folder of
the days. Spot times are milliseconds, since 2025 microseconds; a trade has one price.

Bybit keeps the trades of every derivatives symbol in one gzipped CSV file a day:
`public.bybit.com/trading/<SYMBOL>/<SYMBOL><yyyy-mm-dd>.csv.gz`, since 2019-10 (USDT contracts
since 2020-03). The folders are HTML pages of links: `trading/` gives the symbols, the folder of
a symbol its days. The source is a `download.PartsSource`: the workers fetch the days of a month
into temporary files next to the archive (`bybit-*.part`, removed by the next job after a crash),
and the days are unpacked into one zip archive in their order. Its entries carry the time of the
fetch, or the end of the month while its last day is missing, so such a month is taken again.
The spot folder (`spot/`) has files of another CSV layout, which the importer does not read.
The client of the source speaks only HTTP/1.1: with HTTP/2 all workers share one connection, and
through a proxy that was about twice as slow for big files.

OKX keeps the trades and the one-minute candles of every spot and swap instrument at
`static.okx.com/cdn/okex/traderecords/`: `trades/monthly/<yyyymm>/<ID>-trades-<yyyy-mm>.zip`
and, until the file of a month is made, `trades/daily/<yyyymmdd>/<ID>-trades-<yyyy-mm-dd>.zip`
(`candlesticks` for the candles), since 2021-09. Days and months begin at midnight of UTC+8.
The API `www.okx.com/api/v5/public/market-data-history` (`module` 1 trades, 2 candles;
`instType` `SPOT` with `instIdList`, `SWAP` with `instFamilyList`; `dateAggrType`, `begin`,
`end`) lists the files with their links and sizes, at most ten months or ten days a request,
both ends included; `instruments` gives the symbols. The source lists the months back from the
running one; the last three months without a file of their own are packed from the files of
their days, entries copied as they are. The CSV files have a header and CRLF line ends; a size
may be written as `1e-05`, and the size of a swap trade is in contracts. The API allows a few
requests a second: the requests keep a pause of 0.4 s, and an answer of the rate limit is
repeated after a longer pause.

Parallel download: the request names the number of threads, 1 to 16 (`import.threads` of
`defaults.json`, 8; `Parallel download` off sends 1). A site with one file per archive gets as
many archives downloaded at once, ahead of the import. The import takes them one by one in the
order of the list, by symbol and then by date, so a database is written in date order. A thread
does not wait for the import: as many archives as there are threads may wait for the import, so
the disk holds at most twice as many archives as there are threads. A site
that builds an archive from many files (`download.PartsSource`, Dukascopy) gets all threads for
the files of one archive. The status of the job has a row for each archive downloaded at once
(`slots`; `active`: archive, state, bytes, size, speed) in the order of the import. A downloaded
archive keeps its row (state `queued`, `importing`, `imported`, `failed` or `missing`) until the
next archive needs it, so the table of the dialog never shrinks. `queued` counts the archives
that wait for the import; the average speed counts the time when anything was downloaded.

The list of archives is read by a thread of its own: the threads download the archives that are
listed already while the next symbols are listed, so the listing never holds the downloads
back. The list goes symbol by symbol in the order of the import; a source that is a
`download.StreamSource` hands over each archive of a symbol as soon as the page of its year is
read, in the order of the dates (an archive out of that order is an error of the symbol). The
import that is ahead of the list waits for it (stage `listing`). `listing` of the status names
the symbol whose archives are read and is empty when the list is over; `archives` grows until
then. A database is open for one user at a time, so before a streamed list the periods of the
source around the records of the database are read and the database is closed: the import may
write it while its list goes on.

Rules of an update:

- An archive that the site made a day (`CompleteDelay`) after its period was over, and that was
  imported without errors, leaves a mark in `downloads.toml` in the folder of its database:
  source, archive, period, time of the download, the time the site made it (`made`, the newest
  time of its files) and the number of records. A marked archive is not downloaded again while
  the database has records of its period. Exness updates the running month every day, so a copy
  made earlier may lack the last hours and is downloaded again. The series files and their
  format version stay as they are.
- An unmarked archive is skipped when the database has a record of its period and does not end
  inside it. The archive the database ends in and a period that is not over are taken again.
  Records are keyed by time, so nothing is doubled.
- A download goes to `<name>.part` and gets its name only after `CheckZip` read every entry
  with its checksum. A broken or cut download is deleted and not marked; a `.part` file left
  by a crash is deleted when the next job starts. A kept file that fails the check is deleted
  and downloaded again.
- Archives go to `~/.cache/metabox/downloads/<provider>`. They are deleted after the import
  unless `Keep downloaded archives` is ticked. A kept archive is used again only when the site
  made it a day after its period was over.
- Periods the site has no archive for are listed in `missing.txt` of that folder and are not
  asked for again; delete the file to ask again.
- An archive that fails is downloaded again up to `retries` times (`import.retries` of
  `defaults.json`, 3; 0 to 10), each retry waits 0.5 s longer than the one before. Then it counts
  as failed; with `stopOnError` (`Stop the import on a download error`, on by default) the first
  such archive stops the job, without it the job goes on. A period without an archive is not
  retried.

A new site is one more type that implements `download.Source`, added to the list in
`server.NewHandler`.

## Defaults

`pkg/defaults/defaults.json` is the only place of the built-in values of metabox. A new default
or a changed one is an edit of this file and a build, never of the code.

| Section | What | Read by |
| --- | --- | --- |
| `dataPath`, `database`, `compressionLevels` | data folder, new database, codec levels | `config` |
| `benchmarkSize`, `logFile`, `metatrader` | benchmark data, log file, MetaTrader | `config` |
| `appearance`, `interface`, `charts`, `schemes`, `demo` | Settings of the window | web |
| `keys` | default keys of commands, by command id | `keybindings.js` |
| `window` | size of a new desktop window | `gui.DefaultGeometry` |
| `emulator` | a new terminal emulator, spread of a bar without one | `desk.DefaultEmulator`, web |
| `testRun`, `order`, `import` | fields of the dialogs | web |
| `robots` | timeframe and inputs of the built-in robots, by robot id | `robot.DefaultInputs` |
| `blocks` | configuration of every synapse block, by block type | `synapse` |

- `pkg/defaults` embeds the file (`go:embed`) and parses it once; `defaults.Decode(&value,
  "section", ...)` decodes a part strictly: an unknown key is an error. It imports nothing of
  metabox, so every package may use it.
- `config` checks its part once: ranges, a level for every codec; `config.Load` fails on a
  broken file. Empty MetaTrader paths are the search paths of the system; without cgo a misa77
  codec gives way to the default codec of go-series. The server still sends `defaults`,
  `defaultLevels` and `benchmarkSize` with the settings records.
- The web reads `DEFAULTS` of `pkg/gui/web/defaults.js`, loaded before every other script.
  `make defaults` (`cmd/defaultsgen`) writes it from the JSON; `make`, `make test` and the
  binaries run it first, and a Go test fails while the two differ.
- Blocks: the `default:` tags are gone from `pkg/synapse/blocks` (they stay only for blocks of
  tests). A new block gets its entry in `blocks`; a test checks that every field of every
  configuration has a value there. A user default ("take as default") is a layer over it in
  `<data>/synapse/defaults.json`.
- Robots: `robot.DefaultInputs(id, inputs)` fills the values of the inputs from
  `robots.inputs.<id>`; a test checks that every input has one.
- The mock of the UI stand reads the same JSON.

## Database filters

`go-series` (format 6, `lib/go-series/README.md`, "Filters") can lay out a page just before it
is packed, so that the codec finds more repeats.

- `series.toml` names the data type (`type = "ticks"`, `"candles"`) and the filter
  (`filter = 1`); the header of every packed page repeats both (56 bytes: magic, count, UUID,
  filter, type). Raw pages, not packed yet, keep the records as they are and say filter 0.
- `0` none; `1` columns of differences: all times, then every other field in the order of the
  structure; `2` a column of time differences, then the fields record by record, each as its
  difference from the same field of the record before. Fields are 8-byte words, floats are
  subtracted as integers (wrap-around), so reading restores every bit.
- Settings → Database → Filters (`database.toml`, table `[filters]`, `config.Database.Filters`)
  holds the filter of each data type. `Database.Create(data, recordSize)` gives a new database
  one type and its filter; the database keeps them for good. The Info of a symbol shows both.
- On open go-series refuses a filter it does not know and a page of another type; the catalog
  (`configData`) checks that the type fits the record size.
- Format 5 (no type, no filter) is read and written through the frozen `series/v5`; a format
  before it is obsolete (`series.OldestVersion`, `obsolete.go`).
- `make dbfilter` (`docs/stands.md`) measures every filter on real files.

### Compression levels

Each codec has its own levels, from the fastest to the smallest (`series.Levels`): S2
`fastest`, `better`, `best` (`Encode`, `EncodeBetter`, `EncodeBest`); Zstandard `fastest`,
`default`, `better`, `best` (about zstd levels 1, 3, 7 and 11). `config.Options().Levels` gives
them per codec, `Database.Validate` refuses a level of another codec; S2 `default` of an older
`database.toml` loads as `fastest`. Settings → Database rebuilds the level list when the codec
changes, hides it without compression and keeps the level picked for each codec. Pages do not
name the level: a new level applies to the pages packed from then on. Ratio, packing and
unpacking speed of every level on real ticks and candles: `lib/go-series/README.md`, "Speeds".
Unpacking hardly depends on the level, packing does. The default codec and the default level of
every codec: `pkg/defaults/defaults.json` (see "Defaults").

### Memory of the databases

After the start with many databases MetaBox held 11 GB, all of it Go heap (`[anon: Go: heap]` in
`/proc/<pid>/smaps`): every database the catalog had opened stayed open with its unpacked files
and buffers (tens of MB each, more after parallel reads), and the catalog never closed one.

- The catalog counts the readers of every open database (`Catalog.open` gives a FreeFunc). A
  look at a database (`SymbolInfo`, the coverage of a download) closes it at once; a database read
  for a chart (quotes, candles, range, gaps, reduced ticks) stays open and is closed when nobody
  has read it for `databaseIdleSeconds` (60, `pkg/defaults/defaults.json`). A writer that opens a
  database waits until its readers end: the reader holds the lock of the database.
- All open databases share one pool of memory in go-series (`series.SetMemoryLimit`,
  `databaseMemory` of `defaults.json`, 1 GiB). Every database needs `FileSize x CacheFiles`; when
  the sum is over the limit, a database keeps its share of the limit (at least two files) and
  gives back the rest in the background. Free buffers, the buffers of packed data and the slots
  of the parallel packing (one per core) are shared too; the pool is empty when the last
  database is closed. `series.Memory()` tells what the pool holds.
- The Go heap keeps its peak until the next garbage collection (forced every 2 minutes): 2.7 GB
  after a start with many databases fell to about 100 MB after a while (checked by the user).
- MetaBox does not tune malloc (no `mallopt`, no `malloc_trim`): the system allocator works as it
  is. `app.ReleaseMemory` (Go `FreeOSMemory`) runs when an import, a download or a benchmark
  ends.
- `make importmem` (`docs/stands.md`) prints the memory of an import, of parallel reads and of
  the pool.

## Import of MetaBox databases

The dialog `Import Test Data` reads databases of the program itself: the data folder of another
computer, a folder of a provider, one database, or the file `series.toml` of one database (card
`File`). A folder with `series.toml` is a database; its files are never read as files of quotes.

- `pkg/catalog` (`databases.go`): `findDatabases` finds them (6 levels deep, hidden folders and
  `removed` skipped), `describeSource` reads only `series.toml`, `addDatabase` makes a group of
  the plan (format `series`, title `MetaBox database`), `copyDatabases` runs them in a job.
- `importDatabase` opens the source read-only through `go-series` and writes its records in
  batches of `ImportBatch` through the pipe of the import, the way the records of a file go.
- `walker.WalkSkipping` (`pkg/market/import/walker`) leaves the folders of databases out of the
  walk of files; a folder with files and databases gets both.
- `GET /api/files` marks a folder that is a database (`database: true`).

Rules:

- The name comes from the folder: `<symbol>[@<date>][.<timeframe>]`. A folder renamed by hand
  gives way to the symbol of `series.toml`. Candles need the timeframe in the name.
- The provider is the one chosen in the dialog, else the one of `series.toml`, else the name of
  the parent folder (not a kind folder `test`, `realtime`).
- A symbol that exists gets the records added; records are keyed by time, so a second import
  doubles nothing. `Do not merge symbols` makes a database with the import date.
- The kind is the one of the dialog: a `realtime` database of another computer becomes test data.
- Skipped with a reason: a database of this data folder, a format that is not read (`version`
  before `series.OldestVersion` or after the current one), records that are neither ticks nor
  candles, a data type that does not fit the records, no provider. A database without records
  fails.
- Not read: databases inside archives. Opening read-only still writes `series.lock`, so a
  database on a read-only disk cannot be imported.
