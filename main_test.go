package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProxy(t *testing.T) {
	p := processMap{10: names["tg"][0], 20: names["telegram"][0], 30: "other"}
	l := connection{1443, 0, 10, true}
	c := connection{33145, 1443, 20, false}
	for _, f := range []struct {
		table                []connection
		listen, client, busy bool
	}{
		{nil, false, false, false},
		{[]connection{l}, true, false, false},
		{[]connection{l, c}, true, true, false},
		{[]connection{{1443, 0, 30, true}, c}, false, false, true},
		{[]connection{l, {33145, 1443, 30, false}}, true, false, false},
	} {
		r := classify(1443, p, f.table)
		if r.Listening != f.listen || r.Connected != f.client || r.Busy != f.busy {
			t.Fatal(r)
		}
	}
}
func TestPrefsAndTelegram(t *testing.T) {
	prev := cfg
	defer func() { cfg = prev }()
	cfg = t.TempDir()
	p := settings()
	p.Language = "ru"
	if save(p) != nil || settings().Language != "ru" {
		t.Fatal("prefs")
	}
	if proxySettings(p).link() != "" {
		t.Fatal("unexpected link")
	}
	dir := filepath.Join(cfg, "TgWsProxy")
	if os.Mkdir(dir, 0700) != nil {
		t.Fatal("mkdir")
	}
	if os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{"host":"127.0.0.1","port":1443,"secret":"abcdef0123456789abcdef0123456789"}`), 0600) != nil {
		t.Fatal("write")
	}
	if !strings.HasPrefix(proxySettings(p).link(), "tg://proxy?") {
		t.Fatal("missing link")
	}
	p.Port = 1444
	if proxySettings(p).link() != "" {
		t.Fatal("wrong port")
	}
}
func TestGuard(t *testing.T) {
	for _, q := range []request{{Action: "scan"}, {Key: key, App: "unknown", Action: "download"}, {Key: key, Action: "service", App: "zap", Value: "arbitrary"}, {Key: key, Action: "website", App: "tg"}, {Key: key, Action: "port", Value: "65536"}} {
		if _, e := handle(q); e == "" {
			t.Fatal("unrestricted action")
		}
	}
}
