//go:build windows

package main

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"

	"github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
)

var (
	user32                  = syscall.NewLazyDLL("user32.dll")
	procAllowSetForeground  = user32.NewProc("AllowSetForegroundWindow")
	procShowWindow          = user32.NewProc("ShowWindow")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	procBringWindowToTop    = user32.NewProc("BringWindowToTop")
	procIsIconic            = user32.NewProc("IsIconic")
)

type windowsWindow struct {
	webview2.WebView
	hwnd uintptr
}

func newNativeWindow(link, title string) (nativeWindow, error) {
	version, err := webviewloader.GetInstalledVersion()
	if err != nil || version == "" {
		return nil, errors.New("WebView2 runtime not installed")
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		dir, err = os.UserConfigDir()
	}
	if err != nil {
		dir = os.TempDir()
	}
	dataPath := filepath.Join(dir, "lasthop", "webview2")
	_ = os.MkdirAll(dataPath, 0o700)
	wv := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		DataPath:  dataPath,
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  title,
			Width:  uint(windowWidth),
			Height: uint(windowHeight),
			IconId: 1,
			Center: true,
		},
	})
	if wv == nil {
		return nil, errors.New("failed to create WebView2 window")
	}
	wv.SetSize(940, 600, webview2.HintMin)
	w := &windowsWindow{WebView: wv, hwnd: uintptr(wv.Window())}
	w.Navigate(link)
	return w, nil
}

func (w *windowsWindow) Run() error {
	w.WebView.Run()
	return nil
}

func (w *windowsWindow) Focus() {
	hwnd := w.hwnd
	if hwnd == 0 {
		return
	}
	if iconic, _, _ := procIsIconic.Call(hwnd); iconic != 0 {
		procShowWindow.Call(hwnd, 9) // SW_RESTORE
	} else {
		procShowWindow.Call(hwnd, 5) // SW_SHOW
	}
	procBringWindowToTop.Call(hwnd)
	procSetForegroundWindow.Call(hwnd)
}

func allowForeground(pid int) {
	if pid > 0 {
		procAllowSetForeground.Call(uintptr(pid))
	}
}
