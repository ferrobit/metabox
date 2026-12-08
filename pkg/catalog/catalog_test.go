package catalog

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/ferrobit/go-series"
	"github.com/ferrobit/go-series/v5"
	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/config"
	"orion.io/tools/metabox/pkg/log"
	"orion.io/tools/metabox/pkg/market/bars"
	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/import/download"
	"orion.io/tools/metabox/pkg/market/import/providers"
	"orion.io/tools/metabox/pkg/market/import/providers/histdata"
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

func TestCompareSymbols_Order(t *testing.T) {
	{
		result := []string{"usdjpy", "EURUSD@20261127.m5", "EURUSD.m15", "EURUSD.h1",
			"EURUSD@20261127-2", "EURUSD.m5", "eurgbp", "EURUSD@20261127", "AUDUSD", "EURUSD",
			"EURUSD@20261127-10", "EURUSD@20261126"}
		slices.SortFunc(result, CompareSymbols)
		require.Equal(t, []string{"AUDUSD", "eurgbp", "EURUSD", "EURUSD.m5", "EURUSD.m15",
			"EURUSD.h1", "EURUSD@20261126", "EURUSD@20261127", "EURUSD@20261127.m5",
			"EURUSD@20261127-2", "EURUSD@20261127-10", "usdjpy"}, result)
	}
	{
		require.Zero(t, CompareSymbols("EURUSD", "EURUSD"))
		require.Negative(t, CompareSymbols("EURUSD", "eurusd"))
		require.Positive(t, CompareSymbols("gbpusd", "EURUSD"))
	}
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

func TestDownloadSymbols_Local(t *testing.T) {
	catalog := NewCatalog(t.TempDir())
	defer catalog.Free()
	source, folder, ctx := makeStubSource(), t.TempDir(), context.Background()
	{
		listed, err := catalog.DownloadSymbols(ctx, KindTest, source, quote.DataTicks)
		require.NoError(t, err)
		require.Len(t, listed, 2)
		require.Equal(t, "EURUSD", listed[0].Name)
		require.Equal(t, "2000/May", listed[0].Since)
		require.False(t, listed[0].Local)
		require.Zero(t, listed[0].Last)
	}
	{
		source.reset("EURUSD", 201202)
		status := runDownload(t, catalog, source, DownloadRequest{Kind: KindTest,
			Data: quote.DataTicks, Symbols: []string{"EURUSD"}, Folder: folder})
		require.Equal(t, JobDone, status.State)
		require.Empty(t, catalog.databases)
		listed, err := catalog.DownloadSymbols(ctx, KindTest, source, quote.DataTicks)
		require.NoError(t, err)
		require.Empty(t, catalog.databases)
		require.True(t, listed[0].Local)
		require.Equal(t, time.Date(2012, 2, 2, 5, 0, 2, 0, time.UTC).Unix(), listed[0].Last)
		require.False(t, listed[1].Local)
		listed, err = catalog.DownloadSymbols(ctx, KindTest, source, quote.DataCandles)
		require.NoError(t, err)
		require.False(t, listed[0].Local)
	}
	{
		_, err := catalog.DownloadSymbols(ctx, "other", source, quote.DataTicks)
		require.ErrorIs(t, err, ErrInvalidName)
		_, err = catalog.DownloadSymbols(ctx, KindTest, histdata.NewSource(nil, "", 0),
			quote.Data("other"))
		require.ErrorContains(t, err, "catalog.DownloadSymbols failed")
	}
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
		require.NoError(t, run.send("mt5", "eurusd", "EURUSD", TickSize, buffer,
			series.MakeSlice(buffer.ticks[:1])))
		pipe := run.pipe
		buffer, err = run.ring.take(context.Background())
		require.NoError(t, err)
		require.NoError(t, run.send("mt5", "eurusd", "EURUSD", TickSize, buffer,
			series.MakeSlice(buffer.rates[:1])))
		for pipe.err() == nil {
			time.Sleep(time.Millisecond)
		}
		buffer, err = run.ring.take(context.Background())
		require.NoError(t, err)
		require.NoError(t, run.send("mt5", "eurusd", "EURUSD", TickSize, buffer,
			series.MakeSlice(buffer.ticks[:1])))
		require.NotSame(t, pipe, run.pipe)
		require.Equal(t, 1, job.Status().Failed)
		require.Len(t, job.Status().Errors, 1)
	}
	{
		buffer, err := run.ring.take(context.Background())
		require.NoError(t, err)
		err = run.send("mt5", "eurusd", "EURUSD", TickSize, buffer,
			series.MakeSlice(buffer.rates[:1]))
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

func TestImportSymbol_Case(t *testing.T) {
	root := t.TempDir()
	catalog := NewCatalog(root)
	defer catalog.Free()
	_, err := catalog.CreateProvider(KindTest, "mt5")
	require.NoError(t, err)
	importText(t, catalog, "EurUsd", quote.FormatMetaTrader5, ticks)
	importText(t, catalog, "GBPUSD", quote.FormatMetaTrader5Bars, mt5Bars)
	importText(t, catalog, "Unknown1", quote.FormatMetaTrader5, ticks)
	{
		providers, err := catalog.Providers(KindTest)
		require.NoError(t, err)
		require.Equal(t, []string{"eurusd", "gbpusd.m5", "unknown1"}, providers[0].Symbols)
		for _, name := range providers[0].Symbols {
			require.DirExists(t, filepath.Join(root, KindTest, "mt5", name))
		}
	}
	{
		dictionary, err := symbols.Defaults()
		require.NoError(t, err)
		catalog.SetDictionary(dictionary)
		providers, err := catalog.Providers(KindTest)
		require.NoError(t, err)
		require.Equal(t, []string{"EURUSD", "GBPUSD.m5", "UNKNOWN1"}, providers[0].Symbols)
		count, err := catalog.ReadQuotes(KindTest, "mt5", "EURUSD", 0, make([]quote.Tick, 10))
		require.NoError(t, err)
		require.Equal(t, 4, count)
		info, err := catalog.SymbolInfo(KindTest, "mt5", "EurUsd")
		require.NoError(t, err)
		require.Equal(t, "EURUSD", info.Name)
		info, err = catalog.SymbolInfo(KindTest, "mt5", "gbpusd.M5")
		require.NoError(t, err)
		require.Equal(t, "GBPUSD.m5", info.Name)
		count, err = catalog.ReadRates(KindTest, "mt5", "GBPUSD.m5", 0, make([]quote.MqlRate, 10))
		require.NoError(t, err)
		require.Equal(t, 3, count)
		name, _, err := catalog.ImportSymbol(KindTest, "mt5", "usdJPY", "ticks.csv",
			metaTrader5(t), strings.NewReader(ticks))
		require.NoError(t, err)
		require.Equal(t, "USDJPY", name)
		require.DirExists(t, filepath.Join(root, KindTest, "mt5", "usdjpy"))
	}
	{
		_, err = catalog.ReadQuotes(KindTest, "mt5", "audjpy", 0, make([]quote.Tick, 1))
		require.Error(t, err)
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
	require.NoError(t, err)
	count, err = catalog.ReadQuotes(KindTest, "mt5", "eurusd", 0, target)
	require.NoError(t, err)
	require.Equal(t, 4, count)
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
	require.NoError(t, err)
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
	require.Equal(t, int64(3), info.Database.Records)
	info.Database = DatabaseInfo{}
	require.Equal(t, SymbolInfo{Name: "eurusd.m5", Data: quote.DataCandles, Timeframe: "m5",
		First: 1704153600, Count: 3, Intervals: []string{"m5"}}, info)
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
	info.Database = DatabaseInfo{}
	require.Equal(t, SymbolInfo{Name: "eurusd", Data: quote.DataTicks,
		First: micro("2024.01.02 00:00:00.100"), Count: 4, Intervals: bars.Standard}, info)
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

// NOTE: A period is 'yyyymm', month 00 is an archive of the whole year. The site makes an archive
// two days after its period, a `partial` one in the middle of it with the first record only.
// `delays` hold downloads back, `lists` the lists of archives of symbols, `peak` counts the
// downloads that ran at once, `flaky` counts the downloads of an archive that fail before one
// succeeds.
type stubSource struct {
	download.Source
	mutex   sync.Mutex
	periods map[string][]int
	fetched []string
	absent  []string
	damaged []string
	partial []string
	garbled []string
	failing []string
	flaky   map[string]int
	delays  map[string]time.Duration
	lists   map[string]time.Duration
	active  int
	peak    int
	broken  bool
}

// NOTE: A source that lists the archives one by one, `pace` apart, in the order of `periods`.
type streamSource struct {
	*stubSource
	pace time.Duration
}

var _ download.Source = &stubSource{}
var _ download.StreamSource = &streamSource{}

func (self *stubSource) Symbols(ctx context.Context, data quote.Data) ([]download.Symbol,
	error) {
	return []download.Symbol{{Name: "EURUSD", Title: "EUR/USD", Since: "2000/May"},
		{Name: "GBPUSD", Title: "GBP/USD", Since: "2000/May"}}, nil
}

func (self *stubSource) Archives(ctx context.Context, data quote.Data, symbol string,
	need func(year int) bool) ([]download.Archive, error) {
	select {
	case <-time.After(self.listDelay(symbol)):
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	self.mutex.Lock()
	defer self.mutex.Unlock()
	periods, ok := self.periods[symbol]
	if !ok {
		return nil, fmt.Errorf("symbol '%v' is not listed", symbol)
	}
	var result []download.Archive
	for _, period := range periods {
		if year, month := period/100, period%100; need(year) {
			archive := download.Archive{Symbol: symbol, Data: data, Year: year, Month: month,
				Name: fmt.Sprintf("STUB_%v_%v_%v.zip", symbol, data, period)}
			archive.From, archive.To = self.Period(year, month)
			result = append(result, archive)
		}
	}
	return result, nil
}

func (self *stubSource) Fetch(ctx context.Context, archive download.Archive, target io.Writer,
	progress download.ProgressFunc) error {
	data, delay, err := self.begin(archive)
	defer self.end()
	if err != nil {
		return err
	}
	select {
	case <-time.After(delay):
	case <-ctx.Done():
		return ctx.Err()
	}
	count, err := target.Write(data)
	progress(int64(count), int64(len(data)))
	return err
}

func (self *stubSource) begin(archive download.Archive) ([]byte, time.Duration, error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.active++
	self.peak = max(self.peak, self.active)
	if self.fetched = append(self.fetched, archive.Name); self.broken ||
		slices.Contains(self.failing, archive.Name) {
		return nil, 0, errors.New("site is down")
	} else if self.flaky[archive.Name] > 0 {
		self.flaky[archive.Name]--
		return nil, 0, errors.New("site is busy")
	} else if slices.Contains(self.absent, archive.Name) {
		return nil, 0, fmt.Errorf("stub failed for '%v': %w", archive.Name, download.ErrNoArchive)
	}
	day := fmt.Sprintf("%04d%02d02", archive.Year, max(archive.Month, 1))
	name, text := "T", day+" 000001000,1.1,1.2,0\n"+day+" 000002500,1.1,1.3,0\n"
	if archive.Data == quote.DataCandles {
		name, text = "M1", day+" 170000;1.1;1.2;1.0;1.1;0\n"+day+" 170100;1.1;1.2;1.0;1.1;0\n"
	}
	made := archive.To.Add(2 * CompleteDelay)
	if slices.Contains(self.partial, archive.Name) {
		made, text = archive.From.Add(15*24*time.Hour), text[:strings.IndexByte(text, '\n')+1]
	}
	if slices.Contains(self.garbled, archive.Name) {
		text = "garbage\n"
	}
	name = fmt.Sprintf("DAT_ASCII_%v_%v_%v", archive.Symbol, name, day[:6])
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for _, entry := range [][2]string{{name + ".csv", text}, {name + ".txt", "report"}} {
		if file, err := writer.CreateHeader(&zip.FileHeader{Name: entry[0],
			Method: zip.Deflate, Modified: made}); err != nil {
			return nil, 0, err
		} else if _, err = file.Write([]byte(entry[1])); err != nil {
			return nil, 0, err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, 0, err
	}
	data := buffer.Bytes()
	if slices.Contains(self.damaged, archive.Name) {
		data = data[:len(data)/2]
	}
	return data, self.delays[archive.Name], nil
}

func (self *stubSource) listDelay(symbol string) time.Duration {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	return self.lists[symbol]
}

func (self *stubSource) end() {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.active--
}

func (self *stubSource) reset(symbol string, periods ...int) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.periods[symbol], self.fetched = periods, nil
}

func makeStubSource() *stubSource {
	return &stubSource{Source: histdata.NewSource(nil, "", 0), periods: map[string][]int{}}
}

func (self *streamSource) Stream(ctx context.Context, data quote.Data, symbol string,
	need func(year int) bool, found download.FoundFunc) error {
	listed, err := self.Archives(ctx, data, symbol, need)
	if err != nil {
		return err
	}
	for _, archive := range listed {
		select {
		case <-time.After(self.pace):
		case <-ctx.Done():
			return ctx.Err()
		}
		if err = found(archive); err != nil {
			return err
		}
	}
	return nil
}

func startDownload(t *testing.T, catalog *Catalog, source download.Source,
	request DownloadRequest) JobStatus {
	dictionary, err := symbols.Defaults()
	require.NoError(t, err)
	catalog.SetDictionary(dictionary)
	status, err := catalog.StartDownload(request, source, providers.NewFactory(), dictionary)
	require.NoError(t, err)
	return status
}

func watchJob(t *testing.T, catalog *Catalog, id int,
	doneFunc func(status JobStatus) bool) JobStatus {
	var result JobStatus
	require.Eventually(t, func() bool {
		status, err := catalog.JobStatus(id)
		require.NoError(t, err)
		result = status
		return doneFunc(status)
	}, 10*time.Second, time.Millisecond)
	return result
}

func runDownload(t *testing.T, catalog *Catalog, source download.Source,
	request DownloadRequest) JobStatus {
	dictionary, err := symbols.Defaults()
	require.NoError(t, err)
	catalog.SetDictionary(dictionary)
	status, err := catalog.StartDownload(request, source, providers.NewFactory(), dictionary)
	require.NoError(t, err)
	require.Equal(t, "histdata", status.Download.Source)
	return waitJob(t, catalog, status.ID)
}

func listArchives(t *testing.T, folder string) []string {
	entries, err := os.ReadDir(filepath.Join(folder, "histdata"))
	require.NoError(t, err)
	result := make([]string, len(entries))
	for index, entry := range entries {
		result[index] = entry.Name()
	}
	return result
}

func ageDatabase(t *testing.T, path string) {
	name := filepath.Join(path, series.ConfigName)
	data, err := os.ReadFile(name)
	require.NoError(t, err)
	current := fmt.Sprintf("version = %v", series.CurrentVersion)
	require.Contains(t, string(data), current)
	data = []byte(strings.Replace(string(data), current,
		fmt.Sprintf("version = %v", series.OldestVersion-1), 1))
	require.NoError(t, os.WriteFile(name, data, 0o644))
}

func makeDatabaseRoot(t *testing.T) (string, string) {
	root := t.TempDir()
	source := NewCatalog(root)
	defer source.Free()
	dictionary, err := symbols.Defaults()
	require.NoError(t, err)
	source.SetDictionary(dictionary)
	_, err = source.CreateProvider(KindTest, "mt5")
	require.NoError(t, err)
	bars, err := providers.NewFactory().Find(quote.FormatMetaTrader5Bars, "")
	require.NoError(t, err)
	_, _, err = source.ImportSymbol(KindTest, "mt5", "eurusd", "ticks.csv", metaTrader5(t),
		strings.NewReader(ticks))
	require.NoError(t, err)
	_, _, err = source.ImportSymbol(KindTest, "mt5", "eurusd", "bars.csv", bars,
		strings.NewReader(mt5Bars))
	require.NoError(t, err)
	variant, _, err := source.ImportSymbolWith(KindTest, "mt5", "eurusd", "ticks.csv",
		ImportOptions{Database: source.Database(), Separate: true}, metaTrader5(t),
		strings.NewReader(strings.ReplaceAll(ticks, "2024.01.02", "2024.01.03")))
	require.NoError(t, err)
	_, _, err = source.ImportSymbol(KindTest, "mt5", "gbpusd", "ticks.csv", metaTrader5(t),
		strings.NewReader(ticks))
	require.NoError(t, err)
	source.Free()
	ageDatabase(t, filepath.Join(root, KindTest, "mt5", "gbpusd"))
	_, freeFunc, err := series.New(filepath.Join(root, KindTest, "odd", "usdchf"),
		series.ModeReadWrite|series.ModeCreate, series.Config{RecordSize: 12, Provider: "odd"})
	require.NoError(t, err)
	freeFunc()
	_, freeFunc, err = series.New(filepath.Join(root, KindTest, "usdjpy"),
		series.ModeReadWrite|series.ModeCreate, series.Config{RecordSize: TickSize,
			Symbol: "USDJPY"})
	require.NoError(t, err)
	freeFunc()
	return root, variant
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
	database.PageSize, database.Compression = 4<<20, series.CompressionZstd
	{
		var output bytes.Buffer
		catalog.SetLog(log.NewLogger(&output, log.LevelDebug))
		_, _, err = catalog.ImportSymbolWith(KindTest, "mt5", "eurusd", "ticks.csv",
			ImportOptions{}, metaTrader5(t), strings.NewReader(ticks))
		require.ErrorIs(t, err, ErrInvalidName)
		_, _, err = catalog.ImportSymbolWith(KindTest, "MT5", " EurUsd ", "ticks.csv",
			ImportOptions{Database: database}, metaTrader5(t), strings.NewReader(ticks))
		require.NoError(t, err)
		require.Contains(t, output.String(), " DEBUG database '"+
			filepath.Join(root, KindTest, "mt5", "eurusd")+"': opened, UUID '")
		catalog.SetLog(nil)
		opened, freeFunc, err := series.New(filepath.Join(root, KindTest, "mt5", "eurusd"),
			series.ModeReadOnly, series.Config{})
		defer freeFunc()
		require.NoError(t, err)
		require.Equal(t, 4<<20, opened.Config().FileSize)
		require.Equal(t, series.CompressionZstd, opened.Config().Compression)
		require.Equal(t, "mt5", opened.Config().Provider)
		require.Equal(t, "EurUsd", opened.Config().Symbol)
		_, err = series.ParseUUID(opened.Config().UUID)
		require.NoError(t, err)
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

func TestImportSymbolWith_Separate(t *testing.T) {
	root := t.TempDir()
	catalog := NewCatalog(root)
	defer catalog.Free()
	dictionary, err := symbols.Defaults()
	require.NoError(t, err)
	catalog.SetDictionary(dictionary)
	_, err = catalog.CreateProvider(KindTest, "mt5")
	require.NoError(t, err)
	bars, err := providers.NewFactory().Find(quote.FormatMetaTrader5Bars, "")
	require.NoError(t, err)
	options := ImportOptions{Database: catalog.Database(), Separate: true}
	stamp := time.Now().Format(VariantFormat)
	later := strings.ReplaceAll(ticks, "2024.01.02", "2024.01.03")
	{
		name, count, err := catalog.ImportSymbolWith(KindTest, "mt5", "eurusd", "ticks.csv",
			options, metaTrader5(t), strings.NewReader(ticks))
		require.NoError(t, err)
		require.Equal(t, "EURUSD", name)
		require.Equal(t, 4, count)
		name, _, err = catalog.ImportSymbolWith(KindTest, "mt5", "EURUSD", "ticks.csv", options,
			metaTrader5(t), strings.NewReader(ticks))
		require.NoError(t, err)
		require.Equal(t, "EURUSD@"+stamp, name)
		name, _, err = catalog.ImportSymbolWith(KindTest, "mt5", "EURUSD", "ticks.csv", options,
			metaTrader5(t), strings.NewReader(ticks))
		require.NoError(t, err)
		require.Equal(t, "EURUSD@"+stamp+"-2", name)
		require.DirExists(t, filepath.Join(root, KindTest, "mt5", "eurusd@"+stamp+"-2"))
		count, err = catalog.ReadQuotes(KindTest, "mt5", name, 0, make([]quote.Tick, 10))
		require.NoError(t, err)
		require.Equal(t, 4, count)
		opened, freeFunc, err := series.New(filepath.Join(root, KindTest, "mt5", "eurusd@"+stamp),
			series.ModeReadOnly, series.Config{})
		defer freeFunc()
		require.NoError(t, err)
		require.Equal(t, "mt5", opened.Config().Provider)
		require.Equal(t, "EURUSD", opened.Config().Symbol)
	}
	{
		name, count, err := catalog.ImportSymbol(KindTest, "mt5", "EURUSD", "ticks.csv",
			metaTrader5(t), strings.NewReader(later))
		require.NoError(t, err)
		require.Equal(t, "EURUSD", name)
		require.Equal(t, 4, count)
		count, err = catalog.ReadQuotes(KindTest, "mt5", "EURUSD", 0, make([]quote.Tick, 10))
		require.NoError(t, err)
		require.Equal(t, 8, count)
		_, _, err = catalog.ImportSymbol(KindTest, "mt5", "EURUSD", "ticks.csv", metaTrader5(t),
			strings.NewReader("<DATE>,<TIME>,<BID>,<ASK>\n"))
		require.Error(t, err)
		require.DirExists(t, filepath.Join(root, KindTest, "mt5", "eurusd"))
	}
	{
		name, _, err := catalog.ImportSymbolWith(KindTest, "mt5", "EURUSD", "bars.csv", options,
			bars, strings.NewReader(mt5Bars))
		require.NoError(t, err)
		require.Equal(t, "EURUSD.m5", name)
		name, count, err := catalog.ImportSymbolWith(KindTest, "mt5", "EURUSD", "bars.csv",
			options, bars, strings.NewReader(mt5Bars))
		require.NoError(t, err)
		require.Equal(t, "EURUSD@"+stamp+".m5", name)
		require.Equal(t, 3, count)
		info, err := catalog.SymbolInfo(KindTest, "mt5", name)
		require.NoError(t, err)
		require.Equal(t, name, info.Name)
		require.Equal(t, "m5", info.Timeframe)
		providers, err := catalog.Providers(KindTest)
		require.NoError(t, err)
		require.Equal(t, []string{"EURUSD", "EURUSD.m5", "EURUSD@" + stamp, "EURUSD@" + stamp + ".m5",
			"EURUSD@" + stamp + "-2"}, providers[0].Symbols)
	}
}

func TestMatchSymbol_Case(t *testing.T) {
	names := []string{"EURUSD", "eurusd", "GBPUSD.m1", "Si"}
	{
		name, ok := MatchSymbol(names, "eurusd")
		require.True(t, ok)
		require.Equal(t, "eurusd", name)
		name, ok = MatchSymbol(names, "EurUsd")
		require.True(t, ok)
		require.Equal(t, "EURUSD", name)
		name, ok = MatchSymbol(names, "gbpusd.M1")
		require.True(t, ok)
		require.Equal(t, "GBPUSD.m1", name)
	}
	{
		name, ok := MatchSymbol(names, "SIZ5")
		require.False(t, ok)
		require.Equal(t, "SIZ5", name)
		_, ok = MatchSymbol(nil, "Si")
		require.False(t, ok)
	}
}

func TestNormalizeSymbol_Names(t *testing.T) {
	{
		name, err := NormalizeSymbol(" wBTCUSDT ")
		require.NoError(t, err)
		require.Equal(t, "wBTCUSDT", name)
		name, err = NormalizeSymbol("Si-12.25")
		require.NoError(t, err)
		require.Equal(t, "Si-12.25", name)
	}
	{
		name, err := NormalizeSymbol("EURUSD@20261127-2.m1")
		require.NoError(t, err)
		require.Equal(t, "EURUSD@20261127-2.m1", name)
	}
	{
		for _, name := range []string{"", ".hidden", "../evil", "a/b", "name with space",
			strings.Repeat("A", 65), "@20261127", "EURUSD@2026", "EURUSD@20261127-", "a@b"} {
			_, err := NormalizeSymbol(name)
			require.ErrorIs(t, err, ErrInvalidName, name)
		}
	}
	{
		name, err := RatesName("EURUSD", "m1")
		require.NoError(t, err)
		require.Equal(t, "EURUSD.m1", name)
		name, err = RatesName("EURUSD.M1", "m1")
		require.NoError(t, err)
		require.Equal(t, "EURUSD.m1", name)
		name, err = RatesName("EURUSD@20261127", "h4")
		require.NoError(t, err)
		require.Equal(t, "EURUSD@20261127.h4", name)
		_, err = RatesName("bad name", "m1")
		require.ErrorIs(t, err, ErrInvalidName)
	}
}

func pauseTicksText(offsets ...time.Duration) string {
	var builder strings.Builder
	builder.WriteString("<DATE>\t<TIME>\t<BID>\t<ASK>\t<LAST>\t<VOLUME>\t<FLAGS>\n")
	start := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	for _, offset := range offsets {
		fmt.Fprintf(&builder, "%v\t1.10000\t1.10020\t\t\t6\n",
			start.Add(offset).Format("2006.01.02\t15:04:05.000"))
	}
	return builder.String()
}

func TestQuoteGaps_Pauses(t *testing.T) {
	catalog := NewCatalog(t.TempDir())
	defer catalog.Free()
	_, err := catalog.CreateProvider(KindTest, "mt5")
	require.NoError(t, err)
	hour, second := uint64(3600*MicrosecondUnit), uint64(MicrosecondUnit)
	importText(t, catalog, "EURUSD", quote.FormatMetaTrader5, pauseTicksText(0, 20*time.Second,
		40*time.Second, 3640*time.Second, 3660*time.Second, 7259*time.Second, 7260*time.Second,
		180060*time.Second, 180080*time.Second))
	importText(t, catalog, "GBPUSD", quote.FormatMetaTrader5, pauseTicksText(0))
	importText(t, catalog, "EURUSD", quote.FormatMetaTrader5Bars, mt5Bars)
	ctx := context.Background()
	first := micro("2024.01.02 00:00:00")
	long := QuoteGap{Start: first + 7260*second, End: first + 180060*second}
	{
		result, least, err := catalog.QuoteGaps(ctx, KindTest, "mt5", "eurusd", hour, nil)
		require.NoError(t, err)
		require.Equal(t, hour, least)
		require.Equal(t, []QuoteGap{{Start: first + 40*second, End: first + 3640*second}, long},
			result)
		result, _, err = catalog.QuoteGaps(ctx, KindTest, "mt5", "eurusd", 3599*second, result[:1])
		require.NoError(t, err)
		require.Equal(t, []QuoteGap{{Start: first + 40*second, End: first + 3640*second},
			{Start: first + 40*second, End: first + 3640*second},
			{Start: first + 3660*second, End: first + 7259*second}, long}, result)
		result, _, err = catalog.QuoteGaps(ctx, KindTest, "mt5", "eurusd", hour+1, nil)
		require.NoError(t, err)
		require.Equal(t, []QuoteGap{long}, result)
		result, _, err = catalog.QuoteGaps(ctx, KindTest, "mt5", "eurusd", 72*hour, nil)
		require.NoError(t, err)
		require.Empty(t, result)
		result, _, err = catalog.QuoteGaps(ctx, KindTest, "mt5", "gbpusd", hour, nil)
		require.NoError(t, err)
		require.Empty(t, result)
	}
	{
		offsets := make([]time.Duration, 0, MaxQuoteGaps+8)
		for index := range MaxQuoteGaps + 2 {
			offsets = append(offsets, time.Duration(index)*time.Millisecond)
		}
		last := offsets[len(offsets)-1]
		offsets = append(offsets, last+5*time.Millisecond, last+6*time.Millisecond,
			last+9*time.Millisecond)
		importText(t, catalog, "USDJPY", quote.FormatMetaTrader5, pauseTicksText(offsets...))
		result, least, err := catalog.QuoteGaps(ctx, KindTest, "mt5", "usdjpy", 1000, nil)
		require.NoError(t, err)
		require.Equal(t, uint64(2000), least)
		end := first + uint64(last.Microseconds())
		require.Equal(t, []QuoteGap{{Start: end, End: end + 5000},
			{Start: end + 6000, End: end + 9000}}, result)
	}
	{
		_, _, err := catalog.QuoteGaps(ctx, KindTest, "mt5", "eurusd", 1, nil)
		require.ErrorIs(t, err, ErrInvalidName)
		_, _, err = catalog.QuoteGaps(ctx, KindTest, "mt5", "eurusd.m5", hour, nil)
		require.ErrorIs(t, err, ErrInvalidName)
		_, _, err = catalog.QuoteGaps(ctx, KindTest, "mt5", "missing", hour, nil)
		require.ErrorIs(t, err, os.ErrNotExist)
		cancelled, cancelFunc := context.WithCancel(ctx)
		cancelFunc()
		_, _, err = catalog.QuoteGaps(cancelled, KindTest, "mt5", "eurusd", hour, nil)
		require.ErrorIs(t, err, context.Canceled)
	}
}

func TestQuoteRange_Ticks(t *testing.T) {
	catalog := NewCatalog(t.TempDir())
	defer catalog.Free()
	_, err := catalog.CreateProvider(KindTest, "mt5")
	require.NoError(t, err)
	importText(t, catalog, "EURUSD", quote.FormatMetaTrader5, reduceTicksText(360))
	importText(t, catalog, "GBPUSD", quote.FormatMetaTrader5, reduceTicksText(1))
	importText(t, catalog, "EURUSD", quote.FormatMetaTrader5Bars, mt5Bars)
	first := micro("2024.01.02 00:00:00")
	{
		result, err := catalog.QuoteRange(KindTest, "mt5", "eurusd")
		require.NoError(t, err)
		require.Equal(t, QuoteRange{First: first, Last: first + 359*20*MicrosecondUnit}, result)
		result, err = catalog.QuoteRange(KindTest, "mt5", "gbpusd")
		require.NoError(t, err)
		require.Equal(t, QuoteRange{First: first, Last: first}, result)
	}
	{
		result, err := catalog.QuoteRange(KindTest, "mt5", "eurusd.m5")
		require.NoError(t, err)
		require.Equal(t, QuoteRange{First: first / MicrosecondUnit,
			Last: first/MicrosecondUnit + 600}, result)
	}
	{
		_, err := catalog.QuoteRange("bad", "mt5", "eurusd")
		require.ErrorIs(t, err, ErrInvalidName)
		_, err = catalog.QuoteRange(KindTest, "mt5", "missing")
		require.ErrorIs(t, err, os.ErrNotExist)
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

func reduceTicksText(count int) string {
	var builder strings.Builder
	builder.WriteString("<DATE>\t<TIME>\t<BID>\t<ASK>\t<LAST>\t<VOLUME>\t<FLAGS>\n")
	start := time.Date(2024, 1, 2, 0, 0, 0, 0, time.UTC)
	for index := range count {
		bid, spread := 1.1, 0.0002
		switch index % 15 {
		case 3:
			bid = 1.09
		case 7:
			bid = 1.11
		case 10:
			spread = 0.02
		}
		stamp := start.Add(time.Duration(index) * 20 * time.Second)
		fmt.Fprintf(&builder, "%v\t%.5f\t%.5f\t\t\t6\n", stamp.Format("2006.01.02\t15:04:05"),
			bid, bid+spread)
	}
	return builder.String()
}

func reducedOffsets(source []quote.Tick, first uint64) []int {
	result := make([]int, len(source))
	for index := range source {
		result[index] = int((QuoteKey(&source[index]) - first) / (20 * MicrosecondUnit))
	}
	return result
}

func TestReadQuotes_Idle(t *testing.T) {
	catalog := NewCatalog(t.TempDir())
	defer catalog.Free()
	catalog.idle = 50 * time.Millisecond
	_, err := catalog.CreateProvider(KindTest, "mt5")
	require.NoError(t, err)
	importText(t, catalog, "EURUSD", quote.FormatMetaTrader5, reduceTicksText(10))
	importText(t, catalog, "GBPUSD", quote.FormatMetaTrader5, reduceTicksText(10))
	opened := func() []string {
		catalog.mutex.Lock()
		defer catalog.mutex.Unlock()
		return slices.Sorted(maps.Keys(catalog.databases))
	}
	ticks := make([]quote.Tick, 4)
	{
		info, err := catalog.SymbolInfo(KindTest, "mt5", "eurusd")
		require.NoError(t, err)
		require.Equal(t, int64(10), info.Count)
		require.Empty(t, opened())
	}
	{
		count, err := catalog.ReadQuotes(KindTest, "mt5", "eurusd", 0, ticks)
		require.NoError(t, err)
		require.Equal(t, 4, count)
		require.Len(t, opened(), 1)
		_, err = catalog.SymbolInfo(KindTest, "mt5", "eurusd")
		require.NoError(t, err)
		require.Len(t, opened(), 1)
		require.Eventually(t, func() bool { return len(opened()) == 0 }, 5*time.Second,
			10*time.Millisecond)
	}
	{
		database, freeFunc, err := catalog.open(KindTest, "mt5", "gbpusd", true)
		require.NoError(t, err)
		count, err := database.Read(0, series.MakeSlice(ticks))
		require.NoError(t, err)
		require.Equal(t, 4, count)
		path := opened()[0]
		catalog.mutex.Lock()
		entry, freed := catalog.databases[path], 0
		closeFunc := entry.freeFunc
		entry.freeFunc = func() {
			freed++
			closeFunc()
		}
		catalog.mutex.Unlock()
		importer, err := providers.NewFactory().Find(quote.FormatMetaTrader5, "")
		require.NoError(t, err)
		done, failure := make(chan struct{}), error(nil)
		go func() {
			defer close(done)
			_, _, failure = catalog.ImportSymbol(KindTest, "mt5", "GBPUSD", "data.csv", importer,
				strings.NewReader(reduceTicksText(12)))
		}()
		require.Eventually(t, func() bool { return len(opened()) == 0 }, 5*time.Second,
			time.Millisecond)
		time.Sleep(50 * time.Millisecond)
		select {
		case <-done:
			require.Fail(t, "import did not wait for the reader")
		default:
		}
		require.Zero(t, freed)
		freeFunc()
		<-done
		require.NoError(t, failure)
		require.Equal(t, 1, freed)
		info, err := catalog.SymbolInfo(KindTest, "mt5", "gbpusd")
		require.NoError(t, err)
		require.Equal(t, int64(12), info.Count)
		require.Empty(t, opened())
	}
}

func TestReduceQuotes_Buckets(t *testing.T) {
	catalog := NewCatalog(t.TempDir())
	defer catalog.Free()
	_, err := catalog.CreateProvider(KindTest, "mt5")
	require.NoError(t, err)
	importText(t, catalog, "EURUSD", quote.FormatMetaTrader5, reduceTicksText(360))
	importText(t, catalog, "EURUSD", quote.FormatMetaTrader5Bars, mt5Bars)
	ctx := context.Background()
	first, tick := micro("2024.01.02 00:00:00"), uint64(20*MicrosecondUnit)
	last := first + 359*tick
	{
		result, scanned, err := catalog.ReduceQuotes(ctx, KindTest, "mt5", "eurusd", first, last+1,
			15*tick, nil)
		require.NoError(t, err)
		require.Equal(t, int64(360), scanned)
		require.Len(t, result, 24*5)
		offsets := reducedOffsets(result, first)
		require.Equal(t, []int{0, 3, 7, 10, 14, 15, 18, 22, 25, 29}, offsets[:10])
		require.True(t, slices.IsSorted(offsets))
		require.InDelta(t, 1.09, float64(result[1].Price.Bid), 1e-9)
		require.InDelta(t, 1.11, float64(result[2].Price.Bid), 1e-9)
		require.InDelta(t, 1.12, float64(result[3].Price.Ask), 1e-9)
	}
	{
		result, scanned, err := catalog.ReduceQuotes(ctx, KindTest, "mt5", "eurusd", 0, 1<<62,
			1<<60, nil)
		require.NoError(t, err)
		require.Equal(t, int64(360), scanned)
		require.Equal(t, []int{0, 3, 7, 10, 359}, reducedOffsets(result, first))
	}
	{
		result, scanned, err := catalog.ReduceQuotes(ctx, KindTest, "mt5", "eurusd", first+1,
			first+5*tick, tick, make([]quote.Tick, 1))
		require.NoError(t, err)
		require.Equal(t, int64(4), scanned)
		require.Equal(t, []int{1, 2, 3, 4}, reducedOffsets(result[1:], first))
		result, scanned, err = catalog.ReduceQuotes(ctx, KindTest, "mt5", "eurusd", last+1,
			last+tick, tick, nil)
		require.NoError(t, err)
		require.Zero(t, scanned)
		require.Empty(t, result)
		result, scanned, err = catalog.ReduceQuotes(ctx, KindTest, "mt5", "eurusd", first+tick/2,
			first+2*tick+1, tick, nil)
		require.NoError(t, err)
		require.Equal(t, int64(2), scanned)
		require.Equal(t, []int{1, 2}, reducedOffsets(result, first))
	}
	{
		_, _, err := catalog.ReduceQuotes(ctx, KindTest, "mt5", "eurusd", first, last, 0, nil)
		require.ErrorIs(t, err, ErrInvalidName)
		_, _, err = catalog.ReduceQuotes(ctx, KindTest, "mt5", "eurusd", last, last, tick, nil)
		require.ErrorIs(t, err, ErrInvalidName)
		_, _, err = catalog.ReduceQuotes(ctx, KindTest, "mt5", "eurusd", first,
			first+MaxReduceBuckets+1, 1, nil)
		require.ErrorIs(t, err, ErrInvalidName)
		_, _, err = catalog.ReduceQuotes(ctx, KindTest, "mt5", "eurusd", first,
			first+MaxReduceBuckets, 1, nil)
		require.NoError(t, err)
		_, _, err = catalog.ReduceQuotes(ctx, KindTest, "mt5", "eurusd.m5", first, last, tick, nil)
		require.ErrorIs(t, err, ErrInvalidName)
		_, _, err = catalog.ReduceQuotes(ctx, "bad", "mt5", "eurusd", first, last, tick, nil)
		require.ErrorIs(t, err, ErrInvalidName)
		stopped, cancel := context.WithCancel(ctx)
		cancel()
		_, _, err = catalog.ReduceQuotes(stopped, KindTest, "mt5", "eurusd", first, last, 15*tick,
			nil)
		require.ErrorIs(t, err, context.Canceled)
	}
}

func TestRemoveProvider_Files(t *testing.T) {
	root := t.TempDir()
	catalog := NewCatalog(root)
	defer catalog.Free()
	for _, name := range []string{"mt5", "kept"} {
		_, err := catalog.CreateProvider(KindTest, name)
		require.NoError(t, err)
	}
	importText(t, catalog, "EURUSD", quote.FormatMetaTrader5, ticks)
	importText(t, catalog, "GBPUSD", quote.FormatMetaTrader5, ticks)
	_, err := catalog.ReadQuotes(KindTest, "mt5", "eurusd", 0, make([]quote.Tick, 1))
	require.NoError(t, err)
	{
		_, err := catalog.RemoveProvider("bad", "mt5", false)
		require.ErrorIs(t, err, ErrInvalidName)
		_, err = catalog.RemoveProvider(KindTest, "a b", false)
		require.ErrorIs(t, err, ErrInvalidName)
		_, err = catalog.RemoveProvider(KindTest, "missing", false)
		require.ErrorIs(t, err, os.ErrNotExist)
	}
	{
		path, err := catalog.RemoveProvider(KindTest, "kept", true)
		require.NoError(t, err)
		require.Equal(t, filepath.Join(root, RemovedFolder, KindTest, "kept"), path)
		require.DirExists(t, path)
	}
	{
		path, err := catalog.RemoveProvider(KindTest, "MT5", false)
		require.NoError(t, err)
		require.Empty(t, path)
		require.NoDirExists(t, filepath.Join(root, KindTest, "mt5"))
		providers, err := catalog.Providers(KindTest)
		require.NoError(t, err)
		require.Empty(t, providers)
		_, err = catalog.ReadQuotes(KindTest, "mt5", "eurusd", 0, make([]quote.Tick, 1))
		require.ErrorIs(t, err, os.ErrNotExist)
	}
}

func TestRemoveSymbol_Files(t *testing.T) {
	root := t.TempDir()
	catalog := NewCatalog(root)
	defer catalog.Free()
	_, err := catalog.CreateProvider(KindTest, "mt5")
	require.NoError(t, err)
	for _, symbol := range []string{"EURUSD", "GBPUSD", "USDJPY"} {
		importText(t, catalog, symbol, quote.FormatMetaTrader5, ticks)
		_, err = catalog.ReadQuotes(KindTest, "mt5", symbol, 0, make([]quote.Tick, 1))
		require.NoError(t, err)
	}
	{
		_, err := catalog.RemoveSymbol("bad", "mt5", "eurusd", false)
		require.ErrorIs(t, err, ErrInvalidName)
		_, err = catalog.RemoveSymbol(KindTest, "mt5", "a b", false)
		require.ErrorIs(t, err, ErrInvalidName)
		_, err = catalog.RemoveSymbol(KindTest, "mt5", "missing", false)
		require.ErrorIs(t, err, os.ErrNotExist)
		file := filepath.Join(root, KindTest, "mt5", "file")
		require.NoError(t, os.WriteFile(file, nil, 0o644))
		_, err = catalog.RemoveSymbol(KindTest, "mt5", "file", false)
		require.ErrorIs(t, err, ErrInvalidName)
		require.NoError(t, os.Remove(file))
	}
	{
		path, err := catalog.RemoveSymbol(KindTest, "mt5", "EURUSD", false)
		require.NoError(t, err)
		require.Empty(t, path)
		require.NoDirExists(t, filepath.Join(root, KindTest, "mt5", "eurusd"))
		_, err = catalog.SymbolInfo(KindTest, "mt5", "eurusd")
		require.ErrorIs(t, err, os.ErrNotExist)
	}
	{
		kept := filepath.Join(root, RemovedFolder, KindTest, "mt5", "gbpusd")
		path, err := catalog.RemoveSymbol(KindTest, "mt5", "GBPUSD", true)
		require.NoError(t, err)
		require.Equal(t, kept, path)
		require.FileExists(t, filepath.Join(kept, "series.toml"))
		require.NoDirExists(t, filepath.Join(root, KindTest, "mt5", "gbpusd"))
		importText(t, catalog, "GBPUSD", quote.FormatMetaTrader5, ticks)
		path, err = catalog.RemoveSymbol(KindTest, "mt5", "gbpusd", true)
		require.NoError(t, err)
		require.Equal(t, kept+"-2", path)
		providers, err := catalog.Providers(KindTest)
		require.NoError(t, err)
		require.Equal(t, []Provider{{Name: "mt5", Symbols: []string{"usdjpy"}}}, providers)
	}
	{
		blocked := filepath.Join(root, RemovedFolder, KindTest, "mt5")
		require.NoError(t, os.RemoveAll(blocked))
		require.NoError(t, os.WriteFile(blocked, nil, 0o644))
		_, err := catalog.RemoveSymbol(KindTest, "mt5", "usdjpy", true)
		require.Error(t, err)
		require.DirExists(t, filepath.Join(root, KindTest, "mt5", "usdjpy"))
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
		database.Filters[string(quote.DataTicks)] = series.FilterNone
		catalog.Database().Filters[string(quote.DataCandles)] = series.FilterNone
		require.Equal(t, config.DefaultDatabase().Filters, catalog.Database().Filters)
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
	catalog.SetDictionary(dictionary)
	_, _, err = catalog.ImportSymbol(KindTest, "histdata", "AudJpy", "old.csv", metaTrader5(t),
		strings.NewReader(ticks))
	require.NoError(t, err)
	{
		plan, err := catalog.Scan(context.Background(), KindTest, "HISTDATA", root, factory,
			dictionary)
		require.NoError(t, err)
		require.Equal(t, "histdata", plan.Provider)
		require.Equal(t, []string{"AUDJPY"}, plan.Symbols)
		require.Equal(t, map[string][]string{"histdata": {"AUDJPY"}}, plan.Stored)
		require.Equal(t, 5, plan.Files)
		require.Equal(t, []SkippedFile{{Path: "readme.txt", Size: 5, Reason: "unknown file format"}},
			plan.Skipped)
		require.Len(t, plan.Groups, 3)
		audjpy := plan.Groups[0]
		require.Equal(t, "AUDJPY", audjpy.Symbol)
		require.Equal(t, "histdata", audjpy.Provider)
		require.Equal(t, "AUDJPY", audjpy.Target)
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
		plan, err := catalog.Scan(context.Background(), KindTest, "", root, factory, dictionary)
		require.NoError(t, err)
		require.Empty(t, plan.Provider)
		require.Empty(t, plan.Symbols)
		require.Equal(t, map[string][]string{"histdata": {"AUDJPY"}, "metatrader5": {}},
			plan.Stored)
		require.Len(t, plan.Groups, 3)
		require.Equal(t, "histdata", plan.Groups[0].Provider)
		require.True(t, plan.Groups[0].Exists)
		require.Equal(t, "metatrader5", plan.Groups[1].Provider)
		require.False(t, plan.Groups[1].Exists)
		require.Equal(t, "histdata", plan.Groups[2].Provider)
	}
	{
		_, err := catalog.Scan(context.Background(), KindTest, "missing", root, factory, dictionary)
		require.ErrorIs(t, err, os.ErrNotExist)
		_, err = catalog.Scan(context.Background(), "other", "", root, factory, dictionary)
		require.ErrorIs(t, err, ErrInvalidName)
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
		require.Equal(t, "Unknown1", guess.symbol)
		require.Empty(t, guess.category)
		guess = guessSymbol(dictionary, "", "x.csv")
		require.Empty(t, guess.symbol)
	}
}

func TestScan_Databases(t *testing.T) {
	root, variant := makeDatabaseRoot(t)
	catalog := NewCatalog(t.TempDir())
	defer catalog.Free()
	dictionary, err := symbols.Defaults()
	require.NoError(t, err)
	factory := providers.NewFactory()
	catalog.SetDictionary(dictionary)
	_, err = catalog.CreateProvider(KindTest, "mt5")
	require.NoError(t, err)
	_, err = catalog.CreateProvider(KindTest, "kibot")
	require.NoError(t, err)
	importText(t, catalog, "EURUSD", quote.FormatMetaTrader5, ticks)
	skipped := func(plan Plan) map[string]string {
		result := map[string]string{}
		for _, file := range plan.Skipped {
			result[file.Path] = file.Reason
		}
		return result
	}
	targets := func(plan Plan) []string {
		result := []string{}
		for _, group := range plan.Groups {
			require.Equal(t, DatabaseFormat, group.Format)
			require.Equal(t, DatabaseTitle, group.Title)
			paths := []string{}
			for _, file := range group.Files {
				paths = append(paths, file.Path)
			}
			result = append(result, fmt.Sprintf("%v/%v %v %v %v", group.Provider, group.Target,
				group.Data, group.Exists, strings.Join(paths, ",")))
		}
		return result
	}
	{
		plan, err := catalog.Scan(context.Background(), KindTest, "", root, factory, dictionary)
		require.NoError(t, err)
		require.Equal(t, 6, plan.Databases)
		require.Zero(t, plan.Files)
		require.Equal(t, []string{"mt5/EURUSD ticks true test/mt5/eurusd",
			"mt5/EURUSD.m5 candles false test/mt5/eurusd.m5",
			"mt5/" + variant + " ticks false test/mt5/" + strings.ToLower(variant)}, targets(plan))
		require.Equal(t, symbols.CategoryCurrency, plan.Groups[0].Category)
		require.Equal(t, "m5", plan.Groups[1].Timeframe)
		require.Equal(t, quote.Version(fmt.Sprintf("v%v", series.CurrentVersion)),
			plan.Groups[0].Version)
		require.Equal(t, map[string]string{"test/mt5/gbpusd": fmt.Sprintf("format %v, MetaBox "+
			"reads formats %v to %v", series.OldestVersion-1, series.OldestVersion,
			series.CurrentVersion),
			"test/odd/usdchf": "records of 12 bytes are neither ticks nor candles",
			"test/usdjpy":     "provider of the database is not known"}, skipped(plan))
	}
	{
		plan, err := catalog.Scan(context.Background(), KindTest, "Kibot", root, factory,
			dictionary)
		require.NoError(t, err)
		require.Equal(t, []string{"kibot/EURUSD ticks false test/mt5/eurusd",
			"kibot/EURUSD.m5 candles false test/mt5/eurusd.m5",
			"kibot/" + variant + " ticks false test/mt5/" + strings.ToLower(variant),
			"kibot/USDJPY ticks false test/usdjpy"}, targets(plan))
		require.Len(t, plan.Skipped, 2)
	}
	{
		plan, err := catalog.Scan(context.Background(), KindTest, "",
			filepath.Join(root, KindTest, "mt5", "eurusd.m5", series.ConfigName), factory, dictionary)
		require.NoError(t, err)
		require.Equal(t, 1, plan.Databases)
		require.Equal(t, []string{"mt5/EURUSD.m5 candles false eurusd.m5"}, targets(plan))
		require.Empty(t, plan.Skipped)
	}
	{
		plan, err := catalog.Scan(context.Background(), KindTest, "", catalog.Root(), factory,
			dictionary)
		require.NoError(t, err)
		require.Empty(t, plan.Groups)
		require.Equal(t, "it is a database of this data folder",
			skipped(plan)["test/mt5/eurusd"])
	}
	{
		folder := makeScanRoot(t)
		require.NoError(t, os.CopyFS(filepath.Join(folder, "base"),
			os.DirFS(filepath.Join(root, KindTest, "mt5"))))
		require.NoError(t, os.Rename(filepath.Join(folder, "base", strings.ToLower(variant)),
			filepath.Join(folder, "base", "copy")))
		plan, err := catalog.Scan(context.Background(), KindTest, "", folder, factory, dictionary)
		require.NoError(t, err)
		require.Equal(t, 5, plan.Files)
		require.Equal(t, 4, plan.Databases)
		require.Equal(t, []string{"base/gbpusd", "readme.txt"}, slices.Sorted(maps.Keys(skipped(plan))))
		require.Len(t, plan.Groups, 5)
		require.Equal(t, []string{"mt5/EURUSD ticks true base/copy,base/eurusd",
			"mt5/EURUSD.m5 candles false base/eurusd.m5"}, targets(Plan{Groups: []PlanGroup{
			plan.Groups[1], plan.Groups[3]}}))
		require.Equal(t, quote.FormatHistData, plan.Groups[0].Format)
		require.Equal(t, quote.FormatMetaTrader5, plan.Groups[2].Format)
	}
	{
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := catalog.Scan(ctx, KindTest, "", root, factory, dictionary)
		require.ErrorContains(t, err, "failed to find databases")
	}
}

func TestSpellSymbol_Timeframe(t *testing.T) {
	dictionary, err := symbols.Defaults()
	require.NoError(t, err)
	require.Equal(t, "EURUSD", SpellSymbol(dictionary, "eurusd"))
	require.Equal(t, "EURUSD.m1", SpellSymbol(dictionary, "eurusd.m1"))
	require.Equal(t, "XAUUSD.h4", SpellSymbol(dictionary, "XauUsd.H4"))
	require.Equal(t, "EURUSD@20261127", SpellSymbol(dictionary, "eurusd@20261127"))
	require.Equal(t, "EURUSD@20261127-2.m1", SpellSymbol(dictionary, "eurusd@20261127-2.m1"))
	require.Equal(t, "eurusd.m1", SpellSymbol(nil, "eurusd.m1"))
	require.Equal(t, "UNKNOWN1.m5", SpellSymbol(dictionary, "unknown1.m5"))
	require.Equal(t, "BRK.X", SpellSymbol(dictionary, "brk.x"))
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
			if step.Phase == series.BenchmarkPhaseFill {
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
		_, err := catalog.StartBenchmark(BenchmarkRequest{Database: database,
			DataSize: 64 << 20})
		require.NoError(t, err)
		_, err = catalog.CancelBenchmark()
		require.NoError(t, err)
		status := waitBenchmark(t, catalog)
		require.Equal(t, JobCancelled, status.State)
		require.Nil(t, status.Result)
	}
}

func TestStartDownload_Broken(t *testing.T) {
	root, folder := t.TempDir(), t.TempDir()
	catalog := NewCatalog(root)
	defer catalog.Free()
	source, downloads := makeStubSource(), filepath.Join(folder, "histdata")
	request := DownloadRequest{Kind: KindTest, Data: quote.DataTicks,
		Symbols: []string{"EURUSD"}, Folder: folder, Keep: true}
	names := []string{"STUB_EURUSD_ticks_201201.zip", "STUB_EURUSD_ticks_201202.zip",
		"STUB_EURUSD_ticks_201203.zip"}
	{
		require.NoError(t, os.MkdirAll(downloads, 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(downloads, names[0]+PartSuffix),
			[]byte("PK"), 0o644))
		require.NoError(t, os.WriteFile(filepath.Join(downloads, names[1]),
			[]byte("PK\x03\x04broken"), 0o644))
		source.reset("EURUSD", 201201, 201202, 201203)
		source.damaged = []string{names[2]}
		status := runDownload(t, catalog, source, request)
		require.Equal(t, JobDone, status.State)
		require.Equal(t, 1, status.Failed)
		require.Contains(t, status.Errors[0], names[2])
		require.Contains(t, status.Errors[0], "downloaded archive is broken")
		require.Equal(t, names, source.fetched)
		require.Equal(t, 2, status.Download.Fetched)
		require.Equal(t, names[:2], listArchives(t, folder))
		marks := readMarks(filepath.Join(root, KindTest, "histdata", "eurusd"))
		require.Len(t, marks.Archives, 2)
		require.Equal(t, names[0], marks.Archives[0].Archive)
		require.Equal(t, names[1], marks.Archives[1].Archive)
	}
	{
		source.reset("EURUSD", 201201, 201202, 201203)
		source.damaged = nil
		status := runDownload(t, catalog, source, request)
		require.Equal(t, JobDone, status.State)
		require.Zero(t, status.Failed)
		require.Equal(t, names[2:], source.fetched)
		require.Equal(t, 2, status.Download.Present)
		require.Equal(t, names, listArchives(t, folder))
		marks := readMarks(filepath.Join(root, KindTest, "histdata", "eurusd"))
		require.Len(t, marks.Archives, 3)
		info, err := catalog.SymbolInfo(KindTest, "histdata", "EURUSD")
		require.NoError(t, err)
		require.Equal(t, int64(6), info.Count)
	}
}

func TestStartDownload_Candles(t *testing.T) {
	catalog := NewCatalog(t.TempDir())
	defer catalog.Free()
	source, folder := makeStubSource(), t.TempDir()
	request := DownloadRequest{Kind: KindTest, Data: quote.DataCandles,
		Symbols: []string{"EURUSD"}, Folder: folder}
	{
		source.reset("EURUSD", 201200, 201301, 201302)
		status := runDownload(t, catalog, source, request)
		require.Equal(t, JobDone, status.State)
		require.Zero(t, status.Failed)
		require.Equal(t, int64(6), status.Candles)
		require.Equal(t, 3, status.Download.Fetched)
		require.Equal(t, []string{"EURUSD.m1"}, status.Symbols)
		info, err := catalog.SymbolInfo(KindTest, "histdata", "EURUSD.m1")
		require.NoError(t, err)
		require.Equal(t, int64(6), info.Count)
	}
	{
		source.reset("EURUSD", 201200, 201301, 201302, 201303)
		status := runDownload(t, catalog, source, request)
		require.Equal(t, JobDone, status.State)
		require.Equal(t, []string{"STUB_EURUSD_candles_201303.zip"}, source.fetched)
		require.Equal(t, 1, status.Download.Archives)
		require.Equal(t, 3, status.Download.Present)
		info, err := catalog.SymbolInfo(KindTest, "histdata", "EURUSD.m1")
		require.NoError(t, err)
		require.Equal(t, int64(8), info.Count)
	}
}

func TestStartDownload_Errors(t *testing.T) {
	catalog := NewCatalog(t.TempDir())
	defer catalog.Free()
	source, folder := makeStubSource(), t.TempDir()
	factory := providers.NewFactory()
	dictionary, err := symbols.Defaults()
	require.NoError(t, err)
	request := DownloadRequest{Kind: KindTest, Data: quote.DataTicks,
		Symbols: []string{"EURUSD"}, Folder: folder}
	{
		bad := request
		bad.Kind = "other"
		_, err := catalog.StartDownload(bad, source, factory, dictionary)
		require.ErrorIs(t, err, ErrInvalidName)
		bad = request
		bad.Data = quote.Data("other")
		_, err = catalog.StartDownload(bad, source, factory, dictionary)
		require.ErrorContains(t, err, "'HistData.com' has no 'other'")
		bad = request
		bad.Symbols = nil
		_, err = catalog.StartDownload(bad, source, factory, dictionary)
		require.ErrorContains(t, err, "no symbols to download")
		bad.Symbols = []string{"bad/name"}
		_, err = catalog.StartDownload(bad, source, factory, dictionary)
		require.ErrorIs(t, err, ErrInvalidName)
		bad = request
		bad.Folder = "relative"
		_, err = catalog.StartDownload(bad, source, factory, dictionary)
		require.ErrorContains(t, err, "path 'relative' is not absolute")
		bad = request
		bad.From = 12
		_, err = catalog.StartDownload(bad, source, factory, dictionary)
		require.ErrorContains(t, err, "unexpected first year (12)")
		bad = request
		bad.Threads = MaxDownloadThreads + 1
		_, err = catalog.StartDownload(bad, source, factory, dictionary)
		require.ErrorContains(t, err, "unexpected number of threads (17)")
		bad.Threads = -1
		_, err = catalog.StartDownload(bad, source, factory, dictionary)
		require.ErrorContains(t, err, "unexpected number of threads (-1)")
		bad = request
		bad.Retries = MaxDownloadRetries + 1
		_, err = catalog.StartDownload(bad, source, factory, dictionary)
		require.ErrorContains(t, err, "unexpected number of retries (11)")
		bad.Retries = -1
		_, err = catalog.StartDownload(bad, source, factory, dictionary)
		require.ErrorContains(t, err, "unexpected number of retries (-1)")
	}
	{
		source.reset("EURUSD", 201201)
		bad := request
		bad.Symbols = []string{"GBPUSD", "EURUSD"}
		status := runDownload(t, catalog, source, bad)
		require.Equal(t, JobDone, status.State)
		require.Equal(t, 1, status.Failed)
		require.Len(t, status.Errors, 1)
		require.Contains(t, status.Errors[0], "symbol 'GBPUSD' is not listed")
		require.Equal(t, int64(2), status.Ticks)
	}
	{
		source.reset("GBPUSD", 201201, 201202, 201203, 201204)
		source.broken = true
		bad := request
		bad.Symbols = []string{"GBPUSD"}
		status := runDownload(t, catalog, source, bad)
		require.Equal(t, JobDone, status.State)
		require.Equal(t, 4, status.Failed)
		require.Equal(t, 4, status.Download.Finished)
		require.Contains(t, status.Errors[0], "STUB_GBPUSD_ticks_201201.zip")
		require.Contains(t, status.Errors[0], "site is down")
		bad.StopOnError = true
		status = runDownload(t, catalog, source, bad)
		require.Equal(t, JobFailed, status.State)
		require.Equal(t, 1, status.Failed)
		require.Contains(t, status.Error, "download stopped on error")
		require.Contains(t, status.Error, "site is down")
		require.Empty(t, listArchives(t, folder))
	}
	{
		blocked := filepath.Join(t.TempDir(), "file")
		require.NoError(t, os.WriteFile(blocked, nil, 0o644))
		bad := request
		bad.Folder = blocked
		status := runDownload(t, catalog, source, bad)
		require.Equal(t, JobFailed, status.State)
		require.Contains(t, status.Error, "failed to create folder")
	}
}

func TestStartDownload_Listing(t *testing.T) {
	root, folder := t.TempDir(), t.TempDir()
	catalog := NewCatalog(root)
	defer catalog.Free()
	source := makeStubSource()
	request := DownloadRequest{Kind: KindTest, Data: quote.DataTicks,
		Symbols: []string{"GBPUSD", "EURUSD"}, Folder: folder, Threads: 2}
	{
		source.reset("EURUSD", 201201, 201202, 201203)
		source.reset("GBPUSD", 201201, 201202)
		source.lists = map[string]time.Duration{"GBPUSD": time.Second}
		status := startDownload(t, catalog, source, request)
		status = watchJob(t, catalog, status.ID, func(status JobStatus) bool {
			return status.Download.Finished == 3 && status.Download.Stage == StageListing
		})
		require.Equal(t, "GBPUSD", status.Download.Listing)
		require.Equal(t, 3, status.Download.Archives)
		require.Equal(t, int64(6), status.Ticks)
		status = waitJob(t, catalog, status.ID)
		require.Equal(t, JobDone, status.State)
		require.Zero(t, status.Failed)
		require.Empty(t, status.Download.Listing)
		require.Empty(t, status.Download.Stage)
		require.Equal(t, 5, status.Download.Archives)
		require.Equal(t, 5, status.Download.Fetched)
		require.Equal(t, int64(10), status.Ticks)
	}
	{
		source.reset("EURUSD", 201301, 201302, 201303)
		source.reset("GBPUSD", 201301)
		source.lists = nil
		stream := &streamSource{stubSource: source, pace: 300 * time.Millisecond}
		status := startDownload(t, catalog, stream, request)
		status = watchJob(t, catalog, status.ID, func(status JobStatus) bool {
			return status.Download.Finished == 1
		})
		require.Equal(t, "EURUSD", status.Download.Listing)
		require.Less(t, status.Download.Archives, 3)
		status = waitJob(t, catalog, status.ID)
		require.Equal(t, JobDone, status.State)
		require.Zero(t, status.Failed)
		require.Equal(t, 4, status.Download.Fetched)
		require.Equal(t, int64(8), status.Ticks)
		info, err := catalog.SymbolInfo(KindTest, "histdata", "EURUSD")
		require.NoError(t, err)
		require.Equal(t, int64(12), info.Count)
		source.reset("EURUSD", 201201, 201301, 201302, 201303, 201304)
		source.reset("GBPUSD", 201301)
		stream.pace = 0
		status = runDownload(t, catalog, stream, request)
		require.Equal(t, JobDone, status.State)
		require.Equal(t, []string{"STUB_EURUSD_ticks_201304.zip"}, source.fetched)
		require.Equal(t, 5, status.Download.Present)
		info, err = catalog.SymbolInfo(KindTest, "histdata", "EURUSD")
		require.NoError(t, err)
		require.Equal(t, int64(14), info.Count)
	}
	{
		source.reset("EURUSD", 201403, 201401, 201402)
		source.reset("GBPUSD", 201401)
		stream := &streamSource{stubSource: source}
		status := runDownload(t, catalog, stream, request)
		require.Equal(t, JobDone, status.State)
		require.Equal(t, 1, status.Failed)
		require.Contains(t, status.Errors[0], "STUB_EURUSD_ticks_201401.zip")
		require.Contains(t, status.Errors[0], "breaks the order of dates")
		require.Equal(t, []string{"STUB_EURUSD_ticks_201403.zip", "STUB_GBPUSD_ticks_201401.zip"},
			source.fetched)
		require.Equal(t, 2, status.Download.Fetched)
	}
	{
		source.reset("EURUSD", 201501)
		source.lists = map[string]time.Duration{"EURUSD": time.Minute}
		status := startDownload(t, catalog, source, request)
		watchJob(t, catalog, status.ID, func(status JobStatus) bool {
			return status.Download.Listing == "EURUSD"
		})
		_, err := catalog.CancelJob(status.ID)
		require.NoError(t, err)
		status = waitJob(t, catalog, status.ID)
		require.Equal(t, JobCancelled, status.State)
		require.Zero(t, status.Failed)
		require.Empty(t, status.Download.Listing)
		require.Empty(t, source.fetched)
	}
}

func TestStartDownload_Partial(t *testing.T) {
	root, folder := t.TempDir(), t.TempDir()
	catalog := NewCatalog(root)
	defer catalog.Free()
	source := makeStubSource()
	request := DownloadRequest{Kind: KindTest, Data: quote.DataTicks,
		Symbols: []string{"EURUSD"}, Folder: folder, Keep: true}
	names := []string{"STUB_EURUSD_ticks_201201.zip", "STUB_EURUSD_ticks_201202.zip",
		"STUB_EURUSD_ticks_201203.zip"}
	count := func() int64 {
		info, err := catalog.SymbolInfo(KindTest, "histdata", "EURUSD")
		require.NoError(t, err)
		return info.Count
	}
	{
		source.reset("EURUSD", 201201, 201202)
		source.partial = names[1:2]
		status := runDownload(t, catalog, source, request)
		require.Equal(t, JobDone, status.State)
		require.Equal(t, names[:2], source.fetched)
		require.Equal(t, int64(3), count())
		marks := readMarks(filepath.Join(root, KindTest, "histdata", "eurusd"))
		require.Len(t, marks.Archives, 2)
		require.Equal(t, time.Date(2012, 2, 16, 5, 0, 0, 0, time.UTC), marks.Archives[1].Made)
		require.True(t, marks.Archives[1].Downloaded.After(marks.Archives[1].To))
	}
	{
		source.reset("EURUSD", 201201, 201202)
		status := runDownload(t, catalog, source, request)
		require.Equal(t, JobDone, status.State)
		require.Equal(t, names[1:2], source.fetched)
		require.Equal(t, 1, status.Download.Present)
		require.Equal(t, 1, status.Download.Fetched)
		require.Zero(t, status.Download.Reused)
		require.Equal(t, int64(3), count())
	}
	{
		source.reset("EURUSD", 201201, 201202, 201203)
		source.partial = nil
		status := runDownload(t, catalog, source, request)
		require.Equal(t, JobDone, status.State)
		require.Equal(t, names[1:], source.fetched)
		require.Equal(t, int64(6), count())
	}
	{
		source.reset("EURUSD", 201201, 201202, 201203)
		status := runDownload(t, catalog, source, request)
		require.Equal(t, JobDone, status.State)
		require.Empty(t, source.fetched)
		require.Equal(t, 3, status.Download.Present)
		require.Equal(t, names, listArchives(t, folder))
		require.NoError(t, os.WriteFile(filepath.Join(root, KindTest, "histdata", "eurusd",
			DownloadsName), []byte("archives = []"), 0o644))
		status = runDownload(t, catalog, source, request)
		require.Empty(t, source.fetched)
		require.Equal(t, 1, status.Download.Reused)
		require.Zero(t, status.Download.Fetched)
	}
}

func TestStartDownload_Queue(t *testing.T) {
	root, folder := t.TempDir(), t.TempDir()
	catalog := NewCatalog(root)
	defer catalog.Free()
	source := makeStubSource()
	source.reset("EURUSD", 201201, 201202, 201203, 201204, 201205, 201206, 201207, 201208)
	first := "STUB_EURUSD_ticks_201201.zip"
	source.delays = map[string]time.Duration{first: 500 * time.Millisecond}
	dictionary, err := symbols.Defaults()
	require.NoError(t, err)
	catalog.SetDictionary(dictionary)
	request := DownloadRequest{Kind: KindTest, Data: quote.DataTicks, Symbols: []string{"EURUSD"},
		Folder: folder, Threads: 2}
	status, err := catalog.StartDownload(request, source, providers.NewFactory(), dictionary)
	require.NoError(t, err)
	require.Equal(t, 2, status.Download.Slots)
	require.Eventually(t, func() bool {
		status, err = catalog.JobStatus(status.ID)
		require.NoError(t, err)
		return status.Download.Queued == 3
	}, 10*time.Second, time.Millisecond)
	time.Sleep(100 * time.Millisecond)
	status, err = catalog.JobStatus(status.ID)
	require.NoError(t, err)
	require.Equal(t, 3, status.Download.Queued)
	require.Len(t, status.Download.Active, 2)
	require.Equal(t, first, status.Download.Active[0].Archive)
	require.Equal(t, FileLoading, status.Download.Active[0].State)
	require.Equal(t, "STUB_EURUSD_ticks_201204.zip", status.Download.Active[1].Archive)
	require.Equal(t, FileQueued, status.Download.Active[1].State)
	status = waitJob(t, catalog, status.ID)
	require.Equal(t, JobDone, status.State)
	require.Equal(t, 8, status.Download.Fetched)
	require.Empty(t, status.Download.Active)
	require.Zero(t, status.Download.Queued)
	require.LessOrEqual(t, source.peak, 2)
}

func TestStartDownload_Threads(t *testing.T) {
	root, folder := t.TempDir(), t.TempDir()
	catalog := NewCatalog(root)
	defer catalog.Free()
	source := makeStubSource()
	request := DownloadRequest{Kind: KindTest, Data: quote.DataTicks,
		Symbols: []string{"GBPUSD", "EURUSD"}, Folder: folder, Threads: 4}
	name := func(symbol string, period int) string {
		return fmt.Sprintf("STUB_%v_ticks_%v.zip", symbol, period)
	}
	count := func(symbol string) int64 {
		info, err := catalog.SymbolInfo(KindTest, "histdata", symbol)
		require.NoError(t, err)
		return info.Count
	}
	{
		source.reset("EURUSD", 201203, 201201, 201202)
		source.reset("GBPUSD", 201201, 201202)
		source.delays = map[string]time.Duration{name("EURUSD", 201201): 300 * time.Millisecond,
			name("EURUSD", 201202): 200 * time.Millisecond}
		dictionary, err := symbols.Defaults()
		require.NoError(t, err)
		status, err := catalog.StartDownload(request, source, providers.NewFactory(), dictionary)
		require.NoError(t, err)
		require.Eventually(t, func() bool {
			status, err := catalog.JobStatus(status.ID)
			require.NoError(t, err)
			return len(status.Download.Active) >= 2
		}, 10*time.Second, time.Millisecond)
		status, err = catalog.JobStatus(status.ID)
		require.NoError(t, err)
		require.Equal(t, "EURUSD", status.Download.Active[0].Symbol)
		require.Equal(t, name("EURUSD", 201201), status.Download.Active[0].Archive)
		require.Equal(t, FileLoading, status.Download.Active[0].State)
		require.Equal(t, 4, status.Download.Slots)
		status = waitJob(t, catalog, status.ID)
		require.Equal(t, JobDone, status.State)
		require.Zero(t, status.Failed)
		require.Equal(t, int64(10), status.Ticks)
		require.Equal(t, 5, status.Download.Fetched)
		require.Equal(t, 4, status.Download.Threads)
		require.Empty(t, status.Download.Active)
		require.Positive(t, status.Download.Received)
		require.Positive(t, status.Download.Speed)
		require.Greater(t, source.peak, 1)
		require.LessOrEqual(t, source.peak, 4)
		require.Equal(t, int64(6), count("EURUSD"))
		require.Equal(t, int64(4), count("GBPUSD"))
		require.Empty(t, listArchives(t, folder))
		marks := readMarks(filepath.Join(root, KindTest, "histdata", "eurusd"))
		require.Len(t, marks.Archives, 3)
	}
	{
		source.reset("EURUSD", 201303, 201301, 201302)
		source.reset("GBPUSD", 201301, 201302)
		source.garbled = []string{name("EURUSD", 201301), name("EURUSD", 201302),
			name("EURUSD", 201303), name("GBPUSD", 201301), name("GBPUSD", 201302)}
		source.delays = map[string]time.Duration{name("GBPUSD", 201301): 150 * time.Millisecond,
			name("EURUSD", 201301): 100 * time.Millisecond}
		status := runDownload(t, catalog, source, request)
		require.Equal(t, JobDone, status.State)
		require.Len(t, status.Ignored, 5)
		for index, period := range []string{"EURUSD_T_201301", "EURUSD_T_201302",
			"EURUSD_T_201303", "GBPUSD_T_201301", "GBPUSD_T_201302"} {
			require.Contains(t, status.Ignored[index], period)
		}
		source.garbled = nil
	}
	{
		source.reset("EURUSD", 201401, 201402, 201403, 201404, 201405, 201406)
		source.failing = []string{name("EURUSD", 201401), name("EURUSD", 201402),
			name("EURUSD", 201403)}
		source.delays = map[string]time.Duration{name("EURUSD", 201401): 100 * time.Millisecond,
			name("EURUSD", 201402): 100 * time.Millisecond, name("EURUSD", 201403): 100 *
				time.Millisecond}
		source.flaky = map[string]int{name("EURUSD", 201404): 2}
		request.Symbols, request.Retries = []string{"EURUSD"}, 2
		status := runDownload(t, catalog, source, request)
		require.Equal(t, JobDone, status.State)
		require.Equal(t, 3, status.Failed)
		require.Equal(t, 2, status.Download.Retries)
		require.Len(t, source.fetched, 3*3+3+2)
		require.Empty(t, status.Download.Active)
		require.Empty(t, listArchives(t, folder))
		require.Equal(t, int64(12), count("EURUSD"))
	}
}

func TestStartDownload_Ticks(t *testing.T) {
	root, folder := t.TempDir(), t.TempDir()
	catalog := NewCatalog(root)
	defer catalog.Free()
	source := makeStubSource()
	request := DownloadRequest{Kind: KindTest, Data: quote.DataTicks,
		Symbols: []string{"eurusd"}, Folder: folder}
	count := func() int64 {
		info, err := catalog.SymbolInfo(KindTest, "histdata", "EURUSD")
		require.NoError(t, err)
		return info.Count
	}
	{
		source.reset("EURUSD", 201201, 201202, 201203)
		status := runDownload(t, catalog, source, request)
		require.Equal(t, JobDone, status.State)
		require.Zero(t, status.Failed)
		require.Empty(t, status.Ignored)
		require.Equal(t, "histdata", status.Provider)
		require.Equal(t, []string{"histdata"}, status.Providers)
		require.Equal(t, []string{"EURUSD"}, status.Symbols)
		require.Equal(t, int64(6), status.Ticks)
		require.Equal(t, 3, status.Files)
		download := *status.Download
		require.Equal(t, filepath.Join(folder, "histdata"), download.Folder)
		require.Equal(t, 3, download.Archives)
		require.Equal(t, 3, download.Finished)
		require.Equal(t, 3, download.Fetched)
		require.Zero(t, download.Reused)
		require.Zero(t, download.Present)
		require.Positive(t, download.Received)
		require.Empty(t, download.Stage)
		require.Equal(t, int64(6), count())
		require.Empty(t, listArchives(t, folder))
	}
	{
		source.reset("EURUSD", 201201, 201202, 201203, 201204)
		request.Keep = true
		status := runDownload(t, catalog, source, request)
		require.Equal(t, JobDone, status.State)
		require.Equal(t, []string{"STUB_EURUSD_ticks_201204.zip"}, source.fetched)
		require.Equal(t, 1, status.Download.Archives)
		require.Equal(t, 3, status.Download.Present)
		require.True(t, status.Download.Keep)
		require.Equal(t, int64(2), status.Ticks)
		require.Equal(t, int64(8), count())
		require.Equal(t, source.fetched, listArchives(t, folder))
	}
	{
		source.reset("EURUSD", 201201, 201202, 201203, 201204)
		status := runDownload(t, catalog, source, request)
		require.Equal(t, JobDone, status.State)
		require.Empty(t, source.fetched)
		require.Zero(t, status.Download.Archives)
		require.Equal(t, 4, status.Download.Present)
		require.Equal(t, int64(8), count())
		marks := readMarks(filepath.Join(root, KindTest, "histdata", "eurusd"))
		require.Len(t, marks.Archives, 4)
		mark := marks.Archives[3]
		require.Equal(t, "histdata", mark.Source)
		require.Equal(t, "STUB_EURUSD_ticks_201204.zip", mark.Archive)
		require.Equal(t, time.Date(2012, 4, 1, 5, 0, 0, 0, time.UTC), mark.From)
		require.Equal(t, time.Date(2012, 5, 1, 5, 0, 0, 0, time.UTC), mark.To)
		require.Equal(t, int64(2), mark.Records)
	}
	{
		_, err := catalog.RemoveSymbol(KindTest, "histdata", "EURUSD", false)
		require.NoError(t, err)
		source.reset("EURUSD", 201201, 201202, 201203, 201204)
		request.Keep = false
		status := runDownload(t, catalog, source, request)
		require.Equal(t, JobDone, status.State)
		require.Equal(t, []string{"STUB_EURUSD_ticks_201201.zip", "STUB_EURUSD_ticks_201202.zip",
			"STUB_EURUSD_ticks_201203.zip"}, source.fetched)
		require.Equal(t, 4, status.Download.Archives)
		require.Equal(t, 3, status.Download.Fetched)
		require.Equal(t, 1, status.Download.Reused)
		require.Equal(t, int64(8), count())
		require.Equal(t, []string{"STUB_EURUSD_ticks_201204.zip"}, listArchives(t, folder))
	}
	{
		source.reset("EURUSD", 201201, 201202, 201203, 201204, 201301)
		request.From = 2014
		status := runDownload(t, catalog, source, request)
		require.Equal(t, JobDone, status.State)
		require.Zero(t, status.Download.Archives)
		require.Empty(t, source.fetched)
		request.From = 2013
		status = runDownload(t, catalog, source, request)
		require.Equal(t, []string{"STUB_EURUSD_ticks_201301.zip"}, source.fetched)
		require.Equal(t, int64(10), count())
	}
	{
		source.reset("EURUSD", 201301, 201302, 201303)
		source.absent = []string{"STUB_EURUSD_ticks_201302.zip", "STUB_EURUSD_ticks_201303.zip"}
		status := runDownload(t, catalog, source, request)
		require.Equal(t, JobDone, status.State)
		require.Zero(t, status.Failed)
		require.Equal(t, 2, status.Download.Archives)
		require.Equal(t, 2, status.Download.Finished)
		require.Zero(t, status.Download.Fetched)
		require.Equal(t, 1, status.Download.Present)
		require.Equal(t, 2, status.Download.Missing)
		require.Len(t, source.fetched, 2)
		data, err := os.ReadFile(filepath.Join(folder, "histdata", MissingName))
		require.NoError(t, err)
		require.Equal(t, "STUB_EURUSD_ticks_201302.zip\nSTUB_EURUSD_ticks_201303.zip\n", string(data))
		source.reset("EURUSD", 201301, 201302, 201303)
		status = runDownload(t, catalog, source, request)
		require.Empty(t, source.fetched)
		require.Zero(t, status.Download.Archives)
		require.Equal(t, 2, status.Download.Missing)
		require.Equal(t, int64(10), count())
		period := time.Now().Year()*100 + int(time.Now().Month())
		source.reset("EURUSD", period)
		source.absent = []string{fmt.Sprintf("STUB_EURUSD_ticks_%v.zip", period)}
		request.From = time.Now().Year()
		status = runDownload(t, catalog, source, request)
		require.Equal(t, 1, status.Download.Missing)
		data, err = os.ReadFile(filepath.Join(folder, "histdata", MissingName))
		require.NoError(t, err)
		require.Len(t, strings.Fields(string(data)), 2)
		require.NoError(t, os.Remove(filepath.Join(folder, "histdata", MissingName)))
	}
	{
		ageDatabase(t, filepath.Join(root, KindTest, "histdata", "eurusd"))
		catalog.Free()
		source.reset("EURUSD", 201301)
		request.From = 0
		status := runDownload(t, catalog, source, request)
		require.Equal(t, JobDone, status.State)
		require.Len(t, status.Replaced, 1)
		require.Equal(t, int64(2), count())
	}
}

func TestStartImport_Auto(t *testing.T) {
	root := makeScanRoot(t)
	catalog := NewCatalog(t.TempDir())
	defer catalog.Free()
	factory := providers.NewFactory()
	dictionary, err := symbols.Defaults()
	require.NoError(t, err)
	catalog.SetDictionary(dictionary)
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
		require.Equal(t, []string{"AUDJPY", "EURUSD", "XAUGBP"}, status.Symbols)
		require.Equal(t, []string{"readme.txt: unknown file format",
			"unknown.csv: symbol is not recognized"}, status.Ignored)
		require.Equal(t, int64(10), status.Ticks)
	}
	{
		_, err := catalog.StartImport(ImportRequest{Kind: KindTest, Provider: "auto", Root: root,
			Auto: true, Groups: []ImportGroup{{Symbol: "x"}}}, factory, dictionary)
		require.ErrorIs(t, err, ErrInvalidName)
		_, err = catalog.StartImport(ImportRequest{Kind: "other", Root: root, Auto: true},
			factory, dictionary)
		require.ErrorIs(t, err, ErrInvalidName)
	}
	{
		status, err := catalog.StartImport(ImportRequest{Kind: KindTest, Root: root, Auto: true},
			factory, dictionary)
		require.NoError(t, err)
		require.Empty(t, status.Provider)
		status = waitJob(t, catalog, status.ID)
		require.Equal(t, JobDone, status.State)
		require.Zero(t, status.Failed)
		require.Equal(t, []string{"histdata", "metatrader5"}, status.Providers)
		require.Equal(t, []string{"AUDJPY", "EURUSD", "XAUGBP"}, status.Symbols)
		providers, err := catalog.Providers(KindTest)
		require.NoError(t, err)
		require.Equal(t, []Provider{{Name: "auto", Symbols: []string{"AUDJPY", "EURUSD", "XAUGBP"}},
			{Name: "histdata", Symbols: []string{"AUDJPY", "XAUGBP"}},
			{Name: "metatrader5", Symbols: []string{"EURUSD"}}}, providers)
	}
	{
		stamp := time.Now().Format(VariantFormat)
		status, err := catalog.StartImport(ImportRequest{Kind: KindTest, Provider: "auto",
			Root: root, Auto: true, Separate: true}, factory, dictionary)
		require.NoError(t, err)
		status = waitJob(t, catalog, status.ID)
		require.Equal(t, JobDone, status.State)
		require.Zero(t, status.Failed)
		require.Equal(t, []string{"AUDJPY@" + stamp, "EURUSD@" + stamp, "XAUGBP@" + stamp},
			status.Symbols)
		count, err := catalog.ReadQuotes(KindTest, "auto", "audjpy@"+stamp, 0,
			make([]quote.Tick, 10))
		require.NoError(t, err)
		require.Equal(t, 4, count)
		count, err = catalog.ReadQuotes(KindTest, "auto", "AUDJPY", 0, make([]quote.Tick, 10))
		require.NoError(t, err)
		require.Equal(t, 4, count)
	}
	{
		status, err := catalog.StartImport(ImportRequest{Kind: KindTest, Root: root,
			Groups: []ImportGroup{{Provider: "Kibot", Symbol: "eurusd",
				Format: quote.FormatMetaTrader5, Files: []string{"eurusd/ticks.csv"}},
				{Symbol: "gbpusd", Format: quote.FormatMetaTrader5,
					Files: []string{"unknown.csv"}}}}, factory, dictionary)
		require.NoError(t, err)
		status = waitJob(t, catalog, status.ID)
		require.Equal(t, JobDone, status.State)
		require.Equal(t, []string{"kibot", "metatrader5"}, status.Providers)
		require.Equal(t, []string{"EURUSD", "GBPUSD"}, status.Symbols)
		require.DirExists(t, filepath.Join(catalog.Root(), KindTest, "kibot", "eurusd"))
		require.DirExists(t, filepath.Join(catalog.Root(), KindTest, "metatrader5", "gbpusd"))
		_, err = catalog.StartImport(ImportRequest{Kind: KindTest, Root: root,
			Groups: []ImportGroup{{Provider: "a/b", Symbol: "eurusd",
				Format: quote.FormatMetaTrader5, Files: []string{"eurusd/ticks.csv"}}}}, factory,
			dictionary)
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
	catalog.SetDictionary(dictionary)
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
		require.Equal(t, map[string]string{"EURUSD.m5": "candles m5", "EURUSD.m1": "candles m1",
			"": "candles ", "EURUSD": "ticks "}, targets)
	}
	{
		status, err := catalog.StartImport(ImportRequest{Kind: KindTest, Provider: "mixed",
			Root: root, Auto: true}, factory, dictionary)
		require.NoError(t, err)
		status = waitJob(t, catalog, status.ID)
		require.Equal(t, JobDone, status.State)
		require.Equal(t, 4, status.Files)
		require.Equal(t, 1, status.Failed)
		require.ElementsMatch(t, []string{"EURUSD.m1", "EURUSD.m5", "EURUSD"}, status.Symbols)
		require.Equal(t, int64(5), status.Candles)
		require.Equal(t, int64(4), status.Ticks)
		require.Len(t, status.Errors, 1)
		require.Contains(t, status.Errors[0], "DAT_ASCII_GBPUSD_M1_2024.csv")
		require.Empty(t, status.Active)
		entries := map[string]JobEntry{}
		for _, entry := range status.Entries {
			require.Equal(t, "mixed", entry.Provider)
			require.NotEmpty(t, entry.Title)
			entries[entry.Symbol] = JobEntry{Format: entry.Format, Data: entry.Data,
				Files: entry.Files, Failed: entry.Failed, Records: entry.Records}
		}
		require.Equal(t, map[string]JobEntry{
			"EURUSD.m5": {Format: quote.FormatMetaTrader5Bars, Data: quote.DataCandles, Files: 1,
				Records: 3},
			"EURUSD.m1": {Format: quote.FormatHistDataBars, Data: quote.DataCandles, Files: 1,
				Records: 2},
			"GBPUSD": {Format: quote.FormatHistDataBars, Data: quote.DataCandles, Files: 1,
				Failed: 1},
			"EURUSD": {Format: quote.FormatMetaTrader5, Data: quote.DataTicks, Files: 1,
				Records: 4}}, entries)
		opened, freeFunc, err := series.New(filepath.Join(catalog.Root(), KindTest, "mixed",
			"eurusd.m5"), series.ModeReadOnly, series.Config{})
		defer freeFunc()
		require.NoError(t, err)
		require.Equal(t, "mixed", opened.Config().Provider)
		require.Equal(t, "EURUSD", opened.Config().Symbol)
		freeFunc()
	}
	{
		status, err := catalog.StartImport(ImportRequest{Kind: KindTest, Provider: "mixed",
			Root: root, Groups: []ImportGroup{{Symbol: "EURUSD",
				Format: quote.FormatHistDataBars, Files: []string{"DAT_ASCII_EURUSD_M1_2024.csv"}}}},
			factory, dictionary)
		require.NoError(t, err)
		status = waitJob(t, catalog, status.ID)
		require.Equal(t, JobDone, status.State)
		require.Equal(t, []string{"EURUSD.m1"}, status.Symbols)
		info, err := catalog.SymbolInfo(KindTest, "mixed", "eurusd.m1")
		require.NoError(t, err)
		require.Equal(t, "m1", info.Timeframe)
	}
}

func TestStartImport_Databases(t *testing.T) {
	root, variant := makeDatabaseRoot(t)
	source := NewCatalog(root)
	expected, rates := make([]quote.Tick, 10), make([]quote.MqlRate, 10)
	count, err := source.ReadQuotes(KindTest, "mt5", "eurusd", 0, expected)
	require.NoError(t, err)
	expected = expected[:count]
	count, err = source.ReadRates(KindTest, "mt5", "eurusd.m5", 0, rates)
	require.NoError(t, err)
	rates = rates[:count]
	source.Free()
	catalog := NewCatalog(t.TempDir())
	defer catalog.Free()
	factory := providers.NewFactory()
	dictionary, err := symbols.Defaults()
	require.NoError(t, err)
	catalog.SetDictionary(dictionary)
	_, err = catalog.CreateProvider(KindTest, "single")
	require.NoError(t, err)
	stamp := time.Now().Format(VariantFormat)
	run := func(request ImportRequest) JobStatus {
		request.Kind = KindTest
		status, err := catalog.StartImport(request, factory, dictionary)
		require.NoError(t, err)
		status = waitJob(t, catalog, status.ID)
		require.Equal(t, JobDone, status.State)
		return status
	}
	{
		for range 2 {
			status := run(ImportRequest{Root: root, Auto: true})
			require.Equal(t, 6, status.Files)
			require.Equal(t, 3, status.Skipped)
			require.Zero(t, status.Failed)
			require.Equal(t, []string{"mt5"}, status.Providers)
			require.Equal(t, []string{"EURUSD", "EURUSD.m5", variant}, status.Symbols)
			require.Equal(t, int64(8), status.Ticks)
			require.Equal(t, int64(3), status.Candles)
			require.Equal(t, []string{fmt.Sprintf("test/mt5/gbpusd: format %v, MetaBox reads "+
				"formats %v to %v", series.OldestVersion-1, series.OldestVersion,
				series.CurrentVersion),
				"test/odd/usdchf: records of 12 bytes are neither ticks nor candles",
				"test/usdjpy: provider of the database is not known"}, status.Ignored)
			require.Equal(t, JobEntry{Provider: "mt5", Symbol: "EURUSD.m5", Format: DatabaseFormat,
				Title: DatabaseTitle, Data: quote.DataCandles, Files: 1, Records: 3},
				status.Entries[1])
		}
		ticks, candles := make([]quote.Tick, 10), make([]quote.MqlRate, 10)
		count, err := catalog.ReadQuotes(KindTest, "mt5", "EURUSD", 0, ticks)
		require.NoError(t, err)
		require.Equal(t, expected, ticks[:count])
		count, err = catalog.ReadRates(KindTest, "mt5", "EURUSD.m5", 0, candles)
		require.NoError(t, err)
		require.Equal(t, rates, candles[:count])
		require.NoDirExists(t, filepath.Join(catalog.Root(), KindTest, "usdjpy"))
		require.NoFileExists(t, filepath.Join(root, KindTest, "mt5", "eurusd", "series.lock"))
	}
	{
		status := run(ImportRequest{Root: root, Auto: true, Separate: true})
		require.Zero(t, status.Failed)
		require.Equal(t, []string{"EURUSD@" + stamp + "-2", "EURUSD@" + stamp + ".m5",
			"EURUSD@" + stamp + "-3"}, status.Symbols)
	}
	{
		status := run(ImportRequest{Root: root, Groups: []ImportGroup{{Provider: "Kibot",
			Symbol: "gbpusd", Format: DatabaseFormat, Files: []string{"test/mt5/eurusd"}},
			{Provider: "mt5", Symbol: "EURUSD", Format: DatabaseFormat,
				Files: []string{"test/mt5/" + strings.ToLower(variant)}},
			{Provider: "kibot", Symbol: "audusd", Format: DatabaseFormat,
				Files: []string{"test/mt5/eurusd.m5"}}}})
		require.Equal(t, 3, status.Files)
		require.Zero(t, status.Failed)
		require.Equal(t, []string{"kibot", "mt5"}, status.Providers)
		require.Equal(t, []string{"AUDUSD.m5", "EURUSD", "GBPUSD"}, status.Symbols)
		count, err := catalog.ReadQuotes(KindTest, "mt5", "EURUSD", 0, make([]quote.Tick, 20))
		require.NoError(t, err)
		require.Equal(t, 8, count)
		opened, freeFunc, err := series.New(filepath.Join(catalog.Root(), KindTest, "kibot",
			"gbpusd"), series.ModeReadOnly, series.Config{})
		defer freeFunc()
		require.NoError(t, err)
		require.Equal(t, "kibot", opened.Config().Provider)
		require.Equal(t, "GBPUSD", opened.Config().Symbol)
		freeFunc()
	}
	{
		status := run(ImportRequest{Provider: "single", Root: root, Auto: true})
		require.Equal(t, 1, status.Failed)
		require.Equal(t, []string{"single"}, status.Providers)
		require.Len(t, status.Errors, 1)
		require.Contains(t, status.Errors[0], "database has no records")
		status = run(ImportRequest{Provider: "single", Root: filepath.Join(root, KindTest, "mt5",
			"eurusd.m5", series.ConfigName), Auto: true})
		require.Equal(t, 1, status.Files)
		require.Equal(t, []string{"EURUSD.m5"}, status.Symbols)
		require.Equal(t, int64(3), status.Candles)
	}
}

func TestStartImport_Groups(t *testing.T) {
	root := makeScanRoot(t)
	catalog := NewCatalog(t.TempDir())
	defer catalog.Free()
	factory := providers.NewFactory()
	dictionary, err := symbols.Defaults()
	require.NoError(t, err)
	catalog.SetDictionary(dictionary)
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
		require.Equal(t, []string{"AUDJPY", "XAUGBP"}, status.Symbols)
		require.Equal(t, []string{"histdata"}, status.Providers)
		require.Len(t, status.Errors, 1)
		require.Contains(t, status.Errors[0], "eurusd/ticks.csv")
		require.Equal(t, int64(70*3+len(ticks)), status.Bytes)
		target := make([]quote.Tick, 10)
		count, err := catalog.ReadQuotes(KindTest, "histdata", "audjpy", 0, target)
		require.NoError(t, err)
		require.Equal(t, 8, count)
		providers, err := catalog.Providers(KindTest)
		require.NoError(t, err)
		require.Equal(t, []string{"AUDJPY", "XAUGBP"}, providers[0].Symbols)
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
		err = run.send("histdata", "a/b", "a/b", TickSize, buffer,
			series.MakeSlice(buffer.ticks[:1]))
		require.ErrorIs(t, err, ErrInvalidName)
		require.Len(t, run.ring.free, ImportBuffers)
	}
}

func withSymbol(data []byte, symbol string) []byte {
	result := bytes.Clone(data)
	clear(result[0xA4:0xE4])
	for index, char := range utf16.Encode([]rune(symbol)) {
		binary.LittleEndian.PutUint16(result[0xA4+index*2:], char)
	}
	return result
}

func TestStartImport_MetaTrader5(t *testing.T) {
	root := t.TempDir()
	rates, err := os.ReadFile(filepath.Join("..", "..", "docs", "candle_samples",
		"09_metatrader5_EURUSD_2024.hcc"))
	require.NoError(t, err)
	ticks, err := os.ReadFile(filepath.Join("..", "..", "docs", "tick_samples",
		"20_metatrader5_EURUSD_201707.tkc"))
	require.NoError(t, err)
	server := filepath.Join(root, "Bases", "Demo")
	for name, data := range map[string][]byte{"history/XAUUSD/2024.hcc": withSymbol(rates, "XAUUSD"),
		"history/XAUUSD/cache/M5.hc": []byte("cache"), "ticks/GBPUSD/201707.tkc": withSymbol(ticks,
			"GBPUSD"), "ticks/USDJPY/201707.tkc": withSymbol(ticks, ""), "../../2024.hcc": rates} {
		path := filepath.Join(server, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, data, 0o644))
	}
	catalog := NewCatalog(t.TempDir())
	defer catalog.Free()
	factory := providers.NewFactory()
	dictionary, err := symbols.Defaults()
	require.NoError(t, err)
	catalog.SetDictionary(dictionary)
	{
		plan, err := catalog.Scan(context.Background(), KindTest, "", server, factory, dictionary)
		require.NoError(t, err)
		require.Equal(t, []SkippedFile{{Path: "history/XAUUSD/cache/M5.hc", Size: 5,
			Reason: "unknown file format"}}, plan.Skipped)
		groups := map[string]string{}
		for _, group := range plan.Groups {
			groups[group.Target] = fmt.Sprintf("%v %v %v %v", group.Provider, group.Format,
				group.Timeframe, group.Files)
		}
		require.Equal(t, map[string]string{
			"XAUUSD.m1": "metatrader5 metatrader5-hcc m1 [{history/XAUUSD/2024.hcc 16002}]",
			"GBPUSD":    "metatrader5 metatrader5-tkc  [{ticks/GBPUSD/201707.tkc 19029}]",
			"USDJPY":    "metatrader5 metatrader5-tkc  [{ticks/USDJPY/201707.tkc 19029}]"}, groups)
	}
	{
		status, err := catalog.StartImport(ImportRequest{Kind: KindTest, Root: server, Auto: true},
			factory, dictionary)
		require.NoError(t, err)
		status = waitJob(t, catalog, status.ID)
		require.Equal(t, JobDone, status.State)
		require.Zero(t, status.Failed)
		require.Equal(t, 1, status.Skipped)
		require.Equal(t, []string{"metatrader5"}, status.Providers)
		require.Equal(t, []string{"GBPUSD", "USDJPY", "XAUUSD.m1"}, status.Symbols)
		require.Equal(t, int64(8), status.Candles)
		require.Equal(t, int64(20), status.Ticks)
		result := make([]quote.Tick, 20)
		count, err := catalog.ReadQuotes(KindTest, "metatrader5", "gbpusd", 0, result)
		require.NoError(t, err)
		require.Equal(t, 10, count)
		require.Equal(t, quote.Price{Ask: 1.14210, Bid: 1.14175}, result[0].Price)
		require.Equal(t, quote.Price{Ask: 1.13621, Bid: 1.13605}, result[9].Price)
	}
	{
		_, err = catalog.CreateProvider(KindTest, "single")
		require.NoError(t, err)
		status, err := catalog.StartImport(ImportRequest{Kind: KindTest, Provider: "single",
			Root: filepath.Join(server, "ticks", "USDJPY", "201707.tkc"), Auto: true}, factory,
			dictionary)
		require.NoError(t, err)
		status = waitJob(t, catalog, status.ID)
		require.Equal(t, JobDone, status.State)
		require.Equal(t, []string{"USDJPY"}, status.Symbols)
		require.Equal(t, int64(10), status.Ticks)
		status, err = catalog.StartImport(ImportRequest{Kind: KindTest, Provider: "single",
			Root: filepath.Join(root, "2024.hcc"), Auto: true}, factory, dictionary)
		require.NoError(t, err)
		status = waitJob(t, catalog, status.ID)
		require.Equal(t, JobDone, status.State)
		require.Equal(t, []string{"EURUSD.m1"}, status.Symbols)
		require.Equal(t, int64(8), status.Candles)
	}
}

func TestStartImport_Obsolete(t *testing.T) {
	root, source := t.TempDir(), makeScanRoot(t)
	catalog := NewCatalog(root)
	defer catalog.Free()
	factory := providers.NewFactory()
	dictionary, err := symbols.Defaults()
	require.NoError(t, err)
	catalog.SetDictionary(dictionary)
	path := filepath.Join(root, KindTest, "metatrader5", "eurusd")
	moved := filepath.Join(root, RemovedFolder, KindTest, "metatrader5", "eurusd")
	request := ImportRequest{Kind: KindTest, Root: source, Auto: true}
	count := int64(0)
	{
		status, err := catalog.StartImport(request, factory, dictionary)
		require.NoError(t, err)
		status = waitJob(t, catalog, status.ID)
		require.Equal(t, JobDone, status.State)
		require.Empty(t, status.Replaced)
		info, err := catalog.SymbolInfo(KindTest, "metatrader5", "EURUSD")
		require.NoError(t, err)
		require.Positive(t, info.Count)
		count = info.Count
	}
	{
		ageDatabase(t, path)
		catalog.Free()
		_, err := catalog.SymbolInfo(KindTest, "metatrader5", "EURUSD")
		require.ErrorIs(t, err, ErrObsolete)
		require.ErrorContains(t, err, fmt.Sprintf("database has an old format (%v)",
			series.OldestVersion-1))
		_, err = catalog.ReadQuotes(KindTest, "metatrader5", "EURUSD", 0, make([]quote.Tick, 4))
		require.ErrorIs(t, err, ErrObsolete)
		providers, err := catalog.Providers(KindTest)
		require.NoError(t, err)
		require.Equal(t, []string{"EURUSD"}, providers[1].Symbols)
	}
	{
		status, err := catalog.StartImport(request, factory, dictionary)
		require.NoError(t, err)
		status = waitJob(t, catalog, status.ID)
		require.Equal(t, JobDone, status.State)
		require.Zero(t, status.Failed)
		require.Equal(t, []string{"EURUSD of metatrader5: old database moved to " + moved},
			status.Replaced)
		require.Equal(t, series.OldestVersion-1, formatVersion(moved))
		require.Equal(t, series.CurrentVersion, formatVersion(path))
		info, err := catalog.SymbolInfo(KindTest, "metatrader5", "EURUSD")
		require.NoError(t, err)
		require.Equal(t, count, info.Count)
	}
	{
		ageDatabase(t, path)
		_, _, err := catalog.ImportSymbol(KindTest, "metatrader5", "EURUSD", "ticks.csv",
			metaTrader5(t), strings.NewReader(ticks))
		require.NoError(t, err)
		require.Equal(t, series.OldestVersion-1, formatVersion(moved+"-2"))
		info, err := catalog.SymbolInfo(KindTest, "metatrader5", "EURUSD")
		require.NoError(t, err)
		require.Equal(t, int64(4), info.Count)
	}
	{
		require.Zero(t, formatVersion(filepath.Join(root, "missing")))
		_, old := obsolete(filepath.Join(root, "missing"))
		require.False(t, old)
		moved, err := catalog.retire(KindTest, "metatrader5", "EURUSD")
		require.NoError(t, err)
		require.Empty(t, moved)
		_, err = catalog.retire(KindTest, "metatrader5", "bad/name")
		require.ErrorIs(t, err, ErrInvalidName)
	}
}

func TestStartImport_Order(t *testing.T) {
	root := t.TempDir()
	histdata := func(day string) []byte {
		return []byte(day + " 000001000,80.120,80.150,0\n" + day + " 000002500,80.121,80.152,0\n")
	}
	for name, day := range map[string]string{"a/DAT_ASCII_USDJPY_T_200209.csv": "20020902",
		"a/DAT_ASCII_USDJPY_T_200208.csv": "20020801",
		"b/DAT_ASCII_AUDJPY_T_200208.csv": "20020801"} {
		path := filepath.Join(root, filepath.FromSlash(name))
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, histdata(day), 0o644))
	}
	factory := providers.NewFactory()
	dictionary, err := symbols.Defaults()
	require.NoError(t, err)
	run := func(request ImportRequest) JobStatus {
		catalog := NewCatalog(t.TempDir())
		defer catalog.Free()
		catalog.SetDictionary(dictionary)
		request.Kind, request.Root = KindTest, root
		status, err := catalog.StartImport(request, factory, dictionary)
		require.NoError(t, err)
		return waitJob(t, catalog, status.ID)
	}
	{
		status := run(ImportRequest{Auto: true})
		require.Equal(t, JobDone, status.State)
		require.Zero(t, status.Failed)
		require.Equal(t, []string{"AUDJPY", "USDJPY"}, status.Symbols)
		require.Equal(t, int64(6), status.Ticks)
	}
	{
		status := run(ImportRequest{Groups: []ImportGroup{{Symbol: "USDJPY",
			Format: quote.FormatHistData, Version: quote.VersionV1,
			Files: []string{"a/DAT_ASCII_USDJPY_T_200208.csv", "a/DAT_ASCII_USDJPY_T_200209.csv"}},
			{Symbol: "AUDJPY", Format: quote.FormatHistData, Version: quote.VersionV1,
				Files: []string{"b/DAT_ASCII_AUDJPY_T_200208.csv"}}}})
		require.Equal(t, JobDone, status.State)
		require.Zero(t, status.Failed)
		require.Equal(t, []string{"AUDJPY", "USDJPY"}, status.Symbols)
		require.Equal(t, int64(6), status.Ticks)
	}
}

func TestSymbolInfo_Database(t *testing.T) {
	root := t.TempDir()
	catalog := NewCatalog(root)
	defer catalog.Free()
	_, err := catalog.CreateProvider(KindTest, "mt5")
	require.NoError(t, err)
	_, _, err = catalog.ImportSymbol(KindTest, "mt5", "EURUSD", "ticks.csv", metaTrader5(t),
		strings.NewReader(ticks))
	require.NoError(t, err)
	path := filepath.Join(root, KindTest, "mt5", "eurusd")
	{
		info, err := catalog.SymbolInfo(KindTest, "mt5", "EURUSD")
		require.NoError(t, err)
		require.Equal(t, int64(4), info.Count)
		database := info.Database
		require.Equal(t, path, database.Path)
		require.Len(t, database.UUID, series.UUIDLength)
		require.Equal(t, series.CurrentVersion, database.Version)
		require.Equal(t, string(quote.DataTicks), database.Type)
		require.Equal(t, config.DefaultDatabase().Filters[string(quote.DataTicks)], database.Filter)
		require.Equal(t, config.DefaultDatabase().Compression, database.Compression)
		require.Equal(t, config.DefaultDatabase().CompressionLevel, database.CompressionLevel)
		require.Equal(t, TickSize, database.RecordSize)
		require.Equal(t, 1, database.Files)
		require.Equal(t, 1, database.Packed)
		require.Equal(t, int64(4), database.Records)
		require.Equal(t, int64(4*TickSize), database.DataSize)
		require.Positive(t, database.FileSize)
		require.Positive(t, database.DiskSize)
		require.WithinDuration(t, time.Now(), database.Modified, time.Minute)
	}
	{
		folder, err := catalog.SymbolFolder(KindTest, "mt5", "EURUSD")
		require.NoError(t, err)
		require.Equal(t, path, folder)
		_, err = catalog.SymbolFolder(KindTest, "mt5", "gbpusd")
		require.ErrorIs(t, err, os.ErrNotExist)
		_, err = catalog.SymbolFolder(KindTest, "mt5", "a/b")
		require.ErrorIs(t, err, ErrInvalidName)
		require.NoError(t, os.WriteFile(filepath.Join(root, KindTest, "mt5", "gbpusd"), nil, 0o644))
		_, err = catalog.SymbolFolder(KindTest, "mt5", "gbpusd")
		require.ErrorIs(t, err, ErrInvalidName)
	}
	{
		ticks := []quote.Tick{{Time: quote.NewTime(1e6, 0), Price: quote.Price{Ask: 1.2,
			Bid: 1.1}}, {Time: quote.NewTime(2e6, 0), Price: quote.Price{Ask: 1.3, Bid: 1.2}}}
		database, freeFunc, err := v5.New(filepath.Join(root, KindTest, "mt5", "usdjpy"),
			series.ModeReadWrite|series.ModeCreate, series.Config{RecordSize: TickSize})
		defer freeFunc()
		require.NoError(t, err)
		require.NoError(t, database.Write(series.MakeSlice(ticks)))
		freeFunc()
		info, err := catalog.SymbolInfo(KindTest, "mt5", "USDJPY")
		require.NoError(t, err)
		require.Equal(t, int64(2), info.Count)
		require.Equal(t, series.OldestVersion, info.Database.Version)
		require.Empty(t, info.Database.Type)
		result := make([]quote.Tick, 3)
		count, err := catalog.ReadQuotes(KindTest, "mt5", "USDJPY", 0, result)
		require.NoError(t, err)
		require.Equal(t, ticks, result[:count])
	}
	{
		catalog.Free()
		name := filepath.Join(path, series.ConfigName)
		data, err := os.ReadFile(name)
		require.NoError(t, err)
		require.Contains(t, string(data), `type = "ticks"`)
		require.NoError(t, os.WriteFile(name, []byte(strings.Replace(string(data),
			`type = "ticks"`, `type = "candles"`, 1)), 0o644))
		_, err = catalog.SymbolInfo(KindTest, "mt5", "EURUSD")
		require.ErrorContains(t, err, "does not fit records")
	}
	{
		catalog.Free()
		require.NoError(t, os.RemoveAll(path))
		require.NoError(t, os.WriteFile(path, nil, 0o644))
		_, err := catalog.SymbolInfo(KindTest, "mt5", "EURUSD")
		require.Error(t, err)
	}
}

func TestVariantName_Numbers(t *testing.T) {
	moment := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	require.Equal(t, "eurusd@20261127", VariantName("eurusd", moment, 1))
	require.Equal(t, "eurusd@20261127-2", VariantName("eurusd", moment, 2))
	require.Equal(t, "EURUSD@20261127.m1", VariantName("EURUSD.m1", moment, 1))
	require.Equal(t, "EURUSD@20261127-3.m1", VariantName("EURUSD@20200101.m1", moment, 3))
	require.Equal(t, "si-12.26@20261127", VariantName("si-12.26", moment, 1))
}
