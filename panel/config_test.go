package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExitList(t *testing.T) {
	first := Settings{Host: "one.example", Port: 1080, Protocol: "socks5", Username: "me", Password: "one", On: true}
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
	if err != nil || list.On || list.Host != second.Host || len(list.Others) != 0 {
		t.Fatal("remove")
	}
}

func TestSwitch(t *testing.T) {
	base := "function main(config){return config;}\n"
	path := filepath.Join(t.TempDir(), "Script.js")
	os.WriteFile(path, []byte(base), 0600)
	read := func() string { b, _ := os.ReadFile(path); return string(b) }
	s := Settings{On: true, Protocol: "socks5", Host: "127.0.0.1", Port: 1080, Username: "x", Password: "a:b;z"}
	if err := save(path, base, s, false, false); err != nil {
		t.Fatal(err)
	}
	before := read()
	s.On = false
	s.Name = " renamed "
	s.Password = ""
	if err := save(path, before, s, false, false); err != nil {
		t.Fatal(err)
	}
	_, out, err := parse(read())
	if err != nil || out.On || out.Name != "renamed" || out.Password != "a:b;z" || strings.Count(read(), marker) != 1 {
		t.Fatal("toggle failed")
	}
	s.Host = "example.com"
	if save(path, read(), s, false, false) == nil {
		t.Fatal("reused password on new host")
	}
	if save(path, before, s, true, false) == nil {
		t.Fatal("stale removal")
	}
	if save(path, read(), s, true, false) != nil || read() != base {
		t.Fatal("restore failed")
	}
}

func TestNameAndBackupRemoval(t *testing.T) {
	for _, deleteBackup := range []bool{false, true} {
		t.Run(map[bool]string{false: "keep", true: "delete"}[deleteBackup], func(t *testing.T) {
			base := "function main(config){return config;}\n"
			path := filepath.Join(t.TempDir(), "Script.js")
			if err := os.WriteFile(path, []byte(base), 0o600); err != nil {
				t.Fatal(err)
			}
			s := Settings{On: true, Name: " 美国 AI ", Protocol: "socks5", Host: "127.0.0.1", Port: 1080, Username: "u", Password: "secret"}
			if err := save(path, base, s, false, false); err != nil {
				t.Fatal(err)
			}
			configured, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			_, parsed, err := parse(string(configured))
			if err != nil || parsed.Name != "美国 AI" {
				t.Fatalf("name round trip failed: %q, %v", parsed.Name, err)
			}
			if err := save(path, string(configured), s, true, deleteBackup); err != nil {
				t.Fatal(err)
			}
			backup, err := os.ReadFile(path + ".chain-backup")
			if deleteBackup {
				if !os.IsNotExist(err) {
					t.Fatal("backup should be removed")
				}
			} else if err != nil || !strings.Contains(string(backup), "secret") {
				t.Fatal("removal should retain the credential-bearing backup by default")
			}
		})
	}
	s := Settings{Name: strings.Repeat("界", 81), Protocol: "socks5", Host: "127.0.0.1", Port: 1080}
	if err := s.validate(Settings{}); err == nil {
		t.Fatal("overlong name should be rejected")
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
