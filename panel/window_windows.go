//go:build windows

package main

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"

	"github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/webviewloader"
)

var (
	user32                  = syscall.NewLazyDLL("user32.dll")
	shcore                  = syscall.NewLazyDLL("shcore.dll")
	procAllowSetForeground  = user32.NewProc("AllowSetForegroundWindow")
	procShowWindow          = user32.NewProc("ShowWindow")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	procBringWindowToTop    = user32.NewProc("BringWindowToTop")
	procIsIconic            = user32.NewProc("IsIconic")
	procDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
	procDpiAwareness        = shcore.NewProc("SetProcessDpiAwareness")
	procDPIAware            = user32.NewProc("SetProcessDPIAware")
	procGetDpiForSystem     = user32.NewProc("GetDpiForSystem")
	procWorkArea            = user32.NewProc("SystemParametersInfoW")
)

const (
	// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 is the pseudo handle -4.
	dpiPerMonitorV2   = ^uintptr(3)
	processPerMonitor = 2
	spiGetWorkArea    = 0x0030
	minWindowWidth    = 940
	minWindowHeight   = 600
)

type rect struct{ left, top, right, bottom int32 }

// enableDPIAwareness must run before the first window exists: Windows
// bitmap-stretches a DPI unaware process, which makes the WebView2 text blurry.
func enableDPIAwareness() {
	if procDpiAwarenessContext.Find() == nil {
		if ok, _, _ := procDpiAwarenessContext.Call(dpiPerMonitorV2); ok != 0 {
			return
		}
	}
	if procDpiAwareness.Find() == nil {
		if hr, _, _ := procDpiAwareness.Call(processPerMonitor); hr == 0 {
			return
		}
	}
	if procDPIAware.Find() == nil {
		procDPIAware.Call()
	}
}

func systemDPI() int {
	if procGetDpiForSystem.Find() == nil {
		if dpi, _, _ := procGetDpiForSystem.Call(); dpi > 0 {
			return int(dpi)
		}
	}
	return 96
}

// windowSize converts the logical window size to physical pixels and keeps it
// inside the work area, so centering cannot push it off a small or heavily
// scaled screen.
func windowSize(dpi int) (int, int) {
	width := windowWidth * dpi / 96
	height := windowHeight * dpi / 96
	var area rect
	if ok, _, _ := procWorkArea.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&area)), 0); ok != 0 {
		if w := int(area.right - area.left); w > 0 {
			width = min(width, w)
		}
		if h := int(area.bottom - area.top); h > 0 {
			height = min(height, h)
		}
	}
	return width, height
}

type windowsWindow struct {
	webview2.WebView
	hwnd uintptr
}

func newNativeWindow(link, title string) (nativeWindow, error) {
	enableDPIAwareness()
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
	cleanWebView2Cache(dataPath)
	dpi := systemDPI()
	width, height := windowSize(dpi)
	wv := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		DataPath:  dataPath,
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  title,
			Width:  uint(width),
			Height: uint(height),
			IconId: 1,
			Center: true,
		},
	})
	if wv == nil {
		return nil, errors.New("failed to create WebView2 window")
	}
	wv.SetSize(min(width, minWindowWidth*dpi/96), min(height, minWindowHeight*dpi/96), webview2.HintMin)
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

// cleanWebView2Cache drops disposable WebView2 caches on startup (the panel is
// the only instance by then), preventing the profile from growing unbounded.
// Local Storage, which holds UI preferences, is left intact.
func cleanWebView2Cache(dataPath string) {
	for _, name := range []string{"Cache", "Code Cache", "GPUCache", "Crashpad"} {
		_ = os.RemoveAll(filepath.Join(dataPath, name))
	}
}
