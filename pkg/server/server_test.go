package server

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ferrobit/go-series"
	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/catalog"
	"orion.io/tools/metabox/pkg/config"
	"orion.io/tools/metabox/pkg/desk"
	"orion.io/tools/metabox/pkg/log"
	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/import/download"
	"orion.io/tools/metabox/pkg/market/import/providers"
	"orion.io/tools/metabox/pkg/market/import/providers/histdata"
	"orion.io/tools/metabox/pkg/market/import/symbols"
	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/synapse"
)

const ticks = "<DATE>\t<TIME>\t<BID>\t<ASK>\n" +
	"2024.01.02\t00:00:00.100\t1.10372\t1.10379\n" +
	"2024.01.02\t00:00:00.200\t1.10373\t1.10380\n"

type stubSource struct {
	download.Source
}

var _ download.Source = stubSource{}

func (self stubSource) Symbols(ctx context.Context, data quote.Data) ([]download.Symbol, error) {
	return []download.Symbol{{Name: "EURUSD", Title: "EUR/USD", Since: "2000/May"}}, nil
}

func (self stubSource) Archives(ctx context.Context, data quote.Data, symbol string,
	need func(year int) bool) ([]download.Archive, error) {
	return nil, nil
}

func doRequest(t *testing.T, method, url, body string) (int, string) {
	request, err := http.NewRequest(method, url, strings.NewReader(body))
	require.NoError(t, err)
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	defer func() { require.NoError(t, response.Body.Close()) }()
	data, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	return response.StatusCode, string(data)
}

func floats(t *testing.T, body string) []float64 {
	require.Zero(t, len(body)%8)
	result := make([]float64, len(body)/8)
	for index := range result {
		result[index] = math.Float64frombits(binary.LittleEndian.Uint64([]byte(body[index*8:])))
	}
	return result
}

func makeDictionary(t *testing.T) *symbols.Database {
	dictionary, err := symbols.LoadFrom(t.TempDir())
	require.NoError(t, err)
	return dictionary
}

func makeTerminals(t *testing.T, library *catalog.Catalog) *desk.Manager {
	terminals, err := desk.NewManager(library, "")
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, terminals.Close())
	})
	return terminals
}

func waitImport(t *testing.T, url, request string) catalog.JobStatus {
	status, body := doRequest(t, "POST", url+"/api/import/run", request)
	require.Equal(t, http.StatusAccepted, status)
	var result catalog.JobStatus
	require.NoError(t, json.Unmarshal([]byte(body), &result))
	jobURL := url + "/api/import/jobs/" + strconv.Itoa(result.ID)
	for range 500 {
		status, body = doRequest(t, "GET", jobURL, "")
		require.Equal(t, http.StatusOK, status)
		if require.NoError(t, json.Unmarshal([]byte(body), &result)); result.State !=
			catalog.JobRunning {
			return result
		}
		time.Sleep(10 * time.Millisecond)
	}
	require.Fail(t, "import did not finish")
	return result
}

func TestNewHandler_About(t *testing.T) {
	library := catalog.NewCatalog(t.TempDir())
	defer library.Free()
	server := httptest.NewServer(NewHandler(library, makeDictionary(t), makeTerminals(t, library)))
	defer server.Close()
	status, body := doRequest(t, "GET", server.URL+"/api/about", "")
	require.Equal(t, http.StatusOK, status)
	var record aboutRecord
	require.NoError(t, json.Unmarshal([]byte(body), &record))
	require.Equal(t, Version, record.Version)
	require.True(t, strings.HasPrefix(record.Go, "go"))
	require.Contains(t, record.System, "/")
	require.NotNil(t, record.Modules)
	require.True(t, slices.IsSortedFunc(record.Modules, func(first, second moduleRecord) int {
		return strings.Compare(first.Path, second.Path)
	}))
}

func TestNewHandler_API(t *testing.T) {
	library := catalog.NewCatalog(t.TempDir())
	defer library.Free()
	server := httptest.NewServer(NewHandler(library, makeDictionary(t), makeTerminals(t, library)))
	defer server.Close()
	api := server.URL + "/api/test/providers"
	{
		status, body := doRequest(t, "GET", api, "")
		require.Equal(t, http.StatusOK, status)
		require.JSONEq(t, "[]", body)
	}
	{
		status, body := doRequest(t, "POST", api, `{"name":"MT5"}`)
		require.Equal(t, http.StatusCreated, status)
		require.JSONEq(t, `{"name":"mt5"}`, body)
		status, _ = doRequest(t, "POST", api, `{"name":"mt5"}`)
		require.Equal(t, http.StatusConflict, status)
		status, _ = doRequest(t, "POST", api, `{"name":"a/b"}`)
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "POST", api, `{`)
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "GET", server.URL+"/api/other/providers", "")
		require.Equal(t, http.StatusBadRequest, status)
	}
	{
		status, body := doRequest(t, "POST", api+"/mt5/symbols?name=EURUSD", ticks)
		require.Equal(t, http.StatusCreated, status)
		require.JSONEq(t, `{"name":"EURUSD","count":2,"format":"metatrader5","data":"ticks"}`, body)
		status, _ = doRequest(t, "POST", api+"/missing/symbols?name=eurusd", ticks)
		require.Equal(t, http.StatusNotFound, status)
		status, body = doRequest(t, "GET", api, "")
		require.Equal(t, http.StatusOK, status)
		require.JSONEq(t, `[{"name":"mt5","symbols":["EURUSD"]}]`, body)
	}
	{
		status, body := doRequest(t, "GET", api+"/mt5/symbols/eurusd/quotes?count=1&format=json",
			"")
		require.Equal(t, http.StatusOK, status)
		var records []quoteRecord
		require.NoError(t, json.Unmarshal([]byte(body), &records))
		require.Equal(t, []quoteRecord{{Time: 1704153600100000, Bid: 1.10372, Ask: 1.10379}},
			records)
		status, body = doRequest(t, "GET", api+"/mt5/symbols/eurusd/quotes?from=1704153600100001"+
			"&format=json", "")
		require.Equal(t, http.StatusOK, status)
		require.NoError(t, json.Unmarshal([]byte(body), &records))
		require.Len(t, records, 1)
		for _, query := range []string{"?from=x", "?count=0", "?count=x"} {
			status, _ = doRequest(t, "GET", api+"/mt5/symbols/eurusd/quotes"+query, "")
			require.Equal(t, http.StatusBadRequest, status)
		}
		status, _ = doRequest(t, "GET", api+"/mt5/symbols/missing/quotes", "")
		require.Equal(t, http.StatusNotFound, status)
		status, body = doRequest(t, "GET", api+"/mt5/symbols/eurusd/quotes", "")
		require.Equal(t, http.StatusOK, status)
		require.Equal(t, []float64{1704153600100, 1.10372, 1.10379, 1704153600200, 1.10373,
			1.10380}, floats(t, body))
	}
	{
		bars := "20240101 170000;1.1;1.2;1.0;1.15;0\n20240101 170100;1.15;1.3;1.1;1.2;0\n"
		status, body := doRequest(t, "POST", api+"/mt5/symbols?name=EURUSD&file=bars.csv", bars)
		require.Equal(t, http.StatusCreated, status)
		require.JSONEq(t, `{"name":"EURUSD.m1","count":2,"format":"histdata-bars",`+
			`"data":"candles"}`, body)
		status, body = doRequest(t, "GET", api+"/mt5/symbols/eurusd.m1", "")
		require.Equal(t, http.StatusOK, status)
		var info catalog.SymbolInfo
		require.NoError(t, json.Unmarshal([]byte(body), &info))
		require.Equal(t, filepath.Join(library.Root(), "test", "mt5", "eurusd.m1"),
			info.Database.Path)
		require.Equal(t, int64(2), info.Database.Records)
		require.Equal(t, 1, info.Database.Files)
		require.Len(t, info.Database.UUID, 36)
		require.False(t, info.Database.Modified.IsZero())
		info.Database = catalog.DatabaseInfo{}
		require.Equal(t, catalog.SymbolInfo{Name: "EURUSD.m1", Data: quote.DataCandles,
			Timeframe: "m1", First: 1704146400, Count: 2, Intervals: []string{"m1"}}, info)
		require.Contains(t, body, `"count":2,`)
		require.Contains(t, body, `"compressionLevel":"`)
		status, body = doRequest(t, "GET", api+"/mt5/symbols/eurusd.m1/candles?from=1704146401"+
			"&format=json", "")
		require.Equal(t, http.StatusOK, status)
		require.JSONEq(t, `[{"time":1704146460,"open":1.15,"high":1.3,"low":1.1,"close":1.2}]`,
			body)
		status, body = doRequest(t, "GET", api+"/mt5/symbols/eurusd", "")
		require.Equal(t, http.StatusOK, status)
		require.NoError(t, json.Unmarshal([]byte(body), &info))
		info.Database = catalog.DatabaseInfo{}
		require.Equal(t, catalog.SymbolInfo{Name: "EURUSD", Data: quote.DataTicks,
			First: 1704153600100000, Count: 2, Intervals: []string{"m1", "m5", "m15", "m30", "h1",
				"h4", "d1", "w1", "mn1"}}, info)
		status, body = doRequest(t, "GET", api+"/mt5/symbols/eurusd.m1/candles?index=7", "")
		require.Equal(t, http.StatusOK, status)
		require.Equal(t, []float64{1704146400000, 7, 1.1, 1.15, 1.0, 1.2, 1704146460000, 8, 1.15,
			1.2, 1.1, 1.3}, floats(t, body))
		status, body = doRequest(t, "GET", api+"/mt5/symbols/eurusd/candles?timeframe=h1", "")
		require.Equal(t, http.StatusOK, status)
		require.Equal(t, []float64{1704153600000, 0, 1.10372, 1.10373, 1.10372, 1.10373},
			floats(t, body))
		status, body = doRequest(t, "GET", api+"/mt5/symbols/eurusd/candles?timeframe=m1"+
			"&format=json", "")
		require.Equal(t, http.StatusOK, status)
		require.JSONEq(t, `[{"time":1704153600,"open":1.10372,"high":1.10373,"low":1.10372,`+
			`"close":1.10373}]`, body)
		for _, query := range []string{"", "?timeframe=x1", "?timeframe=m5&index=x",
			"?index=99999999999999"} {
			status, _ = doRequest(t, "GET", api+"/mt5/symbols/eurusd/candles"+query, "")
			require.Equal(t, http.StatusBadRequest, status, query)
		}
		status, _ = doRequest(t, "GET", api+"/mt5/symbols/eurusd.m1/candles?timeframe=m5", "")
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "GET", api+"/mt5/symbols/eurusd.m1/candles?count=x", "")
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "GET", api+"/mt5/symbols/missing/candles", "")
		require.Equal(t, http.StatusNotFound, status)
		status, _ = doRequest(t, "GET", api+"/mt5/symbols/missing", "")
		require.Equal(t, http.StatusNotFound, status)
	}
	{
		status, body := doRequest(t, "GET", api+"/mt5/symbols/eurusd/range", "")
		require.Equal(t, http.StatusOK, status)
		require.JSONEq(t, `{"first":1704153600100000,"last":1704153600200000}`, body)
		status, body = doRequest(t, "GET", api+"/mt5/symbols/eurusd.m1/range", "")
		require.Equal(t, http.StatusOK, status)
		require.JSONEq(t, `{"first":1704146400,"last":1704146460}`, body)
		status, _ = doRequest(t, "GET", api+"/mt5/symbols/missing/range", "")
		require.Equal(t, http.StatusNotFound, status)
	}
	{
		gaps := api + "/mt5/symbols/eurusd/gaps"
		response, err := http.Get(gaps + "?least=100000")
		require.NoError(t, err)
		body, err := io.ReadAll(response.Body)
		require.NoError(t, err)
		require.NoError(t, response.Body.Close())
		require.Equal(t, http.StatusOK, response.StatusCode)
		require.Equal(t, "100000", response.Header.Get(GapHeader))
		require.Equal(t, GapFields, response.Header.Get(FieldsHeader))
		require.Equal(t, []float64{1704153600100, 1704153600200}, floats(t, string(body)))
		status, text := doRequest(t, "GET", gaps+"?least=100000&format=json", "")
		require.Equal(t, http.StatusOK, status)
		require.JSONEq(t, `[{"start":1704153600100000,"end":1704153600200000}]`, text)
		status, text = doRequest(t, "GET", gaps+"?least=100001&format=json", "")
		require.Equal(t, http.StatusOK, status)
		require.JSONEq(t, `[]`, text)
		for _, query := range []string{"", "?least=x", "?least=1"} {
			status, _ = doRequest(t, "GET", gaps+query, "")
			require.Equal(t, http.StatusBadRequest, status, query)
		}
		status, _ = doRequest(t, "GET", api+"/mt5/symbols/eurusd.m1/gaps?least=100000", "")
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "GET", api+"/mt5/symbols/missing/gaps?least=100000", "")
		require.Equal(t, http.StatusNotFound, status)
	}
	{
		quotes := api + "/mt5/symbols/eurusd/quotes?from=1704153600000000"
		response, err := http.Get(quotes + "&to=1704153601000000&step=1000000")
		require.NoError(t, err)
		body, err := io.ReadAll(response.Body)
		require.NoError(t, err)
		require.NoError(t, response.Body.Close())
		require.Equal(t, http.StatusOK, response.StatusCode)
		require.Equal(t, "2", response.Header.Get(RecordsHeader))
		require.Equal(t, QuoteFields, response.Header.Get(FieldsHeader))
		require.Equal(t, []float64{1704153600100, 1.10372, 1.10379, 1704153600200, 1.10373,
			1.10380}, floats(t, string(body)))
		status, text := doRequest(t, "GET", quotes+"&to=1704153600200000&step=50000&format=json", "")
		require.Equal(t, http.StatusOK, status)
		require.JSONEq(t, `[{"time":1704153600100000,"bid":1.10372,"ask":1.10379}]`, text)
		for _, query := range []string{"&step=1000", "&to=x&step=1000", "&to=1704153601000000&step=0",
			"&to=1704153601000000&step=x", "&to=1704153601000000&step=1",
			"&to=1704153600000000&step=1000"} {
			status, _ = doRequest(t, "GET", quotes+query, "")
			require.Equal(t, http.StatusBadRequest, status, query)
		}
		status, _ = doRequest(t, "GET", api+"/mt5/symbols/eurusd.m1/quotes?from=0&to=9&step=1", "")
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "GET", api+"/mt5/symbols/missing/quotes?from=0&to=9&step=1", "")
		require.Equal(t, http.StatusNotFound, status)
	}
}

func TestNewHandler_Database(t *testing.T) {
	root := t.TempDir()
	library := catalog.NewCatalog(root)
	defer library.Free()
	server := httptest.NewServer(NewHandler(library, makeDictionary(t), makeTerminals(t, library)))
	defer server.Close()
	api := server.URL + "/api/settings/database"
	{
		status, body := doRequest(t, "GET", api, "")
		require.Equal(t, http.StatusOK, status)
		var record databaseRecord
		require.NoError(t, json.Unmarshal([]byte(body), &record))
		require.Equal(t, root, record.DataPath)
		require.Equal(t, config.DefaultDatabase(), record.Database)
		require.Equal(t, config.DefaultDatabase(), record.Defaults)
		require.Equal(t, config.DefaultLevels(), record.Levels)
		require.Equal(t, config.DefaultBenchmarkSize(), record.Benchmark)
		require.Equal(t, config.Options(), record.Options)
		require.Positive(t, record.Cores)
	}
	{
		database := config.DefaultDatabase()
		database.PageSize, database.Prefetch = 8<<20, 4
		database.Filters[string(quote.DataTicks)] = series.FilterKeyColumn
		target := t.TempDir()
		data, err := json.Marshal(databaseUpdate{DataPath: target, Database: database})
		require.NoError(t, err)
		status, body := doRequest(t, "PUT", api, string(data))
		require.Equal(t, http.StatusOK, status)
		var record databaseRecord
		require.NoError(t, json.Unmarshal([]byte(body), &record))
		require.Equal(t, target, record.DataPath)
		require.Equal(t, database, record.Database)
		require.Equal(t, database, library.Database())
		status, _ = doRequest(t, "PUT", api, "{")
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "PUT", api, `{"dataPath":"`+target+`","database":{}}`)
		require.Equal(t, http.StatusBadRequest, status)
		bad := database.Clone()
		bad.Filters[string(quote.DataCandles)] = 9
		data, err = json.Marshal(databaseUpdate{DataPath: target, Database: bad})
		require.NoError(t, err)
		status, body = doRequest(t, "PUT", api, string(data))
		require.Equal(t, http.StatusBadRequest, status)
		require.Contains(t, body, "unsupported filter (9)")
		data, err = json.Marshal(databaseUpdate{DataPath: "relative", Database: database})
		require.NoError(t, err)
		status, _ = doRequest(t, "PUT", api, string(data))
		require.Equal(t, http.StatusBadRequest, status)
	}
	{
		benchmark := server.URL + "/api/database/benchmark"
		status, _ := doRequest(t, "GET", benchmark, "")
		require.Equal(t, http.StatusNotFound, status)
		status, _ = doRequest(t, "POST", benchmark+"/cancel", "")
		require.Equal(t, http.StatusNotFound, status)
		status, _ = doRequest(t, "POST", benchmark, "{")
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "POST", benchmark, `{"database":{}}`)
		require.Equal(t, http.StatusBadRequest, status)
		data, err := json.Marshal(catalog.BenchmarkRequest{Database: config.DefaultDatabase(),
			DataSize: catalog.MinBenchmarkData})
		require.NoError(t, err)
		status, _ = doRequest(t, "POST", benchmark, string(data))
		require.Equal(t, http.StatusAccepted, status)
		status, _ = doRequest(t, "POST", benchmark, string(data))
		require.Equal(t, http.StatusConflict, status)
		var result catalog.BenchmarkStatus
		for range 3000 {
			status, body := doRequest(t, "GET", benchmark, "")
			require.Equal(t, http.StatusOK, status)
			require.NoError(t, json.Unmarshal([]byte(body), &result))
			if result.State != catalog.JobRunning {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		require.Equal(t, catalog.JobDone, result.State)
		require.NotNil(t, result.Result)
		status, _ = doRequest(t, "POST", benchmark+"/cancel", "")
		require.Equal(t, http.StatusOK, status)
	}
}

func TestNewHandler_Desk(t *testing.T) {
	library := catalog.NewCatalog(t.TempDir())
	defer library.Free()
	server := httptest.NewServer(NewHandler(library, makeDictionary(t), makeTerminals(t, library)))
	defer server.Close()
	api := server.URL + "/api/desk"
	{
		status, _ := doRequest(t, "POST", server.URL+"/api/test/providers", `{"name":"mt5"}`)
		require.Equal(t, http.StatusCreated, status)
		var data strings.Builder
		data.WriteString("<DATE>\t<TIME>\t<BID>\t<ASK>\n")
		for index := range 3000 {
			bid := 1.1 + 0.004*math.Sin(float64(index)/40)
			data.WriteString(time.Unix(1704153600+int64(index), 0).UTC().Format(
				"2006.01.02\t15:04:05") + "\t" + strconv.FormatFloat(bid, 'f', 5, 64) + "\t" +
				strconv.FormatFloat(bid+0.00008, 'f', 5, 64) + "\n")
		}
		status, _ = doRequest(t, "POST", server.URL+"/api/test/providers/mt5/symbols?name=EURUSD",
			data.String())
		require.Equal(t, http.StatusCreated, status)
	}
	{
		status, body := doRequest(t, "GET", api+"/kinds", "")
		require.Equal(t, http.StatusOK, status)
		var kinds []desk.Kind
		require.NoError(t, json.Unmarshal([]byte(body), &kinds))
		require.Equal(t, desk.Kinds(), kinds)
		status, body = doRequest(t, "GET", api+"/robots", "")
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, `"id":"ma-cross"`)
		require.Contains(t, body, `{"key":"fast","title":"Fast period","value":12}`)
		status, body = doRequest(t, "GET", api+"/terminals", "")
		require.Equal(t, http.StatusOK, status)
		require.JSONEq(t, "[]", body)
	}
	var snapshot desk.Snapshot
	{
		status, _ := doRequest(t, "POST", api+"/terminals", `{`)
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "POST", api+"/terminals", `{"name":"Emulator"}`)
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "POST", api+"/terminals",
			`{"name":"Emulator","sources":[{"provider":"missing"}]}`)
		require.Equal(t, http.StatusBadRequest, status)
		status, body := doRequest(t, "POST", api+"/terminals", `{"name":"Emulator","speed":-1,`+
			`"paused":true,"sources":[{"provider":"mt5","symbols":["eurusd"]}]}`)
		require.Equal(t, http.StatusCreated, status)
		require.NoError(t, json.Unmarshal([]byte(body), &snapshot))
		require.Equal(t, "emu-1", snapshot.ID)
		require.Equal(t, desk.KindEmulator, snapshot.Kind)
		require.Equal(t, desk.StatePaused, snapshot.State)
		require.Equal(t, "EURUSD", snapshot.Symbols[0].Name)
		require.Equal(t, 10000.0, snapshot.Account.Balance)
		require.Contains(t, body, `"positions":[]`)
		require.Contains(t, body, `"deals":[]`)
		status, body = doRequest(t, "GET", api+"/terminals/emu-1", "")
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, `"id":"emu-1"`)
		status, _ = doRequest(t, "GET", api+"/terminals/emu-9", "")
		require.Equal(t, http.StatusNotFound, status)
	}
	{
		status, _ := doRequest(t, "POST", api+"/terminals/emu-1/robots", `{`)
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "POST", api+"/terminals/emu-1/robots",
			`{"program":"missing","symbol":"EURUSD"}`)
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "POST", api+"/terminals/emu-9/robots",
			`{"program":"ma-cross","symbol":"EURUSD"}`)
		require.Equal(t, http.StatusNotFound, status)
		status, body := doRequest(t, "POST", api+"/terminals/emu-1/robots", `{"program":"ma-cross",`+
			`"symbol":"EURUSD","timeframe":"s5","inputs":{"fast":3,"slow":8,"stop":150,"take":300,`+
			`"trail":60}}`)
		require.Equal(t, http.StatusCreated, status)
		require.NoError(t, json.Unmarshal([]byte(body), &snapshot))
		require.Equal(t, "bot-5001", snapshot.Instances[0].ID)
		require.Equal(t, desk.StateRunning, snapshot.Instances[0].State)
		status, body = doRequest(t, "POST", api+"/terminals/emu-1/robots/bot-5001/stop", "")
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, `"state":"stopped"`)
		status, _ = doRequest(t, "POST", api+"/terminals/emu-1/robots/bot-9/start", "")
		require.Equal(t, http.StatusNotFound, status)
		status, _ = doRequest(t, "POST", api+"/terminals/emu-1/robots/bot-5001/start", "")
		require.Equal(t, http.StatusOK, status)
		status, _ = doRequest(t, "PUT", api+"/terminals/emu-1/robots/bot-5001", `{`)
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "PUT", api+"/terminals/emu-1/robots/bot-5001",
			`{"inputs":{"unknown":1}}`)
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "PUT", api+"/terminals/emu-1/robots/bot-9", `{"inputs":{}}`)
		require.Equal(t, http.StatusNotFound, status)
		status, body = doRequest(t, "PUT", api+"/terminals/emu-1/robots/bot-5001",
			`{"inputs":{"fast":3,"slow":9,"stop":150,"take":300,"trail":60}}`)
		require.Equal(t, http.StatusOK, status)
		require.NoError(t, json.Unmarshal([]byte(body), &snapshot))
		require.Equal(t, 9.0, snapshot.Instances[0].Inputs["slow"])
		require.Equal(t, desk.StateRunning, snapshot.Instances[0].State)
		status, _ = doRequest(t, "PUT", api+"/terminals/emu-1/robots/bot-5001",
			`{"inputs":{"fast":3,"slow":8,"stop":150,"take":300,"trail":60}}`)
		require.Equal(t, http.StatusOK, status)
	}
	{
		var plots desk.Plots
		status, body := doRequest(t, "GET", api+"/terminals/emu-1/plots", "")
		require.Equal(t, http.StatusOK, status)
		require.NoError(t, json.Unmarshal([]byte(body), &plots))
		require.NotZero(t, plots.Epoch)
		require.Len(t, plots.Robots, 1)
		require.Equal(t, "bot-5001", plots.Robots[0].Robot)
		require.Equal(t, "fast", plots.Robots[0].Plots[0].Key)
		require.Contains(t, body, `"title":"Slow average 8","pane":"","format":"price","kind":"","unit":"","time":[`)
		status, body = doRequest(t, "GET", fmt.Sprintf("%v/terminals/emu-1/plots?epoch=%v&after=%v",
			api, plots.Epoch, int64(math.MaxInt64)), "")
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, `"time":[],"value":[]`)
		require.Contains(t, body, `"spectra":[]`)
		status, _ = doRequest(t, "GET", api+"/terminals/emu-9/plots", "")
		require.Equal(t, http.StatusNotFound, status)
		status, body = doRequest(t, "GET", api+"/terminals/emu-1/spectra?at=0", "")
		require.Equal(t, http.StatusOK, status)
		require.NoError(t, json.Unmarshal([]byte(body), &plots))
		require.NotZero(t, plots.Epoch)
		require.Empty(t, plots.Robots)
		status, _ = doRequest(t, "GET", api+"/terminals/emu-1/spectra", "")
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "GET", api+"/terminals/emu-9/spectra?at=5", "")
		require.Equal(t, http.StatusNotFound, status)
		status, body = doRequest(t, "GET", api+"/terminals/emu-1/robots/bot-5001/state", "")
		require.Equal(t, http.StatusBadRequest, status)
		require.Contains(t, body, "robot 'bot-5001' has no blocks")
		status, _ = doRequest(t, "GET", api+"/terminals/emu-1/robots/bot-9/state", "")
		require.Equal(t, http.StatusNotFound, status)
		status, _ = doRequest(t, "GET", api+"/terminals/emu-9/robots/bot-5001/state", "")
		require.Equal(t, http.StatusNotFound, status)
	}
	{
		status, _ := doRequest(t, "POST", api+"/terminals/emu-1/trade", `{`)
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "POST", api+"/terminals/emu-1/trade", `{"action":"other"}`)
		require.Equal(t, http.StatusBadRequest, status)
		status, body := doRequest(t, "POST", api+"/terminals/emu-1/trade",
			`{"action":"open","symbol":"EURUSD","side":"buy","volume":0.1}`)
		require.Equal(t, http.StatusConflict, status)
		require.Contains(t, body, "trade request rejected")
		status, _ = doRequest(t, "POST", api+"/terminals/emu-1/start", "")
		require.Equal(t, http.StatusOK, status)
		require.Eventually(t, func() bool {
			_, body := doRequest(t, "GET", api+"/terminals/emu-1", "")
			return json.Unmarshal([]byte(body), &snapshot) == nil &&
				snapshot.State == desk.StateFinished
		}, 20*time.Second, 10*time.Millisecond)
		require.Equal(t, uint64(3000), snapshot.Ticks)
		require.Greater(t, snapshot.Instances[0].Trades, 3)
		require.NotEmpty(t, snapshot.Deals)
		require.LessOrEqual(t, len(snapshot.Journal), DeskListLimit)
		status, body = doRequest(t, "POST", api+"/terminals/emu-1/trade",
			`{"action":"open","symbol":"EURUSD","side":"sell","volume":0.1,"comment":"manual"}`)
		require.Equal(t, http.StatusOK, status)
		var result desk.TradeResult
		require.NoError(t, json.Unmarshal([]byte(body), &result))
		require.Equal(t, uint32(10009), result.Retcode)
		status, body = doRequest(t, "GET", api+"/terminals", "")
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, `"comment":"manual"`)
	}
	{
		status, body := doRequest(t, "POST", api+"/terminals/emu-1/pause", "")
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, `"paused":true`)
		status, body = doRequest(t, "POST", api+"/terminals/emu-1/restart", "")
		require.Equal(t, http.StatusOK, status)
		require.NoError(t, json.Unmarshal([]byte(body), &snapshot))
		require.Equal(t, desk.StatePaused, snapshot.State)
		require.Zero(t, snapshot.Ticks)
		require.Empty(t, snapshot.Deals)
		status, body = doRequest(t, "POST", api+"/terminals/emu-1/step", "")
		require.Equal(t, http.StatusOK, status)
		require.NoError(t, json.Unmarshal([]byte(body), &snapshot))
		require.Equal(t, uint64(1), snapshot.Ticks)
		status, body = doRequest(t, "POST", api+"/terminals/emu-1/step?ticks=4", "")
		require.Equal(t, http.StatusOK, status)
		require.NoError(t, json.Unmarshal([]byte(body), &snapshot))
		require.Equal(t, uint64(5), snapshot.Ticks)
		require.Equal(t, desk.StatePaused, snapshot.State)
		status, _ = doRequest(t, "POST", api+"/terminals/emu-1/step?ticks=x", "")
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "POST", api+"/terminals/emu-1/step?ticks=0", "")
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "POST", api+"/terminals/emu-9/step", "")
		require.Equal(t, http.StatusNotFound, status)
		status, body = doRequest(t, "PUT", api+"/terminals/emu-1/breaks",
			`{"breaks":[1704153700000,1704153650000]}`)
		require.Equal(t, http.StatusOK, status)
		require.NoError(t, json.Unmarshal([]byte(body), &snapshot))
		require.Equal(t, []int64{1704153650000, 1704153700000}, snapshot.Breaks)
		status, _ = doRequest(t, "PUT", api+"/terminals/emu-1/breaks", `{`)
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "PUT", api+"/terminals/emu-1/breaks", `{"breaks":[-5]}`)
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "PUT", api+"/terminals/emu-9/breaks", `{"breaks":[]}`)
		require.Equal(t, http.StatusNotFound, status)
		status, body = doRequest(t, "PUT", api+"/terminals/emu-1/breaks", `{"breaks":[]}`)
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, `"breaks":null`)
		status, _ = doRequest(t, "POST", api+"/terminals/emu-1/restart", "")
		require.Equal(t, http.StatusOK, status)
		status, _ = doRequest(t, "PUT", api+"/terminals/emu-1", `{`)
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "PUT", api+"/terminals/emu-9", `{"name":"x"}`)
		require.Equal(t, http.StatusNotFound, status)
		status, body = doRequest(t, "PUT", api+"/terminals/emu-1", `{"name":"Renamed","speed":5,`+
			`"paused":true,"sources":[{"provider":"mt5","symbols":["eurusd"]}]}`)
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, `"name":"Renamed"`)
		require.Contains(t, body, `"speed":5`)
		status, body = doRequest(t, "DELETE", api+"/terminals/emu-1/robots/bot-5001", "")
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, `"instances":[]`)
		status, _ = doRequest(t, "DELETE", api+"/terminals/emu-1", "")
		require.Equal(t, http.StatusNoContent, status)
		status, _ = doRequest(t, "DELETE", api+"/terminals/emu-1", "")
		require.Equal(t, http.StatusNotFound, status)
		for _, action := range []string{"start", "pause", "restart"} {
			status, _ = doRequest(t, "POST", api+"/terminals/emu-1/"+action, "")
			require.Equal(t, http.StatusNotFound, status)
		}
	}
}

func TestNewHandler_DeskDemo(t *testing.T) {
	library := catalog.NewCatalog(t.TempDir())
	defer library.Free()
	server := httptest.NewServer(NewHandler(library, makeDictionary(t), makeTerminals(t, library)))
	defer server.Close()
	api := server.URL + "/api/desk"
	var list []desk.Snapshot
	{
		status, body := doRequest(t, "POST", api+"/demo", "")
		require.Equal(t, http.StatusOK, status)
		require.NoError(t, json.Unmarshal([]byte(body), &list))
		require.Len(t, list, 2)
		require.Equal(t, "mt5-main", list[0].ID)
		require.Equal(t, desk.KindDemo, list[0].Kind)
		require.Equal(t, "mt5-hedge", list[1].ID)
		status, body = doRequest(t, "POST", api+"/demo", "")
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, `"id":"mt5-hedge"`)
	}
	symbol := api + "/terminals/mt5-main/symbols/EURUSD"
	{
		status, body := doRequest(t, "GET", symbol, "")
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, `"name":"EURUSD"`)
		require.Contains(t, body, `"data":"ticks"`)
		status, body = doRequest(t, "GET", api+"/terminals/mt5-main/symbols/BTCUSD", "")
		require.Equal(t, http.StatusNotFound, status)
		require.Contains(t, body, "symbol 'BTCUSD' does not exist")
		status, _ = doRequest(t, "GET", api+"/terminals/emu-9/symbols/EURUSD", "")
		require.Equal(t, http.StatusNotFound, status)
	}
	{
		from := strconv.FormatInt(list[0].Origin*1000, 10)
		status, body := doRequest(t, "GET", symbol+"/quotes?count=10&from="+from, "")
		require.Equal(t, http.StatusOK, status)
		values := floats(t, body)
		require.Len(t, values, 30)
		require.GreaterOrEqual(t, values[0], float64(list[0].Origin))
		require.Less(t, values[0], values[3])
		require.Less(t, values[1], values[2])
		status, body = doRequest(t, "GET", symbol+"/quotes?count=2&format=json&from="+from, "")
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, `"bid":`)
		status, _ = doRequest(t, "GET", symbol+"/quotes?from=x", "")
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "GET", api+"/terminals/emu-9/symbols/EURUSD/quotes", "")
		require.Equal(t, http.StatusNotFound, status)
	}
	{
		from := strconv.FormatInt(list[0].Origin/1000, 10)
		status, body := doRequest(t, "GET", symbol+"/candles?timeframe=m1&count=5&index=3&from="+
			from, "")
		require.Equal(t, http.StatusOK, status)
		values := floats(t, body)
		require.Len(t, values, 30)
		require.Equal(t, 3.0, values[1])
		require.Equal(t, 4.0, values[7])
		require.Equal(t, 60000.0, values[6]-values[0])
		status, body = doRequest(t, "GET", symbol+"/candles?timeframe=m1&count=2&format=json&from="+
			from, "")
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, `"close":`)
		status, _ = doRequest(t, "GET", symbol+"/candles?timeframe=x1", "")
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "GET", symbol+"/candles?timeframe=m1&index=x", "")
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "GET", symbol+"/candles?from=x", "")
		require.Equal(t, http.StatusBadRequest, status)
	}
}

func TestNewHandler_DeskMetaTrader(t *testing.T) {
	library := catalog.NewCatalog(t.TempDir())
	defer library.Free()
	server := httptest.NewServer(NewHandler(library, makeDictionary(t), makeTerminals(t, library)))
	defer server.Close()
	settings := server.URL + "/api/settings/metatrader"
	{
		status, body := doRequest(t, "GET", settings, "")
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, `"firstPort":8900`)
		require.Contains(t, body, `"lastPort":8999`)
		require.Contains(t, body, `"symbol":"EURUSD"`)
		prefix := t.TempDir()
		path := filepath.Join(prefix, "drive_c", "Program Files", "MetaTrader 5", "terminal64.exe")
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte("MZ"), 0o644))
		paths, err := json.Marshal([]string{prefix})
		require.NoError(t, err)
		status, body = doRequest(t, "PUT", settings, `{"firstPort":38900,"lastPort":38999,`+
			`"paths":`+string(paths)+`,"symbol":"GBPUSD","timerMs":100}`)
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, `"firstPort":38900`)
		require.Contains(t, body, `"wine":"wine"`)
		status, body = doRequest(t, "PUT", settings, `{"firstPort":1,"lastPort":2,"symbol":"X"}`)
		require.Equal(t, http.StatusBadRequest, status)
		require.Contains(t, body, "first port (1) is out of range")
		status, _ = doRequest(t, "PUT", settings, `{`)
		require.Equal(t, http.StatusBadRequest, status)
		status, body = doRequest(t, "POST", server.URL+"/api/desk/import", "")
		require.Equal(t, http.StatusOK, status)
		var result desk.ImportResult
		require.NoError(t, json.Unmarshal([]byte(body), &result))
		require.Equal(t, 1, result.Added)
		require.Equal(t, path, result.Terminals[0].Path)
		require.Equal(t, desk.KindMetaTrader, result.Terminals[0].Kind)
		require.GreaterOrEqual(t, result.Terminals[0].Port, 38900)
		status, body = doRequest(t, "POST", server.URL+"/api/desk/terminals/"+
			result.Terminals[0].ID+"/step", "")
		require.Equal(t, http.StatusBadRequest, status)
		require.Contains(t, body, "does not support it yet")
	}
}

func TestNewHandler_Folder(t *testing.T) {
	library := catalog.NewCatalog(t.TempDir())
	defer library.Free()
	server := httptest.NewServer(NewHandler(library, makeDictionary(t), makeTerminals(t, library)))
	defer server.Close()
	api := server.URL + "/api/test/providers"
	{
		status, _ := doRequest(t, "POST", api, `{"name":"mt5"}`)
		require.Equal(t, http.StatusCreated, status)
		status, _ = doRequest(t, "POST", api+"/mt5/symbols/missing/folder", "")
		require.Equal(t, http.StatusNotFound, status)
		status, _ = doRequest(t, "POST", api+"/mt5/symbols/a%20b/folder", "")
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "POST", server.URL+"/api/other/providers/mt5/symbols/eurusd/folder",
			"")
		require.Equal(t, http.StatusBadRequest, status)
	}
	{
		request := httptest.NewRequest("POST", "/api/test/providers/mt5/symbols/eurusd/folder", nil)
		recorder := httptest.NewRecorder()
		NewHandler(library, makeDictionary(t), makeTerminals(t, library)).ServeHTTP(recorder,
			request)
		require.Equal(t, http.StatusForbidden, recorder.Code)
	}
	{
		command := folderCommand("/data/test/mt5/eurusd")
		require.Equal(t, "/data/test/mt5/eurusd", command.Args[len(command.Args)-1])
		require.Len(t, command.Args, 2)
		require.NoError(t, startCommand(exec.Command("true")))
		require.Error(t, startCommand(exec.Command(filepath.Join(t.TempDir(), "missing"))))
		require.Error(t, startBrowser("http://127.0.0.1:1/"+string(rune(0))))
	}
}

func TestNewHandler_Import(t *testing.T) {
	root := t.TempDir()
	library := catalog.NewCatalog(root)
	defer library.Free()
	server := httptest.NewServer(NewHandler(library, makeDictionary(t), makeTerminals(t, library)))
	defer server.Close()
	api := server.URL + "/api/test/providers"
	{
		status, body := doRequest(t, "GET", server.URL+"/api/import/formats", "")
		require.Equal(t, http.StatusOK, status)
		var formats []imports.Info
		require.NoError(t, json.Unmarshal([]byte(body), &formats))
		require.Len(t, formats, 31)
		require.True(t, slices.IsSortedFunc(formats, compareFormats))
		require.Equal(t, "binance", formats[0].ProviderID)
		require.Contains(t, body, `"providerId":"dukascopy"`)
	}
	{
		status, body := doRequest(t, "POST", server.URL+"/api/import/detect?file=ticks.csv",
			ticks)
		require.Equal(t, http.StatusOK, status)
		var matches []matchRecord
		require.NoError(t, json.Unmarshal([]byte(body), &matches))
		require.Len(t, matches, 1)
		require.Equal(t, quote.FormatMetaTrader5, matches[0].Info.Format)
		status, body = doRequest(t, "POST", server.URL+"/api/import/detect", "hello\n")
		require.Equal(t, http.StatusOK, status)
		require.JSONEq(t, "[]", body)
	}
	{
		status, _ := doRequest(t, "POST", api, `{"name":"mt5"}`)
		require.Equal(t, http.StatusCreated, status)
		status, body := doRequest(t, "POST", api+"/mt5/symbols?name=gbpusd&format=metatrader5"+
			"&version=v1", ticks)
		require.Equal(t, http.StatusCreated, status)
		require.JSONEq(t, `{"name":"GBPUSD","count":2,"format":"metatrader5","data":"ticks"}`, body)
		status, body = doRequest(t, "POST", api+"/mt5/symbols?name=GbpUsd&format=metatrader5"+
			"&separate=true", ticks)
		require.Equal(t, http.StatusCreated, status)
		require.Contains(t, body, `"name":"GBPUSD@`+time.Now().Format(catalog.VariantFormat)+`"`)
		database := url.QueryEscape(`{"pageSize":4194304,"compression":"zstd"}`)
		status, _ = doRequest(t, "POST", api+"/mt5/symbols?name=eurusd&format=metatrader5"+
			"&database="+database, ticks)
		require.Equal(t, http.StatusCreated, status)
		status, _ = doRequest(t, "POST", api+"/mt5/symbols?name=usdcad&format=metatrader5"+
			"&database={", ticks)
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "POST", api+"/mt5/symbols?name=usdcad&format=metatrader5"+
			"&database="+url.QueryEscape(`{"pageSize":1}`), ticks)
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "POST", api+"/mt5/symbols?name=usdjpy&format=other", ticks)
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "POST", api+"/mt5/symbols?name=usdjpy", "hello\n")
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "POST", api+"/mt5/symbols?name=usdjpy&format=kraken", ticks)
		require.Equal(t, http.StatusInternalServerError, status)
	}
	{
		data := "timestamp,price,volume,type,order_type,misc,trade_id\n" +
			"1735689600.0412,93410.0,0.0025,b,m,,79532001\n"
		status, body := doRequest(t, "POST", api+"/mt5/symbols?file=XBTUSD.csv", data)
		require.Equal(t, http.StatusCreated, status)
		require.JSONEq(t, `{"name":"XBTUSD","count":1,"format":"kraken","data":"ticks"}`, body)
	}
	{
		name := filepath.Join(root, catalog.KindTest, "mt5", "eurusd", series.ConfigName)
		data, err := os.ReadFile(name)
		require.NoError(t, err)
		current := fmt.Sprintf("version = %v", series.CurrentVersion)
		require.Contains(t, string(data), current)
		data = []byte(strings.Replace(string(data), current, "version = 1", 1))
		require.NoError(t, os.WriteFile(name, data, 0o644))
		status, body := doRequest(t, "GET", api+"/mt5/symbols/EURUSD", "")
		require.Equal(t, http.StatusConflict, status)
		require.Contains(t, body, "database has an old format (1), import its files again")
		status, _ = doRequest(t, "POST", api+"/mt5/symbols?name=eurusd&format=metatrader5", ticks)
		require.Equal(t, http.StatusCreated, status)
		status, body = doRequest(t, "GET", api+"/mt5/symbols/EURUSD", "")
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, `"count":2`)
		require.DirExists(t, filepath.Join(root, catalog.RemovedFolder, catalog.KindTest, "mt5",
			"eurusd"))
	}
}

func TestNewHandler_ImportDatabase(t *testing.T) {
	source := catalog.NewCatalog(t.TempDir())
	_, err := source.CreateProvider(catalog.KindTest, "mt5")
	require.NoError(t, err)
	importer, err := providers.NewFactory().Find(quote.FormatMetaTrader5, quote.VersionV1)
	require.NoError(t, err)
	_, _, err = source.ImportSymbol(catalog.KindTest, "mt5", "eurusd", "ticks.csv", importer,
		strings.NewReader(ticks))
	require.NoError(t, err)
	source.Free()
	root := source.Root()
	library := catalog.NewCatalog(t.TempDir())
	defer library.Free()
	server := httptest.NewServer(NewHandler(library, makeDictionary(t), makeTerminals(t, library)))
	defer server.Close()
	{
		status, body := doRequest(t, "GET", server.URL+"/api/files?path="+
			filepath.Join(root, catalog.KindTest, "mt5"), "")
		require.Equal(t, http.StatusOK, status)
		var folder folderRecord
		require.NoError(t, json.Unmarshal([]byte(body), &folder))
		require.Len(t, folder.Entries, 1)
		require.True(t, folder.Entries[0].Database)
		status, body = doRequest(t, "GET", server.URL+"/api/files?path="+root, "")
		require.Equal(t, http.StatusOK, status)
		require.NotContains(t, body, `"database"`)
	}
	{
		status, body := doRequest(t, "POST", server.URL+"/api/import/scan",
			`{"kind":"test","path":`+strconv.Quote(root)+`}`)
		require.Equal(t, http.StatusOK, status)
		var plan catalog.Plan
		require.NoError(t, json.Unmarshal([]byte(body), &plan))
		require.Equal(t, 1, plan.Databases)
		require.Len(t, plan.Groups, 1)
		require.Equal(t, "EURUSD", plan.Groups[0].Symbol)
		require.Equal(t, catalog.DatabaseFormat, plan.Groups[0].Format)
		require.Equal(t, []catalog.PlanFile{{Path: "test/mt5/eurusd",
			Size: plan.Groups[0].Size}}, plan.Groups[0].Files)
	}
	{
		job := waitImport(t, server.URL, `{"kind":"test","root":`+strconv.Quote(root)+
			`,"groups":[{"provider":"mt5","symbol":"EURUSD","format":"series","version":"v5",`+
			`"files":["test/mt5/eurusd"]}]}`)
		require.Equal(t, catalog.JobDone, job.State)
		require.Equal(t, []string{"EURUSD"}, job.Symbols)
		require.Equal(t, int64(2), job.Ticks)
		job = waitImport(t, server.URL, `{"kind":"test","auto":true,"root":`+
			strconv.Quote(filepath.Join(root, catalog.KindTest, "mt5", "eurusd",
				series.ConfigName))+`}`)
		require.Equal(t, catalog.JobDone, job.State)
		require.Equal(t, []string{"EURUSD"}, job.Symbols)
		status, body := doRequest(t, "GET", server.URL+"/api/test/providers/mt5/symbols/EURUSD",
			"")
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, `"count":2`)
	}
}

func TestNewHandler_ImportFolder(t *testing.T) {
	library := catalog.NewCatalog(t.TempDir())
	defer library.Free()
	server := httptest.NewServer(NewHandler(library, makeDictionary(t), makeTerminals(t, library)))
	defer server.Close()
	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "audjpy"), 0o755))
	require.NoError(t, os.MkdirAll(filepath.Join(root, ".hidden"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "audjpy", "DAT_ASCII_AUDJPY_T_200208.csv"),
		[]byte("20020801 000001000,80.120,80.150,0\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "B.zip"), []byte("PK"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "a.txt"), []byte("text"), 0o644))
	_, err := library.CreateProvider(catalog.KindTest, "histdata")
	require.NoError(t, err)
	{
		status, body := doRequest(t, "GET", server.URL+"/api/files?path="+root, "")
		require.Equal(t, http.StatusOK, status)
		var folder folderRecord
		require.NoError(t, json.Unmarshal([]byte(body), &folder))
		require.Equal(t, root, folder.Path)
		require.Equal(t, filepath.Dir(root), folder.Parent)
		require.Len(t, folder.Entries, 3)
		require.Equal(t, fileRecord{Name: "audjpy", Kind: FileKindDirectory,
			Modified: folder.Entries[0].Modified}, folder.Entries[0])
		require.Equal(t, "a.txt", folder.Entries[1].Name)
		require.Equal(t, FileKindArchive, folder.Entries[2].Kind)
		require.Equal(t, int64(2), folder.Entries[2].Size)
		status, body = doRequest(t, "GET", server.URL+"/api/files?hidden=1&path="+root, "")
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, `".hidden"`)
		status, body = doRequest(t, "GET", server.URL+"/api/files", "")
		require.Equal(t, http.StatusOK, status)
		require.NoError(t, json.Unmarshal([]byte(body), &folder))
		require.Equal(t, folder.Home, folder.Path)
		status, body = doRequest(t, "GET", server.URL+"/api/files?path=/", "")
		require.Equal(t, http.StatusOK, status)
		require.NoError(t, json.Unmarshal([]byte(body), &folder))
		require.Empty(t, folder.Parent)
		status, _ = doRequest(t, "GET", server.URL+"/api/files?path=relative", "")
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "GET", server.URL+"/api/files?path="+root+"/missing", "")
		require.Equal(t, http.StatusNotFound, status)
	}
	{
		request := `{"kind":"test","provider":"histdata","path":` + strconv.Quote(root) + `}`
		status, body := doRequest(t, "POST", server.URL+"/api/import/scan", request)
		require.Equal(t, http.StatusOK, status)
		var plan catalog.Plan
		require.NoError(t, json.Unmarshal([]byte(body), &plan))
		require.Len(t, plan.Groups, 1)
		require.Equal(t, "AUDJPY", plan.Groups[0].Symbol)
		require.Len(t, plan.Skipped, 2)
		status, body = doRequest(t, "POST", server.URL+"/api/import/scan",
			`{"kind":"test","path":`+strconv.Quote(root)+`}`)
		require.Equal(t, http.StatusOK, status)
		require.NoError(t, json.Unmarshal([]byte(body), &plan))
		require.Empty(t, plan.Provider)
		require.Equal(t, "histdata", plan.Groups[0].Provider)
		status, _ = doRequest(t, "POST", server.URL+"/api/import/scan", "{")
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "POST", server.URL+"/api/import/scan",
			`{"kind":"test","provider":"missing","path":"/"}`)
		require.Equal(t, http.StatusNotFound, status)
	}
	{
		request := `{"kind":"test","provider":"histdata","root":` + strconv.Quote(root) +
			`,"groups":[{"symbol":"AUDJPY","format":"histdata","version":"v1",` +
			`"files":["audjpy/DAT_ASCII_AUDJPY_T_200208.csv"]}]}`
		status, body := doRequest(t, "POST", server.URL+"/api/import/run", request)
		require.Equal(t, http.StatusAccepted, status)
		var job catalog.JobStatus
		require.NoError(t, json.Unmarshal([]byte(body), &job))
		jobURL := server.URL + "/api/import/jobs/" + strconv.Itoa(job.ID)
		for range 500 {
			status, body = doRequest(t, "GET", jobURL, "")
			require.Equal(t, http.StatusOK, status)
			if require.NoError(t, json.Unmarshal([]byte(body), &job)); job.State !=
				catalog.JobRunning {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		require.Equal(t, catalog.JobDone, job.State)
		require.Equal(t, []string{"AUDJPY"}, job.Symbols)
		status, _ = doRequest(t, "POST", jobURL+"/cancel", "")
		require.Equal(t, http.StatusOK, status)
		status, _ = doRequest(t, "POST", server.URL+"/api/import/run", "{")
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "POST", server.URL+"/api/import/run", `{"kind":"test"}`)
		require.Equal(t, http.StatusBadRequest, status)
		for _, path := range []string{"/api/import/jobs/99", "/api/import/jobs/x"} {
			status, _ = doRequest(t, "GET", server.URL+path, "")
			require.NotEqual(t, http.StatusOK, status)
			status, _ = doRequest(t, "POST", server.URL+path+"/cancel", "")
			require.NotEqual(t, http.StatusOK, status)
		}
	}
}

func TestNewHandler_Index(t *testing.T) {
	library := catalog.NewCatalog(t.TempDir())
	defer library.Free()
	server := httptest.NewServer(NewHandler(library, makeDictionary(t), makeTerminals(t, library)))
	defer server.Close()
	{
		status, body := doRequest(t, "GET", server.URL+"/", "")
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, "<title>MetaBox</title>")
	}
	{
		status, _ := doRequest(t, "GET", server.URL+"/missing", "")
		require.Equal(t, http.StatusNotFound, status)
	}
	{
		status, _ := doRequest(t, "POST", server.URL+"/", "")
		require.Equal(t, http.StatusMethodNotAllowed, status)
	}
}

func TestNewHandler_LogFile(t *testing.T) {
	library := catalog.NewCatalog(t.TempDir())
	defer library.Free()
	server := httptest.NewServer(NewHandler(library, makeDictionary(t), makeTerminals(t, library)))
	defer server.Close()
	directory := t.TempDir()
	path := filepath.Join(directory, "metabox.log")
	file := log.NewFile()
	require.NoError(t, file.Open(path))
	defer func() { require.NoError(t, file.Close()) }()
	SetLogFile(directory, file, config.LogFile{Enabled: true, Path: path})
	defer SetLogFile("", nil, config.DefaultLogFile())
	Post(Message{Title: "MT5 Main", Text: "run: wine", Details: "more"})
	status, _ := doRequest(t, "POST", server.URL+"/api/log",
		`{"level":"error","text":"chart failed\n"}`)
	require.Equal(t, http.StatusNoContent, status)
	var record logRecord
	status, body := doRequest(t, "GET", server.URL+"/api/settings/log", "")
	require.Equal(t, http.StatusOK, status)
	require.NoError(t, json.Unmarshal([]byte(body), &record))
	require.Equal(t, config.LogFile{Enabled: true, Path: path}, record.LogFile)
	require.Equal(t, config.LogFile{Enabled: true, Path: config.DefaultLogPath()}, record.Defaults)
	require.Equal(t, path, record.Active)
	status, body = doRequest(t, "PUT", server.URL+"/api/settings/log",
		`{"enabled":false,"path":"`+path+`"}`)
	require.Equal(t, http.StatusOK, status)
	require.NoError(t, json.Unmarshal([]byte(body), &record))
	require.False(t, record.LogFile.Enabled)
	require.Empty(t, record.Active)
	Post(Message{Text: "lost"})
	status, body = doRequest(t, "PUT", server.URL+"/api/settings/log",
		`{"enabled":true,"path":"relative.log"}`)
	require.Equal(t, http.StatusBadRequest, status)
	require.Contains(t, body, "is not absolute")
	status, _ = doRequest(t, "PUT", server.URL+"/api/settings/log", "{")
	require.Equal(t, http.StatusBadRequest, status)
	status, _ = doRequest(t, "POST", server.URL+"/api/log", "[")
	require.Equal(t, http.StatusBadRequest, status)
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Contains(t, string(data), " INFO [MT5 Main] run: wine\n\tmore\n")
	require.Contains(t, string(data), " ERROR [window] chart failed\n")
	require.NotContains(t, string(data), "lost")
	require.FileExists(t, filepath.Join(directory, config.LogFileName))
}

func TestNewHandler_Remove(t *testing.T) {
	root := t.TempDir()
	library := catalog.NewCatalog(root)
	defer library.Free()
	server := httptest.NewServer(NewHandler(library, makeDictionary(t), makeTerminals(t, library)))
	defer server.Close()
	api := server.URL + "/api/test/providers"
	for _, provider := range []string{"mt5", "extra"} {
		status, _ := doRequest(t, "POST", api, `{"name":"`+provider+`"}`)
		require.Equal(t, http.StatusCreated, status)
	}
	for _, symbol := range []string{"EURUSD", "GBPUSD"} {
		status, _ := doRequest(t, "POST", api+"/mt5/symbols?name="+symbol+"&file=ticks.csv", ticks)
		require.Equal(t, http.StatusCreated, status)
	}
	{
		status, _ := doRequest(t, "DELETE", api+"/mt5/symbols/missing", "")
		require.Equal(t, http.StatusNotFound, status)
		status, _ = doRequest(t, "DELETE", api+"/mt5/symbols/a%20b", "")
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "DELETE", api+"/mt5/symbols/eurusd?files=some", "")
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "DELETE", api+"/missing", "")
		require.Equal(t, http.StatusNotFound, status)
		status, _ = doRequest(t, "DELETE", api+"/extra?files=some", "")
		require.Equal(t, http.StatusBadRequest, status)
	}
	{
		handler := NewHandler(library, makeDictionary(t), makeTerminals(t, library))
		for _, path := range []string{"/api/test/providers/mt5",
			"/api/test/providers/mt5/symbols/eurusd"} {
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, httptest.NewRequest("DELETE", path, nil))
			require.Equal(t, http.StatusForbidden, recorder.Code)
		}
	}
	{
		status, body := doRequest(t, "DELETE", api+"/mt5/symbols/EURUSD?files=keep", "")
		require.Equal(t, http.StatusOK, status)
		kept := filepath.Join(root, catalog.RemovedFolder, "test", "mt5", "eurusd")
		require.JSONEq(t, `{"kept":"`+kept+`"}`, body)
		require.DirExists(t, kept)
		status, body = doRequest(t, "DELETE", api+"/mt5/symbols/gbpusd?files=delete", "")
		require.Equal(t, http.StatusOK, status)
		require.JSONEq(t, `{"kept":""}`, body)
		require.NoDirExists(t, filepath.Join(root, "test", "mt5", "gbpusd"))
		status, body = doRequest(t, "GET", api, "")
		require.Equal(t, http.StatusOK, status)
		require.JSONEq(t, `[{"name":"extra","symbols":[]},{"name":"mt5","symbols":[]}]`, body)
	}
	{
		status, body := doRequest(t, "DELETE", api+"/extra?files=keep", "")
		require.Equal(t, http.StatusOK, status)
		require.JSONEq(t, `{"kept":"`+filepath.Join(root, catalog.RemovedFolder, "test", "extra")+`"}`,
			body)
		status, body = doRequest(t, "DELETE", api+"/mt5", "")
		require.Equal(t, http.StatusOK, status)
		require.JSONEq(t, `{"kept":""}`, body)
		status, body = doRequest(t, "GET", api, "")
		require.Equal(t, http.StatusOK, status)
		require.JSONEq(t, `[]`, body)
	}
}

func TestNewHandler_Symbols(t *testing.T) {
	library := catalog.NewCatalog(t.TempDir())
	defer library.Free()
	dictionary := makeDictionary(t)
	sources := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter,
		request *http.Request) {
		_, err := writer.Write([]byte(`{"symbols":[{"status":"TRADING","baseAsset":"NEWT",` +
			`"quoteAsset":"USDT"}]}`))
		require.NoError(t, err)
	}))
	defer sources.Close()
	require.NoError(t, dictionary.SetSources(symbols.CategoryCrypto, []string{sources.URL}))
	server := httptest.NewServer(NewHandler(library, dictionary, makeTerminals(t, library)))
	defer server.Close()
	api := server.URL + "/api/dictionary"
	{
		status, body := doRequest(t, "GET", api, "")
		require.Equal(t, http.StatusOK, status)
		var record dictionaryRecord
		require.NoError(t, json.Unmarshal([]byte(body), &record))
		require.Equal(t, dictionary.Path(), record.Path)
		require.Len(t, record.Categories, len(symbols.Categories()))
		require.Equal(t, "FGHJKMNQUVXZ", record.Rules.Months)
	}
	{
		status, body := doRequest(t, "GET", api+"/symbols/metal", "")
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, `"symbol":"XAU"`)
		status, _ = doRequest(t, "GET", api+"/symbols/other", "")
		require.Equal(t, http.StatusBadRequest, status)
	}
	{
		status, body := doRequest(t, "GET", api+"/classify?path=audjpy/DAT_ASCII_AUDJPY_T_200208.csv",
			"")
		require.Equal(t, http.StatusOK, status)
		var candidates []symbols.Candidate
		require.NoError(t, json.Unmarshal([]byte(body), &candidates))
		require.Equal(t, "AUDJPY", candidates[0].Symbol)
		status, body = doRequest(t, "GET", api+"/classify", "")
		require.Equal(t, http.StatusOK, status)
		require.JSONEq(t, "[]", body)
	}
	{
		status, body := doRequest(t, "POST", api+"/symbols/crypto/update", "")
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, `"added":1`)
		status, _ = doRequest(t, "POST", api+"/symbols/future/update", "")
		require.Equal(t, http.StatusBadRequest, status)
		require.NoError(t, dictionary.SetSources(symbols.CategoryStock, []string{sources.URL}))
		status, _ = doRequest(t, "POST", api+"/symbols/stock/update", "")
		require.Equal(t, http.StatusInternalServerError, status)
	}
	{
		status, body := doRequest(t, "POST", api+"/reload", "")
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, `"categories"`)
		require.NoError(t, os.WriteFile(dictionary.Path(), []byte("bad = 1\n"), 0o644))
		status, _ = doRequest(t, "POST", api+"/reload", "")
		require.Equal(t, http.StatusInternalServerError, status)
	}
}

func TestNewHandler_Synapse(t *testing.T) {
	directory := t.TempDir()
	library := catalog.NewCatalog(t.TempDir())
	defer library.Free()
	require.NoError(t, library.SetDatabase(directory, config.DefaultDatabase()))
	server := httptest.NewServer(NewHandler(library, makeDictionary(t), makeTerminals(t, library)))
	defer server.Close()
	api := server.URL + "/api/synapse/blocks"
	var result []synapse.CatalogBlock
	{
		status, body := doRequest(t, "GET", api, "")
		require.Equal(t, http.StatusOK, status)
		require.NoError(t, json.Unmarshal([]byte(body), &result))
		require.Len(t, result, 35)
		require.Equal(t, "History", result[4].Name)
		require.Equal(t, "Spectrum", result[34].Name)
		require.Equal(t, "*synapse.Array[synapse.Wave]", result[34].Variants[0].In[0].Type)
		require.True(t, result[34].Variants[0].In[1].Optional)
		require.Len(t, result[4].Variants, 2)
		require.Equal(t, "Fourier", result[6].Name)
		require.NotEmpty(t, result[6].Description)
		require.Equal(t, "*synapse.Array[quote.Point]", result[6].Variants[0].In[0].Type)
		require.Equal(t, `"ends"`, string(result[6].Variants[0].Conf[4].Default))
	}
	{
		status, body := doRequest(t, "PUT", api+"/transform.Fourier/defaults",
			`{"Waves":128,"Trend":"fit"}`)
		require.Equal(t, http.StatusOK, status)
		require.NoError(t, json.Unmarshal([]byte(body), &result))
		require.Equal(t, "128", string(result[6].Variants[0].Conf[0].Default))
		require.Equal(t, "64", string(result[6].Variants[0].Conf[0].Factory))
		data, err := os.ReadFile(filepath.Join(directory, SynapseFolder, SynapseDefaults))
		require.NoError(t, err)
		require.Contains(t, string(data), `"Waves": 128`)
	}
	{
		status, _ := doRequest(t, "PUT", api+"/transform.Fourier/defaults", `{"Trend":"slope"}`)
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "PUT", api+"/transform.Gone/defaults", `{}`)
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "PUT", api+"/transform.Fourier/defaults", `{`)
		require.Equal(t, http.StatusBadRequest, status)
	}
	{
		status, body := doRequest(t, "DELETE", api+"/transform.Fourier/defaults", "")
		require.Equal(t, http.StatusOK, status)
		require.NoError(t, json.Unmarshal([]byte(body), &result))
		require.Equal(t, "64", string(result[6].Variants[0].Conf[0].Default))
	}
	schemes := server.URL + "/api/synapse/schemes"
	{
		status, body := doRequest(t, "GET", schemes, "")
		require.Equal(t, http.StatusOK, status)
		require.Equal(t, "[]\n", body)
		status, body = doRequest(t, "PUT", schemes+"/Minimax%201", `{"blocks":[{"id":"bid1",`+
			`"block":"market.Bid","type":"market.Bid","x":10,"y":20},{"id":"history1",`+
			`"block":"series.History","type":"","conf":{"Capacity":16}}],`+
			`"links":[{"from":"bid1.Out.Bid","to":"history1.In.In"}]}`)
		require.Equal(t, http.StatusOK, status, body)
		_, err := os.Stat(filepath.Join(directory, SynapseFolder, SynapseSchemes, "Minimax 1.json"))
		require.NoError(t, err)
		status, body = doRequest(t, "GET", schemes, "")
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, `"name":"Minimax 1"`)
		require.Contains(t, body, `"blocks":2`)
		status, body = doRequest(t, "GET", schemes+"/Minimax%201", "")
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, `"conf":{"Capacity":16}`)
		status, body = doRequest(t, "GET", server.URL+"/api/desk/robots", "")
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, `"id":"scheme:Minimax 1"`)
		require.Contains(t, body, `"id":"standard:ma-cross"`)
	}
	{
		status, body := doRequest(t, "GET", server.URL+"/api/synapse/standard", "")
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, `"name":"MA Cross","key":"ma-cross","robot":"ma-cross"`)
		require.Contains(t, body, `"name":"Fourier Filter","key":"fourier-filter","robot":""`)
		require.Contains(t, body, `"group":"test"`)
		status, body = doRequest(t, "GET", server.URL+"/api/synapse/standard/MA%20Cross", "")
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, `"id":"trail"`)
		status, body = doRequest(t, "GET", server.URL+"/api/synapse/standard/Fourier%20Filter", "")
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, `"id":"restore"`)
		status, body = doRequest(t, "GET", server.URL+"/api/synapse/standard/Gone", "")
		require.Equal(t, http.StatusNotFound, status)
		require.Contains(t, body, "unknown scheme 'Gone'")
	}
	{
		status, body := doRequest(t, "POST", server.URL+"/api/synapse/parse",
			`{"blocks":[{"id":"abs","block":"math.Abs"}]}`)
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, `"scheme":{"blocks":[{"id":"abs","block":"math.Abs"`)
		require.Contains(t, body, `{"place":"block 'abs'","text":"unknown block 'math.Abs'"}`)
		status, body = doRequest(t, "POST", server.URL+"/api/synapse/parse", `{`)
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, `{"scheme":null,"problems":[{"place":"line 1, column 1",`)
		require.Contains(t, body, `"text":"invalid JSON`)
	}
	{
		status, _ := doRequest(t, "PUT", schemes+"/broken", `{"blocks":[{"id":"x"}]}`)
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "PUT", schemes+"/.hidden", `{}`)
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "PUT", schemes+"/broken", `{`)
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "GET", schemes+"/.hidden", "")
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "GET", schemes+"/gone", "")
		require.Equal(t, http.StatusNotFound, status)
	}
	{
		status, _ := doRequest(t, "DELETE", schemes+"/Minimax%201", "")
		require.Equal(t, http.StatusOK, status)
		status, _ = doRequest(t, "DELETE", schemes+"/Minimax%201", "")
		require.Equal(t, http.StatusNotFound, status)
		status, _ = doRequest(t, "DELETE", schemes+"/.hidden", "")
		require.Equal(t, http.StatusBadRequest, status)
	}
}

func TestNewHandler_Web(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	library := catalog.NewCatalog(t.TempDir())
	defer library.Free()
	server := httptest.NewServer(makeHandler(library, makeDictionary(t), makeTerminals(t, library),
		[]download.Source{stubSource{histdata.NewSource(nil, "", 0)}}))
	defer server.Close()
	api := server.URL + "/api/import/web"
	{
		status, body := doRequest(t, "GET", api, "")
		require.Equal(t, http.StatusOK, status)
		var record webRecord
		require.NoError(t, json.Unmarshal([]byte(body), &record))
		require.Equal(t, filepath.Join(cache, "metabox", "downloads"), record.Folder)
		require.Len(t, record.Sources, 1)
		require.Equal(t, "histdata", record.Sources[0].ID)
		require.Equal(t, "HistData.com", record.Sources[0].Title)
		require.False(t, record.Sources[0].Parts)
		require.Contains(t, body, `"parts":false`)
	}
	{
		status, body := doRequest(t, "GET", api+"/histdata/symbols?kind=test&data=ticks", "")
		require.Equal(t, http.StatusOK, status)
		require.JSONEq(t, `[{"name":"EURUSD","title":"EUR/USD","since":"2000/May","local":false,`+
			`"last":0}]`, body)
		status, _ = doRequest(t, "GET", api+"/histdata/symbols?kind=other&data=ticks", "")
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "GET", api+"/other/symbols?kind=test&data=ticks", "")
		require.Equal(t, http.StatusNotFound, status)
	}
	{
		status, body := doRequest(t, "POST", api+"/histdata",
			`{"kind":"test","data":"ticks","symbols":["EURUSD"],"keep":true,"threads":3}`)
		require.Equal(t, http.StatusAccepted, status)
		var job catalog.JobStatus
		require.NoError(t, json.Unmarshal([]byte(body), &job))
		require.Equal(t, filepath.Join(cache, "metabox", "downloads", "histdata"),
			job.Download.Folder)
		require.True(t, job.Download.Keep)
		require.Equal(t, 3, job.Download.Threads)
		require.Eventually(t, func() bool {
			status, body := doRequest(t, "GET", fmt.Sprintf("%v/api/import/jobs/%v", server.URL,
				job.ID), "")
			require.Equal(t, http.StatusOK, status)
			require.NoError(t, json.Unmarshal([]byte(body), &job))
			return job.State == catalog.JobDone
		}, 10*time.Second, 5*time.Millisecond)
		require.Zero(t, job.Download.Archives)
		status, _ = doRequest(t, "POST", api+"/histdata", "{")
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "POST", api+"/histdata", `{"kind":"test","data":"ticks"}`)
		require.Equal(t, http.StatusBadRequest, status)
		status, _ = doRequest(t, "POST", api+"/other", `{"kind":"test"}`)
		require.Equal(t, http.StatusNotFound, status)
		status, _ = doRequest(t, "POST", api+"/histdata",
			`{"kind":"test","data":"ticks","symbols":["EURUSD"],"threads":17}`)
		require.Equal(t, http.StatusBadRequest, status)
	}
	{
		server := httptest.NewServer(makeHandler(library, makeDictionary(t),
			makeTerminals(t, library), providers.NewSources()))
		defer server.Close()
		status, body := doRequest(t, "GET", server.URL+"/api/import/web", "")
		require.Equal(t, http.StatusOK, status)
		var record webRecord
		require.NoError(t, json.Unmarshal([]byte(body), &record))
		parts := map[string]bool{}
		for _, source := range record.Sources {
			parts[source.ID] = source.Parts
		}
		require.Equal(t, map[string]bool{"histdata": false, "dukascopy": true, "exness": false,
			"binance": false, "bybit": true, "okx": false}, parts)
		require.True(t, slices.IsSortedFunc(record.Sources, func(left, right webSource) int {
			return compareText(left.Title, right.Title)
		}))
	}
}

func TestRun_BadAddress(t *testing.T) {
	library := catalog.NewCatalog(t.TempDir())
	defer library.Free()
	require.Error(t, Run("bad address", library, makeDictionary(t), makeTerminals(t, library)))
}
