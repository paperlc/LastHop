package main

import "errors"

// nativeWindow is a platform WebView window that hosts the local panel UI.
// Run blocks until the user closes the window; closing it ends the whole app.
type nativeWindow interface {
	Run() error
	Focus()
}

const (
	windowTitle  = "LastHop"
	windowWidth  = 1180
	windowHeight = 760
)

var errNoNativeWindow = errors.New("native window unavailable")
