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
	"strconv"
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

// NOTE: Process is a running program of an installation: Ours tells a terminal started with the
// NOTE: start config of metabox (/config:...\metabox.ini), the one that puts the connector on.
type Process struct {
	PID       int
	Arguments []string
	Ours      bool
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
	ConfigKey     = "/config:"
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

// NOTE: processArguments gives the arguments of a process of the program, whose command line
// NOTE: starts with its path of the host or of Windows (Wine shows that one), after wine or not.
// NOTE: windows tells the second: the path of Windows is the same in every Wine prefix.
func processArguments(cmdline []byte, host, windows string) ([]string, bool, bool) {
	arguments := strings.Split(strings.TrimRight(string(cmdline), "\x00"), "\x00")
	if len(arguments) > 1 && strings.Contains(filepath.Base(arguments[0]), "wine") {
		arguments = arguments[1:]
	}
	switch program := strings.ToLower(arguments[0]); program {
	case host:
		return arguments[1:], false, true
	case windows:
		return arguments[1:], true, true
	}
	return nil, false, false
}

func startedByUs(arguments []string) bool {
	return slices.ContainsFunc(arguments, func(argument string) bool {
		if !strings.HasPrefix(strings.ToLower(argument), ConfigKey) {
			return false
		}
		path := strings.ReplaceAll(argument[len(ConfigKey):], `\`, "/")
		return strings.EqualFold(path[strings.LastIndex(path, "/")+1:], ConfigName)
	})
}

// NOTE: processPrefix gives the Wine prefix of a process: WINEPREFIX of its environment, else
// NOTE: .wine in its home; "" when the environment cannot be read.
func processPrefix(folder string) string {
	data, err := os.ReadFile(filepath.Join(folder, "environ"))
	if err != nil {
		return ""
	}
	home := ""
	for _, line := range strings.Split(string(data), "\x00") {
		if value, ok := strings.CutPrefix(line, "WINEPREFIX="); ok && value != "" {
			return value
		} else if value, ok = strings.CutPrefix(line, "HOME="); ok {
			home = value
		}
	}
	if home == "" {
		return ""
	}
	return filepath.Join(home, ".wine")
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

// NOTE: Processes gives the running terminals of the installation; an error when the processes
// NOTE: of the system cannot be read (no /proc: Windows, macOS).
func (self Installation) Processes() ([]Process, error) {
	return self.processes(ProcFolder, self.Terminal)
}

func (self Installation) runs(program string) bool {
	processes, err := self.processes(ProcFolder, program)
	return err == nil && len(processes) != 0
}

func (self Installation) processes(folder, program string) ([]Process, error) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, fmt.Errorf("failed to read processes '%v': %w", folder, err)
	} else if program == "" {
		return nil, nil
	}
	host, windows := pathKey(program), strings.ToLower(self.WindowsPath(program))
	var result []Process
	for _, entry := range entries {
		pid, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}
		place := filepath.Join(folder, entry.Name())
		if data, err := os.ReadFile(filepath.Join(place, "cmdline")); err != nil || len(data) == 0 {
			continue
		} else if arguments, shared, ok := processArguments(data, host, windows); !ok {
			continue
		} else if prefix := processPrefix(place); shared && self.Prefix != "" && prefix != "" &&
			realKey(prefix) != realKey(self.Prefix) {
			continue
		} else {
			result = append(result, Process{PID: pid, Arguments: arguments,
				Ours: startedByUs(arguments)})
		}
	}
	return result, nil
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
