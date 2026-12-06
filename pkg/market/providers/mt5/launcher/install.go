package launcher

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

const (
	SourceFolder     = "metabox"
	LibraryExtension = ".dll"
	CompileTimeout   = 5 * time.Minute
	EditorSettle     = 30 * time.Second
	SettlePause      = 250 * time.Millisecond
	ScreenAuto       = "auto"
	ScreenReal       = "real"
	ScreenVirtual    = "virtual"
	MaxOutputLines   = 3
	MaxReportLines   = 60
	MaxDebugLines    = 20000
	ShellSafe        = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-./:=@%+,"
)

var sourceExtensions = []string{".mq5", ".mqh", LibraryExtension}

// NOTE: copyTree tells whether a program or an include changed: a library (DLL) is copied too, but
// NOTE: the programs import it at run time and need no new compile for it.
func copyTree(sources fs.FS, source, target string) ([]string, bool, error) {
	var programs []string
	changed := false
	err := fs.WalkDir(sources, source, func(path string, entry fs.DirEntry, err error) error {
		extension := strings.ToLower(filepath.Ext(path))
		if err != nil {
			return err
		} else if entry.IsDir() || !slices.Contains(sourceExtensions, extension) {
			return nil
		}
		destination := filepath.Join(target, filepath.FromSlash(strings.TrimPrefix(path,
			source+"/")))
		if written, err := copyFile(sources, path, destination); err != nil {
			return err
		} else if changed = changed || written && extension != LibraryExtension; extension == ".mq5" {
			programs = append(programs, destination)
		}
		return nil
	})
	if err != nil {
		return nil, false, fmt.Errorf("failed to copy '%v' to '%v': %w", source, target, err)
	}
	return programs, changed, nil
}

func copyFile(sources fs.FS, source, target string) (bool, error) {
	data, err := fs.ReadFile(sources, source)
	if err != nil {
		return false, fmt.Errorf("failed to read '%v': %w", source, err)
	} else if existing, err := os.ReadFile(target); err == nil && bytes.Equal(existing, data) {
		return false, nil
	} else if err = os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return false, fmt.Errorf("failed to create folder of '%v': %w", target, err)
	} else if err = os.WriteFile(target, data, 0o644); err != nil {
		return false, fmt.Errorf("failed to write '%v': %w", target, err)
	}
	return true, nil
}

func checkLog(text, root, program, binary string) ([]string, error) {
	var failures, warnings []string
	result := "no EX5 file"
	for line := range strings.SplitSeq(text, "\n") {
		line = strings.ReplaceAll(strings.TrimSpace(line), root, "")
		if strings.Contains(line, ": error ") {
			failures = append(failures, line)
		} else if strings.Contains(line, ": warning ") {
			warnings = append(warnings, line)
		} else if strings.HasPrefix(line, "Result: ") {
			result = line
		}
	}
	if len(failures) != 0 {
		return warnings, fmt.Errorf("failed to compile '%v': %v", program,
			strings.Join(failures, "; "))
	} else if !isFile(binary) {
		return warnings, fmt.Errorf("failed to compile '%v': %v", program, result)
	}
	return warnings, nil
}

// NOTE: DefaultScreen is the virtual screen of Xvfb for MetaEditor where there is no screen at all:
// NOTE: a server without a desktop session. The terminal itself always runs on a real screen.
func DefaultScreen() string {
	if runtime.GOOS == "windows" || os.Getenv("DISPLAY") != "" ||
		os.Getenv("WAYLAND_DISPLAY") != "" {
		return ""
	}
	return Xvfb
}

// NOTE: ScreenOf gives the screen of MetaEditor for a choice of the settings: `real` is the screen
// NOTE: of the session, `virtual` is Xvfb, `auto` takes Xvfb only where there is no screen.
func ScreenOf(choice string) string {
	switch choice {
	case ScreenReal:
		return ""
	case ScreenVirtual:
		return Xvfb
	default:
		return DefaultScreen()
	}
}

func (self Installation) Install(sources string) ([]string, bool, error) {
	return self.install(os.DirFS(sources), sources)
}

// NOTE: InstallFS installs MQL5 sources that metabox carries inside: the folders of the kinds of
// NOTE: programs (experts, include, scripts) lie at the root of `sources`.
func (self Installation) InstallFS(sources fs.FS) ([]string, bool, error) {
	return self.install(sources, "embedded sources")
}

func (self Installation) install(sources fs.FS, name string) ([]string, bool, error) {
	if self.Data == "" {
		return nil, false, fmt.Errorf("no data folder of '%v', start the terminal once",
			self.Folder)
	}
	kinds, err := fs.ReadDir(sources, ".")
	if err != nil {
		return nil, false, fmt.Errorf("failed to read MQL5 sources '%v': %w", name, err)
	}
	var result []string
	changed, root := false, self.MQL5()
	for _, kind := range kinds {
		source := kind.Name() + "/" + SourceFolder
		if info, err := fs.Stat(sources, source); !kind.IsDir() || err != nil || !info.IsDir() {
			continue
		}
		title := strings.ToUpper(kind.Name()[:1]) + kind.Name()[1:]
		target := filepath.Join(folderOf(root, title), SourceFolder)
		if programs, written, err := copyTree(sources, source, target); err != nil {
			return nil, false, fmt.Errorf("failed to install '%v': %w", kind.Name(), err)
		} else {
			result, changed = append(result, programs...), changed || written
		}
	}
	if len(result) == 0 {
		return nil, false, fmt.Errorf("no MQL5 programs in '%v'", name)
	}
	return result, changed, nil
}

func (self Installation) Compiled(programs []string) bool {
	for _, program := range programs {
		if !isFile(strings.TrimSuffix(program, filepath.Ext(program)) + ".ex5") {
			return false
		}
	}
	return true
}

// NOTE: Compile runs MetaEditor once more when it ends without a log: a MetaEditor that LiveUpdate
// NOTE: has just replaced may finish its own update on the first start and exit.
func (self Installation) Compile(program string) ([]string, error) {
	if self.Editor == "" {
		return nil, fmt.Errorf("no %v in '%v'", EditorName, self.Folder)
	}
	warnings, again, err := self.compile(program)
	if again {
		warnings, _, err = self.compile(program)
	}
	return warnings, err
}

func (self Installation) compile(program string) ([]string, bool, error) {
	name := strings.TrimSuffix(program, filepath.Ext(program))
	log, binary := name+".log", name+".ex5"
	for _, path := range []string{log, binary} {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, false, fmt.Errorf("failed to remove '%v': %w", path, err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), CompileTimeout)
	defer cancel()
	root, source, folder := self.compilePaths(program)
	arguments := []string{"/compile:" + source, "/include:" + root, "/log"}
	if self.Portable {
		arguments = append(arguments, "/portable")
	}
	command := self.command(ctx, self.Screen, self.Editor, arguments...)
	command.Dir = folder
	self.report("run", []byte(self.shellLine(command)))
	var exitError *exec.ExitError
	// NOTE: MetaEditor exits with the number of compiled files; the log tells the result.
	output, err := command.CombinedOutput()
	self.report(EditorName, output)
	if ctx.Err() != nil {
		return nil, false, fmt.Errorf("MetaEditor did not finish in %v", CompileTimeout)
	} else if err != nil && !errors.As(err, &exitError) {
		return nil, false, fmt.Errorf("failed to run MetaEditor '%v': %w", self.Editor, err)
	}
	code := command.ProcessState.ExitCode()
	self.report(EditorName, []byte(fmt.Sprintf("exit code %v", code)))
	if data, err := self.settle(log); err != nil {
		return nil, true, fmt.Errorf("MetaEditor wrote no log (exit code %v, %v): %w", code,
			cleanOutput(output), err)
	} else {
		text := decodeText(data)
		self.report(filepath.Base(log), []byte(text))
		warnings, err := checkLog(text, root+`\`, filepath.Base(program), binary)
		return warnings, false, err
	}
}

// NOTE: compilePaths gives the MQL5 folder and the program relative to the data folder, the folder
// NOTE: MetaEditor runs in. Wine and Windows put an argument with a space in quotes whole, and
// NOTE: MetaEditor sees no /compile switch in "/compile:C:\Program Files\..." and exits doing
// NOTE: nothing. Absolute paths stay only where the relative ones have a space too.
func (self Installation) compilePaths(program string) (string, string, string) {
	root, source := self.WindowsPath(self.MQL5()), self.WindowsPath(program)
	if self.Data == "" {
		return root, source, ""
	} else if relativeRoot, err := filepath.Rel(self.Data, self.MQL5()); err != nil {
		return root, source, ""
	} else if relativeSource, err := filepath.Rel(self.Data, program); err != nil ||
		strings.HasPrefix(relativeSource, "..") || strings.ContainsAny(relativeRoot, " \t") ||
		strings.ContainsAny(relativeSource, " \t") {
		return root, source, ""
	} else {
		return backslashes(relativeRoot), backslashes(relativeSource), self.Data
	}
}

func backslashes(path string) string {
	return strings.ReplaceAll(filepath.ToSlash(path), "/", `\`)
}

// NOTE: report gives the lines of a text to Output with a name before each, the last
// NOTE: MaxReportLines of them (MaxDebugLines in the debug mode).
func (self Installation) report(name string, text []byte) {
	if self.Output == nil {
		return
	}
	var lines []string
	for line := range strings.SplitSeq(string(text), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	limit := MaxReportLines
	if self.Debug {
		limit = MaxDebugLines
	}
	if count := len(lines); count > limit {
		self.Output(fmt.Sprintf("%v: %v lines more before these", name, count-limit))
		lines = lines[count-limit:]
	}
	for _, line := range lines {
		self.Output(name + ": " + line)
	}
}

// NOTE: settle reads the log of MetaEditor, after a MetaEditor of this terminal that still runs
// NOTE: (one started again by itself) has ended, at most for EditorSettle.
func (self Installation) settle(log string) ([]byte, error) {
	for deadline := time.Now().Add(EditorSettle); !isFile(log) && self.runs(self.Editor) &&
		time.Now().Before(deadline); {
		time.Sleep(SettlePause)
	}
	return os.ReadFile(log)
}

// NOTE: cleanOutput keeps the last lines MetaEditor printed, without the warnings of Mesa and the
// NOTE: debug lines of Wine about the video card.
func cleanOutput(output []byte) string {
	var lines []string
	for line := range strings.SplitSeq(string(output), "\n") {
		if line = strings.TrimSpace(line); line == "" || strings.Contains(line, "MESA") ||
			strings.Contains(line, ":fixme:") || strings.Contains(line, ":err:") ||
			strings.Contains(line, ":warn:") {
			continue
		}
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		return "no output"
	}
	return "output: " + strings.Join(lines[max(0, len(lines)-MaxOutputLines):], "; ")
}

// NOTE: shellLine gives a command as a line that a shell of Linux runs as it is: the variables of
// NOTE: Wine first, an argument with other characters than safe ones in single quotes.
func (self Installation) shellLine(command *exec.Cmd) string {
	var result []string
	if self.Wine != "" {
		result = append(result, "WINEPREFIX="+shellQuote(self.Prefix),
			"WINEDEBUG="+shellQuote(self.wineDebug()))
	}
	for _, argument := range command.Args {
		result = append(result, shellQuote(argument))
	}
	return strings.Join(result, " ")
}

// NOTE: wineDebug gives the debug channels of Wine: none, or in the debug mode the starts of
// NOTE: processes, the loaded libraries and the warnings and errors of all channels.
func (self Installation) wineDebug() string {
	if self.Debug {
		return WineDebug
	}
	return WineQuiet
}

func shellQuote(text string) string {
	if text != "" && strings.IndexFunc(text, func(char rune) bool {
		return !strings.ContainsRune(ShellSafe, char)
	}) < 0 {
		return text
	}
	return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'"
}

func (self Installation) MQL5() string {
	return folderOf(self.Data, "MQL5")
}

func (self Installation) command(ctx context.Context, screen, program string,
	arguments ...string) *exec.Cmd {
	if self.Wine != "" {
		program, arguments = self.Wine, append([]string{program}, arguments...)
	}
	// NOTE: xvfb-run starts a virtual screen of Xvfb and stops it when the program ends.
	if screen != "" {
		program, arguments = screen, append([]string{"-a", "-s", "-screen 0 " + ScreenSize,
			program}, arguments...)
	}
	result := exec.CommandContext(ctx, program, arguments...)
	if self.Wine != "" {
		result.Env = append(os.Environ(), "WINEPREFIX="+self.Prefix, "WINEDEBUG="+self.wineDebug())
	}
	// NOTE: A timeout stops xvfb-run with Xvfb and Wine, not xvfb-run alone. Xvfb has no GPU, so
	// Mesa draws in software without warnings about DRI2 and DRI3.
	if screen != "" {
		killGroup(result)
		if result.Env == nil {
			result.Env = os.Environ()
		}
		result.Env = append(result.Env, "LIBGL_ALWAYS_SOFTWARE=1", "EGL_LOG_LEVEL=fatal")
	}
	return result
}
