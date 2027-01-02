package main

import (
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"embed"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// The panel UI is a Vite + Vue bundle (see panel/ui/). It is embedded so the binary
// stays a single offline file; rebuild it with `npm --prefix panel/ui run build`.
// The build gzips every asset, so only the compressed bytes are embedded.
//
//go:embed all:ui/dist
var assets embed.FS

const policy = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; " +
	"font-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'"

func static(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if name == "" {
		name = "index.html"
	}
	data, err := assets.ReadFile("ui/dist/" + name + ".gz")
	if err != nil {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}
	switch path.Ext(name) {
	case ".html":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
	case ".js":
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	case ".css":
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
	default:
		if kind := mime.TypeByExtension(path.Ext(name)); kind != "" {
			w.Header().Set("Content-Type", kind)
		}
	}
	w.Header().Set("Vary", "Accept-Encoding")
	if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		w.Header().Set("Content-Encoding", "gzip")
		w.Write(data)
		return
	}
	zr, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		http.Error(w, "Corrupted asset", http.StatusInternalServerError)
		return
	}
	defer zr.Close()
	_, _ = io.Copy(w, zr)
}

func restart() bool {
	if runtime.GOOS != "darwin" {
		return false
	}
	running := func() bool { return exec.Command("/usr/bin/pgrep", "-x", "clash-verge").Run() == nil }
	if running() {
		_ = exec.Command("/usr/bin/osascript", "-e", `tell application "Clash Verge" to quit`).Run()
	}
	for n := 0; n < 40; n++ {
		if !running() {
			break
		}
		time.Sleep(150 * time.Millisecond)
	}
	if running() {
		return false
	}
	for n := 0; n < 3; n++ {
		time.Sleep(800 * time.Millisecond)
		_ = exec.Command("/usr/bin/open", "-g", "-a", "Clash Verge").Run()
		time.Sleep(time.Second)
		if running() {
			return true
		}
	}
	return false
}

// proxyAddress finds the local proxy endpoint from clash-verge.yaml,
// preferring mixed-port and falling back to port or socks-port.
func proxyAddress(data []byte) string {
	for _, item := range []struct {
		key    string
		scheme string
	}{{"mixed-port", "http"}, {"port", "http"}, {"socks-port", "socks5"}} {
		match := regexp.MustCompile(`(?m)^` + item.key + `:\s*([0-9]+)`).FindSubmatch(data)
		if len(match) != 2 {
			continue
		}
		port, err := strconv.Atoi(string(match[1]))
		if err == nil && port >= 1 && port <= 65535 {
			return item.scheme + "://127.0.0.1:" + string(match[1])
		}
	}
	return ""
}

func check(script string) string {
	var data []byte
	for _, dir := range []string{filepath.Dir(filepath.Dir(script))} {
		if b, err := os.ReadFile(filepath.Join(dir, "clash-verge.yaml")); err == nil {
			data = b
			break
		}
	}
	if len(data) == 0 {
		if cfgDir, err := os.UserConfigDir(); err == nil {
			for _, id := range []string{"io.github.clash-verge-rev.clash-verge-rev", "io.github.clash-verge-rev.clash-verge", "io.github.clash-verge-rev"} {
				if b, e := os.ReadFile(filepath.Join(cfgDir, id, "clash-verge.yaml")); e == nil {
					data = b
					break
				}
			}
		}
	}
	proxy := proxyAddress(data)
	if proxy == "" {
		return ""
	}
	u, _ := url.Parse(proxy)
	t := &http.Transport{Proxy: http.ProxyURL(u), DisableKeepAlives: true}
	client := http.Client{Transport: t, Timeout: 9 * time.Second}
	for _, site := range []string{"https://api.ipify.org", "https://checkip.amazonaws.com"} {
		resp, e := client.Get(site)
		if e != nil {
			continue
		}
		out, _ := io.ReadAll(io.LimitReader(resp.Body, 80))
		resp.Body.Close()
		ip := strings.TrimSpace(string(out))
		if net.ParseIP(ip) != nil {
			return ip
		}
	}
	return ""
}

// panel holds the state shared by the HTTP handler. In native window mode the
// window owns the process lifetime and there is no idle timer; in browser mode
// the page stays alive for 30 idle minutes, like before.
type panel struct {
	host     string
	key      string
	script   string
	idle     *time.Timer
	native   bool
	activate func()
	exit     func()
}

func (p *panel) handler() http.Handler {
	var mutex sync.Mutex
	var last string
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", policy)
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Host != p.host {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		if r.Method == http.MethodGet {
			static(w, r)
			return
		}
		if r.Method != http.MethodPost || r.Header.Get("X-Panel") != p.key || r.Header.Get("Origin") != "http://"+p.host {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		if r.URL.Path == "/activate" {
			if p.native && p.activate != nil {
				p.activate()
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]bool{"focused": p.native})
			return
		}
		mutex.Lock()
		defer mutex.Unlock()
		if p.idle != nil {
			p.idle.Reset(30 * time.Minute)
		}
		w.Header().Set("Content-Type", "application/json")
		result := map[string]any{"mac": runtime.GOOS == "darwin", "window": p.native, "script": p.script}
		defer func() { json.NewEncoder(w).Encode(result) }()
		if r.URL.Path == "/exit" {
			if p.exit != nil {
				p.exit()
			}
			return
		}
		raw, err := os.ReadFile(p.script)
		if err != nil {
			if p.script != "" {
				result["error"] = "无法读取脚本文件：" + p.script
			} else {
				result["error"] = "找不到 Clash Verge Rev 的 profiles/Script.js，请先运行一次客户端。"
			}
			return
		}
		_, s, err := parse(string(raw))
		if err != nil {
			result["error"] = err.Error()
			return
		}
		switch r.URL.Path {
		case "/load":
		case "/check":
			result["ip"] = check(p.script)
			return
		case "/save", "/remove":
			if last != string(raw) {
				result["error"] = "配置已变更，请刷新后重试"
				return
			}
			var req struct {
				Settings
				Restart      bool
				Index        int
				Forget       bool
				DeleteBackup bool `json:"deleteBackup"`
			}
			if json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384)).Decode(&req) != nil {
				result["error"] = "输入格式无效"
				return
			}
			if r.URL.Path == "/save" {
				req.Settings, err = choose(s, req.Settings, req.Index, req.Forget)
				if err != nil {
					result["error"] = err.Error()
					return
				}
			}
			if e := save(p.script, last, req.Settings, r.URL.Path == "/remove", req.DeleteBackup); e != nil {
				result["error"] = e.Error()
				return
			}
			raw, err = os.ReadFile(p.script)
			if err != nil {
				result["error"] = "请重新打开面板"
				return
			}
			_, s, _ = parse(string(raw))
			result["restarted"] = req.Restart && restart()
		default:
			result["error"] = "请求无效"
			return
		}
		last = string(raw)
		rows := s.entries()
		for i := range rows {
			rows[i].Password = ""
			rows[i].Others = nil
		}
		result["entries"] = rows
		s.Others = nil
		result["hasPassword"] = s.Password != ""
		s.Password = ""
		result["settings"] = s
	})
}

// A running panel publishes its link so a second launch focuses the existing
// window (or reopens the page in browser mode) instead of starting another
// writer for the same Script.js.
func statePath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "lasthop", "panel.state")
}

func readState(file string) (int, string) {
	data, err := os.ReadFile(file)
	if err != nil {
		return 0, ""
	}
	lines := strings.SplitN(strings.TrimSpace(string(data)), "\n", 2)
	pid, err := strconv.Atoi(strings.TrimSpace(lines[0]))
	if err != nil || len(lines) < 2 {
		return 0, ""
	}
	return pid, strings.TrimSpace(lines[1])
}

func writeState(file string, pid int, link string) {
	if file == "" || os.MkdirAll(filepath.Dir(file), 0o700) != nil {
		return
	}
	_ = os.WriteFile(file, []byte(fmt.Sprintf("%d\n%s\n", pid, link)), 0o600)
}

func removeState(file string) {
	if file != "" {
		_ = os.Remove(file)
	}
}

// finishAlive treats a missing process as dead. On macOS os.Process.Signal
// reports a reaped/descriptor-less pid as os.ErrProcessDone rather than ESRCH.
func finishAlive(err error) bool {
	return err == nil || !(errors.Is(err, syscall.ESRCH) || errors.Is(err, os.ErrProcessDone))
}

// pidListed checks the PID column of tasklist CSV output instead of matching
// digits anywhere in the line (which could hit memory or session numbers).
func pidListed(out []byte, pid int) bool {
	r := csv.NewReader(bytes.NewReader(out))
	r.FieldsPerRecord = -1
	want := strconv.Itoa(pid)
	for {
		rec, err := r.Read()
		if err != nil {
			return false
		}
		if len(rec) > 1 && rec[1] == want {
			return true
		}
	}
}

func alive(pid int) bool {
	if pid <= 0 || pid == os.Getpid() {
		return false
	}
	if runtime.GOOS == "windows" {
		out, err := exec.Command("tasklist", "/FI", "PID eq "+strconv.Itoa(pid), "/NH", "/FO", "CSV").Output()
		return err == nil && pidListed(out, pid)
	}
	p, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	return finishAlive(p.Signal(syscall.Signal(0)))
}

type ui struct {
	open func(link string) error
}

func browserCommand(link string) *exec.Cmd {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", link)
	case "darwin":
		return exec.Command("open", link)
	default:
		return exec.Command("xdg-open", link)
	}
}

func systemUI() ui {
	return ui{open: func(link string) error { return browserCommand(link).Start() }}
}

func browserMode() bool {
	for _, arg := range os.Args[1:] {
		if arg == "--browser" {
			return true
		}
	}
	return false
}

// focusRunning asks the panel behind link to bring its window to the front.
// Browser-mode panels (and older builds) answer focused=false.
func focusRunning(pid int, link string) bool {
	u, err := url.Parse(link)
	if err != nil || u.Scheme != "http" || u.Host == "" || u.Fragment == "" {
		return false
	}
	allowForeground(pid)
	req, err := http.NewRequest(http.MethodPost, "http://"+u.Host+"/activate", strings.NewReader("{}"))
	if err != nil {
		return false
	}
	req.Header.Set("X-Panel", u.Fragment)
	req.Header.Set("Origin", "http://"+u.Host)
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{
		Timeout:   2 * time.Second,
		Transport: &http.Transport{Proxy: nil, DisableKeepAlives: true},
	}
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	var out struct {
		Focused bool `json:"focused"`
	}
	return json.NewDecoder(resp.Body).Decode(&out) == nil && out.Focused
}

// existing handles a panel that is already running and reports whether the
// caller should start a new one.
func existing(state string, ui ui, alive func(int) bool, focus func(int, string) bool) bool {
	pid, link := readState(state)
	if !alive(pid) || link == "" {
		removeState(state)
		return true
	}
	if !focus(pid, link) {
		_ = ui.open(link)
	}
	return false
}

func main() {
	// Cocoa, GTK and the WebView2 message loop must run on the main thread.
	runtime.LockOSThread()

	sys := systemUI()
	state := statePath()
	if !existing(state, sys, alive, focusRunning) {
		return
	}
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return
	}
	defer ln.Close()
	host := ln.Addr().String()
	key := rand.Text()
	script := locate()
	if custom := configuredScript(os.Args[1:], os.Getenv("LASTHOP_SCRIPT")); custom != "" {
		if abs, err := filepath.Abs(custom); err == nil {
			script = abs
		}
	}
	link := "http://" + host + "/#" + key
	quit := func() {
		removeState(state)
		_ = ln.Close()
		os.Exit(0)
	}
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	go func() { <-signals; quit() }()
	writeState(state, os.Getpid(), link)
	defer removeState(state)

	p := &panel{host: host, key: key, script: script}
	if !browserMode() {
		// ?native=1 makes the UI fill the window instead of drawing the framed card.
		win, err := newNativeWindow("http://"+host+"/?native=1#"+key, windowTitle)
		if err == nil {
			p.native = true
			p.activate = win.Focus
			p.exit = func() { time.AfterFunc(400*time.Millisecond, quit) }
			server := &http.Server{
				Handler:           p.handler(),
				ReadHeaderTimeout: 5 * time.Second,
				ReadTimeout:       10 * time.Second,
			}
			fmt.Println("http://" + host + "/")
			go func() { _ = server.Serve(ln) }()
			_ = win.Run()
			return
		}
		fmt.Fprintln(os.Stderr, "LastHop: 原生窗口不可用，改用浏览器打开：", err)
	}

	idle := time.AfterFunc(30*time.Minute, quit)
	defer idle.Stop()
	p.idle = idle
	p.exit = func() { idle.Reset(time.Second) }
	if err := sys.open(link); err != nil {
		fmt.Println("Browser unavailable")
		return
	}
	server := &http.Server{
		Handler:           p.handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
	}
	fmt.Println("http://" + host + "/")
	_ = server.Serve(ln)
}
