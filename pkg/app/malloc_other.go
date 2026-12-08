//go:build !linux || !cgo

package app

import "runtime/debug"

func ReleaseMemory() {
	debug.FreeOSMemory()
}
