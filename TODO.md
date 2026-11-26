# metabox TODO

## Sequence database (`pkg/database/sequence`)

### Engine

- [ ] Store fixed-size records. The record size is set when the database is
      created; by default a record is `quote.Tick` (time stamp + Ask/Bid
      price), but it may be any other fixed-size structure.
- [ ] Every record starts with an 8-byte native-endian `uint64` key (time
      stamp in microseconds); keys are compared as numbers, not bytes.
- [ ] Optimize for sequential write and sequential read; incoming records
      are usually already sorted by key.
- [ ] Inserts into the middle of the database are rare; not supported in the
      first version (append only).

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
- [x] Exclusive lock file `sequence.lock` (`flock`): one owner at a time;
      the kernel releases it if the process dies; `Free` removes it.
- [ ] Shared lock mode: many readers at once, or a single writer and no
      readers.

## Web interface (`web`, `pkg/server`)

- [x] Serve the web interface from the `metabox` executable on HTTP port 8800.
- [x] Embed files from `web/` into the binary; show a test page for now.
- [x] MetaTrader-like layout: navigator on the left with "Test data" and
      "Real-time" tabs, chart and quote table on the right.
- [x] Dialogs to create a test data provider and to import a symbol; the
      file format is detected automatically (see Import).
- [x] VS Code-like workbench on dockview 8.8.3 (MIT, vendored in
      `web/vendor`, no npm build): draggable and dockable panels, splitters,
      floating windows, menu bar, context menus with split commands,
      command palette (F1), panel colors, themes, saved layout.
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

## MetaTrader 5 provider (`pkg/market/providers/metatrader5`)

- [x] `interfaces.go`: MQL5 types, constants, enumerations, structures,
      `Vector` and `Matrix` methods from `ports/mql5/include/mql5book.mqh`.
- [x] `API`: all terminal functions in 30 group interfaces, one file per
      group (`strings.go`, `arrays.go`, `timeseries.go`, `trading.go`, ...).
- [x] `Handler`: event handlers called by the terminal (`OnInit`, `OnTick`,
      `OnCalculate`, ...).
- [x] Types live in the file of the interface that uses them most;
      `vector.go` and `matrix.go` hold the generic `Vector` and `Matrix`.
- [x] `XStub` for every interface: each method panics with
      `metatrader5.X.Method is not implemented`; `APIStub` embeds all groups.
- [x] Compile-time checks `var _ X = XStub{}` (rule in `AGENTS.md`).
- [ ] Real numeric values for enumerations that the book lists without
      values (they keep the book order now).

## Configuration (`pkg/config`)

- [x] Keep config in `~/.config/metabox/config.toml`.
- [x] `data_path` points to quote data; default is `data` next to the config.
- [x] Data layout: `<data>/<kind>/<provider>/<symbol>/` with lowercase names,
      where kind is `test` or `realtime` and each symbol is a sequence
      database.
- [ ] Fix `quote.Time`: `TimeBits = 24` cannot hold real Unix microseconds;
      the catalog reads the raw 64-bit key instead of `Time.Microsecond()`.
