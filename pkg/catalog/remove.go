package catalog

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// NOTE: The catalog lists only '<root>/<kind>': a database that is removed from the catalog but
// keeps its files is moved to '<root>/removed/<kind>/<provider>/<symbol>'.
const RemovedFolder = "removed"

// NOTE: The result is the new path of the files when they are kept and empty when they are
// deleted.
func (self *Catalog) RemoveProvider(kind, provider string, keep bool) (string, error) {
	path, name, err := self.providerPath(kind, provider)
	if err != nil {
		return "", fmt.Errorf("catalog.RemoveProvider failed: %w", err)
	}
	result, err := self.remove(path, keep)
	if err != nil {
		return "", fmt.Errorf("catalog.RemoveProvider failed to remove '%v': %w", name, err)
	}
	return result, nil
}

func (self *Catalog) RemoveSymbol(kind, provider, symbol string, keep bool) (string, error) {
	path, name, err := self.symbolPath(kind, provider, symbol)
	if err != nil {
		return "", fmt.Errorf("catalog.RemoveSymbol failed: %w", err)
	}
	result, err := self.remove(path, keep)
	if err != nil {
		return "", fmt.Errorf("catalog.RemoveSymbol failed to remove '%v': %w", name, err)
	}
	return result, nil
}

func (self *Catalog) remove(path string, keep bool) (string, error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	for _, job := range self.jobs {
		if job.Status().State == JobRunning {
			return "", ErrBusy
		}
	}
	if info, err := os.Stat(path); err != nil {
		return "", fmt.Errorf("failed to find directory '%v': %w", path, err)
	} else if !info.IsDir() {
		return "", fmt.Errorf("%w: path '%v' is not a directory", ErrInvalidName, path)
	}
	if self.release(path); !keep {
		if err := os.RemoveAll(path); err != nil {
			return "", fmt.Errorf("failed to delete directory '%v': %w", path, err)
		}
		return "", nil
	}
	return self.shelve(path)
}

func (self *Catalog) release(path string) {
	for opened, database := range self.databases {
		if opened == path || strings.HasPrefix(opened, path+string(filepath.Separator)) {
			database.freeFunc()
			delete(self.databases, opened)
		}
	}
}

func (self *Catalog) shelve(path string) (string, error) {
	name, err := filepath.Rel(self.root, path)
	if err != nil {
		return "", fmt.Errorf("failed to resolve path '%v': %w", path, err)
	}
	target, err := freePath(filepath.Join(self.root, RemovedFolder, name))
	if err != nil {
		return "", fmt.Errorf("failed to choose a folder for '%v': %w", name, err)
	} else if err = os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return "", fmt.Errorf("failed to create directory for '%v': %w", target, err)
	} else if err = os.Rename(path, target); err != nil {
		return "", fmt.Errorf("failed to move directory '%v': %w", path, err)
	}
	return target, nil
}

func freePath(path string) (string, error) {
	result := path
	for index := range MaxVariants {
		if _, err := os.Stat(result); errors.Is(err, os.ErrNotExist) {
			return result, nil
		} else if err != nil {
			return "", fmt.Errorf("failed to check path '%v': %w", result, err)
		}
		result = fmt.Sprintf("%v-%v", path, index+2)
	}
	return "", fmt.Errorf("too many copies of '%v': %w", path, os.ErrExist)
}
