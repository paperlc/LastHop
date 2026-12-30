package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestPanelHandler(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "Script.js")
	base := "function main(config){return config}\n"
	if err := os.WriteFile(script, []byte(base), 0o600); err != nil {
		t.Fatal(err)
	}
	const host, key = "127.0.0.1:9999", "secret"
	h := handler(host, key, script, time.AfterFunc(time.Hour, func() {}))
	get := func(target string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "http://"+host+target, nil))
		return w
	}
	post := func(action, token, origin, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "http://"+host+"/"+action, strings.NewReader(body))
		r.Header.Set("X-Panel", token)
		r.Header.Set("Origin", origin)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	origin := "http://" + host

	page := get("/")
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), `id="app"`) {
		t.Fatal("index page not served")
	}
	csp := page.Header().Get("Content-Security-Policy")
	if !strings.Contains(csp, "script-src 'self'") || strings.Contains(csp, "unsafe") {
		t.Fatalf("unexpected policy %q", csp)
	}
	bundle := regexp.MustCompile(`src="(/assets/[^"]+\.js)"`).FindStringSubmatch(page.Body.String())
	if bundle == nil {
		t.Fatal("bundle not linked from index")
	}
	js := get(bundle[1])
	if js.Code != http.StatusOK || !strings.HasPrefix(js.Header().Get("Content-Type"), "text/javascript") {
		t.Fatal("bundle not served as javascript")
	}
	for _, target := range []string{"/../../etc/passwd", "/assets/../config.go", "/ui/src/App.vue"} {
		if get(target).Code != http.StatusNotFound {
			t.Fatalf("path %q should not be served", target)
		}
	}
	if get("/").Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("missing nosniff header")
	}

	if post("load", "wrong", origin, "{}").Code != http.StatusForbidden ||
		post("load", key, "http://evil.test", "{}").Code != http.StatusForbidden {
		t.Fatal("unauthorized request accepted")
	}
	load := post("load", key, origin, "{}")
	var out struct {
		Mac     bool   `json:"mac"`
		Entries []any  `json:"entries"`
		Error   string `json:"error"`
	}
	if load.Code != http.StatusOK || json.Unmarshal(load.Body.Bytes(), &out) != nil ||
		out.Error != "" || out.Mac != (runtime.GOOS == "darwin") || len(out.Entries) != 0 {
		t.Fatalf("unexpected load payload %s", load.Body.String())
	}
	saved := post("save", key, origin,
		`{"on":true,"restart":false,"index":-1,"forget":false,"protocol":"socks5","host":"198.51.100.7","port":1080,"username":"","password":""}`)
	if saved.Code != http.StatusOK || strings.Contains(saved.Body.String(), `"error"`) {
		t.Fatalf("save failed: %s", saved.Body.String())
	}
	current, _ := os.ReadFile(script)
	if !strings.HasPrefix(string(current), base) || !strings.Contains(string(current), "// ChainPanel v1 begin") {
		t.Fatal("script block not written")
	}
	removed := post("remove", key, origin, `{"on":true,"restart":false}`)
	if removed.Code != http.StatusOK || strings.Contains(removed.Body.String(), `"error"`) {
		t.Fatalf("remove failed: %s", removed.Body.String())
	}
	restored, _ := os.ReadFile(script)
	if string(restored) != base {
		t.Fatalf("script not restored: %q", restored)
	}
}

func TestLauncherFlow(t *testing.T) {
	state := filepath.Join(t.TempDir(), "panel.state")
	const link = "http://127.0.0.1:1/#token"
	writeState(state, os.Getpid(), link)
	info, err := os.Stat(state)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatal("state file must stay private")
	}
	if got := appleScriptString(`a"b\c`); got != `"a\"b\\c"` {
		t.Fatalf("unexpected AppleScript string %s", got)
	}
	var opened string
	var stopped int
	stub := ui{
		ask:  func(string, []string, string) string { return "打开配置页" },
		open: func(target string) { opened = target },
		stop: func(pid int) { stopped = pid },
	}
	running := func(int) bool { return true }
	if existing(state, false, stub, running) || opened != link {
		t.Fatal("second launch should reopen the running page")
	}
	opened, stopped = "", 0
	if existing(state, true, stub, running) || opened != link {
		t.Fatal("launcher should offer to reopen the running page")
	}
	stub.ask = func(string, []string, string) string { return "停止面板" }
	opened, stopped = "", 0
	if existing(state, true, stub, running) || stopped != os.Getpid() || opened != "" {
		t.Fatal("launcher should stop the running panel")
	}
	stub.ask = func(string, []string, string) string { return "取消" }
	opened, stopped = "", 0
	if existing(state, true, stub, running) || opened != "" || stopped != 0 {
		t.Fatal("cancel should change nothing")
	}
	if !existing(state, false, stub, func(int) bool { return false }) {
		t.Fatal("a stale state file must start a new panel")
	}
	if _, err := os.Stat(state); !os.IsNotExist(err) {
		t.Fatal("stale state file not removed")
	}
	if alive(os.Getpid()) || alive(0) {
		t.Fatal("the current process must not count as another panel")
	}
}
