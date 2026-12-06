package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
	"orion.io/tools/metabox/pkg/market/providers/mt5/launcher"
)

// NOTE: MetaTrader holds the settings of the real MetaTrader 5 terminals: the UDP ports metabox
// NOTE: gives them one by one, the folders where the system import looks for terminal64.exe, the
// NOTE: symbol the connector expert is started on, its timer, the Wine program and the screen of
// NOTE: MetaEditor (auto: Xvfb only where there is no screen, real, virtual); WineDebug turns on
// NOTE: the debug output of Wine for MetaEditor and the terminal.
type MetaTrader struct {
	FirstPort int      `toml:"first_port" json:"firstPort"`
	LastPort  int      `toml:"last_port" json:"lastPort"`
	Paths     []string `toml:"paths" json:"paths"`
	Symbol    string   `toml:"symbol" json:"symbol"`
	Timer     int      `toml:"timer_ms" json:"timerMs"`
	Wine      string   `toml:"wine" json:"wine"`
	Screen    string   `toml:"screen" json:"screen"`
	WineDebug bool     `toml:"wine_debug" json:"wineDebug"`
}

const (
	MetaTraderName   = "metatrader.toml"
	DefaultFirstPort = 8900
	DefaultLastPort  = 8999
	DefaultSymbol    = "EURUSD"
	DefaultTimer     = 250
	MinPort          = 1024
	MaxPort          = 65535
	MinTimer         = 10
	MaxTimer         = 60000
	MaxPaths         = 64
	MaxPathLength    = 1024
	MaxSymbolLength  = 64
)

func DefaultMetaTrader() MetaTrader {
	return MetaTrader{FirstPort: DefaultFirstPort, LastPort: DefaultLastPort,
		Paths: launcher.DefaultPaths(), Symbol: DefaultSymbol, Timer: DefaultTimer,
		Wine: launcher.DefaultWine, Screen: launcher.ScreenAuto}
}

func LoadMetaTrader(directory string) (MetaTrader, error) {
	if directory == "" {
		return DefaultMetaTrader(), nil
	}
	path := filepath.Join(directory, MetaTraderName)
	result := DefaultMetaTrader()
	if _, err := toml.DecodeFile(path, &result); errors.Is(err, os.ErrNotExist) {
		return DefaultMetaTrader(), nil
	} else if err != nil {
		return MetaTrader{}, fmt.Errorf("config.LoadMetaTrader failed to read '%v': %w", path, err)
	} else if result, err = result.Normalize(); err != nil {
		return MetaTrader{}, fmt.Errorf("config.LoadMetaTrader failed to check '%v': %w", path,
			err)
	}
	return result, nil
}

func SaveMetaTrader(directory string, metatrader MetaTrader) error {
	normalized, err := metatrader.Normalize()
	if err != nil {
		return fmt.Errorf("config.SaveMetaTrader failed: %w", err)
	} else if directory == "" {
		return nil
	} else if err = writeToml(directory, MetaTraderName, normalized); err != nil {
		return fmt.Errorf("config.SaveMetaTrader failed: %w", err)
	}
	return nil
}

// NOTE: Normalize trims the paths and the symbol and drops empty and repeated paths.
func (self MetaTrader) Normalize() (MetaTrader, error) {
	result := self
	result.Symbol, result.Wine = strings.TrimSpace(self.Symbol), strings.TrimSpace(self.Wine)
	if result.Screen = strings.TrimSpace(self.Screen); result.Screen == "" {
		result.Screen = launcher.ScreenAuto
	}
	result.Paths = make([]string, 0, len(self.Paths))
	for _, path := range self.Paths {
		if path = strings.TrimSpace(path); path != "" && !slices.Contains(result.Paths, path) {
			result.Paths = append(result.Paths, path)
		}
	}
	if result.Wine == "" {
		result.Wine = launcher.DefaultWine
	}
	switch {
	case result.FirstPort < MinPort || result.FirstPort > MaxPort:
		return MetaTrader{}, fmt.Errorf("first port (%v) is out of range", result.FirstPort)
	case result.LastPort < result.FirstPort || result.LastPort > MaxPort:
		return MetaTrader{}, fmt.Errorf("last port (%v) is out of range", result.LastPort)
	case len(result.Paths) > MaxPaths:
		return MetaTrader{}, fmt.Errorf("too many search paths (%v)", len(result.Paths))
	case slices.ContainsFunc(result.Paths, func(path string) bool {
		return len(path) > MaxPathLength
	}):
		return MetaTrader{}, fmt.Errorf("search path is longer than %v bytes", MaxPathLength)
	case result.Symbol == "" || len(result.Symbol) > MaxSymbolLength ||
		strings.ContainsAny(result.Symbol, " \t\r\n=;"):
		return MetaTrader{}, fmt.Errorf("invalid start symbol '%v'", result.Symbol)
	case result.Timer != 0 && (result.Timer < MinTimer || result.Timer > MaxTimer):
		return MetaTrader{}, fmt.Errorf("timer (%v ms) is out of range", result.Timer)
	case len(result.Wine) > MaxPathLength:
		return MetaTrader{}, fmt.Errorf("wine program is longer than %v bytes", MaxPathLength)
	case !slices.Contains([]string{launcher.ScreenAuto, launcher.ScreenReal, launcher.ScreenVirtual},
		result.Screen):
		return MetaTrader{}, fmt.Errorf("invalid screen of MetaEditor '%v'", result.Screen)
	}
	return result, nil
}
