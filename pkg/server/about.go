package server

import (
	"net/http"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
)

type aboutRecord struct {
	Version  string         `json:"version"`
	Revision string         `json:"revision"`
	Built    string         `json:"built"`
	Modified bool           `json:"modified"`
	Go       string         `json:"go"`
	System   string         `json:"system"`
	Modules  []moduleRecord `json:"modules"`
}

type moduleRecord struct {
	Path    string `json:"path"`
	Version string `json:"version"`
	Local   bool   `json:"local"`
}

const (
	Version       = "0.2.0"
	RevisionWidth = 12
)

func readAbout(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, makeAboutRecord())
}

func makeAboutRecord() aboutRecord {
	result := aboutRecord{Version: Version, Go: runtime.Version(),
		System: runtime.GOOS + "/" + runtime.GOARCH, Modules: []moduleRecord{}}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return result
	}
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			result.Revision = setting.Value[:min(len(setting.Value), RevisionWidth)]
		case "vcs.time":
			result.Built = setting.Value
		case "vcs.modified":
			result.Modified = setting.Value == "true"
		}
	}
	for _, module := range info.Deps {
		record := moduleRecord{Path: module.Path, Version: module.Version}
		if module.Replace != nil {
			record.Local = module.Replace.Version == ""
			if !record.Local {
				record.Version = module.Replace.Version
			}
		}
		result.Modules = append(result.Modules, record)
	}
	slices.SortFunc(result.Modules, func(first, second moduleRecord) int {
		return strings.Compare(first.Path, second.Path)
	})
	return result
}
