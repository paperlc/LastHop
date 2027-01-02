package main

import (
	"compress/gzip"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"syscall"
	"testing"
)

func TestPanelHandler(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "Script.js")
	base := "function main(config){return config}\n"
	if err := os.WriteFile(script, []byte(base), 0o600); err != nil {
		t.Fatal(err)
	}
	const host, key = "127.0.0.1:9999", "secret"
	p := &panel{host: host, key: key, script: script}
	h := p.handler()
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
	req := httptest.NewRequest(http.MethodGet, "http://"+host+bundle[1], nil)
	req.Header.Set("Accept-Encoding", "gzip")
	packed := httptest.NewRecorder()
	h.ServeHTTP(packed, req)
	if packed.Code != http.StatusOK || packed.Header().Get("Content-Encoding") != "gzip" ||
		packed.Header().Get("Vary") != "Accept-Encoding" {
		t.Fatalf("bundle not served as gzip: %v", packed.Header())
	}
	zr, err := gzip.NewReader(packed.Body)
	if err != nil {
		t.Fatal(err)
	}
	inflated, err := io.ReadAll(zr)
	if err != nil || string(inflated) != js.Body.String() {
		t.Fatal("gzip and identity responses must carry the same bundle")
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

	activated, exited := 0, 0
	p.activate = func() { activated++ }
	p.exit = func() { exited++ }
	activate := post("activate", key, origin, "{}")
	if activate.Code != http.StatusOK || !strings.Contains(activate.Body.String(), `"focused":false`) || activated != 0 {
		t.Fatalf("unexpected browser-mode activate reply %s", activate.Body.String())
	}
	p.native = true
	activate = post("activate", key, origin, "{}")
	if activate.Code != http.StatusOK || !strings.Contains(activate.Body.String(), `"focused":true`) || activated != 1 {
		t.Fatalf("unexpected window-mode activate reply %s", activate.Body.String())
	}
	exit := post("exit", key, origin, "{}")
	if exit.Code != http.StatusOK || !strings.Contains(exit.Body.String(), `"window":true`) || exited != 1 {
		t.Fatalf("unexpected exit reply %s", exit.Body.String())
	}

	load := post("load", key, origin, "{}")
	var out struct {
		Mac     bool   `json:"mac"`
		Window  bool   `json:"window"`
		Entries []any  `json:"entries"`
		Error   string `json:"error"`
		Script  string `json:"script"`
	}
	if load.Code != http.StatusOK || json.Unmarshal(load.Body.Bytes(), &out) != nil ||
		out.Error != "" || out.Mac != (runtime.GOOS == "darwin") || !out.Window || len(out.Entries) != 0 ||
		out.Script != script {
		t.Fatalf("unexpected load payload %s", load.Body.String())
	}
	saved := post("save", key, origin,
		`{"on":true,"restart":false,"index":-1,"forget":false,"name":"美国 AI","protocol":"socks5","host":"198.51.100.7","port":1080,"username":"","password":""}`)
	if saved.Code != http.StatusOK || strings.Contains(saved.Body.String(), `"error"`) ||
		!strings.Contains(saved.Body.String(), `"name":"美国 AI"`) {
		t.Fatalf("save failed: %s", saved.Body.String())
	}
	current, _ := os.ReadFile(script)
	if !strings.HasPrefix(string(current), base) || !strings.Contains(string(current), "// ChainPanel v1 begin") {
		t.Fatal("script block not written")
	}
	removed := post("remove", key, origin, `{"on":true,"restart":false,"deleteBackup":true}`)
	if removed.Code != http.StatusOK || strings.Contains(removed.Body.String(), `"error"`) {
		t.Fatalf("remove failed: %s", removed.Body.String())
	}
	restored, _ := os.ReadFile(script)
	if string(restored) != base {
		t.Fatalf("script not restored: %q", restored)
	}
	if _, err := os.Stat(script + ".chain-backup"); !os.IsNotExist(err) {
		t.Fatal("backup should be deleted when requested")
	}
}

func TestExistingFlow(t *testing.T) {
	state := filepath.Join(t.TempDir(), "panel.state")
	const link = "http://127.0.0.1:1/#token"
	writeState(state, os.Getpid(), link)
	info, err := os.Stat(state)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatal("state file must stay private")
	}
	var opened string
	stub := ui{open: func(target string) error {
		opened = target
		return nil
	}}
	running := func(int) bool { return true }
	focus := func(pid int, target string) bool { return true }
	if existing(state, stub, running, focus) || opened != "" {
		t.Fatal("second launch should focus the running window")
	}
	if existing(state, stub, running, func(int, string) bool { return false }) || opened != link {
		t.Fatal("browser-mode panel should reopen the running page")
	}
	opened = ""
	if !existing(state, stub, func(int) bool { return false }, focus) {
		t.Fatal("a stale state file must start a new panel")
	}
	if _, err := os.Stat(state); !os.IsNotExist(err) {
		t.Fatal("stale state file not removed")
	}
	if alive(os.Getpid()) || alive(0) {
		t.Fatal("the current process must not count as another panel")
	}
	if finishAlive(os.ErrProcessDone) || finishAlive(syscall.ESRCH) || !finishAlive(nil) {
		t.Fatal("finished processes must count as dead")
	}
	if alive(1 << 30) {
		t.Fatal("an impossible pid must count as dead")
	}
	csv := "INFO: No tasks are running which match the specified criteria.\n\"other.exe\",\"12456\",\"Console\",\"1\",\"1234,567 K\"\n"
	if pidListed([]byte(csv), 1234) || pidListed([]byte(csv), 1245) {
		t.Fatal("tasklist digits outside the PID column must not match")
	}
	csv = "\"lasthop-panel.exe\",\"12456\",\"Console\",\"1\",\"9,999 K\"\n"
	if !pidListed([]byte(csv), 12456) {
		t.Fatal("matching PID row should be found")
	}
}

func TestProxyAddress(t *testing.T) {
	cases := []struct {
		yaml string
		want string
	}{
		{"mixed-port: 7897\nport: 7890\n", "http://127.0.0.1:7897"},
		{"port: 7890\nsocks-port: 7891\n", "http://127.0.0.1:7890"},
		{"socks-port: 7891\n", "socks5://127.0.0.1:7891"},
		{"mixed-port: 0\nport: 7890\n", "http://127.0.0.1:7890"},
		{"mixed-port: 0\nport: 0\nsocks-port: 7891\n", "socks5://127.0.0.1:7891"},
		{"mixed-port: 65536\nport: 7890\n", "http://127.0.0.1:7890"},
		{"mixed-port: 0\nport: 0\nsocks-port: 0\n", ""},
		{"mode: rule\n", ""},
	}
	for _, tc := range cases {
		if got := proxyAddress([]byte(tc.yaml)); got != tc.want {
			t.Fatalf("proxyAddress(%q) = %q, want %q", tc.yaml, got, tc.want)
		}
	}
}

func TestFocusRunning(t *testing.T) {
	var key, origin string
	focused := true
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/activate" {
			http.NotFound(w, r)
			return
		}
		key = r.Header.Get("X-Panel")
		origin = r.Header.Get("Origin")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"focused":` + map[bool]string{true: "true", false: "false"}[focused] + `}`))
	}))
	defer srv.Close()

	link := srv.URL + "/#token123"
	if !focusRunning(os.Getpid(), link) {
		t.Fatal("window-mode panel should be focused")
	}
	if key != "token123" || origin != srv.URL {
		t.Fatalf("unexpected headers %q %q", key, origin)
	}
	focused = false
	if focusRunning(os.Getpid(), link) {
		t.Fatal("browser-mode panel cannot be focused")
	}
	if focusRunning(os.Getpid(), "not a link") {
		t.Fatal("invalid link must not be focused")
	}
}
