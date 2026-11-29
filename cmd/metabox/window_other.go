//go:build !windows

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
	if engine != gui.EngineElectron {
		return showNative(url, geometry)
	}
	if electron, err := gui.FindElectron(); err != nil {
		fmt.Fprintf(os.Stderr, "metabox: %v, using the native window\n", err)
		server.Post(server.Message{Target: server.TargetPopup, Level: server.LevelWarning,
			Title: "Electron is not installed", HTML: true, Details: err.Error(),
			Text: app.Name + " opened in the WebKitGTK window. Charts run much faster in Electron: " +
				"install it with the package manager (<code>sudo pacman -S electron</code> on " +
				"Arch and Manjaro, <code>sudo npm install -g electron</code> elsewhere) and " +
				"restart " + app.Name + ". Another Electron binary is chosen with the variable " +
				"<code>" + gui.ElectronVariable + "</code>."})
	} else if result, err := gui.RunElectron(ctx, electron, WindowTitle, url, geometry); err == nil {
		return result, nil
	} else if ctx.Err() != nil {
		return geometry, nil
	} else {
		fmt.Fprintf(os.Stderr, "metabox: %v, using the native window\n", err)
		server.Post(server.Message{Target: server.TargetPopup, Level: server.LevelWarning,
			Title: "Electron failed to start", Details: err.Error(),
			Text: app.Name + " opened in the WebKitGTK window instead of Electron '" + electron +
				"'. Its output is in ~/.cache/metabox/electron/electron.log."})
	}
	return showNative(url, geometry)
}

func showNative(url string, geometry gui.Geometry) (gui.Geometry, error) {
	result, err := gui.Run(WindowTitle, url, geometry)
	if err != nil {
		return geometry, fmt.Errorf("failed to show window: %w", err)
	}
	return result, nil
}
