package launcher

import (
	"bytes"
	"crypto/md5"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
	"unicode/utf16"
)

type Installation struct {
	Prefix   string
	Wine     string
	Folder   string
	Terminal string
	Editor   string
	Data     string
	Screen   string
	Portable bool
	Debug    bool
	Output   func(text string)
}

type System struct {
	Prefix   string
	Programs []string
	AppData  []string
}

type terminalOrigin struct {
	folder string
	data   string
}

const (
	TerminalName = "terminal64.exe"
	EditorName   = "MetaEditor64.exe"
	OriginName   = "origin.txt"
	LogsName     = "logs"
	DefaultWine  = "wine"
	Xvfb         = "xvfb-run"
	ScreenSize   = "1280x1024x24"
	WineQuiet    = "-all"
	WineDebug    = "+process,+loaddll,warn+all"
)

var winePrefixes = []string{".wine", ".wine*", ".mt5", ".local/share/wineprefixes/*",
	".local/share/bottles/bottles/*", ".var/app/com.usebottles.bottles/data/bottles/bottles/*",
	".PlayOnLinux/wineprefix/*", ".cxoffice/*", "Games/*",
	"Library/Application Support/net.metaquotes.wine.metatrader5"}

func Systems() []System {
	home, _ := os.UserHomeDir()
	return internalSystems(runtime.GOOS, home, os.Getenv)
}

func Find(systems []System) []Installation {
	var result []Installation
	seen := make(map[string]bool)
	for _, system := range systems {
		for _, installation := range system.find() {
			if key := pathKey(installation.Terminal); !seen[key] {
				seen[key] = true
				result = append(result, installation)
			}
		}
	}
	return result
}

func Locate(path string, systems []System) (Installation, error) {
	return internalLocate(runtime.GOOS, path, systems)
}

func DataName(folder string) string {
	text := strings.ToUpper(strings.TrimRight(folder, `\/`))
	units := utf16.Encode([]rune(text))
	buffer := make([]byte, 2*len(units))
	for index, unit := range units {
		binary.LittleEndian.PutUint16(buffer[2*index:], unit)
	}
	sum := md5.Sum(buffer)
	return strings.ToUpper(hex.EncodeToString(sum[:]))
}

func internalSystems(goos, home string, getenv func(string) string) []System {
	if goos == "windows" {
		return []System{{Programs: compact(getenv("ProgramW6432"), getenv("ProgramFiles"),
			getenv("ProgramFiles(x86)")), AppData: compact(getenv("APPDATA"))}}
	}
	var result []System
	for _, prefix := range findPrefixes(home, getenv("WINEPREFIX")) {
		result = append(result, makeWineSystem(prefix))
	}
	return result
}

func internalLocate(goos, path string, systems []System) (Installation, error) {
	folder, err := filepath.Abs(path)
	if err != nil {
		return Installation{}, fmt.Errorf("failed to resolve terminal path '%v': %w", path, err)
	}
	if info, err := os.Stat(folder); err != nil {
		return Installation{}, fmt.Errorf("failed to read terminal path '%v': %w", path, err)
	} else if !info.IsDir() {
		folder = filepath.Dir(folder)
	}
	terminal := lookup(folder, TerminalName)
	if terminal == "" {
		return Installation{}, fmt.Errorf("no %v in '%v'", TerminalName, folder)
	}
	for _, system := range systems {
		if system.Prefix != "" && isInside(system.Prefix, folder) || system.Prefix == "" &&
			goos == "windows" {
			return system.makeInstallation(folder, terminal, system.origins()), nil
		}
	}
	if prefix := prefixOf(folder); prefix != "" {
		system := makeWineSystem(prefix)
		return system.makeInstallation(folder, terminal, system.origins()), nil
	} else if goos == "windows" {
		system := System{}
		return system.makeInstallation(folder, terminal, nil), nil
	}
	return Installation{}, fmt.Errorf("'%v' is not inside a Wine prefix (no drive_c)", folder)
}

func findPrefixes(home, wineprefix string) []string {
	var result []string
	seen := make(map[string]bool)
	patterns := slices.Clone(winePrefixes)
	for index, pattern := range patterns {
		patterns[index] = filepath.Join(home, pattern)
	}
	if wineprefix != "" {
		patterns = append([]string{wineprefix}, patterns...)
	}
	for _, pattern := range patterns {
		matches, _ := filepath.Glob(pattern)
		for _, match := range matches {
			if key := realKey(match); !seen[key] && isDir(filepath.Join(match, "drive_c")) {
				seen[key] = true
				result = append(result, filepath.Clean(match))
			}
		}
	}
	return result
}

func makeWineSystem(prefix string) System {
	drive := filepath.Join(prefix, "drive_c")
	result := System{Prefix: prefix, Programs: []string{filepath.Join(drive, "Program Files"),
		filepath.Join(drive, "Program Files (x86)")}}
	for _, pattern := range []string{"AppData/Roaming", "Application Data"} {
		matches, _ := filepath.Glob(filepath.Join(drive, "users", "*", pattern))
		result.AppData = append(result.AppData, matches...)
	}
	return result
}

func prefixOf(folder string) string {
	for parent := folder; parent != filepath.Dir(parent); parent = filepath.Dir(parent) {
		if filepath.Base(parent) == "drive_c" {
			return filepath.Dir(parent)
		}
	}
	return ""
}

func windowsPath(prefix, host string) string {
	if prefix == "" {
		return host
	}
	drive := filepath.Join(prefix, "drive_c")
	if relative, err := filepath.Rel(drive, host); err != nil || relative == ".." ||
		strings.HasPrefix(relative, "../") {
		return "Z:" + strings.ReplaceAll(host, "/", `\`)
	} else if relative == "." {
		return `C:\`
	} else {
		return `C:\` + strings.ReplaceAll(relative, "/", `\`)
	}
}

func hostPath(prefix, windows string) string {
	if prefix == "" {
		return windows
	}
	text := strings.ReplaceAll(windows, `\`, "/")
	if len(text) < 2 || text[1] != ':' {
		return ""
	}
	letter, rest := strings.ToLower(text[:1]), strings.TrimLeft(text[2:], "/")
	switch letter {
	case "c":
		return filepath.Join(prefix, "drive_c", rest)
	case "z":
		return filepath.Join("/", rest)
	default:
		return filepath.Join(prefix, "dosdevices", letter+":", rest)
	}
}

func decodeText(data []byte) string {
	if len(data) >= 2 && data[0] == 0xFF && data[1] == 0xFE {
		data = data[2:]
	} else if bytes.IndexByte(data, 0) < 0 {
		return strings.TrimSpace(string(bytes.TrimPrefix(data, []byte("\xEF\xBB\xBF"))))
	}
	units := make([]uint16, len(data)/2)
	for index := range units {
		units[index] = binary.LittleEndian.Uint16(data[2*index:])
	}
	return strings.TrimSpace(string(utf16.Decode(units)))
}

func encodeText(text string) []byte {
	units := utf16.Encode([]rune(text))
	result := make([]byte, 2+2*len(units))
	result[0], result[1] = 0xFF, 0xFE
	for index, unit := range units {
		binary.LittleEndian.PutUint16(result[2+2*index:], unit)
	}
	return result
}

func lookup(folder, name string) string {
	if path := filepath.Join(folder, name); exists(path) {
		return path
	}
	entries, err := os.ReadDir(folder)
	if err != nil {
		return ""
	}
	for _, entry := range entries {
		if strings.EqualFold(entry.Name(), name) {
			return filepath.Join(folder, entry.Name())
		}
	}
	return ""
}

func folderOf(parent, name string) string {
	if path := lookup(parent, name); path != "" {
		return path
	}
	return filepath.Join(parent, name)
}

func compact(values ...string) []string {
	var result []string
	for _, value := range values {
		if value != "" && !slices.Contains(result, value) {
			result = append(result, value)
		}
	}
	return result
}

func pathKey(path string) string {
	return strings.ToLower(filepath.Clean(path))
}

func realKey(path string) string {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		return pathKey(real)
	}
	return pathKey(path)
}

func isInside(parent, path string) bool {
	relative, err := filepath.Rel(parent, path)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, "../")
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func (self Installation) WindowsPath(host string) string {
	return windowsPath(self.Prefix, host)
}

func (self System) WindowsPath(host string) string {
	return windowsPath(self.Prefix, host)
}

func (self System) HostPath(windows string) string {
	return hostPath(self.Prefix, windows)
}

func (self System) find() []Installation {
	var result []Installation
	origins := self.origins()
	seen := make(map[string]bool)
	for _, root := range self.Programs {
		entries, _ := os.ReadDir(root)
		for _, entry := range entries {
			folder := filepath.Join(root, entry.Name())
			if terminal := lookup(folder, TerminalName); entry.IsDir() && terminal != "" &&
				!seen[pathKey(folder)] {
				seen[pathKey(folder)] = true
				result = append(result, self.makeInstallation(folder, terminal, origins))
			}
		}
	}
	for _, key := range slices.Sorted(maps.Keys(origins)) {
		folder := origins[key].folder
		if terminal := lookup(folder, TerminalName); terminal != "" && !seen[key] {
			seen[key] = true
			result = append(result, self.makeInstallation(folder, terminal, origins))
		}
	}
	return result
}

func (self System) origins() map[string]terminalOrigin {
	result := make(map[string]terminalOrigin)
	for _, root := range self.AppData {
		matches, _ := filepath.Glob(filepath.Join(root, "MetaQuotes", "Terminal", "*", OriginName))
		for _, match := range matches {
			if data, err := os.ReadFile(match); err != nil {
				continue
			} else if folder := self.HostPath(decodeText(data)); folder != "" {
				result[pathKey(folder)] = terminalOrigin{folder: filepath.Clean(folder),
					data: filepath.Dir(match)}
			}
		}
	}
	return result
}

func (self System) makeInstallation(folder, terminal string,
	origins map[string]terminalOrigin) Installation {
	result := Installation{Prefix: self.Prefix, Folder: folder, Terminal: terminal,
		Editor: lookup(folder, EditorName)}
	if self.Prefix != "" {
		result.Wine = DefaultWine
	}
	var candidates []string
	if origin, ok := origins[pathKey(folder)]; ok {
		candidates = append(candidates, origin.data)
	} else if data := self.hashedData(folder); data != "" {
		candidates = append(candidates, data)
	}
	if lookup(folder, "MQL5") != "" || lookup(folder, LogsName) != "" {
		candidates = append(candidates, folder)
	}
	result.Data = usedData(candidates)
	result.Portable = result.Data != "" && result.Data == folder
	return result
}

// NOTE: usedData is the data folder whose journal the terminal wrote last. Under Wine a terminal
// NOTE: in Program Files keeps its data in its own folder, AppData has only its updates and
// NOTE: LiveUpdate starts it again with /portable. Without journals the first one wins.
func usedData(candidates []string) string {
	result, newest := "", time.Time{}
	for index, candidate := range candidates {
		if latest := latestLog(candidate); index == 0 || latest.After(newest) {
			result, newest = candidate, latest
		}
	}
	return result
}

func latestLog(data string) time.Time {
	var result time.Time
	logs := lookup(data, LogsName)
	if logs == "" {
		return result
	}
	entries, err := os.ReadDir(logs)
	if err != nil {
		return result
	}
	for _, entry := range entries {
		if !strings.EqualFold(filepath.Ext(entry.Name()), ".log") {
			continue
		} else if info, err := entry.Info(); err == nil && info.ModTime().After(result) {
			result = info.ModTime()
		}
	}
	return result
}

func (self System) hashedData(folder string) string {
	name := DataName(self.WindowsPath(folder))
	for _, root := range self.AppData {
		if data := filepath.Join(root, "MetaQuotes", "Terminal", name); isDir(data) {
			return data
		}
	}
	return ""
}
