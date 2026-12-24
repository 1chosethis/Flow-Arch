package main

import (
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed ui.html
var ui string

const version = "2.0.0"

var cfg, _ = os.UserConfigDir()
var home, _ = os.UserHomeDir()
var key = rand.Text()
var repos = map[string]string{"happ": "Happ-proxy/happ-desktop", "tg": "Flowseal/tg-ws-proxy", "zap": zapRepo}

type request struct {
	ID                      int
	Key, Action, App, Value string
}
type response struct {
	ID    int
	Data  any
	Error string
}
type prefs struct {
	Shield   shieldPrefs
	Language string
	Port     int
	Paths    map[string]string
}
type status struct {
	Installed, Running, Service, Listening, Connected, Busy bool
	Port                                                    int
	Path                                                    string
}
type snapshot struct {
	OS, Version string
	Apps        map[string]status
	Settings    prefs
	Auto        bool
}
type connection struct {
	local, remote, pid int
	listen             bool
}
type processMap map[int]string

var mu sync.Mutex

func conf() string { return filepath.Join(cfg, "Flow", "desktop.json") }
func read(path string, obj any) bool {
	f, e := os.Open(path)
	if e != nil {
		return false
	}
	defer f.Close()
	return json.NewDecoder(io.LimitReader(f, 1<<20)).Decode(obj) == nil
}
func settings() prefs {
	var p prefs
	if !read(conf(), &p) {
		p = prefs{}
	}
	if p.Paths == nil {
		p.Paths = map[string]string{}
	}
	return p
}
func save(p prefs) error {
	dir := filepath.Dir(conf())
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, e := os.CreateTemp(dir, "settings")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	e = json.NewEncoder(f).Encode(p)
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(f.Name(), conf())
}

type proxy struct {
	Host, Secret string
	Port         int
}

func proxySettings(p prefs) proxy {
	var v proxy
	dir := filepath.Join(cfg, "TgWsProxy")
	if f := locate("tg", p); f != "" {
		portable := filepath.Join(filepath.Dir(f), "TgWsProxy_data")
		if info, err := os.Stat(portable); err == nil && info.IsDir() {
			dir = portable
		}
	}
	if !read(filepath.Join(dir, "config.json"), &v) {
		v = proxy{}
	}
	if p.Port > 0 && p.Port <= 65535 && p.Port != v.Port {
		v = proxy{Port: p.Port}
	}
	if v.Port < 1 || v.Port > 65535 {
		v = proxy{Port: 1443}
	}
	return v
}
func (v proxy) link() string {
	raw, e := hex.DecodeString(v.Secret)
	if e != nil || len(raw) != 16 || v.Port < 1 || v.Port > 65535 {
		return ""
	}
	switch v.Host {
	case "127.0.0.1", "0.0.0.0", "localhost", "":
	default:
		return ""
	}
	values := url.Values{"server": {"127.0.0.1"}, "port": {strconv.Itoa(v.Port)}, "secret": {"dd" + v.Secret}}
	return "tg://proxy?" + values.Encode()
}
func regular(s string) bool {
	if !filepath.IsAbs(s) {
		return false
	}
	f, e := os.Stat(s)
	return e == nil && f.Mode().IsRegular() && (runtime.GOOS == "windows" || f.Mode()&0111 != 0)
}
func is(name, app string) bool {
	name = strings.ToLower(filepath.Base(name))
	for _, alias := range names[app] {
		if strings.ToLower(alias) == name {
			return true
		}
	}
	return false
}
func locate(app string, p prefs) string {
	if path := p.Paths[app]; is(path, app) && regular(path) {
		return path
	}
	for _, d := range folders(app) {
		for _, n := range names[app] {
			path := filepath.Join(d, n)
			if regular(path) {
				return path
			}
		}
	}
	return ""
}
func classify(port int, procs processMap, table []connection) status {
	v := status{Port: port}
	for _, c := range table {
		if c.local == port && c.listen {
			if is(procs[c.pid], "tg") {
				v.Listening = true
			} else {
				v.Busy = true
			}
		}
	}
	if v.Listening {
		v.Busy = false
		for _, c := range table {
			if c.remote == port && is(procs[c.pid], "telegram") {
				v.Connected = true
				break
			}
		}
	}
	return v
}
func scan(p prefs) snapshot {
	procs, table := processes()
	result := snapshot{runtime.GOOS, version, map[string]status{}, p, autostart()}
	for app := range repos {
		v := status{}
		if app == "tg" {
			v = classify(proxySettings(p).Port, procs, table)
		}
		if app == "zap" {
			v.Service, v.Running = service("")
		}
		v.Path = locate(app, p)
		for _, name := range procs {
			if is(name, app) {
				v.Running = true
				break
			}
		}
		v.Installed = v.Service || v.Running || v.Path != ""
		result.Apps[app] = v
	}
	return result
}

var web = &http.Client{Timeout: 7 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}

func latest(repo string) string {
	r, e := web.Get("https://api.github.com/repos/" + repo + "/releases/latest")
	if e != nil {
		return ""
	}
	defer r.Body.Close()
	var v struct {
		Tag string `json:"tag_name"`
	}
	if r.StatusCode != 200 || json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&v) != nil || len(v.Tag) > 50 {
		return ""
	}
	return v.Tag
}
func reachable(site string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", site, nil)
	res, e := web.Do(req)
	if e != nil {
		return false
	}
	defer res.Body.Close()
	return res.StatusCode == 200 || res.StatusCode == 204
}
func handle(q request) (any, string) {
	if q.Key != key {
		return nil, "invalid"
	}
	if strings.HasPrefix(q.Action, "shield-") {
		if q.App != "" {
			return nil, "invalid"
		}
		return shieldAction(q)
	}
	repo, known := repos[q.App]
	if !known && q.App != "" {
		return nil, "invalid"
	}
	switch q.Action {
	case "versions":
		out := map[string]string{}
		var l sync.Mutex
		var wg sync.WaitGroup
		for k, v := range repos {
			wg.Go(func() { tag := latest(v); l.Lock(); out[k] = tag; l.Unlock() })
		}
		wg.Wait()
		return out, ""
	case "check":
		if !known {
			return nil, "invalid"
		}
		v := scan(settings()).Apps[q.App]
		results := map[string]bool{}
		if q.App == "happ" && v.Running {
			results["Apple"] = reachable("https://www.apple.com/library/test/success.html")
		}
		if q.App == "zap" && v.Running {
			discord := make(chan bool, 1)
			go func() { discord <- reachable("https://discord.com/api/v10/gateway") }()
			results["YouTube"] = reachable("https://www.youtube.com/generate_204")
			results["Discord"] = <-discord
		}
		return map[string]any{"state": v, "tests": results}, ""
	}
	mu.Lock()
	defer mu.Unlock()
	p := settings()
	switch q.Action {
	case "scan":
		return scan(p), ""
	case "language":
		if q.Value != "ru" && q.Value != "en" && q.Value != "" {
			return nil, "invalid"
		}
		p.Language = q.Value
	case "path":
		if !known || q.App == "zap" {
			return nil, "invalid"
		}
		path := strings.Trim(strings.TrimSpace(q.Value), "\"")
		if path != "" && (!regular(path) || !is(path, q.App)) {
			return nil, "path"
		}
		p.Paths[q.App] = path
	case "port":
		n, e := strconv.Atoi(q.Value)
		if e != nil || n < 0 || n > 65535 {
			return nil, "port"
		}
		p.Port = n
	case "auto":
		if err := setAuto(q.Value == "on"); err != nil {
			return nil, "auto"
		}
		return true, ""
	case "website":
		if q.App == "happ" && external("https://www.happ.su/main") == nil {
			return true, ""
		}
		return nil, "open"
	case "download":
		if known && external("https://github.com/"+repo+"/releases/latest") == nil {
			return true, ""
		}
		return nil, "open"
	case "open":
		if !known || q.App == "zap" {
			return nil, "invalid"
		}
		file := locate(q.App, p)
		if file == "" || launch(file) != nil {
			return nil, "path"
		}
		return true, ""
	case "telegram":
		link := proxySettings(p).link()
		if link == "" || !scan(p).Apps["tg"].Listening {
			return nil, "link"
		}
		if external(link) != nil {
			return nil, "open"
		}
		return true, ""
	case "service":
		if q.App != "zap" || (q.Value != "start" && q.Value != "stop" && q.Value != "restart") {
			return nil, "invalid"
		}
		ok, _ := service(q.Value)
		if !ok {
			return nil, "service"
		}
		return true, ""
	case "pin", "unpin":
		if !waybar(q.Action) {
			return nil, "pin"
		}
		return true, ""
	default:
		return nil, "invalid"
	}
	if save(p) != nil {
		return nil, "save"
	}
	return true, ""
}
func html(panel bool) string {
	doc := strings.ReplaceAll(strings.Replace(ui, "/* SHIELD_SCRIPT */", shieldUI+"\n"+communityUI+"\n"+knowledgeUI, 1), "@PLATFORM@", runtime.GOOS)
	doc = strings.ReplaceAll(doc, "@TOKEN@", key)
	return strings.ReplaceAll(doc, "@MODE@", map[bool]string{true: "panel", false: "normal"}[panel])
}
func answer(q request) string {
	d, err := handle(q)
	b, _ := json.Marshal(response{q.ID, d, err})
	return string(b)
}
func main() {
	if len(os.Args) > 1 && os.Args[1] == "--version" {
		fmt.Println("Flow", version)
		return
	}
	run()
}
