package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"

	"orion.io/tools/metabox/pkg/catalog"
	"orion.io/tools/metabox/pkg/config"
	"orion.io/tools/metabox/pkg/desk"
	"orion.io/tools/metabox/pkg/gui"
	"orion.io/tools/metabox/pkg/log"
	"orion.io/tools/metabox/pkg/market/import/symbols"
	"orion.io/tools/metabox/pkg/server"
)

const (
	ServerTimeout = 5 * time.Second
	WindowTitle   = "metabox"
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(arguments []string) int {
	flags := flag.NewFlagSet("metabox", flag.ContinueOnError)
	serve := flags.Bool("serve", false, "run only the web server without a desktop window")
	watchdog := flags.Bool("watchdog", false, "exit when the web page stops pinging the server")
	engine := flags.String("engine", gui.EngineElectron,
		"desktop window engine: electron, or native (WebKitGTK on Linux, WebView2 on Windows)")
	if err := flags.Parse(arguments); err != nil {
		return 2
	}
	window, err := gui.ParseEngine(*engine)
	if err != nil {
		fmt.Fprintf(os.Stderr, "metabox: %v\n", err)
		return 2
	}
	if !*serve {
		if changed, err := gui.InstallDesktop(); err != nil {
			fmt.Fprintf(os.Stderr, "metabox: %v\n", err)
		} else if changed {
			if err = gui.Restart(); err != nil {
				fmt.Fprintf(os.Stderr, "metabox: %v\n", err)
			}
		}
	}
	settings, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "metabox: %v\n", err)
		return 1
	}
	dictionary, err := symbols.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "metabox: %v\n", err)
		return 1
	}
	library := catalog.NewCatalog(settings.DataPath)
	defer library.Free()
	library.SetLog(log.NewLogger(os.Stderr, log.LevelInfo))
	library.SetDictionary(dictionary)
	if err = library.SetDatabase(settings.Directory, settings.Database); err != nil {
		fmt.Fprintf(os.Stderr, "metabox: %v\n", err)
		return 1
	}
	terminals, err := desk.NewManager(library, settings.Directory)
	if err != nil {
		fmt.Fprintf(os.Stderr, "metabox: %v\n", err)
		return 1
	}
	defer terminals.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if *watchdog {
		go func() {
			server.WaitIdle(server.PingStartTimeout, server.PingIdleTimeout)
			cancel()
		}()
	}
	if *serve {
		err = server.Serve(ctx, server.DefaultAddress, library, dictionary, terminals)
	} else {
		err = runWindow(ctx, window, library, dictionary, terminals)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "metabox: %v\n", err)
		return 1
	}
	return 0
}

func runWindow(ctx context.Context, engine string, library *catalog.Catalog,
	dictionary *symbols.Database, terminals *desk.Manager) error {
	failures := make(chan error, 1)
	go func() {
		failures <- server.Serve(ctx, server.DefaultAddress, library, dictionary, terminals)
	}()
	if err := waitServer(server.DefaultAddress, failures); err != nil {
		return fmt.Errorf("failed to start server '%v': %w", server.DefaultAddress, err)
	}
	closed := make(chan struct{})
	defer close(closed)
	go stopWindow(ctx, closed, failures, library, terminals)
	path, err := geometryPath()
	if err != nil {
		return fmt.Errorf("failed to find window settings: %w", err)
	}
	geometry, err := gui.LoadGeometry(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "metabox: %v\n", err)
	}
	url := "http://" + server.DefaultAddress + "/"
	if geometry, err = showWindow(ctx, engine, url, geometry); err != nil {
		return fmt.Errorf("failed to run window: %w", err)
	} else if err = gui.SaveGeometry(path, geometry); err != nil {
		return fmt.Errorf("failed to save window settings: %w", err)
	}
	return nil
}

func showWindow(ctx context.Context, engine, url string,
	geometry gui.Geometry) (gui.Geometry, error) {
	if engine != gui.EngineElectron {
		return showNative(url, geometry)
	}
	if electron, err := gui.FindElectron(); err != nil {
		fmt.Fprintf(os.Stderr, "metabox: %v, using the native window\n", err)
	} else if result, err := gui.RunElectron(ctx, electron, WindowTitle, url, geometry); err == nil {
		return result, nil
	} else if ctx.Err() != nil {
		return geometry, nil
	} else {
		fmt.Fprintf(os.Stderr, "metabox: %v, using the native window\n", err)
	}
	return showNative(url, geometry)
}

func waitServer(address string, failures chan error) error {
	deadline := time.Now().Add(ServerTimeout)
	for time.Now().Before(deadline) {
		select {
		case err := <-failures:
			if err == nil {
				return errors.New("server stopped")
			}
			return err
		default:
		}
		if connection, err := net.DialTimeout("tcp", address, 100*time.Millisecond); err == nil {
			return connection.Close()
		}
		time.Sleep(50 * time.Millisecond)
	}
	return fmt.Errorf("server did not answer in %v", ServerTimeout)
}

func geometryPath() (string, error) {
	directory, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("failed to find user config directory: %w", err)
	}
	return filepath.Join(directory, config.DirectoryName, gui.GeometryName), nil
}

func stopWindow(ctx context.Context, closed chan struct{}, failures chan error,
	library *catalog.Catalog, terminals *desk.Manager) {
	select {
	case <-closed:
		return
	case <-ctx.Done():
	}
	select {
	case <-closed:
		return
	default:
	}
	// NOTE: The window loop owns the main thread, so the watchdog ends the process itself.
	if err := <-failures; err != nil {
		fmt.Fprintf(os.Stderr, "metabox: %v\n", err)
	}
	terminals.Close()
	library.Free()
	os.Exit(0)
}
