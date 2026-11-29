package gui

import (
	"fmt"
	"strings"
)

const (
	EngineElectron = "electron"
	EngineNative   = "native"
)

func ParseEngine(name string) (string, error) {
	switch strings.ToLower(name) {
	case EngineElectron:
		return EngineElectron, nil
	case EngineNative, "webkit", "webview2":
		return EngineNative, nil
	default:
		return "", fmt.Errorf("gui.ParseEngine failed: unknown engine '%v' (electron or native)",
			name)
	}
}
