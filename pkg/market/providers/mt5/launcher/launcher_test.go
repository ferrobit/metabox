package launcher

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	if mode := os.Getenv("LAUNCHER_FAKE"); mode != "" {
		os.Exit(fakeProgram(mode, os.Args[1:]))
	}
	os.Exit(m.Run())
}

func TestArgumentPath_Forms(t *testing.T) {
	installation := Installation{Prefix: "/wine"}
	folder := "/wine/drive_c/Program Files/MetaTrader 5"
	require.Equal(t, `config\metabox.ini`, installation.argumentPath(folder+"/config/metabox.ini",
		folder))
	require.Equal(t, `..\Other\metabox.ini`, installation.argumentPath(
		"/wine/drive_c/Program Files/Other/metabox.ini", folder))
	require.Equal(t, `C:\users\xen\metabox.ini`, installation.argumentPath(
		"/wine/drive_c/users/xen/metabox.ini", folder))
	require.Equal(t, `C:\users\x y\metabox.ini`, installation.argumentPath(
		"/wine/drive_c/users/x y/metabox.ini", folder))
}

func TestCleanOutput_Lines(t *testing.T) {
	require.Equal(t, "no output", cleanOutput(nil))
	require.Equal(t, "no output", cleanOutput([]byte("MESA-EGL: warning: pci id\n"+
		"0024:fixme:ntdll:x\n0024:err:winediag:y\n0024:warn:z\n\n")))
	require.Equal(t, "output: b; c; d", cleanOutput([]byte("a\nMESA: x\nb\nc\r\nd\n")))
}

func TestCommand_Group(t *testing.T) {
	installation, _ := installFake(t)
	path := filepath.Join(t.TempDir(), "child")
	t.Setenv("LAUNCHER_FAKE", "group")
	ctx, cancel := context.WithCancel(context.Background())
	command := installation.command(ctx, os.Args[0], "group", path)
	require.NoError(t, command.Start())
	require.Eventually(t, func() bool {
		return isFile(path)
	}, 5*time.Second, 10*time.Millisecond)
	cancel()
	require.Error(t, command.Wait())
	child, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Eventually(t, func() bool {
		data, err := os.ReadFile(filepath.Join(ProcFolder, string(child), "stat"))
		return err != nil || strings.Contains(string(data), ") Z ")
	}, 5*time.Second, 10*time.Millisecond)
}

func TestCompilePaths_Forms(t *testing.T) {
	data := "/wine/drive_c/Program Files/MetaTrader 5"
	installation := Installation{Prefix: "/wine", Data: data}
	root, source, folder := installation.compilePaths(data + "/MQL5/Experts/metabox/x.mq5")
	require.Equal(t, []string{"MQL5", `MQL5\Experts\metabox\x.mq5`, data},
		[]string{root, source, folder})
	root, source, folder = installation.compilePaths("/wine/drive_c/x.mq5")
	require.Equal(t, []string{`C:\Program Files\MetaTrader 5\MQL5`, `C:\x.mq5`, ""},
		[]string{root, source, folder})
	root, source, folder = installation.compilePaths(data + "/MQL5/My Experts/x.mq5")
	require.Equal(t, `C:\Program Files\MetaTrader 5\MQL5\My Experts\x.mq5`, source)
	require.Empty(t, folder)
	installation.Data = ""
	_, source, folder = installation.compilePaths("/wine/drive_c/x.mq5")
	require.Equal(t, `C:\x.mq5`, source)
	require.Empty(t, folder)
	installation.Data = "relative"
	_, source, folder = installation.compilePaths("/wine/drive_c/x.mq5")
	require.Equal(t, `C:\x.mq5`, source)
	require.Empty(t, folder)
}

func TestCompile_Again(t *testing.T) {
	installation, programs := installFake(t)
	var lines []string
	installation.Output = func(text string) {
		lines = append(lines, text)
	}
	t.Setenv("LAUNCHER_FAKE", "again")
	warnings, err := installation.Compile(programs[0])
	require.NoError(t, err)
	require.Empty(t, warnings)
	require.True(t, installation.Compiled(programs[:1]))
	require.Contains(t, lines, EditorName+": updating")
	require.Contains(t, lines, EditorName+": exit code 0")
	require.Contains(t, lines, "remote.log: Result: 0 errors, 0 warnings")
	require.True(t, slices.ContainsFunc(lines, func(line string) bool {
		return strings.HasPrefix(line, "run: ") && strings.Contains(line, "/compile:")
	}))
	arguments, err := os.ReadFile(strings.TrimSuffix(programs[0], ".mq5") + ".args")
	require.NoError(t, err)
	require.NotContains(t, string(arguments), "/portable")
	installation.Portable = true
	t.Setenv("LAUNCHER_FAKE", "ok")
	_, err = installation.Compile(programs[0])
	require.NoError(t, err)
	arguments, err = os.ReadFile(strings.TrimSuffix(programs[0], ".mq5") + ".args")
	require.NoError(t, err)
	require.Contains(t, string(arguments), "/portable")
}

func TestCompile_Errors(t *testing.T) {
	installation, programs := installFake(t)
	{
		editor := installation.Editor
		installation.Editor = ""
		_, err := installation.Compile(programs[0])
		require.ErrorContains(t, err, "no MetaEditor64.exe")
		installation.Editor = editor
	}
	{
		t.Setenv("LAUNCHER_FAKE", "error")
		_, err := installation.Compile(programs[0])
		require.ErrorContains(t, err, "unexpected token")
	}
	{
		t.Setenv("LAUNCHER_FAKE", "noex5")
		_, err := installation.Compile(programs[0])
		require.ErrorContains(t, err, "Result: 1 errors")
	}
	{
		t.Setenv("LAUNCHER_FAKE", "nolog")
		_, err := installation.Compile(programs[0])
		require.ErrorContains(t, err, "wrote no log (exit code 0, output: no log here)")
	}
	{
		installation.Wine = filepath.Join(t.TempDir(), "wine")
		_, err := installation.Compile(programs[0])
		require.ErrorContains(t, err, "failed to run MetaEditor")
	}
}

func TestCompile_Native(t *testing.T) {
	installation, programs := installFake(t)
	installation.Prefix, installation.Wine, installation.Editor = "", "", os.Args[0]
	t.Setenv("LAUNCHER_FAKE", "ok")
	warnings, err := installation.Compile(programs[0])
	require.NoError(t, err)
	require.Empty(t, warnings)
	require.True(t, installation.Compiled(programs[:1]))
}

func TestCompile_Portable(t *testing.T) {
	installation, _ := installFake(t)
	installation.Data, installation.Portable = installation.Folder, true
	programs, changed, err := installation.Install(filepath.Join(installation.Prefix, "sources"))
	require.NoError(t, err)
	require.True(t, changed)
	require.Contains(t, programs[0], "Program Files")
	var lines []string
	installation.Output = func(text string) {
		lines = append(lines, text)
	}
	t.Setenv("LAUNCHER_FAKE", "ok")
	warnings, err := installation.Compile(programs[0])
	require.NoError(t, err)
	require.Empty(t, warnings)
	require.True(t, installation.Compiled(programs[:1]))
	require.True(t, slices.ContainsFunc(lines, func(line string) bool {
		return strings.Contains(line, `'/compile:MQL5\Experts\metabox\remote.mq5'`)
	}))
	arguments, err := os.ReadFile(strings.TrimSuffix(programs[0], ".mq5") + ".args")
	require.NoError(t, err)
	require.Contains(t, string(arguments), "/portable")
}

func TestCompile_Screen(t *testing.T) {
	installation, programs := installFake(t)
	t.Setenv("LAUNCHER_FAKE", "ok")
	{
		installation.Screen = os.Args[0]
		warnings, err := installation.Compile(programs[0])
		require.NoError(t, err)
		require.Empty(t, warnings)
	}
	{
		installation.Screen = filepath.Join(t.TempDir(), Xvfb)
		_, err := installation.Compile(programs[0])
		require.ErrorContains(t, err, "failed to run MetaEditor")
		process, err := installation.Start(Options{Expert: `metabox\remote`})
		require.NoError(t, err)
		_, err = process.Wait()
		require.NoError(t, err)
	}
	{
		installation.Prefix, installation.Wine, installation.Editor = "", "", os.Args[0]
		installation.Screen = os.Args[0]
		warnings, err := installation.Compile(programs[0])
		require.NoError(t, err)
		require.Empty(t, warnings)
	}
}

func TestCompile_Wine(t *testing.T) {
	installation, programs := installFake(t)
	require.False(t, installation.Compiled(programs))
	{
		t.Setenv("LAUNCHER_FAKE", "ok")
		for _, program := range programs {
			warnings, err := installation.Compile(program)
			require.NoError(t, err)
			require.Empty(t, warnings)
		}
		require.True(t, installation.Compiled(programs))
	}
	{
		t.Setenv("LAUNCHER_FAKE", "warning")
		warnings, err := installation.Compile(programs[0])
		require.NoError(t, err)
		require.Equal(t, []string{`Experts\metabox\remote.mq5(3,1) : warning 31: unused variable`},
			warnings)
	}
}

func TestDataName_Default(t *testing.T) {
	require.Equal(t, "D0E8209F77C8CF37AD8BF550E51FF075", DataName(`C:\Program Files\MetaTrader 5`))
	require.Equal(t, "D0E8209F77C8CF37AD8BF550E51FF075", DataName(`c:\program files\metatrader 5\`))
}

func TestDecodeText_Encodings(t *testing.T) {
	require.Equal(t, `C:\MT5`, decodeText(encodeText(`C:\MT5`+"\r\n")))
	require.Equal(t, `C:\MT5`, decodeText(encodeText(`C:\MT5`)[2:]))
	require.Equal(t, `C:\MT5`, decodeText([]byte("\xEF\xBB\xBFC:\\MT5\n")))
	require.Equal(t, "", decodeText(nil))
}

func TestDefaultScreen_Environment(t *testing.T) {
	t.Setenv("DISPLAY", "")
	t.Setenv("WAYLAND_DISPLAY", "")
	require.Equal(t, Xvfb, DefaultScreen())
	t.Setenv("WAYLAND_DISPLAY", "wayland-0")
	require.Equal(t, "", DefaultScreen())
}

func TestExpandPath_Forms(t *testing.T) {
	getenv := func(name string) string {
		return map[string]string{"WINEPREFIX": "/wine/", "EMPTY": ""}[name]
	}
	require.Equal(t, "/home/xen", expandPath("~", "/home/xen", getenv))
	require.Equal(t, "/home/xen/.wine*", expandPath(" ~/.wine* ", "/home/xen", getenv))
	require.Equal(t, "/wine/drive_c", expandPath("$WINEPREFIX/drive_c", "/home/xen", getenv))
	require.Equal(t, "", expandPath("$EMPTY", "/home/xen", getenv))
	require.Equal(t, "", expandPath("~/.wine", "", getenv))
	require.Equal(t, "/opt/mt5", expandPath("/opt//mt5/", "/home/xen", getenv))
	require.NotEmpty(t, ExpandPath("~"))
	require.NotEmpty(t, DefaultPaths())
}

func TestExpertName_Forms(t *testing.T) {
	require.Equal(t, `metabox\remote`, ExpertName("metabox/remote.ex5"))
	require.Equal(t, `metabox\remote`, ExpertName(` \metabox\remote.mq5 `))
	require.Equal(t, `Examples\MACD\MACD Sample`, ExpertName(`Examples\MACD\MACD Sample`))
	require.Equal(t, "metabox-remote.set", PresetName(`metabox\Remote`))
}

func TestFind_Native(t *testing.T) {
	root := t.TempDir()
	programs, appdata := filepath.Join(root, "Program Files"), filepath.Join(root, "AppData")
	folder := makeTerminal(t, filepath.Join(programs, "MetaTrader 5"))
	data := writeOrigin(t, appdata, "ABC", folder)
	systems := internalSystems("windows", "", func(name string) string {
		return map[string]string{"ProgramFiles": programs, "ProgramW6432": programs,
			"APPDATA": appdata}[name]
	})
	require.Equal(t, []System{{Programs: []string{programs}, AppData: []string{appdata}}}, systems)
	require.Equal(t, []Installation{{Folder: folder, Terminal: filepath.Join(folder, TerminalName),
		Editor: filepath.Join(folder, EditorName), Data: data}}, Find(systems))
}

func TestFind_UsedData(t *testing.T) {
	home := t.TempDir()
	wine := filepath.Join(home, ".wine")
	appdata := filepath.Join(wine, "drive_c", "users", "xen", "AppData", "Roaming")
	folder := makeTerminal(t, filepath.Join(wine, "drive_c", "Program Files", "MetaTrader 5"))
	data := writeOrigin(t, appdata, "ABC", `C:\Program Files\MetaTrader 5`)
	require.NoError(t, os.MkdirAll(filepath.Join(folder, "MQL5"), 0o755))
	systems := internalSystems("linux", home, func(string) string { return "" })
	old, journal := time.Now().Add(-time.Hour), filepath.Join(data, "logs", "20261205.log")
	{
		installations := Find(systems)
		require.Len(t, installations, 1)
		require.Equal(t, data, installations[0].Data)
		require.False(t, installations[0].Portable)
	}
	{
		writeFile(t, journal, "a")
		require.NoError(t, os.Chtimes(journal, old, old))
		writeFile(t, filepath.Join(folder, "Logs", "20261206.log"), "b")
		installations := Find(systems)
		require.Equal(t, folder, installations[0].Data)
		require.True(t, installations[0].Portable)
	}
	{
		future := time.Now().Add(time.Hour)
		require.NoError(t, os.Chtimes(journal, future, future))
		writeFile(t, filepath.Join(folder, "Logs", "notes.txt"), "c")
		installations := Find(systems)
		require.Equal(t, data, installations[0].Data)
		require.False(t, installations[0].Portable)
	}
	{
		require.NoError(t, os.RemoveAll(filepath.Join(folder, "MQL5")))
		require.NoError(t, os.RemoveAll(filepath.Join(data, "logs")))
		installations := Find(systems)
		require.Equal(t, folder, installations[0].Data)
		require.True(t, installations[0].Portable)
	}
}

func TestFind_WinePrefixes(t *testing.T) {
	home := t.TempDir()
	wine := filepath.Join(home, ".wine")
	appdata := filepath.Join(wine, "drive_c", "users", "xen", "AppData", "Roaming")
	standard := makeTerminal(t, filepath.Join(wine, "drive_c", "Program Files", "MetaTrader 5"))
	data := writeOrigin(t, appdata, "ABC", `C:\Program Files\MetaTrader 5`)
	broker := makeTerminal(t, filepath.Join(wine, "drive_c", "Program Files", "Broker MT5"))
	hashed := filepath.Join(appdata, "MetaQuotes", "Terminal", DataName(`C:\Program Files\Broker MT5`))
	require.NoError(t, os.MkdirAll(hashed, 0o755))
	other := makeTerminal(t, filepath.Join(wine, "drive_c", "MT5"))
	otherData := writeOrigin(t, appdata, "DEF", `C:\MT5`)
	writeOrigin(t, appdata, "GHI", `C:\Removed`)
	mt5 := filepath.Join(home, ".mt5")
	portable := makeTerminal(t, filepath.Join(mt5, "drive_c", "Program Files", "MetaTrader 5"))
	require.NoError(t, os.MkdirAll(filepath.Join(portable, "MQL5"), 0o755))
	fresh := makeTerminal(t, filepath.Join(home, "custom", "drive_c", "Program Files", "Fresh"))
	require.NoError(t, os.Remove(filepath.Join(fresh, EditorName)))
	require.NoError(t, os.MkdirAll(filepath.Join(home, ".wine-empty"), 0o755))
	require.NoError(t, os.Symlink(wine, filepath.Join(home, ".wine-link")))
	systems := internalSystems("linux", home, func(name string) string {
		return map[string]string{"WINEPREFIX": filepath.Join(home, "custom")}[name]
	})
	require.Len(t, systems, 3)
	require.Equal(t, filepath.Join(home, "custom"), systems[0].Prefix)
	require.Equal(t, wine, systems[1].Prefix)
	require.Equal(t, []string{appdata}, systems[1].AppData)
	require.Equal(t, mt5, systems[2].Prefix)
	installations := Find(append(systems, systems[1]))
	require.Equal(t, []Installation{
		{Prefix: filepath.Join(home, "custom"), Wine: DefaultWine, Folder: fresh,
			Terminal: filepath.Join(fresh, TerminalName)},
		{Prefix: wine, Wine: DefaultWine, Folder: broker, Terminal: filepath.Join(broker, TerminalName),
			Editor: filepath.Join(broker, EditorName), Data: hashed},
		{Prefix: wine, Wine: DefaultWine, Folder: standard,
			Terminal: filepath.Join(standard, TerminalName),
			Editor:   filepath.Join(standard, EditorName), Data: data},
		{Prefix: wine, Wine: DefaultWine, Folder: other, Terminal: filepath.Join(other, TerminalName),
			Editor: filepath.Join(other, EditorName), Data: otherData},
		{Prefix: mt5, Wine: DefaultWine, Folder: portable,
			Terminal: filepath.Join(portable, TerminalName),
			Editor:   filepath.Join(portable, EditorName), Data: portable, Portable: true},
	}, installations)
}

func TestHostPath_Drives(t *testing.T) {
	require.Equal(t, "/wine/drive_c/Program Files/MT5", hostPath("/wine", `C:\Program Files\MT5\`))
	require.Equal(t, "/home/xen/mt5", hostPath("/wine", `Z:\home\xen\mt5`))
	require.Equal(t, "/wine/dosdevices/d:/MT5", hostPath("/wine", `D:\MT5`))
	require.Equal(t, "", hostPath("/wine", "MT5"))
	require.Equal(t, `C:\MT5`, hostPath("", `C:\MT5`))
}

func TestInstall_Copies(t *testing.T) {
	installation, programs := installFake(t)
	mql5 := filepath.Join(installation.Data, "MQL5")
	require.Equal(t, []string{filepath.Join(mql5, "Experts", "metabox", "remote.mq5"),
		filepath.Join(mql5, "Experts", "metabox", "sub", "constants.mq5")}, programs)
	require.FileExists(t, filepath.Join(mql5, "Include", "metabox", "bridge.mqh"))
	require.FileExists(t, filepath.Join(mql5, "Experts", "metabox", "metabox_udp.dll"))
	require.NoFileExists(t, filepath.Join(mql5, "Include", "mql5book.mqh"))
	require.NoFileExists(t, filepath.Join(mql5, "Experts", "metabox", "remote.ex5"))
	again, changed, err := installation.Install(filepath.Join(installation.Prefix, "sources"))
	require.NoError(t, err)
	require.False(t, changed)
	require.Equal(t, programs, again)
	writeFile(t, filepath.Join(installation.Prefix, "sources", "experts", "metabox",
		"metabox_udp.dll"), "MZ2")
	again, changed, err = installation.Install(filepath.Join(installation.Prefix, "sources"))
	require.NoError(t, err)
	require.False(t, changed)
	require.Equal(t, programs, again)
	data, err := os.ReadFile(filepath.Join(mql5, "Experts", "metabox", "metabox_udp.dll"))
	require.NoError(t, err)
	require.Equal(t, "MZ2", string(data))
	writeFile(t, filepath.Join(installation.Prefix, "sources", "include", "metabox", "bridge.mqh"),
		"#define B 2\n")
	_, changed, err = installation.Install(filepath.Join(installation.Prefix, "sources"))
	require.NoError(t, err)
	require.True(t, changed)
}

func TestInstall_Errors(t *testing.T) {
	installation, _ := installFake(t)
	{
		_, _, err := installation.Install(filepath.Join(t.TempDir(), "none"))
		require.ErrorContains(t, err, "failed to read MQL5 sources")
	}
	{
		_, _, err := installation.Install(t.TempDir())
		require.ErrorContains(t, err, "no MQL5 programs")
	}
	{
		sources := t.TempDir()
		writeFile(t, filepath.Join(sources, "scripts", "metabox", "tool.mq5"), "int x;\n")
		writeFile(t, filepath.Join(installation.Data, "MQL5", "Scripts"), "file")
		_, _, err := installation.Install(sources)
		require.ErrorContains(t, err, "failed to install 'scripts'")
	}
	{
		installation.Data = ""
		_, _, err := installation.Install(t.TempDir())
		require.ErrorContains(t, err, "start the terminal once")
	}
}

func TestLineWriter_Lines(t *testing.T) {
	var lines []string
	writer := &lineWriter{name: "terminal64.exe", output: func(text string) {
		lines = append(lines, text)
	}}
	count, err := writer.Write([]byte("a\nb"))
	require.NoError(t, err)
	require.Equal(t, 3, count)
	_, err = writer.Write([]byte(" c\r\n\n"))
	require.NoError(t, err)
	_, err = writer.Write([]byte(strings.Repeat("x", MaxLineLength+1)))
	require.NoError(t, err)
	require.Equal(t, []string{"terminal64.exe: a", "terminal64.exe: b c",
		"terminal64.exe: " + strings.Repeat("x", MaxLineLength+1)}, lines)
}

func TestLocate_Paths(t *testing.T) {
	home := t.TempDir()
	prefix := filepath.Join(home, "prefix")
	folder := makeTerminal(t, filepath.Join(prefix, "drive_c", "MT5"))
	data := writeOrigin(t, filepath.Join(prefix, "drive_c", "users", "xen", "AppData", "Roaming"),
		"ABC", `C:\MT5`)
	expected := Installation{Prefix: prefix, Wine: DefaultWine, Folder: folder,
		Terminal: filepath.Join(folder, TerminalName), Editor: filepath.Join(folder, EditorName),
		Data: data}
	{
		installation, err := Locate(filepath.Join(folder, TerminalName), nil)
		require.NoError(t, err)
		require.Equal(t, expected, installation)
	}
	{
		installation, err := internalLocate("linux", folder, []System{makeWineSystem(prefix)})
		require.NoError(t, err)
		require.Equal(t, expected, installation)
	}
	{
		outside := makeTerminal(t, filepath.Join(home, "outside"))
		_, err := internalLocate("linux", outside, nil)
		require.ErrorContains(t, err, "is not inside a Wine prefix")
		installation, err := internalLocate("windows", outside, nil)
		require.NoError(t, err)
		require.Equal(t, Installation{Folder: outside, Terminal: filepath.Join(outside, TerminalName),
			Editor: filepath.Join(outside, EditorName)}, installation)
		installation, err = internalLocate("windows", outside, []System{{}})
		require.NoError(t, err)
		require.Equal(t, outside, installation.Folder)
	}
	{
		_, err := Locate(filepath.Join(home, "none"), nil)
		require.ErrorContains(t, err, "failed to read terminal path")
	}
	{
		_, err := Locate(home, nil)
		require.ErrorContains(t, err, "no terminal64.exe")
	}
}

func TestProcessArguments_Forms(t *testing.T) {
	host, windows := "/wine/drive_c/mt5/terminal64.exe", `c:\mt5\terminal64.exe`
	arguments, shared, ok := processArguments([]byte("C:\\MT5\\terminal64.exe\x00/config:x\x00"),
		host, windows)
	require.True(t, ok)
	require.True(t, shared)
	require.Equal(t, []string{"/config:x"}, arguments)
	arguments, shared, ok = processArguments(
		[]byte("/usr/bin/wine\x00/wine/drive_c/MT5/terminal64.exe\x00"), host, windows)
	require.True(t, ok)
	require.False(t, shared)
	require.Empty(t, arguments)
	_, _, ok = processArguments([]byte("mt5run\x00-terminal\x00/wine/drive_c/mt5\x00"), host,
		windows)
	require.False(t, ok)
	_, _, ok = processArguments([]byte("/usr/bin/wine\x00"), host, windows)
	require.False(t, ok)
}

func TestProcesses_Folder(t *testing.T) {
	installation, _ := installFake(t)
	folder := t.TempDir()
	windows := installation.WindowsPath(installation.Terminal)
	writeFile(t, filepath.Join(folder, "101", "cmdline"),
		windows+"\x00/config:config\\metabox.ini\x00/portable\x00")
	writeFile(t, filepath.Join(folder, "101", "environ"),
		"HOME=/nowhere\x00WINEPREFIX="+installation.Prefix+"\x00")
	writeFile(t, filepath.Join(folder, "102", "cmdline"),
		"/usr/bin/wine\x00"+installation.Terminal+"\x00")
	writeFile(t, filepath.Join(folder, "103", "cmdline"), windows+"\x00")
	writeFile(t, filepath.Join(folder, "103", "environ"), "WINEPREFIX=/other/prefix\x00")
	writeFile(t, filepath.Join(folder, "104", "cmdline"), "bash\x00")
	writeFile(t, filepath.Join(folder, "105", "cmdline"), "")
	writeFile(t, filepath.Join(folder, "self", "cmdline"), windows+"\x00")
	processes, err := installation.processes(folder, installation.Terminal)
	require.NoError(t, err)
	require.Equal(t, []Process{{PID: 101, Arguments: []string{`/config:config\metabox.ini`,
		"/portable"}, Ours: true}, {PID: 102, Arguments: []string{}}}, processes)
	processes, err = installation.processes(folder, "")
	require.NoError(t, err)
	require.Empty(t, processes)
	_, err = installation.processes(filepath.Join(folder, "missing"), installation.Terminal)
	require.ErrorContains(t, err, "failed to read processes")
	writeFile(t, filepath.Join(folder, "106", "environ"), "HOME=/home/x\x00")
	require.Equal(t, filepath.Join("/home/x", ".wine"), processPrefix(filepath.Join(folder, "106")))
	require.Equal(t, "", processPrefix(filepath.Join(folder, "104")))
	writeFile(t, filepath.Join(folder, "107", "environ"), "USER=x\x00")
	require.Equal(t, "", processPrefix(filepath.Join(folder, "107")))
	processes, err = installation.Processes()
	require.NoError(t, err)
	require.Empty(t, processes)
}

func TestReport_Lines(t *testing.T) {
	var lines []string
	installation := Installation{}
	installation.report("none", []byte("a"))
	installation.Output = func(text string) {
		lines = append(lines, text)
	}
	installation.report("log", []byte("a\r\n\n b \n"))
	require.Equal(t, []string{"log: a", "log: b"}, lines)
	lines = nil
	installation.report("long", []byte(strings.Repeat("x\n", MaxReportLines+5)))
	require.Len(t, lines, MaxReportLines+1)
	require.Equal(t, "long: 5 lines more before these", lines[0])
	lines = nil
	installation.Debug = true
	installation.report("long", []byte(strings.Repeat("x\n", MaxReportLines+5)))
	require.Len(t, lines, MaxReportLines+5)
}

func TestRunning_Process(t *testing.T) {
	installation, _ := installFake(t)
	require.False(t, installation.Running())
	command := exec.Command(os.Args[0])
	command.Args = []string{installation.Terminal}
	command.Env = append(os.Environ(), "LAUNCHER_FAKE=sleep")
	require.NoError(t, command.Start())
	defer func() {
		require.NoError(t, command.Process.Kill())
		_ = command.Wait()
	}()
	require.Eventually(t, installation.Running, 5*time.Second, 10*time.Millisecond)
	_, err := installation.Start(Options{Expert: `metabox\remote`})
	require.ErrorContains(t, err, "is already running")
}

func TestScan_Folders(t *testing.T) {
	home := t.TempDir()
	wine := filepath.Join(home, ".wine")
	drive := filepath.Join(wine, "drive_c")
	appdata := filepath.Join(drive, "users", "xen", "AppData", "Roaming")
	standard := makeTerminal(t, filepath.Join(drive, "Program Files", "MetaTrader 5"))
	data := writeOrigin(t, appdata, "ABC", `C:\Program Files\MetaTrader 5`)
	deep := filepath.Join(drive, "Trading", "Brokers", "Alpha")
	writeFile(t, filepath.Join(deep, "Terminal64.EXE"), "MZ")
	makeTerminal(t, filepath.Join(drive, "windows", "MetaTrader 5"))
	makeTerminal(t, filepath.Join(drive, "a", "b", "c", "d", "e", "f", "g", "h", "i"))
	outside := makeTerminal(t, filepath.Join(home, "outside"))
	require.NoError(t, os.Symlink(outside, filepath.Join(drive, "users", "xen", "Desktop")))
	mt5 := filepath.Join(home, ".mt5")
	portable := makeTerminal(t, filepath.Join(mt5, "drive_c", "MT5"))
	require.NoError(t, os.MkdirAll(filepath.Join(portable, "MQL5"), 0o755))
	require.NoError(t, os.Symlink(wine, filepath.Join(home, ".wine-link")))
	getenv := func(name string) string {
		return map[string]string{"WINEPREFIX": mt5}[name]
	}
	installations := internalScan("linux", home, getenv, defaultPaths("linux"))
	require.Equal(t, []Installation{
		{Prefix: mt5, Wine: DefaultWine, Folder: portable,
			Terminal: filepath.Join(portable, TerminalName),
			Editor:   filepath.Join(portable, EditorName), Data: portable, Portable: true},
		{Prefix: wine, Wine: DefaultWine, Folder: standard,
			Terminal: filepath.Join(standard, TerminalName),
			Editor:   filepath.Join(standard, EditorName), Data: data},
		{Prefix: wine, Wine: DefaultWine, Folder: deep,
			Terminal: filepath.Join(deep, "Terminal64.EXE")},
	}, installations)
	{
		installations := internalScan("linux", home, getenv, []string{filepath.Join(drive,
			"Trading"), "~/outside", "", "~/none"})
		require.Len(t, installations, 1)
		require.Equal(t, wine, installations[0].Prefix)
		require.Equal(t, deep, installations[0].Folder)
	}
	{
		programs := filepath.Join(home, "Program Files")
		native := makeTerminal(t, filepath.Join(programs, "MetaTrader 5"))
		installations := internalScan("windows", home, func(name string) string {
			return map[string]string{"ProgramFiles": programs}[name]
		}, defaultPaths("windows"))
		require.Equal(t, []Installation{{Folder: native,
			Terminal: filepath.Join(native, TerminalName),
			Editor:   filepath.Join(native, EditorName)}}, installations)
	}
}

func TestScreenOf_Choices(t *testing.T) {
	require.Equal(t, "", ScreenOf(ScreenReal))
	require.Equal(t, Xvfb, ScreenOf(ScreenVirtual))
	t.Setenv("DISPLAY", ":0")
	require.Equal(t, "", ScreenOf(ScreenAuto))
	require.Equal(t, "", ScreenOf(""))
}

func TestShellLine_Quotes(t *testing.T) {
	installation := Installation{Prefix: "/home/x/.wine", Wine: "wine"}
	command := exec.Command("wine", "/home/x/.wine/drive_c/Program Files/MT5/MetaEditor64.exe",
		`/compile:C:\Program Files\it's.mq5`, "/log")
	require.Equal(t, "WINEPREFIX=/home/x/.wine WINEDEBUG=-all wine "+
		`'/home/x/.wine/drive_c/Program Files/MT5/MetaEditor64.exe' `+
		`'/compile:C:\Program Files\it'\''s.mq5' /log`, installation.shellLine(command))
	require.Equal(t, "''", shellQuote(""))
	installation.Debug = true
	require.True(t, strings.HasPrefix(installation.shellLine(command),
		"WINEPREFIX=/home/x/.wine WINEDEBUG=+process,+loaddll,warn+all wine "))
	installation.Wine = ""
	require.Equal(t, "MetaEditor64.exe /log", installation.shellLine(exec.Command("MetaEditor64.exe",
		"/log")))
}

func TestStart_Config(t *testing.T) {
	installation, _ := installFake(t)
	t.Setenv("LAUNCHER_FAKE", "ok")
	options := Options{Expert: "metabox/remote", Symbol: "EURUSD", Period: "M1",
		Inputs: []Input{{Name: "InpServer", Value: "127.0.0.1"}, {Name: "InpServerPort",
			Value: "7400"}}}
	process, err := installation.Start(options)
	require.NoError(t, err)
	_, err = process.Wait()
	require.NoError(t, err)
	config := filepath.Join(installation.Data, "config", ConfigName)
	text, err := os.ReadFile(config)
	require.NoError(t, err)
	require.Equal(t, "[Experts]\r\nAllowLiveTrading=1\r\nAllowDllImport=1\r\nEnabled=1\r\n"+
		"Account=0\r\nProfile=0\r\n[StartUp]\r\nExpert=metabox\\remote\r\n"+
		"ExpertParameters=metabox-remote.set\r\nSymbol=EURUSD\r\nPeriod=M1\r\n", string(text))
	preset, err := os.ReadFile(filepath.Join(installation.Data, "MQL5", "Presets",
		"metabox-remote.set"))
	require.NoError(t, err)
	require.Equal(t, "InpServer=127.0.0.1\r\nInpServerPort=7400", decodeText(preset))
	arguments, err := os.ReadFile(config + ".args")
	require.NoError(t, err)
	require.Equal(t, installation.Terminal+"\n/config:"+installation.WindowsPath(config),
		string(arguments))
	require.True(t, strings.HasPrefix(installation.WindowsPath(config), `C:\users\xen\`))
}

func TestStart_Debug(t *testing.T) {
	installation, _ := installFake(t)
	var guard sync.Mutex
	var lines []string
	installation.Debug, installation.Output = true, func(text string) {
		guard.Lock()
		defer guard.Unlock()
		lines = append(lines, text)
	}
	t.Setenv("LAUNCHER_FAKE", "ok")
	process, err := installation.Start(Options{Expert: `metabox\remote`})
	require.NoError(t, err)
	_, err = process.Wait()
	require.NoError(t, err)
	require.Eventually(t, func() bool {
		guard.Lock()
		defer guard.Unlock()
		return slices.Contains(lines, TerminalName+": started")
	}, 5*time.Second, 10*time.Millisecond)
	guard.Lock()
	defer guard.Unlock()
	require.Contains(t, lines[0], "WINEDEBUG="+WineDebug+" ")
}

func TestStart_Errors(t *testing.T) {
	installation, _ := installFake(t)
	{
		_, err := installation.Start(Options{})
		require.ErrorContains(t, err, "no expert to start")
	}
	{
		writeFile(t, filepath.Join(installation.Data, "config"), "file")
		_, err := installation.Start(Options{Expert: `metabox\remote`})
		require.ErrorContains(t, err, "failed to write start config")
		require.NoError(t, os.Remove(filepath.Join(installation.Data, "config")))
	}
	{
		installation.Wine = filepath.Join(t.TempDir(), "wine")
		_, err := installation.Start(Options{Expert: `metabox\remote`})
		require.ErrorContains(t, err, "failed to start")
	}
	{
		writeFile(t, filepath.Join(installation.Data, "MQL5", "Presets"), "file")
		_, err := installation.WriteConfig(Options{Expert: `metabox\remote`,
			Inputs: []Input{{Name: "InpTimeout", Value: "5000"}}})
		require.ErrorContains(t, err, "failed to create folder")
	}
	{
		installation.Data = ""
		_, err := installation.Start(Options{Expert: `metabox\remote`})
		require.ErrorContains(t, err, "start the terminal once")
	}
}

func TestStart_Portable(t *testing.T) {
	installation, _ := installFake(t)
	terminal := filepath.Join(t.TempDir(), TerminalName)
	require.NoError(t, os.Symlink(os.Args[0], terminal))
	installation.Prefix, installation.Wine, installation.Terminal = "", "", terminal
	installation.Data, installation.Portable = installation.Folder, true
	t.Setenv("LAUNCHER_FAKE", "ok")
	process, err := installation.Start(Options{Expert: `metabox\remote`, Preset: "custom.set",
		Inputs: []Input{{Name: "InpTimeout", Value: "1000"}}})
	require.NoError(t, err)
	_, err = process.Wait()
	require.NoError(t, err)
	config := filepath.Join(installation.Folder, "config", ConfigName)
	arguments, err := os.ReadFile(config + ".args")
	require.NoError(t, err)
	require.Equal(t, `/config:config\`+ConfigName+"\n/portable", string(arguments))
	require.FileExists(t, filepath.Join(installation.Folder, "MQL5", "Presets", "custom.set"))
}

func TestStartedByUs_Forms(t *testing.T) {
	require.True(t, startedByUs([]string{`/config:config\metabox.ini`}))
	require.True(t, startedByUs([]string{"/portable", `/CONFIG:C:\MT5\Config\METABOX.INI`}))
	require.True(t, startedByUs([]string{"/config:metabox.ini"}))
	require.False(t, startedByUs([]string{`/config:config\common.ini`}))
	require.False(t, startedByUs([]string{"metabox.ini"}))
	require.False(t, startedByUs(nil))
}

func TestWindowsPath_Drives(t *testing.T) {
	require.Equal(t, `C:\Program Files\MT5`, windowsPath("/wine", "/wine/drive_c/Program Files/MT5"))
	require.Equal(t, `C:\`, windowsPath("/wine", "/wine/drive_c"))
	require.Equal(t, `Z:\home\xen\mt5`, windowsPath("/wine", "/home/xen/mt5"))
	require.Equal(t, `Z:\wine\drive_d`, windowsPath("/wine", "/wine/drive_d"))
	require.Equal(t, "/any/path", windowsPath("", "/any/path"))
	require.Equal(t, `C:\MT5`, System{Prefix: "/wine"}.WindowsPath("/wine/drive_c/MT5"))
}

func fakeProgram(mode string, arguments []string) int {
	if mode == "sleep" {
		time.Sleep(time.Minute)
		return 0
	} else if mode == "group" {
		child := exec.Command(os.Args[0])
		child.Env = append(os.Environ(), "LAUNCHER_FAKE=sleep")
		if err := child.Start(); err != nil {
			return 1
		} else if err = os.WriteFile(arguments[len(arguments)-1],
			[]byte(strconv.Itoa(child.Process.Pid)), 0o644); err != nil {
			return 1
		}
		time.Sleep(time.Minute)
		return 0
	}
	prefix, root := os.Getenv("WINEPREFIX"), ""
	for _, argument := range arguments {
		if path, ok := strings.CutPrefix(argument, "/include:"); ok {
			root = path
		}
	}
	for _, argument := range arguments {
		if path, ok := strings.CutPrefix(argument, "/compile:"); ok {
			if strings.Contains(path, " ") {
				return 0
			} else if path = hostPath(prefix, path); path == "" || !filepath.IsAbs(path) {
				folder, _ := os.Getwd()
				path = filepath.Join(folder, filepath.FromSlash(strings.ReplaceAll(
					strings.TrimPrefix(argument, "/compile:"), `\`, "/")))
			}
			if err := os.WriteFile(strings.TrimSuffix(path, filepath.Ext(path))+".args",
				[]byte(strings.Join(arguments, "\n")), 0o644); err != nil {
				return 1
			}
			return fakeCompile(mode, path, root)
		} else if path, ok := strings.CutPrefix(argument, "/config:"); ok {
			os.Stdout.WriteString("started\n")
			if strings.Contains(path, " ") {
				return 0
			}
			config := hostPath(prefix, path)
			if config == "" || !filepath.IsAbs(config) {
				folder, _ := os.Getwd()
				config = filepath.Join(folder, filepath.FromSlash(strings.ReplaceAll(path, `\`, "/")))
			}
			if err := os.WriteFile(config+".args", []byte(strings.Join(arguments, "\n")),
				0o644); err != nil {
				return 1
			}
		}
	}
	return 0
}

func fakeCompile(mode, program, root string) int {
	name := strings.TrimSuffix(program, filepath.Ext(program))
	lines := map[string]string{"ok": "Result: 0 errors, 0 warnings",
		"warning": root + `\Experts\metabox\remote.mq5(3,1) : warning 31: unused variable`,
		"error":   root + `\Experts\metabox\remote.mq5(4,2) : error 149: unexpected token`,
		"noex5":   "Result: 1 errors, 0 warnings"}
	if mode == "again" {
		if !isFile(name + ".again") {
			os.Stdout.WriteString("MESA-EGL: warning\nupdating\n")
			if err := os.WriteFile(name+".again", nil, 0o644); err != nil {
				return 1
			}
			return 0
		}
		mode = "ok"
	}
	if mode == "nolog" {
		os.Stdout.WriteString("no log here\n")
		return 0
	} else if err := os.WriteFile(name+".log", encodeText("\r\n"+lines[mode]+"\r\n"),
		0o644); err != nil {
		return 1
	} else if mode == "ok" || mode == "warning" {
		if err = os.WriteFile(name+".ex5", []byte("EX5"), 0o644); err != nil {
			return 1
		}
	}
	return 3
}

func installFake(t *testing.T) (Installation, []string) {
	prefix := t.TempDir()
	folder := makeTerminal(t, filepath.Join(prefix, "drive_c", "Program Files", "MetaTrader 5"))
	data := writeOrigin(t, filepath.Join(prefix, "drive_c", "users", "xen", "AppData", "Roaming"),
		"ABC", `C:\Program Files\MetaTrader 5`)
	require.NoError(t, os.MkdirAll(filepath.Join(data, "MQL5", "Experts"), 0o755))
	sources := filepath.Join(prefix, "sources")
	writeFile(t, filepath.Join(sources, "experts", "metabox", "remote.mq5"), "int x;\n")
	writeFile(t, filepath.Join(sources, "experts", "metabox", "remote.ex5"), "EX5")
	writeFile(t, filepath.Join(sources, "experts", "metabox", "metabox_udp.dll"), "MZ")
	writeFile(t, filepath.Join(sources, "experts", "metabox", "sub", "constants.mq5"), "int y;\n")
	writeFile(t, filepath.Join(sources, "include", "metabox", "bridge.mqh"), "#define B 1\n")
	writeFile(t, filepath.Join(sources, "include", "mql5book.mqh"), "#define C 1\n")
	writeFile(t, filepath.Join(sources, "readme.txt"), "text")
	installation := Installation{Prefix: prefix, Wine: os.Args[0], Folder: folder,
		Terminal: filepath.Join(folder, TerminalName), Editor: filepath.Join(folder, EditorName),
		Data: data}
	programs, changed, err := installation.Install(sources)
	require.NoError(t, err)
	require.True(t, changed)
	return installation, programs
}

func makeTerminal(t *testing.T, folder string) string {
	writeFile(t, filepath.Join(folder, TerminalName), "MZ")
	writeFile(t, filepath.Join(folder, EditorName), "MZ")
	return folder
}

func writeOrigin(t *testing.T, appdata, name, folder string) string {
	data := filepath.Join(appdata, "MetaQuotes", "Terminal", name)
	writeFile(t, filepath.Join(data, OriginName), string(encodeText(folder)))
	return data
}

func writeFile(t *testing.T, path, text string) {
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(text), 0o644))
}
