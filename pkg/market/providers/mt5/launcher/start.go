package launcher

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

type Input struct {
	Name  string
	Value string
}

type Options struct {
	Expert string
	Preset string
	Inputs []Input
	Symbol string
	Period string
}

// NOTE: lineWriter gives what a program prints to Output line by line, with a name before each.
type lineWriter struct {
	mutex  sync.Mutex
	output func(text string)
	name   string
	buffer []byte
}

const (
	ConfigName    = "metabox.ini"
	ProcFolder    = "/proc"
	MaxLineLength = 64 << 10
)

var _ io.Writer = &lineWriter{}

func ExpertName(expert string) string {
	name := strings.ReplaceAll(strings.TrimSpace(expert), "/", `\`)
	if extension := strings.ToLower(filepath.Ext(name)); extension == ".ex5" ||
		extension == ".mq5" {
		name = strings.TrimSuffix(name, filepath.Ext(name))
	}
	return strings.Trim(name, `\`)
}

func PresetName(expert string) string {
	return strings.ToLower(strings.ReplaceAll(ExpertName(expert), `\`, "-")) + ".set"
}

func configText(options Options, preset string) string {
	lines := []string{"[Experts]", "AllowLiveTrading=1", "AllowDllImport=1", "Enabled=1",
		"Account=0", "Profile=0", "[StartUp]", "Expert=" + ExpertName(options.Expert)}
	if preset != "" {
		lines = append(lines, "ExpertParameters="+preset)
	}
	if options.Symbol != "" {
		lines = append(lines, "Symbol="+options.Symbol)
	}
	if options.Period != "" {
		lines = append(lines, "Period="+options.Period)
	}
	return strings.Join(lines, "\r\n") + "\r\n"
}

func presetText(inputs []Input) string {
	var result strings.Builder
	for _, input := range inputs {
		result.WriteString(input.Name + "=" + input.Value + "\r\n")
	}
	return result.String()
}

func runsTerminal(cmdline []byte, names []string) bool {
	arguments := strings.Split(strings.ToLower(strings.TrimRight(string(cmdline), "\x00")), "\x00")
	if len(arguments) > 1 && strings.Contains(filepath.Base(arguments[0]), "wine") {
		arguments = arguments[1:]
	}
	return slices.Contains(names, arguments[0])
}

func (self Installation) Start(options Options) (*os.Process, error) {
	if self.Data == "" {
		return nil, fmt.Errorf("no data folder of '%v', start the terminal once", self.Folder)
	} else if ExpertName(options.Expert) == "" {
		return nil, errors.New("no expert to start")
	} else if self.Running() {
		return nil, fmt.Errorf("terminal '%v' is already running, close it first", self.Terminal)
	}
	config, err := self.WriteConfig(options)
	if err != nil {
		return nil, fmt.Errorf("failed to write start config: %w", err)
	}
	arguments := []string{"/config:" + self.argumentPath(config, self.Folder)}
	if self.Portable {
		arguments = append(arguments, "/portable")
	}
	command := self.command(context.Background(), "", self.Terminal, arguments...)
	command.Dir = self.Folder
	if self.Debug && self.Output != nil {
		output := &lineWriter{output: self.Output, name: filepath.Base(self.Terminal)}
		command.Stdout, command.Stderr = output, output
	}
	self.report("run", []byte(self.shellLine(command)))
	if err = command.Start(); err != nil {
		return nil, fmt.Errorf("failed to start '%v': %w", self.Terminal, err)
	}
	return command.Process, nil
}

// NOTE: argumentPath gives a path for a key of a program of MetaTrader without a space: Wine and
// NOTE: Windows put an argument with a space in quotes whole, and the terminal sees no key in
// NOTE: "/config:C:\Program Files\...", so it starts without the expert. A full path with a space
// NOTE: becomes relative to folder, the folder the program runs in.
func (self Installation) argumentPath(path, folder string) string {
	result := self.WindowsPath(path)
	if !strings.ContainsAny(result, " \t") {
		return result
	} else if relative, err := filepath.Rel(folder, path); err == nil &&
		!strings.ContainsAny(relative, " \t") {
		return backslashes(relative)
	}
	return result
}

func (self Installation) WriteConfig(options Options) (string, error) {
	preset := ""
	if len(options.Inputs) != 0 {
		if preset = options.Preset; preset == "" {
			preset = PresetName(options.Expert)
		}
		path := filepath.Join(folderOf(self.MQL5(), "Presets"), preset)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return "", fmt.Errorf("failed to create folder of '%v': %w", path, err)
		} else if err = os.WriteFile(path, encodeText(presetText(options.Inputs)), 0o644); err != nil {
			return "", fmt.Errorf("failed to write inputs '%v': %w", path, err)
		}
	}
	path := filepath.Join(folderOf(self.Data, "config"), ConfigName)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", fmt.Errorf("failed to create folder of '%v': %w", path, err)
	} else if err = os.WriteFile(path, []byte(configText(options, preset)), 0o644); err != nil {
		return "", fmt.Errorf("failed to write config '%v': %w", path, err)
	}
	return path, nil
}

func (self Installation) Running() bool {
	return self.runs(self.Terminal)
}

func (self Installation) runs(program string) bool {
	entries, err := os.ReadDir(ProcFolder)
	if err != nil || program == "" {
		return false
	}
	names := []string{pathKey(program), strings.ToLower(self.WindowsPath(program))}
	for _, entry := range entries {
		path := filepath.Join(ProcFolder, entry.Name(), "cmdline")
		if data, err := os.ReadFile(path); err == nil && len(data) != 0 &&
			runsTerminal(data, names) {
			return true
		}
	}
	return false
}

func (self *lineWriter) Write(data []byte) (int, error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.buffer = append(self.buffer, data...)
	for {
		index := bytes.IndexByte(self.buffer, '\n')
		if index < 0 && len(self.buffer) <= MaxLineLength {
			return len(data), nil
		} else if index < 0 {
			index = len(self.buffer) - 1
		}
		if line := strings.TrimSpace(string(self.buffer[:index+1])); line != "" {
			self.output(self.name + ": " + line)
		}
		self.buffer = self.buffer[index+1:]
	}
}
