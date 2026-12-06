package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/stretchr/testify/require"
	"orion.io/tools/metabox/pkg/market/providers/mt5"
	"orion.io/tools/metabox/pkg/market/providers/mt5/launcher"
	"orion.io/tools/metabox/pkg/market/providers/mt5/remote"
	"orion.io/tools/metabox/pkg/market/providers/mt5/terminal"
	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
)

type fakeAPI struct {
	mt5.APIStub
	lastError Int
}

type syncBuffer struct {
	mutex  sync.Mutex
	buffer bytes.Buffer
}

var _ mt5.API = &fakeAPI{}

func TestMain(m *testing.M) {
	if os.Getenv("MT5RUN_FAKE") != "" {
		os.Exit(fakeProgram(os.Args[1:]))
	}
	os.Exit(m.Run())
}

func TestDefaultScreen_Display(t *testing.T) {
	screens := map[string]string{}
	require.Equal(t, launcher.Xvfb, defaultScreen(func(name string) string {
		return screens[name]
	}))
	screens["DISPLAY"] = ":0"
	require.Empty(t, defaultScreen(func(name string) string {
		return screens[name]
	}))
	screens["DISPLAY"], screens["WAYLAND_DISPLAY"] = "", "wayland-0"
	require.Empty(t, defaultScreen(func(name string) string {
		return screens[name]
	}))
}

func TestExpertInputs_Forms(t *testing.T) {
	{
		line := commandLine{expert: "metabox/remote", server: "0.0.0.0:7500", port: 7501,
			inputs: []launcher.Input{{Name: "Extra", Value: "1"}}}
		require.Equal(t, []launcher.Input{{Name: "InpServer", Value: "127.0.0.1"},
			{Name: "InpServerPort", Value: "7500"}, {Name: "InpLocalPort", Value: "7501"},
			{Name: "InpTimeout", Value: "5000"}, {Name: "Extra", Value: "1"}}, line.expertInputs())
	}
	{
		line := commandLine{expert: DefaultExpert, server: "bad", port: 7401}
		require.Equal(t, []launcher.Input{{Name: "InpServer", Value: "127.0.0.1"},
			{Name: "InpServerPort", Value: "7400"}, {Name: "InpLocalPort", Value: "7401"},
			{Name: "InpTimeout", Value: "5000"}}, line.expertInputs())
	}
	{
		line := commandLine{expert: `metabox\constants`, server: "10.0.0.2:7400",
			inputs: []launcher.Input{{Name: "InpFileName", Value: "x.go"}}}
		require.Equal(t, []launcher.Input{{Name: "InpFileName", Value: "x.go"}},
			line.expertInputs())
	}
}

func TestMonitor_Quiet(t *testing.T) {
	var output bytes.Buffer
	monitor := makeMonitor(nil, "EURUSD", &output)
	monitor.OnStart()
	monitor.OnTimer()
	monitor.OnChartEvent(1, 2, 3, "x")
	monitor.OnBookEvent("EURUSD")
	monitor.OnTrade()
	monitor.OnTradeTransaction(nil, nil, nil)
	monitor.OnTesterPass()
	monitor.OnTesterDeinit()
	require.Zero(t, monitor.OnTester())
	require.Zero(t, monitor.OnTesterInit())
	require.Zero(t, monitor.OnCalculateArray(1, 0, 0, nil))
	require.Zero(t, monitor.OnCalculate(1, 0, nil, nil, nil, nil, nil, nil, nil, nil))
	require.Empty(t, output.String())
}

func TestRun_Arguments(t *testing.T) {
	ctx := context.Background()
	{
		var remarks bytes.Buffer
		require.Equal(t, 0, run(ctx, []string{"-h"}, &bytes.Buffer{}, &remarks, nil))
		require.Contains(t, remarks.String(), "Usage: mt5run")
	}
	{
		var remarks bytes.Buffer
		require.Equal(t, 2, run(ctx, []string{"open"}, &bytes.Buffer{}, &remarks, nil))
		require.Contains(t, remarks.String(), "unknown command 'open'")
	}
	require.Equal(t, 2, run(ctx, []string{"find", "start"}, &bytes.Buffer{}, &bytes.Buffer{}, nil))
	require.Equal(t, 2, run(ctx, []string{"-input", "x"}, &bytes.Buffer{}, &bytes.Buffer{}, nil))
	require.Equal(t, 2, run(ctx, []string{"-bad"}, &bytes.Buffer{}, &bytes.Buffer{}, nil))
}

func TestRun_Find(t *testing.T) {
	ctx := context.Background()
	systems, folder, data := makeFake(t)
	{
		var output bytes.Buffer
		require.Equal(t, 0, run(ctx, []string{"find"}, &output, &bytes.Buffer{}, systems))
		require.Contains(t, output.String(), "1. "+folder+"\n")
		require.Contains(t, output.String(), "   data: "+data+"\n")
		require.Contains(t, output.String(), "2. ")
		require.Contains(t, output.String(), "   MetaEditor: none\n")
		require.Contains(t, output.String(), "none yet, start the terminal once")
	}
	{
		var remarks bytes.Buffer
		require.Equal(t, 1, run(ctx, []string{"find"}, &bytes.Buffer{}, &remarks, nil))
		require.Contains(t, remarks.String(), "no MetaTrader 5 found")
	}
	{
		var remarks bytes.Buffer
		require.Equal(t, 1, run(ctx, []string{"compile"}, &bytes.Buffer{}, &remarks, nil))
		require.Contains(t, remarks.String(), "give its folder with -terminal")
	}
	{
		var remarks bytes.Buffer
		require.Equal(t, 1, run(ctx, []string{"-terminal", t.TempDir(), "start"}, &bytes.Buffer{},
			&remarks, nil))
		require.Contains(t, remarks.String(), "failed to locate MetaTrader 5")
	}
}

func TestRun_Listen(t *testing.T) {
	server, port := freePort(t), freePort(t)
	output, done := listen(t, []string{"-server", "127.0.0.1:" + strconv.Itoa(server), "-port",
		strconv.Itoa(port), "listen"}, nil)
	expert := dialExpert(t, server, port)
	require.Zero(t, expert.OnInit())
	require.NoError(t, expert.Err())
	require.Contains(t, output.String(),
		"the expert is on line: account 12345 on 'Demo-Server', balance 1000 USD\n")
	expert.OnTick()
	expert.OnTick()
	expert.OnDeinit(3)
	require.NoError(t, expert.Err())
	require.Contains(t, output.String(), "1 ticks, EURUSD bid 1.1 ask 1.2\n")
	require.Contains(t, output.String(), "the expert stopped (reason 3) after 2 ticks\n")
	require.Equal(t, 0, done())
	require.Contains(t, output.String(), "stopped; the expert waits")
	{
		output, done := listen(t, []string{"-server", "127.0.0.1:" + strconv.Itoa(server),
			"-port", strconv.Itoa(port), "-symbol", "GBPUSD", "listen"}, nil)
		expert.OnTick()
		require.NoError(t, expert.Err())
		require.Equal(t, 0, done())
		require.Contains(t, output.String(), "1 ticks, no tick of GBPUSD (error 4301)\n")
	}
	{
		var remarks bytes.Buffer
		require.Equal(t, 1, run(context.Background(), []string{"-server", "bad", "listen"},
			&bytes.Buffer{}, &remarks, nil))
		require.Contains(t, remarks.String(), "failed to listen for the expert")
	}
}

func TestRun_Start(t *testing.T) {
	ctx := context.Background()
	systems, folder, data := makeFake(t)
	sources := makeSources(t)
	arguments := []string{"-wine", os.Args[0], "-xvfb", "", "-sources", sources}
	t.Setenv("MT5RUN_FAKE", "ok")
	{
		var output bytes.Buffer
		require.Equal(t, 0, run(ctx, append(arguments, "-detach", "start"), &output,
			&bytes.Buffer{}, systems))
		require.Contains(t, output.String(), "MetaTrader 5: "+folder+"\n")
		require.Contains(t, output.String(), "compiled "+filepath.Join("Experts", "metabox",
			"remote.mq5")+" (1 warnings)\n")
		require.Contains(t, output.String(),
			`  Experts\metabox\remote.mq5(3,1) : warning 31: unused variable`)
		require.Contains(t, output.String(), `with metabox\remote on EURUSD M1`)
	}
	{
		var output bytes.Buffer
		require.Equal(t, 0, run(ctx, append(arguments, "compile"), &output, &bytes.Buffer{},
			systems))
		require.Contains(t, output.String(), "1 MQL5 programs are up to date\n")
	}
	{
		writeFile(t, filepath.Join(sources, "experts", "metabox", "remote.mq5"), "int w;\n")
		var output bytes.Buffer
		require.Equal(t, 0, run(ctx, []string{"-wine", os.Args[0], "-xvfb", os.Args[0], "-sources",
			sources, "-detach", "start"}, &output, &bytes.Buffer{}, systems))
		require.Contains(t, output.String(), "   MetaEditor: in the background on Xvfb 1280x1024x24\n")
		require.Contains(t, output.String(), "compiled "+filepath.Join("Experts", "metabox",
			"remote.mq5"))
		require.Contains(t, output.String(), "started terminal64.exe")
	}
	{
		server, port := freePort(t), freePort(t)
		output, done := listen(t, append(arguments, "-server", "127.0.0.1:"+strconv.Itoa(server),
			"-port", strconv.Itoa(port), "start"), systems)
		require.Equal(t, 0, done())
		require.Contains(t, output.String(), "started terminal64.exe")
		config, err := os.ReadFile(filepath.Join(data, "config", "metabox.ini"))
		require.NoError(t, err)
		require.Contains(t, string(config), "ExpertParameters=metabox-remote.set\r\n")
	}
	{
		var remarks bytes.Buffer
		require.Equal(t, 1, run(ctx, []string{"-wine", filepath.Join(t.TempDir(), "wine"),
			"-xvfb", "", "-sources", sources, "start"}, &bytes.Buffer{}, &remarks, systems))
		require.Contains(t, remarks.String(), "failed to start MetaTrader 5")
	}
	{
		var remarks bytes.Buffer
		require.Equal(t, 1, run(ctx, []string{"-portable", "-terminal", folder, "-sources",
			t.TempDir(), "compile"}, &bytes.Buffer{}, &remarks, nil))
		require.Contains(t, remarks.String(), "failed to install MQL5 programs")
	}
	{
		t.Setenv("MT5RUN_FAKE", "error")
		writeFile(t, filepath.Join(sources, "experts", "metabox", "remote.mq5"), "int z;\n")
		var remarks bytes.Buffer
		require.Equal(t, 1, run(ctx, append(arguments, "compile"), &bytes.Buffer{}, &remarks,
			systems))
		require.Contains(t, remarks.String(), "failed to compile")
	}
}

func listen(t *testing.T, arguments []string, systems []launcher.System) (*syncBuffer,
	func() int) {
	ctx, cancel := context.WithCancel(context.Background())
	output, result := &syncBuffer{}, make(chan int, 1)
	go func() {
		result <- run(ctx, arguments, output, output, systems)
	}()
	require.Eventually(t, func() bool {
		return strings.Contains(output.String(), "waiting for the expert")
	}, 10*time.Second, 10*time.Millisecond, "%v", output)
	return output, func() int {
		cancel()
		return <-result
	}
}

func dialExpert(t *testing.T, server, port int) *terminal.Terminal {
	link, err := terminal.DialRemote("127.0.0.1:"+strconv.Itoa(port),
		"127.0.0.1:"+strconv.Itoa(server), 2*time.Second)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, link.Close())
	})
	expert, err := terminal.New(&fakeAPI{}, link, remote.DefaultConfig().Proxy)
	require.NoError(t, err)
	return expert
}

func freePort(t *testing.T) int {
	conn, err := net.ListenPacket("udp", "127.0.0.1:0")
	require.NoError(t, err)
	defer func() {
		require.NoError(t, conn.Close())
	}()
	return conn.LocalAddr().(*net.UDPAddr).Port
}

func makeFake(t *testing.T) ([]launcher.System, string, string) {
	prefix := t.TempDir()
	programs := filepath.Join(prefix, "drive_c", "Program Files")
	appdata := filepath.Join(prefix, "drive_c", "users", "xen", "AppData", "Roaming")
	folder := filepath.Join(programs, "MetaTrader 5")
	data := filepath.Join(appdata, "MetaQuotes", "Terminal", "ABC")
	writeFile(t, filepath.Join(folder, launcher.TerminalName), "MZ")
	writeFile(t, filepath.Join(folder, launcher.EditorName), "MZ")
	writeFile(t, filepath.Join(programs, "Other", launcher.TerminalName), "MZ")
	writeFile(t, filepath.Join(data, launcher.OriginName),
		string(encodeText(`C:\Program Files\MetaTrader 5`)))
	return []launcher.System{{Prefix: prefix, Programs: []string{programs},
		AppData: []string{appdata}}}, folder, data
}

func makeSources(t *testing.T) string {
	sources := t.TempDir()
	writeFile(t, filepath.Join(sources, "experts", "metabox", "remote.mq5"), "int x;\n")
	writeFile(t, filepath.Join(sources, "include", "metabox", "remote.mqh"), "int y;\n")
	return sources
}

func fakeProgram(arguments []string) int {
	prefix, root := os.Getenv("WINEPREFIX"), ""
	for _, argument := range arguments {
		if path, ok := strings.CutPrefix(argument, "/include:"); ok {
			root = path
		}
	}
	for _, argument := range arguments {
		if path, ok := strings.CutPrefix(argument, "/compile:"); ok && !strings.Contains(path, " ") {
			program := strings.TrimSuffix(hostPath(prefix, path), ".mq5")
			line := root + `\Experts\metabox\remote.mq5(3,1) : warning 31: unused variable`
			if os.Getenv("MT5RUN_FAKE") == "error" {
				line = "remote.mq5(4,2) : error 149: unexpected token"
			} else if err := os.WriteFile(program+".ex5", []byte("EX5"), 0o644); err != nil {
				return 1
			}
			if err := os.WriteFile(program+".log", encodeText(line), 0o644); err != nil {
				return 1
			}
		}
	}
	return 0
}

func hostPath(prefix, windows string) string {
	if len(windows) < 2 || windows[1] != ':' {
		folder, _ := os.Getwd()
		return filepath.Join(folder, strings.ReplaceAll(windows, `\`, "/"))
	}
	return filepath.Join(prefix, "drive_c", strings.ReplaceAll(windows[3:], `\`, "/"))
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

func writeFile(t *testing.T, path, text string) {
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(text), 0o644))
}

func (self *fakeAPI) AccountInfoInteger(property types.EnumAccountInfoInteger) Long {
	return 12345
}

func (self *fakeAPI) AccountInfoDouble(property types.EnumAccountInfoDouble) Double {
	return 1000
}

func (self *fakeAPI) AccountInfoString(property types.EnumAccountInfoString) string {
	if property == types.AccountServer {
		return "Demo-Server"
	}
	return "USD"
}

func (self *fakeAPI) SymbolInfoTick(symbol string, tick *MqlTick) bool {
	if symbol != "EURUSD" {
		self.lastError = 4301
		return false
	}
	tick.Bid, tick.Ask = 1.1, 1.2
	return true
}

func (self *fakeAPI) GetLastError() Int {
	return self.lastError
}

func (self *syncBuffer) Write(data []byte) (int, error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	return self.buffer.Write(data)
}

func (self *syncBuffer) String() string {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	return self.buffer.String()
}
