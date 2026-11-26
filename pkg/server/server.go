package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"time"

	"orion.io/tools/metabox/pkg/catalog"
	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/web"
)

type apiHandler struct {
	catalog *catalog.Catalog
}

type quoteRecord struct {
	Time uint64  `json:"time"`
	Bid  float64 `json:"bid"`
	Ask  float64 `json:"ask"`
}

const (
	DefaultAddress    = ":8800"
	DefaultCount      = 1000
	MaxCount          = 10000
	MaxImportSize     = 1 << 30
	ReadHeaderTimeout = 10 * time.Second
)

func NewHandler(catalog *catalog.Catalog) http.Handler {
	api := &apiHandler{catalog: catalog}
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(web.Files))
	mux.HandleFunc("GET /api/{kind}/providers", api.listProviders)
	mux.HandleFunc("POST /api/{kind}/providers", api.createProvider)
	mux.HandleFunc("POST /api/{kind}/providers/{provider}/symbols", api.importSymbol)
	mux.HandleFunc("GET /api/{kind}/providers/{provider}/symbols/{symbol}/quotes",
		api.readQuotes)
	return mux
}

func Run(address string, catalog *catalog.Catalog) error {
	server := &http.Server{Addr: address, Handler: NewHandler(catalog),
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
	if errors.Is(err, catalog.ErrInvalidName) {
		status = http.StatusBadRequest
	} else if errors.Is(err, os.ErrExist) {
		status = http.StatusConflict
	} else if errors.Is(err, os.ErrNotExist) {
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

func (self *apiHandler) importSymbol(writer http.ResponseWriter, request *http.Request) {
	reader := http.MaxBytesReader(writer, request.Body, MaxImportSize)
	if name, count, err := self.catalog.ImportSymbol(request.PathValue("kind"),
		request.PathValue("provider"), request.URL.Query().Get("name"), reader); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusCreated, map[string]any{"name": name, "count": count})
	}
}

func (self *apiHandler) readQuotes(writer http.ResponseWriter, request *http.Request) {
	query := request.URL.Query()
	from, count := uint64(0), DefaultCount
	if value := query.Get("from"); value != "" {
		if parsed, err := strconv.ParseUint(value, 10, 64); err != nil {
			writeError(writer, fmt.Errorf("%w: from %q", catalog.ErrInvalidName, value))
			return
		} else {
			from = parsed
		}
	}
	if value := query.Get("count"); value != "" {
		if parsed, err := strconv.Atoi(value); err != nil || parsed <= 0 {
			writeError(writer, fmt.Errorf("%w: count %q", catalog.ErrInvalidName, value))
			return
		} else {
			count = min(parsed, MaxCount)
		}
	}
	target := make([]quote.Tick, count)
	count, err := self.catalog.ReadQuotes(request.PathValue("kind"),
		request.PathValue("provider"), request.PathValue("symbol"), from, target)
	if err != nil {
		writeError(writer, err)
		return
	}
	result := make([]quoteRecord, count)
	for index := range result {
		record := &target[index]
		result[index] = quoteRecord{Time: catalog.QuoteKey(record),
			Bid: float64(record.Price.Bid), Ask: float64(record.Price.Ask)}
	}
	writeJSON(writer, http.StatusOK, result)
}
