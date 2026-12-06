package launcher

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type scanState struct {
	goos    string
	windows System
	result  []Installation
	seen    map[string]bool
	roots   map[string]bool
	entries int
}

const (
	MaxScanDepth   = 8
	MaxScanEntries = 1 << 20
)

// NOTE: DefaultPaths are the places Scan looks in by default: the Wine prefixes of the home
// NOTE: folder on Linux, the program folders on Windows. A path may hold `~/`, variables and
// NOTE: glob patterns.
func DefaultPaths() []string {
	return defaultPaths(runtime.GOOS)
}

// NOTE: Scan finds the terminals in the folders of `paths` and below them. A folder of a Wine
// NOTE: prefix is searched in its drive_c, without the folder of Windows itself.
func Scan(paths []string) []Installation {
	home, _ := os.UserHomeDir()
	return internalScan(runtime.GOOS, home, os.Getenv, paths)
}

func ExpandPath(path string) string {
	home, _ := os.UserHomeDir()
	return expandPath(path, home, os.Getenv)
}

func defaultPaths(goos string) []string {
	if goos == "windows" {
		return []string{"${ProgramW6432}", "${ProgramFiles}", "${ProgramFiles(x86)}", "${APPDATA}"}
	}
	result := []string{"$WINEPREFIX"}
	for _, pattern := range winePrefixes {
		result = append(result, "~/"+pattern)
	}
	return result
}

func expandPath(path, home string, getenv func(string) string) string {
	result := os.Expand(strings.TrimSpace(path), getenv)
	if result == "~" || strings.HasPrefix(result, "~/") {
		if home == "" {
			return ""
		}
		result = filepath.Join(home, strings.TrimPrefix(result, "~"))
	}
	if result == "" {
		return ""
	}
	return filepath.Clean(result)
}

func internalScan(goos, home string, getenv func(string) string,
	paths []string) []Installation {
	state := scanState{goos: goos, seen: make(map[string]bool), roots: make(map[string]bool)}
	if goos == "windows" {
		state.windows = internalSystems(goos, home, getenv)[0]
	}
	for _, path := range paths {
		pattern := expandPath(path, home, getenv)
		if pattern == "" {
			continue
		}
		matches, _ := filepath.Glob(pattern)
		for _, match := range matches {
			state.scan(match)
		}
	}
	return state.result
}

func (self *scanState) scan(root string) {
	if key := realKey(root); self.roots[key] || !isDir(root) {
		return
	} else {
		self.roots[key] = true
	}
	var system System
	walk := root
	if drive := filepath.Join(root, "drive_c"); isDir(drive) {
		system, walk = makeWineSystem(filepath.Clean(root)), drive
		for _, installation := range system.find() {
			self.add(installation)
		}
	} else if prefix := prefixOf(root); prefix != "" {
		system = makeWineSystem(prefix)
	} else if self.goos == "windows" {
		system = self.windows
	} else {
		return
	}
	origins := system.origins()
	_ = filepath.WalkDir(walk, func(path string, entry fs.DirEntry, err error) error {
		if self.entries++; self.entries > MaxScanEntries {
			return filepath.SkipAll
		} else if err != nil {
			return nil
		} else if entry.IsDir() {
			return self.enter(walk, path)
		} else if strings.EqualFold(entry.Name(), TerminalName) && entry.Type().IsRegular() {
			self.add(system.makeInstallation(filepath.Dir(path), path, origins))
		}
		return nil
	})
}

func (self *scanState) enter(root, path string) error {
	relative, err := filepath.Rel(root, path)
	if err != nil || relative == "." {
		return nil
	} else if strings.Count(relative, string(filepath.Separator)) >= MaxScanDepth {
		return filepath.SkipDir
	} else if filepath.Base(root) == "drive_c" && strings.EqualFold(relative, "windows") {
		return filepath.SkipDir
	}
	return nil
}

func (self *scanState) add(installation Installation) {
	if key := realKey(installation.Terminal); !self.seen[key] {
		self.seen[key] = true
		self.result = append(self.result, installation)
	}
}
