package app

import "runtime/debug"

// NOTE: Go gives the pages of the heap back to the system after a garbage collection, a few at a
// time: a job that has read or packed much memory gives it back at once when it ends.
func ReleaseMemory() {
	debug.FreeOSMemory()
}
