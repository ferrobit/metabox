package gui

/*
#cgo LDFLAGS: -lole32 -luser32 -ladvapi32 -lshell32
#include <stdlib.h>
#include "gui.h"

const char *metabox_gui_error(void);
*/
import "C"

import (
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"unsafe"
)

const DefaultEngine = EngineNative

func init() {
	runtime.LockOSThread()
}

func Run(title, url string, geometry Geometry) (Geometry, error) {
	result, err := internalRun(title, url, geometry)
	if err != nil {
		return geometry, fmt.Errorf("gui.Run failed: %w", err)
	}
	return result, nil
}

func OpenBrowser(url string) error {
	if err := exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start(); err != nil {
		return fmt.Errorf("gui.OpenBrowser failed for '%v': %w", url, err)
	}
	return nil
}

func InstallDesktop() (bool, error) {
	return false, nil
}

func Restart() error {
	return errors.New("gui.Restart failed: restart is not supported on Windows")
}

func internalRun(title, url string, geometry Geometry) (Geometry, error) {
	if message := C.metabox_gui_open(); message != nil {
		return geometry, fmt.Errorf("failed to load WebView2: %v", C.GoString(message))
	}
	titleText, urlText := C.CString(title), C.CString(url)
	defer C.free(unsafe.Pointer(titleText))
	defer C.free(unsafe.Pointer(urlText))
	native := C.metabox_geometry{x: C.int(geometry.X), y: C.int(geometry.Y),
		width: C.int(geometry.Width), height: C.int(geometry.Height)}
	if geometry.Maximized {
		native.maximized = 1
	}
	if C.metabox_gui_run(titleText, urlText, nil, 0, &native) != 0 {
		return geometry, fmt.Errorf("failed to run window: %v", C.GoString(C.metabox_gui_error()))
	}
	return Geometry{X: int(native.x), Y: int(native.y), Width: int(native.width),
		Height: int(native.height), Maximized: native.maximized != 0}, nil
}
