//go:build darwin && !cgo

package main

func newNativeWindow(link, title string) (nativeWindow, error) {
	return nil, errNoNativeWindow
}
