package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"orion.io/tools/metabox/pkg/defaults"
)

const targetPath = "pkg/gui/web"

func main() {
	root := flag.String("root", ".", "project root")
	flag.Parse()
	if err := run(*root); err != nil {
		fmt.Fprintf(os.Stderr, "defaultsgen failed: %v\n", err)
		os.Exit(1)
	}
}

// NOTE: An unchanged file is not written again, so that its time stays.
func run(root string) error {
	path := filepath.Join(root, targetPath, defaults.ScriptName)
	script := defaults.Script()
	if current, err := os.ReadFile(path); err == nil && bytes.Equal(current, script) {
		return nil
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("failed to read '%v': %w", path, err)
	} else if err = os.WriteFile(path, script, 0o644); err != nil {
		return fmt.Errorf("failed to write '%v': %w", path, err)
	}
	return nil
}
