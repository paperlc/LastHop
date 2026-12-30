//go:build darwin && cgo

package main

/*
#cgo darwin LDFLAGS: -framework Cocoa -framework WebKit
#cgo darwin CFLAGS: -fobjc-arc -fblocks

#include <stdlib.h>

int lasthop_darwin_run(const char *url, const char *title, int width, int height);
void lasthop_darwin_focus(void);
*/
import "C"

import (
	"unsafe"
)

type darwinWindow struct {
	link  string
	title string
}

func newNativeWindow(link, title string) (nativeWindow, error) {
	return &darwinWindow{link: link, title: title}, nil
}

func (w *darwinWindow) Run() error {
	url := C.CString(w.link)
	title := C.CString(w.title)
	defer C.free(unsafe.Pointer(url))
	defer C.free(unsafe.Pointer(title))
	C.lasthop_darwin_run(url, title, C.int(windowWidth), C.int(windowHeight))
	return nil
}

func (w *darwinWindow) Focus() {
	C.lasthop_darwin_focus()
}
