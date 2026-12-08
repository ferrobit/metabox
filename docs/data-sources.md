# Web sources of tick data

Which sites give free tick history for `File → Import from Web…`, and in what order they are
built. Checked 2026-12-08. Order: fame of the provider first, then a free download without an
account, then the fit for MetaTrader (bid and ask ticks).

## Built

| Source       | Data                                           | Since   | Files               |
|--------------|------------------------------------------------|---------|---------------------|
| HistData.com | FX, metals, indices: ticks (bid, ask), M1      | 2000    | zip a month or year |
| Dukascopy    | FX, metals, indices, stocks, crypto: ticks, M1 | 2003    | LZMA an hour        |
| Exness       | 28 FX pairs: ticks (bid, ask)                  | 2015-08 | zip a month         |
| Binance      | crypto spot: trades, 1m bars                   | 2017-08 | zip a month or day  |
| Bybit        | crypto derivatives: trades                     | 2019-10 | csv.gz a day        |
| OKX          | crypto spot, swaps: trades, 1m bars            | 2021-09 | zip a month or day  |

Details of the sites: `docs/architecture.md`, "Import from the web".

## Free without an account: next in order

1. **Kraken** (`assets.kraken.com`): the whole trade history of all pairs (about 28 GB in 14
   parts of 2 GB) and a zip a quarter; one CSV a pair (`timestamp, price, volume, type,
   order_type, misc, trade_id`). Importer `kraken` exists. Heavy: one pair cannot be taken
   alone.
2. **Tardis.dev** (`datasets.tardis.dev/v1/<exchange>/<type>/<yyyy>/<mm>/<dd>/<symbol>.csv.gz`):
   without an API key only the first day of each month. Has bid and ask (`quotes`) of 40 and more
   exchanges. Importers `tardis` exist.

- **Bybit spot** (`public.bybit.com/spot/`, since 2022): files with another CSV layout, which
  the importer `bybit` does not read; needs a decoder of its own.

## Forex: what else is there

Checked 2026-12-08 from the user's machine. Forex ticks without an account come from the three
built sources: Dukascopy (bid and ask since 2003), HistData.com (bid and ask, a month a file) and
Exness (28 pairs since 2015-08). The other sites:

| Source            | Data                             | Since  | Access                           |
|-------------------|----------------------------------|--------|----------------------------------|
| TrueFX (Integral) | ticks bid and ask, 15 pairs      | 2009   | free account, login              |
| FXCM candles      | M1 bid and ask, 21 pairs         | 2012   | open; some weeks missing         |
| Forexite          | M1 bid, about 60 pairs, 4 digits | 2010   | open; a zip a day with all pairs |
| cTrader Open API  | broker ticks, bid and ask apart  | broker | free demo, registered app        |
| MT5 demo terminal | broker ticks (`.tkc` files)      | broker | demo account; importer exists    |

Next in order for forex:

1. **TrueFX**: a zip a pair and month after a login. The importer `truefx` exists; the source
   needs the login and the password in the settings.
2. **FXCM candles**: `candledata.fxcorporate.com/m1/<PAIR>/<yyyy>/<week>.csv.gz` (also `H1`),
   UTF-8 CSV, bid and ask, 5 digits. Holes answer 404: 2025 weeks 1, 2, 29, 30, 2026 weeks
   18-31, first or last weeks of some years.
3. **Forexite**: `forexite.com/free_forex_quotes/<yyyy>/<mm>/<ddmmyy>.zip`, one file a day with
   about 71 symbols (forex, metals, indices, oil), up to yesterday; bid only, 4 digits for
   EURUSD, minutes without trades left out.
4. **cTrader Open API**: `ProtoOAGetTickDataReq`, at most a week a request, bid and ask asked
   apart; the depth depends on the broker. Needs a cTrader ID and a registered application.
5. **MT5 demo terminal**: the terminal of a broker's demo account downloads real ticks into
   `.tkc` files, which the importer of MT5 history files reads; no web code needed.

Not usable from a program:

- **FXCM ticks** (`tickdata.fxcorporate.com`): behind a Cloudflare Access sign-in; by mail only.
- **Axiory**: every zip answers an AWS WAF JavaScript challenge (202, no body).
- **Forex Tester**: reCAPTCHA on every download; its free data is the Forexite data.
- **GAIN Capital** (`ratedata.gaincapital.com`): the host no longer exists.
- **Darwinex**: ticks over FTP for live accounts only.
- **Massive (Polygon)**: forex quotes since 2009-09 in flat files, paid plans only.
- Copies of built sources: Hugging Face `jshriver/forex` (HistData ticks 2000 to 2026-07,
  parquet, 9 pairs, 2-5 GB a pair, hours per pair through the proxy) and GitHub `FX-Data`
  (Dukascopy ticks, stopped 2022-07).

## An account or money

- **Polygon.io** (now Massive), **Databento**: an API key; ticks on paid plans.
- **Kibot**: free samples only.
- **MOEX**: ISS gives the trades of the running day; the history is paid (AlgoPack, Datashop).
- **Finam**: the export of history became unreliable in 2025.
- **Forex Tester**: free M1 (Forexite); ticks are paid.
- **NinjaTrader**, **QuantConnect LEAN**: no free downloads of the site.

## Sources

- [Binance public data][binance], [OKX API][okx], [Kraken time and sales][kraken],
  [FXCM market data][fxcm], [Axiory history][axiory], [Darwinex tick data][darwinex],
  [TrueFX in FSB][truefx], [Forex Tester data][forextester].

[binance]: https://github.com/binance/binance-public-data
[okx]: https://www.okx.com/docs-v5/en/
[kraken]: https://support.kraken.com/hc/articles/360047543791
[fxcm]: https://github.com/fxcm/MarketData
[axiory]: https://www.axiory.com/platform-tools/metatrader-historical-data
[darwinex]: https://www.darwinex.com/algorithmic-trading/tick-data
[truefx]: https://forexsb.com/wiki/fsb/manual/truefx_data
[forextester]: https://desktop.forextester.com/data/datasources
