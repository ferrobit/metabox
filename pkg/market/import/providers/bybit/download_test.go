package bybit

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/market/import/download"
	"orion.io/tools/metabox/pkg/market/quote"
)

// NOTE: `files` maps a path of the site to the text of a day; `broken` breaks the listing or the
// files.
type fakeSite struct {
	mutex  sync.Mutex
	files  map[string]string
	broken string
}

const csvHeader = "timestamp,symbol,side,size,price,tickDirection,trdMatchID,grossValue," +
	"homeNotional,foreignNotional\n"

func all(year int) bool {
	return true
}

func makeSite() *fakeSite {
	result := &fakeSite{files: map[string]string{}}
	for _, day := range []string{"2024-01-30", "2024-01-31", "2024-02-01", "2024-02-02"} {
		result.files["/trading/BTCUSDT/BTCUSDT"+day+".csv.gz"] = csvHeader +
			"1706572800.1234,BTCUSDT,Buy,0.5,42000.5,PlusTick,id-" + day + ",1,0.5,21000\n"
	}
	return result
}

func gzipText(text string) []byte {
	var buffer bytes.Buffer
	writer := gzip.NewWriter(&buffer)
	_, _ = writer.Write([]byte(text))
	_ = writer.Close()
	return buffer.Bytes()
}

func (self *fakeSite) set(broken string) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.broken = broken
}

func (self *fakeSite) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	path := request.URL.Path
	switch {
	case request.Header.Get("User-Agent") != download.Agent:
		http.Error(writer, "no agent", http.StatusForbidden)
	case strings.HasSuffix(path, "/") && self.broken == "list":
		http.Error(writer, "busy", http.StatusServiceUnavailable)
	case path == "/trading/":
		_, _ = fmt.Fprint(writer, `<html><body><pre><a href="../">../</a>`+"\n"+
			`<a href="BTCUSDT/">BTCUSDT/</a>  02-Feb-2024 01:00  -`+"\n"+
			`<a href="BTCUSD/">BTCUSD/</a>`+"\n"+`<a href="/trading/ETH%55SDT/">ETHUSDT/</a>`+"\n"+
			`<a href="bad-name/">bad-name/</a><a href="BTCUSDT/">BTCUSDT/</a>`+"\n"+
			`<a href="%zz/">broken</a><a href="readme.txt">readme.txt</a></pre></body></html>`)
	case path == "/trading/BTCUSDT/":
		_, _ = fmt.Fprint(writer, `<html><body><pre><a href="../">../</a>`+"\n")
		for _, name := range []string{"BTCUSDT2024-02-02.csv.gz", "BTCUSDT2024-01-30.csv.gz",
			"BTCUSDT2024-01-31.csv.gz", "BTCUSDT2024-02-01.csv.gz", "BTCUSDT2024-02-31.csv.gz",
			"BTCUSDT2024-02.csv.gz", "ETHUSDT2024-02-01.csv.gz", "BTCUSDT2024-02-01.csv"} {
			_, _ = fmt.Fprintf(writer, `<a href="%v">%v</a>  02-Feb-2024 01:00  1234`+"\n",
				name, name)
		}
		_, _ = fmt.Fprint(writer, "</pre></body></html>")
	case self.broken == "missing":
		http.NotFound(writer, request)
	case self.broken == "status":
		http.Error(writer, "busy", http.StatusServiceUnavailable)
	case self.broken == "html":
		_, _ = fmt.Fprint(writer, "<html></html>")
	case self.broken == "empty":
	case self.broken == "short":
		writer.Header().Set("Content-Length", "100")
		_, _ = writer.Write(gzipText("x")[:4])
	default:
		if text, ok := self.files[path]; ok {
			_, _ = writer.Write(gzipText(text))
		} else {
			http.NotFound(writer, request)
		}
	}
}

func startSite(t *testing.T, site *fakeSite) *Source {
	server := httptest.NewServer(site)
	t.Cleanup(server.Close)
	return NewSource(server.Client(), server.URL+"/trading/", 4)
}

func readZip(t *testing.T, data []byte) map[string]string {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	require.NoError(t, err)
	result := map[string]string{}
	for _, file := range reader.File {
		entry, err := file.Open()
		require.NoError(t, err)
		text, err := io.ReadAll(entry)
		require.NoError(t, err)
		require.NoError(t, entry.Close())
		result[file.Name+" "+file.Modified.UTC().Format(time.DateTime)] = string(text)
	}
	return result
}

func TestNewClient(t *testing.T) {
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(writer http.ResponseWriter,
		request *http.Request) {
		_, _ = fmt.Fprint(writer, request.Proto)
	}))
	server.EnableHTTP2 = true
	server.StartTLS()
	t.Cleanup(server.Close)
	client := NewClient()
	require.Equal(t, Timeout, client.Timeout)
	transport := client.Transport.(*http.Transport)
	// NOTE: The client keeps its own TLS settings, its offer of protocols too; only the
	// certificate of the server is added.
	config := &tls.Config{}
	if transport.TLSClientConfig != nil {
		config = transport.TLSClientConfig.Clone()
	}
	config.RootCAs = server.Client().Transport.(*http.Transport).TLSClientConfig.RootCAs
	transport.TLSClientConfig = config
	for _, item := range []struct {
		client *http.Client
		proto  string
	}{{server.Client(), "HTTP/2.0"}, {client, "HTTP/1.1"}} {
		response, err := item.client.Get(server.URL)
		require.NoError(t, err)
		data, err := io.ReadAll(response.Body)
		require.NoError(t, err)
		require.NoError(t, response.Body.Close())
		require.Equal(t, item.proto, string(data))
	}
}

func TestSource_Archives(t *testing.T) {
	site := makeSite()
	source := startSite(t, site)
	ctx := context.Background()
	{
		archives, err := source.Archives(ctx, quote.DataTicks, "BTCUSDT", all)
		require.NoError(t, err)
		require.Equal(t, []download.Archive{{Symbol: "BTCUSDT", Data: quote.DataTicks, Year: 2024,
			Month: 1, Name: "Bybit_BTCUSDT_2024_01.zip", Page: source.base + "/BTCUSDT/",
			From: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			To:   time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)}, {Symbol: "BTCUSDT",
			Data: quote.DataTicks, Year: 2024, Month: 2, Name: "Bybit_BTCUSDT_2024_02.zip",
			Page: source.base + "/BTCUSDT/", From: time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC),
			To: time.Date(2024, 3, 1, 0, 0, 0, 0, time.UTC)}}, archives)
		archives, err = source.Archives(ctx, quote.DataTicks, "BTCUSDT", func(year int) bool {
			return year != 2024
		})
		require.NoError(t, err)
		require.Empty(t, archives)
	}
	{
		_, err := source.Archives(ctx, quote.DataTicks, "ETHUSDT", all)
		require.ErrorContains(t, err, "symbol 'ETHUSDT' is not listed")
		_, err = source.Archives(ctx, quote.DataTicks, "BTC/USDT", all)
		require.ErrorContains(t, err, "unexpected symbol 'BTC/USDT'")
		_, err = source.Archives(ctx, quote.DataCandles, "BTCUSDT", all)
		require.ErrorContains(t, err, "unexpected data kind 'candles'")
		site.set("list")
		_, err = source.Archives(ctx, quote.DataTicks, "BTCUSDT", all)
		require.ErrorContains(t, err, "failed to list folder of 'BTCUSDT'")
		_, err = NewSource(http.DefaultClient, "http://bad host", 1).Archives(ctx, quote.DataTicks,
			"BTCUSDT", all)
		require.ErrorContains(t, err, "failed to build request")
	}
}

func TestSource_Fetch(t *testing.T) {
	site := makeSite()
	source := startSite(t, site)
	ctx := context.Background()
	archives, err := source.Archives(ctx, quote.DataTicks, "BTCUSDT", all)
	require.NoError(t, err)
	now := time.Date(2024, 3, 5, 6, 7, 8, 0, time.UTC)
	day := "/trading/BTCUSDT/BTCUSDT2024-01-"
	{
		for _, workers := range []int{1, 4} {
			var target bytes.Buffer
			var received, size int64
			require.NoError(t, source.internalFetch(ctx, archives[0], &target, func(done,
				total int64) {
				received, size = done, total
			}, workers, now))
			require.Equal(t, map[string]string{
				"BTCUSDT2024-01-30.csv 2024-03-05 06:07:08": site.files[day+"30.csv.gz"],
				"BTCUSDT2024-01-31.csv 2024-03-05 06:07:08": site.files[day+"31.csv.gz"]},
				readZip(t, target.Bytes()))
			require.Equal(t, int64(len(gzipText(site.files[day+"30.csv.gz"]))+
				len(gzipText(site.files[day+"31.csv.gz"]))), received)
			require.Equal(t, received, size)
		}
	}
	{
		var target bytes.Buffer
		require.NoError(t, source.internalFetch(ctx, archives[1], &target, download.NilProgress,
			2, now))
		entries := readZip(t, target.Bytes())
		require.Len(t, entries, 2)
		require.Contains(t, entries, "BTCUSDT2024-02-02.csv 2024-03-01 00:00:00")
		target.Reset()
		require.NoError(t, source.internalFetch(ctx, archives[1], &target, download.NilProgress,
			2, time.Date(2024, 2, 3, 0, 0, 0, 0, time.UTC)))
		require.Contains(t, readZip(t, target.Bytes()), "BTCUSDT2024-02-01.csv 2024-02-03 00:00:00")
	}
	{
		folder := t.TempDir()
		file, err := os.Create(filepath.Join(folder, "Bybit_BTCUSDT_2024_01.zip.part"))
		require.NoError(t, err)
		require.NoError(t, source.Fetch(ctx, archives[0], file, download.NilProgress))
		require.NoError(t, file.Close())
		require.NoError(t, download.CheckZip(file.Name()))
		names, err := os.ReadDir(folder)
		require.NoError(t, err)
		require.Len(t, names, 1)
	}
	{
		empty := archives[0]
		empty.From, empty.To = download.UTCPeriod(2024, 6)
		err := source.Fetch(ctx, empty, &bytes.Buffer{}, download.NilProgress)
		require.ErrorIs(t, err, download.ErrNoArchive)
		canceled, cancel := context.WithCancel(ctx)
		cancel()
		err = source.Fetch(canceled, archives[0], &bytes.Buffer{}, download.NilProgress)
		require.ErrorContains(t, err, "context canceled")
		for _, item := range [][2]string{{"missing", "site has no file it lists"},
			{"status", "unexpected status '503"}, {"html", "failed to open gzip data"},
			{"empty", "site sent an empty file"}, {"short", "failed to receive"},
			{"list", "failed to list folder of 'BTCUSDT'"}} {
			site.set(item[0])
			err = source.Fetch(ctx, archives[0], &bytes.Buffer{}, download.NilProgress)
			require.ErrorContains(t, err, item[1], item[0])
		}
	}
}

func TestSource_Info(t *testing.T) {
	source := NewSource(http.DefaultClient, Trading, 0)
	info := source.Info()
	require.Equal(t, "bybit", info.ID)
	require.Equal(t, "bybit", info.ProviderID)
	require.Equal(t, []quote.Data{quote.DataTicks}, info.Data)
	require.Equal(t, 1, source.workers)
	from, to := source.Period(2024, 12)
	require.Equal(t, "2024-12-01T00:00:00Z", from.Format(time.RFC3339))
	require.Equal(t, "2025-01-01T00:00:00Z", to.Format(time.RFC3339))
}

func TestSource_Symbols(t *testing.T) {
	site := makeSite()
	source := startSite(t, site)
	ctx := context.Background()
	{
		symbols, err := source.Symbols(ctx, quote.DataTicks)
		require.NoError(t, err)
		require.Equal(t, []download.Symbol{{Name: "BTCUSD", Title: "BTC/USD"},
			{Name: "BTCUSDT", Title: "BTC/USDT"}, {Name: "ETHUSDT", Title: "ETH/USDT"}}, symbols)
		require.Equal(t, "PERP", title("PERP"))
		require.Equal(t, "BTC/USDC", title("BTCUSDC"))
	}
	{
		_, err := source.Symbols(ctx, quote.DataCandles)
		require.ErrorContains(t, err, "unexpected data kind 'candles'")
		site.set("list")
		_, err = source.Symbols(ctx, quote.DataTicks)
		require.ErrorContains(t, err, "failed to list symbols")
		site.set("")
		_, err = NewSource(http.DefaultClient, source.base+"/none", 1).Symbols(ctx,
			quote.DataTicks)
		require.ErrorContains(t, err, "site lists no symbols")
	}
}
