package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestReadOnlyBuildRefusesForeignHostAndProviderRoutes(t *testing.T) {
	readOnlyBuild = true
	t.Cleanup(func() { readOnlyBuild = false })
	h := &handler{}
	cases := []struct {
		host, method, path string
		want               int
	}{
		{"attacker.example:7823", http.MethodGet, "/api/v1/usage", http.StatusForbidden},
		{"127.0.0.1:7823", http.MethodPost, "/api/v1/providers/claude/reset", http.StatusForbidden},
		{"localhost:7823", http.MethodPost, "/api/v1/providers/codex/reset/automatic", http.StatusForbidden},
		{"[::1]:7823", http.MethodPut, "/api/v1/providers/cursor/credentials", http.StatusForbidden},
		{"127.0.0.1:7823", http.MethodGet, "/api/v1/nope", http.StatusNotFound},
	}
	for _, c := range cases {
		req := httptest.NewRequest(c.method, "http://"+c.host+c.path, nil)
		req.Host = c.host
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Errorf("%s %s Host=%s: got %d, want %d", c.method, c.path, c.host, rec.Code, c.want)
		}
	}
}

func TestLoopbackHost(t *testing.T) {
	for host, want := range map[string]bool{"127.0.0.1": true, "localhost:7823": true, "[::1]:7823": true, "LOCALHOST": true,
		"headroom": false, "127.0.0.1.nip.io": false, "evil.com": false, "": false} {
		if got := loopbackHost(host); got != want {
			t.Errorf("loopbackHost(%q) = %v, want %v", host, got, want)
		}
	}
}
