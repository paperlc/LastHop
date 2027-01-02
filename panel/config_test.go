package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExitList(t *testing.T) {
	first := Settings{Host: "one.example", Port: 1080, Protocol: "socks5", Username: "me", Password: "one", On: true, Scope: "groups", Groups: []string{"AI"}}
	second := Settings{Host: "two.example", Port: 443, Protocol: "https", Username: "me", Password: "two", On: true}
	list, err := choose(first, second, -1, false)
	if err != nil || len(list.Others) != 1 {
		t.Fatal("append")
	}
	first.Password = ""
	list, err = choose(list, first, 1, false)
	if err != nil || list.Password != "one" || list.Others[0].Password != "two" {
		t.Fatal("switch")
	}
	list, err = choose(list, Settings{}, 0, true)
	if err != nil || list.On || list.Host != second.Host || len(list.Others) != 0 ||
		list.Scope != "groups" || strings.Join(list.Groups, ",") != "AI" {
		t.Fatal("remove")
	}
}

func TestSwitch(t *testing.T) {
	base := "function main(config){return config;}\n"
	path := filepath.Join(t.TempDir(), "Script.js")
	os.WriteFile(path, []byte(base), 0600)
	read := func() string { b, _ := os.ReadFile(path); return string(b) }
	s := Settings{On: true, Protocol: "socks5", Host: "127.0.0.1", Port: 1080, Username: "x", Password: "a:b;z"}
	if err := save(path, base, s, false); err != nil {
		t.Fatal(err)
	}
	before := read()
	s.On = false
	s.Password = ""
	if err := save(path, before, s, false); err != nil {
		t.Fatal(err)
	}
	_, out, err := parse(read())
	if err != nil || out.On || out.Password != "a:b;z" || strings.Count(read(), marker) != 1 {
		t.Fatal("toggle failed")
	}
	s.Host = "example.com"
	if save(path, read(), s, false) == nil {
		t.Fatal("reused password on new host")
	}
	if save(path, before, s, true) == nil {
		t.Fatal("stale removal")
	}
	if save(path, read(), s, true) != nil || read() != base {
		t.Fatal("restore failed")
	}
}

func TestScopedSettings(t *testing.T) {
	s := Settings{
		Scope: " groups ", Groups: []string{" AI ", "", "AI", "Shop"},
		Protocol: "socks5", Host: "127.0.0.1", Port: 1080,
	}
	if err := s.validate(Settings{}); err != nil || s.Scope != "groups" || strings.Join(s.Groups, ",") != "AI,Shop" {
		t.Fatalf("scoped settings validation failed: %#v, %v", s, err)
	}
	s.Groups = nil
	if err := s.validate(Settings{}); err == nil {
		t.Fatal("empty scoped selection should be rejected")
	}
	s.Scope = "unknown"
	if err := s.validate(Settings{}); err == nil {
		t.Fatal("unknown scope should be rejected")
	}
	s = Settings{Protocol: "socks5", Host: "127.0.0.1", Port: 1080}
	if err := s.validate(Settings{}); err != nil || s.Scope != "all" {
		t.Fatal("legacy settings should default to global scope")
	}
}

func TestConfiguredScript(t *testing.T) {
	if got := configuredScript([]string{"--script", "/tmp/a.js"}, "env"); got != "/tmp/a.js" {
		t.Fatalf("flag form got %q", got)
	}
	if got := configuredScript([]string{"--script=/tmp/b.js"}, "env"); got != "/tmp/b.js" {
		t.Fatalf("equals form got %q", got)
	}
	if got := configuredScript([]string{"--script"}, "env"); got != "env" {
		t.Fatalf("dangling flag should fall back to env, got %q", got)
	}
	if got := configuredScript(nil, ""); got != "" {
		t.Fatalf("expected empty default, got %q", got)
	}
}
