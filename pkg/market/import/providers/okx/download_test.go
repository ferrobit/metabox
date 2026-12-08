package okx

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/market/import/download"
	"orion.io/tools/metabox/pkg/market/quote"
)

// NOTE: `months` and `days` list the files of a symbol for both kinds of data; `broken` breaks
// the API or the files; `limited` answers that many requests with the rate limit.
type fakeSite struct {
	mutex     sync.Mutex
	base      string
	months    map[string][]time.Time
	days      map[string][]time.Time
	broken    string
	limited   int
	histories int
	lists     int
}

func all(year int) bool {
	return true
}

func only(wanted int) func(year int) bool {
	return func(year int) bool {
		return year == wanted
	}
}

func day(year, month, number int) time.Time {
	return time.Date(year, time.Month(month), number, 0, 0, 0, 0, zone)
}

func span(from, to time.Time, months, days int) []time.Time {
	var result []time.Time
	for moment := from; !moment.After(to); moment = moment.AddDate(0, months, days) {
		result = append(result, moment)
	}
	return result
}

func makeSite(t *testing.T) (*fakeSite, *Source) {
	site := &fakeSite{months: map[string][]time.Time{
		"BTC-USDT":      span(day(2021, 9, 1), day(2026, 10, 1), 1, 0),
		"BTC-USDT-SWAP": span(day(2026, 9, 1), day(2026, 10, 1), 1, 0),
	}, days: map[string][]time.Time{
		"BTC-USDT":      span(day(2026, 11, 1), day(2026, 12, 7), 0, 1),
		"BTC-USDT-SWAP": span(day(2026, 11, 1), day(2026, 11, 2), 0, 1),
		"NEW-USDC":      span(day(2026, 12, 1), day(2026, 12, 3), 0, 1),
	}}
	server := httptest.NewServer(site)
	t.Cleanup(server.Close)
	site.base = server.URL
	return site, NewSource(server.Client(), server.URL+"/api/", time.Millisecond)
}

func makeZip(name, text string) []byte {
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	if file, err := writer.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate,
		Modified: time.Date(2026, 12, 8, 1, 2, 3, 0, time.UTC)}); err == nil {
		_, _ = file.Write([]byte(text))
	}
	_ = writer.Close()
	return buffer.Bytes()
}

func readZip(t *testing.T, data []byte) []string {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	require.NoError(t, err)
	var result []string
	for _, file := range reader.File {
		entry, err := file.Open()
		require.NoError(t, err)
		text, err := io.ReadAll(entry)
		require.NoError(t, err)
		require.NoError(t, entry.Close())
		result = append(result, file.Name+": "+string(text))
	}
	return result
}

func fileText(name string) string {
	return "instrument_name,trade_id,side,price,size,created_time,source\r\n" + name + "\r\n"
}

func (self *fakeSite) setBroken(broken string, limited int) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.broken, self.limited = broken, limited
}

func (self *fakeSite) counts() (int, int) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	return self.histories, self.lists
}

func (self *fakeSite) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	api := strings.HasPrefix(request.URL.Path, "/api/")
	switch {
	case request.Header.Get("User-Agent") != download.Agent:
		http.Error(writer, "no agent", http.StatusForbidden)
	case api && self.limited > 0 && self.limited%2 == 0:
		self.limited--
		http.Error(writer, "slow down", http.StatusTooManyRequests)
	case api && self.limited > 0:
		self.limited--
		self.answer(writer, http.StatusOK, "50011", "Too Many Requests", []any{})
	case api && self.broken == "status":
		http.Error(writer, "busy", http.StatusServiceUnavailable)
	case api && self.broken == "json":
		_, _ = fmt.Fprint(writer, `{"code":`)
	case api && self.broken == "code":
		self.answer(writer, http.StatusBadRequest, "51001", "Instrument ID does not exist", []any{})
	case api && self.broken == "data":
		self.answer(writer, http.StatusOK, CodeOK, "", map[string]any{})
	case request.URL.Path == "/api/instruments":
		self.lists++
		self.instruments(writer, request.URL.Query().Get("instType"))
	case request.URL.Path == "/api/market-data-history":
		self.histories++
		self.history(writer, request)
	case self.broken == "missing":
		http.NotFound(writer, request)
	case self.broken == "empty":
	case self.broken == "damaged":
		_, _ = fmt.Fprint(writer, download.ZipMagic+"damaged")
	case strings.HasPrefix(request.URL.Path, "/cdn/"):
		name := request.URL.Path[strings.LastIndexByte(request.URL.Path, '/')+1:]
		_, _ = writer.Write(makeZip(strings.TrimSuffix(name, ".zip")+".csv", fileText(name)))
	default:
		http.NotFound(writer, request)
	}
}

func (self *fakeSite) answer(writer http.ResponseWriter, status int, code, message string,
	data any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(map[string]any{"code": code, "msg": message, "data": data})
}

func (self *fakeSite) instruments(writer http.ResponseWriter, kind string) {
	items := []map[string]any{}
	if kind == Spot && self.broken != "nothing" {
		items = append(items, map[string]any{"instId": "NEW-USDC", "baseCcy": "NEW",
			"quoteCcy": "USDC", "listTime": strconv.FormatInt(day(2026, 11, 20).UnixMilli(), 10),
			"state": "live"}, map[string]any{"instId": "BTC-USDT", "baseCcy": "BTC",
			"quoteCcy": "USDT", "listTime": "", "state": "live"}, map[string]any{
			"instId": "PRE-USDT", "baseCcy": "PRE", "quoteCcy": "USDT", "state": "preopen"},
			map[string]any{"instId": "bad id", "state": "live"}, map[string]any{
				"instId": "BTC-USDT", "baseCcy": "BTC", "quoteCcy": "USDT", "state": "live"})
	} else if kind == Swap && self.broken != "nothing" {
		items = append(items, map[string]any{"instId": "BTC-USDT-SWAP", "instFamily": "BTC-USDT",
			"listTime": "1573000000000", "state": "live"}, map[string]any{"instId": "X-Y-SWAP",
			"state": "suspend"})
	}
	self.answer(writer, http.StatusOK, CodeOK, "", items)
}

func (self *fakeSite) history(writer http.ResponseWriter, request *http.Request) {
	query := request.URL.Query()
	moments := [2]time.Time{}
	for index, name := range [2]string{"begin", "end"} {
		milli, err := strconv.ParseInt(query.Get(name), 10, 64)
		if err != nil {
			http.Error(writer, "bad "+name, http.StatusBadRequest)
			return
		}
		moments[index] = dayStart(time.UnixMilli(milli))
	}
	symbol, kind, period := query.Get("instIdList"), "trades", query.Get("dateAggrType")
	if query.Get("instType") == Swap {
		symbol = query.Get("instFamilyList") + SwapSuffix
	} else if query.Get("instType") != Spot || query.Has("instFamilyList") {
		symbol = ""
	}
	if query.Get("module") == "2" {
		kind = "candlesticks"
	}
	files, layout, folder := self.days[symbol], "2006-01-02", "daily"
	if period == Monthly {
		files, layout, folder = self.months[symbol], MonthLayout, "monthly"
	}
	if period == Monthly && moments[1].After(moments[0].AddDate(0, MaxMonths-1, 0)) ||
		period == Daily && moments[1].After(moments[0].AddDate(0, 0, MaxDays-1)) {
		self.answer(writer, http.StatusBadRequest, "50076", "interval too long", []any{})
		return
	}
	details := []map[string]any{}
	for _, moment := range slices.Backward(files) {
		if moment.Before(moments[0]) || moment.After(moments[1]) {
			continue
		}
		name := fmt.Sprintf("%v-%v-%v.zip", symbol, kind, moment.Format(layout))
		date := strconv.FormatInt(moment.UnixMilli(), 10)
		if self.broken == "date" {
			date = "x"
		}
		details = append(details, map[string]any{"dateTs": date, "filename": name,
			"sizeMB": "0.01", "url": self.base + "/cdn/" + folder + "/" + name + "?v=1001"})
		if strings.HasSuffix(symbol, SwapSuffix) {
			details = append(details, map[string]any{"dateTs": date, "filename": "BTC-USDT-" +
				"250101-" + kind + "-x.zip", "sizeMB": "0.01", "url": self.base + "/cdn/other.zip"})
		}
	}
	self.answer(writer, http.StatusOK, CodeOK, "", []any{map[string]any{"dateAggrType": period,
		"details": []any{map[string]any{"groupDetails": details, "instId": symbol}}}})
}

func TestSource_Archives(t *testing.T) {
	site, source := makeSite(t)
	ctx, now := context.Background(), day(2026, 12, 8).Add(15*time.Hour)
	{
		archives, err := source.internalArchives(ctx, quote.DataTicks, "BTC-USDT", all, now)
		require.NoError(t, err)
		require.Len(t, archives, 64)
		require.Equal(t, download.Archive{Symbol: "BTC-USDT", Data: quote.DataTicks, Year: 2021,
			Month: 9, Name: "BTC-USDT-trades-2021-09.zip", Page: site.base +
				"/cdn/monthly/BTC-USDT-trades-2021-09.zip?v=1001",
			From: time.Date(2021, 8, 31, 16, 0, 0, 0, time.UTC),
			To:   time.Date(2021, 9, 30, 16, 0, 0, 0, time.UTC)}, archives[0])
		require.Equal(t, "BTC-USDT-trades-2026-10.zip", archives[61].Name)
		require.Equal(t, "BTC-USDT-trades-2026-11.zip", archives[62].Name)
		require.Equal(t, source.address(quote.DataTicks, "BTC-USDT", Daily, day(2026, 11, 1),
			day(2026, 11, 10)), archives[62].Page)
		require.Contains(t, archives[62].Page, "instIdList=BTC-USDT")
		require.Equal(t, download.Archive{Symbol: "BTC-USDT", Data: quote.DataTicks, Year: 2026,
			Month: 12, Name: "BTC-USDT-trades-2026-12.zip", Page: source.address(quote.DataTicks,
				"BTC-USDT", Daily, day(2026, 12, 1), day(2026, 12, 10)),
			From: time.Date(2026, 11, 30, 16, 0, 0, 0, time.UTC),
			To:   time.Date(2026, 12, 31, 16, 0, 0, 0, time.UTC)}, archives[63])
		histories, _ := site.counts()
		require.Equal(t, 7, histories)
	}
	{
		archives, err := source.internalArchives(ctx, quote.DataCandles, "BTC-USDT", only(2026),
			now)
		require.NoError(t, err)
		require.Len(t, archives, 12)
		require.Equal(t, "BTC-USDT-candlesticks-2026-01.zip", archives[0].Name)
		require.Equal(t, "BTC-USDT-candlesticks-2026-12.zip", archives[11].Name)
		histories, _ := site.counts()
		require.Equal(t, 9, histories)
		archives, err = source.internalArchives(ctx, quote.DataTicks, "BTC-USDT", only(2023), now)
		require.NoError(t, err)
		require.Len(t, archives, 12)
		require.Equal(t, 2023, archives[0].Year)
		require.Equal(t, 1, archives[0].Month)
		histories, _ = site.counts()
		require.Equal(t, 12, histories)
		archives, err = source.internalArchives(ctx, quote.DataTicks, "BTC-USDT", only(2021),
			day(2021, 9, 20))
		require.NoError(t, err)
		require.Len(t, archives, 1)
		require.Equal(t, site.base+"/cdn/monthly/BTC-USDT-trades-2021-09.zip?v=1001",
			archives[0].Page)
	}
	{
		archives, err := source.internalArchives(ctx, quote.DataTicks, "BTC-USDT-SWAP", all, now)
		require.NoError(t, err)
		require.Len(t, archives, 4)
		require.Equal(t, "BTC-USDT-SWAP-trades-2026-09.zip", archives[0].Name)
		require.Equal(t, "BTC-USDT-SWAP-trades-2026-12.zip", archives[3].Name)
		require.Contains(t, archives[3].Page, "instFamilyList=BTC-USDT")
		require.Contains(t, archives[3].Page, "instType=SWAP")
		archives, err = source.internalArchives(ctx, quote.DataTicks, "NEW-USDC", all, now)
		require.NoError(t, err)
		require.Len(t, archives, 3)
		require.Equal(t, "NEW-USDC-trades-2026-10.zip", archives[0].Name)
		archives, err = source.Archives(ctx, quote.DataTicks, "BTC-USDT", func(year int) bool {
			return false
		})
		require.NoError(t, err)
		require.Empty(t, archives)
	}
	{
		_, err := source.Archives(ctx, quote.DataTicks, "BTCUSDT", all)
		require.ErrorContains(t, err, "unexpected symbol 'BTCUSDT'")
		_, err = source.Archives(ctx, quote.Data("orders"), "BTC-USDT", all)
		require.ErrorContains(t, err, "unexpected data kind 'orders'")
		site.setBroken("code", 0)
		_, err = source.Archives(ctx, quote.DataTicks, "BTC-USDT", all)
		require.ErrorContains(t, err, "failed to list months of 'BTC-USDT'")
		require.ErrorContains(t, err, "site answered code '51001'")
		site.setBroken("date", 0)
		_, err = source.Archives(ctx, quote.DataTicks, "BTC-USDT", all)
		require.ErrorContains(t, err, "as date of 'BTC-USDT-trades-")
	}
}

func TestSource_Call(t *testing.T) {
	site, source := makeSite(t)
	ctx, now := context.Background(), day(2026, 12, 8)
	{
		site.setBroken("", 2)
		archives, err := source.internalArchives(ctx, quote.DataTicks, "NEW-USDC", all, now)
		require.NoError(t, err)
		require.Len(t, archives, 3)
		site.setBroken("", 3)
		_, err = source.internalArchives(ctx, quote.DataTicks, "NEW-USDC", all, now)
		require.ErrorContains(t, err, "site limits the rate of requests")
		site.setBroken("", 4)
		_, err = source.internalArchives(ctx, quote.DataTicks, "NEW-USDC", all, now)
		require.ErrorContains(t, err, "site limits the rate of requests")
	}
	{
		site.setBroken("status", 0)
		_, err := source.internalArchives(ctx, quote.DataTicks, "NEW-USDC", all, now)
		require.ErrorContains(t, err, "unexpected status '503 Service Unavailable'")
		site.setBroken("json", 0)
		_, err = source.internalArchives(ctx, quote.DataTicks, "NEW-USDC", all, now)
		require.ErrorContains(t, err, "failed to decode answer")
		site.setBroken("data", 0)
		_, err = source.internalArchives(ctx, quote.DataTicks, "NEW-USDC", all, now)
		require.ErrorContains(t, err, "failed to decode data")
	}
	{
		site.setBroken("", 0)
		slow := NewSource(source.client, source.api, time.Hour)
		require.NoError(t, slow.wait(ctx, time.Hour))
		canceled, cancel := context.WithCancel(ctx)
		cancel()
		_, err := slow.internalArchives(canceled, quote.DataTicks, "NEW-USDC", all, now)
		require.ErrorIs(t, err, context.Canceled)
		slow = NewSource(source.client, source.api, 0)
		site.setBroken("", 1)
		retried, stop := context.WithTimeout(ctx, 20*time.Millisecond)
		defer stop()
		slow.pause = time.Hour
		slow.last = time.Now().Add(-time.Hour)
		_, err = slow.internalArchives(retried, quote.DataTicks, "NEW-USDC", all, now)
		require.ErrorIs(t, err, context.DeadlineExceeded)
		bad := NewSource(source.client, "http://bad\x7f", 0)
		_, err = bad.internalArchives(ctx, quote.DataTicks, "NEW-USDC", all, now)
		require.ErrorContains(t, err, "failed to build request")
		closed := NewSource(source.client, "http://127.0.0.1:1", 0)
		_, err = closed.internalArchives(ctx, quote.DataTicks, "NEW-USDC", all, now)
		require.ErrorContains(t, err, "failed to request")
	}
}

func TestSource_Fetch(t *testing.T) {
	site, source := makeSite(t)
	ctx, now := context.Background(), day(2026, 12, 8).Add(15*time.Hour)
	archives, err := source.internalArchives(ctx, quote.DataTicks, "BTC-USDT", all, now)
	require.NoError(t, err)
	{
		var buffer bytes.Buffer
		received, size := int64(0), int64(0)
		require.NoError(t, source.Fetch(ctx, archives[61], &buffer, func(done, total int64) {
			received, size = done, total
		}))
		require.Equal(t, []string{"BTC-USDT-trades-2026-10.csv: " +
			fileText("BTC-USDT-trades-2026-10.zip")}, readZip(t, buffer.Bytes()))
		require.Equal(t, int64(buffer.Len()), received)
		require.Equal(t, received, size)
	}
	{
		folder := t.TempDir()
		file, err := os.Create(filepath.Join(folder, "BTC-USDT-trades-2026-11.zip.part"))
		require.NoError(t, err)
		received, size := int64(0), int64(0)
		require.NoError(t, source.internalFetch(ctx, archives[62], file, func(done, total int64) {
			received, size = done, total
		}, now))
		require.NoError(t, file.Close())
		data, err := os.ReadFile(file.Name())
		require.NoError(t, err)
		entries := readZip(t, data)
		require.Len(t, entries, 30)
		require.Equal(t, "BTC-USDT-trades-2026-11-01.csv: "+fileText(
			"BTC-USDT-trades-2026-11-01.zip"), entries[0])
		require.True(t, strings.HasPrefix(entries[29], "BTC-USDT-trades-2026-11-30.csv: "))
		require.Equal(t, int64(30*10485), size)
		require.Greater(t, received, int64(30*100))
		names, err := filepath.Glob(filepath.Join(folder, "*"))
		require.NoError(t, err)
		require.Equal(t, []string{file.Name()}, names)
		var buffer bytes.Buffer
		require.NoError(t, source.internalFetch(ctx, archives[63], &buffer,
			download.NilProgress, now))
		require.Len(t, readZip(t, buffer.Bytes()), 7)
		buffer.Reset()
		require.NoError(t, source.internalFetch(ctx, archives[63], &buffer,
			download.NilProgress, day(2026, 12, 2)))
		require.Len(t, readZip(t, buffer.Bytes()), 2)
	}
	{
		other, err := source.internalArchives(ctx, quote.DataCandles, "NEW-USDC", all, now)
		require.NoError(t, err)
		err = source.internalFetch(ctx, other[0], io.Discard, download.NilProgress, now)
		require.ErrorIs(t, err, download.ErrNoArchive)
		var buffer bytes.Buffer
		require.NoError(t, source.internalFetch(ctx, other[2], &buffer, download.NilProgress, now))
		require.Equal(t, []string{"NEW-USDC-candlesticks-2026-12-01.csv: " +
			fileText("NEW-USDC-candlesticks-2026-12-01.zip"), "NEW-USDC-candlesticks-2026-12-02.csv: " +
			fileText("NEW-USDC-candlesticks-2026-12-02.zip"), "NEW-USDC-candlesticks-2026-12-03.csv: " +
			fileText("NEW-USDC-candlesticks-2026-12-03.zip")}, readZip(t, buffer.Bytes()))
	}
	{
		site.setBroken("missing", 0)
		err := source.Fetch(ctx, archives[61], io.Discard, download.NilProgress)
		require.ErrorIs(t, err, download.ErrNoArchive)
		err = source.internalFetch(ctx, archives[63], io.Discard, download.NilProgress, now)
		require.ErrorContains(t, err, "site has no file it lists")
		site.setBroken("damaged", 0)
		err = source.internalFetch(ctx, archives[63], io.Discard, download.NilProgress, now)
		require.ErrorContains(t, err, "failed to open zip archive")
		site.setBroken("empty", 0)
		err = source.Fetch(ctx, archives[61], io.Discard, download.NilProgress)
		require.ErrorContains(t, err, "site sent an empty file")
		site.setBroken("code", 0)
		err = source.internalFetch(ctx, archives[63], io.Discard, download.NilProgress, now)
		require.ErrorContains(t, err, "failed to list days of 'BTC-USDT-trades-2026-12.zip'")
		site.setBroken("", 0)
	}
	{
		archive := archives[63]
		archive.Page = "%zz"
		err := source.Fetch(ctx, archive, io.Discard, download.NilProgress)
		require.ErrorContains(t, err, "failed to parse page '%zz'")
		archive.Page, archive.Symbol = archives[63].Page, "bad"
		err = source.Fetch(ctx, archive, io.Discard, download.NilProgress)
		require.ErrorContains(t, err, "unexpected symbol 'bad'")
		archive = archives[61]
		archive.Page = site.base + "/status.zip"
		err = source.Fetch(ctx, archive, io.Discard, download.NilProgress)
		require.ErrorIs(t, err, download.ErrNoArchive)
		archive.Page = site.base + "/api/x.zip"
		site.setBroken("status", 0)
		err = source.Fetch(ctx, archive, io.Discard, download.NilProgress)
		require.ErrorContains(t, err, "unexpected status '503 Service Unavailable'")
		site.setBroken("", 0)
		folder := t.TempDir()
		file, err := os.Create(filepath.Join(folder, "gone.part"))
		require.NoError(t, err)
		require.NoError(t, os.RemoveAll(folder))
		err = source.internalFetch(ctx, archives[63], file, download.NilProgress, now)
		require.ErrorContains(t, err, "failed to create temporary file")
		require.NoError(t, file.Close())
		err = source.internalFetch(ctx, archives[63], failWriter{}, download.NilProgress, now)
		require.ErrorContains(t, err, "failed to close archive")
	}
}

type failWriter struct{}

func (self failWriter) Write(data []byte) (int, error) {
	return 0, io.ErrClosedPipe
}

func TestSource_Info(t *testing.T) {
	_, source := makeSite(t)
	info := source.Info()
	require.Equal(t, ID, info.ID)
	require.Equal(t, ID, info.ProviderID)
	require.Equal(t, []quote.Data{quote.DataTicks, quote.DataCandles}, info.Data)
	require.Equal(t, "m1", info.Timeframe)
	from, to := source.Period(2025, 12)
	require.Equal(t, time.Date(2025, 11, 30, 16, 0, 0, 0, time.UTC), from)
	require.Equal(t, time.Date(2025, 12, 31, 16, 0, 0, 0, time.UTC), to)
	from, to = source.Period(2025, 0)
	require.Equal(t, time.Date(2024, 12, 31, 16, 0, 0, 0, time.UTC), from)
	require.Equal(t, time.Date(2025, 12, 31, 16, 0, 0, 0, time.UTC), to)
	require.Equal(t, "1764561600000", stamp(day(2025, 12, 1)))
}

func TestSource_Symbols(t *testing.T) {
	site, source := makeSite(t)
	ctx := context.Background()
	{
		symbols, err := source.Symbols(ctx, quote.DataTicks)
		require.NoError(t, err)
		require.Equal(t, []download.Symbol{
			{Name: "BTC-USDT", Title: "BTC/USDT", Since: "2021/Sep"},
			{Name: "BTC-USDT-SWAP", Title: "BTC/USDT swap", Since: "2021/Sep"},
			{Name: "NEW-USDC", Title: "NEW/USDC", Since: "2026/Nov"},
			{Name: "X-Y-SWAP", Title: "X-Y-SWAP", Since: "2021/Sep"},
		}, symbols)
		symbols, err = source.Symbols(ctx, quote.DataCandles)
		require.NoError(t, err)
		require.Len(t, symbols, 4)
		_, lists := site.counts()
		require.Equal(t, 2, lists)
		_, err = source.Symbols(ctx, quote.Data("orders"))
		require.ErrorContains(t, err, "unexpected data kind 'orders'")
	}
	{
		_, fresh := makeSite(t)
		fresh.api = source.api
		site.setBroken("nothing", 0)
		_, err := fresh.Symbols(ctx, quote.DataTicks)
		require.ErrorContains(t, err, "site lists no symbols")
		site.setBroken("status", 0)
		_, err = fresh.Symbols(ctx, quote.DataTicks)
		require.ErrorContains(t, err, "failed to list instruments 'SPOT'")
	}
}
