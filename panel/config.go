package main

import (
	"encoding/json"
	"errors"
	"lasthop/core"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const marker = "// ChainPanel v1 begin\nconst chainSettings = "
const end = "// ChainPanel v1 end"

type Settings struct {
	On       bool       `json:"on"`
	Scope    string     `json:"scope,omitempty"`
	Groups   []string   `json:"groups,omitempty"`
	Protocol string     `json:"protocol"`
	Host     string     `json:"host"`
	Port     int        `json:"port"`
	Username string     `json:"username"`
	Password string     `json:"password,omitempty"`
	Others   []Settings `json:"others,omitempty"`
}

func (s Settings) entries() []Settings {
	if s.Host == "" {
		return nil
	}
	rest := s.Others
	s.Others = nil
	return append([]Settings{s}, rest...)
}

func choose(old, input Settings, index int, forget bool) (Settings, error) {
	list := old.entries()
	if index < -1 || index >= len(list) {
		return Settings{}, errors.New("列表已变化，请刷新")
	}
	var prev Settings
	if index >= 0 {
		prev = list[index]
		list = append(list[:index], list[index+1:]...)
	}
	if forget {
		if index < 0 || len(list) == 0 {
			return Settings{}, errors.New("最后一个出口请通过移除配置删除")
		}
		next := list[0]
		next.On = old.On && index != 0
		next.Scope = old.Scope
		next.Groups = old.Groups
		next.Others = list[1:]
		return next, nil
	}
	if err := input.validate(prev); err != nil {
		return Settings{}, err
	}
	for i := range list {
		list[i].On = false
	}
	input.Others = list
	return input, nil
}

var bad = errors.New("无法识别全局脚本，已保留原文件")
var entry = regexp.MustCompile(`\bfunction\s+main\s*\(`)

func parse(src string) (string, Settings, error) {
	s := Settings{Scope: "all", Protocol: "socks5"}
	src = strings.ReplaceAll(src, "\r\n", "\n")
	base, rest, found := strings.Cut(src, marker)
	if found {
		data, _, ok := strings.Cut(rest, ";\n")
		if !ok || !strings.HasSuffix(strings.TrimSpace(rest), end) || json.Unmarshal([]byte(data), &s) != nil {
			return "", s, bad
		}
	} else if strings.Contains(base, "ChainPanel v1") {
		return "", s, bad
	}
	if !entry.MatchString(base) {
		return "", s, bad
	}
	return strings.TrimRight(base, "\n"), s, nil
}
func compose(base string, s Settings) string {
	data, _ := json.Marshal(s)
	return base + "\n\n" + marker + string(data) + ";\n" + core.ChainScript + "\n" + end + "\n"
}
func (s *Settings) validate(old Settings) error {
	s.Scope = strings.TrimSpace(s.Scope)
	if s.Scope == "" {
		s.Scope = "all"
	}
	if s.Scope != "all" && s.Scope != "groups" {
		return errors.New("出口作用范围无效")
	}
	seen := make(map[string]bool, len(s.Groups))
	groups := make([]string, 0, len(s.Groups))
	for _, name := range s.Groups {
		name = strings.TrimSpace(name)
		if name != "" && !seen[name] {
			seen[name] = true
			groups = append(groups, name)
		}
	}
	s.Groups = groups
	if s.Scope == "groups" && len(groups) == 0 {
		return errors.New("局部模式请至少填写一个策略组名称")
	}
	s.Host = strings.Trim(strings.TrimSpace(s.Host), "[]")
	if s.Protocol != "socks5" && s.Protocol != "http" && s.Protocol != "https" {
		return errors.New("协议无效")
	}
	if s.Port < 1 || s.Port > 65535 || len(s.Host) > 253 || (net.ParseIP(s.Host) == nil && !regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9.-]*$`).MatchString(s.Host)) {
		return errors.New("请检查服务器地址和端口")
	}
	if s.Username != "" && s.Password == "" && s.Host == old.Host && s.Port == old.Port && s.Protocol == old.Protocol && s.Username == old.Username {
		s.Password = old.Password
	}
	if (s.Username == "") != (s.Password == "") {
		return errors.New("请同时填写账号和密码，或同时留空")
	}
	return nil
}
func locate() string {
	dir, _ := os.UserConfigDir()
	for _, id := range []string{"io.github.clash-verge-rev.clash-verge-rev", "io.github.clash-verge-rev.clash-verge", "io.github.clash-verge-rev"} {
		f := filepath.Join(dir, id, "profiles", "Script.js")
		if i, e := os.Stat(f); e == nil && i.Mode().IsRegular() {
			return f
		}
	}
	return ""
}
func writeSafe(path, data string) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".chain-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.WriteString(data)
	if err := f.Close(); err != nil {
		return err
	}
	if e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}
func save(path, prev string, s Settings, remove bool) error {
	b, old, err := parse(prev)
	if err != nil {
		return err
	}
	next := b + "\n"
	if !remove {
		if err = s.validate(old); err != nil {
			return err
		}
		next = compose(b, s)
	}
	current, err := os.ReadFile(path)
	if err != nil || string(current) != prev {
		return errors.New("配置已变化，请刷新页面")
	}
	if err = writeSafe(path+".chain-backup", prev); err != nil {
		return errors.New("备份失败，已取消保存")
	}
	if err = writeSafe(path, next); err != nil {
		return errors.New("写入失败，请检查目录权限")
	}
	return nil
}

// configuredScript resolves --script <path> / --script=<path> from args, then
// the environment value, so portable or custom installs can point at any
// Clash Verge Script.js.
func configuredScript(args []string, env string) string {
	for i, arg := range args {
		if arg == "--script" && i+1 < len(args) {
			return args[i+1]
		}
		if strings.HasPrefix(arg, "--script=") {
			return strings.TrimPrefix(arg, "--script=")
		}
	}
	return env
}
