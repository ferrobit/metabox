package main

import (
	"fmt"
	"os"

	"orion.io/tools/metabox/pkg/catalog"
	"orion.io/tools/metabox/pkg/config"
	"orion.io/tools/metabox/pkg/server"
)

func main() {
	os.Exit(run())
}

func run() int {
	settings, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "metabox: %v\n", err)
		return 1
	}
	library := catalog.NewCatalog(settings.DataPath)
	defer library.Free()
	if err = server.Run(server.DefaultAddress, library); err != nil {
		fmt.Fprintf(os.Stderr, "metabox: %v\n", err)
		return 1
	}
	return 0
}
