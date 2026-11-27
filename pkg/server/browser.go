package server

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"os/exec"
	"runtime"
)

func openBrowser(writer http.ResponseWriter, request *http.Request) {
	if address, err := localAddress(request); err != nil {
		writeJSON(writer, http.StatusForbidden, map[string]string{"error": err.Error()})
	} else if err = startBrowser(address); err != nil {
		writeJSON(writer, http.StatusInternalServerError, map[string]string{"error": err.Error()})
	} else {
		writer.WriteHeader(http.StatusNoContent)
	}
}

// NOTE: The address comes from the socket, not from the Host header: a page of another site
// must not be able to choose what the browser opens.
func localAddress(request *http.Request) (string, error) {
	if address, ok := request.Context().Value(http.LocalAddrContextKey).(*net.TCPAddr); !ok {
		return "", errors.New("unexpected <nil> local address")
	} else if !address.IP.IsLoopback() {
		return "", fmt.Errorf("address '%v' is not local", address)
	} else {
		return "http://" + address.String() + "/", nil
	}
}

func startBrowser(address string) error {
	if err := startCommand(browserCommand(address)); err != nil {
		return fmt.Errorf("failed to start browser for '%v': %w", address, err)
	}
	return nil
}

func startCommand(command *exec.Cmd) error {
	if err := command.Start(); err != nil {
		return fmt.Errorf("failed to start '%v': %w", command.Path, err)
	}
	go func() {
		_ = command.Wait()
	}()
	return nil
}

func folderCommand(path string) *exec.Cmd {
	if runtime.GOOS == "windows" {
		return exec.Command("explorer", path)
	} else if runtime.GOOS == "darwin" {
		return exec.Command("open", path)
	} else {
		return exec.Command("xdg-open", path)
	}
}

func browserCommand(address string) *exec.Cmd {
	if runtime.GOOS == "windows" {
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", address)
	} else if runtime.GOOS == "darwin" {
		return exec.Command("open", address)
	} else {
		return exec.Command("xdg-open", address)
	}
}
