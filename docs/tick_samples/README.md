# Tick and Trade Data CSV Formats: Field-Level Reference

A reference for writing parsers for the most widely used tick-level
(trade-by-trade and quote-by-quote) CSV / text formats from 14 sources:
FX data vendors, retail trading platforms, crypto exchanges, institutional
market-data vendors and the Moscow Exchange.

Every format has:

- a short profile of the provider (who they are, what markets, how data is obtained);
- file-level properties (delimiter, header, quoting, compression, naming);
- a field table (position, name, type, unit, allowed values);
- parser notes and known pitfalls;
- a link to a sample file in this folder;
- links to the primary documentation.

Compiled: 2026-11-25.

---

## Contents

1. [Conventions used in this document](#1-conventions-used-in-this-document)
2. [Summary table](#2-summary-table)
3. [FX quote formats](#3-fx-quote-formats)
   - [3.1 Dukascopy](#31-dukascopy)
   - [3.2 HistData.com](#32-histdatacom)
   - [3.3 TrueFX](#33-truefx)
   - [3.4 Exness](#34-exness)
4. [Trading platform exports](#4-trading-platform-exports)
   - [4.1 MetaTrader 5](#41-metatrader-5)
   - [4.2 NinjaTrader 8](#42-ninjatrader-8)
   - [4.3 QuantConnect LEAN](#43-quantconnect-lean)
   - [4.4 MetaTrader 5 history files](#44-metatrader-5-history-files)
5. [US equities and futures vendors](#5-us-equities-and-futures-vendors)
   - [5.1 Kibot](#51-kibot)
   - [5.2 Polygon.io / Massive flat files](#52-polygonio--massive-flat-files)
   - [5.3 Databento](#53-databento)
6. [Crypto exchanges and vendors](#6-crypto-exchanges-and-vendors)
   - [6.1 Binance public data](#61-binance-public-data)
   - [6.2 Bybit public trading history](#62-bybit-public-trading-history)
   - [6.3 Kraken Time and Sales](#63-kraken-time-and-sales)
   - [6.4 Tardis.dev](#64-tardisdev)
7. [Moscow Exchange (MOEX)](#7-moscow-exchange-moex)
   - [7.1 Finam export](#71-finam-export)
   - [7.2 MOEX Full Orders Log (type A)](#72-moex-full-orders-log-type-a)
8. [Writing a universal parser](#8-writing-a-universal-parser)
9. [Format detection by first line](#9-format-detection-by-first-line)
10. [Provenance of the sample rows](#10-provenance-of-the-sample-rows)
11. [Importers and format versions](#11-importers-and-format-versions)
12. [Additional facts found on 2026-11-26](#12-additional-facts-found-on-2026-11-26)

---

## 1. Conventions used in this document

### 1.1 Data types

- `int`: Signed integer, decimal digits only; in Go `int64`.
- `uint`: Unsigned integer; in Go `uint64`.
- `decimal`: Decimal number with `.` as separator, variable number of digits; in Go fixed-point
  `int64` with a per-instrument scale, or `float64`.
- `fixed(N)`: Integer that encodes a decimal: real value = raw / 10^N; in Go `int64`.
- `string`: Free text, no quoting unless stated; in Go `string`.
- `char`: Exactly one character from an enumerated set; in Go `byte`.
- `bool`: Literal `True`/`False`, `true`/`false` or `0`/`1` as stated; in Go `bool`.
- `enum`: One of a closed set of string values; in Go named string or `uint8` constant.
- `bitmask`: Integer whose bits carry independent flags; in Go `uint32`.
- `ts:<unit>`: Unix epoch timestamp in the given unit (`s`, `ms`, `us`, `ns`); in Go `int64`
  nanoseconds after normalization.
- `date:<layout>` / `time:<layout>`: Text date/time with the given layout; in Go parse into
  `time.Time`.

### 1.2 Layout tokens

| Token | Meaning |
|---|---|
| `yyyy` | 4-digit year |
| `MM` | 2-digit month |
| `dd` | 2-digit day |
| `HH` | 2-digit hour, 00-23 |
| `mm` | 2-digit minute |
| `ss` | 2-digit second |
| `SSS` | 3-digit milliseconds |
| `fffffff` | 7-digit fraction of a second (100 ns units) |

### 1.3 Terms

| Term | Meaning |
|---|---|
| Quote tick | Change of best bid and/or best ask (top of book, Level 1) |
| Trade tick | One executed trade (time and sales, "last sale") |
| Aggressor / taker side | Side of the order that crossed the spread and caused the trade |
| Maker | Resting order that was hit by the aggressor |
| NBBO | National Best Bid and Offer: best prices across all US exchanges |
| SIP | Securities Information Processor: the consolidated US market feed |
| TRF | Trade Reporting Facility: venue for reporting US off-exchange trades |
| Order log | Every order add / cancel / trade event, i.e. full book reconstruction data |

---

## 2. Summary table

| # | Sample file | Source | Kind |
|---|---|---|---|
| 01 | [01_dukascopy_EURUSD_Ticks.csv][s01] | Dukascopy | quotes |
| 02 | [02_histdata_DAT_ASCII_EURUSD_T_201202.csv][s02] | HistData.com | quotes |
| 03 | [03_truefx_EURUSD-2024-10.csv][s03] | TrueFX | quotes |
| 04 | [04_metatrader5_EURUSD_ticks.csv][s04] | MetaTrader 5 | quotes + trades |
| 05 | [05_ninjatrader_ES 12-25.Last.txt][s05] | NinjaTrader 8 | trades + bid/ask |
| 06 | [06_kibot_IBM_tickbidask.txt][s06] | Kibot | trades + NBBO |
| 07 | [07_binance_BTCUSDT-trades-2025-01-01.csv][s07] | Binance | trades |
| 08 | [08_bybit_BTCUSD2021-01-01.csv][s08] | Bybit | trades |
| 09 | [09_kraken_XBTUSD.csv][s09] | Kraken | trades |
| 10 | [10_tardis_trades.csv][s10] | Tardis.dev | trades |
| 11 | [11_tardis_quotes.csv][s11] | Tardis.dev | quotes |
| 12 | [12_databento_GLBX_trades.csv][s12] | Databento | trades |
| 13 | [13_polygon_massive_us_stocks_trades.csv][s13] | Polygon.io / Massive | trades |
| 14 | [14_polygon_massive_us_stocks_quotes.csv][s14] | Polygon.io / Massive | NBBO quotes |
| 15 | [15_finam_SBER_ticks_default.txt][s15] | Finam | trades |
| 16 | [16_finam_SBER_ticks_id_oper.txt][s16] | Finam | trades + id + side |
| 17 | [17_quantconnect_lean_20140501_spy_Trade_Tick.csv][s17] | QuantConnect LEAN | trades |
| 18 | [18_moex_orderlog_typeA.txt][s18] | Moscow Exchange | full order log |
| 19 | [19_exness_Exness_EURUSD_2024_01.csv][s19] | Exness | quotes |
| 20 | [20_metatrader5_EURUSD_201707.tkc][s20] | MetaTrader 5 (binary) | quotes |

Market, delimiter, header and time of each sample:

| # | Market | Delim | Header | Time format | Time zone |
|---|---|---|---|---|---|
| 01 | FX, CFD | `,` | yes | `dd.MM.yyyy HH:mm:ss.SSS` | GMT |
| 02 | FX | `,` | no | `yyyyMMdd HHmmssSSS` | EST, no DST |
| 03 | FX | `,` | no | `yyyyMMdd HH:mm:ss.SSS` | UTC (see notes) |
| 04 | any broker symbol | TAB | yes | `yyyy.MM.dd` + `HH:mm:ss.SSS` | broker server |
| 05 | futures, FX, stocks | `;` | no | `yyyyMMdd HHmmss fffffff` | chosen at import/export |
| 06 | US stocks, ETFs, futures, FX | `,` | no | `MM/dd/yyyy`, `HH:mm:ss[.SSS]` | US Eastern |
| 07 | crypto spot, futures | `,` | spot: no | `ts:us` (spot from 2025), `ts:ms` | UTC |
| 08 | crypto derivatives | `,` | yes | `ts:s` with fraction | UTC |
| 09 | crypto spot | `,` | yes | Unix epoch (unit not documented) | UTC |
| 10 | crypto, 40+ venues | `,` | yes | `ts:us` | UTC |
| 11 | crypto | `,` | yes | `ts:us` | UTC |
| 12 | US equities, CME futures, options | `,` | yes | `ts:ns` | UTC |
| 13 | US stocks, options, crypto, FX, futures | `,` | yes | `ts:ns` | UTC |
| 14 | US stocks | `,` | yes | `ts:ns` | UTC |
| 15 | MOEX stocks, futures, FX | `,` (selectable) | optional | `yyyyMMdd`, `HHmmss` | Moscow |
| 16 | MOEX | `,` (selectable) | optional | `yyyyMMdd`, `HHmmss` | Moscow |
| 17 | US equities and others | `,` | no | ms since midnight | America/New_York |
| 18 | MOEX stocks, bonds, FX | `,` | see notes | `HHMMSSZZZ[XXX]` | Moscow |
| 19 | FX, metals, indices | `,` | yes | `yyyy-MM-dd HH:mm:ss.SSSZ` | UTC |
| 20 | any broker symbol | binary | 17884 bytes | Unix ms, deltas | broker server |

[s01]: ./01_dukascopy_EURUSD_Ticks.csv
[s02]: ./02_histdata_DAT_ASCII_EURUSD_T_201202.csv
[s03]: ./03_truefx_EURUSD-2024-10.csv
[s04]: ./04_metatrader5_EURUSD_ticks.csv
[s05]: ./05_ninjatrader_ES%2012-25.Last.txt
[s06]: ./06_kibot_IBM_tickbidask.txt
[s07]: ./07_binance_BTCUSDT-trades-2025-01-01.csv
[s08]: ./08_bybit_BTCUSD2021-01-01.csv
[s09]: ./09_kraken_XBTUSD.csv
[s10]: ./10_tardis_trades.csv
[s11]: ./11_tardis_quotes.csv
[s12]: ./12_databento_GLBX_trades.csv
[s13]: ./13_polygon_massive_us_stocks_trades.csv
[s14]: ./14_polygon_massive_us_stocks_quotes.csv
[s15]: ./15_finam_SBER_ticks_default.txt
[s16]: ./16_finam_SBER_ticks_id_oper.txt
[s17]: ./17_quantconnect_lean_20140501_spy_Trade_Tick.csv
[s18]: ./18_moex_orderlog_typeA.txt
[s19]: ./19_exness_Exness_EURUSD_2024_01.csv
[s20]: ./20_metatrader5_EURUSD_201707.tkc

---

## 3. FX quote formats

FX is an over-the-counter market: there is no central exchange and no
consolidated "last trade". FX tick files are therefore almost always
quote streams (bid/ask) from one liquidity source, not trades.

### 3.1 Dukascopy

**Provider.** Dukascopy Bank SA, a Swiss bank and ECN (Electronic
Communication Network) forex broker. Site: <https://www.dukascopy.com>.
It publishes free historical tick data for FX pairs, metals, CFDs on
indices, stocks, commodities and some crypto.

**How data is obtained.**

- Web page "Historical Data Feed":
  <https://www.dukascopy.com/swiss/english/marketwatch/historical/>
- JForex platform: Historical Data Manager / historical tester.
- Raw hourly binary files (`.bi5`, LZMA-compressed) that community tools
  convert to CSV, for example `dukascopy-node`
  (<https://github.com/Leo4815162342/dukascopy-node>) and `go-duka`
  (<https://github.com/Adyzng/go-duka>).

**File properties.**

| Property | Value |
|---|---|
| Delimiter | `,` |
| Header | yes: `Time,Ask,Bid,AskVolume,BidVolume` (JForex) |
| Header of a web export | first column `Gmt time` or `Local time` |
| Quoting | none |
| Order | ascending time |
| One row | one change of best bid and/or best ask |

**Fields.**

| # | Name | Type | Unit | Values / notes |
|---|---|---|---|---|
| 1 | `Time` | `date:dd.MM.yyyy HH:mm:ss.SSS` | ms precision | GMT, see the notes |
| 2 | `Ask` | `decimal` | quote currency | Best ask. 5 decimals for most pairs, 3 for JPY pairs |
| 3 | `Bid` | `decimal` | quote currency | Best bid |
| 4 | `AskVolume` | `decimal` | millions of base currency (JForex) | Liquidity at best ask |
| 5 | `BidVolume` | `decimal` | millions of base currency (JForex) | Liquidity at best bid |

**Parser notes.**

- Web download also offers local time in `Time`; check the name of the column.
- `AskVolume` and `BidVolume` are the liquidity at the best quotes, not traded volume.
- Column order is **Ask before Bid**, unlike most other vendors.
- Volume is in millions in JForex export, but the web export has shown
  units (for example `1500000.00`) instead of millions. The JForex team
  announced a units selector (units / thousands / millions). Detect scale
  by magnitude or make it a parser option.
- Third-party converters use other layouts. `go-duka` writes
  `time,ask,bid,ask_volume,bid_volume` with `yyyy-MM-dd HH:mm:ss.SSS`.
  Another common variant is `yyyy.MM.dd HH:mm:ss.SSS`.
- Bid and ask are always both present in each row.

**Sample:** [01_dukascopy_EURUSD_Ticks.csv](./01_dukascopy_EURUSD_Ticks.csv)

**Sources.**

- JForex forum, format examples and volume meaning:
  <https://www.dukascopy.com/swiss/english/forex/jforex/forum/viewtopic.php?p=64530>,
  <https://www.dukascopy.com/swiss/english/forex/jforex/forum/viewtopic.php?p=93893>
- go-duka converter: <https://github.com/Adyzng/go-duka>

---

### 3.2 HistData.com

**Provider.** HistData.com, a free website with FX history (66+ pairs,
metals, some indices). Site: <https://www.histdata.com>. Data comes from
an FX liquidity source; downloads are monthly ZIP files per pair.
Tick data ("T") is available in "Generic ASCII" format; minute bars in
ASCII, MetaStock, MetaTrader, NinjaTrader and Excel formats.

**File properties.**

| Property | Value |
|---|---|
| File name | `DAT_ASCII_<PAIR>_T_<yyyyMM>.csv`, inside `HISTDATA_COM_ASCII_<PAIR>_T<yyyyMM>.zip` |
| Delimiter | `,` for ticks (`;` for M1 bars) |
| Header | no |
| Quoting | none |
| Time zone | EST **without** daylight saving, i.e. fixed UTC-05:00 all year |

**Fields (tick file).**

| # | Name | Type | Unit | Values / notes |
|---|---|---|---|---|
| 1 | DateTime | `date:yyyyMMdd HHmmssSSS` | ms | One space, then time in 9 digits: `HHmmss` + ms |
| 2 | Bid | `decimal` | quote currency | 6 decimals (e.g. `1.306600`) |
| 3 | Ask | `decimal` | quote currency | 6 decimals |
| 4 | Volume | `int` | - | Always `0` in practice |

**Fields (M1 bar file, for reference).** `yyyyMMdd HHmmss;open;high;low;close;volume`,
bid side, seconds always `00`.

**Parser notes.**

- The time zone is a fixed offset, not `America/New_York`. Using a DST-aware
  zone shifts half of the year by one hour.
- Bid comes before Ask (the opposite of Dukascopy).
- The ZIP also contains a status `.txt` report with gaps; skip non-CSV entries.

**Sample:** [02_histdata_DAT_ASCII_EURUSD_T_201202.csv](./02_histdata_DAT_ASCII_EURUSD_T_201202.csv)

**Sources.**

- Detailed specification: <https://www.histdata.com/f-a-q/data-files-detailed-specification/>
- Sample rows quoted on MultiCharts forum:
  <https://www.multicharts.com/discussion/viewtopic.php?p=124086>

---

### 3.3 TrueFX

**Provider.** TrueFX, a free data service run by Integral (FX trading
technology company). Site: <https://www.truefx.com>. It offers historical
tick-by-tick top-of-book quotes for about 15 major pairs since 2009.
Free registration is required. Files are monthly ZIPs per pair.

**File properties.**

| Property | Value |
|---|---|
| File name | `<PAIR>-<yyyy>-<MM>.csv`, e.g. `EURUSD-2024-10.csv` |
| Delimiter | `,` |
| Header | no |
| Quoting | none |

**Fields.**

| # | Name | Type | Unit | Values / notes |
|---|---|---|---|---|
| 1 | Pair | `string` | - | With slash: `EUR/USD`, `USD/JPY`, ... |
| 2 | Timestamp | `date:yyyyMMdd HH:mm:ss.SSS` | ms | Note colons in time, unlike HistData |
| 3 | Bid | `decimal` | quote currency | Usually 5 decimals (3 for JPY pairs) |
| 4 | Ask | `decimal` | quote currency | |

**Parser notes.**

- Time zone is generally treated as UTC (GMT) by users and tools; TrueFX
  pages do not state it in a form I could verify. Make it configurable.
- No volume column.
- Files are large (millions of rows per month): stream them, do not load
  whole files into memory.

**Sample:** [03_truefx_EURUSD-2024-10.csv](./03_truefx_EURUSD-2024-10.csv)

**Sources.**

- QuestDB tutorial with real `head` output:
  <https://questdb.com/blog/exploring-high-resolution-fx-data/>
- Import guide: <https://forexsb.com/wiki/fsb/manual/truefx_data>

### 3.4 Exness

**Provider.** Exness, a retail FX and CFD broker. Site:
<https://www.exness.com/tick-history/>. It offers the bid and ask ticks of its
symbols since August 2015 without registration, one ZIP file per symbol and
month at `https://ticks.ex2archive.com/ticks/<SYMBOL>/<yyyy>/<MM>/Exness_<SYMBOL>_<yyyy>_<MM>.zip`.
The running month is updated every day. Some months of some symbols are
missing (status 404), for example NZDCHF 2020-06.

**File properties.**

| Property | Value |
|---|---|
| File name | `Exness_<SYMBOL>_<yyyy>_<MM>.csv`, e.g. `Exness_EURUSD_2024_01.csv` |
| Delimiter | `,` |
| Header | yes: `"Exness","Symbol","Timestamp","Bid","Ask"` |
| Quoting | text fields in `"` |

**Fields.**

| # | Name | Type | Unit | Values / notes |
|---|---|---|---|---|
| 1 | Exness | `string` | - | Always `exness` |
| 2 | Symbol | `string` | - | `EURUSD`; account variants carry a suffix (`EURUSDm`) |
| 3 | Timestamp | `date:yyyy-MM-dd HH:mm:ss.SSSZ` | ms | UTC, `Z` at the end |
| 4 | Bid | `decimal` | quote currency | Trailing zeros dropped: `1.102` |
| 5 | Ask | `decimal` | quote currency | |

**Parser notes.**

- No volume column.
- A month of EURUSD is about 1 to 1.4 million rows, 6 to 9 MB zipped.

**Sample:** [19_exness_Exness_EURUSD_2024_01.csv](./19_exness_Exness_EURUSD_2024_01.csv),
the first rows of `Exness_EURUSD_2024_01.zip` downloaded on 2026-11-28.

---

## 4. Trading platform exports

### 4.1 MetaTrader 5

**Provider.** MetaQuotes Ltd. MetaTrader 5 (MT5) is a retail trading
terminal used by many FX/CFD brokers and some exchange brokers (including
MOEX brokers). Site: <https://www.metatrader5.com>. Tick history comes
from the broker's server, so content depends on the broker.

**How data is obtained.** In the terminal: View → Symbols → Ticks →
choose dates → Request → Export Ticks. The same layout is used to import
ticks into custom symbols.

**File properties.**

| Property | Value |
|---|---|
| Delimiter | TAB (`\t`) |
| Header | yes: `<DATE>	<TIME>	<BID>	<ASK>	<LAST>	<VOLUME>	<FLAGS>` |
| Quoting | none |
| Empty cell | value did not change in this tick |
| Encoding | not documented. Handle UTF-8, UTF-8 with BOM and UTF-16 LE with BOM |

**Fields.**

| # | Name | Type | Unit | Values / notes |
|---|---|---|---|---|
| 1 | `<DATE>` | `date:yyyy.MM.dd` | - | Dots as separators |
| 2 | `<TIME>` | `time:HH:mm:ss.SSS` | ms | **Broker server time**, not UTC |
| 3 | `<BID>` | `decimal` or empty | price | Empty if bid did not change |
| 4 | `<ASK>` | `decimal` or empty | price | Empty if ask did not change |
| 5 | `<LAST>` | `decimal` or empty | price | Last trade price; only on exchange symbols |
| 6 | `<VOLUME>` | `decimal` or empty | lots/contracts | Volume of the last trade |
| 7 | `<FLAGS>` | `bitmask` | - | See table below |

**`FLAGS` bits.**

| Value | Constant | Meaning |
|---|---|---|
| 2 | `TICK_FLAG_BID` | Bid changed |
| 4 | `TICK_FLAG_ASK` | Ask changed |
| 8 | `TICK_FLAG_LAST` | Last price changed |
| 16 | `TICK_FLAG_VOLUME` | Volume changed |
| 32 | `TICK_FLAG_BUY` | Tick is a result of a buy trade |
| 64 | `TICK_FLAG_SELL` | Tick is a result of a sell trade |
| 128, 256, 1024, ... | undocumented | Internal flags: ignore |

Typical values: `6` = bid + ask; `24` = last + volume; `56` = buy trade
(32 + 16 + 8); `88` = sell trade (64 + 16 + 8); `96` = both buy and sell
flags at once (occurs on some exchange feeds).

**Parser notes.**

- Keep a running state of bid/ask/last: an empty cell means "unchanged",
  not "zero". Older exports wrote `0.00000` / `0` instead of empty cells.
- Test flags with bitwise AND (`flags & 32 != 0`), never by equality.
- Broker server time is often UTC+2 / UTC+3 with DST. Converting to UTC
  needs the broker's offset history; make it a parser option.
- FX brokers send bid/ask only; `LAST` and `VOLUME` are empty.

**Sample:** [04_metatrader5_EURUSD_ticks.csv](./04_metatrader5_EURUSD_ticks.csv)

**Sources.**

- MQL5 article with export example: <https://www.mql5.com/en/articles/3540>
- `MqlTick` structure: <https://www.mql5.com/en/docs/constants/structures/mqltick>
- Flag values (MQL5 book):
  <https://mql5.com/en/book/applications/timeseries/timeseries_ticks_mqltick>
- Python API flags: <https://www.mql5.com/en/docs/python_metatrader5/mt5copyticksfrom_py>

---

### 4.2 NinjaTrader 8

**Provider.** NinjaTrader Group LLC, US futures broker and trading
platform. Site: <https://ninjatrader.com>. Mainly CME futures, also FX
and stocks via connected data feeds. Tick data is exported and imported
via Tools → Historical Data.

**File properties.**

| Property | Value |
|---|---|
| File name | `<instrument>.<DataType>.txt`, DataType is `Last`, `Bid` or `Ask` |
| File name examples | `ES 12-25.Last.txt`, `EURUSD.Ask.txt`, `MSFT.Last.txt` |
| Delimiter | `;` |
| Header | no |
| Time zone | selected in the import dialog (and by the platform when exporting) |

NinjaTrader has four tick layouts. Detect by field count and by the
number of space-separated parts in field 1.

| Layout | Line format | Fields |
|---|---|---|
| Tick, 1 s | `yyyyMMdd HHmmss;price;volume` | 3 |
| Tick, sub-second | `yyyyMMdd HHmmss fffffff;price;volume` | 3 |
| Tick Replay, 1 s | `yyyyMMdd HHmmss;last;bid;ask;volume` | 5 |
| Tick Replay, sub-second | `yyyyMMdd HHmmss fffffff;last;bid;ask;volume` | 5 |

**Fields (Tick Replay, sub-second; the default export).**

| # | Name | Type | Unit | Values / notes |
|---|---|---|---|---|
| 1 | Timestamp | `date:yyyyMMdd HHmmss fffffff` | 100 ns | A space after the date and the time |
| 2 | Price | `decimal` | price | By DataType: last trade (`.Last`), bid (`.Bid`) or ask (`.Ask`) |
| 3 | Bid | `decimal` | price | Best bid at the moment of the tick |
| 4 | Ask | `decimal` | price | Best ask at the moment of the tick |
| 5 | Volume | `int` | contracts/shares | Trade size (`.Last`) or quote size (`.Bid`/`.Ask`) |

**Parser notes.**

- The instrument and data type come from the **file name**, not the content.
  Futures names contain a space (`ES 12-25`); handle it in paths.
- Fraction `0120000` = 12.0000 ms. Parse as 7-digit integer × 100 ns.
- Many rows can share one timestamp; keep file order.

**Sample:** [05_ninjatrader_ES 12-25.Last.txt](./05_ninjatrader_ES%2012-25.Last.txt)

**Sources.**

- NinjaTrader support answers quoting the help guide format: forum threads 1270368 "Columns
  exported in tick" and 94196 "Historical Data Export Formats" of forum.ninjatrader.com
  (NinjaTrader 8, Platform Technical Support).
- Help guide, exporting: <https://ninjatrader.com/support/helpguides/nt8/exporting.htm>
- Help guide, importing: <https://ninjatrader.com/support/helpGuides/nt8/importing.htm>

---

### 4.3 QuantConnect LEAN

**Provider.** QuantConnect Corporation, cloud algorithmic trading
platform; LEAN is its open-source backtesting engine. Site:
<https://www.quantconnect.com>, engine: <https://github.com/QuantConnect/Lean>.
LEAN reads data from a fixed folder tree of ZIP files, each holding one CSV.

**Folder layout (US equity tick).**

```
equity/usa/tick/<ticker>/<yyyyMMdd>_trade.zip -> <yyyyMMdd>_<ticker>_Trade_Tick.csv
equity/usa/tick/<ticker>/<yyyyMMdd>_quote.zip -> <yyyyMMdd>_<ticker>_Quote_Tick.csv
```

Forex/CFD: `forex/<market>/tick/<ticker>/<date>_quote.zip`.
Futures: `future/<market>/tick/<ticker>/<date>_<tickType>.zip`, one CSV per contract.

**File properties.**

| Property | Value |
|---|---|
| Delimiter | `,` |
| Header | no |
| Date | in the file name only |
| Time zone | time zone of the market: `America/New_York` for US equity; UTC for CME/COMEX futures |

**Fields: US equity trade tick.**

| # | Name | Type | Unit | Values / notes |
|---|---|---|---|---|
| 1 | Time | `int` | ms since midnight | `14400688` = 04:00:00.688 |
| 2 | Price | `fixed(4)` | USD | Real price = raw / 10000. `491800` = 49.18 |
| 3 | Quantity | `int` | shares | |
| 4 | Exchange | `char` | - | Exchange code, e.g. `P` = NYSE Arca, `Q` = Nasdaq |
| 5 | Sale Condition | hex `string` | - | Hex value of `TradeConditionFlags` bitmask |
| 6 | Suspicious | `int` | - | `1` = suspicious tick, `0` = normal |

**Fields: US equity quote tick.** `Time, BidPrice(fixed 4), BidSize,
AskPrice(fixed 4), AskSize, Exchange, Condition(hex), Suspicious`.
Each quote row has one side only; the other side has price and size `0`.

**Parser notes.**

- Scaling by 10000 applies to US equity (and equity options). Forex,
  CFD and futures store actual prices. Choose scale by asset class.
- The condition column is hexadecimal text: parse with base 16.

**Sample:** [17_quantconnect_lean_20140501_spy_Trade_Tick.csv][s17]

**Sources.**

- US equity format: <https://www.quantconnect.com/docs/v2/lean-engine/data-format/us-equity>
- Core data types: <https://www.quantconnect.com/docs/v2/lean-engine/data-format/core-data-types>
- Futures: <https://www.quantconnect.com/docs/v2/lean-engine/data-format/futures>
- Forex/CFD: <https://www.quantconnect.com/docs/v2/lean-engine/data-format/forex-and-cfd>

### 4.4 MetaTrader 5 history files

**Provider.** MetaQuotes Ltd. Besides the text exports of 4.1, the MetaTrader 5 terminal keeps
the history it downloads from the broker in binary files of its data folder (File → Open Data
Folder). MetaQuotes calls them proprietary and "not intended for direct access": the layout
below was found by reading real files (EURUSD `2025.hcc`, `2003.hcs` and `2026.hcs`, USDCHF
`201202.tkc`, terminal of 2026) and is checked by the importers. metabox only reads these files,
never writes them.

**Folder layout.**

```
Bases/<server>/history/<symbol>/<yyyy>.hcc        M1 bars of a year
Bases/<server>/history/<symbol>/<yyyy>.hcs        M1 bars of a year, bit packed (see below)
Bases/<server>/history/<symbol>/cache/<TF>.hc     bars of other timeframes (not imported)
Bases/<server>/ticks/<symbol>/<yyyymm>.tkc        ticks of a month
```

The file name has no symbol: the header has it (UTF-16 at offset 0xA4), and so does the name
of the folder over the file. metabox takes the header; a file with an empty header symbol takes
the name of its folder. Import `Bases/<server>/history` or `Bases/<server>/ticks` as a folder to
take every symbol of a server at once; one file can be imported as well.

**File properties.**

| Property | Value |
|---|---|
| Encoding | binary, little-endian; strings UTF-16 LE, zero padded |
| Detection | `uint32` version (502 hcc, 501 hcs, 509 tkc), title at 0x84 ("History", "Ticks") |
| Time | Unix time in broker server time: seconds (hcc, hcs), milliseconds (tkc) |
| Order | hcc, hcs: blocks by date; tkc: index and blocks from the newest day |

**`.hcc` header (fixed, 0x3B28 = 15144 bytes).**

| Offset | Type | Value |
|---|---|---|
| 0x0000 | `uint32` | file version, 502 |
| 0x0004 | `wchar[64]` | "Copyright 2000-2026, MetaQuotes Ltd." |
| 0x0084 | `wchar[16]` | "History" |
| 0x00A4 | `wchar[32]` | symbol |
| 0x00E4 | entry[366] | day index, 18 bytes per entry |
| 0x1AA0 | `uint32` | number of used entries |
| 0x1EA8 | `uint32` | Unix time, probably of the last update |

Day index entry: `uint16` date (`(year - 1970) << 9 | month << 5 | day`), `uint16` bars,
`uint32` time of the last sync, `uint16` unknown code, `uint32` block size
(`bars * 60 + 189`), `uint32` block offset.

**`.hcc` day block.** 189 bytes of header, then `bars` records of `MqlRates`.

| Offset | Type | Value |
|---|---|---|
| 0 | `uint16` | block version, 129 |
| 2 | `wchar[32]` | symbol |
| 66 | `uint16` x 3 | code, date, date |
| 72 | `uint32` x 2 | data size (`bars * 60`), twice; differing sizes are not supported |
| 80 | `uint32` | data size * 8 |
| 84 | `uint32` | bars |
| 88 | `uint8`, `uint32` | 2, time of the last sync |
| 93 | `uint16`, `uint16`, `uint32` | 5, 2, 1 |
| 101 | `int32` | spread of the first bar |
| 105 | `byte[16]` | unknown |
| 129 | `MqlRates` | D1 bar of the day |
| 189 | `MqlRates[bars]` | M1 bars |

`MqlRates` is packed, 60 bytes: `int64` time (s), `double` open, high, low, close, `int64` tick
volume, `int32` spread, `int64` real volume.

**`.hcs` file.** The same bars of a year, bit packed. The header is the hcc header with version
501. The day index entry has no bar count: `uint16` date, `uint16` date, `uint32` time of the
last sync, `uint16` unknown code, `uint32` block size (`129 + packed data`), `uint32` block
offset. The copies checked had no folder: the place of hcs files in `Bases` is assumed to be the
one of hcc. Checked on EURUSD 2003 (261 days, 367 790 bars) and 2026 (241 days, 346 398 bars):
every day ends exactly at its bit count with its bar count, the D1 bar of every day matches its
M1 bars, the last close of 2026 equals the bid of a Market Watch export.

**`.hcs` day block.** 129 bytes of header, then a bit stream.

| Offset | Type | Value |
|---|---|---|
| 0 | `uint16` | block version, 129 |
| 2 | `wchar[32]` | symbol |
| 66 | `uint16` x 3 | code, date, date |
| 72 | `uint32` x 2 | packed data size, twice |
| 80 | `uint32` | bits of the stream |
| 84 | `uint32` | bars |
| 88 | `uint8`, `uint32` | 2, time of the last sync |
| 93 | `uint16` | digits of the prices (5 for EURUSD) |
| 95 | `uint16`, `uint32` | 2, 1 |
| 101 | `int32` | spread of the first bar |
| 105 | `byte[20]` | D1 bar, coded as one bar of the stream (sum of tick volumes, least spread) |
| 125 | `int32` | unknown |
| 129 | bits | commands and bars |

**`.hcs` numbers.** Bits go from the lowest bit of every byte. A number is a length L in 2-bit
groups (each group adds its value; a group of 3 means one more group), then a sign bit when the
field is signed (also for zero), then 2L bits of the value, the lowest bit first. The writer
takes the shortest length.

**`.hcs` stream.** Commands: an unsigned `command`, an unsigned `count`, then

- 0: an unsigned Unix time in seconds, then `count` bars from that minute;
- 1: `count` bars of the next minutes;
- 2: `count` minutes without bars.

A bar is six numbers in points: open minus the previous close (signed; 0 is the previous close
at the start of a day), high minus open, open minus low, close minus open (signed), tick volume,
spread (signed). Real volume is not stored. A full day of 2026 is `0 1 <time>`, one bar,
`1 1439` and 1439 bars.

**`.tkc` header (fixed, 0x45DC = 17884 bytes).** Version 509 at 0, copyright at 0x04, "Ticks" at
0x84, symbol at 0xA4, day index of 31 entries x 48 bytes at 0xE4, number of used entries at
0x6B4, time of the last update at 0x6B8. Index entry: `uint16` date, `uint16` date, `uint32`
time of the server copy, `uint32` block size (`419 + packed data`), `uint32` block offset,
`uint32` 52 (bytes of one tick over all columns), `uint32` checksum, `uint32` ticks, 20 zero
bytes.

**`.tkc` day block.**

| Offset | Type | Value |
|---|---|---|
| 0 | `uint16` | block version, 115 |
| 2 | `wchar[32]` | symbol |
| 66 | `uint16` x 2 | date, date |
| 70 | `uint32` x 2 | size of the column table + packed data, twice |
| 82 | `uint32` | ticks |
| 115 | `uint32` | size of the column table, 304 |
| 119 | `uint32` | packed data size |
| 123 | `uint32` | ticks |
| 163 | `uint32` | number of columns, 7 |
| 167 | column[7] | 36 bytes each |
| 419 | | packed data: one zlib stream per column |

Column entry: `uint32` offset from the start of the packed data, `uint32` packed size, `uint32`
raw size, `uint32` column id, `uint32` CRC32 of the raw column, 16 zero bytes.

| Id | Bytes per tick | Value |
|---|---|---|
| 0x01 | 8 | time in ms: the first value is absolute, the next ones are deltas |
| 0x02 | 8 | bid, `double` |
| 0x04 | 8 | ask, `double` |
| 0x08 | 8 | last, `double` (zero for FX) |
| 0x10 | 8 | volume (zero for FX) |
| 0x40 | 8 | flags as in 4.1: 2 bid changed, 4 ask changed; 0x80 is always set |
| 0x80 | 4 | unknown (zero in the checked file) |

**Parser notes.**

- Columns hold full values, not "unchanged" gaps as the text export does.
- Check the CRC32 of every unpacked column; the zlib Adler-32 then adds nothing. Some files
  (USDJPY 2019.12 of the user, all its days) keep the CRC32 of the time column over the absolute
  times, not over the stored deltas: accept both.
- Ticks with a zero bid or ask are skipped, as in 4.1: last and volume are not stored.
- Not known: the 16-bit code and the 16-byte field of hcc blocks, the checksum of tkc blocks,
  column 0x80. Files of 2010-2012 had another layout (42-byte bar records): other versions are
  refused.
- hcs prices are points divided by 10 to the power of the digits at 93; only EURUSD (5 digits)
  was checked. Not known: the code at 66 and the `int32` at 125 of hcs blocks; some blocks have
  one spare byte after the last bit.

**Samples:** [20_metatrader5_EURUSD_201707.tkc][s20],
[09_metatrader5_EURUSD_2024.hcc](../candle_samples/09_metatrader5_EURUSD_2024.hcc) and
[10_metatrader5_EURUSD_2024.hcs](../candle_samples/10_metatrader5_EURUSD_2024.hcs) (the same
bars). Help → Supported Import Formats shows their records as tab separated text.

**Sources.**

- Files and folders of the terminal:
  <https://www.metatrader5.com/en/terminal/help/start_advanced/structure>
- How the terminal stores bars (hcc, hc):
  <https://www.mql5.com/en/book/applications/timeseries/timeseries_storage_tech>
- `MqlRates`: <https://www.mql5.com/en/docs/constants/structures/mqlrates>
- `MqlTick`: <https://www.mql5.com/en/docs/constants/structures/mqltick>

---

## 5. US equities and futures vendors

### 5.1 Kibot

**Provider.** Kibot, US vendor of historical intraday data for US
stocks, ETFs, futures and forex. Site: <http://www.kibot.com>. Data is
sold per symbol or as packages; free samples are offered.

**File properties.**

| Property | Value |
|---|---|
| Delimiter | `,` |
| Header | no |
| Time zone | US Eastern (ET) |
| Order | consecutive trades, no aggregation |

**Fields: "Tick with bid/ask" (sample format).**

| # | Name | Type | Unit | Values / notes |
|---|---|---|---|---|
| 1 | Date | `date:MM/dd/yyyy` | - | US order: month first |
| 2 | Time | `time:HH:mm:ss` or `HH:mm:ss.SSS` | s or ms | Millisecond files use `.SSS` |
| 3 | Price | `decimal` | USD | Trade price |
| 4 | Bid | `decimal` | USD | NBBO bid at the moment of the trade |
| 5 | Ask | `decimal` | USD | NBBO ask at the moment of the trade |
| 6 | Size | `int` | shares/contracts | Trade size |

Plain tick files (without bid/ask) use `Date,Time,Price,Size`.

**Parser notes.**

- 4 fields = plain tick, 6 fields = tick with bid/ask.
- `MM/dd` vs `dd/MM` cannot be told apart for days ≤ 12; do not
  auto-detect, fix the layout per source.

**Sample:** [06_kibot_IBM_tickbidask.txt](./06_kibot_IBM_tickbidask.txt)

**Source.** Data format section: <http://www.kibot.com/support.aspx>

---

### 5.2 Polygon.io / Massive flat files

**Provider.** Polygon.io, US market-data API company, renamed
**Massive** (site <https://massive.com>; old site <https://polygon.io>).
Covers all US stock exchanges and the SIP, US options (OPRA), indices,
forex, crypto and CME futures. "Flat files" are daily gzipped CSV files
delivered via an S3-compatible endpoint, one file per day per data type
(all tickers in one file).

**File properties.**

| Property | Value |
|---|---|
| Compression | gzip (`.csv.gz`) |
| Delimiter | `,` |
| Header | yes |
| Quoting | RFC 4180: fields with commas (multi-value `conditions`) are in `"..."` |
| Time stamps | Unix epoch **nanoseconds**, UTC |
| Availability | end-of-day, next day around 11:00 ET |

**Fields: stocks trades** (`S3 /stocks/trades`).

| # | Name | Type | Unit | Values / notes |
|---|---|---|---|---|
| 1 | `ticker` | `string` | - | Exchange symbol, e.g. `AAPL`, `BRK.A` |
| 2 | `conditions` | list of `int` | - | Condition codes: empty, `37`, or a quoted list `"12,37"` |
| 3 | `correction` | `int` | - | Trade correction indicator; `0` = normal |
| 4 | `exchange` | `int` | - | Exchange ID; names from `/v3/reference/exchanges` of Massive |
| 5 | `id` | `string` | - | Trade ID; unique per (ticker, exchange, TRF), not globally |
| 6 | `participant_timestamp` | `ts:ns` | ns | Time the trade was generated at the exchange |
| 7 | `price` | `decimal` | USD per share | |
| 8 | `sequence_number` | `int` | - | Increasing per ticker, resets each day, may have gaps |
| 9 | `sip_timestamp` | `ts:ns` | ns | Time the SIP received the trade |
| 10 | `size` | `decimal` | shares | Can be fractional on newer data |
| 11 | `tape` | `int` | - | `1` = A (NYSE-listed), `2` = B (NYSE Arca, American), `3` = C (Nasdaq) |
| 12 | `trf_id` | `int` | - | TRF identifier; `0` when not a TRF trade |
| 13 | `trf_timestamp` | `ts:ns` | ns | Time TRF received the trade; `0` when absent |

**Fields: stocks quotes** (`S3 /stocks/quotes`), header order in files:
`ticker, ask_exchange, ask_price, ask_size, bid_exchange, bid_price,
bid_size, conditions, indicators, participant_timestamp, sequence_number,
sip_timestamp, tape, trf_timestamp`.
`ask_price = 0` with `ask_size = 0` means no ask (see sample).

**Parser notes.**

- Map columns **by header name**, not by position: the documented order
  and the order in sample tables differ (`ticker` first vs last).
- `conditions` must be parsed with a real CSV reader that supports quotes.
- Other asset classes (options, crypto, futures) use different column sets;
  for example CME futures trades have `ticker, timestamp, sequence_number,
  report_sequence, price, size, correction, exchange, session_end_date`.

**Samples:**
[13_polygon_massive_us_stocks_trades.csv](./13_polygon_massive_us_stocks_trades.csv),
[14_polygon_massive_us_stocks_quotes.csv](./14_polygon_massive_us_stocks_quotes.csv)

**Sources.**

- Stocks trades: <https://massive.com/docs/flat-files/stocks/trades.md>
- Stocks quotes: <https://massive.com/docs/flat-files/stocks/quotes.md>
- CME futures trades: <https://massive.com/docs/flat-files/futures/trades/cme.md>
- Example row and field meaning: <https://massive.com/blog/insights-from-trade-level-data>
- Trade conditions: <https://massive.com/knowledge-base/article/stock-trade-conditions>

---

### 5.3 Databento

**Provider.** Databento, Inc., US market-data vendor that captures
exchange feeds directly. Site: <https://databento.com>. Datasets include
CME Globex (`GLBX.MDP3`), US equity exchanges (Nasdaq, NYSE, Cboe, IEX
and others), OPRA options, ICE and Eurex. Native format is DBN (binary);
CSV and JSON are export encodings with identical fields.

**File properties.**

| Property | Value |
|---|---|
| Delimiter | `,` |
| Header | yes |
| Compression | optional zstd (`.csv.zst`) |
| Prices | fixed-point integers, 1 unit = 1e-9, unless "decimal prices" (`pretty_px`) was selected |
| Timestamps | Unix epoch nanoseconds, unless pretty timestamps were selected (ISO 8601) |
| Null price | `UNDEF_PRICE` = 9223372036854775807 (raw), empty in decimal CSV |

**Fields: `trades` schema.**

| # | Name | Type | Unit | Values / notes |
|---|---|---|---|---|
| 1 | `ts_recv` | `ts:ns` (uint64) | ns | Receive time of Databento capture; monotonic per symbol |
| 2 | `ts_event` | `ts:ns` (uint64) | ns | Matching-engine receive time (FIX tag 60) |
| 3 | `rtype` | `uint8` | - | Record type; always `0` (MBP-0) in trades |
| 4 | `publisher_id` | `uint16` | - | Dataset + venue ID, e.g. `1` = GLBX.MDP3 on CME |
| 5 | `instrument_id` | `uint32` | - | Numeric instrument ID assigned by the venue |
| 6 | `action` | `char` | - | Always `T` (trade) in this schema |
| 7 | `side` | `char` | - | Aggressor: `A` = seller, `B` = buyer, `N` = not specified |
| 8 | `depth` | `uint8` | - | Book level; `0` for trades |
| 9 | `price` | `fixed(9)` int64 | price | `6712250000000` = 6712.25 |
| 10 | `size` | `uint32` | contracts/shares | |
| 11 | `flags` | `bitmask` uint8 | - | See table below |
| 12 | `ts_in_delta` | `int32` | ns | `ts_recv` minus exchange send time |
| 13 | `sequence` | `uint32` | - | Venue message sequence number |
| 14 | `symbol` | `string` | - | Optional; present when symbols were mapped on export |

**`flags` bits.**

| Value | Name | Meaning |
|---|---|---|
| 128 | `F_LAST` | Last record of an event for this instrument |
| 64 | `F_TOB` | Top-of-book message |
| 32 | `F_SNAPSHOT` | From replay / snapshot server |
| 16 | `F_MBP` | Aggregated price level message |
| 8 | `F_BAD_TS_RECV` | `ts_recv` may be inaccurate |
| 4 | `F_MAYBE_BAD_BOOK` | Unrecoverable channel gap detected |
| 2 | `F_PUBLISHER_SPECIFIC` | Meaning depends on `publisher_id` |
| 1 | reserved | Ignore |

**Other `action` values** (other schemas such as MBO): `A` add,
`M` modify, `C` cancel, `R` clear book, `T` trade, `F` fill, `N` none.

**Parser notes.**

- Store `price` as `int64` with scale 9; never convert through `float64`
  before you know the tick size.
- `ts_event` and `ts_recv` are uint64; values fit in int64 until year 2262.
- Map columns by header name; other schemas (`mbp-1`, `tbbo`, `mbo`) add
  `bid_px_00`, `ask_px_00`, `order_id` etc.

**Sample:** [12_databento_GLBX_trades.csv](./12_databento_GLBX_trades.csv)

**Sources.**

- Trades schema: <https://databento.com/docs/schemas/trades>
- Common fields, enums and flags:
  <https://databento.com/docs/standards-and-conventions/common-fields-enums-types>

---

## 6. Crypto exchanges and vendors

Crypto trades always have a known aggressor side, because exchanges
report it. The field name and polarity differ by exchange; see
section 8.3.

### 6.1 Binance public data

**Provider.** Binance, the largest crypto exchange by volume. Public
historical data site: <https://data.binance.vision>, documentation:
<https://github.com/binance/binance-public-data>. Free, no registration.
Markets: spot, USD-M futures, COIN-M futures, options.

**URL pattern (spot trades).**

```
https://data.binance.vision/data/spot/daily/trades/<SYMBOL>/<SYMBOL>-trades-<yyyy-MM-dd>.zip
https://data.binance.vision/data/spot/monthly/trades/<SYMBOL>/<SYMBOL>-trades-<yyyy-MM>.zip
```

Every ZIP has a sibling `.CHECKSUM` file with SHA-256 for verification.

**File properties.**

| Property | Value |
|---|---|
| Delimiter | `,` |
| Header | spot: no. Futures: may have a header row; always detect it |
| Booleans | `True` / `False` (spot), `true` / `false` (futures) |
| Time | spot: ms before 2025-01-01, **µs from 2025-01-01**; futures: ms |

**Fields: spot `trades`.**

| # | Name | Type | Unit | Values / notes |
|---|---|---|---|---|
| 1 | `id` | `uint` | - | Trade ID, increasing per symbol |
| 2 | `price` | `decimal` | quote asset | 8 decimals in text |
| 3 | `qty` | `decimal` | base asset | |
| 4 | `quote_qty` | `decimal` | quote asset | `price × qty` |
| 5 | `time` | `ts:ms` / `ts:us` | see above | |
| 6 | `is_buyer_maker` | `bool` | - | `True` = buyer was maker, so **seller was the aggressor** |
| 7 | `is_best_match` | `bool` | - | Almost always `True` |

**Other Binance trade files.**

- Spot `aggTrades`: `agg_trade_id`, `price`, `quantity`, `first_trade_id`, `last_trade_id`,
  `transact_time`, `is_buyer_maker`, `is_best_match`
- USD-M futures `trades`: `id`, `price`, `qty`, `quote_qty`, `time`, `is_buyer_maker`
- COIN-M futures `trades`: `id`, `price`, `qty`, `base_qty`, `time`, `is_buyer_maker`
- Futures `aggTrades`: `agg_trade_id`, `price`, `quantity`, `first_trade_id`, `last_trade_id`,
  `transact_time`, `is_buyer_maker`

**Parser notes.**

- Detect the time unit by digit count: 13 digits = ms, 16 digits = µs.
- Detect a header: first field is non-numeric.
- `is_buyer_maker` polarity is a classic bug source: aggressor side =
  `sell` when `True`.

**Sample:** [07_binance_BTCUSDT-trades-2025-01-01.csv](./07_binance_BTCUSDT-trades-2025-01-01.csv)

**Sources.**

- <https://github.com/binance/binance-public-data>
- Binance.US field descriptions: <https://www.binance.us/institutions/market-history>

---

### 6.2 Bybit public trading history

**Provider.** Bybit, a large crypto derivatives and spot exchange. Site:
<https://www.bybit.com>. Public archive: <https://public.bybit.com>,
directory `trading/` for derivatives trades. Free, no registration.

**URL pattern (derivatives).**

```
https://public.bybit.com/trading/<SYMBOL>/<SYMBOL><yyyy-MM-dd>.csv.gz
```

**File properties.**

| Property | Value |
|---|---|
| Compression | gzip |
| Delimiter | `,` |
| Header | yes |
| Order | ascending time in current files |
| Order of old files | some old inverse files (before about 2021-12) are in **descending** order |

**Fields.**

| # | Name | Type | Unit | Values / notes |
|---|---|---|---|---|
| 1 | `timestamp` | `ts:s` decimal | s with µs fraction | `1609545599.766732`, see the notes |
| 2 | `symbol` | `string` | - | `BTCUSD`, `BTCUSDT`, ... |
| 3 | `side` | `enum` | - | `Buy` / `Sell`: taker (aggressor) side |
| 4 | `size` | `decimal` | contracts | Inverse: USD contracts; linear: base coin |
| 5 | `price` | `decimal` | quote | |
| 6 | `tickDirection` | `enum` | - | `PlusTick`, `ZeroPlusTick`, `MinusTick`, `ZeroMinusTick` |
| 7 | `trdMatchID` | `string` | - | UUID of the match |
| 8 | `grossValue` | `decimal` | - | Trade value in the smallest settlement units, see the notes |
| 9 | `homeNotional` | `decimal` | base/contract units | |
| 10 | `foreignNotional` | `decimal` | quote/coin units | |

`tickDirection`: `PlusTick` = price above previous trade;
`ZeroPlusTick` = same as previous, previous change was up;
`MinusTick` = below previous; `ZeroMinusTick` = same, previous change down.

**Parser notes.**

- Some old files have whole seconds in `timestamp`.
- `grossValue` is in the smallest settlement units: in the sample 1e-8 BTC, so
  `foreignNotional = grossValue / 1e8`.
- Sort or reverse when the first timestamp is larger than the last.
- The layout is inherited from BitMEX public dumps; a parser for one
  works for the other.
- Spot archives on the same server use a different layout (not covered here).

**Sample:** [08_bybit_BTCUSD2021-01-01.csv](./08_bybit_BTCUSD2021-01-01.csv)

**Sources.**

- Real header and rows: <https://note.com/bot_mac/n/ne9d07026fd48>
- `tickDirection` enum: <https://bybit-exchange.github.io/docs/v5/enum>
- Order/timestamp change note:
  <https://cljdoc.org/d/io.github.bortexz/bybit/0.0.2/api/bortexz.bybit.public-data>

---

### 6.3 Kraken Time and Sales

**Provider.** Kraken (Payward, Inc.), US crypto exchange founded in 2011.
Site: <https://www.kraken.com>. Kraken publishes the full trade history
of every spot pair as downloadable ZIP archives, updated quarterly.

**Download.** Full archive split into ~2 GB parts
(`Kraken_Trades_Full*.zip.part00` ... with `Trades_Full_PARTS_SHA256SUMS.txt`),
plus quarterly incremental ZIPs (`Kraken_Trades_<yyyy>Q<n>.zip`). Each
archive includes `MANIFEST.json`.

**File properties.**

| Property | Value |
|---|---|
| One file | one currency pair |
| Delimiter | `,` |
| Header | yes |
| Order | ascending timestamp |

**Fields.**

| # | Name | Type | Unit | Values / notes |
|---|---|---|---|---|
| 1 | `timestamp` | Unix epoch | not documented | Seconds, maybe a fraction; detect by magnitude |
| 2 | `price` | `decimal` | quote currency | |
| 3 | `volume` | `decimal` | base currency | |
| 4 | `type` | `char` | - | `b` = buy, `s` = sell (aggressor side) |
| 5 | `order_type` | `char` | - | `l` = limit, `m` = market |
| 6 | `misc` | `string` | - | Usually empty; values not documented |
| 7 | `trade_id` | `uint` | - | |

**Parser notes.**

- Older archives (before this layout) had only 3 columns:
  `timestamp,price,volume` without header. Support both by field count.
- Pair name comes from the file name (Kraken codes like `XBTUSD`, `XXBTZUSD`).

**Sample:** [09_kraken_XBTUSD.csv](./09_kraken_XBTUSD.csv)

**Source.** <https://support.kraken.com/hc/en-us/articles/360047543791>

---

### 6.4 Tardis.dev

**Provider.** Tardis.dev, a commercial crypto market-data vendor that
records raw WebSocket feeds of 40+ exchanges (Binance, Bybit, Deribit,
OKX, BitMEX, Coinbase, Kraken and others) since 2019. Site:
<https://tardis.dev>. It sells "downloadable CSV files" in one
**normalized** layout for all exchanges. The first day of each month is
free without an API key.

**URL pattern.**

```
https://datasets.tardis.dev/v1/<exchange>/<data_type>/<yyyy>/<MM>/<dd>/<SYMBOL>.csv.gz
```

**File properties.**

| Property | Value |
|---|---|
| Compression | gzip |
| Delimiter | `,` |
| Header | yes |
| Time | Unix epoch microseconds, UTC |

**Fields: `trades`.**

| # | Name | Type | Unit | Values / notes |
|---|---|---|---|---|
| 1 | `exchange` | `string` | - | Tardis exchange ID: `binance`, `bitmex`, `deribit`, ... |
| 2 | `symbol` | `string` | - | Exchange symbol, upper case |
| 3 | `timestamp` | `ts:us` | µs | Exchange time; `local_timestamp` when the exchange gives none |
| 4 | `local_timestamp` | `ts:us` | µs | Time Tardis received the message |
| 5 | `id` | `string` | - | Exchange trade ID; may be empty |
| 6 | `side` | `enum` | - | Taker side: `buy`, `sell`, `unknown` |
| 7 | `price` | `decimal` | quote | |
| 8 | `amount` | `decimal` | exchange units | Contracts or base coin, as the exchange reports |

**Fields: `quotes`** (top of book).
`exchange, symbol, timestamp, local_timestamp, ask_amount, ask_price,
bid_price, bid_amount`. Ask/bid fields are **empty** when that side of
the book is empty.

Other Tardis data types: `incremental_book_L2`, `book_snapshot_25`,
`book_snapshot_5`, `derivative_ticker`, `liquidations`, `options_chain`,
`book_ticker`.

**Parser notes.**

- `local_timestamp` is monotonic within a file; `timestamp` may not be.
- `amount` units differ per exchange (for example BitMEX XBTUSD is in USD
  contracts).

**Samples:** [10_tardis_trades.csv](./10_tardis_trades.csv),
[11_tardis_quotes.csv](./11_tardis_quotes.csv)

**Sources.**

- Data types: <https://docs.tardis.dev/downloadable-csv-files/data-types>
- Overview and downloads: <https://docs.tardis.dev/downloadable-csv-files/overview>

---

## 7. Moscow Exchange (MOEX)

### 7.1 Finam export

**Provider.** Finam (АО «Финам»), a Russian broker and financial portal.
Site: <https://www.finam.ru>. Its "Экспорт котировок" page
(<https://www.finam.ru/profile/moex-akcii/sberbank/export/>, one page per
instrument) gives free historical data for MOEX stocks, futures (FORTS),
currencies, indices and some foreign instruments. Trades ("тики") can be
downloaded for **one day per request**. It is the de facto standard text
format of the Russian retail quant community (TSLab, StockSharp,
QUIK scripts, Wealth-Lab).

**Export options (user-selectable on the page).** Date layout
(`yyyyMMdd`, `yyMMdd`, `ddMMyy`, `dd/MM/yy`, `MM/dd/yy`), time layout
(`HHmmss`, `HHmm`, `HH:mm:ss`, `HH:mm`), field separator (comma, dot,
semicolon, tab, space), decimal separator, header on/off, file extension
`.txt` or `.csv`.

**Tick layouts offered.**

| Layout |
|---|
| `TICKER, PER, DATE, TIME, LAST, VOL` (default) |
| `TICKER, DATE, TIME, LAST, VOL` |
| `TICKER, DATE, TIME, LAST` |
| `DATE, TIME, LAST, VOL` |
| `DATE, TIME, LAST` |
| `DATE, TIME, LAST, VOL, ID` |
| `DATE, TIME, LAST, VOL, ID, OPER` |

**Fields.**

| Name | Type | Unit | Values / notes |
|---|---|---|---|
| `<TICKER>` | `string` | - | Instrument code: `SBER`, `GAZP`, `SPFB.RTS-9.15` (futures) |
| `<PER>` | `int` | - | Period: `0` = ticks (bars use minutes: `1`, `5`, `60`, or `D`, `W`, `M`) |
| `<DATE>` | `date:yyyyMMdd` (default) | - | |
| `<TIME>` | `time:HHmmss` (default) | s | Moscow time. No sub-second precision |
| `<LAST>` | `decimal` | RUB (or quote currency) | Trade price, often padded to 7 decimals |
| `<VOL>` | `int` | lots | Trade size in lots, not shares |
| `<ID>` | `uint` | - | Exchange trade number |
| `<OPER>` | `char` | - | `B` = buy aggressor, `S` = sell aggressor |

**Parser notes.**

- Header names are in angle brackets: `<TICKER>`. Use the header to map
  columns; it is the only reliable way, since layouts are user-chosen.
- The header can be off; then the layout must be supplied by the user.
- Several trades share one second; keep file order (or `ID` order).
- With decimal separator `,` and field separator `;`, prices look like
  `300,11`. Support both.

**Samples:** [15_finam_SBER_ticks_default.txt](./15_finam_SBER_ticks_default.txt),
[16_finam_SBER_ticks_id_oper.txt](./16_finam_SBER_ticks_id_oper.txt)

**Sources.**

- List of tick layouts (Finam staff answer): <https://smart-lab.ru/blog/993785.php>
- Field meaning: <https://excelvba.ru/programmes/Rates>
- Export settings example: <https://forum.finam.ru/posts/t7298-Downloader>

---

### 7.2 MOEX Full Orders Log (type A)

**Provider.** Moscow Exchange (Московская биржа), the main Russian
exchange. Site: <https://www.moex.com>. It sells historical "registers":
type A = all orders and all trades (full order log), type B = all trades
and best orders, type C = all trades. Equities, bonds, FX and money
markets use this layout; the derivatives market uses a different one.
Free samples are on the product page.

**File properties.**

| Property | Value |
|---|---|
| Format | TXT with CSV structure |
| Delimiter | `,` |
| Header | the samples show column names; check your delivery |
| Session | main (day) trading session |
| Size | about 1-3 GB per day uncompressed (all instruments) |

**Fields.**

| # | Name | Type | Unit | Values / notes |
|---|---|---|---|---|
| 1 | `NO` | `int` | - | Record number |
| 2 | `SECCODE` | `string` | - | Security code: `SBER`, `GAZP`, ... |
| 3 | `BUYSELL` | `char` | - | `B` = buy order, `S` = sell order |
| 4 | `TIME` | `int` | - | `HHMMSSZZZ` (ms) or `HHMMSSZZZXXX` (µs), see the notes |
| 5 | `ORDERNO` | `int` | - | Order number |
| 6 | `ACTION` | `int` | - | `0` = cancel, `1` = add, `2` = trade |
| 7 | `PRICE` | `decimal` | RUB | Order price; `0` for market orders |
| 8 | `VOLUME` | `int` | lots | Add: visible size; trade: trade size; cancel: remaining size |
| 9 | `TRADENO` | `int` | - | Only when `ACTION=2` |
| 10 | `TRADEPRICE` | `decimal` | RUB | Only when `ACTION=2` |

**Parser notes.**

- `TIME` is `HHMMSSZZZ` (ms) in the English spec; samples of the Russian spec have 12 digits
  `HHMMSSZZZXXX` (µs). The leading zero is dropped before 10:00 (`70007846089` =
  07:00:07.846089).
- `TIME` is an integer without leading zeros: left-pad to 9 or 12 digits
  depending on the file before splitting.
- `TRADENO` and `TRADEPRICE` are empty for `ACTION` 0 and 1.
- A trade usually appears once for each matched order (aggressive and
  resting), with the same `TRADENO`; deduplicate by `TRADENO` to get a
  trade tape.

**Sample:** [18_moex_orderlog_typeA.txt](./18_moex_orderlog_typeA.txt)

**Sources.**

- English spec: <https://www.moex.com/a1680>
- Russian spec (PDF): <https://www.moex.com/files/4r55y4ybjehjs5jxmn8d1zwtmr>
- Product page with samples: <https://www.moex.com/a2869>
- Derivatives market layout: <https://www.moex.com/a1681>

---

## 8. Writing a universal parser

### 8.1 Unified record

All 18 layouts map into two record kinds: quote and trade (plus the MOEX
order event). A minimal Go model:

```go
type Side uint8
type Kind uint8

const (
	SideUnknown Side = iota
	SideBuy
	SideSell
)

const (
	KindQuote Kind = iota
	KindTrade
	KindOrder
)

type Tick struct {
	Time       int64
	LocalTime  int64
	Source     string
	Symbol     string
	Kind       Kind
	Price      int64
	BidPrice   int64
	AskPrice   int64
	Size       int64
	BidSize    int64
	AskSize    int64
	PriceScale int8
	SizeScale  int8
	Side       Side
	TradeID    string
	Flags      uint32
}
```

`Time` and `LocalTime` are Unix nanoseconds UTC; prices and sizes are
fixed-point with per-file scale.

### 8.2 Timestamp normalization

| Source | Raw | To UTC nanoseconds |
|---|---|---|
| Dukascopy | `16.05.2012 00:00:01.211` GMT | parse, UTC |
| HistData | `20120201 000003660` | parse, then add 5 h (fixed EST) |
| TrueFX | `20241001 00:00:00.104` | parse, UTC (configurable) |
| MetaTrader 5 | `2017.07.03` + `00:03:47.212` | parse, subtract broker offset |
| NinjaTrader | `20251124 143000 0120000` | parse + fraction × 100, apply chosen zone |
| Kibot | `11/24/2025` + `09:30:00` | parse in `America/New_York` |
| Binance | `1735689600010866` | ×1000 if 16 digits, ×1e6 if 13 digits |
| Bybit | `1609545599.766732` | split on `.`, seconds × 1e9 + fraction padded to 9 digits |
| Kraken | epoch number | detect unit by magnitude |
| Tardis | `1585699202957000` | × 1000 |
| Databento | `1763994600000398112` | as is |
| Polygon / Massive | `1712306654208705342` | as is |
| Finam | `20251124` + `100000` | parse in `Europe/Moscow` |
| LEAN | `14400688` + date from file name | midnight of date in data zone + ms |
| MOEX order log | `100000429850` + date from file name | left-pad, parse, `Europe/Moscow` |

Do not parse decimal seconds through `float64`: `1609545599.766732`
loses microseconds in a double. Split the string.

### 8.3 Aggressor side mapping

| Source | Field | Buy aggressor | Sell aggressor |
|---|---|---|---|
| MetaTrader 5 | `FLAGS` | bit 32 set | bit 64 set |
| Binance | `is_buyer_maker` | `False` | `True` |
| Bybit | `side` | `Buy` | `Sell` |
| Kraken | `type` | `b` | `s` |
| Tardis | `side` | `buy` | `sell` |
| Databento | `side` | `B` | `A` |
| Finam | `<OPER>` | `B` | `S` |
| Others | - | infer: price ≥ ask → buy, price ≤ bid → sell | |

### 8.4 Price storage

- Parse decimal text directly into `int64` mantissa + scale, without floats.
- Databento: scale 9 already. LEAN equity: scale 4 already.
- FX: scale 5 (JPY pairs 3) is enough; HistData uses 6.
- Crypto: up to 8 decimals for price and quantity on Binance.

### 8.5 Robustness checklist

- Accept `\n` and `\r\n` line endings; strip a UTF-8 BOM; detect UTF-16 LE BOM (MetaTrader).
- Use a quote-aware CSV reader (Polygon `conditions`).
- Treat empty fields as "absent", not zero (MetaTrader, Tardis quotes, MOEX).
- Map by header name when a header exists (Polygon, Databento, Finam).
- Stream files: monthly tick files are 10^6-10^8 rows; read gzip/zip as streams.
- Many rows can share one timestamp: keep a per-file sequence number for stable ordering.
- Some files are in descending order (old Bybit): check first vs last timestamp.

---

## 9. Format detection by first line

| First line looks like | Format |
|---|---|
| `Time,Ask,Bid,AskVolume,BidVolume` or `Gmt time,Ask,Bid,...` | Dukascopy |
| `yyyyMMdd HHmmssSSS,d,d,0` (9-digit time, 4 fields) | HistData |
| `XXX/YYY,yyyyMMdd HH:mm:ss.SSS,d,d` | TrueFX |
| `"Exness","Symbol","Timestamp","Bid","Ask"` | Exness |
| `<DATE>\t<TIME>\t<BID>` | MetaTrader 5 |
| `yyyyMMdd HHmmss[ fffffff];...` with `;` | NinjaTrader |
| `MM/dd/yyyy,HH:mm:ss,...` (4 or 6 fields) | Kibot |
| 7 numeric-ish fields ending `True,True` | Binance spot trades |
| `timestamp,symbol,side,size,price,tickDirection,...` | Bybit (or BitMEX) |
| `timestamp,price,volume,type,order_type,misc,trade_id` | Kraken |
| `exchange,symbol,timestamp,local_timestamp,id,side,price,amount` | Tardis trades |
| `exchange,symbol,timestamp,local_timestamp,ask_amount,...` | Tardis quotes |
| `ts_recv,ts_event,rtype,publisher_id,...` | Databento |
| `ticker,conditions,correction,exchange,id,...` | Polygon / Massive trades |
| `ticker,ask_exchange,ask_price,...` | Polygon / Massive quotes |
| `<TICKER>,<PER>,<DATE>,...` or `<DATE>,<TIME>,<LAST>,...` | Finam |
| 6 fields, first < 86400000, second integer, fourth one letter | QuantConnect LEAN equity trades |
| `NO,SECCODE,BUYSELL,TIME,ORDERNO,ACTION,...` | MOEX order log type A |

Binary MetaTrader 5 files (4.4) are recognized before the text formats: by the `uint32`
version at offset 0 (502 or 509) and the UTF-16 title at 0x84 ("History" or "Ticks").

---

## 10. Provenance of the sample rows

The layouts are taken from the documentation linked above. The rows are
partly real, partly synthetic:

| File | Real rows from documentation/forums | Synthetic rows |
|---|---|---|
| 01 Dukascopy | rows 1-4 (JForex forum) | rows 5-8 |
| 02 HistData | all (MultiCharts forum quote of a real file) | - |
| 03 TrueFX | - | all (layout from QuestDB `head` output) |
| 04 MetaTrader 5 | timestamps and prices of rows 1-2 (MQL5 article) | the rest |
| 05 NinjaTrader | - | all |
| 06 Kibot | - | all |
| 07 Binance | first row's time and price style from docs | all other values |
| 08 Bybit | last 2 rows (note.com) | first 4 |
| 09 Kraken | - | all |
| 10, 11 Tardis | first 2 rows of each (docs; trade IDs extended) | the rest |
| 12 Databento | - | all |
| 13 Polygon trades | row 1 (Massive blog) | the rest |
| 14 Polygon quotes | row 1 (Massive docs) | the rest |
| 15, 16 Finam | - | all |
| 17 LEAN | row 1 (QuantConnect docs) | the rest |
| 18 MOEX | all (MOEX specification samples) | - |
| 20 MetaTrader 5 tkc | bid/ask of day 1 are the rows of 04 | day 2 |
| candle 09 MetaTrader 5 hcc | day 1 are the bars of candle sample 01 | day 2 |
| candle 10 MetaTrader 5 hcs | the bars of candle sample 09 | - |

Synthetic rows are for parser tests only: prices and IDs are illustrative. The binary samples
(20, candle 09 and 10) are written by a script after the layout of 4.4: their headers, sizes,
bit codes and CRC32 values are real, their prices are the rows named above; no broker data is
copied.

---

## 11. Importers and format versions

metabox reads these files with the importers in `pkg/market/import/providers`.
The `quote.Format` constants (`pkg/market/quote/import.go`) name the
formats. Every importer also has a `quote.Version`: a provider can change a
layout, and a new layout gets a new version (`v2`, ...) next to the old one.
All importers are `v1` now.

| Sample | Format id | Version | Kinds | Symbol is taken from |
|---|---|---|---|---|
| 01 | `dukascopy` | `v1` | quotes | file name (`<SYMBOL>_Ticks`) |
| 02 | `histdata` | `v1` | quotes | file name (`DAT_ASCII_<SYMBOL>_T_`) |
| 03 | `truefx` | `v1` | quotes | pair column, slash removed |
| 04 | `metatrader5` | `v1` | quotes, trades | file name (`<SYMBOL>_ticks`) |
| 05 | `ninjatrader` | `v1` | trades, quotes | file name (`<instrument>.<Last/Bid/Ask>.txt`) |
| 06 | `kibot` | `v1` | trades, quotes | file name (`<SYMBOL>_...` or `<SYMBOL>.txt`) |
| 07 | `binance` | `v1` | trades | file name (`<SYMBOL>-trades-...`) |
| 08 | `bybit` | `v1` | trades | `symbol` column |
| 09 | `kraken` | `v1` | trades | file name (`<PAIR>.csv`) |
| 10 | `tardis-trades` | `v1` | trades | `symbol` column |
| 11 | `tardis-quotes` | `v1` | quotes | `symbol` column |
| 12 | `databento` | `v1` | trades | `symbol` column, when present |
| 13 | `polygon-trades` | `v1` | trades | `ticker` column; only rows of one ticker are imported |
| 14 | `polygon-quotes` | `v1` | quotes | `ticker` column; only rows of one ticker are imported |
| 15, 16 | `finam` | `v1` | trades | `<TICKER>` column, when present |
| 17 | `lean` | `v1` | trades | file name (`<yyyyMMdd>_<ticker>_Trade_Tick`) |
| 18 | `moex-orderlog` | `v1` | orders, trades | `SECCODE` column; rows of one security only |
| 20 | `metatrader5-tkc` | `v1` | quotes | file header; its folder when the header has none |
| candle 09 | `metatrader5-hcc` | `v1` | quotes (M1 bars) | as `metatrader5-tkc` |
| candle 10 | `metatrader5-hcs` | `v1` | quotes (M1 bars) | as `metatrader5-tkc` |

How metabox stores the rows:

- A tick is `quote.Tick`: time in microseconds and a bid/ask pair. A trade
  without bid and ask is stored with bid = ask = trade price.
- Nanosecond time stamps (Databento, Polygon) are cut to microseconds.
- Rows with equal time stamps get +1 µs each, so keys stay strictly
  increasing.
- MetaTrader 5 broker time and NinjaTrader export time are stored as UTC
  for now.
- MOEX and LEAN files need the trading date in the file name
  (`yyyyMMdd`, for example `OrderLog20251124.txt`).

Format changes that may need a new version later:

| Source | Change | Handling in `v1` |
|---|---|---|
| Binance spot | µs from 2025-01-01, ms before | Unit by digit count (13 = ms, 16 = µs) |
| Bybit | Old inverse files (before about 2021-12) are in descending order | Not supported yet |
| Kraken | Old archives with 3 columns, no header | Not supported yet |
| Dukascopy | Web export may show volume in units, JForex in millions | Volume is not stored |
| Databento | Pretty prices and ISO 8601 time stamps are export options | Both are accepted |

---

## 12. Additional facts found on 2026-11-26

**Kraken.** The support page now states: files "include a header row, and
each row has seven columns: `timestamp, price, volume, type, order_type,
misc, trade_id`"; `type` is `b`/`s`, `order_type` is `l`/`m`; rows are
"ordered by timestamp"; there is "one CSV file per currency pair".
Incremental updates come "at the end of each quarter as single ZIP files"
(`Kraken_Trades_2026Q1.zip` ... `2026Q3`); the full archive covers trades
"through 30 September 2026" as `Kraken_Trades_Full.zip` parts `.part00` to
`.part13`, each archive with a `MANIFEST.json`. The time stamp unit is
still not stated; the importer reads seconds with an optional fraction.
Source: <https://support.kraken.com/hc/en-us/articles/360047543791>

**Binance.** The README of binance-public-data says: "The timestamp for
SPOT Data from January 1st 2025 onwards will be in microseconds." Futures
are not mentioned and their examples use 13-digit milliseconds. Users on
the developer forum confirmed that spot archives from 2025-01-01 use
microseconds and that the change was not opt-in. The README lists spot
trade columns as `trade Id, price, qty, quoteQty, time, isBuyerMaker,
isBestMatch`; USD-M futures `trade Id, price, qty, quoteQty, time,
isBuyerMaker`; COIN-M futures `trade Id, price, qty, baseQty, time,
isBuyerMaker`. Whether a CSV has a header row is not stated.
Sources: <https://github.com/binance/binance-public-data/>,
<https://dev.binance.vision/t/timestamp-format-inconsistency-in-historical-archives/33550>

**MetaTrader 5.** On the MQL5 forum (October 2026, build 6231) a moderator
answered: "ALL data MT5 returns are ALWAYS broker server time data"; the
exported ticks CSV keeps broker server time and is not converted by the
Windows time zone. The date/time example there is
`2026.09.29 11:00:00.013`. File encoding is still not documented; the
importer accepts UTF-8, UTF-8 with BOM and UTF-16 LE with BOM.
Source: <https://www.mql5.com/en/forum/517856>

**TrueFX.** No primary source states the time zone of the files; UTC (GMT)
remains an assumption.

**Still not documented anywhere I could find:** the Kraken time stamp unit,
the MetaTrader 5 export encoding and the TrueFX time zone.

