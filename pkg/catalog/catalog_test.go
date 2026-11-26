package catalog

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/config"
	"orion.io/tools/metabox/pkg/database/sequence"
	"orion.io/tools/metabox/pkg/market/bars"
	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/import/providers"
	"orion.io/tools/metabox/pkg/market/import/symbols"
	"orion.io/tools/metabox/pkg/market/quote"
)

const ticks = "<DATE>\t<TIME>\t<BID>\t<ASK>\t<LAST>\t<VOLUME>\t<FLAGS>\n" +
	"2024.01.02\t00:00:00.100\t1.10372\t1.10379\t\t\t6\n" +
	"2024.01.02\t00:00:00.250\t\t1.10380\t\t\t4\n" +
	"2024.01.02\t00:00:00.250\t1.10370\t\t\t\t2\n" +
	"\n" +
	"2024.01.02\t00:00:01\t1.10360\t1.10366\t\t\t6\n"

const mt5Bars = "<DATE>\t<TIME>\t<OPEN>\t<HIGH>\t<LOW>\t<CLOSE>\t<TICKVOL>\t<VOL>\t<SPREAD>\n" +
	"2024.01.02\t00:00:00\t1.10427\t1.10429\t1.10421\t1.10423\t52\t0\t3\n" +
	"2024.01.02\t00:05:00\t1.10423\t1.10436\t1.10418\t1.10431\t71\t0\t3\n" +
	"2024.01.02\t00:10:00\t1.10431\t1.10440\t1.10428\t1.10435\t64\t0\t2\n"

const minuteBars = "20240101 170000;1.1;1.2;1.0;1.1;0\n20240101 170100;1.1;1.2;1.0;1.1;0\n"

func metaTrader5(t *testing.T) imports.Importer {
	importer, err := providers.NewFactory().Find(quote.FormatMetaTrader5, quote.VersionV1)
	require.NoError(t, err)
	return importer
}

func importText(t *testing.T, catalog *Catalog, symbol string, format quote.Format,
	text string) {
	importer, err := providers.NewFactory().Find(format, "")
	require.NoError(t, err)
	_, _, err = catalog.ImportSymbol(KindTest, "mt5", symbol, "data.csv", importer,
		strings.NewReader(text))
	require.NoError(t, err)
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

func TestImportPipe_Failure(t *testing.T) {
	catalog := NewCatalog(t.TempDir())
	defer catalog.Free()
	_, err := catalog.CreateProvider(KindTest, "mt5")
	require.NoError(t, err)
	job := &Job{status: JobStatus{State: JobRunning}, cancel: func() {}}
	run := &importRun{catalog: catalog, job: job, kind: KindTest, provider: "mt5",
		database: catalog.Database(), ring: makeImportRing()}
	{
		buffer, err := run.ring.take(context.Background())
		require.NoError(t, err)
		require.NoError(t, run.send("eurusd", TickSize, buffer,
			sequence.MakeSlice(buffer.ticks[:1])))
		pipe := run.pipe
		buffer, err = run.ring.take(context.Background())
		require.NoError(t, err)
		require.NoError(t, run.send("eurusd", TickSize, buffer,
			sequence.MakeSlice(buffer.rates[:1])))
		for pipe.err() == nil {
			time.Sleep(time.Millisecond)
		}
		buffer, err = run.ring.take(context.Background())
		require.NoError(t, err)
		require.NoError(t, run.send("eurusd", TickSize, buffer,
			sequence.MakeSlice(buffer.ticks[:1])))
		require.NotSame(t, pipe, run.pipe)
		require.Equal(t, 1, job.Status().Failed)
		require.Len(t, job.Status().Errors, 1)
	}
	{
		buffer, err := run.ring.take(context.Background())
		require.NoError(t, err)
		err = run.send("eurusd", TickSize, buffer, sequence.MakeSlice(buffer.rates[:1]))
		failed := 2
		if err != nil {
			require.True(t, run.pipe.reported)
			failed = 1
		}
		run.closePipe()
		require.Nil(t, run.pipe)
		require.Equal(t, failed, job.Status().Failed)
		require.Len(t, run.ring.free, ImportBuffers)
		run.closePipe()
	}
	{
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		ring := &importRing{free: make(chan *importBuffer)}
		_, err := ring.take(ctx)
		require.ErrorIs(t, err, context.Canceled)
	}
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

func TestImportSymbol_Candles(t *testing.T) {
	importer, err := providers.NewFactory().Find(quote.FormatMetaTrader5Bars, "")
	require.NoError(t, err)
	catalog := NewCatalog(t.TempDir())
	defer catalog.Free()
	_, err = catalog.CreateProvider(KindTest, "mt5")
	require.NoError(t, err)
	name, count, err := catalog.ImportSymbol(KindTest, "mt5", "EURUSD", "bars.csv", importer,
		strings.NewReader(mt5Bars))
	require.NoError(t, err)
	require.Equal(t, "eurusd.m5", name)
	require.Equal(t, 3, count)
	_, _, err = catalog.ImportSymbol(KindTest, "mt5", "EURUSD.M5", "bars.csv", importer,
		strings.NewReader(mt5Bars))
	require.ErrorIs(t, err, os.ErrExist)
	header, _, _ := strings.Cut(mt5Bars, "\n")
	_, _, err = catalog.ImportSymbol(KindTest, "mt5", "EURUSD", "bars.csv", importer,
		strings.NewReader(header+"\n"))
	require.ErrorContains(t, err, "no candles")
	_, _, err = catalog.ImportSymbol(KindTest, "mt5", "EURUSD", "bars.csv", importer,
		strings.NewReader(mt5Bars[:strings.Index(mt5Bars, "2024.01.02\t00:05")]))
	require.ErrorIs(t, err, ErrInvalidName)
	_, _, err = catalog.ImportSymbol(KindTest, "mt5", "EURUSD", "bars.csv", importer,
		strings.NewReader(header+"\nbad\n"))
	require.Error(t, err)
	info, err := catalog.SymbolInfo(KindTest, "mt5", "EURUSD.M5")
	require.NoError(t, err)
	require.Equal(t, SymbolInfo{Name: "eurusd.m5", Data: quote.DataCandles, Timeframe: "m5",
		First: 1704153600, Intervals: []string{"m5"}}, info)
	rates := make([]quote.MqlRate, 10)
	count, err = catalog.ReadRates(KindTest, "mt5", "eurusd.m5", 1704153900, rates)
	require.NoError(t, err)
	require.Equal(t, 2, count)
	require.Equal(t, quote.Double(1.10423), rates[0].Open)
	require.Equal(t, quote.Long(71), rates[0].TickVol)
	_, err = catalog.ReadQuotes(KindTest, "mt5", "eurusd.m5", 0, make([]quote.Tick, 1))
	require.Error(t, err)
	_, _, err = catalog.ImportSymbol(KindTest, "mt5", "EURUSD", "ticks.csv", metaTrader5(t),
		strings.NewReader(ticks))
	require.NoError(t, err)
	info, err = catalog.SymbolInfo(KindTest, "mt5", "eurusd")
	require.NoError(t, err)
	require.Equal(t, SymbolInfo{Name: "eurusd", Data: quote.DataTicks,
		First: micro("2024.01.02 00:00:00.100"), Intervals: bars.Standard}, info)
	_, err = catalog.ReadRates(KindTest, "mt5", "eurusd", 0, rates)
	require.Error(t, err)
	_, err = catalog.ReadRates(KindTest, "mt5", "missing", 0, rates)
	require.ErrorIs(t, err, os.ErrNotExist)
	_, err = catalog.SymbolInfo(KindTest, "mt5", "missing")
	require.ErrorIs(t, err, os.ErrNotExist)
	_, err = RatesName("eurusd", "")
	require.ErrorIs(t, err, ErrInvalidName)
	_, err = RatesName("bad/name", "m1")
	require.ErrorIs(t, err, ErrInvalidName)
}

func makeScanRoot(t *testing.T) string {
	root := t.TempDir()
	histdata := func(day string) string {
		return day + " 000001000,80.120,80.150,0\n" + day + " 000002500,80.121,80.152,0\n"
	}
	require.NoError(t, os.MkdirAll(filepath.Join(root, "audjpy"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(root, "eurusd"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "audjpy", "DAT_ASCII_AUDJPY_T_200209.csv"),
		[]byte(histdata("20020902")), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "audjpy", "DAT_ASCII_AUDJPY_T_200208.csv"),
		[]byte(histdata("20020801")), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "eurusd", "ticks.csv"), []byte(ticks),
		0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "readme.txt"), []byte("hello"), 0o644))
	var buffer bytes.Buffer
	archive := zip.NewWriter(&buffer)
	writer, err := archive.Create("DAT_ASCII_XAUGBP_T_201905.csv")
	require.NoError(t, err)
	_, err = writer.Write([]byte(histdata("20190501")))
	require.NoError(t, err)
	require.NoError(t, archive.Close())
	require.NoError(t, os.WriteFile(filepath.Join(root, "metals.zip"), buffer.Bytes(), 0o644))
	return root
}

func waitJob(t *testing.T, catalog *Catalog, id int) JobStatus {
	for range 500 {
		status, err := catalog.JobStatus(id)
		require.NoError(t, err)
		if status.State != JobRunning {
			return status
		}
		time.Sleep(10 * time.Millisecond)
	}
	require.Fail(t, "job did not finish")
	return JobStatus{}
}

func TestImportSymbolWith_Database(t *testing.T) {
	root := t.TempDir()
	catalog := NewCatalog(root)
	defer catalog.Free()
	_, err := catalog.CreateProvider(KindTest, "mt5")
	require.NoError(t, err)
	database := config.DefaultDatabase()
	database.PageSize, database.Compression = 4<<20, sequence.CompressionZstd
	{
		_, _, err = catalog.ImportSymbolWith(KindTest, "mt5", "eurusd", "ticks.csv",
			config.Database{}, metaTrader5(t), strings.NewReader(ticks))
		require.ErrorIs(t, err, ErrInvalidName)
		_, _, err = catalog.ImportSymbolWith(KindTest, "mt5", "eurusd", "ticks.csv", database,
			metaTrader5(t), strings.NewReader(ticks))
		require.NoError(t, err)
		opened, freeFunc, err := sequence.New(filepath.Join(root, KindTest, "mt5", "eurusd"),
			sequence.ModeReadOnly, sequence.Config{})
		defer freeFunc()
		require.NoError(t, err)
		require.Equal(t, 4<<20, opened.Config().FileSize)
		require.Equal(t, sequence.CompressionZstd, opened.Config().Compression)
	}
	{
		dictionary, err := symbols.Defaults()
		require.NoError(t, err)
		_, err = catalog.StartImport(ImportRequest{Kind: KindTest, Provider: "mt5",
			Root: root, Auto: true, Database: &config.Database{}}, providers.NewFactory(),
			dictionary)
		require.ErrorIs(t, err, ErrInvalidName)
	}
}

func TestReadCandles_Rates(t *testing.T) {
	catalog := NewCatalog(t.TempDir())
	defer catalog.Free()
	_, err := catalog.CreateProvider(KindTest, "mt5")
	require.NoError(t, err)
	importText(t, catalog, "EURUSD", quote.FormatMetaTrader5Bars, mt5Bars)
	target := make([]quote.MqlRate, 10)
	{
		count, err := catalog.ReadCandles(KindTest, "mt5", "eurusd.m5", "", 0, target)
		require.NoError(t, err)
		require.Equal(t, 3, count)
		count, err = catalog.ReadCandles(KindTest, "mt5", "eurusd.m5", "m5", 1704153601, target)
		require.NoError(t, err)
		require.Equal(t, 2, count)
		require.Equal(t, quote.Long(71), target[0].TickVol)
	}
	{
		_, err := catalog.ReadCandles(KindTest, "mt5", "eurusd.m5", "m15", 0, target)
		require.ErrorIs(t, err, ErrInvalidName)
		_, err = catalog.ReadCandles(KindTest, "mt5", "missing", "m5", 0, target)
		require.ErrorIs(t, err, os.ErrNotExist)
	}
}

func TestReadCandles_Ticks(t *testing.T) {
	catalog := NewCatalog(t.TempDir())
	defer catalog.Free()
	_, err := catalog.CreateProvider(KindTest, "mt5")
	require.NoError(t, err)
	var builder strings.Builder
	builder.WriteString("<DATE>\t<TIME>\t<BID>\t<ASK>\t<LAST>\t<VOLUME>\t<FLAGS>\n")
	start := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	for index := range 360 {
		stamp, price := start.Add(time.Duration(index)*20*time.Second), 1.1+float64(index)/1e4
		fmt.Fprintf(&builder, "%v\t%.5f\t%.5f\t\t\t6\n", stamp.Format("2006.01.02\t15:04:05"),
			price, price+0.0002)
	}
	builder.WriteString("2024.01.02\t02:00:00\t\t1.20000\t\t\t4\n")
	importText(t, catalog, "EURUSD", quote.FormatMetaTrader5, builder.String())
	target := make([]quote.MqlRate, 10)
	{
		count, err := catalog.ReadCandles(KindTest, "mt5", "eurusd", "m5", 0, target)
		require.NoError(t, err)
		require.Equal(t, 10, count)
		bar := target[1]
		require.Equal(t, quote.Datetime(start.Unix()+300), bar.Time)
		require.InDelta(t, 1.1015, float64(bar.Open), 1e-9)
		require.InDelta(t, 1.1029, float64(bar.High), 1e-9)
		require.InDelta(t, 1.1015, float64(bar.Low), 1e-9)
		require.InDelta(t, 1.1029, float64(bar.Close), 1e-9)
		require.Equal(t, quote.Long(15), bar.TickVol)
		from := uint64(target[count-1].Time) + 1
		count, err = catalog.ReadCandles(KindTest, "mt5", "eurusd", "m5", from, target)
		require.NoError(t, err)
		require.Equal(t, 10, count)
		require.Equal(t, quote.Datetime(start.Unix()+3000), target[0].Time)
		from = uint64(target[count-1].Time) + 1
		count, err = catalog.ReadCandles(KindTest, "mt5", "eurusd", "m5", from, target)
		require.NoError(t, err)
		require.Equal(t, 5, count)
		require.Equal(t, quote.Datetime(start.Unix()+7200), target[4].Time)
		require.InDelta(t, 1.1359, float64(target[4].Open), 1e-9)
		require.Equal(t, quote.Long(1), target[4].TickVol)
	}
	{
		count, err := catalog.ReadCandles(KindTest, "mt5", "eurusd", "h1",
			uint64(start.Unix()+1), target)
		require.NoError(t, err)
		require.Equal(t, 2, count)
		require.Equal(t, quote.Datetime(start.Unix()+3600), target[0].Time)
		require.Equal(t, quote.Long(180), target[0].TickVol)
		require.InDelta(t, 1.1180, float64(target[0].Open), 1e-9)
		require.InDelta(t, 1.1359, float64(target[0].Close), 1e-9)
		count, err = catalog.ReadCandles(KindTest, "mt5", "eurusd", "d1", 1<<62, target)
		require.NoError(t, err)
		require.Equal(t, 0, count)
	}
	{
		_, err := catalog.ReadCandles(KindTest, "mt5", "eurusd", "", 0, target)
		require.ErrorIs(t, err, ErrInvalidName)
		_, err = catalog.ReadCandles(KindTest, "mt5", "eurusd", "m0", 0, target)
		require.ErrorIs(t, err, ErrInvalidName)
		_, err = catalog.ReadCandles("bad", "mt5", "eurusd", "m1", 0, target)
		require.ErrorIs(t, err, ErrInvalidName)
	}
}

func TestSaveRoot_Switch(t *testing.T) {
	directory, first, second := t.TempDir(), t.TempDir(), t.TempDir()
	catalog := NewCatalog(first)
	defer catalog.Free()
	require.NoError(t, catalog.SetDatabase(directory, config.DefaultDatabase()))
	_, err := catalog.CreateProvider(KindTest, "mt5")
	require.NoError(t, err)
	importText(t, catalog, "eurusd", quote.FormatMetaTrader5, ticks)
	_, err = catalog.ReadQuotes(KindTest, "mt5", "eurusd", 0, make([]quote.Tick, 1))
	require.NoError(t, err)
	{
		require.NoError(t, catalog.SaveRoot(first))
		require.ErrorIs(t, catalog.SaveRoot("relative"), ErrInvalidName)
		require.ErrorIs(t, catalog.SaveRoot(filepath.Join(first, "missing")), os.ErrNotExist)
		file := filepath.Join(first, "file")
		require.NoError(t, os.WriteFile(file, nil, 0o644))
		require.ErrorIs(t, catalog.SaveRoot(file), ErrInvalidName)
	}
	{
		require.NoError(t, catalog.SaveRoot(second+"/"))
		require.Equal(t, second, catalog.Root())
		providers, err := catalog.Providers(KindTest)
		require.NoError(t, err)
		require.Empty(t, providers)
		settings, err := config.LoadFrom(directory)
		require.NoError(t, err)
		require.Equal(t, second, settings.DataPath)
	}
	{
		require.NoError(t, catalog.SaveRoot(first))
		count, err := catalog.ReadQuotes(KindTest, "mt5", "eurusd", 0, make([]quote.Tick, 10))
		require.NoError(t, err)
		require.Equal(t, 4, count)
	}
	{
		require.ErrorIs(t, catalog.SetDatabase(directory, config.Database{}), ErrInvalidName)
		require.ErrorIs(t, catalog.SaveDatabase(config.Database{}), ErrInvalidName)
		database := config.DefaultDatabase()
		database.CachePages = 7
		require.NoError(t, catalog.SaveDatabase(database))
		require.Equal(t, database, catalog.Database())
		settings, err := config.LoadFrom(directory)
		require.NoError(t, err)
		require.Equal(t, database, settings.Database)
	}
}

func TestScan_Plan(t *testing.T) {
	root := makeScanRoot(t)
	catalog := NewCatalog(t.TempDir())
	defer catalog.Free()
	dictionary, err := symbols.Defaults()
	require.NoError(t, err)
	factory := providers.NewFactory()
	_, err = catalog.CreateProvider(KindTest, "HistData")
	require.NoError(t, err)
	_, _, err = catalog.ImportSymbol(KindTest, "histdata", "AudJpy", "old.csv", metaTrader5(t),
		strings.NewReader(ticks))
	require.NoError(t, err)
	{
		plan, err := catalog.Scan(context.Background(), KindTest, "HISTDATA", root, factory,
			dictionary)
		require.NoError(t, err)
		require.Equal(t, "histdata", plan.Provider)
		require.Equal(t, []string{"audjpy"}, plan.Symbols)
		require.Equal(t, 5, plan.Files)
		require.Equal(t, []SkippedFile{{Path: "readme.txt", Size: 5, Reason: "unknown file format"}},
			plan.Skipped)
		require.Len(t, plan.Groups, 3)
		audjpy := plan.Groups[0]
		require.Equal(t, "AUDJPY", audjpy.Symbol)
		require.Equal(t, "audjpy", audjpy.Target)
		require.True(t, audjpy.Exists)
		require.Equal(t, symbols.CategoryCurrency, audjpy.Category)
		require.Equal(t, DecoderScore, audjpy.Score)
		require.Equal(t, quote.FormatHistData, audjpy.Format)
		require.Equal(t, []PlanFile{{Path: "audjpy/DAT_ASCII_AUDJPY_T_200208.csv", Size: 70},
			{Path: "audjpy/DAT_ASCII_AUDJPY_T_200209.csv", Size: 70}}, audjpy.Files)
		require.Equal(t, int64(140), audjpy.Size)
		eurusd := plan.Groups[1]
		require.Equal(t, "EURUSD", eurusd.Symbol)
		require.False(t, eurusd.Exists)
		require.Equal(t, quote.FormatMetaTrader5, eurusd.Format)
		xaugbp := plan.Groups[2]
		require.Equal(t, "XAUGBP", xaugbp.Symbol)
		require.Equal(t, symbols.CategoryMetal, xaugbp.Category)
		require.Equal(t, "metals.zip/DAT_ASCII_XAUGBP_T_201905.csv", xaugbp.Files[0].Path)
	}
	{
		_, err := catalog.Scan(context.Background(), KindTest, "missing", root, factory, dictionary)
		require.ErrorIs(t, err, os.ErrNotExist)
		_, err = catalog.Scan(context.Background(), KindTest, "histdata", "relative", factory,
			dictionary)
		require.ErrorIs(t, err, ErrInvalidName)
		_, err = catalog.Scan(context.Background(), KindTest, "histdata", root+"/missing", factory,
			dictionary)
		require.ErrorIs(t, err, os.ErrNotExist)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err = catalog.Scan(ctx, KindTest, "histdata", root, factory, dictionary)
		require.ErrorIs(t, err, context.Canceled)
	}
	{
		guess := guessSymbol(dictionary, "", "eurusd/GBPUSD_ticks.csv")
		require.Equal(t, "GBPUSD", guess.symbol)
		require.Equal(t, []string{"EURUSD"}, guess.alternatives)
		guess = guessSymbol(dictionary, "Unknown1", "x.csv")
		require.Equal(t, "UNKNOWN1", guess.symbol)
		require.Empty(t, guess.category)
		guess = guessSymbol(dictionary, "", "x.csv")
		require.Empty(t, guess.symbol)
	}
}

func waitBenchmark(t *testing.T, catalog *Catalog) BenchmarkStatus {
	for range 3000 {
		status, err := catalog.BenchmarkStatus()
		require.NoError(t, err)
		if status.State != JobRunning {
			return status
		}
		time.Sleep(10 * time.Millisecond)
	}
	require.Fail(t, "benchmark did not finish")
	return BenchmarkStatus{}
}

func TestStartBenchmark_Run(t *testing.T) {
	root := t.TempDir()
	catalog := NewCatalog(root)
	defer catalog.Free()
	database := config.DefaultDatabase()
	{
		_, err := catalog.BenchmarkStatus()
		require.ErrorIs(t, err, os.ErrNotExist)
		_, err = catalog.CancelBenchmark()
		require.ErrorIs(t, err, os.ErrNotExist)
		_, err = catalog.StartBenchmark(BenchmarkRequest{Database: config.Database{}})
		require.ErrorIs(t, err, ErrInvalidName)
		_, err = catalog.StartBenchmark(BenchmarkRequest{Database: database, DataSize: 1})
		require.ErrorIs(t, err, ErrInvalidName)
	}
	{
		status, err := catalog.StartBenchmark(BenchmarkRequest{Database: database,
			DataSize: MinBenchmarkData})
		require.NoError(t, err)
		require.Equal(t, JobRunning, status.State)
		require.Equal(t, BenchmarkPageSizes(), status.PageSizes)
		_, err = catalog.StartBenchmark(BenchmarkRequest{Database: database,
			DataSize: MinBenchmarkData})
		require.ErrorIs(t, err, ErrBenchmarkBusy)
		_, err = catalog.StartImport(ImportRequest{Kind: KindTest, Provider: "none",
			Root: root}, providers.NewFactory(), nil)
		require.Error(t, err)
		require.ErrorIs(t, catalog.SaveRoot(t.TempDir()), ErrBenchmarkBusy)
		status = waitBenchmark(t, catalog)
		require.Equal(t, JobDone, status.State, status.Error)
		require.NotNil(t, status.Result)
		require.Contains(t, BenchmarkPageSizes(), status.Result.PageSize)
		require.NoError(t, status.Result.Validate())
		require.Equal(t, min(runtime.NumCPU(), config.MaxPrefetch), status.MaxPrefetch)
		fills, best, measures := 0, 0, 0
		for _, step := range status.Steps {
			if step.Phase == sequence.BenchmarkPhaseFill {
				fills++
				require.Greater(t, step.Ratio, 1.0)
			} else {
				require.Equal(t, measures%(status.MaxPrefetch+1), step.Prefetch)
				if measures++; step.Best {
					best++
					require.Positive(t, step.Throughput)
				}
			}
		}
		require.Equal(t, len(BenchmarkPageSizes()), fills)
		require.Equal(t, len(BenchmarkPageSizes())*(status.MaxPrefetch+1), measures)
		require.Positive(t, best)
		entries, err := os.ReadDir(root)
		require.NoError(t, err)
		require.Empty(t, entries)
	}
	{
		status, err := catalog.StartBenchmark(BenchmarkRequest{Database: database,
			DataSize: 64 << 20})
		require.NoError(t, err)
		_, err = catalog.CancelBenchmark()
		require.NoError(t, err)
		status = waitBenchmark(t, catalog)
		require.Equal(t, JobCancelled, status.State)
		require.Nil(t, status.Result)
	}
}

func TestStartImport_Auto(t *testing.T) {
	root := makeScanRoot(t)
	catalog := NewCatalog(t.TempDir())
	defer catalog.Free()
	factory := providers.NewFactory()
	dictionary, err := symbols.Defaults()
	require.NoError(t, err)
	_, err = catalog.CreateProvider(KindTest, "auto")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(root, "unknown.csv"), []byte(ticks), 0o644))
	{
		status, err := catalog.StartImport(ImportRequest{Kind: KindTest, Provider: "auto",
			Root: root, Auto: true}, factory, dictionary)
		require.NoError(t, err)
		status = waitJob(t, catalog, status.ID)
		require.Equal(t, JobDone, status.State)
		require.Equal(t, 6, status.Files)
		require.Equal(t, 6, status.Done)
		require.Equal(t, 2, status.Skipped)
		require.Zero(t, status.Failed)
		require.Equal(t, []string{"audjpy", "eurusd", "xaugbp"}, status.Symbols)
		require.Equal(t, []string{"readme.txt: unknown file format",
			"unknown.csv: symbol is not recognized"}, status.Ignored)
		require.Equal(t, int64(10), status.Ticks)
	}
	{
		_, err := catalog.StartImport(ImportRequest{Kind: KindTest, Provider: "auto", Root: root,
			Auto: true, Groups: []ImportGroup{{Symbol: "x"}}}, factory, dictionary)
		require.ErrorIs(t, err, ErrInvalidName)
	}
}

func TestStartImport_Candles(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "EURUSD_M5_202401020000.csv"),
		[]byte(mt5Bars), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "DAT_ASCII_EURUSD_M1_2024.csv"),
		[]byte(minuteBars), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "DAT_ASCII_GBPUSD_M1_2024.csv"),
		[]byte(minuteBars[:strings.IndexByte(minuteBars, '\n')+1]), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "EURUSD_ticks.csv"), []byte(ticks),
		0o644))
	catalog := NewCatalog(t.TempDir())
	defer catalog.Free()
	factory := providers.NewFactory()
	dictionary, err := symbols.Defaults()
	require.NoError(t, err)
	_, err = catalog.CreateProvider(KindTest, "mixed")
	require.NoError(t, err)
	{
		plan, err := catalog.Scan(context.Background(), KindTest, "mixed", root, factory,
			dictionary)
		require.NoError(t, err)
		targets := map[string]string{}
		for _, group := range plan.Groups {
			targets[group.Target] = string(group.Data) + " " + group.Timeframe
		}
		require.Equal(t, map[string]string{"eurusd.m5": "candles m5", "eurusd.m1": "candles m1",
			"": "candles ", "eurusd": "ticks "}, targets)
	}
	{
		status, err := catalog.StartImport(ImportRequest{Kind: KindTest, Provider: "mixed",
			Root: root, Auto: true}, factory, dictionary)
		require.NoError(t, err)
		status = waitJob(t, catalog, status.ID)
		require.Equal(t, JobDone, status.State)
		require.Equal(t, 4, status.Files)
		require.Equal(t, 1, status.Failed)
		require.ElementsMatch(t, []string{"eurusd.m1", "eurusd.m5", "eurusd"}, status.Symbols)
		require.Equal(t, int64(5), status.Candles)
		require.Equal(t, int64(4), status.Ticks)
		require.Len(t, status.Errors, 1)
		require.Contains(t, status.Errors[0], "DAT_ASCII_GBPUSD_M1_2024.csv")
	}
	{
		status, err := catalog.StartImport(ImportRequest{Kind: KindTest, Provider: "mixed",
			Root: root, Groups: []ImportGroup{{Symbol: "EURUSD",
				Format: quote.FormatHistDataBars, Files: []string{"DAT_ASCII_EURUSD_M1_2024.csv"}}}},
			factory, dictionary)
		require.NoError(t, err)
		status = waitJob(t, catalog, status.ID)
		require.Equal(t, JobDone, status.State)
		require.Equal(t, []string{"eurusd.m1"}, status.Symbols)
		info, err := catalog.SymbolInfo(KindTest, "mixed", "eurusd.m1")
		require.NoError(t, err)
		require.Equal(t, "m1", info.Timeframe)
	}
}

func TestStartImport_Groups(t *testing.T) {
	root := makeScanRoot(t)
	catalog := NewCatalog(t.TempDir())
	defer catalog.Free()
	factory := providers.NewFactory()
	dictionary, err := symbols.Defaults()
	require.NoError(t, err)
	_, err = catalog.CreateProvider(KindTest, "histdata")
	require.NoError(t, err)
	_, _, err = catalog.ImportSymbol(KindTest, "histdata", "audjpy", "old.csv", metaTrader5(t),
		strings.NewReader(ticks))
	require.NoError(t, err)
	_, err = catalog.ReadQuotes(KindTest, "histdata", "audjpy", 0, make([]quote.Tick, 1))
	require.NoError(t, err)
	{
		status, err := catalog.StartImport(ImportRequest{Kind: KindTest, Provider: "HistData",
			Root: root, Groups: []ImportGroup{
				{Symbol: "AUDJPY", Format: quote.FormatHistData, Version: quote.VersionV1,
					Files: []string{"audjpy/DAT_ASCII_AUDJPY_T_200208.csv",
						"audjpy/DAT_ASCII_AUDJPY_T_200209.csv"}},
				{Symbol: "XAUGBP", Format: quote.FormatHistData, Version: quote.VersionV1,
					Files: []string{"metals.zip/DAT_ASCII_XAUGBP_T_201905.csv"}},
				{Symbol: "eurusd", Format: quote.FormatHistData, Version: quote.VersionV1,
					Files: []string{"eurusd/ticks.csv"}},
			}}, factory, dictionary)
		require.NoError(t, err)
		require.Equal(t, 4, status.Files)
		status = waitJob(t, catalog, status.ID)
		require.Equal(t, JobDone, status.State)
		require.Equal(t, 4, status.Done)
		require.Equal(t, 1, status.Failed)
		require.Equal(t, int64(6), status.Ticks)
		require.Equal(t, []string{"audjpy", "xaugbp"}, status.Symbols)
		require.Len(t, status.Errors, 1)
		require.Contains(t, status.Errors[0], "eurusd/ticks.csv")
		require.Equal(t, int64(70*3+len(ticks)), status.Bytes)
		target := make([]quote.Tick, 10)
		count, err := catalog.ReadQuotes(KindTest, "histdata", "audjpy", 0, target)
		require.NoError(t, err)
		require.Equal(t, 8, count)
		providers, err := catalog.Providers(KindTest)
		require.NoError(t, err)
		require.Equal(t, []string{"audjpy", "xaugbp"}, providers[0].Symbols)
	}
	{
		valid := []ImportGroup{{Symbol: "x", Format: quote.FormatHistData, Files: []string{"a"}}}
		for _, request := range []ImportRequest{
			{Kind: KindTest, Provider: "missing", Root: root, Groups: valid},
			{Kind: KindTest, Provider: "histdata", Root: "relative", Groups: valid},
			{Kind: KindTest, Provider: "histdata", Root: root},
			{Kind: KindTest, Provider: "histdata", Root: root, Groups: []ImportGroup{{Symbol: "a/b",
				Format: quote.FormatHistData, Files: []string{"a"}}}},
			{Kind: KindTest, Provider: "histdata", Root: root, Groups: []ImportGroup{{Symbol: "x",
				Format: "bad", Files: []string{"a"}}}},
			{Kind: KindTest, Provider: "histdata", Root: root, Groups: append(valid, valid...)},
		} {
			_, err := catalog.StartImport(request, factory, dictionary)
			require.Error(t, err)
		}
		_, err = catalog.JobStatus(100)
		require.ErrorIs(t, err, os.ErrNotExist)
		_, err = catalog.CancelJob(100)
		require.ErrorIs(t, err, os.ErrNotExist)
	}
	{
		catalog.jobs[100] = &Job{status: JobStatus{ID: 100, State: JobRunning}, cancel: func() {}}
		_, err := catalog.StartImport(ImportRequest{Kind: KindTest, Provider: "histdata",
			Root: root, Groups: []ImportGroup{{Symbol: "x", Format: quote.FormatHistData,
				Files: []string{"a"}}}}, factory, dictionary)
		require.ErrorIs(t, err, ErrBusy)
		status, err := catalog.CancelJob(100)
		require.NoError(t, err)
		require.Equal(t, JobRunning, status.State)
		delete(catalog.jobs, 100)
	}
	{
		job := &Job{status: JobStatus{State: JobRunning}, cancel: func() {}}
		run := &importRun{catalog: catalog, job: job, kind: KindTest, provider: "histdata",
			tasks: map[string]importTask{"audjpy/DAT_ASCII_AUDJPY_T_200208.csv": {symbol: "x",
				importer: metaTrader5(t)}}, ring: makeImportRing()}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		run.run(ctx, root)
		require.Equal(t, JobCancelled, job.Status().State)
		run.run(context.Background(), root+"/missing")
		require.Equal(t, JobFailed, job.Status().State)
		buffer, err := run.ring.take(context.Background())
		require.NoError(t, err)
		err = run.send("a/b", TickSize, buffer, sequence.MakeSlice(buffer.ticks[:1]))
		require.ErrorIs(t, err, ErrInvalidName)
		require.Len(t, run.ring.free, ImportBuffers)
	}
}
