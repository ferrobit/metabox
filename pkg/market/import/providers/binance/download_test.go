package binance

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/market/import/download"
	"orion.io/tools/metabox/pkg/market/quote"
)

// NOTE: `files` maps a key of the bucket to its content; a page of the listing holds at most
// `limit` names; `broken` breaks the listing or the files.
type fakeBucket struct {
	mutex    sync.Mutex
	files    map[string][]byte
	limit    int
	broken   string
	listings int
}

func all(year int) bool {
	return true
}

func makeZip(t *testing.T, name, text string) []byte {
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	file, err := writer.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate,
		Modified: time.Date(2025, 1, 3, 1, 2, 3, 0, time.UTC)})
	require.NoError(t, err)
	_, err = file.Write([]byte(text))
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	return buffer.Bytes()
}

func makeBucket(t *testing.T) *fakeBucket {
	result := &fakeBucket{files: map[string][]byte{}, limit: 2}
	trades, klines := "data/spot/monthly/trades/", "data/spot/monthly/klines/"
	days := "data/spot/daily/trades/BTCUSDT/BTCUSDT-trades-"
	for _, name := range []string{trades + "BTCUSDT/BTCUSDT-trades-2024-11",
		trades + "BTCUSDT/BTCUSDT-trades-2024-12", trades + "ETHBTC/ETHBTC-trades-2024-12",
		klines + "BTCUSDT/1m/BTCUSDT-1m-2024-12", days + "2024-12-31", days + "2025-01-01",
		days + "2025-01-02", days + "2025-02-01", "data/spot/daily/trades/NEWUSDC/" +
			"NEWUSDC-trades-2025-02-01", "data/spot/daily/klines/BTCUSDT/1m/BTCUSDT-1m-2025-01-01",
		trades + "bad/bad-trades-2024-12", trades + "BTCUSDT/BTCUSDT-trades-2024-13",
		trades + "BTCUSDT/BTCUSDT-trades-2024"} {
		base := name[strings.LastIndexByte(name, '/')+1:]
		result.files[name+".zip"] = makeZip(t, base+".csv", "1,2,3,4,"+base+",true,true\n")
		result.files[name+".zip.CHECKSUM"] = []byte("checksum " + base + ".zip\n")
	}
	return result
}

func (self *fakeBucket) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	switch {
	case request.Header.Get("User-Agent") != download.Agent:
		http.Error(writer, "no agent", http.StatusForbidden)
	case request.URL.Path == "/bucket" && self.broken == "list":
		http.Error(writer, "busy", http.StatusServiceUnavailable)
	case request.URL.Path == "/bucket" && self.broken == "xml":
		_, _ = fmt.Fprint(writer, "<ListBucketResult><IsTruncated>")
	case request.URL.Path == "/bucket":
		self.listings++
		self.list(writer, request)
	case self.broken == "file":
		_, _ = fmt.Fprint(writer, "<html></html>")
	case self.broken == "missing":
		http.NotFound(writer, request)
	case self.broken == "status":
		http.Error(writer, "busy", http.StatusServiceUnavailable)
	case self.broken == "empty":
	case self.broken == "short":
		writer.Header().Set("Content-Length", "100")
		_, _ = fmt.Fprint(writer, download.ZipMagic)
	case self.broken == "damaged":
		_, _ = fmt.Fprint(writer, download.ZipMagic+"damaged")
	default:
		if data, ok := self.files[strings.TrimPrefix(request.URL.Path, "/files/")]; ok {
			_, _ = writer.Write(data)
		} else {
			http.NotFound(writer, request)
		}
	}
}

func (self *fakeBucket) list(writer http.ResponseWriter, request *http.Request) {
	query := request.URL.Query()
	prefix, marker, delimiter := query.Get("prefix"), query.Get("marker"), query.Get("delimiter")
	var names []string
	for key := range self.files {
		if rest, ok := strings.CutPrefix(key, prefix); !ok {
			continue
		} else if index := strings.Index(rest, delimiter); delimiter != "" && index >= 0 {
			names = append(names, prefix+rest[:index+1])
		} else {
			names = append(names, key)
		}
	}
	slices.Sort(names)
	names = slices.DeleteFunc(slices.Compact(names), func(name string) bool {
		return name <= marker
	})
	truncated, next := len(names) > self.limit, ""
	if names = names[:min(len(names), self.limit)]; self.broken == "next" {
		truncated, names = true, nil
	} else if truncated && strings.HasSuffix(names[len(names)-1], "/") {
		next = names[len(names)-1]
	}
	var text strings.Builder
	text.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<ListBucketResult ` +
		`xmlns="http://s3.amazonaws.com/doc/2006-03-01/"><Name>data.binance.vision</Name>`)
	_, _ = fmt.Fprintf(&text, "<Prefix>%v</Prefix><Marker>%v</Marker>", prefix, marker)
	if next != "" {
		_, _ = fmt.Fprintf(&text, "<NextMarker>%v</NextMarker>", next)
	}
	_, _ = fmt.Fprintf(&text, "<MaxKeys>1000</MaxKeys><Delimiter>/</Delimiter>"+
		"<IsTruncated>%v</IsTruncated>", truncated)
	for _, name := range names {
		if strings.HasSuffix(name, "/") {
			_, _ = fmt.Fprintf(&text, "<CommonPrefixes><Prefix>%v</Prefix></CommonPrefixes>", name)
		} else {
			_, _ = fmt.Fprintf(&text, "<Contents><Key>%v</Key><LastModified>2025-01-03T01:02:03.000Z"+
				"</LastModified><ETag>&quot;0&quot;</ETag><Size>%v</Size><StorageClass>STANDARD"+
				"</StorageClass></Contents>", name, len(self.files[name]))
		}
	}
	text.WriteString("</ListBucketResult>")
	_, _ = writer.Write([]byte(text.String()))
}

func startBucket(t *testing.T, bucket *fakeBucket) *Source {
	server := httptest.NewServer(bucket)
	t.Cleanup(server.Close)
	return NewSource(server.Client(), server.URL+"/files/", server.URL+"/bucket")
}

func TestSource_Archives(t *testing.T) {
	bucket := makeBucket(t)
	source := startBucket(t, bucket)
	ctx := context.Background()
	{
		archives, err := source.Archives(ctx, quote.DataTicks, "BTCUSDT", all)
		require.NoError(t, err)
		require.Len(t, archives, 4)
		require.Equal(t, download.Archive{Symbol: "BTCUSDT", Data: quote.DataTicks, Year: 2024,
			Month: 11, Name: "BTCUSDT-trades-2024-11.zip", Page: source.files +
				"/data/spot/monthly/trades/BTCUSDT/BTCUSDT-trades-2024-11.zip",
			From: time.Date(2024, 11, 1, 0, 0, 0, 0, time.UTC),
			To:   time.Date(2024, 12, 1, 0, 0, 0, 0, time.UTC)}, archives[0])
		require.Equal(t, "BTCUSDT-trades-2024-12.zip", archives[1].Name)
		require.Equal(t, download.Archive{Symbol: "BTCUSDT", Data: quote.DataTicks, Year: 2025,
			Month: 1, Name: "BTCUSDT-trades-2025-01.zip",
			Page: source.files + "/data/spot/daily/trades/BTCUSDT/",
			From: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
			To:   time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC)}, archives[2])
		require.Equal(t, "BTCUSDT-trades-2025-02.zip", archives[3].Name)
	}
	{
		archives, err := source.Archives(ctx, quote.DataTicks, "BTCUSDT", func(year int) bool {
			return year == 2025
		})
		require.NoError(t, err)
		require.Len(t, archives, 2)
		archives, err = source.Archives(ctx, quote.DataCandles, "BTCUSDT", all)
		require.NoError(t, err)
		require.Len(t, archives, 2)
		require.Equal(t, "BTCUSDT-1m-2024-12.zip", archives[0].Name)
		require.Equal(t, source.files+"/data/spot/daily/klines/BTCUSDT/1m/", archives[1].Page)
		archives, err = source.Archives(ctx, quote.DataTicks, "NEWUSDC", all)
		require.NoError(t, err)
		require.Len(t, archives, 1)
		require.Equal(t, "NEWUSDC-trades-2025-02.zip", archives[0].Name)
	}
	{
		_, err := source.Archives(ctx, quote.DataTicks, "XAUUSD", all)
		require.ErrorContains(t, err, "symbol 'XAUUSD' is not listed")
		_, err = source.Archives(ctx, quote.DataTicks, "BTC/USDT", all)
		require.ErrorContains(t, err, "unexpected symbol 'BTC/USDT'")
		_, err = source.Archives(ctx, quote.Data("orders"), "BTCUSDT", all)
		require.ErrorContains(t, err, "unexpected data kind 'orders'")
		bucket.broken = "list"
		_, err = source.Archives(ctx, quote.DataTicks, "BTCUSDT", all)
		require.ErrorContains(t, err, "failed to list folder")
		bucket.broken = "xml"
		_, err = source.Archives(ctx, quote.DataTicks, "BTCUSDT", all)
		require.ErrorContains(t, err, "failed to decode listing")
		bucket.broken = "next"
		_, err = source.Archives(ctx, quote.DataTicks, "BTCUSDT", all)
		require.ErrorContains(t, err, "listing of the bucket does not move on")
	}
}

func TestSource_Fetch(t *testing.T) {
	bucket := makeBucket(t)
	source := startBucket(t, bucket)
	ctx := context.Background()
	archives, err := source.Archives(ctx, quote.DataTicks, "BTCUSDT", all)
	require.NoError(t, err)
	{
		var target bytes.Buffer
		var received, size int64
		require.NoError(t, source.Fetch(ctx, archives[1], &target, func(done, total int64) {
			received, size = done, total
		}))
		data := bucket.files["data/spot/monthly/trades/BTCUSDT/BTCUSDT-trades-2024-12.zip"]
		require.Equal(t, data, target.Bytes())
		require.Equal(t, int64(len(data)), received)
		require.Equal(t, received, size)
	}
	{
		var target bytes.Buffer
		var received, size int64
		require.NoError(t, source.Fetch(ctx, archives[2], &target, func(done, total int64) {
			received, size = done, total
		}))
		reader, err := zip.NewReader(bytes.NewReader(target.Bytes()), int64(target.Len()))
		require.NoError(t, err)
		require.Len(t, reader.File, 2)
		require.Equal(t, "BTCUSDT-trades-2025-01-01.csv", reader.File[0].Name)
		require.Equal(t, "BTCUSDT-trades-2025-01-02.csv", reader.File[1].Name)
		require.Equal(t, time.Date(2025, 1, 3, 1, 2, 3, 0, time.UTC), reader.File[1].Modified.UTC())
		file, err := reader.File[1].Open()
		require.NoError(t, err)
		var text bytes.Buffer
		_, err = text.ReadFrom(file)
		require.NoError(t, err)
		require.Equal(t, "1,2,3,4,BTCUSDT-trades-2025-01-02,true,true\n", text.String())
		days := "data/spot/daily/trades/BTCUSDT/BTCUSDT-trades-2025-01-0"
		require.Equal(t, int64(len(bucket.files[days+"1.zip"])+len(bucket.files[days+"2.zip"])),
			received)
		require.Equal(t, received, size)
	}
	{
		empty := archives[2]
		empty.From, empty.To = download.UTCPeriod(2025, 6)
		err := source.Fetch(ctx, empty, &bytes.Buffer{}, download.NilProgress)
		require.ErrorIs(t, err, download.ErrNoArchive)
		foreign := archives[2]
		foreign.Page = "https://other/data/"
		err = source.Fetch(ctx, foreign, &bytes.Buffer{}, download.NilProgress)
		require.ErrorContains(t, err, "unexpected page 'https://other/data/'")
		broken := archives[1]
		broken.Page = "http://bad host/file.zip"
		err = source.Fetch(ctx, broken, &bytes.Buffer{}, download.NilProgress)
		require.ErrorContains(t, err, "failed to build request")
	}
	{
		bucket.broken = "missing"
		err := source.Fetch(ctx, archives[1], &bytes.Buffer{}, download.NilProgress)
		require.ErrorIs(t, err, download.ErrNoArchive)
		err = source.Fetch(ctx, archives[2], &bytes.Buffer{}, download.NilProgress)
		require.ErrorContains(t, err, "site has no file it lists")
		bucket.broken = "file"
		err = source.Fetch(ctx, archives[1], &bytes.Buffer{}, download.NilProgress)
		require.ErrorContains(t, err, "site sent no zip archive")
		err = source.Fetch(ctx, archives[2], &bytes.Buffer{}, download.NilProgress)
		require.ErrorContains(t, err, "failed to pack day 'BTCUSDT-trades-2025-01-01.zip'")
		for _, item := range [][2]string{{"status", "unexpected status '503"},
			{"empty", "site sent an empty file"}, {"short", "failed to receive"}} {
			bucket.broken = item[0]
			err = source.Fetch(ctx, archives[1], &bytes.Buffer{}, download.NilProgress)
			require.ErrorContains(t, err, item[1], item[0])
		}
		bucket.broken = "damaged"
		err = source.Fetch(ctx, archives[2], &bytes.Buffer{}, download.NilProgress)
		require.ErrorContains(t, err, "failed to open zip archive")
		bucket.broken = "list"
		err = source.Fetch(ctx, archives[2], &bytes.Buffer{}, download.NilProgress)
		require.ErrorContains(t, err, "unexpected status '503")
	}
}

func TestSource_Info(t *testing.T) {
	source := NewSource(http.DefaultClient, Files, Bucket)
	info := source.Info()
	require.Equal(t, "binance", info.ID)
	require.Equal(t, "binance", info.ProviderID)
	require.Equal(t, "m1", info.Timeframe)
	require.Equal(t, []quote.Data{quote.DataTicks, quote.DataCandles}, info.Data)
	from, to := source.Period(2024, 12)
	require.Equal(t, "2024-12-01T00:00:00Z", from.Format(time.RFC3339))
	require.Equal(t, "2025-01-01T00:00:00Z", to.Format(time.RFC3339))
}

func TestSource_Symbols(t *testing.T) {
	bucket := makeBucket(t)
	source := startBucket(t, bucket)
	ctx := context.Background()
	{
		symbols, err := source.Symbols(ctx, quote.DataTicks)
		require.NoError(t, err)
		require.Equal(t, []download.Symbol{{Name: "BTCUSDT", Title: "BTC/USDT"},
			{Name: "ETHBTC", Title: "ETH/BTC"}, {Name: "NEWUSDC", Title: "NEW/USDC"}}, symbols)
		listings := bucket.listings
		symbols, err = source.Symbols(ctx, quote.DataTicks)
		require.NoError(t, err)
		require.Len(t, symbols, 3)
		require.Equal(t, listings, bucket.listings)
		symbols, err = source.Symbols(ctx, quote.DataCandles)
		require.NoError(t, err)
		require.Equal(t, []download.Symbol{{Name: "BTCUSDT", Title: "BTC/USDT"}}, symbols)
	}
	{
		require.Equal(t, "FDUSD", title("FDUSD"))
		require.Equal(t, "USDT/TRY", title("USDTTRY"))
		require.Equal(t, "BTC/FDUSD", title("BTCFDUSD"))
		_, err := source.Symbols(ctx, quote.Data("orders"))
		require.ErrorContains(t, err, "unexpected data kind 'orders'")
		bucket.broken = "list"
		_, err = startBucket(t, bucket).Symbols(ctx, quote.DataTicks)
		require.ErrorContains(t, err, "failed to list folder 'data/spot/monthly/trades/'")
		bucket.broken, bucket.files = "", map[string][]byte{}
		_, err = startBucket(t, bucket).Symbols(ctx, quote.DataTicks)
		require.ErrorContains(t, err, "site lists no symbols")
	}
}
