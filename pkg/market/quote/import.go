package quote

type Data string
type Format string
type Kind string
type Version string

const (
	DataTicks   Data = "ticks"
	DataCandles Data = "candles"
)

const (
	KindQuotes Kind = "quotes"
	KindTrades Kind = "trades"
	KindOrders Kind = "orders"
)

const (
	FormatDukascopy     Format = "dukascopy"
	FormatHistData      Format = "histdata"
	FormatTrueFX        Format = "truefx"
	FormatExness        Format = "exness"
	FormatTardisQuotes  Format = "tardis-quotes"
	FormatPolygonQuotes Format = "polygon-quotes"
)

const (
	FormatMetaTrader5    Format = "metatrader5"
	FormatMetaTrader5TKC Format = "metatrader5-tkc"
	FormatNinjaTrader    Format = "ninjatrader"
	FormatKibot          Format = "kibot"
)

const (
	FormatBinance       Format = "binance"
	FormatBybit         Format = "bybit"
	FormatOKX           Format = "okx"
	FormatKraken        Format = "kraken"
	FormatTardisTrades  Format = "tardis-trades"
	FormatDatabento     Format = "databento"
	FormatPolygonTrades Format = "polygon-trades"
	FormatFinam         Format = "finam"
	FormatLean          Format = "lean"
)

const (
	FormatMoexOrderLog Format = "moex-orderlog"
)

const (
	FormatMetaTrader5Bars Format = "metatrader5-bars"
	FormatMetaTrader5HCC  Format = "metatrader5-hcc"
	FormatMetaTrader5HCS  Format = "metatrader5-hcs"
	FormatMetaTrader4Bars Format = "metatrader4-bars"
	FormatHistDataBars    Format = "histdata-bars"
	FormatFinamBars       Format = "finam-bars"
	FormatDukascopyBars   Format = "dukascopy-bars"
	FormatBinanceKlines   Format = "binance-klines"
	FormatOKXCandles      Format = "okx-candles"
	FormatKibotBars       Format = "kibot-bars"
	FormatOHLC            Format = "ohlc-csv"
)

const (
	VersionV1      Version = "v1"
	VersionV2      Version = "v2"
	VersionDefault Version = VersionV1
)
