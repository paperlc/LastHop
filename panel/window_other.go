//go:build !darwin && !windows && !linux

package main

func newNativeWindow(link, title string) (nativeWindow, error) {
	return nil, errNoNativeWindow
}
