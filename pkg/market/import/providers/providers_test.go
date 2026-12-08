package providers

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/stretchr/testify/require"
	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/import/providers/dukascopy"
	"orion.io/tools/metabox/pkg/market/import/providers/histdata"
	"orion.io/tools/metabox/pkg/market/quote"
)

const (
	samplePath       = "../../../../docs/tick_samples"
	candleSamplePath = "../../../../docs/candle_samples"
)

func openFile(t *testing.T, format quote.Format, name string,
	data []byte) (*imports.Stream, error) {
	importer, err := NewFactory().Find(format, quote.VersionV1)
	require.NoError(t, err)
	return imports.Open(importer, imports.Source{Name: name}, bytes.NewReader(data))
}

func readAll(t *testing.T, importer imports.Importer, source imports.Source,
	data string) []quote.Tick {
	stream, err := imports.Open(importer, source, strings.NewReader(data))
	require.NoError(t, err)
	result, buffer := []quote.Tick{}, make([]quote.Tick, 3)
	for {
		count, err := stream.Read(buffer)
		if err == io.EOF {
			return result
		}
		require.NoError(t, err)
		result = append(result, buffer[:count]...)
	}
}

func readSample(t *testing.T, prefix string) (string, []byte) {
	matches, err := filepath.Glob(filepath.Join(samplePath, prefix+"_*"))
	require.NoError(t, err)
	require.Len(t, matches, 1)
	data, err := os.ReadFile(matches[0])
	require.NoError(t, err)
	return filepath.Base(matches[0]), data
}

func readRates(t *testing.T, importer imports.Importer, source imports.Source,
	data string) []quote.MqlRate {
	stream, err := imports.Open(importer, source, strings.NewReader(data))
	require.NoError(t, err)
	require.Equal(t, quote.DataCandles, stream.Data())
	result, buffer := []quote.MqlRate{}, make([]quote.MqlRate, 2)
	for {
		count, err := stream.ReadRates(buffer)
		if err == io.EOF {
			return result
		}
		require.NoError(t, err)
		result = append(result, buffer[:count]...)
	}
}

func readCandleSample(t *testing.T, prefix string) (string, []byte) {
	matches, err := filepath.Glob(filepath.Join(candleSamplePath, prefix+"_*"))
	require.NoError(t, err)
	require.Len(t, matches, 1)
	data, err := os.ReadFile(matches[0])
	require.NoError(t, err)
	return filepath.Base(matches[0]), data
}

func detectOne(t *testing.T, factory *imports.Factory, name string, data []byte) imports.Match {
	matches := factory.Detect(name, data[:min(len(data), imports.HeadSize)])
	require.Len(t, matches, 1, name)
	return matches[0]
}

func TestFactory_Detect(t *testing.T) {
	factory := NewFactory()
	expected := []struct {
		format quote.Format
		symbol string
		count  int
	}{
		{quote.FormatDukascopy, "EURUSD", 8}, {quote.FormatHistData, "EURUSD", 8},
		{quote.FormatTrueFX, "EURUSD", 8}, {quote.FormatMetaTrader5, "EURUSD", 7},
		{quote.FormatNinjaTrader, "ES-12-25", 7}, {quote.FormatKibot, "IBM", 7},
		{quote.FormatBinance, "BTCUSDT", 7}, {quote.FormatBybit, "BTCUSD", 6},
		{quote.FormatKraken, "XBTUSD", 6}, {quote.FormatTardisTrades, "XBTUSD", 5},
		{quote.FormatTardisQuotes, "BTC-USD", 4}, {quote.FormatDatabento, "ESZ5", 6},
		{quote.FormatPolygonTrades, "A", 1}, {quote.FormatPolygonQuotes, "MSFT", 3},
		{quote.FormatFinam, "SBER", 6}, {quote.FormatFinam, "", 6},
		{quote.FormatLean, "spy", 6}, {quote.FormatMoexOrderLog, "LSRG", 1},
		{quote.FormatExness, "EURUSD", 8}, {quote.FormatMetaTrader5TKC, "EURUSD", 10},
		{quote.FormatOKX, "BTC-USDT", 8},
	}
	for index, item := range expected {
		name, data := readSample(t, fmt.Sprintf("%02d", index+1))
		name = strings.Replace(name, "orderlog", "orderlog20251124", 1)
		match := detectOne(t, factory, name, data)
		require.Equal(t, item.format, match.Importer.Info().Format, name)
		require.Equal(t, item.symbol, match.Symbol, name)
		ticks := readAll(t, match.Importer, imports.Source{Name: name}, string(data))
		require.Len(t, ticks, item.count, name)
		for offset := 1; offset < len(ticks); offset++ {
			require.Greater(t, imports.TickKey(&ticks[offset]), imports.TickKey(&ticks[offset-1]), name)
		}
	}
	require.Empty(t, factory.Detect("empty.csv", nil))
	require.Empty(t, factory.Detect("text.txt", []byte("hello world\n")))
	require.Empty(t, factory.Detect("long.csv", []byte(strings.Repeat("x", imports.HeadSize))))
}

func TestFactory_DetectCandles(t *testing.T) {
	factory := NewFactory()
	expected := []struct {
		format    quote.Format
		symbol    string
		timeframe string
		count     int
		time      quote.Datetime
		open      quote.Double
		tickVol   quote.Long
		vol       quote.Long
	}{
		{quote.FormatMetaTrader5Bars, "EURUSD", "m1", 5, 1704153600, 1.10427, 52, 0},
		{quote.FormatMetaTrader4Bars, "EURUSD", "m1", 4, 1704146400, 1.10427, 0, 0},
		{quote.FormatHistDataBars, "EURUSD", "m1", 4, 1704146400, 1.10427, 0, 0},
		{quote.FormatFinamBars, "SBER", "h1", 3, 1704265200, 271.9, 0, 1234560},
		{quote.FormatDukascopyBars, "EURUSD", "h1", 3, 1704153600, 1.10427, 0, 1235},
		{quote.FormatBinanceKlines, "BTCUSDT", "m1", 3, 1735689600, 93576, 1891, 8},
		{quote.FormatKibotBars, "IBM", "m1", 3, 1704205800, 163.83, 0, 250145},
		{quote.FormatOHLC, "", "d1", 4, 1704153600, 472.16, 0, 123623700},
		{quote.FormatMetaTrader5HCC, "EURUSD", "m1", 8, 1704153600, 1.10427, 52, 0},
		{quote.FormatMetaTrader5HCS, "EURUSD", "m1", 8, 1704153600, 1.10427, 52, 0},
		{quote.FormatOKXCandles, "BTC-USDT", "m1", 4, 1764518400, 91440, 0, 1},
	}
	for index, item := range expected {
		name, data := readCandleSample(t, fmt.Sprintf("%02d", index+1))
		match := detectOne(t, factory, name, data)
		require.Equal(t, item.format, match.Importer.Info().Format, name)
		require.Equal(t, quote.DataCandles, match.Importer.Info().Data, name)
		require.Equal(t, quote.DataCandles, imports.DataOf(match.Importer), name)
		require.Equal(t, item.symbol, match.Symbol, name)
		require.Equal(t, item.timeframe, match.Timeframe, name)
		rates := readRates(t, match.Importer, imports.Source{Name: name}, string(data))
		require.Len(t, rates, item.count, name)
		require.Equal(t, item.timeframe, imports.Timeframe(rates), name)
		require.Equal(t, item.time, rates[0].Time, name)
		require.Equal(t, item.open, rates[0].Open, name)
		require.Equal(t, item.tickVol, rates[0].TickVol, name)
		require.Equal(t, item.vol, rates[0].Vol, name)
		require.GreaterOrEqual(t, rates[0].High, rates[0].Low, name)
		for offset := 1; offset < len(rates); offset++ {
			require.Greater(t, imports.RateKey(&rates[offset]), imports.RateKey(&rates[offset-1]), name)
		}
	}
	require.Equal(t, quote.DataTicks, imports.DataOf(dukascopy.Importer{}))
}

func TestFactory_DetectHeader(t *testing.T) {
	factory := NewFactory()
	_, ticks := readSample(t, "20")
	_, rates := readCandleSample(t, "09")
	_, packed := readCandleSample(t, "10")
	for _, name := range []string{"/mt5/Bases/Demo/ticks/GBPUSD/201707.tkc", "201707.tkc",
		`C:\MT5\Bases\Demo\ticks\USDJPY\201707.tkc`} {
		require.Equal(t, "EURUSD", detectOne(t, factory, name, ticks).Symbol, name)
	}
	for _, name := range []string{"/mt5/Bases/Demo/history/XAUUSD/2024.hcc", "2024.hcc"} {
		match := detectOne(t, factory, name, rates)
		require.Equal(t, "EURUSD", match.Symbol, name)
		require.Equal(t, "m1", match.Timeframe, name)
		name = strings.Replace(name, ".hcc", ".hcs", 1)
		match = detectOne(t, factory, name, packed)
		require.Equal(t, quote.FormatMetaTrader5HCS, match.Importer.Info().Format, name)
		require.Equal(t, "EURUSD", match.Symbol, name)
		require.Equal(t, "m1", match.Timeframe, name)
	}
	{
		data := bytes.Clone(ticks)
		clear(data[0xA4:0xE4])
		require.Equal(t, "AUDUSD", detectOne(t, factory, "/mt5/ticks/AUDUSD/201707.tkc", data).Symbol)
		require.Equal(t, "USDJPY", detectOne(t, factory, `C:\ticks\USDJPY\201707.tkc`, data).Symbol)
		require.Empty(t, detectOne(t, factory, "201707.tkc", data).Symbol)
		data = bytes.Clone(rates)
		clear(data[0xA4:0xE4])
		stream, err := openFile(t, quote.FormatMetaTrader5HCC, "quotes.zip/XAUUSD/2024.hcc", data)
		require.NoError(t, err)
		require.Equal(t, "XAUUSD", stream.Symbol())
		data = bytes.Clone(packed)
		clear(data[0xA4:0xE4])
		require.Equal(t, "GBPUSD", detectOne(t, factory, "/mt5/history/GBPUSD/2024.hcs", data).Symbol)
		stream, err = openFile(t, quote.FormatMetaTrader5HCS, "history/USDJPY/2024.hcs", data)
		require.NoError(t, err)
		require.Equal(t, "USDJPY", stream.Symbol())
	}
	{
		stream, err := openFile(t, quote.FormatMetaTrader5HCC, "/b/history/XAUUSD/2024.hcc", rates)
		require.NoError(t, err)
		require.Equal(t, "EURUSD", stream.Symbol())
		importer, err := factory.Find(quote.FormatMetaTrader5TKC, quote.VersionV1)
		require.NoError(t, err)
		stream, err = imports.Open(importer, imports.Source{Name: "/b/ticks/EURUSD/201707.tkc",
			Symbol: "EURUSD.x"}, bytes.NewReader(ticks))
		require.NoError(t, err)
		require.Equal(t, "EURUSD.x", stream.Symbol())
	}
}

func TestFactory_Find(t *testing.T) {
	factory := NewFactory()
	importer, err := factory.Find(quote.FormatKraken, "")
	require.NoError(t, err)
	require.Equal(t, quote.VersionDefault, importer.Info().Version)
	_, err = factory.Find(quote.FormatKraken, quote.VersionV2)
	require.Error(t, err)
	_, err = factory.Find("other", quote.VersionV1)
	require.Error(t, err)
	formats := map[quote.Format]bool{}
	for _, importer := range factory.Importers() {
		info := importer.Info()
		require.NotEmpty(t, info.Title)
		require.NotEmpty(t, info.Provider)
		require.Regexp(t, `^[a-z0-9][a-z0-9._-]{0,63}$`, info.ProviderID)
		require.True(t, strings.HasPrefix(info.Website, "http"))
		require.NotEmpty(t, info.Kinds)
		require.NotEmpty(t, info.Documents)
		if imports.DataOf(importer) == quote.DataCandles {
			require.FileExists(t, filepath.Join(candleSamplePath, info.Sample))
		} else {
			require.FileExists(t, filepath.Join(samplePath, info.Sample))
		}
		require.False(t, formats[info.Format])
		formats[info.Format] = true
	}
	require.Len(t, formats, 31)
}

func TestOpen_Candles(t *testing.T) {
	factory := NewFactory()
	find := func(format quote.Format) imports.Importer {
		importer, err := factory.Find(format, "")
		require.NoError(t, err)
		return importer
	}
	{
		data := "<DATE>\t<OPEN>\t<HIGH>\t<LOW>\t<CLOSE>\t<TICKVOL>\t<VOL>\t<SPREAD>\n" +
			"2024.01.02\t1\t2\t0.5\t1.5\t10\t0\t2\n2024.01.03\t1\t2\t0.5\t1.5\t10\t0\t2\n"
		rates := readRates(t, find(quote.FormatMetaTrader5Bars), imports.Source{}, data)
		require.Len(t, rates, 2)
		require.Equal(t, quote.Datetime(1704153600), rates[0].Time)
		require.Equal(t, quote.Int(2), rates[0].Spread)
		require.Equal(t, "d1", imports.Timeframe(rates))
	}
	{
		data := "<DATETIME>\t<OPEN>\t<HIGH>\t<LOW>\t<CLOSE>\t<TICKVOL>\t<VOL>\t<SPREAD>\n" +
			"2024.01.02 00:01\t1\t2\t0.5\t1.5\t0\t0\t10\n2024.01.02 00:02:00\t1\t2\t0.5\t1.5\t0\t0\t9\n"
		rates := readRates(t, find(quote.FormatMetaTrader5Bars), imports.Source{}, data)
		require.Len(t, rates, 2)
		require.Equal(t, quote.Datetime(1704153660), rates[0].Time)
		require.Equal(t, "m1", imports.Timeframe(rates))
	}
	{
		data := "Local time,Open,High,Low,Close,Volume\n" +
			"02.01.2024 02:00:00.000 GMT+0200,1,2,0.5,1.5,10\n" +
			"02.01.2024 00:00:00.000 GMT-0100,1,2,0.5,1.5,10\n"
		rates := readRates(t, find(quote.FormatDukascopyBars), imports.Source{}, data)
		require.Len(t, rates, 2)
		require.Equal(t, quote.Datetime(1704153600), rates[0].Time)
		require.Equal(t, "h1", imports.Timeframe(rates))
	}
	{
		data := "datetime,open,high,low,close\n2024-01-02T00:00:00Z,1,2,0.5,1.5\n" +
			"2024-01-02T02:00:00+01:00,1,2,0.5,1.5\n2024-01-02T00:30:00-01:00,1,2,0.5,1.5\n"
		rates := readRates(t, find(quote.FormatOHLC), imports.Source{}, data)
		require.Len(t, rates, 3)
		require.Equal(t, quote.Datetime(1704153600), rates[0].Time)
		require.Equal(t, quote.Datetime(1704157200), rates[1].Time)
		require.Equal(t, "m30", imports.Timeframe(rates))
	}
	{
		data := "Ticker;Date;Time;Open;High;Low;Close;Volume\n" +
			"SPY;2024-01-02;00:05;1;2;0,5;1,5;7\nSPY;2024-01-02;00:10:00;1;2;0,5;1,5;7\n"
		match := detectOne(t, factory, "spy.csv", []byte(data))
		require.Equal(t, quote.FormatOHLC, match.Importer.Info().Format)
		require.Equal(t, "SPY", match.Symbol)
		rates := readRates(t, match.Importer, imports.Source{}, data)
		require.Len(t, rates, 2)
		require.Equal(t, quote.Datetime(1704153900), rates[0].Time)
		require.Equal(t, quote.Double(0.5), rates[0].Low)
		require.Equal(t, quote.Long(7), rates[0].Vol)
	}
	{
		data := "timestamp,open,high,low,close\n1704153600000,1,2,0.5,1.5\n1704153660,1,2,0.5,1.5\n"
		rates := readRates(t, find(quote.FormatOHLC), imports.Source{}, data)
		require.Len(t, rates, 2)
		require.Equal(t, quote.Datetime(1704153600), rates[0].Time)
		require.Equal(t, "m1", imports.Timeframe(rates))
	}
	{
		data := "open_time,open,high,low,close,volume,close_time,quote_volume,count," +
			"taker_buy_volume,taker_buy_quote_volume,ignore\n" +
			"1704153600000,1,2,0.5,1.5,3.6,1704153659999,5,6,1,1,0\n"
		rates := readRates(t, find(quote.FormatBinanceKlines), imports.Source{}, data)
		require.Len(t, rates, 1)
		require.Equal(t, quote.Datetime(1704153600), rates[0].Time)
		require.Equal(t, quote.Long(4), rates[0].Vol)
		require.Equal(t, quote.Long(6), rates[0].TickVol)
		require.Empty(t, imports.Timeframe(rates))
	}
	{
		data := "01/02/2024,1,2,0.5,1.5,100\n01/03/2024,1,2,0.5,1.5,100\n"
		rates := readRates(t, find(quote.FormatKibotBars), imports.Source{}, data)
		require.Len(t, rates, 2)
		require.Equal(t, quote.Datetime(1704171600), rates[0].Time)
	}
	{
		data := "20240101 170100;1;2;0.5;1.5;0\n20240101 170100;1;2;0.5;1.5;0\n" +
			"20240101 170000;1;2;0.5;1.5;0\n20240101 170200;1;2;0.5;1.5;0\n"
		rates := readRates(t, find(quote.FormatHistDataBars), imports.Source{}, data)
		require.Len(t, rates, 2)
		require.Equal(t, "m1", imports.Timeframe(rates))
	}
	{
		stream, err := imports.Open(find(quote.FormatHistDataBars), imports.Source{},
			strings.NewReader("19691231 170000;1;2;0.5;1.5;0\n"))
		require.NoError(t, err)
		_, err = stream.Read(make([]quote.Tick, 1))
		require.Error(t, err)
		_, err = stream.ReadRates(make([]quote.MqlRate, 1))
		require.Error(t, err)
	}
	{
		stream, err := imports.Open(find(quote.FormatHistDataBars), imports.Source{},
			strings.NewReader("20240101 170000;1;2;x;1.5;0\n"))
		require.NoError(t, err)
		_, err = stream.ReadRates(make([]quote.MqlRate, 1))
		require.ErrorContains(t, err, "failed to decode line 1")
	}
	{
		stream, err := imports.Open(histdata.Importer{}, imports.Source{}, strings.NewReader("x\n"))
		require.NoError(t, err)
		require.Equal(t, quote.DataTicks, stream.Data())
		_, err = stream.ReadRates(make([]quote.MqlRate, 1))
		require.Error(t, err)
	}
	{
		for _, header := range []string{"<DATE>\t<TIME>\t<BID>\t<ASK>", "DATE\tTIME\tOPEN",
			"<DATE>\t<TIME>\t<OPEN>\t<HIGH>\t<LOW>\t<CLOSE>\t<SPREAD>\n2024.01.02\t00:00\t1\t2\t1\t1\tx",
			"<TIME>\t<OPEN>\t<HIGH>\t<LOW>\t<CLOSE>"} {
			stream, err := imports.Open(find(quote.FormatMetaTrader5Bars), imports.Source{},
				strings.NewReader(header+"\n2024.01.02\t00:00\t1\t2\t1\t1\n"))
			require.NoError(t, err)
			_, err = stream.ReadRates(make([]quote.MqlRate, 1))
			require.Error(t, err, header)
		}
		for _, header := range []string{"Date,Open,High,Low", "<DATE>,<OPEN>,<HIGH>,<LOW>,<CLOSE>",
			"Open High Low Close", "Name,Open,High,Low,Close"} {
			stream, err := imports.Open(find(quote.FormatOHLC), imports.Source{},
				strings.NewReader(header+"\nx,1,2,1,1\n"))
			require.NoError(t, err)
			_, err = stream.ReadRates(make([]quote.MqlRate, 1))
			require.Error(t, err, header)
		}
	}
}

func TestOpen_Encoding(t *testing.T) {
	factory := NewFactory()
	_, data := readSample(t, "04")
	importer, err := factory.Find(quote.FormatMetaTrader5, quote.VersionV1)
	require.NoError(t, err)
	{
		source := append([]byte{0xEF, 0xBB, 0xBF}, data...)
		require.Len(t, factory.Detect("ticks.csv", source), 1)
		require.Len(t, readAll(t, importer, imports.Source{}, string(source)), 7)
	}
	{
		source := []byte{0xFF, 0xFE}
		for _, char := range utf16.Encode([]rune(string(data))) {
			source = append(source, byte(char), byte(char>>8))
		}
		require.Len(t, factory.Detect("ticks.csv", source[:min(len(source), imports.HeadSize)]), 1)
		require.Len(t, readAll(t, importer, imports.Source{}, string(source)), 7)
	}
	{
		source := string([]byte{0xFF, 0xFE, 'a', 0x04})
		stream, err := imports.Open(importer, imports.Source{}, strings.NewReader(source))
		require.NoError(t, err)
		_, err = stream.Read(make([]quote.Tick, 1))
		require.Error(t, err)
	}
}

func TestOpen_Errors(t *testing.T) {
	factory := NewFactory()
	{
		importer, err := factory.Find(quote.FormatMoexOrderLog, quote.VersionV1)
		require.NoError(t, err)
		_, err = imports.Open(importer, imports.Source{Name: "orderlog.txt"}, strings.NewReader(""))
		require.ErrorContains(t, err, "date does not exist")
	}
	{
		importer, err := factory.Find(quote.FormatKraken, quote.VersionV1)
		require.NoError(t, err)
		data := "timestamp,price,volume,type,order_type,misc,trade_id\n1,bad,1,b,m,,1\n"
		stream, err := imports.Open(importer, imports.Source{}, strings.NewReader(data))
		require.NoError(t, err)
		_, err = stream.Read(make([]quote.Tick, 1))
		require.ErrorContains(t, err, "line 2")
	}
	{
		importer, err := factory.Find(quote.FormatHistData, quote.VersionV1)
		require.NoError(t, err)
		data := strings.Repeat("1", imports.LineSize+1)
		stream, err := imports.Open(importer, imports.Source{}, strings.NewReader(data))
		require.NoError(t, err)
		_, err = stream.Read(make([]quote.Tick, 1))
		require.ErrorContains(t, err, "longer than")
	}
	_, ticks := readSample(t, "20")
	_, rates := readCandleSample(t, "09")
	{
		_, err := openFile(t, quote.FormatMetaTrader5TKC, "short.tkc", ticks[:100])
		require.ErrorContains(t, err, "file header is shorter")
		_, err = openFile(t, quote.FormatMetaTrader5HCC, "ticks.hcc", ticks)
		require.ErrorContains(t, err, "unsupported history file")
		_, err = openFile(t, quote.FormatMetaTrader5TKC, "rates.tkc",
			append(bytes.Clone(rates), make([]byte, len(ticks))...))
		require.ErrorContains(t, err, "unsupported tick file")
		stream, err := openFile(t, quote.FormatMetaTrader5HCC, "2024.hcc", rates)
		require.NoError(t, err)
		_, err = stream.Read(make([]quote.Tick, 1))
		require.ErrorContains(t, err, "not ticks")
	}
	{
		data := bytes.Clone(rates)
		binary.LittleEndian.PutUint32(data[0xE4+10:], 100)
		_, err := openFile(t, quote.FormatMetaTrader5HCC, "2024.hcc", data)
		require.ErrorContains(t, err, "invalid size (100)")
		data = bytes.Clone(rates)
		binary.LittleEndian.PutUint32(data[0xE4+14:], uint32(len(data)))
		_, err = openFile(t, quote.FormatMetaTrader5HCC, "2024.hcc", data)
		require.ErrorContains(t, err, "out of the file")
		data = bytes.Clone(rates)
		binary.LittleEndian.PutUint32(data[0x1AA0:], 367)
		_, err = openFile(t, quote.FormatMetaTrader5HCC, "2024.hcc", data)
		require.ErrorContains(t, err, "invalid number of days (367)")
	}
	for offset, text := range map[int]string{0: "unsupported version", 72: "packed day",
		84: "does not match"} {
		data := bytes.Clone(rates)
		data[0x3B28+offset]++
		stream, err := openFile(t, quote.FormatMetaTrader5HCC, "2024.hcc", data)
		require.NoError(t, err)
		_, err = stream.ReadRates(make([]quote.MqlRate, 16))
		require.ErrorContains(t, err, text)
	}
	_, packed := readCandleSample(t, "10")
	{
		_, err := openFile(t, quote.FormatMetaTrader5HCS, "rates.hcs", rates)
		require.ErrorContains(t, err, "unsupported packed history file")
		_, err = openFile(t, quote.FormatMetaTrader5HCS, "short.hcs", packed[:0x3B27])
		require.ErrorContains(t, err, "file header is shorter")
		stream, err := openFile(t, quote.FormatMetaTrader5HCS, "2024.hcs", packed)
		require.NoError(t, err)
		_, err = stream.Read(make([]quote.Tick, 1))
		require.ErrorContains(t, err, "not ticks")
		data := bytes.Clone(packed)
		binary.LittleEndian.PutUint32(data[0xE4+10:], 100)
		_, err = openFile(t, quote.FormatMetaTrader5HCS, "2024.hcs", data)
		require.ErrorContains(t, err, "invalid size (100)")
		data = bytes.Clone(packed)
		binary.LittleEndian.PutUint32(data[0xE4+14:], uint32(len(data)))
		_, err = openFile(t, quote.FormatMetaTrader5HCS, "2024.hcs", data)
		require.ErrorContains(t, err, "out of the file")
		data = bytes.Clone(packed)
		binary.LittleEndian.PutUint32(data[0x1AA0:], 367)
		_, err = openFile(t, quote.FormatMetaTrader5HCS, "2024.hcs", data)
		require.ErrorContains(t, err, "invalid number of days (367)")
		data = bytes.Clone(packed)
		data[0xE4+18] -= 2
		stream, err = openFile(t, quote.FormatMetaTrader5HCS, "2024.hcs", data)
		require.NoError(t, err)
		_, err = stream.ReadRates(make([]quote.MqlRate, 16))
		require.ErrorContains(t, err, "is not after")
	}
	for offset, text := range map[int]string{0: "unsupported version", 72: "does not match the index",
		81: "invalid number of bits", 84: "does not match the header (6)",
		87: "invalid number of bars", 94: "invalid number of digits",
		129: "comes before the time", 80: "breaks after bar 5", 130: "invalid time (0)"} {
		data := bytes.Clone(packed)
		data[0x3B28+offset]++
		stream, err := openFile(t, quote.FormatMetaTrader5HCS, "2024.hcs", data)
		require.NoError(t, err)
		_, err = stream.ReadRates(make([]quote.MqlRate, 16))
		require.ErrorContains(t, err, text, offset)
	}
	{
		data := bytes.Clone(packed)
		data[0x3B28+80]--
		stream, err := openFile(t, quote.FormatMetaTrader5HCS, "2024.hcs", data)
		require.NoError(t, err)
		count, err := stream.ReadRates(make([]quote.MqlRate, 16))
		require.ErrorContains(t, err, "breaks in bar 4")
		require.Zero(t, count)
	}
	for offset, text := range map[int]string{0: "unsupported version", 82: "does not match",
		163: "invalid column table", 167 + 16: "CRC32", 419: "invalid zlib header",
		167 + 12: "no time, bid or ask"} {
		data := bytes.Clone(ticks)
		data[0x45DC+offset]++
		stream, err := openFile(t, quote.FormatMetaTrader5TKC, "201707.tkc", data)
		require.NoError(t, err)
		count, err := stream.Read(make([]quote.Tick, 16))
		require.ErrorContains(t, err, text)
		require.Equal(t, 7, count)
	}
}

func TestOpen_Filter(t *testing.T) {
	factory := NewFactory()
	{
		name, data := readSample(t, "13")
		match := detectOne(t, factory, name, data)
		require.Len(t, readAll(t, match.Importer, imports.Source{Symbol: "aapl"}, string(data)), 3)
		require.Len(t, readAll(t, match.Importer, imports.Source{Symbol: "msft"}, string(data)), 1)
		require.Empty(t, readAll(t, match.Importer, imports.Source{Symbol: "ibm"}, string(data)))
	}
	{
		name, data := readSample(t, "18")
		name = strings.Replace(name, "orderlog", "orderlog20251124", 1)
		match := detectOne(t, factory, name, data)
		require.Len(t, readAll(t, match.Importer, imports.Source{Name: name, Symbol: "gazp"},
			string(data)), 1)
		require.Empty(t, readAll(t, match.Importer, imports.Source{Name: name, Symbol: "nlmk"},
			string(data)))
	}
}

func TestOpen_TimeChecksum(t *testing.T) {
	name, data := readSample(t, "20")
	importer, err := NewFactory().Find(quote.FormatMetaTrader5TKC, quote.VersionV1)
	require.NoError(t, err)
	expected := readAll(t, importer, imports.Source{Name: name}, string(data))
	table, block := 0x45DC+115, 0x45DC+419
	for index := range int(binary.LittleEndian.Uint32(data[table+48:])) {
		column := data[table+52+index*36:]
		if binary.LittleEndian.Uint32(column[12:]) != 1 {
			continue
		}
		offset := block + int(binary.LittleEndian.Uint32(column))
		reader, err := zlib.NewReader(bytes.NewReader(data[offset : offset+
			int(binary.LittleEndian.Uint32(column[4:]))]))
		require.NoError(t, err)
		times, err := io.ReadAll(reader)
		require.NoError(t, err)
		sum := uint64(0)
		for offset := 0; offset < len(times); offset += 8 {
			sum += binary.LittleEndian.Uint64(times[offset:])
			binary.LittleEndian.PutUint64(times[offset:], sum)
		}
		binary.LittleEndian.PutUint32(column[16:], crc32.ChecksumIEEE(times))
	}
	require.Equal(t, expected, readAll(t, importer, imports.Source{Name: name}, string(data)))
}

func TestStream_Allocations(t *testing.T) {
	factory := NewFactory()
	for index := range 18 {
		name, data := readSample(t, fmt.Sprintf("%02d", index+1))
		name = strings.Replace(name, "orderlog", "orderlog20251124", 1)
		match := detectOne(t, factory, name, data)
		decoder := match.Importer.(imports.TickImporter).NewDecoder(imports.Source{Name: name})
		lines := strings.Split(strings.TrimSpace(string(data)), "\n")
		var tick quote.Tick
		for _, line := range lines {
			_, err := decoder.Decode(strings.TrimRight(line, "\r"), &tick)
			require.NoError(t, err)
		}
		line := strings.TrimRight(lines[len(lines)-1], "\r")
		allocations := testing.AllocsPerRun(100, func() {
			_, _ = decoder.Decode(line, &tick)
		})
		require.Zero(t, allocations, name)
	}
	for index := range 8 {
		name, data := readCandleSample(t, fmt.Sprintf("%02d", index+1))
		match := detectOne(t, factory, name, data)
		decoder := match.Importer.(imports.RateImporter).NewRateDecoder(imports.Source{Name: name})
		lines := strings.Split(strings.TrimSpace(string(data)), "\n")
		var rate quote.MqlRate
		for _, line := range lines {
			_, err := decoder.Decode(strings.TrimRight(line, "\r"), &rate)
			require.NoError(t, err)
		}
		line := strings.TrimRight(lines[len(lines)-1], "\r")
		allocations := testing.AllocsPerRun(100, func() {
			_, _ = decoder.Decode(line, &rate)
		})
		require.Zero(t, allocations, name)
	}
	{
		name, data := readSample(t, "20")
		stream, err := openFile(t, quote.FormatMetaTrader5TKC, name, data)
		require.NoError(t, err)
		ticks := make([]quote.Tick, 1)
		require.Zero(t, testing.AllocsPerRun(9, func() {
			_, _ = stream.Read(ticks)
		}), name)
		_, err = stream.Read(ticks)
		require.ErrorIs(t, err, io.EOF)
	}
	{
		name, data := readCandleSample(t, "09")
		stream, err := openFile(t, quote.FormatMetaTrader5HCC, name, data)
		require.NoError(t, err)
		rates := make([]quote.MqlRate, 1)
		require.Zero(t, testing.AllocsPerRun(7, func() {
			_, _ = stream.ReadRates(rates)
		}), name)
		_, err = stream.ReadRates(rates)
		require.ErrorIs(t, err, io.EOF)
	}
	{
		name, data := readCandleSample(t, "10")
		stream, err := openFile(t, quote.FormatMetaTrader5HCS, name, data)
		require.NoError(t, err)
		rates := make([]quote.MqlRate, 1)
		require.Zero(t, testing.AllocsPerRun(7, func() {
			_, _ = stream.ReadRates(rates)
		}), name)
		_, err = stream.ReadRates(rates)
		require.ErrorIs(t, err, io.EOF)
	}
}

func TestTimeframeName(t *testing.T) {
	expected := map[int64]string{0: "", -60: "", 30: "s30", 60: "m1", 300: "m5", 5400: "m90",
		3600: "h1", 14400: "h4", 86400: "d1", 172800: "d2", 604800: "w1", 2592000: "mn1",
		2419200: "mn1", 90061: "s90061"}
	for seconds, name := range expected {
		require.Equal(t, name, imports.TimeframeName(seconds), seconds)
	}
	require.Empty(t, imports.Timeframe(nil))
	require.Empty(t, imports.Timeframe(make([]quote.MqlRate, 3)))
}
