# metabox architecture

## MetaTrader 5 bridge

The bridge lets Go code (an expert written against the `mt5` interfaces) run inside or
next to a MetaTrader 5 terminal. The terminal side is a small MQL5 expert; the Go side is a
`proxy.Proxy` that implements `mt5.API` by sending calls to the terminal.

### Packages

| Path | Role |
|---|---|
| `pkg/market/providers/mt5` | Package `mt5`: the `API` and `Handler` interfaces and their stubs. |
| `pkg/market/providers/mt5/types` | Package `types`: types, constants and group interfaces generated from the MetaTrader 5 API. |
| `pkg/market/providers/mt5/proxy` | Wire format, call packing and unpacking, deferred results, event dispatch. The single source of truth for everything shared with MQL5. |
| `pkg/market/providers/mt5/direct` | Transport for a DLL loaded by the terminal. Switches between the terminal call and the Go handler with `go-setjmp`. |
| `pkg/market/providers/mt5/remote` | Transport over UDP. Go is the server and answers the terminal's datagrams. |
| `pkg/market/providers/mt5/terminal` | Go emulator of the MQL5 side on top of any `mt5.API` (normally `virtual.Virtual`), with direct and UDP links. Used by tests. `functions.go`, `trading.go`, `account.go`, `environment.go` and `events.go` are generated; `terminal.go`, `links.go`, `types.go` are hand-written. |
| `cmd/mql5gen` | Generator: reads the Go sources with `go/ast` and writes the MQL5 side, the Go handlers of `terminal` and `proxy/hash.go`. |
| `cmd/mt5expert` | Example DLL (`-buildmode=c-shared`) that exports `MetaboxEntry`. |
| `ports/mql5/include/metabox` | MQL5 includes: generated `wire.mqh` (ids, header structs, enum converters), `structs.mqh`, `trading.mqh`, `account.mqh`, `environment.mqh` (one per `proxy` file), `functions.mqh` (`MetaboxExecute` dispatcher) and `events.mqh`, hand-written `packet.mqh`, `bridge.mqh`, `direct.mqh`, `remote.mqh`, `expert.mqh`. |
| `ports/mql5/experts/metabox` | Example experts: `direct.mq5` (DLL) and `remote.mq5` (UDP). |

### Source of truth and generation

Everything that must match on both sides lives in Go files of `proxy`, one file per interface:
`trading.go`, `account.go`, `environment.go`, `events.go`, plus `wire.go` (header, record, kinds,
constants) and `structs.go` (wire forms of the `Mql*` structs).

- A function id is a `Function` constant: `Function<Method> Function = <number>`. The method
  name must exist in `Trading`, `Account`, `Environment` (package `types`) or `Handler` (package `mt5`).
- Ids: `1` is the return record, `10..` events, `100..` Trading, `200..` Account,
  `300..` Environment. Values are explicit, so reordering never changes the protocol.
- Arguments of a call are `<Method>Request`, results are `<Method>Response`, event arguments
  are `<Method>Message`. A field is the parameter name with the first letter in upper case;
  the return value is `Returned`.
- `make mql5` runs `cmd/mql5gen`. It checks the layout rules below, computes the protocol hash
  (FNV-1a 64 of all struct layouts, function ids, magic and version), writes `proxy/hash.go`,
  the MQL5 files and the call/event handlers of the Go emulator `terminal`. Run it after any change of a wire struct or an id.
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
| 20 | `Version` | uint16 | `1`. |
| 22 | `Kind` | uint16 | `1` Event, `2` Calls, `3` Results, `4` Done. |

Each record has a 16-byte header, then the fixed part (one wire struct), then the dynamic part
(text bytes), padded with zeros to 8 bytes:

| Offset | Field | Type | Meaning |
|---:|---|---|---|
| 0 | `Function` | uint32 | Function or event id. |
| 4 | `Size` | uint32 | Record size, header included, multiple of 8. |
| 8 | `Sequence` | uint32 | Index of the call in its batch; a result repeats it. |
| 12 | `Status` | int32 | `GetLastError()` right after the call (Results), error of the event (Done). |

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
9. Strings of events and results are copied into a `memory.Pool` (`pkg/memory`) of the proxy:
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

### Limits and status

- `go-setjmp` is tested on Linux amd64/arm64. The Windows build compiles but is not tested
  in a terminal yet.
- The MQL5 files are generated and written by hand without a MetaEditor build here; they need a
  compile check in MetaEditor.
- MQL5 has no UDP sockets; `remote.mqh` imports `ws2_32.dll`, so DLL imports must be allowed.
- Covered so far: 45 Trading functions, 3 Account functions, `GetLastError`,
  `ResetLastError`, `SetUserError` and 13 events (no `OnCalculate`).
