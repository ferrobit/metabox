package main

import (
	"os"
	"syscall"
)

const attachParentProcess = ^uintptr(0)

func init() {
	// NOTE: A GUI program has no console, so messages go to the console of the starting shell.
	attach := syscall.NewLazyDLL("kernel32.dll").NewProc("AttachConsole")
	if result, _, _ := attach.Call(attachParentProcess); result == 0 {
		return
	} else if console, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
		os.Stdout, os.Stderr = console, console
	}
}
