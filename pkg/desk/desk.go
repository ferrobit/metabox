package desk

import (
	"errors"
	"fmt"
	"net/netip"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"orion.io/tools/metabox/pkg/catalog"
	"orion.io/tools/metabox/pkg/defaults"
	"orion.io/tools/metabox/pkg/market/quote"
	"orion.io/tools/metabox/pkg/robots"
)

type State string

// NOTE: Library is the part of the data catalog an emulated terminal reads test data from.
type Library interface {
	Providers(kind string) ([]catalog.Provider, error)
	SymbolInfo(kind, provider, symbol string) (catalog.SymbolInfo, error)
	ReadQuotes(kind, provider, symbol string, from uint64, target []quote.Tick) (int, error)
	ReadRates(kind, provider, symbol string, from uint64, target []quote.MqlRate) (int, error)
}

type Kind struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// NOTE: Source names the test data a terminal may show: a provider and its symbols.
// NOTE: An empty list of symbols means every symbol of the provider.
type Source struct {
	Provider string   `json:"provider" toml:"provider"`
	Symbols  []string `json:"symbols" toml:"symbols"`
}

type Robot struct {
	ID        string             `json:"id" toml:"id"`
	Program   string             `json:"program" toml:"program"`
	Symbol    string             `json:"symbol" toml:"symbol"`
	Timeframe string             `json:"timeframe" toml:"timeframe"`
	Magic     uint64             `json:"magic" toml:"magic"`
	Inputs    map[string]float64 `json:"inputs" toml:"inputs"`
	Stopped   bool               `json:"stopped" toml:"stopped"`
}

// NOTE: Speed is the number of model seconds played in one real second, SpeedMax plays
// NOTE: the data as fast as possible. From is the first day of the replay (YYYY-MM-DD), Start
// NOTE: is its first moment in milliseconds and wins over From when it is set. A demo terminal
// NOTE: makes its ticks from Origin (milliseconds) on and plays them by the clock from Start.
// NOTE: A MetaTrader terminal has the path of its terminal64.exe, or the address of a terminal
// NOTE: elsewhere (an IP, or IP:port of the expert), the UDP port of metabox for its connector and
// NOTE: the symbol of the chart the connector starts on.
type Settings struct {
	ID       string   `json:"id" toml:"id"`
	Kind     string   `json:"kind" toml:"kind"`
	Name     string   `json:"name" toml:"name"`
	Sources  []Source `json:"sources" toml:"source"`
	Balance  float64  `json:"balance" toml:"balance"`
	Currency string   `json:"currency" toml:"currency"`
	Leverage int64    `json:"leverage" toml:"leverage"`
	Hedging  bool     `json:"hedging" toml:"hedging"`
	Speed    float64  `json:"speed" toml:"speed"`
	From     string   `json:"from" toml:"from"`
	Start    int64    `json:"start" toml:"start"`
	Origin   int64    `json:"origin" toml:"origin"`
	Paused   bool     `json:"paused" toml:"paused"`
	Breaks   []int64  `json:"breaks" toml:"breaks"`
	Robots   []Robot  `json:"robots" toml:"robot"`
	Path     string   `json:"path" toml:"path,omitempty"`
	Address  string   `json:"address" toml:"address,omitempty"`
	Port     int      `json:"port" toml:"port,omitempty"`
	Symbol   string   `json:"symbol" toml:"symbol,omitempty"`
}

// NOTE: EmulatorDefaults are the values of a new terminal emulator (emulator of defaults.json):
// NOTE: Speed -1 is as fast as possible, Spread is the spread in points of a bar without one.
type EmulatorDefaults struct {
	Balance  float64 `json:"balance"`
	Currency string  `json:"currency"`
	Leverage int64   `json:"leverage"`
	Hedging  bool    `json:"hedging"`
	Speed    float64 `json:"speed"`
	Spread   float64 `json:"spread"`
}

type Account struct {
	Balance  float64 `json:"balance"`
	Equity   float64 `json:"equity"`
	Profit   float64 `json:"profit"`
	Margin   float64 `json:"margin"`
	Free     float64 `json:"free"`
	Level    float64 `json:"level"`
	Currency string  `json:"currency"`
	Leverage int64   `json:"leverage"`
	Hedging  bool    `json:"hedging"`
	Login    int64   `json:"login,omitempty"`
	Server   string  `json:"server,omitempty"`
	Company  string  `json:"company,omitempty"`
	Mode     string  `json:"mode,omitempty"`
}

type SymbolRecord struct {
	Name         string     `json:"name"`
	Provider     string     `json:"provider"`
	Source       string     `json:"source"`
	Data         quote.Data `json:"data"`
	Timeframe    string     `json:"timeframe"`
	Digits       int        `json:"digits"`
	Point        float64    `json:"point"`
	ContractSize float64    `json:"contractSize"`
	Base         string     `json:"base"`
	Profit       string     `json:"profit"`
	Bid          float64    `json:"bid"`
	Ask          float64    `json:"ask"`
	Open         float64    `json:"open"`
	High         float64    `json:"high"`
	Low          float64    `json:"low"`
	Time         int64      `json:"time"`
	Ticks        uint64     `json:"ticks"`
	Finished     bool       `json:"finished"`
	Description  string     `json:"description,omitempty"`
}

type PositionRecord struct {
	Ticket  uint64  `json:"ticket"`
	Symbol  string  `json:"symbol"`
	Side    string  `json:"side"`
	Volume  float64 `json:"volume"`
	Price   float64 `json:"price"`
	Stop    float64 `json:"stop"`
	Take    float64 `json:"take"`
	Current float64 `json:"current"`
	Profit  float64 `json:"profit"`
	Swap    float64 `json:"swap"`
	Time    int64   `json:"time"`
	Magic   uint64  `json:"magic"`
	Robot   string  `json:"robot"`
	Comment string  `json:"comment"`
}

type OrderRecord struct {
	Ticket  uint64  `json:"ticket"`
	Symbol  string  `json:"symbol"`
	Side    string  `json:"side"`
	Type    string  `json:"type"`
	Volume  float64 `json:"volume"`
	Price   float64 `json:"price"`
	Stop    float64 `json:"stop"`
	Take    float64 `json:"take"`
	Time    int64   `json:"time"`
	Magic   uint64  `json:"magic"`
	Robot   string  `json:"robot"`
	Comment string  `json:"comment"`
}

type DealRecord struct {
	Ticket     uint64  `json:"ticket"`
	Order      uint64  `json:"order"`
	Position   uint64  `json:"position"`
	Symbol     string  `json:"symbol"`
	Side       string  `json:"side"`
	Entry      string  `json:"entry"`
	Volume     float64 `json:"volume"`
	Price      float64 `json:"price"`
	Profit     float64 `json:"profit"`
	Swap       float64 `json:"swap"`
	Commission float64 `json:"commission"`
	Time       int64   `json:"time"`
	Magic      uint64  `json:"magic"`
	Robot      string  `json:"robot"`
	Comment    string  `json:"comment"`
}

type RobotRecord struct {
	Robot
	Name     string        `json:"name"`
	State    State         `json:"state"`
	Error    string        `json:"error"`
	Wait     string        `json:"wait"`
	Started  int64         `json:"started"`
	First    int64         `json:"first"`
	Trades   int           `json:"trades"`
	Wins     int           `json:"wins"`
	Profit   float64       `json:"profit"`
	Drawdown float64       `json:"drawdown"`
	Curve    []float64     `json:"curve"`
	Plots    []robots.Plot `json:"plots"`
}

// NOTE: AccountPoint is a sample of the account taken while the test data plays.
type AccountPoint struct {
	Time    int64   `json:"time"`
	Balance float64 `json:"balance"`
	Equity  float64 `json:"equity"`
}

type JournalRecord struct {
	ID     uint64 `json:"id"`
	Time   int64  `json:"time"`
	Source string `json:"source"`
	Robot  string `json:"robot"`
	Level  string `json:"level"`
	Text   string `json:"text"`
}

type Snapshot struct {
	Settings
	State     State            `json:"state"`
	Error     string           `json:"error"`
	Halt      string           `json:"halt"`
	Break     int64            `json:"break"`
	Time      int64            `json:"time"`
	Ticks     uint64           `json:"ticks"`
	Account   Account          `json:"account"`
	Symbols   []SymbolRecord   `json:"symbols"`
	Positions []PositionRecord `json:"positions"`
	Orders    []OrderRecord    `json:"orders"`
	Deals     []DealRecord     `json:"deals"`
	Instances []RobotRecord    `json:"instances"`
	Journal   []JournalRecord  `json:"journal"`
	History   []AccountPoint   `json:"history"`
	Resume    uint64           `json:"resume"`
	Note      string           `json:"note,omitempty"`
	Remote    string           `json:"remote,omitempty"`
	Monitor   *Monitor         `json:"monitor,omitempty"`
}

type TradeRequest struct {
	Action  string  `json:"action" toml:"action"`
	Symbol  string  `json:"symbol" toml:"symbol"`
	Side    string  `json:"side" toml:"side"`
	Type    string  `json:"type" toml:"type"`
	Volume  float64 `json:"volume" toml:"volume"`
	Price   float64 `json:"price" toml:"price"`
	Stop    float64 `json:"stop" toml:"stop"`
	Take    float64 `json:"take" toml:"take"`
	Ticket  uint64  `json:"ticket" toml:"ticket"`
	Comment string  `json:"comment" toml:"comment"`
}

// NOTE: Event is an action taken on a terminal after Ticks ticks of its replay: a robot attached,
// NOTE: removed, started or stopped, or a manual trade request.
type Event struct {
	Ticks  uint64        `toml:"ticks"`
	Action string        `toml:"action"`
	ID     string        `toml:"id,omitempty"`
	Robot  *Robot        `toml:"robot"`
	Trade  *TradeRequest `toml:"trade"`
}

// NOTE: Replay is the saved state of a terminal. The replay of test data is exact, so the number
// NOTE: of played ticks and the events in their order bring back the account, the deals and the
// NOTE: robots after a restart of metabox.
type Replay struct {
	ID     string  `toml:"id"`
	Ticks  uint64  `toml:"ticks"`
	Events []Event `toml:"event"`
}

type TradeResult struct {
	Retcode uint32  `json:"retcode"`
	Comment string  `json:"comment"`
	Order   uint64  `json:"order"`
	Deal    uint64  `json:"deal"`
	Price   float64 `json:"price"`
	Volume  float64 `json:"volume"`
}

const (
	StateRunning    State = "running"
	StatePaused     State = "paused"
	StateFinished   State = "finished"
	StateStopped    State = "stopped"
	StateError      State = "error"
	StateRestoring  State = "restoring"
	StateConnecting State = "connecting"
)

const (
	EventAttach = "attach"
	EventRemove = "remove"
	EventStart  = "start"
	EventStop   = "stop"
	EventTrade  = "trade"
	EventInputs = "inputs"
)

const (
	KindEmulator   = "emulator"
	KindDemo       = "demo"
	KindMetaTrader = "mt5"
	SpeedMax       = -1
	MaxSpeed       = 1e9
	MaxLeverage    = 10000
	MaxSymbols     = 256
	MaxRobots      = 64
	MaxBreaks      = 256
	MaxStep        = 100000
	MaxNameLength  = 64
	MaxPort        = 65535
	DateLayout     = "2006-01-02"
)

const (
	ActionOpen   = "open"
	ActionClose  = "close"
	ActionModify = "modify"
	ActionCancel = "cancel"
	SideBuy      = "buy"
	SideSell     = "sell"
	TypeMarket   = "market"
	TypeLimit    = "limit"
	TypeStop     = "stop"
)

var (
	ErrInvalid  = errors.New("invalid terminal request")
	ErrNotFound = errors.New("does not exist")
	ErrRejected = errors.New("trade request rejected")
)

var kinds = []Kind{{ID: KindEmulator, Name: "Terminal emulator",
	Description: "A virtual MetaTrader 5 trade server inside metabox. It replays the chosen " +
		"test data as live quotes and executes orders of robots and manual trades."},
	{ID: KindDemo, Name: "Demo terminal",
		Description: "A virtual MetaTrader 5 trade server inside metabox that makes its own " +
			"ticks by the clock: generated quotes of currencies, metals and indices. It executes " +
			"orders of robots and manual trades."},
	{ID: KindMetaTrader, Name: "MetaTrader 5 terminal",
		Description: "A real MetaTrader 5 terminal with the connector expert of metabox on a " +
			"chart. The expert talks to metabox over UDP: the symbols of the Market Watch, their " +
			"ticks and the history of ticks for the charts."}}

func DefaultEmulator() EmulatorDefaults {
	var result EmulatorDefaults
	if err := defaults.Decode(&result, "emulator"); err == nil {
		return result
	}
	return EmulatorDefaults{}
}

func Kinds() []Kind {
	return slices.Clone(kinds)
}

func normalizeSettings(settings Settings) (Settings, error) {
	result := settings
	if result.Name = strings.TrimSpace(result.Name); result.Name == "" {
		return Settings{}, fmt.Errorf("%w: terminal has no name", ErrInvalid)
	} else if len(result.Name) > MaxNameLength {
		return Settings{}, fmt.Errorf("%w: terminal name is longer than %v bytes", ErrInvalid,
			MaxNameLength)
	}
	if result.Kind == "" {
		result.Kind = KindEmulator
	} else if result.Kind == KindMetaTrader {
		return normalizeMetaTrader(result)
	}
	fallback := DefaultEmulator()
	if result.Balance == 0 {
		result.Balance = fallback.Balance
	}
	if result.Currency = strings.ToUpper(strings.TrimSpace(result.Currency)); result.Currency == "" {
		result.Currency = fallback.Currency
	}
	if result.Leverage == 0 {
		result.Leverage = fallback.Leverage
	}
	if result.Speed == 0 {
		result.Speed = fallback.Speed
	}
	if result.Kind == KindDemo {
		if result.Speed = 1; result.Start == 0 {
			result.Start = time.Now().UnixMilli()
		}
		if result.Origin == 0 {
			result.Origin = max(result.Start-DemoHistory, 0)
		}
		if len(result.Sources) == 0 {
			result.Sources = []Source{{Provider: DemoProvider}}
		}
	} else {
		result.Origin = 0
	}
	if result.Kind != KindEmulator && result.Kind != KindDemo {
		return Settings{}, fmt.Errorf("%w: unknown terminal kind '%v'", ErrInvalid, result.Kind)
	} else if result.Origin < 0 || result.Origin > result.Start {
		return Settings{}, fmt.Errorf("%w: invalid origin time (%v)", ErrInvalid, result.Origin)
	} else if result.Balance < 0 || result.Balance > 1e12 || result.Balance != result.Balance {
		return Settings{}, fmt.Errorf("%w: invalid balance (%v)", ErrInvalid, result.Balance)
	} else if result.Leverage < 1 || result.Leverage > MaxLeverage {
		return Settings{}, fmt.Errorf("%w: invalid leverage (%v)", ErrInvalid, result.Leverage)
	} else if len(result.Currency) != 3 {
		return Settings{}, fmt.Errorf("%w: invalid currency '%v'", ErrInvalid, result.Currency)
	} else if result.Speed != SpeedMax && (result.Speed < 0 || result.Speed > MaxSpeed ||
		result.Speed != result.Speed) {
		return Settings{}, fmt.Errorf("%w: invalid speed (%v)", ErrInvalid, result.Speed)
	} else if _, err := parseFrom(result.From); err != nil {
		return Settings{}, err
	} else if result.Start < 0 {
		return Settings{}, fmt.Errorf("%w: invalid start time (%v)", ErrInvalid, result.Start)
	} else if len(result.Sources) == 0 {
		return Settings{}, fmt.Errorf("%w: terminal has no test data sources", ErrInvalid)
	} else if len(result.Robots) > MaxRobots {
		return Settings{}, fmt.Errorf("%w: too many robots (%v)", ErrInvalid, len(result.Robots))
	}
	var err error
	if result.Breaks, err = normalizeBreaks(settings.Breaks); err != nil {
		return Settings{}, err
	}
	sources := result.Sources
	result.Sources = make([]Source, 0, len(sources))
	for _, source := range sources {
		provider, err := catalog.NormalizeName(source.Provider)
		if err != nil {
			return Settings{}, fmt.Errorf("%w: invalid provider '%v'", ErrInvalid, source.Provider)
		} else if result.Kind == KindDemo && provider != DemoProvider {
			return Settings{}, fmt.Errorf("%w: demo terminal has no provider '%v'", ErrInvalid,
				provider)
		} else if slices.ContainsFunc(result.Sources, func(other Source) bool {
			return other.Provider == provider
		}) {
			return Settings{}, fmt.Errorf("%w: provider '%v' is listed twice", ErrInvalid, provider)
		}
		symbols := make([]string, 0, len(source.Symbols))
		for _, symbol := range source.Symbols {
			if name, err := catalog.NormalizeSymbol(symbol); err != nil {
				return Settings{}, fmt.Errorf("%w: invalid symbol '%v'", ErrInvalid, symbol)
			} else if !slices.Contains(symbols, name) {
				symbols = append(symbols, name)
			}
		}
		result.Sources = append(result.Sources, Source{Provider: provider, Symbols: symbols})
	}
	result.Robots = make([]Robot, 0, len(settings.Robots))
	for _, robot := range settings.Robots {
		robot.Inputs = cloneInputs(robot.Inputs)
		result.Robots = append(result.Robots, robot)
	}
	return result, nil
}

// NOTE: A MetaTrader terminal keeps only its own fields: the account and the symbols are those of
// NOTE: the terminal itself.
func normalizeMetaTrader(settings Settings) (Settings, error) {
	result := Settings{ID: settings.ID, Kind: settings.Kind, Name: settings.Name,
		Sources: []Source{}, Robots: []Robot{}, Paused: settings.Paused,
		Path: strings.TrimSpace(settings.Path), Address: strings.TrimSpace(settings.Address),
		Port: settings.Port, Symbol: strings.TrimSpace(settings.Symbol)}
	if result.Path != "" && !filepath.IsAbs(result.Path) {
		return Settings{}, fmt.Errorf("%w: terminal path '%v' is not absolute", ErrInvalid,
			result.Path)
	} else if result.Port < 0 || result.Port > MaxPort {
		return Settings{}, fmt.Errorf("%w: invalid port (%v)", ErrInvalid, result.Port)
	} else if len(result.Symbol) > MaxNameLength || strings.ContainsAny(result.Symbol, " =;") {
		return Settings{}, fmt.Errorf("%w: invalid symbol '%v'", ErrInvalid, result.Symbol)
	} else if len(settings.Robots) != 0 {
		return Settings{}, fmt.Errorf("%w: robots do not run on a MetaTrader terminal yet",
			ErrInvalid)
	}
	if result.Address == "" {
		return result, nil
	} else if address, err := netip.ParseAddr(result.Address); err == nil {
		result.Address = address.Unmap().String()
	} else if address, err := netip.ParseAddrPort(result.Address); err == nil {
		result.Address = netip.AddrPortFrom(address.Addr().Unmap(), address.Port()).String()
	} else {
		return Settings{}, fmt.Errorf("%w: invalid address '%v'", ErrInvalid, result.Address)
	}
	return result, nil
}

// NOTE: normalizeBreaks puts the breakpoints (moments in milliseconds) in the order of time and
// NOTE: drops the repeated ones.
func normalizeBreaks(breaks []int64) ([]int64, error) {
	if len(breaks) == 0 {
		return nil, nil
	}
	result := slices.Clone(breaks)
	slices.Sort(result)
	if result = slices.Compact(result); result[0] <= 0 {
		return nil, fmt.Errorf("%w: invalid breakpoint time (%v)", ErrInvalid, result[0])
	} else if len(result) > MaxBreaks {
		return nil, fmt.Errorf("%w: too many breakpoints (%v)", ErrInvalid, len(result))
	}
	return result, nil
}

func parseFrom(text string) (int64, error) {
	if text == "" {
		return 0, nil
	} else if day, err := time.Parse(DateLayout, text); err != nil || day.Unix() < 0 {
		return 0, fmt.Errorf("%w: invalid start day '%v'", ErrInvalid, text)
	} else {
		return day.Unix(), nil
	}
}

func cloneInputs(inputs map[string]float64) map[string]float64 {
	result := make(map[string]float64, len(inputs))
	for key, value := range inputs {
		result[key] = value
	}
	return result
}

func cloneSettings(settings Settings) Settings {
	result := settings
	result.Breaks = slices.Clone(settings.Breaks)
	result.Sources = make([]Source, len(settings.Sources))
	for index, source := range settings.Sources {
		result.Sources[index] = Source{Provider: source.Provider, Symbols: slices.Clone(source.Symbols)}
	}
	result.Robots = make([]Robot, len(settings.Robots))
	for index, robot := range settings.Robots {
		result.Robots[index] = robot
		result.Robots[index].Inputs = cloneInputs(robot.Inputs)
	}
	return result
}

func cloneEvents(events []Event) []Event {
	result := make([]Event, len(events))
	for index, event := range events {
		result[index] = event
		if event.Robot != nil {
			robot := *event.Robot
			robot.Inputs = cloneInputs(robot.Inputs)
			result[index].Robot = &robot
		}
		if event.Trade != nil {
			trade := *event.Trade
			result[index].Trade = &trade
		}
	}
	return result
}
