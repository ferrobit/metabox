package main

import (
	"context"
	"fmt"
	"os"

	"orion.io/tools/metabox/pkg/app"
	"orion.io/tools/metabox/pkg/gui"
	"orion.io/tools/metabox/pkg/server"
)

func showWindow(ctx context.Context, engine, url string,
	geometry gui.Geometry) (gui.Geometry, error) {
	// NOTE: Windows always uses WebView2 of Edge, Electron is not shipped there.
	return showNative(url, geometry)
}

func showNative(url string, geometry gui.Geometry) (gui.Geometry, error) {
	result, err := gui.Run(WindowTitle, url, geometry)
	if err == nil {
		return result, nil
	}
	fmt.Fprintf(os.Stderr, "metabox: %v\n", err)
	server.Post(server.Message{Target: server.TargetPopup, Level: server.LevelError,
		Title: "WebView2 is not available", HTML: true, Details: err.Error(),
		Text: app.Name + " could not initialize WebView2 and opened in your web browser instead. " +
			"<b>Do not close this browser tab</b>: when it is closed, " + app.Name + " exits."})
	if err = gui.OpenBrowser(url); err != nil {
		return geometry, fmt.Errorf("failed to show browser window: %w", err)
	}
	// NOTE: Without WebView2 the browser shows the UI and its pings tell when the tab is closed.
	server.WaitIdle(server.PingStartTimeout, server.PingIdleTimeout)
	return geometry, nil
}
