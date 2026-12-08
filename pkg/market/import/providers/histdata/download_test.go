package histdata

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/market/import/download"
	"orion.io/tools/metabox/pkg/market/quote"
)

type fakeSite struct {
	mutex    sync.Mutex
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
	case len(parts) == 1 && section == Bars:
		return self.link(section, parts[0]+"/2026/2", "") + self.link(section, parts[0]+"/2026/1",
			"") + self.link(section, parts[0]+"/2026", "<strong>2026</strong>") +
			self.link(section, parts[0]+"/2025", "<strong>2025</strong>") +
			self.link(section, parts[0]+"/2024", "<strong>2024</strong>") +
			self.link(section, "gbpusd/2023", "")
	case len(parts) == 1:
		return self.link(section, parts[0]+"/2026", "<strong>2026</strong>") +
			self.link(section, parts[0]+"/2025", "<strong>2025</strong>")
	case len(parts) == 2 && section == Ticks && parts[1] == "2026":
		return self.link(section, parts[0]+"/2026/2", "2026 / February") +
			self.link(section, parts[0]+"/2026/1", "2026 / January")
	case len(parts) == 2 && section == Ticks:
		return self.link(section, parts[0]+"/2025/12", "2025 / December") +
			self.link(section, parts[0]+"/2025/13", "bad") +
			self.link(section, parts[0]+"/2025/11", "2025 / November")
	}
	period, timeframe := strings.Join(parts[1:], ""), "T"
	if section == Bars {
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
	if request.URL.Path == GetPage {
		self.serveArchive(writer, request)
		return
	}
	section, rest, _ := strings.Cut(strings.TrimPrefix(request.URL.RawQuery, "/ascii/"), "/")
	if self.broken == "pages" || request.Header.Get("User-Agent") != download.Agent {
		http.Error(writer, "no pages", http.StatusServiceUnavailable)
	} else if self.broken == "list" {
		_, _ = fmt.Fprint(writer, "<html></html>")
	} else {
		_, _ = fmt.Fprint(writer, self.page(section, strings.FieldsFunc(rest, func(char rune) bool {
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
		_, _ = fmt.Fprint(writer, "<html>error</html>")
	case self.broken == "empty":
	case self.broken == "short":
		writer.Header().Set("Content-Length", "100")
		_, _ = fmt.Fprint(writer, download.ZipMagic)
	default:
		var buffer bytes.Buffer
		archive := zip.NewWriter(&buffer)
		name := fmt.Sprintf("DAT_ASCII_%v_%v_%v", request.PostFormValue("fxpair"),
			request.PostFormValue("timeframe"), period)
		file, _ := archive.Create(name + ".csv")
		_, _ = fmt.Fprint(file, "data of "+name)
		_ = archive.Close()
		_, _ = writer.Write(buffer.Bytes())
	}
}

func makeSite(t *testing.T) (*fakeSite, *Source) {
	site := &fakeSite{}
	server := httptest.NewServer(site)
	t.Cleanup(server.Close)
	return site, NewSource(server.Client(), server.URL+"/", 0)
}

func all(year int) bool {
	return true
}

func TestSource_Archives(t *testing.T) {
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
		require.ErrorContains(t, err, "download.Archives failed for 'EURUSD'")
		require.ErrorContains(t, err, "page lists no years")
		site.broken = "pages"
		_, err = source.Archives(ctx, quote.DataTicks, "EURUSD", all)
		require.ErrorContains(t, err, "failed to read the list of years")
		require.ErrorContains(t, err, "unexpected status '503")
	}
	{
		cancelled, cancel := context.WithCancel(ctx)
		cancel()
		_, err := source.Archives(cancelled, quote.DataTicks, "EURUSD", all)
		require.ErrorIs(t, err, context.Canceled)
	}
}

func TestSource_Fetch(t *testing.T) {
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
		err := source.Fetch(ctx, archives[0], &buffer, download.NilProgress)
		require.ErrorContains(t, err, "download.Fetch failed for "+
			"'HISTDATA_COM_ASCII_EURUSD_T_202511.zip'")
		require.ErrorContains(t, err, "site sent no zip archive")
		require.Zero(t, buffer.Len())
		site.broken = "empty"
		require.ErrorContains(t, source.Fetch(ctx, archives[0], &buffer, download.NilProgress),
			"site sent an empty file")
		site.broken = "short"
		require.ErrorContains(t, source.Fetch(ctx, archives[0], &buffer, download.NilProgress),
			"failed to receive the archive after 4 bytes")
		site.broken = "status"
		require.ErrorContains(t, source.Fetch(ctx, archives[0], &buffer, download.NilProgress),
			"unexpected status '403")
		site.broken = "token"
		err = source.Fetch(ctx, archives[0], &buffer, download.NilProgress)
		require.ErrorIs(t, err, download.ErrNoArchive)
		require.ErrorContains(t, err, "site has no archive of the period")
		site.broken = "pages"
		require.ErrorContains(t, source.Fetch(ctx, archives[0], &buffer, download.NilProgress),
			"failed to read the page of the archive")
		site.broken = ""
		archive := archives[0]
		archive.Page = strings.Replace(archive.Page, "/2025/11", "", 1)
		require.ErrorContains(t, source.Fetch(ctx, archive, &buffer, download.NilProgress),
			"page has no download form")
	}
}

func TestSource_Info(t *testing.T) {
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
		require.Equal(t, "2024-12-01T05:00:00Z", from.UTC().Format(time.RFC3339))
		require.Equal(t, "2025-01-01T05:00:00Z", to.UTC().Format(time.RFC3339))
		from, to = source.Period(2024, 0)
		require.Equal(t, "2024-01-01T05:00:00Z", from.UTC().Format(time.RFC3339))
		require.Equal(t, "2025-01-01T05:00:00Z", to.UTC().Format(time.RFC3339))
	}
}

func TestSource_Pause(t *testing.T) {
	site := &fakeSite{}
	server := httptest.NewServer(site)
	defer server.Close()
	source := NewSource(server.Client(), server.URL, 40*time.Millisecond)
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

func TestSource_Stream(t *testing.T) {
	site, source := makeSite(t)
	ctx := context.Background()
	{
		var names []string
		require.NoError(t, source.Stream(ctx, quote.DataCandles, "EURUSD", all,
			func(archive download.Archive) error {
				names = append(names, archive.Name)
				return nil
			}))
		require.Equal(t, []string{"HISTDATA_COM_ASCII_EURUSD_M1_2024.zip",
			"HISTDATA_COM_ASCII_EURUSD_M1_2025.zip", "HISTDATA_COM_ASCII_EURUSD_M1_202601.zip",
			"HISTDATA_COM_ASCII_EURUSD_M1_202602.zip"}, names)
		require.Len(t, site.requests, 3)
	}
	{
		site.requests = nil
		var names []string
		err := source.Stream(ctx, quote.DataTicks, "EURUSD", all,
			func(archive download.Archive) error {
				names = append(names, archive.Name)
				return errors.New("list is full")
			})
		require.ErrorContains(t, err, "download.Stream failed for 'EURUSD'")
		require.ErrorContains(t, err, "list is full")
		require.Equal(t, []string{"HISTDATA_COM_ASCII_EURUSD_T_202511.zip"}, names)
		require.Len(t, site.requests, 2)
	}
	{
		site.broken = "pages"
		err := source.Stream(ctx, quote.DataTicks, "EURUSD", all,
			func(archive download.Archive) error {
				return nil
			})
		require.ErrorContains(t, err, "failed to read the list of years")
	}
}

func TestSource_Symbols(t *testing.T) {
	site, source := makeSite(t)
	ctx := context.Background()
	{
		listed, err := source.Symbols(ctx, quote.DataTicks)
		require.NoError(t, err)
		require.Equal(t, []download.Symbol{{Name: "EURUSD", Title: "EUR/USD", Since: "2000/May"},
			{Name: "XAUUSD", Title: "XAU/USD", Since: "2009/March"}}, listed)
		require.Equal(t, []string{"GET /download-free-forex-historical-data/?/ascii/" +
			"tick-data-quotes"}, site.requests)
		listed, err = source.Symbols(ctx, quote.DataCandles)
		require.NoError(t, err)
		require.Len(t, listed, 2)
	}
	{
		_, err := source.Symbols(ctx, quote.Data("other"))
		require.ErrorContains(t, err, "download.Symbols failed")
		require.ErrorContains(t, err, "unexpected data kind 'other'")
		site.broken = "list"
		_, err = source.Symbols(ctx, quote.DataTicks)
		require.ErrorContains(t, err, "page lists no symbols")
		site.broken = "pages"
		_, err = source.Symbols(ctx, quote.DataTicks)
		require.ErrorContains(t, err, "failed to read the list of symbols")
	}
}
