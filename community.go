package main

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

func bulletin(client *http.Client, addr string) string {
	r, e := client.Get(addr)
	if e != nil {
		return "unknown"
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return "unknown"
	}
	var data struct {
		Status    struct{ Indicator string }
		Incidents *[]struct{ Status string }
	}
	if json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&data) != nil || data.Incidents == nil {
		return "unknown"
	}
	switch data.Status.Indicator {
	case "minor", "major", "critical", "maintenance":
		return "incident"
	case "none":
		for _, v := range *data.Incidents {
			if v.Status != "resolved" {
				return "incident"
			}
		}
		return "ok"
	}
	return "unknown"
}
func bulletinSummary() map[string]string {
	var gh, dc string
	var wg sync.WaitGroup
	wg.Go(func() { gh = bulletin(web, "https://www.githubstatus.com/api/v2/summary.json") })
	wg.Go(func() { dc = bulletin(web, "https://discordstatus.com/api/v2/summary.json") })
	wg.Wait()
	return map[string]string{"GitHub": gh, "Discord": dc}
}

type totals struct {
	Count    int   `json:"count"`
	Failures []int `json:"failures"`
}

func summaryEndpoint(raw string) string {
	if len(raw) > 512 || strings.ContainsAny(raw, "?#\\ \t\r\n") {
		return ""
	}
	u, e := url.Parse(raw)
	if e != nil || u.User != nil || u.Host == "" || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
		return ""
	}
	h := u.Hostname()
	if !((u.Scheme == "http" && h == "127.0.0.1") || (u.Scheme == "https" && (siteName(h) == h || net.ParseIP(h) != nil))) {
		return ""
	}
	u.Path = "/v1/summary"
	return u.String()
}
func communityRequest(client *http.Client, raw, flags string) (totals, bool) {
	var t totals
	target := summaryEndpoint(raw)
	if target == "" {
		return t, false
	}
	method := "GET"
	if flags != "" {
		if len(flags) != 4 || strings.Trim(flags, "01") != "" {
			return t, false
		}
		method = "POST"
	}
	req, e := http.NewRequest(method, target, strings.NewReader(flags))
	if e != nil {
		return t, false
	}
	if flags != "" {
		req.Header.Set("Content-Type", "text/plain")
	}
	res, e := client.Do(req)
	if e != nil {
		return t, false
	}
	defer res.Body.Close()
	var wire struct {
		Count    *int  `json:"count"`
		Failures []int `json:"failures"`
	}
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 8192)).Decode(&wire) != nil || wire.Count == nil {
		return t, false
	}
	t.Count, t.Failures = *wire.Count, wire.Failures
	if len(t.Failures) != 4 || (t.Count != 0 && (t.Count < 3 || t.Count > 10000)) {
		return totals{}, false
	}
	for _, n := range t.Failures {
		if n < 0 || n > t.Count {
			return totals{}, false
		}
	}
	return t, true
}
