package dukascopy

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/ulikunitz/xz/lzma"
	"orion.io/tools/metabox/pkg/market/import/download"
	"orion.io/tools/metabox/pkg/market/quote"
)

// NOTE: `files` maps a path of the feed to its records; `flaky` paths fail once.
type fakeFeed struct {
	mutex    sync.Mutex
	files    map[string][]byte
	flaky    map[string]bool
	requests []string
	broken   string
}

func (self *fakeFeed) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	path := request.URL.Path
	self.requests = append(self.requests, path)
	switch {
	case path == "/list" && self.broken == "list":
		http.Error(writer, "no list", http.StatusForbidden)
	case path == "/list" && request.Referer() != Referer:
		http.Error(writer, "no referer", http.StatusForbidden)
	case path == "/list" && self.broken == "json":
		_, _ = fmt.Fprint(writer, "jsonp({)")
	case path == "/list" && self.broken == "empty":
		_, _ = fmt.Fprint(writer, `jsonp({"instruments":{}})`)
	case path == "/list":
		_, _ = fmt.Fprint(writer, `jsonp({"instruments":{`+
			`"EUR/USD":{"name":"EUR/USD","description":"Euro vs US Dollar",`+
			`"historical_filename":"EURUSD","pipValue":0.0001,`+
			`"history_start_tick":"1325376000000","history_start_60sec":"1328054400000"},`+
			`"USD/JPY":{"name":"USD/JPY","description":"","historical_filename":"USDJPY",`+
			`"pipValue":0.01,"history_start_tick":"1325376000000",`+
			`"history_start_60sec":"1325376000000"},`+
			`"BTC/USD":{"name":"BTC/USD","historical_filename":"BTCUSD","pipValue":1,`+
			`"history_start_tick":"1325376000000","history_start_60sec":"1325376000000"},`+
			`"5401.JP/JPY":{"name":"5401.JP/JPY","historical_filename":null,"pipValue":1},`+
			`"BAD/PIP":{"name":"BAD/PIP","historical_filename":"BADPIP","pipValue":0.03,`+
			`"history_start_tick":"1325376000000","history_start_60sec":"1325376000000"},`+
			`"BAD/START":{"name":"BAD/START","historical_filename":"BADSTART","pipValue":0.01,`+
			`"history_start_tick":"0","history_start_60sec":"1325376000000"}}})`)
	case self.broken == "feed" || self.flaky[path]:
		delete(self.flaky, path)
		http.Error(writer, "busy", http.StatusServiceUnavailable)
	case self.broken == "packed":
		_, _ = fmt.Fprint(writer, "not lzma")
	default:
		data, ok := self.files[path]
		if !ok {
			http.NotFound(writer, request)
			return
		} else if len(data) == 0 {
			return
		}
		var buffer bytes.Buffer
		packer, _ := lzma.NewWriter(&buffer)
		_, _ = packer.Write(data)
		_ = packer.Close()
		_, _ = writer.Write(buffer.Bytes())
	}
}

func (self *fakeFeed) update(updateFunc func()) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	updateFunc()
}

func makeFeed(t *testing.T) (*fakeFeed, *Source) {
	feed := &fakeFeed{files: map[string][]byte{}, flaky: map[string]bool{}}
	server := httptest.NewServer(feed)
	t.Cleanup(server.Close)
	return feed, NewSource(server.Client(), server.URL+"/feed/", server.URL+"/list", 3,
		time.Millisecond)
}

func feedRecords(values ...any) []byte {
	var buffer bytes.Buffer
	for _, value := range values {
		_ = binary.Write(&buffer, binary.BigEndian, value)
	}
	return buffer.Bytes()
}

func readZip(t *testing.T, data []byte) map[string]string {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	require.NoError(t, err)
	result := map[string]string{}
	for _, file := range reader.File {
		entry, err := file.Open()
		require.NoError(t, err)
		var buffer bytes.Buffer
		_, err = buffer.ReadFrom(entry)
		require.NoError(t, err)
		result[file.Name] = buffer.String()
	}
	return result
}

func all(year int) bool {
	return true
}

func TestSource_Archives(t *testing.T) {
	_, source := makeFeed(t)
	ctx := context.Background()
	now := time.Date(2013, 2, 10, 0, 0, 0, 0, time.UTC)
	{
		archives, err := source.internalArchives(ctx, quote.DataTicks, "EURUSD", all, now)
		require.NoError(t, err)
		require.Len(t, archives, 14)
		require.Equal(t, download.Archive{Symbol: "EURUSD", Data: quote.DataTicks, Year: 2012, Month: 1,
			Name: "DUKASCOPY_EURUSD_T_201201.zip",
			From: time.Date(2012, 1, 1, 0, 0, 0, 0, time.UTC),
			To:   time.Date(2012, 2, 1, 0, 0, 0, 0, time.UTC)}, archives[0])
		require.Equal(t, "DUKASCOPY_EURUSD_T_201302.zip", archives[13].Name)
	}
	{
		archives, err := source.internalArchives(ctx, quote.DataCandles, "EURUSD",
			func(year int) bool { return year == 2012 }, now)
		require.NoError(t, err)
		require.Len(t, archives, 11)
		require.Equal(t, "DUKASCOPY_EURUSD_M1_201202.zip", archives[0].Name)
		_, err = source.Archives(ctx, quote.DataCandles, "EURUSD", all)
		require.NoError(t, err)
	}
	{
		_, err := source.Archives(ctx, quote.DataTicks, "GBPUSD", all)
		require.ErrorContains(t, err, "symbol 'GBPUSD' is not listed")
		_, err = source.Archives(ctx, quote.Data("other"), "EURUSD", all)
		require.ErrorContains(t, err, "unexpected data kind 'other'")
	}
}

func TestSource_Fetch(t *testing.T) {
	feed, source := makeFeed(t)
	ctx := context.Background()
	ticks := download.Archive{Symbol: "EURUSD", Data: quote.DataTicks, Year: 2012, Month: 1,
		Name: "DUKASCOPY_EURUSD_T_201201.zip", From: time.Date(2012, 1, 1, 0, 0, 0, 0, time.UTC),
		To: time.Date(2012, 2, 1, 0, 0, 0, 0, time.UTC)}
	now := time.Date(2012, 1, 2, 3, 0, 0, 0, time.UTC)
	feed.files["/feed/EURUSD/2012/00/02/00h_ticks.bi5"] = feedRecords(uint32(1500),
		uint32(130670), uint32(130660), float32(1.5), float32(2.25), uint32(3600000-1),
		uint32(130671), uint32(130605), float32(1), float32(0.75))
	feed.files["/feed/EURUSD/2012/00/02/01h_ticks.bi5"] = feedRecords(uint32(0),
		uint32(130700), uint32(130690), float32(3), float32(4))
	feed.files["/feed/EURUSD/2012/00/01/23h_ticks.bi5"] = nil
	feed.flaky["/feed/EURUSD/2012/00/02/01h_ticks.bi5"] = true
	{
		var buffer bytes.Buffer
		var received, size int64
		err := source.internalFetch(ctx, ticks, &buffer, func(done, total int64) {
			received, size = done, total
		}, 3, now)
		require.NoError(t, err)
		require.Equal(t, map[string]string{"EURUSD_Ticks_2012.01.csv": "Time,Ask,Bid," +
			"AskVolume,BidVolume\n02.01.2012 00:00:01.500,1.30670,1.30660,1.5,2.25\n" +
			"02.01.2012 00:59:59.999,1.30671,1.30605,1,0.75\n" +
			"02.01.2012 01:00:00.000,1.30700,1.30690,3,4\n"}, readZip(t, buffer.Bytes()))
		require.Positive(t, received)
		require.Equal(t, received, size)
		require.Len(t, feed.requests, 30)
		path := filepath.Join(t.TempDir(), ticks.Name)
		require.NoError(t, os.WriteFile(path, buffer.Bytes(), 0o644))
		made, err := download.Made(path)
		require.NoError(t, err)
		require.Equal(t, now, made)
	}
	{
		feed.files["/feed/USDJPY/2012/00/02/BID_candles_min_1.bi5"] = feedRecords(uint32(60),
			uint32(76950), uint32(76990), uint32(76940), uint32(77000), float32(12.5), uint32(120),
			uint32(76990), uint32(76990), uint32(76990), uint32(76990), float32(0))
		bars := ticks
		bars.Symbol, bars.Data, bars.Name = "USDJPY", quote.DataCandles, "bars.zip"
		var buffer bytes.Buffer
		require.NoError(t, source.internalFetch(ctx, bars, &buffer, download.NilProgress, 2, now))
		require.Equal(t, map[string]string{"USDJPY_Candlestick_1_M_BID_01.01.2012-31.01.2012.csv": "" +
			"Gmt time,Open,High,Low,Close,Volume\n02.01.2012 00:01:00.000,76.950,77.000,76.940," +
			"76.990,12.5\n"}, readZip(t, buffer.Bytes()))
		bars.Symbol = "BTCUSD"
		feed.files["/feed/BTCUSD/2012/00/01/BID_candles_min_1.bi5"] = feedRecords(uint32(0),
			uint32(9000005), uint32(9000015), uint32(9000000), uint32(9000020), float32(0.5))
		buffer.Reset()
		require.NoError(t, source.Fetch(ctx, bars, &buffer, download.NilProgress))
		require.Contains(t, readZip(t, buffer.Bytes())["BTCUSD_Candlestick_1_M_BID_01.01.2012-"+
			"31.01.2012.csv"], "01.01.2012 00:00:00.000,900000.5,900002.0,900000.0,900001.5,0.5\n")
		buffer.Reset()
		require.NoError(t, source.FetchParts(ctx, bars, &buffer, download.NilProgress, 0))
		require.Len(t, readZip(t, buffer.Bytes()), 1)
	}
	{
		empty := ticks
		empty.From, empty.To = time.Date(2011, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2011, 1, 2,
			0, 0, 0, 0, time.UTC)
		err := source.Fetch(ctx, empty, &bytes.Buffer{}, download.NilProgress)
		require.ErrorIs(t, err, download.ErrNoArchive)
		err = source.Fetch(ctx, download.Archive{Symbol: "GBPUSD", Name: "x.zip"}, &bytes.Buffer{},
			download.NilProgress)
		require.ErrorContains(t, err, "download.Fetch failed for 'x.zip'")
		require.ErrorContains(t, err, "symbol 'GBPUSD' is not listed")
	}
	{
		feed.update(func() { feed.broken = "feed" })
		err := source.internalFetch(ctx, ticks, &bytes.Buffer{}, download.NilProgress, 2, now)
		require.ErrorContains(t, err, "failed to fetch ticks of 2012-01-01 00:00:00")
		require.ErrorContains(t, err, "failed after (6) attempts")
		require.ErrorContains(t, err, "unexpected status '503")
		feed.update(func() { feed.broken = "packed" })
		err = source.internalFetch(ctx, ticks, &bytes.Buffer{}, download.NilProgress, 2, now)
		require.ErrorContains(t, err, "failed to open LZMA stream")
		feed.update(func() {
			feed.broken, feed.files["/feed/EURUSD/2012/00/01/00h_ticks.bi5"] = "", []byte{1, 2, 3}
		})
		err = source.internalFetch(ctx, ticks, &bytes.Buffer{}, download.NilProgress, 2, now)
		require.ErrorContains(t, err, "unexpected size of ticks (3)")
		feed.update(func() { delete(feed.files, "/feed/EURUSD/2012/00/01/00h_ticks.bi5") })
		cancelled, cancel := context.WithCancel(ctx)
		cancel()
		err = source.internalFetch(cancelled, ticks, &bytes.Buffer{}, download.NilProgress, 2, now)
		require.ErrorIs(t, err, context.Canceled)
	}
}

func TestSource_Info(t *testing.T) {
	_, source := makeFeed(t)
	info := source.Info()
	require.Equal(t, "dukascopy", info.ID)
	require.Equal(t, "dukascopy", info.ProviderID)
	require.Equal(t, []quote.Data{quote.DataTicks, quote.DataCandles}, info.Data)
	require.Equal(t, "m1", info.Timeframe)
	{
		from, to := source.Period(2024, 12)
		require.Equal(t, "2024-12-01T00:00:00Z", from.Format(time.RFC3339))
		require.Equal(t, "2025-01-01T00:00:00Z", to.Format(time.RFC3339))
		from, to = source.Period(2024, 0)
		require.Equal(t, "2024-01-01T00:00:00Z", from.Format(time.RFC3339))
		require.Equal(t, "2025-01-01T00:00:00Z", to.Format(time.RFC3339))
	}
}

func TestSource_Symbols(t *testing.T) {
	ctx := context.Background()
	{
		feed, source := makeFeed(t)
		symbols, err := source.Symbols(ctx, quote.DataTicks)
		require.NoError(t, err)
		require.Equal(t, []download.Symbol{{Name: "BTCUSD", Title: "BTC/USD", Since: "2012/Jan"},
			{Name: "EURUSD", Title: "EUR/USD (Euro vs US Dollar)", Since: "2012/Jan"},
			{Name: "USDJPY", Title: "USD/JPY", Since: "2012/Jan"}}, symbols)
		symbols, err = source.Symbols(ctx, quote.DataCandles)
		require.NoError(t, err)
		require.Equal(t, "2012/Feb", symbols[1].Since)
		require.Equal(t, []string{"/list"}, feed.requests)
	}
	for _, broken := range []string{"list", "json", "empty"} {
		feed, source := makeFeed(t)
		feed.broken = broken
		_, err := source.Symbols(ctx, quote.DataTicks)
		require.ErrorContains(t, err, "download.Symbols failed")
	}
}
