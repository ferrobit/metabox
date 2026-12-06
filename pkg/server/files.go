package server

import (
	"cmp"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"orion.io/tools/metabox/pkg/catalog"
	"orion.io/tools/metabox/pkg/market/import/walker"
)

type fileRecord struct {
	Name     string    `json:"name"`
	Kind     string    `json:"kind"`
	Database bool      `json:"database,omitempty"`
	Size     int64     `json:"size"`
	Modified time.Time `json:"modified"`
}

type folderRecord struct {
	Path    string       `json:"path"`
	Parent  string       `json:"parent"`
	Home    string       `json:"home"`
	Entries []fileRecord `json:"entries"`
}

const (
	FileKindDirectory = "directory"
	FileKindArchive   = "archive"
	FileKindFile      = "file"
)

func homeDirectory() string {
	if home, err := os.UserHomeDir(); err == nil {
		return home
	}
	return string(filepath.Separator)
}

func readFolder(path string, hidden bool) (folderRecord, error) {
	if path == "" {
		path = homeDirectory()
	} else if !filepath.IsAbs(path) {
		return folderRecord{}, fmt.Errorf("%w: path '%v' is not absolute", catalog.ErrInvalidName,
			path)
	}
	path = filepath.Clean(path)
	entries, err := os.ReadDir(path)
	if err != nil {
		return folderRecord{}, fmt.Errorf("failed to read folder '%v': %w", path, err)
	}
	result := folderRecord{Path: path, Home: homeDirectory(), Entries: []fileRecord{}}
	if parent := filepath.Dir(path); parent != path {
		result.Parent = parent
	}
	for _, entry := range entries {
		if !hidden && strings.HasPrefix(entry.Name(), ".") {
			continue
		} else if info, err := os.Stat(filepath.Join(path, entry.Name())); err != nil {
			continue
		} else if info.IsDir() {
			result.Entries = append(result.Entries, fileRecord{Name: entry.Name(),
				Kind: FileKindDirectory, Database: catalog.IsDatabase(filepath.Join(path,
					entry.Name())), Modified: info.ModTime().UTC()})
		} else if info.Mode().IsRegular() {
			kind := FileKindFile
			if walker.IsArchive(entry.Name()) {
				kind = FileKindArchive
			}
			result.Entries = append(result.Entries, fileRecord{Name: entry.Name(), Kind: kind,
				Size: info.Size(), Modified: info.ModTime().UTC()})
		}
	}
	slices.SortFunc(result.Entries, func(left, right fileRecord) int {
		if leftDirectory, rightDirectory := left.Kind == FileKindDirectory,
			right.Kind == FileKindDirectory; leftDirectory != rightDirectory {
			if leftDirectory {
				return -1
			}
			return 1
		}
		return cmp.Or(cmp.Compare(strings.ToLower(left.Name), strings.ToLower(right.Name)),
			cmp.Compare(left.Name, right.Name))
	})
	return result, nil
}

func (self *apiHandler) listFolder(writer http.ResponseWriter, request *http.Request) {
	query := request.URL.Query()
	if folder, err := readFolder(query.Get("path"), query.Get("hidden") == "1"); err != nil {
		writeError(writer, err)
	} else {
		writeJSON(writer, http.StatusOK, folder)
	}
}
