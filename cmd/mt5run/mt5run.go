package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"orion.io/tools/metabox/pkg/market/providers/mt5"
	"orion.io/tools/metabox/pkg/market/providers/mt5/launcher"
	"orion.io/tools/metabox/pkg/market/providers/mt5/proxy"
	"orion.io/tools/metabox/pkg/market/providers/mt5/remote"
	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
)

type commandLine struct {
	terminal string
	wine     string
	xvfb     string
	sources  string
	expert   string
	symbol   string
	period   string
	server   string
	port     int
	portable bool
	detach   bool
	inputs   []launcher.Input
	output   io.Writer
	systems  []launcher.System
	stop     context.Context
}

type monitor struct {
	api    *proxy.Proxy
	output io.Writer
	symbol string
	ticks  int
	shown  time.Time
}

type Datetime = types.Datetime
type Double = types.Double
type Int = types.Int
type Long = types.Long
type MqlTick = types.MqlTick
type MqlTradeRequest = types.MqlTradeRequest
type MqlTradeResult = types.MqlTradeResult
type MqlTradeTransaction = types.MqlTradeTransaction

const (
	DefaultExpert  = `metabox\remote`
	DefaultSources = "pkg/ports/mql5"
	DefaultServer  = "127.0.0.1:7400"
	DefaultPort    = 7401
	ExpertTimeout  = 5000
	ShowInterval   = 5 * time.Second
	Usage          = `Usage: mt5run [flags] [command]

Finds MetaTrader 5 (in Wine prefixes on Linux, in Program Files on Windows), installs the
MQL5 programs of metabox into its data folder, compiles them with MetaEditor and starts the
terminal with an expert. The expert metabox\remote talks to mt5run over UDP. In a Wine prefix
without a screen (no DISPLAY, no WAYLAND_DISPLAY) MetaEditor compiles in the background on a
virtual screen of Xvfb; -xvfb '' shows its window. The terminal shows on the screen of the
session.

Commands:
  find     list every MetaTrader 5 found: terminal, MetaEditor, data folder
  compile  install the MQL5 programs and compile them with MetaEditor
  start    compile, start the terminal with the expert, answer it over UDP (default)
  listen   only answer the expert over UDP and print its events

Flags:
`
)

var _ mt5.Handler = &monitor{}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr, launcher.Systems()))
}

func run(ctx context.Context, arguments []string, output, remarks io.Writer,
	systems []launcher.System) int {
	line := commandLine{output: output, systems: systems, stop: ctx}
	flags := flag.NewFlagSet("mt5run", flag.ContinueOnError)
	flags.SetOutput(remarks)
	flags.Usage = func() {
		fmt.Fprint(remarks, Usage)
		flags.PrintDefaults()
	}
	flags.StringVar(&line.terminal, "terminal", "",
		"folder of MetaTrader 5 or its terminal64.exe (default: the first one found)")
	flags.StringVar(&line.wine, "wine", launcher.DefaultWine, "Wine for a terminal in a Wine prefix")
	flags.StringVar(&line.xvfb, "xvfb", defaultScreen(os.Getenv),
		"xvfb-run for the virtual screen of MetaEditor in a Wine prefix; empty shows its window")
	flags.BoolVar(&line.portable, "portable", false,
		"use the folder of the terminal as its data folder (/portable)")
	flags.StringVar(&line.sources, "sources", DefaultSources,
		"MQL5 sources; their folders */metabox are installed")
	flags.StringVar(&line.expert, "expert", DefaultExpert, `expert, relative to MQL5\Experts`)
	flags.StringVar(&line.symbol, "symbol", "EURUSD", "symbol of the chart of the expert")
	flags.StringVar(&line.period, "period", "M1", "period of the chart of the expert")
	flags.StringVar(&line.server, "server", DefaultServer,
		"UDP address of mt5run, the expert sends to it")
	flags.IntVar(&line.port, "port", DefaultPort, "UDP port of the expert on this computer")
	flags.BoolVar(&line.detach, "detach", false,
		"start the terminal and exit, do not answer the expert")
	flags.Func("input", "input of the expert, name=value; repeat it for more inputs",
		func(text string) error {
			if name, value, ok := strings.Cut(text, "="); ok && name != "" {
				line.inputs = append(line.inputs, launcher.Input{Name: name, Value: value})
				return nil
			}
			return fmt.Errorf("expected name=value, got %q", text)
		})
	if err := flags.Parse(arguments); errors.Is(err, flag.ErrHelp) {
		return 0
	} else if err != nil {
		return 2
	} else if flags.NArg() > 1 {
		flags.Usage()
		return 2
	}
	command := "start"
	if flags.NArg() == 1 {
		command = flags.Arg(0)
	}
	var err error
	switch command {
	case "find":
		err = line.find()
	case "compile":
		err = line.compile()
	case "start":
		err = line.start()
	case "listen":
		err = line.listen()
	default:
		fmt.Fprintf(remarks, "mt5run: unknown command '%v'\n", command)
		return 2
	}
	if err != nil {
		fmt.Fprintf(remarks, "mt5run: %v\n", err)
		return 1
	}
	return 0
}

func defaultScreen(getenv func(string) string) string {
	if getenv("DISPLAY") == "" && getenv("WAYLAND_DISPLAY") == "" {
		return launcher.Xvfb
	}
	return ""
}

func makeMonitor(api *proxy.Proxy, symbol string, output io.Writer) *monitor {
	return &monitor{api: api, output: output, symbol: symbol}
}

func (self *commandLine) find() error {
	installations := launcher.Find(self.systems)
	if len(installations) == 0 {
		return errors.New("no MetaTrader 5 found")
	}
	for index, installation := range installations {
		self.show(index+1, installation)
	}
	return nil
}

func (self *commandLine) compile() error {
	if installation, err := self.choose(); err != nil {
		return err
	} else {
		return self.build(installation)
	}
}

func (self *commandLine) start() error {
	installation, err := self.choose()
	if err != nil {
		return err
	} else if err = self.build(installation); err != nil {
		return err
	}
	var server *remote.Server
	if !self.detach {
		if server, err = self.open(); err != nil {
			return err
		}
	}
	options := launcher.Options{Expert: self.expert, Symbol: self.symbol, Period: self.period,
		Inputs: self.expertInputs()}
	process, err := installation.Start(options)
	if err != nil {
		if server != nil {
			_ = server.Close()
		}
		return fmt.Errorf("failed to start MetaTrader 5: %w", err)
	}
	fmt.Fprintf(self.output, "started %v (process %v) with %v on %v %v\n",
		filepath.Base(installation.Terminal), process.Pid, launcher.ExpertName(self.expert),
		self.symbol, self.period)
	go func() {
		_, _ = process.Wait()
	}()
	if server == nil {
		return nil
	}
	return self.serve(server)
}

func (self *commandLine) listen() error {
	if server, err := self.open(); err != nil {
		return err
	} else {
		return self.serve(server)
	}
}

func (self *commandLine) choose() (launcher.Installation, error) {
	var result launcher.Installation
	if self.terminal != "" {
		installation, err := launcher.Locate(self.terminal, self.systems)
		if err != nil {
			return result, fmt.Errorf("failed to locate MetaTrader 5: %w", err)
		}
		result = installation
	} else if installations := launcher.Find(self.systems); len(installations) == 0 {
		return result, errors.New("no MetaTrader 5 found, give its folder with -terminal")
	} else {
		result = installations[0]
		for _, installation := range installations {
			if installation.Data != "" && installation.Editor != "" {
				result = installation
				break
			}
		}
	}
	if result.Prefix != "" {
		result.Wine, result.Screen = self.wine, self.xvfb
	}
	if self.portable {
		result.Data, result.Portable = result.Folder, true
	}
	self.show(0, result)
	return result, nil
}

func (self *commandLine) build(installation launcher.Installation) error {
	programs, changed, err := installation.Install(self.sources)
	if err != nil {
		return fmt.Errorf("failed to install MQL5 programs: %w", err)
	} else if !changed && installation.Compiled(programs) {
		fmt.Fprintf(self.output, "%v MQL5 programs are up to date\n", len(programs))
		return nil
	}
	for _, program := range programs {
		name, _ := filepath.Rel(installation.MQL5(), program)
		warnings, err := installation.Compile(program)
		for _, warning := range warnings {
			fmt.Fprintf(self.output, "  %v\n", warning)
		}
		if err != nil {
			return fmt.Errorf("failed to compile '%v': %w", name, err)
		}
		fmt.Fprintf(self.output, "compiled %v (%v warnings)\n", name, len(warnings))
	}
	return nil
}

func (self *commandLine) open() (*remote.Server, error) {
	config := remote.DefaultConfig()
	config.Listen = self.server
	config.Terminal = net.JoinHostPort("127.0.0.1", strconv.Itoa(self.port))
	server, err := remote.Listen(config)
	if err != nil {
		return nil, fmt.Errorf("failed to listen for the expert: %w", err)
	}
	return server, nil
}

func (self *commandLine) serve(server *remote.Server) error {
	server.Proxy().SetHandler(makeMonitor(server.Proxy(), self.symbol, self.output))
	failure := make(chan error, 1)
	go func() {
		failure <- server.Serve()
	}()
	fmt.Fprintf(self.output, "waiting for the expert on UDP %v, Ctrl+C stops\n",
		server.Address())
	select {
	case <-self.stop.Done():
		fmt.Fprintln(self.output, "stopped; the expert waits for answers until mt5run listens again")
		_ = server.Close()
		return <-failure
	case err := <-failure:
		_ = server.Close()
		return err
	}
}

func (self *commandLine) expertInputs() []launcher.Input {
	if !strings.EqualFold(launcher.ExpertName(self.expert), DefaultExpert) {
		return self.inputs
	}
	host, port := "127.0.0.1", strconv.Itoa(int(netip.MustParseAddrPort(DefaultServer).Port()))
	if address, err := netip.ParseAddrPort(self.server); err == nil {
		port = strconv.Itoa(int(address.Port()))
		if !address.Addr().IsUnspecified() {
			host = address.Addr().String()
		}
	}
	return append([]launcher.Input{{Name: "InpServer", Value: host},
		{Name: "InpServerPort", Value: port}, {Name: "InpLocalPort", Value: strconv.Itoa(self.port)},
		{Name: "InpTimeout", Value: strconv.Itoa(ExpertTimeout)}}, self.inputs...)
}

func (self *commandLine) show(number int, installation launcher.Installation) {
	if number == 0 {
		fmt.Fprintf(self.output, "MetaTrader 5: %v\n", installation.Folder)
	} else {
		fmt.Fprintf(self.output, "%v. %v\n", number, installation.Folder)
	}
	data, editor := installation.Data, installation.Editor
	if data == "" {
		data = "none yet, start the terminal once"
	} else if installation.Portable {
		data += " (portable)"
	}
	if editor == "" {
		editor = "none"
	}
	fmt.Fprintf(self.output, "   MetaEditor: %v\n   data: %v\n", editor, data)
	if installation.Prefix != "" {
		fmt.Fprintf(self.output, "   Wine prefix: %v\n", installation.Prefix)
	}
	if installation.Screen != "" {
		fmt.Fprintf(self.output, "   MetaEditor: in the background on Xvfb %v\n",
			launcher.ScreenSize)
	}
}

func (self *monitor) OnInit() Int {
	login := self.api.AccountInfoInteger(types.AccountLogin)
	balance := self.api.AccountInfoDouble(types.AccountBalance)
	currency := self.api.AccountInfoString(types.AccountCurrency)
	server := self.api.AccountInfoString(types.AccountServer)
	fmt.Fprintf(self.output, "the expert is on line: account %v on '%v', balance %v %v\n",
		login, server, balance, currency)
	return 0
}

func (self *monitor) OnDeinit(reason Int) {
	fmt.Fprintf(self.output, "the expert stopped (reason %v) after %v ticks\n", reason,
		self.ticks)
}

func (self *monitor) OnStart() {
}

func (self *monitor) OnTick() {
	if self.ticks++; time.Since(self.shown) < ShowInterval {
		return
	}
	self.shown = time.Now()
	var tick MqlTick
	if self.api.SymbolInfoTick(self.symbol, &tick) {
		fmt.Fprintf(self.output, "%v ticks, %v bid %v ask %v\n", self.ticks, self.symbol,
			tick.Bid, tick.Ask)
	} else {
		fmt.Fprintf(self.output, "%v ticks, no tick of %v (error %v)\n", self.ticks, self.symbol,
			self.api.GetLastError())
	}
}

func (self *monitor) OnCalculateArray(ratesTotal, prevCalculated, begin Int, data []Double) Int {
	return 0
}

func (self *monitor) OnCalculate(ratesTotal, prevCalculated Int, times []Datetime,
	open, high, low, close []Double, tickVolume, volume []Long, spread []Int) Int {
	return 0
}

func (self *monitor) OnTimer() {
}

func (self *monitor) OnChartEvent(event Int, lparam Long, dparam Double, sparam string) {
}

func (self *monitor) OnBookEvent(symbol string) {
}

func (self *monitor) OnTrade() {
}

func (self *monitor) OnTradeTransaction(trans *MqlTradeTransaction, request *MqlTradeRequest,
	result *MqlTradeResult) {
}

func (self *monitor) OnTester() Double {
	return 0
}

func (self *monitor) OnTesterInit() Int {
	return 0
}

func (self *monitor) OnTesterPass() {
}

func (self *monitor) OnTesterDeinit() {
}
