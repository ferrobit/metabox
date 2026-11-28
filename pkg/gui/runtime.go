package gui

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

const (
	RuntimePattern = "runtime/*/electron-*.zip"
	UnpackedMarker = "metabox-unpacked"
)

func electronName() string {
	if runtime.GOOS == "windows" {
		return "electron.exe"
	}
	return "electron"
}

func unpackRuntime(files fs.FS) (string, error) {
	names, err := fs.Glob(files, RuntimePattern)
	if err != nil {
		return "", fmt.Errorf("failed to list embedded archives: %w", err)
	} else if len(names) == 0 {
		return "", nil
	} else if len(names) > 1 {
		return "", fmt.Errorf("unexpected number of embedded archives (%v)", len(names))
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("failed to find user cache directory: %w", err)
	}
	parent := filepath.Join(cache, ElectronCache, "electron")
	target := filepath.Join(parent, strings.TrimSuffix(path.Base(names[0]), ".zip"))
	result := filepath.Join(target, electronName())
	if _, err = os.Stat(filepath.Join(target, UnpackedMarker)); err == nil {
		return result, nil
	} else if err = unpackArchive(files, names[0], target); err != nil {
		return "", fmt.Errorf("failed to unpack '%v' to '%v': %w", names[0], target, err)
	}
	removeOld(parent, filepath.Base(target))
	return result, nil
}

func unpackArchive(files fs.FS, name, target string) error {
	archive, err := files.Open(name)
	if err != nil {
		return fmt.Errorf("failed to open archive: %w", err)
	}
	defer archive.Close()
	info, err := archive.Stat()
	if err != nil {
		return fmt.Errorf("failed to read archive size: %w", err)
	}
	source, ok := archive.(io.ReaderAt)
	if !ok {
		if data, err := io.ReadAll(archive); err != nil {
			return fmt.Errorf("failed to read archive: %w", err)
		} else {
			source = bytes.NewReader(data)
		}
	}
	reader, err := zip.NewReader(source, info.Size())
	if err != nil {
		return fmt.Errorf("failed to read archive directory: %w", err)
	}
	temporary := target + ".tmp" + strconv.Itoa(os.Getpid())
	if err = os.RemoveAll(temporary); err != nil {
		return fmt.Errorf("failed to clean '%v': %w", temporary, err)
	}
	defer os.RemoveAll(temporary)
	for _, file := range reader.File {
		if err = extractFile(file, temporary); err != nil {
			return fmt.Errorf("failed to extract '%v': %w", file.Name, err)
		}
	}
	if err = os.WriteFile(filepath.Join(temporary, UnpackedMarker), nil, 0o644); err != nil {
		return fmt.Errorf("failed to write marker: %w", err)
	} else if err = os.RemoveAll(target); err != nil {
		return fmt.Errorf("failed to clean '%v': %w", target, err)
	} else if err = os.Rename(temporary, target); err != nil {
		return fmt.Errorf("failed to move '%v' to '%v': %w", temporary, target, err)
	}
	return nil
}

func extractFile(file *zip.File, directory string) error {
	name := strings.TrimSuffix(file.Name, "/")
	if !filepath.IsLocal(name) {
		return errors.New("path leaves the archive")
	}
	target, mode := filepath.Join(directory, filepath.FromSlash(name)), file.Mode()
	if mode.IsDir() {
		return os.MkdirAll(target, 0o755)
	} else if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}
	source, err := file.Open()
	if err != nil {
		return fmt.Errorf("failed to open: %w", err)
	}
	defer source.Close()
	if mode&fs.ModeSymlink != 0 {
		if link, err := io.ReadAll(source); err != nil {
			return fmt.Errorf("failed to read link: %w", err)
		} else if err = os.Symlink(string(link), target); err != nil {
			return fmt.Errorf("failed to create link: %w", err)
		}
		return nil
	}
	output, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode.Perm()|0o600)
	if err != nil {
		return fmt.Errorf("failed to create: %w", err)
	}
	defer output.Close()
	if _, err = io.Copy(output, source); err != nil {
		return fmt.Errorf("failed to write: %w", err)
	}
	return output.Close()
}

func removeOld(parent, keep string) {
	entries, err := os.ReadDir(parent)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if name := entry.Name(); name != keep && entry.IsDir() && strings.HasPrefix(name, "electron-v") &&
			!strings.Contains(name, ".tmp") {
			_ = os.RemoveAll(filepath.Join(parent, name))
		}
	}
}
