package main

import (
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"
)

//go:embed index.html
var page string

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
func check(path string) string {
	data, _ := os.ReadFile(filepath.Join(filepath.Dir(filepath.Dir(path)), "clash-verge.yaml"))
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
func main() {
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return
	}
	host := ln.Addr().String()
	key := rand.Text()
	path := locate()
	var mutex sync.Mutex
	var last string
	timer := time.AfterFunc(30*time.Minute, func() { os.Exit(0) })
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if r.Host != host {
			http.Error(w, "Forbidden", 403)
			return
		}
		if r.URL.Path == "/" && r.Method == "GET" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			io.WriteString(w, page)
			return
		}
		if r.Method != "POST" || r.Header.Get("X-Panel") != key || r.Header.Get("Origin") != "http://"+host {
			http.Error(w, "Forbidden", 403)
			return
		}
		mutex.Lock()
		defer mutex.Unlock()
		timer.Reset(30 * time.Minute)
		w.Header().Set("Content-Type", "application/json")
		result := map[string]any{"mac": runtime.GOOS == "darwin"}
		defer func() { json.NewEncoder(w).Encode(result) }()
		if r.URL.Path == "/exit" {
			timer.Reset(time.Second)
			return
		}
		raw, err := os.ReadFile(path)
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
			result["ip"] = check(path)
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
			if e := save(path, last, req.Settings, r.URL.Path == "/remove"); e != nil {
				result["error"] = e.Error()
				return
			}
			raw, err = os.ReadFile(path)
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
	link := "http://" + host + "/#" + key
	var launch *exec.Cmd
	if runtime.GOOS == "windows" {
		launch = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", link)
	} else {
		launch = exec.Command("/usr/bin/open", link)
	}
	if err := launch.Start(); err != nil {
		fmt.Println("Browser unavailable")
		return
	}
	go launch.Wait()
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second}
	server.Serve(ln)
}
