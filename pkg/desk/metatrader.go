package desk

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"orion.io/tools/metabox/pkg/catalog"
	"orion.io/tools/metabox/pkg/config"
	"orion.io/tools/metabox/pkg/market/bars"
	"orion.io/tools/metabox/pkg/market/providers/mt5"
	"orion.io/tools/metabox/pkg/market/providers/mt5/launcher"
	"orion.io/tools/metabox/pkg/market/providers/mt5/proxy"
	"orion.io/tools/metabox/pkg/market/providers/mt5/remote"
	"orion.io/tools/metabox/pkg/market/providers/mt5/types"
	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/ports/mql5"
	"orion.io/tools/metabox/pkg/robots"
)

// NOTE: MetaTrader is a real MetaTrader 5 terminal with the connector expert (metabox\connector)
// NOTE: on a chart. The expert sends its events to the UDP port of the terminal in metabox and runs
// NOTE: the calls of the answers: on every event metabox reads the ticks of the symbols of the
// NOTE: Market Watch, now and then the account and the list of the symbols, and the history of
// NOTE: ticks that a chart asks for. A terminal with a path is started by metabox with the expert,
// NOTE: a terminal with an address only is a connection: the expert is put on a chart by hand.
type MetaTrader struct {
	mutex     sync.Mutex
	settings  Settings
	options   config.MetaTrader
	server    *remote.Server
	serving   sync.WaitGroup
	requests  chan *historyRequest
	launching bool
	failure   string
	missing   bool
	step      string
	connected bool
	seen      time.Time
	address   string
	warning   string
	account   Account
	symbols   []SymbolRecord
	journal   []JournalRecord
	note      uint64
	ticks     uint64
	time      int64
	output    OutputFunc
}

type liveHandler struct {
	mt5.HandlerStub
	owner     *MetaTrader
	server    *remote.Server
	api       *proxy.Proxy
	loaded    bool
	refreshed time.Time
	accounted time.Time
	source    string
	names     []string
	records   []SymbolRecord
	ticks     []proxy.SymbolInfoTickResult
	tick      types.MqlTick
	account   Account
	count     uint64
	last      int64
	buffer    []types.MqlTick
}

type historyRequest struct {
	symbol string
	from   uint64
	count  int
	answer chan historyAnswer
}

type historyAnswer struct {
	ticks []types.MqlTick
	err   error
}

// NOTE: ImportResult tells what the search of the system found: the number of terminals found, the
// NOTE: number of new ones in the list and of listed ones whose terminal64.exe is gone.
type ImportResult struct {
	Found     int        `json:"found"`
	Added     int        `json:"added"`
	Missing   int        `json:"missing"`
	Terminals []Snapshot `json:"terminals"`
}

const (
	MetaTraderPrefix   = "mt5-"
	MetaTraderProvider = "metatrader5"
	MetaTraderPeriod   = "M1"
	ConnectTimeout     = 5 * time.Second
	RefreshPeriod      = 10 * time.Second
	AccountPeriod      = time.Second
	RemoteTimeout      = 15 * time.Second
	ExpertTimeout      = 5000
	ExpertRetry        = 2000
	SymbolChunk        = 64
	HistoryQueue       = 16
	HistoryPerEvent    = 32
	HistoryLinger      = 50 * time.Millisecond
	HistoryWait        = 20 * time.Second
	MaxHistoryTicks    = 1 << 16
	CandleChunk        = 4096
	CandleTicks        = 1 << 18
	LiveJournalLimit   = 200
)

var tradeModes = []string{"demo", "contest", "real"}

var deinitReasons = []string{"the expert was stopped", "the expert was removed from the chart",
	"the expert was compiled again", "the symbol or the period of the chart changed",
	"the chart was closed", "the inputs of the expert changed", "another account",
	"another template", "OnInit failed", "the terminal was closed"}

var (
	_ mt5.Handler = &liveHandler{}
)

// NOTE: Import looks for terminals in the search paths of the settings and adds the new ones,
// NOTE: stopped. A listed terminal whose terminal64.exe is gone is marked so.
func (self *Manager) Import() (ImportResult, error) {
	self.mutex.Lock()
	paths := slices.Clone(self.metatrader.Paths)
	self.mutex.Unlock()
	installations := launcher.Scan(paths)
	self.mutex.Lock()
	defer self.mutex.Unlock()
	result := ImportResult{Found: len(installations), Terminals: []Snapshot{}}
	for _, installation := range installations {
		if slices.ContainsFunc(self.entries, func(item *entry) bool {
			return item.live != nil && samePath(item.settings.Path, installation.Terminal)
		}) {
			continue
		}
		settings := Settings{Kind: KindMetaTrader, Name: self.importName(installation),
			Path: installation.Terminal, Paused: true}
		if _, err := self.addLive(settings); err != nil {
			return ImportResult{}, fmt.Errorf("desk.Import failed to add '%v': %w",
				installation.Terminal, err)
		}
		result.Added++
	}
	for _, item := range self.entries {
		if item.live == nil {
			continue
		} else if path := item.settings.Path; path != "" {
			missing := !fileExists(path)
			if item.live.SetMissing(missing); missing {
				result.Missing++
			}
		}
		result.Terminals = append(result.Terminals, item.snapshot())
	}
	if err := self.save(); err != nil {
		return ImportResult{}, fmt.Errorf("desk.Import failed: %w", err)
	}
	return result, nil
}

func (self *Manager) MetaTrader() config.MetaTrader {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	result := self.metatrader
	result.Paths = slices.Clone(result.Paths)
	return result
}

// NOTE: SetMetaTrader saves the settings of the MetaTrader terminals. The ports of the listed
// NOTE: terminals stay, the range is for the next ones.
func (self *Manager) SetMetaTrader(settings config.MetaTrader) (config.MetaTrader, error) {
	normalized, err := settings.Normalize()
	if err != nil {
		return config.MetaTrader{}, fmt.Errorf("desk.SetMetaTrader failed: %w: %w", ErrInvalid,
			err)
	}
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if err = config.SaveMetaTrader(self.directory, normalized); err != nil {
		return config.MetaTrader{}, fmt.Errorf("desk.SetMetaTrader failed: %w", err)
	}
	self.metatrader = normalized
	for _, item := range self.entries {
		if item.live != nil {
			item.live.SetOptions(normalized)
		}
	}
	result := normalized
	result.Paths = slices.Clone(result.Paths)
	return result, nil
}

func (self *Manager) addLive(settings Settings) (*entry, error) {
	counter := self.counter
	if settings.Robots = nil; settings.ID == "" {
		counter++
		settings.ID = MetaTraderPrefix + strconv.FormatUint(counter, 10)
	}
	port, err := self.port(settings.Port, settings.ID)
	if err != nil {
		return nil, err
	}
	settings.Port = port
	normalized, err := normalizeSettings(settings)
	if err != nil {
		return nil, err
	}
	live := makeMetaTrader(normalized, self.metatrader, self.output)
	if !normalized.Paused {
		if err = live.Start(true); err != nil {
			return nil, fmt.Errorf("%w: %w", ErrInvalid, err)
		}
	}
	self.counter = counter
	item := &entry{settings: normalized, live: live}
	self.entries = append(self.entries, item)
	return item, nil
}

// NOTE: updateLive takes new settings of a MetaTrader terminal. Port 0 keeps the port it has.
func (self *Manager) updateLive(item *entry, settings Settings) error {
	current := item.live.Settings()
	settings.ID, settings.Kind = current.ID, current.Kind
	if settings.Port == 0 {
		settings.Port = current.Port
	}
	port, err := self.port(settings.Port, current.ID)
	if err != nil {
		return err
	}
	settings.Port = port
	normalized, err := normalizeSettings(settings)
	if err != nil {
		return err
	} else if err = item.live.Update(normalized); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	return self.save()
}

// NOTE: loadLive only opens the port of a terminal that was connected: the terminal itself
// NOTE: starts by a request, not by a start of metabox.
func (self *Manager) loadLive(settings Settings) *entry {
	live := makeMetaTrader(settings, self.metatrader, self.output)
	if !settings.Paused {
		_ = live.Start(false)
	}
	return &entry{settings: settings, live: live}
}

// NOTE: port gives a terminal its UDP port: the asked one when no other terminal has it, else the
// NOTE: first port of the range of the settings that no terminal has and nobody listens on.
func (self *Manager) port(port int, id string) (int, error) {
	owner := func(candidate int) string {
		for _, item := range self.entries {
			if item.live != nil && item.settings.ID != id && item.current().Port == candidate {
				return item.settings.ID
			}
		}
		return ""
	}
	if port != 0 {
		if other := owner(port); other != "" {
			return 0, fmt.Errorf("%w: port %v belongs to terminal '%v'", ErrInvalid, port, other)
		}
		return port, nil
	}
	for candidate := self.metatrader.FirstPort; candidate <= self.metatrader.LastPort; candidate++ {
		if owner(candidate) == "" && portFree(candidate) {
			return candidate, nil
		}
	}
	return 0, fmt.Errorf("%w: no free UDP port in %v-%v", ErrInvalid, self.metatrader.FirstPort,
		self.metatrader.LastPort)
}

// NOTE: importName names a terminal by its folder, and by its Wine prefix unless it is ~/.wine.
func (self *Manager) importName(installation launcher.Installation) string {
	name := filepath.Base(installation.Folder)
	if prefix := filepath.Base(installation.Prefix); installation.Prefix != "" &&
		prefix != ".wine" {
		name += " (" + prefix + ")"
	}
	if limit := MaxNameLength - 4; len(name) > limit {
		name = strings.ToValidUTF8(name[:limit], "")
	}
	result := name
	for index := 2; slices.ContainsFunc(self.entries, func(item *entry) bool {
		return item.current().Name == result
	}); index++ {
		result = name + " " + strconv.Itoa(index)
	}
	return result
}

func makeMetaTrader(settings Settings, options config.MetaTrader, output OutputFunc) *MetaTrader {
	return &MetaTrader{settings: cloneSettings(settings), options: options,
		requests: make(chan *historyRequest, HistoryQueue), symbols: []SymbolRecord{},
		output: output}
}

func (self *MetaTrader) Settings() Settings {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	return cloneSettings(self.settings)
}

func (self *MetaTrader) Snapshot() Snapshot {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.watch(time.Now())
	result := Snapshot{Settings: cloneSettings(self.settings), Time: self.time, Ticks: self.ticks,
		Account: self.account, Symbols: slices.Clone(self.symbols), Positions: []PositionRecord{},
		Orders: []OrderRecord{}, Deals: []DealRecord{}, Instances: []RobotRecord{},
		Journal: slices.Clone(self.journal), Remote: self.address}
	switch {
	case self.missing:
		result.State, result.Error = StateError, fmt.Sprintf("%v is not found at '%v'",
			launcher.TerminalName, self.settings.Path)
	case self.failure != "" && !self.connected:
		result.State, result.Error = StateError, self.failure
	case self.server == nil:
		result.State, result.Note = StatePaused, "stopped"
	case self.connected:
		result.State, result.Note = StateRunning, fmt.Sprintf("connected from %v", self.address)
	case self.step != "":
		result.State, result.Note = StateConnecting, self.step
	default:
		result.State = StateConnecting
		result.Note = fmt.Sprintf("waiting for the connector on port %v", self.settings.Port)
	}
	return result
}

// NOTE: Start opens the UDP port of the terminal. With `launch` a terminal that has a path and
// NOTE: does not run yet is started with the connector: in the background, as MetaEditor may need
// NOTE: a minute to compile it.
func (self *MetaTrader) Start(launch bool) error {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.settings.Paused = false
	if self.server == nil {
		if err := self.listen(); err != nil {
			self.failure = err.Error()
			self.write(robots.LevelError, self.failure)
			return err
		}
	}
	if self.failure = ""; launch && self.settings.Path != "" && !self.launching {
		self.launching = true
		go self.launch()
	}
	return nil
}

func (self *MetaTrader) Stop() {
	self.mutex.Lock()
	self.settings.Paused = true
	server := self.server
	self.server, self.step = nil, ""
	if self.connected {
		self.write(robots.LevelInfo, "disconnected from the connector")
	}
	self.connected = false
	self.mutex.Unlock()
	if server != nil {
		_ = server.Close()
	}
	self.serving.Wait()
	for {
		select {
		case request := <-self.requests:
			request.answer <- historyAnswer{err: fmt.Errorf("%w: terminal is stopped", ErrInvalid)}
		default:
			return
		}
	}
}

func (self *MetaTrader) Close() {
	paused := self.Settings().Paused
	self.Stop()
	self.mutex.Lock()
	self.settings.Paused = paused
	self.mutex.Unlock()
}

func (self *MetaTrader) Restart() error {
	self.Stop()
	return self.Start(true)
}

// NOTE: Update takes new settings. Another port, address or path opens the port again.
func (self *MetaTrader) Update(settings Settings) error {
	self.mutex.Lock()
	current := self.settings
	again := self.server != nil && (current.Port != settings.Port ||
		current.Address != settings.Address || current.Path != settings.Path)
	self.settings = cloneSettings(settings)
	self.settings.Paused = current.Paused
	self.mutex.Unlock()
	if again || settings.Paused {
		self.Stop()
	}
	if !settings.Paused {
		return self.Start(again || current.Paused)
	}
	return nil
}

func (self *MetaTrader) SetOptions(options config.MetaTrader) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.options = options
}

func (self *MetaTrader) SetMissing(missing bool) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.missing = missing
}

func (self *MetaTrader) SymbolInfo(symbol string) (catalog.SymbolInfo, error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if !slices.ContainsFunc(self.symbols, func(record SymbolRecord) bool {
		return record.Name == symbol
	}) {
		return catalog.SymbolInfo{}, fmt.Errorf("symbol '%v' %w", symbol, ErrNotFound)
	}
	return catalog.SymbolInfo{Name: symbol, Data: quote.DataTicks, Intervals: bars.Timeframes()},
		nil
}

// NOTE: ReadQuotes reads the ticks of a symbol from `from` (microseconds) on from the history of
// NOTE: the terminal itself.
func (self *MetaTrader) ReadQuotes(symbol string, from uint64, target []quote.Tick) (int, error) {
	if len(target) == 0 {
		return 0, nil
	}
	ticks, err := self.history(symbol, (from+MicrosecondsInUnit-1)/MicrosecondsInUnit,
		min(len(target), MaxHistoryTicks))
	if err != nil {
		return 0, err
	}
	for index := range ticks {
		tick := &ticks[index]
		target[index] = quote.Tick{Time: quote.NewTime(uint64(tick.TimeMsc)*MicrosecondsInUnit, 0),
			Price: quote.Price{Ask: tick.Ask, Bid: tick.Bid}}
	}
	return len(ticks), nil
}

// NOTE: ReadCandles puts the ticks of the terminal together into candles of the timeframe from
// NOTE: `from` (seconds) on, at most CandleTicks ticks for one request.
func (self *MetaTrader) ReadCandles(symbol, timeframe string, from uint64,
	target []quote.MqlRate) (int, error) {
	seconds, err := bars.Parse(strings.ToLower(timeframe))
	if err != nil {
		return 0, fmt.Errorf("%w: invalid timeframe '%v'", ErrInvalid, timeframe)
	} else if len(target) == 0 {
		return 0, nil
	}
	builder := bars.NewBuilder(seconds)
	key := uint64(bars.Aligned(int64(min(from, MaxChartSeconds)), seconds)) * MillisecondsInUnit
	result, work := 0, 0
	for result < len(target) && work < CandleTicks {
		ticks, err := self.history(symbol, key, CandleChunk)
		if err != nil {
			return 0, err
		}
		for index := range ticks {
			tick := &ticks[index]
			price := tick.Bid
			if price == 0 {
				price = tick.Ask
			}
			if bar, ok := builder.AddTick(int64(tick.TimeMsc)/MillisecondsInUnit, price); ok {
				if target[result] = bar; result+1 == len(target) {
					return result + 1, nil
				}
				result++
			}
		}
		if work += len(ticks); len(ticks) < CandleChunk {
			break
		}
		key = uint64(ticks[len(ticks)-1].TimeMsc) + 1
	}
	if bar, ok := builder.Flush(); ok && result < len(target) {
		target[result] = bar
		result++
	}
	return result, nil
}

func (self *MetaTrader) history(symbol string, from uint64, count int) ([]types.MqlTick, error) {
	self.mutex.Lock()
	connected, known := self.connected, slices.ContainsFunc(self.symbols,
		func(record SymbolRecord) bool {
			return record.Name == symbol
		})
	self.mutex.Unlock()
	if !known {
		return nil, fmt.Errorf("symbol '%v' %w", symbol, ErrNotFound)
	} else if !connected {
		return nil, fmt.Errorf("%w: terminal is not connected", ErrInvalid)
	}
	request := &historyRequest{symbol: symbol, from: from, count: count,
		answer: make(chan historyAnswer, 1)}
	timer := time.NewTimer(HistoryWait)
	defer timer.Stop()
	select {
	case self.requests <- request:
	case <-timer.C:
		return nil, fmt.Errorf("%w: terminal is busy", ErrInvalid)
	}
	select {
	case answer := <-request.answer:
		return answer.ticks, answer.err
	case <-timer.C:
		return nil, fmt.Errorf("%w: terminal did not give the ticks of '%v' in %v", ErrInvalid,
			symbol, HistoryWait)
	}
}

func (self *MetaTrader) listen() error {
	settings := self.settings
	listen, terminal := "127.0.0.1", settings.Address
	if address, err := netip.ParseAddrPort(settings.Address); err == nil {
		if listen, terminal = "0.0.0.0", address.String(); address.Addr().IsLoopback() {
			listen = "127.0.0.1"
		}
	} else if address, err := netip.ParseAddr(settings.Address); err == nil {
		if listen = "0.0.0.0"; address.IsLoopback() {
			listen = "127.0.0.1"
		}
	} else if settings.Path == "" {
		listen = "0.0.0.0"
	}
	config := remote.DefaultConfig()
	config.Listen = net.JoinHostPort(listen, strconv.Itoa(settings.Port))
	config.Terminal, config.Timeout = terminal, RemoteTimeout
	server, err := remote.Listen(config)
	if err != nil {
		return fmt.Errorf("failed to open UDP port %v: %w", settings.Port, err)
	}
	handler := &liveHandler{owner: self, server: server, api: server.Proxy(),
		ticks: make([]proxy.SymbolInfoTickResult, SymbolChunk)}
	server.Proxy().SetHandler(handler)
	self.server, self.step = server, ""
	self.write(robots.LevelInfo, fmt.Sprintf("listening on UDP port %v", settings.Port))
	self.serving.Add(1)
	go func() {
		defer self.serving.Done()
		if err := server.Serve(); err != nil {
			self.mutex.Lock()
			defer self.mutex.Unlock()
			self.failure = err.Error()
			self.write(robots.LevelError, self.failure)
		}
	}()
	return nil
}

// NOTE: launch starts the terminal with the connector: installs its sources into the data folder,
// NOTE: compiles them when they changed and starts terminal64.exe with a config of [StartUp]. The
// NOTE: port of the terminal goes to the expert as an input. A stopped terminal stops the launch.
func (self *MetaTrader) launch() {
	started := time.Now()
	err := self.internalLaunch()
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.launching, self.step = false, ""
	if err != nil {
		self.failure = err.Error()
		self.write(robots.LevelError, fmt.Sprintf("failed to start the terminal (%v): %v",
			since(started), err))
	}
}

func (self *MetaTrader) internalLaunch() error {
	settings, options, ok := self.begin("finding the terminal")
	if !ok {
		return nil
	}
	installation, err := launcher.Locate(settings.Path, launcher.Systems())
	if err != nil {
		return err
	} else if installation.Prefix != "" && options.Wine != "" {
		installation.Wine = options.Wine
	}
	installation.Output = func(text string) {
		self.say(robots.LevelInfo, text)
	}
	self.say(robots.LevelInfo, fmt.Sprintf("terminal %v, data folder %v", installation.Terminal,
		installation.Data))
	installation.Debug = options.WineDebug
	if installation.Screen = launcher.ScreenOf(options.Screen); installation.Running() {
		self.record(robots.LevelWarning, fmt.Sprintf("%v already runs: the connector of metabox "+
			"must be on a chart, expert %v with input InpServerPort=%v", launcher.TerminalName,
			mql5.Connector, settings.Port))
		return nil
	}
	if _, _, ok = self.begin("installing the connector"); !ok {
		return nil
	}
	programs, changed, err := installation.InstallFS(mql5.Sources)
	if err != nil {
		return fmt.Errorf("failed to install the connector: %w", err)
	}
	if changed || !installation.Compiled(programs) {
		if _, _, ok = self.begin("compiling the connector"); !ok {
			return nil
		}
		started := time.Now()
		for _, program := range programs {
			warnings, err := installation.Compile(program)
			if err != nil {
				return err
			}
			for _, warning := range warnings {
				self.record(robots.LevelWarning, warning)
			}
		}
		self.record(robots.LevelInfo, fmt.Sprintf("connector compiled in %v", since(started)))
	}
	if settings, options, ok = self.begin("starting the terminal"); !ok {
		return nil
	}
	symbol := settings.Symbol
	if symbol == "" {
		symbol = options.Symbol
	}
	process, err := installation.Start(launcher.Options{Expert: mql5.Connector, Symbol: symbol,
		Period: MetaTraderPeriod, Inputs: []launcher.Input{{Name: "InpServer", Value: "127.0.0.1"},
			{Name: "InpServerPort", Value: strconv.Itoa(settings.Port)},
			{Name: "InpLocalPort", Value: "0"},
			{Name: "InpTimeout", Value: strconv.Itoa(ExpertTimeout)},
			{Name: "InpTimer", Value: strconv.Itoa(options.Timer)},
			{Name: "InpRetry", Value: strconv.Itoa(ExpertRetry)}}})
	if err != nil {
		return err
	}
	go func() { _, _ = process.Wait() }()
	self.record(robots.LevelInfo, fmt.Sprintf("%v started on %v, the connector gets port %v",
		launcher.TerminalName, symbol, settings.Port))
	return nil
}

func (self *MetaTrader) begin(step string) (Settings, config.MetaTrader, bool) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if self.server == nil {
		return Settings{}, config.MetaTrader{}, false
	}
	self.step = step
	return cloneSettings(self.settings), self.options, true
}

func (self *MetaTrader) record(level robots.Level, text string) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.write(level, text)
}

// NOTE: write puts a line into the journal of the terminal and into Output; say puts it into
// NOTE: Output alone (the details of a start: MetaEditor, its log, command lines).
func (self *MetaTrader) write(level robots.Level, text string) {
	if len(self.journal) >= 2*LiveJournalLimit {
		self.journal = self.journal[:copy(self.journal, self.journal[LiveJournalLimit:])]
	}
	self.note++
	self.journal = append(self.journal, JournalRecord{ID: self.note, Time: time.Now().UnixMilli(),
		Source: self.settings.Name, Level: string(level), Text: text})
	self.output(string(level), self.settings.Name, text)
}

func (self *MetaTrader) say(level robots.Level, text string) {
	self.mutex.Lock()
	output, name := self.output, self.settings.Name
	self.mutex.Unlock()
	output(string(level), name, text)
}

func (self *MetaTrader) setOutput(output OutputFunc) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	self.output = output
}

func (self *MetaTrader) watch(now time.Time) {
	if self.connected && now.Sub(self.seen) > ConnectTimeout {
		self.connected = false
		self.write(robots.LevelWarning, fmt.Sprintf("the connector is silent for %v",
			ConnectTimeout))
	}
}

func (self *MetaTrader) contact(address netip.AddrPort, now time.Time) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if self.seen, self.address = now, address.String(); !self.connected {
		self.connected, self.failure, self.warning = true, "", ""
		self.write(robots.LevelInfo, fmt.Sprintf("connector connected from %v", self.address))
	}
}

func (self *MetaTrader) deinit(reason types.Int) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	text := "reason " + strconv.Itoa(int(reason))
	if reason >= 0 && int(reason) < len(deinitReasons) {
		text = deinitReasons[reason]
	}
	self.connected = false
	self.write(robots.LevelInfo, fmt.Sprintf("connector stopped: %v", text))
}

// NOTE: warn writes a failure of the talk with the connector once, not on every event.
func (self *MetaTrader) warn(err error) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if text := err.Error(); text != self.warning {
		self.warning = text
		self.write(robots.LevelError, text)
	}
}

func (self *MetaTrader) publish(handler *liveHandler) {
	self.mutex.Lock()
	defer self.mutex.Unlock()
	if len(self.symbols) != len(handler.records) {
		self.symbols = make([]SymbolRecord, len(handler.records))
	}
	copy(self.symbols, handler.records)
	self.account, self.ticks, self.time = handler.account, handler.count, handler.last
}

func (self *liveHandler) OnInit() types.Int {
	self.loaded = false
	self.serve()
	return 0
}

func (self *liveHandler) OnDeinit(reason types.Int) {
	self.loaded = false
	self.owner.deinit(reason)
}

func (self *liveHandler) OnTick() {
	self.serve()
}

func (self *liveHandler) OnTimer() {
	self.serve()
}

func (self *liveHandler) serve() {
	now := time.Now()
	self.owner.contact(self.server.Terminal(), now)
	var err error
	if !self.loaded || now.Sub(self.refreshed) >= RefreshPeriod {
		if err = self.load(); err == nil {
			self.loaded, self.refreshed = true, now
		}
	}
	if err == nil {
		err = self.poll()
	}
	if err == nil && now.Sub(self.accounted) >= AccountPeriod {
		if err = self.readAccount(); err == nil {
			self.accounted = now
		}
	}
	if err == nil {
		err = self.answer()
	}
	if err != nil {
		self.owner.warn(err)
	}
	self.owner.publish(self)
}

// NOTE: load reads the account and the symbols of the Market Watch with their specifications,
// NOTE: and the extremes of the day of every symbol. Strings of the proxy live until the next
// NOTE: event, so the kept ones are cloned.
func (self *liveHandler) load() error {
	api := self.api
	login, leverage := api.DeferAccountInfoInteger(types.AccountLogin),
		api.DeferAccountInfoInteger(types.AccountLeverage)
	mode, trade := api.DeferAccountInfoInteger(types.AccountMarginMode),
		api.DeferAccountInfoInteger(types.AccountTradeMode)
	server, company := api.DeferAccountInfoString(types.AccountServer),
		api.DeferAccountInfoString(types.AccountCompany)
	currency, total := api.DeferAccountInfoString(types.AccountCurrency), api.DeferSymbolsTotal(true)
	var count types.Int
	var err error
	if number, err := login.Get(); err != nil {
		return fmt.Errorf("failed to read account: %w", err)
	} else {
		self.account.Login = int64(number)
	}
	if value, err := leverage.Get(); err != nil {
		return fmt.Errorf("failed to read account leverage: %w", err)
	} else {
		self.account.Leverage = int64(value)
	}
	if margin, err := mode.Get(); err != nil {
		return fmt.Errorf("failed to read account margin mode: %w", err)
	} else {
		self.account.Hedging = types.EnumAccountMarginMode(margin) ==
			types.AccountMarginModeRetailHedging
	}
	if value, err := trade.Get(); err != nil {
		return fmt.Errorf("failed to read account trade mode: %w", err)
	} else if value >= 0 && int(value) < len(tradeModes) {
		self.account.Mode = tradeModes[value]
	}
	if text, err := server.Get(); err != nil {
		return fmt.Errorf("failed to read account server: %w", err)
	} else if text != self.account.Server {
		self.account.Server = strings.Clone(text)
	}
	if text, err := company.Get(); err != nil {
		return fmt.Errorf("failed to read account company: %w", err)
	} else if text != self.account.Company {
		self.account.Company = strings.Clone(text)
	}
	if text, err := currency.Get(); err != nil {
		return fmt.Errorf("failed to read account currency: %w", err)
	} else if text != self.account.Currency {
		self.account.Currency = strings.Clone(text)
	}
	if count, err = total.Get(); err != nil {
		return fmt.Errorf("failed to read number of symbols: %w", err)
	}
	names := make([]string, 0, min(max(int(count), 0), MaxSymbols))
	for offset := 0; offset < cap(names); offset += SymbolChunk {
		part := make([]proxy.SymbolNameResult, 0, min(SymbolChunk, cap(names)-offset))
		for index := range cap(part) {
			part = append(part, api.DeferSymbolName(types.Int(offset+index), true))
		}
		for _, name := range part {
			if text, err := name.Get(); err != nil {
				return fmt.Errorf("failed to read symbol names: %w", err)
			} else if text != "" {
				names = append(names, strings.Clone(text))
			}
		}
	}
	if self.source = self.account.Server; !slices.Equal(names, self.names) {
		if err = self.describe(names); err != nil {
			return err
		}
		self.names = names
	}
	return self.readDay()
}

func (self *liveHandler) describe(names []string) error {
	records := make([]SymbolRecord, len(names))
	for offset := 0; offset < len(names); offset += SymbolChunk {
		part := names[offset:min(offset+SymbolChunk, len(names))]
		digits := make([]proxy.SymbolInfoIntegerResult, len(part))
		doubles := make([]proxy.SymbolInfoDoubleResult, 2*len(part))
		texts := make([]proxy.SymbolInfoStringResult, 3*len(part))
		for index, name := range part {
			digits[index] = self.api.DeferSymbolInfoInteger(name, types.SymbolDigits)
			doubles[2*index] = self.api.DeferSymbolInfoDouble(name, types.SymbolPoint)
			doubles[2*index+1] = self.api.DeferSymbolInfoDouble(name,
				types.SymbolTradeContractSize)
			texts[3*index] = self.api.DeferSymbolInfoString(name, types.SymbolCurrencyBase)
			texts[3*index+1] = self.api.DeferSymbolInfoString(name, types.SymbolCurrencyProfit)
			texts[3*index+2] = self.api.DeferSymbolInfoString(name, types.SymbolDescription)
		}
		for index, name := range part {
			record := &records[offset+index]
			*record = SymbolRecord{Name: name, Provider: MetaTraderProvider, Data: quote.DataTicks}
			if old := slices.IndexFunc(self.records, func(other SymbolRecord) bool {
				return other.Name == name
			}); old >= 0 {
				*record = self.records[old]
			}
			var values [3]string
			var err error
			if value, err := digits[index].Get(); err != nil {
				return fmt.Errorf("failed to read digits of '%v': %w", name, err)
			} else {
				record.Digits = int(value)
			}
			if record.Point, err = readDouble(doubles[2*index]); err != nil {
				return fmt.Errorf("failed to read point of '%v': %w", name, err)
			} else if record.ContractSize, err = readDouble(doubles[2*index+1]); err != nil {
				return fmt.Errorf("failed to read contract size of '%v': %w", name, err)
			}
			for column := range 3 {
				if values[column], err = texts[3*index+column].Get(); err != nil {
					return fmt.Errorf("failed to read currencies of '%v': %w", name, err)
				}
			}
			record.Base, record.Profit = strings.Clone(values[0]), strings.Clone(values[1])
			record.Description = strings.Clone(values[2])
		}
	}
	self.records = records
	return nil
}

func (self *liveHandler) readDay() error {
	doubles := make([]proxy.SymbolInfoDoubleResult, 3*SymbolChunk)
	for offset := 0; offset < len(self.records); offset += SymbolChunk {
		part := self.records[offset:min(offset+SymbolChunk, len(self.records))]
		for index := range part {
			name := part[index].Name
			doubles[3*index] = self.api.DeferSymbolInfoDouble(name, types.SymbolSessionOpen)
			doubles[3*index+1] = self.api.DeferSymbolInfoDouble(name, types.SymbolBidhigh)
			doubles[3*index+2] = self.api.DeferSymbolInfoDouble(name, types.SymbolBidlow)
		}
		for index := range part {
			record := &part[index]
			var values [3]float64
			for column := range 3 {
				value, err := readDouble(doubles[3*index+column])
				if err != nil {
					return fmt.Errorf("failed to read day of '%v': %w", record.Name, err)
				}
				values[column] = value
			}
			if values[0] > 0 {
				record.Open = values[0]
			}
			if values[1] > 0 && values[2] > 0 {
				record.High, record.Low = values[1], values[2]
			}
			record.Source = self.source
		}
	}
	return nil
}

// NOTE: poll reads the last tick of every symbol: one exchange for SymbolChunk symbols.
func (self *liveHandler) poll() error {
	for offset := 0; offset < len(self.records); offset += SymbolChunk {
		part := self.records[offset:min(offset+SymbolChunk, len(self.records))]
		for index := range part {
			self.ticks[index] = self.api.DeferSymbolInfoTick(part[index].Name)
		}
		for index := range part {
			record := &part[index]
			if ok, err := self.ticks[index].Get(&self.tick); err != nil {
				return fmt.Errorf("failed to read tick of '%v': %w", record.Name, err)
			} else if !ok {
				continue
			}
			bid, ask, moment := float64(self.tick.Bid), float64(self.tick.Ask), int64(self.tick.TimeMsc)
			if moment == record.Time && bid == record.Bid && ask == record.Ask {
				continue
			}
			record.Bid, record.Ask, record.Time = bid, ask, moment
			if record.Ticks++; record.Open == 0 {
				record.Open = bid
			}
			if bid > 0 && (record.High == 0 || bid > record.High) {
				record.High = bid
			}
			if bid > 0 && (record.Low == 0 || bid < record.Low) {
				record.Low = bid
			}
			self.count, self.last = self.count+1, max(self.last, moment)
		}
	}
	return nil
}

func (self *liveHandler) readAccount() error {
	api := self.api
	balance, equity := api.DeferAccountInfoDouble(types.AccountBalance),
		api.DeferAccountInfoDouble(types.AccountEquity)
	profit, margin := api.DeferAccountInfoDouble(types.AccountProfit),
		api.DeferAccountInfoDouble(types.AccountMargin)
	free, level := api.DeferAccountInfoDouble(types.AccountMarginFree),
		api.DeferAccountInfoDouble(types.AccountMarginLevel)
	targets := [...]*float64{&self.account.Balance, &self.account.Equity, &self.account.Profit,
		&self.account.Margin, &self.account.Free, &self.account.Level}
	for index, result := range [...]proxy.AccountInfoDoubleResult{balance, equity, profit, margin,
		free, level} {
		value, err := result.Get()
		if err != nil {
			return fmt.Errorf("failed to read account: %w", err)
		}
		*targets[index] = float64(value)
	}
	return nil
}

// NOTE: answer serves the charts. A chart reads page by page, so after a request the event waits
// NOTE: a little for the next one instead of leaving it to the next event.
func (self *liveHandler) answer() error {
	for served := 0; served < HistoryPerEvent; served++ {
		var request *historyRequest
		select {
		case request = <-self.owner.requests:
		default:
			if served == 0 {
				return nil
			}
			timer := time.NewTimer(HistoryLinger)
			select {
			case request = <-self.owner.requests:
				timer.Stop()
			case <-timer.C:
				return nil
			}
		}
		request.answer <- self.copyTicks(request)
	}
	return nil
}

func (self *liveHandler) copyTicks(request *historyRequest) historyAnswer {
	count := self.api.CopyTicks(request.symbol, &self.buffer, types.Uint(types.CopyTicksAll),
		types.Ulong(request.from), types.Uint(request.count))
	if count < 0 {
		return historyAnswer{err: fmt.Errorf("failed to copy ticks of '%v' (error %v)",
			request.symbol, self.api.GetLastError())}
	}
	return historyAnswer{ticks: slices.Clone(self.buffer[:min(len(self.buffer), request.count)])}
}

func readDouble(result proxy.SymbolInfoDoubleResult) (float64, error) {
	value, err := result.Get()
	return float64(value), err
}

func since(started time.Time) time.Duration {
	return time.Since(started).Round(time.Millisecond)
}

func samePath(left, right string) bool {
	return left != "" && right != "" && strings.EqualFold(filepath.Clean(left),
		filepath.Clean(right))
}

func portFree(port int) bool {
	conn, err := net.ListenUDP("udp", &net.UDPAddr{Port: port})
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return !errors.Is(err, os.ErrNotExist)
}
