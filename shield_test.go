package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestNormalizeSite(t *testing.T) {
	for in, want := range map[string]string{" https://Example.ORG./a?secret=q#frag ": "example.org", "http://example.org/secret": "example.org", "https://a.local/x": "", "localhost": "", "a.test": "", "foo.123": "", "https://example.org:8443/x": "", "https://u@example.org": "", "https://example.org:/": "", "name.example.com": "name.example.com", "https://127.0.0.1/": "", "file://example.org": "", "https://[::1]/": ""} {
		if got := siteName(in); got != want {
			t.Fatalf("%q: %q != %q", in, got, want)
		}
	}
}
func TestRoutesAreExplicit(t *testing.T) {
	for in, want := range map[string]string{"https://EXAMPLE.org": "https://example.org:443", "socks5://127.0.0.1:1080": "socks5://127.0.0.1:1080", "https://proxy.example.org/": "", "http://example.org": "", "https://x:y@example.org": "", "socks5://example.org:80": "", "socks5://127.0.0.1": "", "https://example.org:0": "", "https://example.org?#": "", "https://example.org:": "", "https://example.org:00080": ""} {
		if got := routeAddr(in); got != want {
			t.Fatalf("%q: %q", in, got)
		}
	}
	_, _, ok := routes(shieldRequest{Primary: "https://EXAMPLE.org", Backup: "https://example.org:443"})
	if ok {
		t.Fatal("duplicate routes")
	}
	a := curlArgs(endpoint{"example.org", "https://example.org/", 0}, "", "socks5://127.0.0.1:1080", false)
	for i, x := range a {
		if x == "--proxy" && a[i+1] != "socks5h://127.0.0.1:1080" {
			t.Fatal(a)
		}
	}
	if !strings.Contains(strings.Join(a, "|"), "--noproxy||--head") || a[0] != "-q" {
		t.Fatal(a)
	}
}
func TestShieldIPC(t *testing.T) {
	oldcfg, oldprobe := cfg, runProbe
	cfg = t.TempDir()
	defer func() { cfg = oldcfg; runProbe = oldprobe }()
	query := func(act string, r shieldRequest) response {
		b, _ := json.Marshal(r)
		s := answer(request{Key: key, Action: "shield-" + act, Value: string(b)})
		var v response
		if json.Unmarshal([]byte(s), &v) != nil {
			t.Fatal(s)
		}
		return v
	}
	if q := query("save", shieldRequest{Primary: "https://proxy.example.org"}); q.Error != "" || settings().Shield.Primary != "https://proxy.example.org:443" {
		t.Fatal(q)
	}
	query("clear", shieldRequest{})
	if settings().Shield.Primary != "" {
		t.Fatal("not cleared")
	}
	if q := query("options", shieldRequest{Minutes: 42}); q.Error == "" {
		t.Fatal("schedule accepted")
	}
	if q := query("site", shieldRequest{Site: "127.0.0.1"}); q.Error != "site" {
		t.Fatal(q)
	}
	runProbe = func(ctx context.Context, t endpoint, p, r string, ipv6 bool) probeResult {
		return probeResult{HTTP: 200}
	}
	if q := query("suite", shieldRequest{}); q.Error != "" || len(q.Data.(map[string]any)["Rows"].([]any)) != 4 {
		t.Fatal(q)
	}
	if q := query("recover", shieldRequest{Site: "https://Go.dev/private"}); q.Error != "" || len(q.Data.([]any)) != 2 {
		t.Fatal(q)
	}
	runProbe = func(ctx context.Context, t endpoint, p, r string, v6 bool) probeResult { return probeResult{HTTP: 503} }
	if q := query("recover", shieldRequest{Site: "go.dev"}); len(q.Data.([]any)) != 1 {
		t.Fatal(q)
	}
	started := make(chan bool, 8)
	runProbe = func(ctx context.Context, t endpoint, p, r string, v6 bool) probeResult {
		started <- true
		<-ctx.Done()
		return probeResult{Code: -1}
	}
	result := make(chan response, 1)
	go func() { result <- query("suite", shieldRequest{}) }()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("didn't start")
	}
	if q := query("suite", shieldRequest{}); q.Error != "shield-busy" {
		t.Fatal(q)
	}
	query("stop", shieldRequest{})
	select {
	case v := <-result:
		if v.Error != "cancelled" {
			t.Fatal(v)
		}
	case <-time.After(time.Second):
		t.Fatal("didn't stop")
	}
	doc := html(false)
	for _, s := range []string{"shield-home", "function shieldHome", "function shieldRun", key} {
		if !strings.Contains(doc, s) {
			t.Error(s)
		}
	}
	if strings.Contains(doc, "/* SHIELD_SCRIPT */") {
		t.Fatal("missing injected UI")
	}
}
