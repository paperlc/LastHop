package main

import (
	"crypto/rand"
	"embed"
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
	data, err := assets.ReadFile("ui/dist/" + name)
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
	w.Write(data)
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
func check(script string) string {
	data, _ := os.ReadFile(filepath.Join(filepath.Dir(filepath.Dir(script)), "clash-verge.yaml"))
	match := regexp.MustCompile(`(?m)^mixed-port:\s*([0-9]+)`).FindSubmatch(data)
	if len(match) < 2 {
		return ""
	}
	u, _ := url.Parse("http://127.0.0.1:" + string(match[1]))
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

func handler(host, key, script string, idle *time.Timer) http.Handler {
	var mutex sync.Mutex
	var last string
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", policy)
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Host != host {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		if r.Method == http.MethodGet {
			static(w, r)
			return
		}
		if r.Method != http.MethodPost || r.Header.Get("X-Panel") != key || r.Header.Get("Origin") != "http://"+host {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		mutex.Lock()
		defer mutex.Unlock()
		idle.Reset(30 * time.Minute)
		w.Header().Set("Content-Type", "application/json")
		result := map[string]any{"mac": runtime.GOOS == "darwin"}
		defer func() { json.NewEncoder(w).Encode(result) }()
		if r.URL.Path == "/exit" {
			idle.Reset(time.Second)
			return
		}
		raw, err := os.ReadFile(script)
		if err != nil {
			result["error"] = "找不到 Clash Verge Rev 的 profiles/Script.js，请先运行一次客户端。"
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
			result["ip"] = check(script)
			return
		case "/save", "/remove":
			if last != string(raw) {
				result["error"] = "配置已变更，请刷新后重试"
				return
			}
			var req struct {
				Settings
				Restart bool
				Index   int
				Forget  bool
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
			if e := save(script, last, req.Settings, r.URL.Path == "/remove"); e != nil {
				result["error"] = e.Error()
				return
			}
			raw, err = os.ReadFile(script)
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

// A running panel publishes its link so a second launch reuses it instead of
// starting another writer for the same Script.js.
func statePath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "chainpanel", "panel.state")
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

func alive(pid int) bool {
	if pid <= 0 || pid == os.Getpid() {
		return false
	}
	if runtime.GOOS == "windows" {
		out, err := exec.Command("tasklist", "/FI", "PID eq "+strconv.Itoa(pid), "/NH").Output()
		return err == nil && strings.Contains(string(out), strconv.Itoa(pid))
	}
	p, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	err = p.Signal(syscall.Signal(0))
	return err == nil || !errors.Is(err, syscall.ESRCH)
}

type ui struct {
	ask  func(message string, buttons []string, primary string) string
	open func(link string)
	stop func(pid int)
}

func appleScriptString(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

func systemUI() ui {
	return ui{
		ask: func(message string, buttons []string, primary string) string {
			quoted := make([]string, len(buttons))
			for i, b := range buttons {
				quoted[i] = appleScriptString(b)
			}
			script := fmt.Sprintf("button returned of (display dialog %s with title %s buttons {%s} default button %s)",
				appleScriptString(message), appleScriptString("ChainPanel"), strings.Join(quoted, ", "), appleScriptString(primary))
			out, err := exec.Command("osascript", "-e", script).Output()
			if err != nil {
				return ""
			}
			return strings.TrimSpace(string(out))
		},
		open: func(link string) { _ = exec.Command("open", link).Start() },
		stop: func(pid int) {
			p, err := os.FindProcess(pid)
			if err != nil {
				return
			}
			if runtime.GOOS == "windows" {
				_ = p.Kill()
				return
			}
			_ = p.Signal(syscall.SIGTERM)
		},
	}
}

// existing handles a panel that is already running and reports whether the
// caller should start a new one. Without the launcher flag a second launch
// simply reopens the running page.
func existing(state string, launcher bool, ui ui, alive func(int) bool) bool {
	pid, link := readState(state)
	if !alive(pid) || link == "" {
		removeState(state)
		return true
	}
	if !launcher {
		ui.open(link)
		return false
	}
	switch ui.ask("ChainPanel 面板正在运行。", []string{"停止面板", "打开配置页", "取消"}, "打开配置页") {
	case "打开配置页":
		ui.open(link)
	case "停止面板":
		ui.stop(pid)
	}
	return false
}

// launcherMode is on for an explicit --launcher flag or when the binary is
// started by Finder from a ChainPanel.app bundle.
func launcherMode() bool {
	if len(os.Args) > 1 && os.Args[1] == "--launcher" {
		return true
	}
	exe, err := os.Executable()
	return err == nil && strings.Contains(filepath.ToSlash(exe), ".app/Contents/MacOS/")
}

func main() {
	launcher := launcherMode()
	sys := systemUI()
	state := statePath()
	if !existing(state, launcher, sys, alive) {
		return
	}
	if launcher && runtime.GOOS == "darwin" &&
		sys.ask("启动 ChainPanel 面板？它会在浏览器中打开本机配置页。", []string{"取消", "启动"}, "启动") != "启动" {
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
	link := "http://" + host + "/#" + key
	quit := func() { removeState(state); os.Exit(0) }
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	go func() { <-signals; quit() }()
	idle := time.AfterFunc(30*time.Minute, quit)
	defer removeState(state)
	writeState(state, os.Getpid(), link)
	var launch *exec.Cmd
	if runtime.GOOS == "windows" {
		launch = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", link)
	} else {
		launch = exec.Command("open", link)
	}
	if err := launch.Start(); err != nil {
		fmt.Println("Browser unavailable")
		return
	}
	go launch.Wait()
	server := &http.Server{
		Handler:           handler(host, key, script, idle),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
	}
	fmt.Println(link)
	server.Serve(ln)
}
