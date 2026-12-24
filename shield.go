package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"net"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed route.py
var routeHost string

//go:embed shield.js
var shieldUI string

//go:embed community.js
var communityUI string

//go:embed knowledge.js
var knowledgeUI string

type shieldPrefs struct {
	Primary, Backup, Provider string
	Minutes                   int
	UnmeteredOnly             bool
	IPv6                      bool
}
type shieldRequest struct {
	Interface                       string
	Server, Flags                   string
	Site, Primary, Backup, Provider string
	Minutes                         int
	UnmeteredOnly, IPv6             bool
}
type endpoint struct {
	Name, URL string
	Expected  int
}

var suite = []endpoint{
	{"Apple", "https://www.apple.com/library/test/success.html", 200},
	{"YouTube", "https://www.youtube.com/generate_204", 204},
	{"Discord", "https://discord.com/api/v10/gateway", 200},
	{"GitHub", "https://github.com/robots.txt", 200},
}
var doh = map[string][2]string{
	"Quad9":      {"dns.quad9.net", "9.9.9.9"},
	"Cloudflare": {"cloudflare-dns.com", "1.1.1.1"},
	"Google":     {"dns.google", "8.8.8.8"},
}
var part = regexp.MustCompile("^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$")

func siteName(s string) string {
	s = strings.TrimSpace(s)
	if len(s) == 0 || len(s) > 4096 || strings.ContainsAny(s, "\\\r\n\t") {
		return ""
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, e := url.Parse(s)
	if e != nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || strings.Contains(u.Host, ":") {
		return ""
	}
	h := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	labels := strings.Split(h, ".")
	if len(h) > 253 || len(labels) < 2 || net.ParseIP(h) != nil {
		return ""
	}
	end := labels[len(labels)-1]
	if len(end) < 2 || end[0] < 'a' || end[0] > 'z' {
		return ""
	}
	switch end {
	case "arpa", "internal", "test", "localhost", "home", "lan", "local", "onion", "invalid":
		return ""
	}
	for _, l := range labels {
		if !part.MatchString(l) {
			return ""
		}
	}
	return h
}
func routeAddr(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 300 {
		return ""
	}
	u, e := url.Parse(s)
	if e != nil || u.User != nil || u.Host == "" || u.Path != "" || u.Opaque != "" || strings.ContainsAny(s, "?#\\ \r\n\t") {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	port := u.Port()
	if u.Scheme == "socks5" {
		if host != "127.0.0.1" || port == "" {
			return ""
		}
	} else if u.Scheme == "https" {
		if host != "127.0.0.1" && (host == "" || siteName(host) != host) {
			return ""
		}
		if port == "" {
			if strings.Contains(u.Host, ":") {
				return ""
			}
			port = "443"
		}
	} else {
		return ""
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 || strconv.Itoa(n) != port {
		return ""
	}
	return u.Scheme + "://" + host + ":" + port
}
func routes(r shieldRequest) (string, string, bool) {
	p, b := routeAddr(r.Primary), routeAddr(r.Backup)
	return p, b, p != "" && (strings.TrimSpace(r.Backup) == "" || (b != "" && p != b))
}

type probeResult struct {
	Code, HTTP, Connect int
	DNS, TCP, TLS       float64
	Address, Local      string
}

func (r probeResult) pass(t endpoint) bool {
	return r.Code == 0 && ((t.Expected == 0 && r.HTTP >= 100 && r.HTTP < 400) || r.HTTP == t.Expected)
}
func curlArgs(t endpoint, provider, route string, v6 bool) []string {
	a := []string{"-q", "--silent", "--proto", "=https", "--connect-timeout", "4", "--max-time", "7", "--output", "/dev/null", "--write-out", "%{http_code}|%{http_connect}|%{time_namelookup}|%{time_connect}|%{time_appconnect}|%{remote_ip}|%{local_ip}", "--proxy", route, "--noproxy", ""}
	if strings.HasPrefix(route, "socks5://") {
		a[len(a)-3] = "socks5h://" + strings.TrimPrefix(route, "socks5://")
	}
	if v6 {
		a = append(a, "-6")
	} else if route == "" {
		a = append(a, "-4")
	}
	if p, ok := doh[provider]; ok {
		a = append(a, "--doh-url", "https://"+p[0]+"/dns-query", "--resolve", p[0]+":443:"+p[1])
	}
	if t.Expected == 0 || route != "" {
		a = append(a, "--head")
	}
	return append(a, "--", t.URL)
}

var runProbe = func(ctx context.Context, t endpoint, provider, route string, v6 bool) probeResult {
	return curlProbe(ctx, curlArgs(t, provider, route, v6))
}

func curlProbe(ctx context.Context, args []string) probeResult {
	cmd := exec.CommandContext(ctx, "/usr/bin/curl", args...)
	raw, err := cmd.Output()
	r := probeResult{Code: 0}
	if err != nil {
		var x *exec.ExitError
		if errors.As(err, &x) {
			r.Code = x.ExitCode()
		} else {
			r.Code = -1
		}
	}
	line := strings.Split(strings.TrimSpace(string(raw)), "|")
	if len(line) == 7 {
		r.HTTP, _ = strconv.Atoi(line[0])
		r.Connect, _ = strconv.Atoi(line[1])
		r.DNS, _ = strconv.ParseFloat(line[2], 64)
		r.TCP, _ = strconv.ParseFloat(line[3], 64)
		r.TLS, _ = strconv.ParseFloat(line[4], 64)
		r.Address = line[5]
		r.Local = line[6]
	}
	return r
}

type shieldRow struct {
	Target         endpoint
	System, Secure probeResult
	IPv6           *probeResult
	Provider       string
}
type shieldReport struct {
	Interface string
	Time      int64
	Rows      []shieldRow
}

var jobs struct {
	sync.Mutex
	cancel context.CancelFunc
}

func claim() (context.Context, func(), bool) {
	jobs.Lock()
	defer jobs.Unlock()
	if jobs.cancel != nil {
		return nil, nil, false
	}
	ctx, stop := context.WithCancel(context.Background())
	jobs.cancel = stop
	return ctx, func() { jobs.Lock(); defer jobs.Unlock(); stop(); jobs.cancel = nil }, true
}
func cancelChecks() {
	jobs.Lock()
	defer jobs.Unlock()
	if jobs.cancel != nil {
		jobs.cancel()
	}
}
func compare(ctx context.Context, t endpoint, provider string, v6 bool) shieldRow {
	row := shieldRow{Target: t, Provider: provider}
	var wg sync.WaitGroup
	wg.Go(func() { row.System = runProbe(ctx, t, "", "", false) })
	wg.Go(func() { row.Secure = runProbe(ctx, t, provider, "", false) })
	wg.Wait()
	if v6 && !row.System.pass(t) && ctx.Err() == nil {
		v := runProbe(ctx, t, "", "", true)
		row.IPv6 = &v
	}
	return row
}
func shieldAction(q request) (any, string) {
	var r shieldRequest
	if q.Value != "" && json.Unmarshal([]byte(q.Value), &r) != nil {
		return nil, "invalid"
	}
	if r.Provider == "" {
		r.Provider = "Quad9"
	}
	if _, ok := doh[r.Provider]; !ok {
		return nil, "invalid"
	}
	host := siteName(r.Site)
	p, b, valid := routes(r)
	switch q.Action {
	case "shield-tunnels":
		return listTunnels(), ""
	case "shield-tunnel":
		ips := tunnelIPv4(r.Interface)
		if len(ips) == 0 {
			return nil, "interface"
		}
		ctx, done, ok := claim()
		if !ok {
			return nil, "shield-busy"
		}
		defer done()
		res := tunnelAudit(ctx, r.Interface, ips)
		if ctx.Err() != nil {
			return nil, "cancelled"
		}
		return res, ""
	case "shield-bulletins":
		return bulletinSummary(), ""
	case "shield-totals", "shield-submit":
		if (q.Action == "shield-totals" && r.Flags != "") || (q.Action == "shield-submit" && len(r.Flags) != 4) {
			return nil, "invalid"
		}
		if v, ok := communityRequest(web, r.Server, r.Flags); ok {
			return v, ""
		}
		return nil, "summary"
	case "shield-metered":
		return metered(), ""
	case "shield-stop":
		cancelChecks()
		return true, ""
	case "shield-save", "shield-clear", "shield-options":
		mu.Lock()
		defer mu.Unlock()
		s := settings()
		if q.Action == "shield-options" {
			switch r.Minutes {
			case 0, 5, 15, 30, 60:
			default:
				return nil, "invalid"
			}
			s.Shield.Provider = r.Provider
			s.Shield.Minutes = r.Minutes
			s.Shield.UnmeteredOnly = r.UnmeteredOnly
			s.Shield.IPv6 = r.IPv6
		} else if q.Action == "shield-clear" {
			s.Shield.Primary = ""
			s.Shield.Backup = ""
		} else if valid {
			s.Shield.Primary = p
			s.Shield.Backup = b
		} else {
			return nil, "route"
		}
		if save(s) != nil {
			return nil, "save"
		}
		return true, ""
	case "shield-open":
		if host == "" {
			return nil, "site"
		}
		if !valid {
			return nil, "route"
		}
		payload, _ := json.Marshal([]string{host, p, b, settings().Language})
		cmd := exec.Command("/usr/bin/python3", "-I", "-c", routeHost)
		cmd.Stdin = strings.NewReader(string(payload))
		cmd.Stderr = os.Stderr
		if start(cmd) != nil {
			return nil, "open"
		}
		return true, ""
	case "shield-site", "shield-proxies", "shield-suite", "shield-recover":
	default:
		return nil, "invalid"
	}
	if q.Action != "shield-suite" && host == "" {
		return nil, "site"
	}
	if q.Action == "shield-proxies" && !valid {
		return nil, "route"
	}
	ctx, done, ok := claim()
	if !ok {
		return nil, "shield-busy"
	}
	defer done()
	t := endpoint{host, "https://" + host + "/", 0}
	var result any
	switch q.Action {
	case "shield-proxies":
		a := []string{p}
		if b != "" {
			a = append(a, b)
		}
		v := make([]probeResult, len(a))
		var wg sync.WaitGroup
		for i, proxy := range a {
			wg.Go(func() { v[i] = runProbe(ctx, t, "", proxy, false) })
		}
		wg.Wait()
		result = v
	case "shield-recover":
		v := []probeResult{runProbe(ctx, t, "", "", false)}
		if v[0].pass(t) && ctx.Err() == nil {
			select {
			case <-ctx.Done():
			case <-time.After(time.Second):
				v = append(v, runProbe(ctx, t, "", "", false))
			}
		}
		result = v
	default:
		targets := suite
		if q.Action == "shield-site" {
			targets = []endpoint{t}
		}
		v := make([]shieldRow, len(targets))
		var wg sync.WaitGroup
		for i, item := range targets {
			wg.Go(func() { v[i] = compare(ctx, item, r.Provider, r.IPv6) })
		}
		wg.Wait()
		raw, _ := os.ReadFile("/proc/net/route")
		result = shieldReport{Interface: defaultLink(string(raw)), Time: time.Now().Unix(), Rows: v}
	}
	if ctx.Err() != nil {
		return nil, "cancelled"
	}
	return result, ""
}
func metered() bool {
	// Fail closed when the user requested an unmetered network and no monitor is available.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	v, e := exec.CommandContext(ctx, "/usr/bin/busctl", "--system", "get-property", "org.freedesktop.NetworkManager", "/org/freedesktop/NetworkManager", "org.freedesktop.NetworkManager", "Metered").Output()
	if e != nil {
		return true
	}
	s := strings.ToLower(strings.TrimSpace(string(v)))
	return s != "u 2" && s != "u 4"
}
