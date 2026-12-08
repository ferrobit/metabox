//go:build linux && cgo

package app

/*
#include <malloc.h>

// NOTE: glibc gives every thread its own arena, up to 8 per core, and after the first big free it
// raises the trim threshold to 64 MiB, the size of an arena heap: each arena then keeps up to
// 64 MiB for good (10 GiB with 160 arenas). The C codecs of the databases free all they take, so
// a few arenas, a fixed mmap threshold and a 16 MiB trim threshold keep their buffers for reuse
// and give the rest back. The constructor runs before the threads of the program start.
__attribute__((constructor)) static void app_limit_malloc(void) {
#ifdef __GLIBC__
	mallopt(M_ARENA_MAX, 4);
	mallopt(M_MMAP_THRESHOLD, 32 << 20);
	mallopt(M_TRIM_THRESHOLD, 16 << 20);
#endif
}

static void app_trim_malloc(void) {
#ifdef __GLIBC__
	malloc_trim(0);
#endif
}
*/
import "C"

import "runtime/debug"

// NOTE: Free chunks between used ones stay in the arenas until a trim: a job that has packed many
// pages at once gives them back when it ends.
func ReleaseMemory() {
	debug.FreeOSMemory()
	C.app_trim_malloc()
}
