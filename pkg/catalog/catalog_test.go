package catalog

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/market/imports"
	"orion.io/tools/metabox/pkg/market/quote"
)

const ticks = "<DATE>\t<TIME>\t<BID>\t<ASK>\t<LAST>\t<VOLUME>\t<FLAGS>\n" +
	"2024.01.02\t00:00:00.100\t1.10372\t1.10379\t\t\t6\n" +
	"2024.01.02\t00:00:00.250\t\t1.10380\t\t\t4\n" +
	"2024.01.02\t00:00:00.250\t1.10370\t\t\t\t2\n" +
	"\n" +
	"2024.01.02\t00:00:01\t1.10360\t1.10366\t\t\t6\n"

func metaTrader5(t *testing.T) imports.Importer {
	importer, err := imports.NewFactory().Find(quote.FormatMetaTrader5, quote.VersionV1)
	require.NoError(t, err)
	return importer
}

func micro(text string) uint64 {
	stamp, _ := time.Parse("2006.01.02 15:04:05", text)
	return uint64(stamp.UnixMicro())
}

func TestCreateProvider_Names(t *testing.T) {
	catalog := NewCatalog(t.TempDir())
	defer catalog.Free()
	name, err := catalog.CreateProvider(KindTest, " Dukascopy ")
	require.NoError(t, err)
	require.Equal(t, "dukascopy", name)
	_, err = catalog.CreateProvider(KindTest, "DUKASCOPY")
	require.ErrorIs(t, err, os.ErrExist)
	_, err = catalog.CreateProvider(KindTest, "../evil")
	require.ErrorIs(t, err, ErrInvalidName)
	_, err = catalog.CreateProvider("other", "name")
	require.ErrorIs(t, err, ErrInvalidName)
	providers, err := catalog.Providers(KindTest)
	require.NoError(t, err)
	require.Equal(t, []Provider{{Name: "dukascopy", Symbols: []string{}}}, providers)
	providers, err = catalog.Providers(KindRealtime)
	require.NoError(t, err)
	require.Empty(t, providers)
	_, err = catalog.Providers("other")
	require.Error(t, err)
}

func TestImportSymbol_Ticks(t *testing.T) {
	importer := metaTrader5(t)
	root := t.TempDir()
	catalog := NewCatalog(root)
	defer catalog.Free()
	_, err := catalog.CreateProvider(KindTest, "mt5")
	require.NoError(t, err)
	name, count, err := catalog.ImportSymbol(KindTest, "mt5", "EURUSD", "ticks.csv", importer,
		strings.NewReader(ticks))
	require.NoError(t, err)
	require.Equal(t, "eurusd", name)
	require.Equal(t, 4, count)
	providers, err := catalog.Providers(KindTest)
	require.NoError(t, err)
	require.Equal(t, []Provider{{Name: "mt5", Symbols: []string{"eurusd"}}}, providers)
	target := make([]quote.Tick, 10)
	count, err = catalog.ReadQuotes(KindTest, "mt5", "eurusd", 0, target)
	require.NoError(t, err)
	require.Equal(t, 4, count)
	keys := []uint64{micro("2024.01.02 00:00:00.100"), micro("2024.01.02 00:00:00.250"),
		micro("2024.01.02 00:00:00.250") + 1, micro("2024.01.02 00:00:01")}
	for index, key := range keys {
		require.Equal(t, key, QuoteKey(&target[index]))
	}
	require.Equal(t, quote.Price{Ask: 1.10380, Bid: 1.10372}, target[1].Price)
	require.Equal(t, quote.Price{Ask: 1.10380, Bid: 1.10370}, target[2].Price)
	count, err = catalog.ReadQuotes(KindTest, "mt5", "eurusd", keys[3], target)
	require.NoError(t, err)
	require.Equal(t, 1, count)
	_, _, err = catalog.ImportSymbol(KindTest, "mt5", "eurusd", "ticks.csv", importer,
		strings.NewReader(ticks))
	require.ErrorIs(t, err, os.ErrExist)
}

func TestImportSymbol_Errors(t *testing.T) {
	importer := metaTrader5(t)
	root := t.TempDir()
	catalog := NewCatalog(root)
	defer catalog.Free()
	_, _, err := catalog.ImportSymbol(KindTest, "missing", "eurusd", "ticks.csv", importer,
		strings.NewReader(ticks))
	require.ErrorIs(t, err, os.ErrNotExist)
	_, err = catalog.CreateProvider(KindTest, "mt5")
	require.NoError(t, err)
	for _, data := range []string{"", "date,time,bid\n", "<DATE>,<TIME>,<BID>,<ASK>\n",
		"<DATE>,<TIME>,<BID>,<ASK>\nbad,00:00:00,1,2\n",
		"<DATE>,<TIME>,<BID>,<ASK>\n2024.01.02,00:00:00,x,2\n",
		"<DATE>,<TIME>,<BID>,<ASK>\n2024.01.02,00:00:00,1,x\n"} {
		_, _, err = catalog.ImportSymbol(KindTest, "mt5", "eurusd", "ticks.csv", importer,
			strings.NewReader(data))
		require.Error(t, err)
		require.NoDirExists(t, filepath.Join(root, KindTest, "mt5", "eurusd"))
	}
	_, _, err = catalog.ImportSymbol(KindTest, "mt5", "bad/name", "ticks.csv", importer,
		strings.NewReader(ticks))
	require.True(t, errors.Is(err, ErrInvalidName))
	_, err = catalog.ReadQuotes(KindTest, "mt5", "missing", 0, make([]quote.Tick, 1))
	require.Error(t, err)
	_, err = catalog.ReadQuotes(KindTest, "mt5", "bad/name", 0, make([]quote.Tick, 1))
	require.Error(t, err)
}

func TestImportSymbol_Batches(t *testing.T) {
	importer := metaTrader5(t)
	catalog := NewCatalog(t.TempDir())
	defer catalog.Free()
	_, err := catalog.CreateProvider(KindTest, "mt5")
	require.NoError(t, err)
	var builder strings.Builder
	builder.WriteString("<DATE>,<TIME>,<BID>,<ASK>\r\n")
	start := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	for index := range ImportBatch + 10 {
		stamp := start.Add(time.Duration(index) * time.Millisecond)
		builder.WriteString(stamp.Format("2006.01.02,15:04:05.000") + ",1.1,1.2\r\n")
	}
	_, count, err := catalog.ImportSymbol(KindTest, "mt5", "gbpusd", "ticks.csv", importer,
		strings.NewReader(builder.String()))
	require.NoError(t, err)
	require.Equal(t, ImportBatch+10, count)
	target := make([]quote.Tick, ImportBatch+20)
	count, err = catalog.ReadQuotes(KindTest, "mt5", "gbpusd", 0, target)
	require.NoError(t, err)
	require.Equal(t, ImportBatch+10, count)
}
