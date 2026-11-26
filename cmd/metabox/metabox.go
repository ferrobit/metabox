package main

import (
	"fmt"
	"os"

	"orion.io/tools/metabox/pkg/server"
)

func main() {
	os.Exit(run())
}

func run() int {
	if err := server.Run(server.DefaultAddress); err != nil {
		fmt.Fprintf(os.Stderr, "metabox: %v\n", err)
		return 1
	}
	return 0
}
