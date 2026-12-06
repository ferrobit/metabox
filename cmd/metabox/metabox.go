package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"time"

	"orion.io/tools/metabox/pkg/app"
	"orion.io/tools/metabox/pkg/catalog"
	"orion.io/tools/metabox/pkg/config"
	"orion.io/tools/metabox/pkg/desk"
	"orion.io/tools/metabox/pkg/gui"
	"orion.io/tools/metabox/pkg/log"
	"orion.io/tools/metabox/pkg/market/import/symbols"
	"orion.io/tools/metabox/pkg/robots"
	"orion.io/tools/metabox/pkg/server"
)

const (
	ServerTimeout = 5 * time.Second
	WindowTitle   = app.Name
)

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(arguments []string) int {
	flags := flag.NewFlagSet("metabox", flag.ContinueOnError)
	serve := flags.Bool("serve", false, "run only the web server without a desktop window")
	watchdog := flags.Bool("watchdog", false, "exit when the web page stops pinging the server")
	engine := flags.String("engine", gui.DefaultEngine,
		"desktop window engine on Linux: electron or native (WebKitGTK); Windows uses WebView2")
	address := flags.String("address", server.DefaultAddress,
		"address of the web server, for --serve (a second server next to a running "+
			app.Name+")")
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
	logFile := openLogFile(settings.Directory)
	defer func() { _ = logFile.Close() }()
	logger := log.NewLogger(io.MultiWriter(os.Stderr, logFile), log.LevelInfo)
	logger.Info("%v %v started, log file '%v'", app.Name, server.Version, logFile.Path())
	dictionary, err := symbols.Load()
	if err != nil {
		logger.Error("metabox: %v", err)
		return 1
	}
	library := catalog.NewCatalog(settings.DataPath)
	defer library.Free()
	library.SetLog(logger)
	library.SetDictionary(dictionary)
	if err = library.SetDatabase(settings.Directory, settings.Database); err != nil {
		logger.Error("metabox: %v", err)
		return 1
	}
	robots.SetSchemeFolder(server.SchemeFolder(settings.Directory))
	terminals, err := desk.NewManager(library, settings.Directory)
	if err != nil {
		logger.Error("metabox: %v", err)
		return 1
	}
	terminals.SetLog(logger)
	defer closeTerminals(terminals)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if *watchdog {
		go func() {
			server.WaitIdle(server.PingStartTimeout, server.PingIdleTimeout)
			cancel()
		}()
	}
	if *serve {
		err = server.Serve(ctx, *address, library, dictionary, terminals)
	} else {
		err = runWindow(ctx, window, library, dictionary, terminals)
	}
	if err != nil {
		logger.Error("metabox: %v", err)
		return 1
	}
	return 0
}

// NOTE: openLogFile opens the log file of the settings; a log file that cannot be opened is told on
// NOTE: the standard error and metabox goes on without it.
func openLogFile(directory string) *log.File {
	result := log.NewFile()
	settings, err := config.LoadLogFile(directory)
	if err != nil {
		fmt.Fprintf(os.Stderr, "metabox: %v\n", err)
	}
	if settings.Enabled {
		if err = result.Open(settings.File()); err != nil {
			fmt.Fprintf(os.Stderr, "metabox: %v\n", err)
		}
	}
	server.SetLogFile(directory, result, settings)
	return result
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
	closeTerminals(terminals)
	library.Free()
	os.Exit(0)
}

func closeTerminals(terminals *desk.Manager) {
	if err := terminals.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "metabox: %v\n", err)
	}
}
