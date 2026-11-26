package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/catalog"
	"orion.io/tools/metabox/pkg/market/imports"
	"orion.io/tools/metabox/pkg/market/imports/symbols"
	"orion.io/tools/metabox/pkg/market/quote"
)

const ticks = "<DATE>\t<TIME>\t<BID>\t<ASK>\n" +
	"2024.01.02\t00:00:00.100\t1.10372\t1.10379\n" +
	"2024.01.02\t00:00:00.200\t1.10373\t1.10380\n"

func doRequest(t *testing.T, method, url, body string) (int, string) {
	request, err := http.NewRequest(method, url, strings.NewReader(body))
	require.NoError(t, err)
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	return response.StatusCode, string(data)
}

func makeDictionary(t *testing.T) *symbols.Database {
	dictionary, err := symbols.LoadFrom(t.TempDir())
	require.NoError(t, err)
	return dictionary
}

func TestNewHandler_API(t *testing.T) {
	library := catalog.NewCatalog(t.TempDir())
	defer library.Free()
	server := httptest.NewServer(NewHandler(library, makeDictionary(t)))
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
		require.JSONEq(t, `{"name":"eurusd","count":2,"format":"metatrader5"}`, body)
		status, _ = doRequest(t, "POST", api+"/missing/symbols?name=eurusd", ticks)
		require.Equal(t, http.StatusNotFound, status)
		status, body = doRequest(t, "GET", api, "")
		require.Equal(t, http.StatusOK, status)
		require.JSONEq(t, `[{"name":"mt5","symbols":["eurusd"]}]`, body)
	}
	{
		status, body := doRequest(t, "GET", api+"/mt5/symbols/eurusd/quotes?count=1", "")
		require.Equal(t, http.StatusOK, status)
		var records []quoteRecord
		require.NoError(t, json.Unmarshal([]byte(body), &records))
		require.Equal(t, []quoteRecord{{Time: 1704153600100000, Bid: 1.10372, Ask: 1.10379}},
			records)
		status, body = doRequest(t, "GET", api+"/mt5/symbols/eurusd/quotes?from=1704153600100001",
			"")
		require.Equal(t, http.StatusOK, status)
		require.NoError(t, json.Unmarshal([]byte(body), &records))
		require.Len(t, records, 1)
		for _, query := range []string{"?from=x", "?count=0", "?count=x"} {
			status, _ = doRequest(t, "GET", api+"/mt5/symbols/eurusd/quotes"+query, "")
			require.Equal(t, http.StatusBadRequest, status)
		}
		status, _ = doRequest(t, "GET", api+"/mt5/symbols/missing/quotes", "")
		require.Equal(t, http.StatusNotFound, status)
	}
}

func TestNewHandler_Import(t *testing.T) {
	library := catalog.NewCatalog(t.TempDir())
	defer library.Free()
	server := httptest.NewServer(NewHandler(library, makeDictionary(t)))
	defer server.Close()
	api := server.URL + "/api/test/providers"
	{
		status, body := doRequest(t, "GET", server.URL+"/api/import/formats", "")
		require.Equal(t, http.StatusOK, status)
		var formats []imports.Info
		require.NoError(t, json.Unmarshal([]byte(body), &formats))
		require.Len(t, formats, 17)
		require.Equal(t, quote.VersionV1, formats[0].Version)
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
		require.JSONEq(t, `{"name":"gbpusd","count":2,"format":"metatrader5"}`, body)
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
		require.JSONEq(t, `{"name":"xbtusd","count":1,"format":"kraken"}`, body)
	}
}

func TestNewHandler_Index(t *testing.T) {
	library := catalog.NewCatalog(t.TempDir())
	defer library.Free()
	server := httptest.NewServer(NewHandler(library, makeDictionary(t)))
	defer server.Close()
	{
		status, body := doRequest(t, "GET", server.URL+"/", "")
		require.Equal(t, http.StatusOK, status)
		require.Contains(t, body, "<title>metabox</title>")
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
	server := httptest.NewServer(NewHandler(library, dictionary))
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

func TestRun_BadAddress(t *testing.T) {
	library := catalog.NewCatalog(t.TempDir())
	defer library.Free()
	require.Error(t, Run("bad address", library, makeDictionary(t)))
}
