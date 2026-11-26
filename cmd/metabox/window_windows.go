package main

import (
	"fmt"

	"orion.io/tools/metabox/pkg/gui"
	"orion.io/tools/metabox/pkg/server"
)

func showWindow(url string, geometry gui.Geometry) (gui.Geometry, error) {
	if err := gui.OpenBrowser(url); err != nil {
		return geometry, fmt.Errorf("failed to show browser window: %w", err)
	}
	// NOTE: The page pings the server every second, so silence means the browser tab is closed.
	server.WaitIdle(server.PingStartTimeout, server.PingIdleTimeout)
	return geometry, nil
}
