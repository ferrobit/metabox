package exness

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/market/import/download"
	"orion.io/tools/metabox/pkg/market/quote"
)

func all(year int) bool {
	return true
}

func TestSource_Archives(t *testing.T) {
	source := NewSource(http.DefaultClient, "https://archive/ticks/")
	now := time.Date(2016, 2, 10, 0, 0, 0, 0, time.UTC)
	{
		archives, err := source.internalArchives(quote.DataTicks, "EURUSD", all, now)
		require.NoError(t, err)
		require.Len(t, archives, 7)
		require.Equal(t, download.Archive{Symbol: "EURUSD", Data: quote.DataTicks, Year: 2015, Month: 8,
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

func TestSource_Fetch(t *testing.T) {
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
		case request.Header.Get("User-Agent") != download.Agent || mode == "status":
			http.Error(response, "busy", http.StatusServiceUnavailable)
		case request.URL.Path != "/ticks/EURUSD/2024/01/Exness_EURUSD_2024_01.zip":
			http.NotFound(response, request)
		case mode == "html":
			_, _ = fmt.Fprint(response, "<html></html>")
		case mode == "empty":
		case mode == "short":
			response.Header().Set("Content-Length", "100")
			_, _ = fmt.Fprint(response, download.ZipMagic)
		default:
			_, _ = response.Write(buffer.Bytes())
		}
	}))
	t.Cleanup(server.Close)
	source := NewSource(server.Client(), server.URL+"/ticks")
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
		err := source.Fetch(ctx, archives[1], &bytes.Buffer{}, download.NilProgress)
		require.ErrorIs(t, err, download.ErrNoArchive)
		for _, item := range [][2]string{{"status", "unexpected status '503 Service Unavailable'"},
			{"html", "site sent no zip archive"}, {"empty", "site sent an empty file"},
			{"short", "failed to receive the archive"}} {
			mode = item[0]
			err = source.Fetch(ctx, archives[0], &bytes.Buffer{}, download.NilProgress)
			require.ErrorContains(t, err, item[1], item[0])
		}
		broken := archives[0]
		broken.Page = "http://bad host/"
		err = source.Fetch(ctx, broken, &bytes.Buffer{}, download.NilProgress)
		require.ErrorContains(t, err, "failed to build request")
	}
}

func TestSource_Info(t *testing.T) {
	source := NewSource(http.DefaultClient, Ticks)
	info := source.Info()
	require.Equal(t, "exness", info.ID)
	require.Equal(t, "exness", info.ProviderID)
	require.Equal(t, []quote.Data{quote.DataTicks}, info.Data)
	from, to := source.Period(2024, 12)
	require.Equal(t, "2024-12-01T00:00:00Z", from.Format(time.RFC3339))
	require.Equal(t, "2025-01-01T00:00:00Z", to.Format(time.RFC3339))
}

func TestSource_Symbols(t *testing.T) {
	source := NewSource(http.DefaultClient, Ticks)
	symbols, err := source.Symbols(context.Background(), quote.DataTicks)
	require.NoError(t, err)
	require.Len(t, symbols, 28)
	require.Equal(t, download.Symbol{Name: "AUDCAD", Title: "AUD/CAD", Since: "2015/Aug"}, symbols[0])
	require.True(t, slices.IsSortedFunc(symbols, func(first, second download.Symbol) int {
		return strings.Compare(first.Name, second.Name)
	}))
	_, err = source.Symbols(context.Background(), quote.DataCandles)
	require.ErrorContains(t, err, "unexpected data kind 'candles'")
}
