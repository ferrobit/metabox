package download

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
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/ulikunitz/xz/lzma"
	"orion.io/tools/metabox/pkg/market/quote"
)

type fakeSite struct {
	mutex    sync.Mutex
	requests []string
	broken   string
}

// NOTE: `files` maps a path of the feed to its records; `flaky` paths fail once.
type fakeFeed struct {
	mutex    sync.Mutex
	files    map[string][]byte
	flaky    map[string]bool
	requests []string
	broken   string
}

func (self *fakeSite) link(section, rest, text string) string {
	return fmt.Sprintf(`<a href="/download-free-forex-historical-data/?/ascii/%v/%v" title="x">`+
		`%v</a><br/>`, section, rest, text)
}

func (self *fakeSite) page(section string, parts []string) string {
	switch {
	case len(parts) == 0:
		return `<table><tr><td>` + self.link(section, "EURUSD", "<strong>EUR/USD</strong>") +
			`(2000/May)</td><td>` + self.link(section, "XAUUSD", "<strong>XAU/USD</strong>") +
			`(2009/March)</td></tr></table>` + self.link(section, "EURUSD",
			"<strong>EUR/USD</strong>")
	case len(parts) == 1 && section == HistDataBars:
		return self.link(section, parts[0]+"/2026/2", "") + self.link(section, parts[0]+"/2026/1",
			"") + self.link(section, parts[0]+"/2026", "<strong>2026</strong>") +
			self.link(section, parts[0]+"/2025", "<strong>2025</strong>") +
			self.link(section, parts[0]+"/2024", "<strong>2024</strong>") +
			self.link(section, "gbpusd/2023", "")
	case len(parts) == 1:
		return self.link(section, parts[0]+"/2026", "<strong>2026</strong>") +
			self.link(section, parts[0]+"/2025", "<strong>2025</strong>")
	case len(parts) == 2 && section == HistDataTicks && parts[1] == "2026":
		return self.link(section, parts[0]+"/2026/2", "2026 / February") +
			self.link(section, parts[0]+"/2026/1", "2026 / January")
	case len(parts) == 2 && section == HistDataTicks:
		return self.link(section, parts[0]+"/2025/12", "2025 / December") +
			self.link(section, parts[0]+"/2025/13", "bad") +
			self.link(section, parts[0]+"/2025/11", "2025 / November")
	}
	period, timeframe := strings.Join(parts[1:], ""), "T"
	if section == HistDataBars {
		timeframe = "M1"
	}
	token := "token-" + period
	if self.broken == "token" {
		token = ""
	}
	return fmt.Sprintf(`<a id="a_file" href="javascript:return true;">x.zip</a>
<form id="file_down" name="file_down" target="nullDisplay" method="POST" action="/get.php">
	<input type="hidden" name="tk" id="tk" value="%v" />
	<input type="hidden" name="date" id="date" value="%v" />
	<input type="hidden" name="datemonth" id="datemonth" value="%v" />
	<input type="hidden" name="platform" id="platform" value="ASCII" />
	<input type="hidden" name="timeframe" id="timeframe" value="%v" />
	<input type="hidden" name="fxpair" id="fxpair" value="%v" />
</form>
<form id="file_status" method="POST" action="/getStatus.php">
	<input type="hidden" name="tk" id="tk" value="other" />
</form>`, token, parts[1], period, timeframe, strings.ToUpper(parts[0]))
}

func (self *fakeSite) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.requests = append(self.requests, request.Method+" "+request.URL.RequestURI())
	if request.URL.Path == HistDataGet {
		self.serveArchive(writer, request)
		return
	}
	section, rest, _ := strings.Cut(strings.TrimPrefix(request.URL.RawQuery, "/ascii/"), "/")
	if self.broken == "pages" || request.Header.Get("User-Agent") != HistDataAgent {
		http.Error(writer, "no pages", http.StatusServiceUnavailable)
	} else if self.broken == "list" {
		fmt.Fprint(writer, "<html></html>")
	} else {
		fmt.Fprint(writer, self.page(section, strings.FieldsFunc(rest, func(char rune) bool {
			return char == '/'
		})))
	}
}

func (self *fakeSite) serveArchive(writer http.ResponseWriter, request *http.Request) {
	period := request.PostFormValue("datemonth")
	switch {
	case self.broken == "status":
		http.Error(writer, "no archive", http.StatusForbidden)
	case self.broken == "html" || request.PostFormValue("tk") != "token-"+period ||
		!strings.Contains(request.Referer(), "/ascii/"):
		fmt.Fprint(writer, "<html>error</html>")
	case self.broken == "empty":
	case self.broken == "short":
		writer.Header().Set("Content-Length", "100")
		fmt.Fprint(writer, ZipMagic)
	default:
		var buffer bytes.Buffer
		archive := zip.NewWriter(&buffer)
		name := fmt.Sprintf("DAT_ASCII_%v_%v_%v", request.PostFormValue("fxpair"),
			request.PostFormValue("timeframe"), period)
		file, _ := archive.Create(name + ".csv")
		fmt.Fprint(file, "data of "+name)
		_ = archive.Close()
		_, _ = writer.Write(buffer.Bytes())
	}
}

func makeSite(t *testing.T) (*fakeSite, *HistData) {
	site := &fakeSite{}
	server := httptest.NewServer(site)
	t.Cleanup(server.Close)
	return site, NewHistData(server.Client(), server.URL+"/", 0)
}

func (self *fakeFeed) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	path := request.URL.Path
	self.requests = append(self.requests, path)
	switch {
	case path == "/list" && self.broken == "list":
		http.Error(writer, "no list", http.StatusForbidden)
	case path == "/list" && request.Referer() != DukascopyReferer:
		http.Error(writer, "no referer", http.StatusForbidden)
	case path == "/list" && self.broken == "json":
		fmt.Fprint(writer, "jsonp({)")
	case path == "/list" && self.broken == "empty":
		fmt.Fprint(writer, `jsonp({"instruments":{}})`)
	case path == "/list":
		fmt.Fprint(writer, `jsonp({"instruments":{`+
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
		fmt.Fprint(writer, "not lzma")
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

func makeFeed(t *testing.T) (*fakeFeed, *Dukascopy) {
	feed := &fakeFeed{files: map[string][]byte{}, flaky: map[string]bool{}}
	server := httptest.NewServer(feed)
	t.Cleanup(server.Close)
	return feed, NewDukascopy(server.Client(), server.URL+"/feed/", server.URL+"/list", 3,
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

func TestCheckZip_Files(t *testing.T) {
	folder := t.TempDir()
	write := func(name string, method uint16, text string) string {
		var buffer bytes.Buffer
		writer := zip.NewWriter(&buffer)
		if text != "" {
			file, err := writer.CreateHeader(&zip.FileHeader{Name: "data.csv", Method: method})
			require.NoError(t, err)
			_, err = file.Write([]byte(text))
			require.NoError(t, err)
		}
		require.NoError(t, writer.Close())
		path := filepath.Join(folder, name)
		require.NoError(t, os.WriteFile(path, buffer.Bytes(), 0o644))
		return path
	}
	{
		require.NoError(t, CheckZip(write("good.zip", zip.Deflate, "20120201 000003660,1.3,1.4,0")))
		require.ErrorContains(t, CheckZip(write("empty.zip", zip.Store, "")),
			"zip archive has no files")
		require.ErrorContains(t, CheckZip(filepath.Join(folder, "missing.zip")),
			"failed to open zip archive")
	}
	{
		path := write("damaged.zip", zip.Store, "20120201 000003660,1.3,1.4,0")
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		offset := bytes.Index(data, []byte("20120201"))
		require.Positive(t, offset)
		data[offset] = '3'
		require.NoError(t, os.WriteFile(path, data, 0o644))
		require.ErrorContains(t, CheckZip(path), "failed to read entry: zip: checksum error")
		require.NoError(t, os.WriteFile(path, data[:len(data)/2], 0o644))
		require.ErrorContains(t, CheckZip(path), "failed to open zip archive")
	}
}

func TestDukascopy_Archives(t *testing.T) {
	_, source := makeFeed(t)
	ctx := context.Background()
	now := time.Date(2013, 2, 10, 0, 0, 0, 0, time.UTC)
	{
		archives, err := source.internalArchives(ctx, quote.DataTicks, "EURUSD", all, now)
		require.NoError(t, err)
		require.Len(t, archives, 14)
		require.Equal(t, Archive{Symbol: "EURUSD", Data: quote.DataTicks, Year: 2012, Month: 1,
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

func TestDukascopy_Fetch(t *testing.T) {
	feed, source := makeFeed(t)
	ctx := context.Background()
	ticks := Archive{Symbol: "EURUSD", Data: quote.DataTicks, Year: 2012, Month: 1,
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
		}, now)
		require.NoError(t, err)
		require.Equal(t, map[string]string{"EURUSD_Ticks_2012.01.csv": "Time,Ask,Bid," +
			"AskVolume,BidVolume\n02.01.2012 00:00:01.500,1.30670,1.30660,1.5,2.25\n" +
			"02.01.2012 00:59:59.999,1.30671,1.30605,1,0.75\n" +
			"02.01.2012 01:00:00.000,1.30700,1.30690,3,4\n"}, readZip(t, buffer.Bytes()))
		require.Positive(t, received)
		require.Equal(t, received, size)
		require.Len(t, feed.requests, 30)
	}
	{
		feed.files["/feed/USDJPY/2012/00/02/BID_candles_min_1.bi5"] = feedRecords(uint32(60),
			uint32(76950), uint32(76990), uint32(76940), uint32(77000), float32(12.5), uint32(120),
			uint32(76990), uint32(76990), uint32(76990), uint32(76990), float32(0))
		bars := ticks
		bars.Symbol, bars.Data, bars.Name = "USDJPY", quote.DataCandles, "bars.zip"
		var buffer bytes.Buffer
		require.NoError(t, source.internalFetch(ctx, bars, &buffer, NilProgress, now))
		require.Equal(t, map[string]string{"USDJPY_Candlestick_1_M_BID_01.01.2012-31.01.2012.csv": "" +
			"Gmt time,Open,High,Low,Close,Volume\n02.01.2012 00:01:00.000,76.950,77.000,76.940," +
			"76.990,12.5\n"}, readZip(t, buffer.Bytes()))
		bars.Symbol = "BTCUSD"
		feed.files["/feed/BTCUSD/2012/00/01/BID_candles_min_1.bi5"] = feedRecords(uint32(0),
			uint32(9000005), uint32(9000015), uint32(9000000), uint32(9000020), float32(0.5))
		buffer.Reset()
		require.NoError(t, source.Fetch(ctx, bars, &buffer, NilProgress))
		require.Contains(t, readZip(t, buffer.Bytes())["BTCUSD_Candlestick_1_M_BID_01.01.2012-"+
			"31.01.2012.csv"], "01.01.2012 00:00:00.000,900000.5,900002.0,900000.0,900001.5,0.5\n")
	}
	{
		empty := ticks
		empty.From, empty.To = time.Date(2011, 1, 1, 0, 0, 0, 0, time.UTC), time.Date(2011, 1, 2,
			0, 0, 0, 0, time.UTC)
		err := source.Fetch(ctx, empty, &bytes.Buffer{}, NilProgress)
		require.ErrorIs(t, err, ErrNoArchive)
		err = source.Fetch(ctx, Archive{Symbol: "GBPUSD", Name: "x.zip"}, &bytes.Buffer{},
			NilProgress)
		require.ErrorContains(t, err, "download.Fetch failed for 'x.zip': symbol 'GBPUSD' is not")
	}
	{
		feed.broken = "feed"
		err := source.internalFetch(ctx, ticks, &bytes.Buffer{}, NilProgress, now)
		require.ErrorContains(t, err, "failed to fetch ticks of 2012-01-01 00:00:00: failed "+
			"after (6) attempts: unexpected status '503 Service Unavailable'")
		feed.broken = "packed"
		err = source.internalFetch(ctx, ticks, &bytes.Buffer{}, NilProgress, now)
		require.ErrorContains(t, err, "failed to open LZMA stream")
		feed.broken = ""
		feed.files["/feed/EURUSD/2012/00/01/00h_ticks.bi5"] = []byte{1, 2, 3}
		err = source.internalFetch(ctx, ticks, &bytes.Buffer{}, NilProgress, now)
		require.ErrorContains(t, err, "unexpected size of ticks (3)")
		delete(feed.files, "/feed/EURUSD/2012/00/01/00h_ticks.bi5")
		cancelled, cancel := context.WithCancel(ctx)
		cancel()
		err = source.internalFetch(cancelled, ticks, &bytes.Buffer{}, NilProgress, now)
		require.ErrorIs(t, err, context.Canceled)
	}
}

func TestDukascopy_Info(t *testing.T) {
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

func TestDukascopy_Symbols(t *testing.T) {
	ctx := context.Background()
	{
		feed, source := makeFeed(t)
		symbols, err := source.Symbols(ctx, quote.DataTicks)
		require.NoError(t, err)
		require.Equal(t, []Symbol{{Name: "BTCUSD", Title: "BTC/USD", Since: "2012/Jan"},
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

func TestExness_Archives(t *testing.T) {
	source := NewExness(http.DefaultClient, "https://archive/ticks/")
	now := time.Date(2016, 2, 10, 0, 0, 0, 0, time.UTC)
	{
		archives, err := source.internalArchives(quote.DataTicks, "EURUSD", all, now)
		require.NoError(t, err)
		require.Len(t, archives, 7)
		require.Equal(t, Archive{Symbol: "EURUSD", Data: quote.DataTicks, Year: 2015, Month: 8,
			Name: "Exness_EURUSD_2015_08.zip",
			Page: "https://archive/ticks/EURUSD/2015/08/Exness_EURUSD_2015_08.zip",
			From: time.Date(2015, 8, 1, 0, 0, 0, 0, time.UTC),
			To:   time.Date(2015, 9, 1, 0, 0, 0, 0, time.UTC)}, archives[0])
		require.Equal(t, "Exness_EURUSD_2016_02.zip", archives[6].Name)
	}
	{
		archives, err := source.internalArchives(quote.DataTicks, "USDJPY",
			func(year int) bool { return year == 2016 }, now)
		require.NoError(t, err)
		require.Len(t, archives, 2)
		archives, err = source.Archives(context.Background(), quote.DataTicks, "USDJPY", all)
		require.NoError(t, err)
		require.Greater(t, len(archives), 100)
	}
	{
		_, err := source.Archives(context.Background(), quote.DataTicks, "XAUUSD", all)
		require.ErrorContains(t, err, "symbol 'XAUUSD' is not listed")
		_, err = source.Archives(context.Background(), quote.DataCandles, "EURUSD", all)
		require.ErrorContains(t, err, "unexpected data kind 'candles'")
	}
}

func TestExness_Fetch(t *testing.T) {
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	file, err := writer.Create("Exness_EURUSD_2024_01.csv")
	require.NoError(t, err)
	_, err = file.Write([]byte("\"Exness\",\"Symbol\",\"Timestamp\",\"Bid\",\"Ask\"\n"))
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	mode := ""
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter,
		request *http.Request) {
		switch {
		case request.Header.Get("User-Agent") != HistDataAgent || mode == "status":
			http.Error(response, "busy", http.StatusServiceUnavailable)
		case request.URL.Path != "/ticks/EURUSD/2024/01/Exness_EURUSD_2024_01.zip":
			http.NotFound(response, request)
		case mode == "html":
			fmt.Fprint(response, "<html></html>")
		case mode == "empty":
		case mode == "short":
			response.Header().Set("Content-Length", "100")
			fmt.Fprint(response, ZipMagic)
		default:
			_, _ = response.Write(buffer.Bytes())
		}
	}))
	t.Cleanup(server.Close)
	source := NewExness(server.Client(), server.URL+"/ticks")
	ctx := context.Background()
	archives, err := source.internalArchives(quote.DataTicks, "EURUSD", func(year int) bool {
		return year == 2024
	}, time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	{
		var target bytes.Buffer
		var received, size int64
		require.NoError(t, source.Fetch(ctx, archives[0], &target, func(done, total int64) {
			received, size = done, total
		}))
		require.Equal(t, buffer.Bytes(), target.Bytes())
		require.Equal(t, int64(buffer.Len()), received)
		require.Equal(t, received, size)
	}
	{
		err := source.Fetch(ctx, archives[1], &bytes.Buffer{}, NilProgress)
		require.ErrorIs(t, err, ErrNoArchive)
		for _, item := range [][2]string{{"status", "unexpected status '503 Service Unavailable'"},
			{"html", "site sent no zip archive"}, {"empty", "site sent an empty file"},
			{"short", "failed to receive the archive"}} {
			mode = item[0]
			err = source.Fetch(ctx, archives[0], &bytes.Buffer{}, NilProgress)
			require.ErrorContains(t, err, item[1], item[0])
		}
		broken := archives[0]
		broken.Page = "http://bad host/"
		err = source.Fetch(ctx, broken, &bytes.Buffer{}, NilProgress)
		require.ErrorContains(t, err, "failed to build request")
	}
}

func TestExness_Info(t *testing.T) {
	source := NewExness(http.DefaultClient, ExnessTicks)
	info := source.Info()
	require.Equal(t, "exness", info.ID)
	require.Equal(t, "exness", info.ProviderID)
	require.Equal(t, []quote.Data{quote.DataTicks}, info.Data)
	from, to := source.Period(2024, 12)
	require.Equal(t, "2024-12-01T00:00:00Z", from.Format(time.RFC3339))
	require.Equal(t, "2025-01-01T00:00:00Z", to.Format(time.RFC3339))
}

func TestExness_Symbols(t *testing.T) {
	source := NewExness(http.DefaultClient, ExnessTicks)
	symbols, err := source.Symbols(context.Background(), quote.DataTicks)
	require.NoError(t, err)
	require.Len(t, symbols, 28)
	require.Equal(t, Symbol{Name: "AUDCAD", Title: "AUD/CAD", Since: "2015/Aug"}, symbols[0])
	require.True(t, slices.IsSortedFunc(symbols, func(first, second Symbol) int {
		return strings.Compare(first.Name, second.Name)
	}))
	_, err = source.Symbols(context.Background(), quote.DataCandles)
	require.ErrorContains(t, err, "unexpected data kind 'candles'")
}

func TestHistData_Archives(t *testing.T) {
	site, source := makeSite(t)
	ctx := context.Background()
	{
		archives, err := source.Archives(ctx, quote.DataTicks, "EURUSD", all)
		require.NoError(t, err)
		require.Len(t, archives, 4)
		require.Equal(t, "HISTDATA_COM_ASCII_EURUSD_T_202511.zip", archives[0].Name)
		require.Equal(t, "HISTDATA_COM_ASCII_EURUSD_T_202602.zip", archives[3].Name)
		require.Equal(t, 2025, archives[0].Year)
		require.Equal(t, 11, archives[0].Month)
		require.Equal(t, quote.DataTicks, archives[0].Data)
		require.True(t, strings.HasSuffix(archives[0].Page, "/tick-data-quotes/eurusd/2025/11"))
		require.Equal(t, "2025-11-01T05:00:00Z", archives[0].From.UTC().Format(time.RFC3339))
		require.Equal(t, "2025-12-01T05:00:00Z", archives[0].To.UTC().Format(time.RFC3339))
		require.Len(t, site.requests, 3)
	}
	{
		site.requests = nil
		archives, err := source.Archives(ctx, quote.DataTicks, "eurusd", func(year int) bool {
			return year == 2026
		})
		require.NoError(t, err)
		require.Len(t, archives, 2)
		require.Equal(t, 1, archives[0].Month)
		require.Len(t, site.requests, 2)
	}
	{
		site.requests = nil
		archives, err := source.Archives(ctx, quote.DataCandles, "EURUSD", func(year int) bool {
			return year >= 2025
		})
		require.NoError(t, err)
		require.Len(t, archives, 3)
		require.Equal(t, "HISTDATA_COM_ASCII_EURUSD_M1_2025.zip", archives[0].Name)
		require.Zero(t, archives[0].Month)
		require.Equal(t, "2025-01-01T05:00:00Z", archives[0].From.UTC().Format(time.RFC3339))
		require.Equal(t, "2026-01-01T05:00:00Z", archives[0].To.UTC().Format(time.RFC3339))
		require.Equal(t, "HISTDATA_COM_ASCII_EURUSD_M1_202601.zip", archives[1].Name)
		require.Equal(t, "HISTDATA_COM_ASCII_EURUSD_M1_202602.zip", archives[2].Name)
		require.Len(t, site.requests, 2)
	}
	{
		_, err := source.Archives(ctx, quote.Data("other"), "EURUSD", all)
		require.ErrorContains(t, err, "unexpected data kind 'other'")
		site.broken = "list"
		_, err = source.Archives(ctx, quote.DataTicks, "EURUSD", all)
		require.ErrorContains(t, err, "download.Archives failed for 'EURUSD': page lists no years")
		site.broken = "pages"
		_, err = source.Archives(ctx, quote.DataTicks, "EURUSD", all)
		require.ErrorContains(t, err, "failed to read the list of years")
		require.ErrorContains(t, err, "unexpected status '503 Service Unavailable'")
	}
	{
		cancelled, cancel := context.WithCancel(ctx)
		cancel()
		_, err := source.Archives(cancelled, quote.DataTicks, "EURUSD", all)
		require.ErrorIs(t, err, context.Canceled)
	}
}

func TestHistData_Fetch(t *testing.T) {
	site, source := makeSite(t)
	ctx := context.Background()
	archives, err := source.Archives(ctx, quote.DataTicks, "EURUSD", all)
	require.NoError(t, err)
	{
		var buffer bytes.Buffer
		received, size := int64(0), int64(0)
		require.NoError(t, source.Fetch(ctx, archives[0], &buffer, func(count, total int64) {
			received, size = count, total
		}))
		require.Equal(t, int64(buffer.Len()), received)
		require.Equal(t, received, size)
		reader, err := zip.NewReader(bytes.NewReader(buffer.Bytes()), received)
		require.NoError(t, err)
		require.Len(t, reader.File, 1)
		require.Equal(t, "DAT_ASCII_EURUSD_T_202511.csv", reader.File[0].Name)
		require.Equal(t, "POST /get.php", site.requests[len(site.requests)-1])
	}
	{
		var buffer bytes.Buffer
		site.broken = "html"
		err := source.Fetch(ctx, archives[0], &buffer, NilProgress)
		require.ErrorContains(t, err, "download.Fetch failed for "+
			"'HISTDATA_COM_ASCII_EURUSD_T_202511.zip'")
		require.ErrorContains(t, err, "site sent no zip archive")
		require.Zero(t, buffer.Len())
		site.broken = "empty"
		require.ErrorContains(t, source.Fetch(ctx, archives[0], &buffer, NilProgress),
			"site sent an empty file")
		site.broken = "short"
		require.ErrorContains(t, source.Fetch(ctx, archives[0], &buffer, NilProgress),
			"failed to receive the archive after 4 bytes")
		site.broken = "status"
		require.ErrorContains(t, source.Fetch(ctx, archives[0], &buffer, NilProgress),
			"unexpected status '403 Forbidden'")
		site.broken = "token"
		err = source.Fetch(ctx, archives[0], &buffer, NilProgress)
		require.ErrorIs(t, err, ErrNoArchive)
		require.ErrorContains(t, err, "site has no archive of the period")
		site.broken = "pages"
		require.ErrorContains(t, source.Fetch(ctx, archives[0], &buffer, NilProgress),
			"failed to read the page of the archive")
		site.broken = ""
		archive := archives[0]
		archive.Page = strings.Replace(archive.Page, "/2025/11", "", 1)
		require.ErrorContains(t, source.Fetch(ctx, archive, &buffer, NilProgress),
			"page has no download form")
	}
}

func TestHistData_Info(t *testing.T) {
	_, source := makeSite(t)
	info := source.Info()
	require.Equal(t, "histdata", info.ID)
	require.Equal(t, "histdata", info.ProviderID)
	require.Equal(t, []quote.Data{quote.DataTicks, quote.DataCandles}, info.Data)
	require.Equal(t, "m1", info.Timeframe)
	{
		from, to := source.Period(2024, 2)
		require.Equal(t, "2024-02-01T05:00:00Z", from.UTC().Format(time.RFC3339))
		require.Equal(t, "2024-03-01T05:00:00Z", to.UTC().Format(time.RFC3339))
		from, to = source.Period(2024, 12)
		require.Equal(t, "2025-01-01T05:00:00Z", to.UTC().Format(time.RFC3339))
		from, to = source.Period(2024, 0)
		require.Equal(t, "2024-01-01T05:00:00Z", from.UTC().Format(time.RFC3339))
		require.Equal(t, "2025-01-01T05:00:00Z", to.UTC().Format(time.RFC3339))
	}
}

func TestHistData_Pause(t *testing.T) {
	site := &fakeSite{}
	server := httptest.NewServer(site)
	defer server.Close()
	source := NewHistData(server.Client(), server.URL, 40*time.Millisecond)
	started := time.Now()
	_, err := source.Symbols(context.Background(), quote.DataTicks)
	require.NoError(t, err)
	_, err = source.Symbols(context.Background(), quote.DataTicks)
	require.NoError(t, err)
	require.GreaterOrEqual(t, time.Since(started), 40*time.Millisecond)
	{
		ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
		defer cancel()
		_, err := source.Symbols(ctx, quote.DataTicks)
		require.ErrorIs(t, err, context.DeadlineExceeded)
	}
}

func TestHistData_Symbols(t *testing.T) {
	site, source := makeSite(t)
	ctx := context.Background()
	{
		listed, err := source.Symbols(ctx, quote.DataTicks)
		require.NoError(t, err)
		require.Equal(t, []Symbol{{Name: "EURUSD", Title: "EUR/USD", Since: "2000/May"},
			{Name: "XAUUSD", Title: "XAU/USD", Since: "2009/March"}}, listed)
		require.Equal(t, []string{"GET /download-free-forex-historical-data/?/ascii/" +
			"tick-data-quotes"}, site.requests)
		listed, err = source.Symbols(ctx, quote.DataCandles)
		require.NoError(t, err)
		require.Len(t, listed, 2)
	}
	{
		_, err := source.Symbols(ctx, quote.Data("other"))
		require.ErrorContains(t, err, "download.Symbols failed: unexpected data kind 'other'")
		site.broken = "list"
		_, err = source.Symbols(ctx, quote.DataTicks)
		require.ErrorContains(t, err, "page lists no symbols")
		site.broken = "pages"
		_, err = source.Symbols(ctx, quote.DataTicks)
		require.ErrorContains(t, err, "failed to read the list of symbols")
	}
}
