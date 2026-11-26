//go:build linux && cgo

package gui

/*
#cgo LDFLAGS: -ldl
#include <stdlib.h>
#include "gui.h"
*/
import "C"

import (
	_ "embed"
	"errors"
	"fmt"
	"runtime"
	"unsafe"
)

//go:embed icon.png
var icon []byte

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

func internalRun(title, url string, geometry Geometry) (Geometry, error) {
	if message := C.metabox_gui_open(); message != nil {
		return geometry, fmt.Errorf("failed to load WebKitGTK: %v", C.GoString(message))
	}
	titleText, urlText := C.CString(title), C.CString(url)
	defer C.free(unsafe.Pointer(titleText))
	defer C.free(unsafe.Pointer(urlText))
	native := C.metabox_geometry{x: C.int(geometry.X), y: C.int(geometry.Y),
		width: C.int(geometry.Width), height: C.int(geometry.Height)}
	if geometry.Maximized {
		native.maximized = 1
	}
	iconData := C.CBytes(icon)
	defer C.free(iconData)
	if C.metabox_gui_run(titleText, urlText, iconData, C.ulong(len(icon)), &native) != 0 {
		return geometry, errors.New("failed to open display")
	}
	return Geometry{X: int(native.x), Y: int(native.y), Width: int(native.width),
		Height: int(native.height), Maximized: native.maximized != 0}, nil
}
