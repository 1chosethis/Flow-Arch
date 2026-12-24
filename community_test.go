package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStatusBulletin(t *testing.T) {
	body := `{"status":{"indicator":"none"},"incidents":[]}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, body) }))
	defer srv.Close()
	if v := bulletin(web, srv.URL); v != "ok" {
		t.Fatal(v)
	}
	body = `{"status":{"indicator":"none"},"incidents":[{"status":"investigating"}]}`
	if v := bulletin(web, srv.URL); v != "incident" {
		t.Fatal(v)
	}
	body = `{"status":{}}`
	if v := bulletin(web, srv.URL); v != "unknown" {
		t.Fatal(v)
	}
}
func TestCommunityOptIn(t *testing.T) {
	for _, s := range []string{"https://u:x@a.org", "http://example.org", "https://a.org/x", "https://a.org/?flag", "http://127.0.0.1:9876/#frag"} {
		if v := summaryEndpoint(s); v != "" {
			t.Fatal(v)
		}
	}
	var calls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/summary" {
			t.Fatal(r.URL)
		}
		b, _ := io.ReadAll(r.Body)
		calls = append(calls, string(b))
		fmt.Fprint(w, `{"count":3,"failures":[0,1,1,2]}`)
	}))
	defer srv.Close()
	if _, ok := communityRequest(web, srv.URL, "000000"); ok || len(calls) != 0 {
		t.Fatal("sent invalid flags")
	}
	if v, ok := communityRequest(web, srv.URL, ""); !ok || v.Count != 3 {
		t.Fatal(v)
	}
	if _, ok := communityRequest(web, srv.URL, "0100"); !ok || strings.Join(calls, ";") != ";0100" {
		t.Fatal(calls)
	}
}
