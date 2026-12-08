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
3. **Axiory** (`axiory.com/jp/assets/download/historical/mt4_standard/<yyyy>/<PAIR>.zip`): FX
   pairs 2015-2026 as CSV for MetaTrader 4; most likely one-minute bars, not ticks (to check).
4. **FXCM**: bars m1, H1, D1 of 2017-2020 at `candledata.fxcorporate.com` are free; the ticks
   (2015-2019, a `csv.gz` a week at `tickdata.fxcorporate.com`) are now given on request by mail.

- **Bybit spot** (`public.bybit.com/spot/`, since 2022): files with another CSV layout, which
  the importer `bybit` does not read; needs a decoder of its own.

## An account or money

- **TrueFX** (Integral): bid and ask ticks of 15 FX pairs since 2009, a zip a month; a free
  account, the download needs a login. Importer `truefx` exists. The best next FX source: needs
  a login and a password in the settings.
- **Darwinex**: ticks over FTP for clients with a live account.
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
