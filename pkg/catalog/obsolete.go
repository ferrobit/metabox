package catalog

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/BurntSushi/toml"

	"github.com/ferrobit/go-series"
)

type seriesHeader struct {
	Version int `toml:"version"`
}

// NOTE: A database of a format older than series.OldestVersion cannot be opened. An import moves
// it to the removed folder and writes a new one; reading reports this error.
var ErrObsolete = errors.New("database has an old format")

func formatVersion(path string) int {
	var header seriesHeader
	if _, err := toml.DecodeFile(filepath.Join(path, series.ConfigName), &header); err != nil {
		return 0
	}
	return header.Version
}

func obsolete(path string) (int, bool) {
	version := formatVersion(path)
	return version, version > 0 && version < series.OldestVersion
}

// NOTE: The result is the new path of the old database and empty when nothing was moved.
func (self *Catalog) retire(kind, provider, symbol string) (string, error) {
	path, name, err := self.symbolPath(kind, provider, symbol)
	if err != nil {
		return "", fmt.Errorf("failed to resolve symbol path: %w", err)
	}
	version, old := obsolete(path)
	if !old {
		return "", nil
	}
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.release(path)
	result, err := self.shelve(path)
	if err != nil {
		return "", fmt.Errorf("failed to move old database '%v': %w", name, err)
	}
	self.log.Warn("database '%v' has an old format (%v), the oldest one read is (%v): moved to "+
		"'%v'", path, version, series.OldestVersion, result)
	return result, nil
}
