package catalog

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/market/imports"
	"orion.io/tools/metabox/pkg/market/imports/symbols"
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

func TestScan_Plan(t *testing.T) {
	root := makeScanRoot(t)
	catalog := NewCatalog(t.TempDir())
	defer catalog.Free()
	dictionary, err := symbols.Defaults()
	require.NoError(t, err)
	factory := imports.NewFactory()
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

func TestStartImport_Auto(t *testing.T) {
	root := makeScanRoot(t)
	catalog := NewCatalog(t.TempDir())
	defer catalog.Free()
	factory := imports.NewFactory()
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

func TestStartImport_Groups(t *testing.T) {
	root := makeScanRoot(t)
	catalog := NewCatalog(t.TempDir())
	defer catalog.Free()
	factory := imports.NewFactory()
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
				importer: metaTrader5(t)}}, writers: map[string]importWriter{},
			batch: make([]quote.Tick, 2)}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		run.run(ctx, root)
		require.Equal(t, JobCancelled, job.Status().State)
		run.run(context.Background(), root+"/missing")
		require.Equal(t, JobFailed, job.Status().State)
		_, err := run.writer("a/b")
		require.ErrorIs(t, err, ErrInvalidName)
	}
}
