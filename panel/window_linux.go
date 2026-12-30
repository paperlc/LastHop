//go:build linux && cgo

package main

/*
#cgo linux LDFLAGS: -ldl
#include <stdlib.h>
#include "window_linux.h"
*/
import "C"

import (
	"errors"
	"os"
	"path/filepath"
	"unsafe"
)

type linuxWindow struct{}

func linuxIconPath() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	path := filepath.Join(dir, "lasthop", "icon.png")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return ""
	}
	if err := os.WriteFile(path, iconPNG, 0o600); err != nil {
		return ""
	}
	return path
}

func newNativeWindow(link, title string) (nativeWindow, error) {
	curl := C.CString(link)
	ctitle := C.CString(title)
	cicon := C.CString(linuxIconPath())
	defer C.free(unsafe.Pointer(curl))
	defer C.free(unsafe.Pointer(ctitle))
	defer C.free(unsafe.Pointer(cicon))
	if C.lasthop_linux_open(curl, ctitle, cicon, C.int(windowWidth), C.int(windowHeight)) != 0 {
		return nil, errors.New("GTK/WebKitGTK window unavailable")
	}
	return &linuxWindow{}, nil
}

func (w *linuxWindow) Run() error {
	C.lasthop_linux_run()
	return nil
}

func (w *linuxWindow) Focus() {
	C.lasthop_linux_focus()
}
