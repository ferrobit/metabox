package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"slices"

	"orion.io/tools/metabox/pkg/catalog"
	"orion.io/tools/metabox/pkg/config"
	"orion.io/tools/metabox/pkg/market/import/download"
	"orion.io/tools/metabox/pkg/market/quote"
)

type webRecord struct {
	Folder  string      `json:"folder"`
	Sources []webSource `json:"sources"`
}

// NOTE: `Parts` tells that the site gives an archive in many files: the threads of a download
// fetch the files of one archive, not several archives.
type webSource struct {
	download.Info
	Parts bool `json:"parts"`
}

func (self *apiHandler) source(id string) (download.Source, error) {
	index := slices.IndexFunc(self.sources, func(item download.Source) bool {
		return item.Info().ID == id
	})
	if index < 0 {
		return nil, fmt.Errorf("web source '%v': %w", id, os.ErrNotExist)
	}
	return self.sources[index], nil
}

func (self *apiHandler) listWeb(writer http.ResponseWriter, request *http.Request) {
	folder, err := config.Downloads()
	if err != nil {
		writeError(writer, err)
		return
	}
	result := webRecord{Folder: folder, Sources: make([]webSource, len(self.sources))}
	for index, source := range self.sources {
		_, parts := source.(download.PartsSource)
		result.Sources[index] = webSource{Info: source.Info(), Parts: parts}
	}
	slices.SortStableFunc(result.Sources, func(left, right webSource) int {
		return compareText(left.Title, right.Title)
	})
	writeJSON(writer, http.StatusOK, result)
}

func (self *apiHandler) listWebSymbols(writer http.ResponseWriter, request *http.Request) {
	query := request.URL.Query()
	if source, err := self.source(request.PathValue("source")); err != nil {
		writeError(writer, err)
	} else if result, err := self.catalog.DownloadSymbols(request.Context(), query.Get("kind"),
		source, quote.Data(query.Get("data"))); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusOK, result)
	}
}

func (self *apiHandler) startWeb(writer http.ResponseWriter, request *http.Request) {
	var body catalog.DownloadRequest
	source, err := self.source(request.PathValue("source"))
	if err != nil {
		writeError(writer, err)
	} else if err = json.NewDecoder(http.MaxBytesReader(writer, request.Body, MaxRequestSize)).
		Decode(&body); err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": err.Error()})
	} else if body.Folder, err = config.Downloads(); err != nil {
		writeError(writer, err)
	} else if status, err := self.catalog.StartDownload(body, source, self.factory,
		self.dictionary); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusAccepted, status)
	}
}
