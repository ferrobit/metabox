package symbols

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const currencyXML = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<ISO_4217 Pblshd="2026-09-17"><CcyTbl>
<CcyNtry><CtryNm>AFGHANISTAN</CtryNm><CcyNm>Afghani</CcyNm><Ccy>AFN</Ccy><CcyNbr>971</CcyNbr>
<CcyMnrUnts>2</CcyMnrUnts></CcyNtry>
<CcyNtry><CtryNm>ANTARCTICA</CtryNm><CcyNm>No universal currency</CcyNm></CcyNtry>
<CcyNtry><CtryNm>BOLIVIA</CtryNm><CcyNm IsFund="true">Mvdol</CcyNm><Ccy>BOV</Ccy>
<CcyNbr>984</CcyNbr><CcyMnrUnts>2</CcyMnrUnts></CcyNtry>
<CcyNtry><CtryNm>ZZ08_Gold</CtryNm><CcyNm>Gold</CcyNm><Ccy>XAU</Ccy><CcyNbr>959</CcyNbr>
<CcyMnrUnts>N.A.</CcyMnrUnts></CcyNtry>
<CcyNtry><CtryNm>ZZ07_No_Currency</CtryNm><CcyNm>SDR</CcyNm><Ccy>XDR</Ccy><CcyNbr>960</CcyNbr>
<CcyMnrUnts>N.A.</CcyMnrUnts></CcyNtry>
<CcyNtry><CtryNm>NEW LAND</CtryNm><CcyNm>New Coin</CcyNm><Ccy>NWC</Ccy><CcyNbr>999</CcyNbr>
<CcyMnrUnts>2</CcyMnrUnts></CcyNtry>
</CcyTbl></ISO_4217>`

const cryptoJSON = `{"timezone":"UTC","symbols":[
{"symbol":"ETHBTC","status":"TRADING","baseAsset":"ETH","quoteAsset":"BTC"},
{"symbol":"NEWUSDT","status":"TRADING","baseAsset":"NEWT","quoteAsset":"USDT"},
{"symbol":"OLDUSDT","status":"BREAK","baseAsset":"OLDC","quoteAsset":"USDT"},
{"symbol":"XYZQQQ","status":"TRADING","baseAsset":"xyz","quoteAsset":"qqq"}]}`

const nasdaqText = "Symbol|Security Name|Market Category|Test Issue|Financial Status|" +
	"Round Lot Size|ETF|NextShares\n" +
	"AAPL|Apple Inc. - Common Stock|Q|N|N|100|N|N\n" +
	"ZVZZT|NASDAQ TEST STOCK|G|N|N|100|N|N\n" +
	"ZXYZ|Test Issue|G|Y|N|100|N|N\n" +
	"QQQX|New Fund|G|N|N|100|Y|N\n" +
	"File Creation Time: 1126202608:00|||||||\n"

const otherText = "ACT Symbol|Security Name|Exchange|CQS Symbol|ETF|Round Lot Size|Test Issue|" +
	"NASDAQ Symbol\n" +
	"A|Agilent Technologies, Inc. Common Stock|N|A|N|100|N|A\n" +
	"BRK.B|Berkshire Hathaway Inc.|N|BRK.B|N|100|N|BRK.B\n" +
	"SPY|SPDR S&P 500 ETF Trust|P|SPY|Y|100|N|SPY\n" +
	"File Creation Time: 1126202608:00|||||||\n"

func classifyTop(t *testing.T, database *Database, path string) Candidate {
	candidates := database.Classify(path)
	require.NotEmpty(t, candidates, path)
	return candidates[0]
}

func makeSources(t *testing.T, routes map[string]string) *httptest.Server {
	mux := http.NewServeMux()
	for path, body := range routes {
		mux.HandleFunc("GET "+path, func(writer http.ResponseWriter, request *http.Request) {
			_, err := writer.Write([]byte(body))
			require.NoError(t, err)
		})
	}
	return httptest.NewServer(mux)
}

func TestClassify_Brokers(t *testing.T) {
	database, err := Defaults()
	require.NoError(t, err)
	{
		top := classifyTop(t, database, "EURUSD.pro_ticks.csv")
		require.Equal(t, "EURUSD", top.Symbol)
		require.Equal(t, CategoryCurrency, top.Category)
		require.Equal(t, "EUR", top.Base)
		require.Equal(t, "USD", top.Quote)
	}
	{
		require.Equal(t, "EURUSD", classifyTop(t, database, "EURUSDm.csv").Symbol)
		require.Equal(t, "EURUSD", classifyTop(t, database, "eur_usd-2024.csv").Symbol)
		require.Equal(t, "GBPJPY", classifyTop(t, database, "C:\\Data\\GBP JPY 2020.txt").Symbol)
	}
	{
		top := classifyTop(t, database, "XAUUSD#.csv")
		require.Equal(t, "XAUUSD", top.Symbol)
		require.Equal(t, CategoryMetal, top.Category)
	}
	{
		top := classifyTop(t, database, "BTCUSDT-trades-2024-01.zip")
		require.Equal(t, "BTCUSDT", top.Symbol)
		require.Equal(t, CategoryCrypto, top.Category)
		require.Equal(t, "USDT", top.Quote)
		require.Equal(t, "BTCUSD", classifyTop(t, database, "XBTUSD.csv").Symbol)
		require.Equal(t, "ETHBTC", classifyTop(t, database, "eth-btc.csv.gz").Symbol)
	}
	{
		top := classifyTop(t, database, "ESZ4.csv")
		require.Equal(t, "ESZ4", top.Symbol)
		require.Equal(t, CategoryFuture, top.Category)
		require.Equal(t, "ES", top.Base)
		require.Equal(t, "CME", top.Exchange)
		require.Equal(t, "6EH25", classifyTop(t, database, "6EH25_ticks.csv").Symbol)
	}
	{
		top := classifyTop(t, database, "SPFB.Si-12.24.txt")
		require.Equal(t, "SIZ24", top.Symbol)
		require.Equal(t, CategoryFuture, top.Category)
	}
	{
		top := classifyTop(t, database, "US30.cash.csv")
		require.Equal(t, "US30", top.Symbol)
		require.Equal(t, CategoryCFD, top.Category)
		require.Equal(t, "GER40", classifyTop(t, database, "DE40_2024.csv").Symbol)
		require.Equal(t, "USOIL", classifyTop(t, database, "xtiusd.csv").Symbol)
	}
	{
		top := classifyTop(t, database, "AAPL.US_ticks.csv")
		require.Equal(t, "AAPL", top.Symbol)
		require.Equal(t, CategoryStock, top.Category)
		require.Equal(t, FileWeight*StockPercent/100, top.Score)
	}
	{
		require.Empty(t, database.Classify("random_file.csv"))
		require.Empty(t, database.Classify(""))
		require.Empty(t, database.Classify("a/b/AAPL/x/y/z.csv"))
	}
}

func TestClassify_HistData(t *testing.T) {
	database, err := Defaults()
	require.NoError(t, err)
	{
		candidates := database.Classify("docs/sample_archive/audjpy/DAT_ASCII_AUDJPY_T_200208.csv")
		require.Len(t, candidates, 1)
		require.Equal(t, "AUDJPY", candidates[0].Symbol)
		require.Equal(t, CategoryCurrency, candidates[0].Category)
		require.Equal(t, FileWeight+FolderWeight+RepeatBonus, candidates[0].Score)
		require.Equal(t, []string{"DAT_ASCII_AUDJPY_T_200208.csv", "audjpy"}, candidates[0].Parts)
	}
	{
		top := classifyTop(t, database, "docs/sample_archive/xaugbp/DAT_ASCII_XAUGBP_T_201905.txt")
		require.Equal(t, "XAUGBP", top.Symbol)
		require.Equal(t, CategoryMetal, top.Category)
	}
	{
		top := classifyTop(t, database, "eurusd/2020/ticks.csv")
		require.Equal(t, "EURUSD", top.Symbol)
		require.Equal(t, FolderWeight-FolderStep, top.Score)
	}
	{
		candidates := database.Classify("eurusd/GBPUSD.csv")
		require.Len(t, candidates, 2)
		require.Equal(t, "GBPUSD", candidates[0].Symbol)
		require.Equal(t, "EURUSD", candidates[1].Symbol)
	}
}

func TestClassify_Spelling(t *testing.T) {
	directory := t.TempDir()
	user := "version = 1\n[rules]\nmonths = \"FGHJKMNQUVXZ\"\n[symbols]\n" +
		"crypto = [{ symbol = \"wBTC\", name = \"Wrapped Bitcoin\" }]\n" +
		"future = [{ symbol = \"Sx\", name = \"Mixed future\" }]\n" +
		"stock = [{ symbol = \"Sber\", name = \"Mixed stock\" }]\n" +
		"cfd = [{ symbol = \"Ger50\", name = \"Mixed index\" }]\n"
	require.NoError(t, os.WriteFile(filepath.Join(directory, FileName), []byte(user), 0o644))
	database, err := LoadFrom(directory)
	require.NoError(t, err)
	{
		top := classifyTop(t, database, "wbtcusdt.csv")
		require.Equal(t, "wBTCUSDT", top.Symbol)
		require.Equal(t, "wBTC", top.Base)
		require.Equal(t, "USDT", top.Quote)
		require.Equal(t, "EURUSD", classifyTop(t, database, "eurusd.csv").Symbol)
	}
	{
		top := classifyTop(t, database, "SXZ5.csv")
		require.Equal(t, "SxZ5", top.Symbol)
		require.Equal(t, "Sx", top.Base)
		top = classifyTop(t, database, "Sx-12.25.txt")
		require.Equal(t, "SxZ25", top.Symbol)
		require.Equal(t, "Sx", top.Base)
	}
	{
		require.Equal(t, "Sber", classifyTop(t, database, "SBER.csv").Symbol)
		require.Equal(t, "Ger50", classifyTop(t, database, "ger50_ticks.csv").Symbol)
	}
	{
		for name, spelled := range map[string]string{"WBTCUSDT": "wBTCUSDT", "eurusd": "EURUSD",
			"sber": "Sber"} {
			result, ok := database.Spell(name)
			require.True(t, ok, name)
			require.Equal(t, spelled, result)
		}
		for _, name := range []string{"nothing1", ""} {
			result, ok := database.Spell(name)
			require.False(t, ok, name)
			require.Equal(t, name, result)
		}
	}
}

func TestDefaults_Content(t *testing.T) {
	database, err := Defaults()
	require.NoError(t, err)
	require.Empty(t, database.Path())
	{
		summary := database.Summary()
		require.Len(t, summary, len(Categories()))
		for _, item := range summary {
			require.NotZero(t, item.Count, item.Category)
			require.Equal(t, item.Category == CategoryCurrency || item.Category == CategoryMetal ||
				item.Category == CategoryCrypto || item.Category == CategoryStock, item.Downloadable)
		}
	}
	{
		entries, err := database.Entries(CategoryMetal)
		require.NoError(t, err)
		require.Equal(t, "XAG", entries[0].Symbol)
		require.Equal(t, OriginBuiltin, entries[0].Origin)
		_, err = database.Entries("bad")
		require.ErrorIs(t, err, ErrInvalidCategory)
	}
	{
		rules := database.Rules()
		require.Equal(t, "FGHJKMNQUVXZ", rules.Months)
		require.Contains(t, rules.Stopwords, "ASCII")
	}
	{
		require.NoError(t, database.Reload())
		require.NoError(t, database.SetSources(CategoryMetal, []string{"http://localhost/x"}))
		require.ErrorIs(t, database.SetSources(CategoryFuture, nil), ErrInvalidCategory)
		require.Equal(t, []string{"http://localhost/x"}, database.Summary()[0].Sources)
	}
}

func TestLoadFrom_Merge(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, FileName)
	{
		database, err := LoadFrom(directory)
		require.NoError(t, err)
		require.Equal(t, path, database.Path())
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		require.Contains(t, string(data), `{ symbol = "USD", name = "US Dollar", origin = "builtin" },`)
	}
	{
		user := "version = 1\n[rules]\nmonths = \"FGHJKMNQUVXZ\"\nstopwords = [\"JUNK\"]\n" +
			"[updated]\nstock = 2026-01-02T03:04:05Z\n[symbols]\n" +
			"stock = [\n  { symbol = \"ZZZX\", name = \"User \\\"quoted\\\"\" },\n" +
			"  { symbol = \"YYYX\", origin = \"download\" },\n" +
			"  { symbol = \"AAPL\", name = \"Old\", origin = \"builtin\" },\n" +
			"  { symbol = \"zzzx\" },\n]\ncfd = [{ symbol = \"US30\", name = \"Mine\" }]\n"
		require.NoError(t, os.WriteFile(path, []byte(user), 0o644))
		database, err := LoadFrom(directory)
		require.NoError(t, err)
		entries, err := database.Entries(CategoryStock)
		require.NoError(t, err)
		names := map[string]Entry{}
		for _, entry := range entries {
			names[entry.Symbol] = entry
		}
		require.Equal(t, OriginUser, names["ZZZX"].Origin)
		require.Equal(t, `User "quoted"`, names["ZZZX"].Name)
		require.Equal(t, OriginDownload, names["YYYX"].Origin)
		require.Equal(t, "Apple Inc.", names["AAPL"].Name)
		require.NotContains(t, names, "zzzx")
		require.Equal(t, []string{"JUNK"}, database.Rules().Stopwords)
		require.Equal(t, "Mine", classifyTop(t, database, "us30.csv").Name)
		require.Empty(t, database.Classify("dj30.csv"))
		require.Equal(t, "ZZZX", classifyTop(t, database, "ZZZX.csv").Symbol)
		require.Equal(t, 2026, database.Summary()[5].Updated.Year())
	}
	{
		require.NoError(t, os.WriteFile(path, []byte("version = 1\nbad = 1\n"), 0o644))
		_, err := LoadFrom(directory)
		require.ErrorContains(t, err, "unknown key 'bad'")
		require.NoError(t, os.WriteFile(path, []byte("[symbols]\nother = []\n"), 0o644))
		_, err = LoadFrom(directory)
		require.ErrorIs(t, err, ErrInvalidCategory)
		require.NoError(t, os.WriteFile(path, []byte("[symbols]\nstock = [{ name = \"x\" }]\n"),
			0o644))
		_, err = LoadFrom(directory)
		require.ErrorContains(t, err, "empty symbol in entry 1 of 'stock'")
		require.NoError(t, os.WriteFile(path, []byte("version = \n"), 0o644))
		_, err = LoadFrom(directory)
		require.Error(t, err)
	}
	{
		blocked := filepath.Join(directory, "blocked")
		require.NoError(t, os.WriteFile(blocked, nil, 0o644))
		_, err := LoadFrom(filepath.Join(blocked, "inner"))
		require.Error(t, err)
		require.NoError(t, os.Mkdir(filepath.Join(directory, "folder"), 0o755))
		require.NoError(t, os.Mkdir(filepath.Join(directory, "folder", FileName), 0o755))
		_, err = LoadFrom(filepath.Join(directory, "folder"))
		require.Error(t, err)
	}
}

func TestLoad_ConfigDirectory(t *testing.T) {
	{
		home := t.TempDir()
		t.Setenv("XDG_CONFIG_HOME", home)
		database, err := Load()
		require.NoError(t, err)
		require.Equal(t, filepath.Join(home, DirectoryName, FileName), database.Path())
	}
	{
		t.Setenv("XDG_CONFIG_HOME", "")
		t.Setenv("HOME", "")
		require.NoError(t, os.Unsetenv("HOME"))
		_, err := Load()
		require.Error(t, err)
	}
	{
		home := t.TempDir()
		t.Setenv("XDG_CONFIG_HOME", home)
		require.NoError(t, os.WriteFile(filepath.Join(home, DirectoryName), nil, 0o644))
		_, err := Load()
		require.Error(t, err)
	}
}

func TestUpdate_Sources(t *testing.T) {
	server := makeSources(t, map[string]string{"/currency.xml": currencyXML,
		"/crypto.json": cryptoJSON, "/nasdaq.txt": nasdaqText, "/other.txt": otherText,
		"/bad.txt": "garbage", "/empty.txt": "", "/bad.json": "{", "/none.json": `{"symbols":[]}`,
		"/bad.xml": "<", "/none.xml": "<ISO_4217/>"})
	defer server.Close()
	directory := t.TempDir()
	database, err := LoadFrom(directory)
	require.NoError(t, err)
	ctx := context.Background()
	{
		require.NoError(t, database.SetSources(CategoryCurrency, []string{server.URL + "/currency.xml"}))
		report, err := database.Update(ctx, server.Client(), CategoryMetal)
		require.NoError(t, err)
		require.Equal(t, CategoryMetal, report.Category)
		require.Equal(t, 1, report.Added)
		require.Zero(t, report.Removed)
		require.Equal(t, 4, report.Total)
		require.Equal(t, "NWC", classifyTop(t, database, "NWCUSD.csv").Base)
		entries, err := database.Entries(CategoryCurrency)
		require.NoError(t, err)
		for _, entry := range entries {
			require.NotEqual(t, "BOV", entry.Symbol)
			require.NotEqual(t, "XDR", entry.Symbol)
		}
	}
	{
		require.NoError(t, database.SetSources(CategoryCrypto, []string{server.URL + "/crypto.json"}))
		report, err := database.Update(ctx, server.Client(), CategoryCrypto)
		require.NoError(t, err)
		require.Equal(t, 1, report.Added)
		require.Equal(t, "NEWTUSDT", classifyTop(t, database, "newtusdt.csv").Symbol)
		require.Empty(t, database.Classify("OLDCUSDT.csv"))
	}
	{
		require.NoError(t, database.SetSources(CategoryStock,
			[]string{server.URL + "/nasdaq.txt", server.URL + "/other.txt"}))
		report, err := database.Update(ctx, server.Client(), CategoryStock)
		require.NoError(t, err)
		require.Equal(t, 4, report.Added)
		entries, err := database.Entries(CategoryStock)
		require.NoError(t, err)
		names := map[string]Entry{}
		for _, entry := range entries {
			names[entry.Symbol] = entry
		}
		require.Equal(t, OriginBuiltin, names["AAPL"].Origin)
		require.Equal(t, OriginDownload, names["ZVZZT"].Origin)
		require.Equal(t, "NYSE Arca", names["SPY"].Exchange)
		require.Equal(t, "NASDAQ", names["QQQX"].Exchange)
		require.NotContains(t, names, "ZXYZ")
		require.NotContains(t, names, "BRK.B")
		require.Equal(t, "A", names["A"].Symbol)
	}
	{
		require.NoError(t, database.SetSources(CategoryStock, []string{server.URL + "/other.txt"}))
		report, err := database.Update(ctx, server.Client(), CategoryStock)
		require.NoError(t, err)
		require.Zero(t, report.Added)
		require.Equal(t, 2, report.Removed)
		reloaded, err := LoadFrom(directory)
		require.NoError(t, err)
		require.Equal(t, database.Summary(), reloaded.Summary())
	}
	{
		_, err := database.Update(ctx, server.Client(), CategoryFuture)
		require.ErrorIs(t, err, ErrInvalidCategory)
		for _, source := range []string{"/missing", "/bad.txt", "/empty.txt"} {
			require.NoError(t, database.SetSources(CategoryStock, []string{server.URL + source}))
			_, err = database.Update(ctx, server.Client(), CategoryStock)
			require.Error(t, err, source)
		}
		for _, source := range []string{"/bad.json", "/none.json"} {
			require.NoError(t, database.SetSources(CategoryCrypto, []string{server.URL + source}))
			_, err = database.Update(ctx, server.Client(), CategoryCrypto)
			require.Error(t, err, source)
		}
		for _, source := range []string{server.URL + "/bad.xml", server.URL + "/none.xml", "://bad"} {
			require.NoError(t, database.SetSources(CategoryCurrency, []string{source}))
			_, err = database.Update(ctx, server.Client(), CategoryCurrency)
			require.Error(t, err, source)
		}
		require.NoError(t, database.SetSources(CategoryCurrency, nil))
		_, err = database.Update(ctx, server.Client(), CategoryCurrency)
		require.ErrorContains(t, err, "no download sources")
		require.NoError(t, database.SetSources(CategoryCurrency, []string{"http://127.0.0.1:1/x"}))
		_, err = database.Update(ctx, server.Client(), CategoryCurrency)
		require.Error(t, err)
	}
}
