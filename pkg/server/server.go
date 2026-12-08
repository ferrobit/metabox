package server

import (
	"bufio"
	"cmp"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"orion.io/tools/metabox/pkg/catalog"
	"orion.io/tools/metabox/pkg/config"
	"orion.io/tools/metabox/pkg/desk"
	"orion.io/tools/metabox/pkg/gui/web"
	imports "orion.io/tools/metabox/pkg/market/import"
	"orion.io/tools/metabox/pkg/market/import/download"
	"orion.io/tools/metabox/pkg/market/import/providers"
	"orion.io/tools/metabox/pkg/market/import/symbols"
	"orion.io/tools/metabox/pkg/market/quote"
)

type apiHandler struct {
	catalog    *catalog.Catalog
	factory    *imports.Factory
	dictionary *symbols.Database
	client     *http.Client
	sources    []download.Source
}

type matchRecord struct {
	Info      imports.Info `json:"info"`
	Symbol    string       `json:"symbol"`
	Timeframe string       `json:"timeframe"`
}

type dictionaryRecord struct {
	Path       string            `json:"path"`
	Rules      symbols.Rules     `json:"rules"`
	Categories []symbols.Summary `json:"categories"`
}

type databaseRecord struct {
	DataPath  string                 `json:"dataPath"`
	Database  config.Database        `json:"database"`
	Defaults  config.Database        `json:"defaults"`
	Levels    map[string]string      `json:"defaultLevels"`
	Benchmark int64                  `json:"benchmarkSize"`
	Options   config.DatabaseOptions `json:"options"`
	Cores     int                    `json:"cores"`
}

type databaseUpdate struct {
	DataPath string          `json:"dataPath"`
	Database config.Database `json:"database"`
}

type quoteRecord struct {
	Time uint64  `json:"time"`
	Bid  float64 `json:"bid"`
	Ask  float64 `json:"ask"`
}

type candleRecord struct {
	Time  uint64  `json:"time"`
	Open  float64 `json:"open"`
	High  float64 `json:"high"`
	Low   float64 `json:"low"`
	Close float64 `json:"close"`
}

const (
	DefaultAddress    = "127.0.0.1:8800"
	DefaultCount      = 1000
	MaxCount          = 10000
	MaxImportSize     = 1 << 30
	MaxRequestSize    = 64 << 20
	ReadHeaderTimeout = 10 * time.Second
)

const (
	FilesDelete = "delete"
	FilesKeep   = "keep"
)

const (
	FormatJSON                 = "json"
	FieldsHeader               = "X-Record-Fields"
	RecordsHeader              = "X-Source-Records"
	GapHeader                  = "X-Gap-Least"
	GapFields                  = "start,end"
	GapRecordSize              = 2 * 8
	QuoteFields                = "time,bid,ask"
	CandleFields               = "time,index,open,close,low,high"
	QuoteRecordSize            = 3 * 8
	CandleRecordSize           = 6 * 8
	MaxIndex                   = 1 << 40
	MicrosecondsPerMillisecond = 1000
	MillisecondsPerSecond      = 1000
)

func NewHandler(catalog *catalog.Catalog, dictionary *symbols.Database,
	terminals *desk.Manager) http.Handler {
	return makeHandler(catalog, dictionary, terminals, providers.NewSources())
}

func makeHandler(catalog *catalog.Catalog, dictionary *symbols.Database,
	terminals *desk.Manager, sources []download.Source) http.Handler {
	api := &apiHandler{catalog: catalog, factory: providers.NewFactory(), dictionary: dictionary,
		client: &http.Client{Timeout: symbols.UpdateTimeout}, sources: sources}
	catalog.SetDictionary(dictionary)
	mux := http.NewServeMux()
	addDeskRoutes(mux, terminals)
	addSynapseRoutes(mux, catalog.Directory())
	mux.Handle("GET /", http.FileServerFS(web.Files))
	mux.HandleFunc("POST /api/ping", hub.watchdog.ping)
	mux.HandleFunc("POST /api/browser", openBrowser)
	mux.HandleFunc("GET /api/about", readAbout)
	mux.HandleFunc("GET /api/messages", hub.messages.list)
	mux.HandleFunc("POST /api/messages/{id}/confirm", hub.messages.confirm)
	mux.HandleFunc("POST /api/log", hub.logs.write)
	mux.HandleFunc("GET /api/settings/log", hub.logs.read)
	mux.HandleFunc("PUT /api/settings/log", hub.logs.update)
	mux.HandleFunc("GET /api/import/formats", api.listFormats)
	mux.HandleFunc("POST /api/import/detect", api.detectFormat)
	mux.HandleFunc("GET /api/files", api.listFolder)
	mux.HandleFunc("POST /api/import/scan", api.scanFolder)
	mux.HandleFunc("POST /api/import/run", api.startImport)
	mux.HandleFunc("GET /api/import/web", api.listWeb)
	mux.HandleFunc("GET /api/import/web/{source}/symbols", api.listWebSymbols)
	mux.HandleFunc("POST /api/import/web/{source}", api.startWeb)
	mux.HandleFunc("GET /api/import/jobs/{id}", api.readJob)
	mux.HandleFunc("POST /api/import/jobs/{id}/cancel", api.cancelJob)
	mux.HandleFunc("GET /api/settings/database", api.readDatabase)
	mux.HandleFunc("PUT /api/settings/database", api.updateDatabase)
	mux.HandleFunc("GET /api/database/benchmark", api.readBenchmark)
	mux.HandleFunc("POST /api/database/benchmark", api.startBenchmark)
	mux.HandleFunc("POST /api/database/benchmark/cancel", api.cancelBenchmark)
	mux.HandleFunc("GET /api/dictionary", api.listDictionary)
	mux.HandleFunc("POST /api/dictionary/reload", api.reloadDictionary)
	mux.HandleFunc("GET /api/dictionary/classify", api.classifyPath)
	mux.HandleFunc("GET /api/dictionary/symbols/{category}", api.readDictionary)
	mux.HandleFunc("POST /api/dictionary/symbols/{category}/update", api.updateDictionary)
	mux.HandleFunc("GET /api/{kind}/providers", api.listProviders)
	mux.HandleFunc("POST /api/{kind}/providers", api.createProvider)
	mux.HandleFunc("DELETE /api/{kind}/providers/{provider}", api.removeProvider)
	mux.HandleFunc("POST /api/{kind}/providers/{provider}/symbols", api.importSymbol)
	mux.HandleFunc("GET /api/{kind}/providers/{provider}/symbols/{symbol}", api.readSymbol)
	mux.HandleFunc("DELETE /api/{kind}/providers/{provider}/symbols/{symbol}", api.removeSymbol)
	mux.HandleFunc("POST /api/{kind}/providers/{provider}/symbols/{symbol}/folder",
		api.openFolder)
	mux.HandleFunc("GET /api/{kind}/providers/{provider}/symbols/{symbol}/range", api.readRange)
	mux.HandleFunc("GET /api/{kind}/providers/{provider}/symbols/{symbol}/gaps", api.readGaps)
	mux.HandleFunc("GET /api/{kind}/providers/{provider}/symbols/{symbol}/quotes",
		api.readQuotes)
	mux.HandleFunc("GET /api/{kind}/providers/{provider}/symbols/{symbol}/candles",
		api.readCandles)
	return mux
}

func Run(address string, catalog *catalog.Catalog, dictionary *symbols.Database,
	terminals *desk.Manager) error {
	server := &http.Server{Addr: address, Handler: NewHandler(catalog, dictionary, terminals),
		ReadHeaderTimeout: ReadHeaderTimeout}
	if err := server.ListenAndServe(); err != nil {
		return fmt.Errorf("server.Run failed to listen on '%v': %w", address, err)
	}
	return nil
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}

func writeError(writer http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	if errors.Is(err, catalog.ErrInvalidName) || errors.Is(err, symbols.ErrInvalidCategory) ||
		errors.Is(err, desk.ErrInvalid) {
		status = http.StatusBadRequest
	} else if errors.Is(err, os.ErrExist) || errors.Is(err, catalog.ErrBusy) ||
		errors.Is(err, catalog.ErrBenchmarkBusy) || errors.Is(err, catalog.ErrObsolete) ||
		errors.Is(err, desk.ErrRejected) {
		status = http.StatusConflict
	} else if errors.Is(err, os.ErrNotExist) || errors.Is(err, desk.ErrNotFound) {
		status = http.StatusNotFound
	}
	writeJSON(writer, status, map[string]string{"error": err.Error()})
}

func (self *apiHandler) listProviders(writer http.ResponseWriter, request *http.Request) {
	if providers, err := self.catalog.Providers(request.PathValue("kind")); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusOK, providers)
	}
}

func (self *apiHandler) createProvider(writer http.ResponseWriter, request *http.Request) {
	var body struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(writer, request.Body, 4096)).
		Decode(&body); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": err.Error()})
	} else if name, err := self.catalog.CreateProvider(request.PathValue("kind"),
		body.Name); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusCreated, map[string]string{"name": name})
	}
}

func (self *apiHandler) listFormats(writer http.ResponseWriter, request *http.Request) {
	importers := self.factory.Importers()
	result := make([]imports.Info, len(importers))
	for index, importer := range importers {
		result[index] = importer.Info()
		result[index].Data = imports.DataOf(importer)
	}
	slices.SortStableFunc(result, compareFormats)
	writeJSON(writer, http.StatusOK, result)
}

func compareFormats(left, right imports.Info) int {
	return cmp.Or(compareText(left.ProviderID, right.ProviderID), compareText(left.Title, right.Title))
}

func compareText(left, right string) int {
	return cmp.Or(strings.Compare(strings.ToUpper(left), strings.ToUpper(right)),
		strings.Compare(left, right))
}

func (self *apiHandler) detectFormat(writer http.ResponseWriter, request *http.Request) {
	head, err := io.ReadAll(io.LimitReader(request.Body, imports.HeadSize))
	if err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	matches := self.factory.Detect(request.URL.Query().Get("file"), head)
	result := make([]matchRecord, len(matches))
	for index, match := range matches {
		result[index] = matchRecord{Info: match.Importer.Info(), Symbol: match.Symbol,
			Timeframe: match.Timeframe}
		result[index].Info.Data = imports.DataOf(match.Importer)
	}
	writeJSON(writer, http.StatusOK, result)
}

func (self *apiHandler) scanFolder(writer http.ResponseWriter, request *http.Request) {
	var body struct {
		Kind     string `json:"kind"`
		Provider string `json:"provider"`
		Path     string `json:"path"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(writer, request.Body, 4096)).
		Decode(&body); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": err.Error()})
	} else if plan, err := self.catalog.Scan(request.Context(), body.Kind, body.Provider,
		body.Path, self.factory, self.dictionary); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusOK, plan)
	}
}

func (self *apiHandler) startImport(writer http.ResponseWriter, request *http.Request) {
	var body catalog.ImportRequest
	if err := json.NewDecoder(http.MaxBytesReader(writer, request.Body, MaxRequestSize)).
		Decode(&body); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": err.Error()})
	} else if status, err := self.catalog.StartImport(body, self.factory,
		self.dictionary); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusAccepted, status)
	}
}

func (self *apiHandler) readJob(writer http.ResponseWriter, request *http.Request) {
	if id, err := strconv.Atoi(request.PathValue("id")); err != nil {
		writeError(writer, fmt.Errorf("%w: job %q", catalog.ErrInvalidName,
			request.PathValue("id")))
	} else if status, err := self.catalog.JobStatus(id); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusOK, status)
	}
}

func (self *apiHandler) cancelJob(writer http.ResponseWriter, request *http.Request) {
	if id, err := strconv.Atoi(request.PathValue("id")); err != nil {
		writeError(writer, fmt.Errorf("%w: job %q", catalog.ErrInvalidName,
			request.PathValue("id")))
	} else if status, err := self.catalog.CancelJob(id); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusOK, status)
	}
}

func (self *apiHandler) databaseRecord() databaseRecord {
	return databaseRecord{DataPath: self.catalog.Root(), Database: self.catalog.Database(),
		Defaults: config.DefaultDatabase(), Levels: config.DefaultLevels(),
		Benchmark: config.DefaultBenchmarkSize(), Options: config.Options(), Cores: runtime.NumCPU()}
}

func (self *apiHandler) readDatabase(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, self.databaseRecord())
}

func (self *apiHandler) updateDatabase(writer http.ResponseWriter, request *http.Request) {
	var body databaseUpdate
	if err := json.NewDecoder(http.MaxBytesReader(writer, request.Body, MaxRequestSize)).
		Decode(&body); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": err.Error()})
	} else if err = body.Database.Validate(); err != nil {
		writeError(writer, fmt.Errorf("%w: %w", catalog.ErrInvalidName, err))
	} else if err = self.catalog.SaveRoot(body.DataPath); err != nil {
		writeError(writer, err)
	} else if err = self.catalog.SaveDatabase(body.Database); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusOK, self.databaseRecord())
	}
}

func (self *apiHandler) readBenchmark(writer http.ResponseWriter, request *http.Request) {
	if status, err := self.catalog.BenchmarkStatus(); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusOK, status)
	}
}

func (self *apiHandler) startBenchmark(writer http.ResponseWriter, request *http.Request) {
	var body catalog.BenchmarkRequest
	if err := json.NewDecoder(http.MaxBytesReader(writer, request.Body, MaxRequestSize)).
		Decode(&body); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": err.Error()})
	} else if status, err := self.catalog.StartBenchmark(body); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusAccepted, status)
	}
}

func (self *apiHandler) cancelBenchmark(writer http.ResponseWriter, request *http.Request) {
	if status, err := self.catalog.CancelBenchmark(); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusOK, status)
	}
}

func (self *apiHandler) listDictionary(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, self.dictionaryRecord())
}

func (self *apiHandler) reloadDictionary(writer http.ResponseWriter, request *http.Request) {
	if err := self.dictionary.Reload(); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusOK, self.dictionaryRecord())
	}
}

func (self *apiHandler) dictionaryRecord() dictionaryRecord {
	return dictionaryRecord{Path: self.dictionary.Path(), Rules: self.dictionary.Rules(),
		Categories: self.dictionary.Summary()}
}

func (self *apiHandler) classifyPath(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, self.dictionary.Classify(request.URL.Query().Get("path")))
}

func (self *apiHandler) readDictionary(writer http.ResponseWriter, request *http.Request) {
	category := symbols.Category(request.PathValue("category"))
	if entries, err := self.dictionary.Entries(category); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusOK, entries)
	}
}

func (self *apiHandler) updateDictionary(writer http.ResponseWriter, request *http.Request) {
	ctx, cancel := context.WithTimeout(request.Context(), symbols.UpdateTimeout)
	defer cancel()
	category := symbols.Category(request.PathValue("category"))
	if report, err := self.dictionary.Update(ctx, self.client, category); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusOK, report)
	}
}

func (self *apiHandler) importSymbol(writer http.ResponseWriter, request *http.Request) {
	query := request.URL.Query()
	reader := bufio.NewReaderSize(http.MaxBytesReader(writer, request.Body, MaxImportSize),
		imports.HeadSize)
	name, file := query.Get("name"), query.Get("file")
	importer, symbol, err := self.findImporter(quote.Format(query.Get("format")),
		quote.Version(query.Get("version")), file, reader)
	if err != nil {
		writeError(writer, err)
		return
	} else if name == "" {
		name = symbol
	}
	database, err := readDatabaseQuery(query.Get("database"), self.catalog.Database())
	if err != nil {
		writeError(writer, err)
		return
	}
	options := catalog.ImportOptions{Database: database,
		Separate: query.Get("separate") == "true"}
	if name, count, err := self.catalog.ImportSymbolWith(request.PathValue("kind"),
		request.PathValue("provider"), name, file, options, importer, reader); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusCreated, map[string]any{"name": name, "count": count,
			"format": importer.Info().Format, "data": imports.DataOf(importer)})
	}
}

func (self *apiHandler) findImporter(format quote.Format, version quote.Version, file string,
	reader *bufio.Reader) (imports.Importer, string, error) {
	if format != "" {
		if importer, err := self.factory.Find(format, version); err != nil {
			return nil, "", fmt.Errorf("%w: %w", catalog.ErrInvalidName, err)
		} else {
			return importer, "", nil
		}
	}
	head, err := reader.Peek(imports.HeadSize)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, bufio.ErrBufferFull) {
		return nil, "", fmt.Errorf("failed to read file head: %w", err)
	}
	switch matches := self.factory.Detect(file, head); len(matches) {
	case 0:
		return nil, "", fmt.Errorf("%w: unknown file format", catalog.ErrInvalidName)
	case 1:
		return matches[0].Importer, matches[0].Symbol, nil
	default:
		names := make([]string, len(matches))
		for index, match := range matches {
			names[index] = string(match.Importer.Info().Format)
		}
		return nil, "", fmt.Errorf("%w: ambiguous file format (%v)", catalog.ErrInvalidName,
			strings.Join(names, ", "))
	}
}

func (self *apiHandler) readSymbol(writer http.ResponseWriter, request *http.Request) {
	if info, err := self.catalog.SymbolInfo(request.PathValue("kind"),
		request.PathValue("provider"), request.PathValue("symbol")); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusOK, info)
	}
}

func (self *apiHandler) openFolder(writer http.ResponseWriter, request *http.Request) {
	// NOTE: The folder opens on the computer of the server, so only its own window may ask.
	if _, err := localAddress(request); err != nil {
		writeJSON(writer, http.StatusForbidden, map[string]string{"error": err.Error()})
	} else if path, err := self.catalog.SymbolFolder(request.PathValue("kind"),
		request.PathValue("provider"), request.PathValue("symbol")); err != nil {
		writeError(writer, err)
	} else if err = startCommand(folderCommand(path)); err != nil {
		writeJSON(writer, http.StatusInternalServerError, map[string]string{"error": err.Error()})
	} else {
		writer.WriteHeader(http.StatusNoContent)
	}
}

// NOTE: Files of the computer of the server are deleted, so only its own window may ask. The
// query 'files=keep' takes the database out of the catalog and keeps its files: the answer
// tells where they are now.
func (self *apiHandler) removeProvider(writer http.ResponseWriter, request *http.Request) {
	if _, err := localAddress(request); err != nil {
		writeJSON(writer, http.StatusForbidden, map[string]string{"error": err.Error()})
	} else if keep, err := keepFiles(request); err != nil {
		writeError(writer, err)
	} else if kept, err := self.catalog.RemoveProvider(request.PathValue("kind"),
		request.PathValue("provider"), keep); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusOK, map[string]string{"kept": kept})
	}
}

func (self *apiHandler) removeSymbol(writer http.ResponseWriter, request *http.Request) {
	if _, err := localAddress(request); err != nil {
		writeJSON(writer, http.StatusForbidden, map[string]string{"error": err.Error()})
	} else if keep, err := keepFiles(request); err != nil {
		writeError(writer, err)
	} else if kept, err := self.catalog.RemoveSymbol(request.PathValue("kind"),
		request.PathValue("provider"), request.PathValue("symbol"), keep); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusOK, map[string]string{"kept": kept})
	}
}

func keepFiles(request *http.Request) (bool, error) {
	switch value := request.URL.Query().Get("files"); value {
	case "", FilesDelete:
		return false, nil
	case FilesKeep:
		return true, nil
	default:
		return false, fmt.Errorf("%w: files '%v'", catalog.ErrInvalidName, value)
	}
}

func (self *apiHandler) readRange(writer http.ResponseWriter, request *http.Request) {
	if result, err := self.catalog.QuoteRange(request.PathValue("kind"),
		request.PathValue("provider"), request.PathValue("symbol")); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusOK, result)
	}
}

// NOTE: The pauses of a tick history that last `least` microseconds or more, see catalog.QuoteGaps:
// pairs of times in milliseconds. The header tells the `least` of the answer.
func (self *apiHandler) readGaps(writer http.ResponseWriter, request *http.Request) {
	query := request.URL.Query()
	least, err := strconv.ParseUint(query.Get("least"), 10, 64)
	if err != nil {
		writeError(writer, fmt.Errorf("%w: least %q", catalog.ErrInvalidName, query.Get("least")))
		return
	}
	gaps, least, err := self.catalog.QuoteGaps(request.Context(), request.PathValue("kind"),
		request.PathValue("provider"), request.PathValue("symbol"), least, nil)
	if err != nil {
		writeError(writer, err)
		return
	}
	writer.Header().Set(GapHeader, strconv.FormatUint(least, 10))
	if query.Get("format") == FormatJSON {
		writeJSON(writer, http.StatusOK, append([]catalog.QuoteGap{}, gaps...))
		return
	}
	result := make([]byte, 0, len(gaps)*GapRecordSize)
	for _, gap := range gaps {
		result = appendFloat(appendFloat(result, float64(gap.Start)/MicrosecondsPerMillisecond),
			float64(gap.End)/MicrosecondsPerMillisecond)
	}
	writeBinary(writer, GapFields, result)
}

func (self *apiHandler) readQuotes(writer http.ResponseWriter, request *http.Request) {
	if request.URL.Query().Get("step") != "" {
		self.reduceQuotes(writer, request)
		return
	}
	from, count, err := readPage(request)
	if err != nil {
		writeError(writer, err)
		return
	}
	target := make([]quote.Tick, count)
	count, err = self.catalog.ReadQuotes(request.PathValue("kind"),
		request.PathValue("provider"), request.PathValue("symbol"), from, target)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeQuotes(writer, request, target[:count])
}

// NOTE: A chart asks for as many ticks as it can draw: `step` microseconds of the range from..to
// give at most six ticks, see catalog.ReduceQuotes. The header tells how many ticks were read.
func (self *apiHandler) reduceQuotes(writer http.ResponseWriter, request *http.Request) {
	var span [3]uint64
	query := request.URL.Query()
	for index, name := range []string{"from", "to", "step"} {
		if value, err := strconv.ParseUint(query.Get(name), 10, 64); err != nil {
			writeError(writer, fmt.Errorf("%w: %v %q", catalog.ErrInvalidName, name,
				query.Get(name)))
			return
		} else {
			span[index] = value
		}
	}
	target, scanned, err := self.catalog.ReduceQuotes(request.Context(),
		request.PathValue("kind"), request.PathValue("provider"), request.PathValue("symbol"),
		span[0], span[1], span[2], nil)
	if err != nil {
		writeError(writer, err)
		return
	}
	writer.Header().Set(RecordsHeader, strconv.FormatInt(scanned, 10))
	writeQuotes(writer, request, target)
}

func writeQuotes(writer http.ResponseWriter, request *http.Request, source []quote.Tick) {
	if request.URL.Query().Get("format") != FormatJSON {
		writeBinary(writer, QuoteFields, encodeQuotes(source))
		return
	}
	result := make([]quoteRecord, len(source))
	for index := range result {
		record := &source[index]
		result[index] = quoteRecord{Time: catalog.QuoteKey(record),
			Bid: float64(record.Price.Bid), Ask: float64(record.Price.Ask)}
	}
	writeJSON(writer, http.StatusOK, result)
}

func (self *apiHandler) readCandles(writer http.ResponseWriter, request *http.Request) {
	query := request.URL.Query()
	from, count, err := readPage(request)
	if err != nil {
		writeError(writer, err)
		return
	}
	first, err := readIndex(query.Get("index"))
	if err != nil {
		writeError(writer, err)
		return
	}
	target := make([]quote.MqlRate, count)
	count, err = self.catalog.ReadCandles(request.PathValue("kind"),
		request.PathValue("provider"), request.PathValue("symbol"), query.Get("timeframe"), from,
		target)
	if err != nil {
		writeError(writer, err)
		return
	}
	writeCandles(writer, request, target[:count], first)
}

func writeCandles(writer http.ResponseWriter, request *http.Request, source []quote.MqlRate,
	first int) {
	if request.URL.Query().Get("format") != FormatJSON {
		writeBinary(writer, CandleFields, encodeCandles(source, first))
		return
	}
	result := make([]candleRecord, len(source))
	for index := range result {
		record := &source[index]
		result[index] = candleRecord{Time: imports.RateKey(record), Open: float64(record.Open),
			High: float64(record.High), Low: float64(record.Low), Close: float64(record.Close)}
	}
	writeJSON(writer, http.StatusOK, result)
}

func readDatabaseQuery(value string, database config.Database) (config.Database, error) {
	if value == "" {
		return database, nil
	} else if err := json.Unmarshal([]byte(value), &database); err != nil {
		return config.Database{}, fmt.Errorf("%w: database settings: %w", catalog.ErrInvalidName,
			err)
	}
	return database, nil
}

func writeBinary(writer http.ResponseWriter, fields string, data []byte) {
	header := writer.Header()
	header.Set("Content-Type", "application/octet-stream")
	header.Set("Content-Length", strconv.Itoa(len(data)))
	header.Set(FieldsHeader, fields)
	writer.WriteHeader(http.StatusOK)
	_, _ = writer.Write(data)
}

func encodeQuotes(source []quote.Tick) []byte {
	result := make([]byte, 0, len(source)*QuoteRecordSize)
	for index := range source {
		record := &source[index]
		result = appendFloat(result, float64(catalog.QuoteKey(record))/MicrosecondsPerMillisecond)
		result = appendFloat(appendFloat(result, float64(record.Price.Bid)),
			float64(record.Price.Ask))
	}
	return result
}

func encodeCandles(source []quote.MqlRate, first int) []byte {
	result := make([]byte, 0, len(source)*CandleRecordSize)
	for index := range source {
		record := &source[index]
		result = appendFloat(result, float64(record.Time)*MillisecondsPerSecond)
		result = appendFloat(result, float64(first+index))
		result = appendFloat(appendFloat(result, float64(record.Open)), float64(record.Close))
		result = appendFloat(appendFloat(result, float64(record.Low)), float64(record.High))
	}
	return result
}

func appendFloat(target []byte, value float64) []byte {
	return binary.LittleEndian.AppendUint64(target, math.Float64bits(value))
}

func readIndex(value string) (int, error) {
	if value == "" {
		return 0, nil
	} else if result, err := strconv.Atoi(value); err != nil || result < -MaxIndex ||
		result > MaxIndex {
		return 0, fmt.Errorf("%w: index %q", catalog.ErrInvalidName, value)
	} else {
		return result, nil
	}
}

func readPage(request *http.Request) (uint64, int, error) {
	query := request.URL.Query()
	from, count := uint64(0), DefaultCount
	if value := query.Get("from"); value != "" {
		if parsed, err := strconv.ParseUint(value, 10, 64); err != nil {
			return 0, 0, fmt.Errorf("%w: from %q", catalog.ErrInvalidName, value)
		} else {
			from = parsed
		}
	}
	if value := query.Get("count"); value != "" {
		if parsed, err := strconv.Atoi(value); err != nil || parsed <= 0 {
			return 0, 0, fmt.Errorf("%w: count %q", catalog.ErrInvalidName, value)
		} else {
			count = min(parsed, MaxCount)
		}
	}
	return from, count, nil
}
