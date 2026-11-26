package imports

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/market/quote"
)

const samplePath = "../../../docs/tick_samples"

func readAll(t *testing.T, importer Importer, source Source, data string) []quote.Tick {
	stream, err := Open(importer, source, strings.NewReader(data))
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

func detectOne(t *testing.T, factory *Factory, name string, data []byte) Match {
	matches := factory.Detect(name, data[:min(len(data), HeadSize)])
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
	}
	for index, item := range expected {
		name, data := readSample(t, fmt.Sprintf("%02d", index+1))
		name = strings.Replace(name, "orderlog", "orderlog20251124", 1)
		match := detectOne(t, factory, name, data)
		require.Equal(t, item.format, match.Importer.Info().Format, name)
		require.Equal(t, item.symbol, match.Symbol, name)
		ticks := readAll(t, match.Importer, Source{Name: name}, string(data))
		require.Len(t, ticks, item.count, name)
		for offset := 1; offset < len(ticks); offset++ {
			require.Greater(t, TickKey(&ticks[offset]), TickKey(&ticks[offset-1]), name)
		}
	}
	require.Empty(t, factory.Detect("empty.csv", nil))
	require.Empty(t, factory.Detect("text.txt", []byte("hello world\n")))
	require.Empty(t, factory.Detect("long.csv", []byte(strings.Repeat("x", HeadSize))))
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
		require.True(t, strings.HasPrefix(info.Website, "http"))
		require.NotEmpty(t, info.Kinds)
		require.NotEmpty(t, info.Documents)
		require.FileExists(t, filepath.Join(samplePath, info.Sample))
		require.False(t, formats[info.Format])
		formats[info.Format] = true
	}
	require.Len(t, formats, 17)
}

func TestOpen_Encoding(t *testing.T) {
	factory := NewFactory()
	_, data := readSample(t, "04")
	importer, err := factory.Find(quote.FormatMetaTrader5, quote.VersionV1)
	require.NoError(t, err)
	{
		source := append([]byte{0xEF, 0xBB, 0xBF}, data...)
		require.Len(t, factory.Detect("ticks.csv", source), 1)
		require.Len(t, readAll(t, importer, Source{}, string(source)), 7)
	}
	{
		source := []byte{0xFF, 0xFE}
		for _, char := range utf16.Encode([]rune(string(data))) {
			source = append(source, byte(char), byte(char>>8))
		}
		require.Len(t, factory.Detect("ticks.csv", source[:min(len(source), HeadSize)]), 1)
		require.Len(t, readAll(t, importer, Source{}, string(source)), 7)
	}
	{
		source := string([]byte{0xFF, 0xFE, 'a', 0x04})
		stream, err := Open(importer, Source{}, strings.NewReader(source))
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
		_, err = Open(importer, Source{Name: "orderlog.txt"}, strings.NewReader(""))
		require.ErrorContains(t, err, "date does not exist")
	}
	{
		importer, err := factory.Find(quote.FormatKraken, quote.VersionV1)
		require.NoError(t, err)
		data := "timestamp,price,volume,type,order_type,misc,trade_id\n1,bad,1,b,m,,1\n"
		stream, err := Open(importer, Source{}, strings.NewReader(data))
		require.NoError(t, err)
		_, err = stream.Read(make([]quote.Tick, 1))
		require.ErrorContains(t, err, "line 2")
	}
	{
		importer, err := factory.Find(quote.FormatHistData, quote.VersionV1)
		require.NoError(t, err)
		data := strings.Repeat("1", LineSize+1)
		stream, err := Open(importer, Source{}, strings.NewReader(data))
		require.NoError(t, err)
		_, err = stream.Read(make([]quote.Tick, 1))
		require.ErrorContains(t, err, "longer than")
	}
}

func TestOpen_Filter(t *testing.T) {
	factory := NewFactory()
	{
		name, data := readSample(t, "13")
		match := detectOne(t, factory, name, data)
		require.Len(t, readAll(t, match.Importer, Source{Symbol: "aapl"}, string(data)), 3)
		require.Len(t, readAll(t, match.Importer, Source{Symbol: "msft"}, string(data)), 1)
		require.Empty(t, readAll(t, match.Importer, Source{Symbol: "ibm"}, string(data)))
	}
	{
		name, data := readSample(t, "18")
		name = strings.Replace(name, "orderlog", "orderlog20251124", 1)
		match := detectOne(t, factory, name, data)
		require.Len(t, readAll(t, match.Importer, Source{Name: name, Symbol: "gazp"},
			string(data)), 1)
		require.Empty(t, readAll(t, match.Importer, Source{Name: name, Symbol: "nlmk"},
			string(data)))
	}
}

func TestStream_Allocations(t *testing.T) {
	factory := NewFactory()
	for index := range 18 {
		name, data := readSample(t, fmt.Sprintf("%02d", index+1))
		name = strings.Replace(name, "orderlog", "orderlog20251124", 1)
		match := detectOne(t, factory, name, data)
		decoder := match.Importer.NewDecoder(Source{Name: name})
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
}
