package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestReadOnlyDashboardServedOnLoopbackOnly(t *testing.T) {
	readOnlyBuild = true
	t.Cleanup(func() { readOnlyBuild = false })
	h := &handler{}
	get := func(host string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "http://"+host+"/", nil)
		req.Host = host
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	if rec := get("127.0.0.1:7823"); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "<title>Headroom</title>") ||
		!strings.Contains(rec.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Fatalf("loopback dashboard: %d %q", rec.Code, rec.Header())
	}
	if rec := get("rebind.example:7823"); rec.Code != http.StatusForbidden {
		t.Fatalf("foreign host dashboard: %d", rec.Code)
	}
}

func TestDashboardOriginAllowlist(t *testing.T) {
	for origin, want := range map[string]bool{"http://127.0.0.1:7823": true, "http://localhost:7824": true,
		"http://127.0.0.1:9999": false, "https://127.0.0.1:7823": false, "http://evil.com": false, "null": false, "": false} {
		if got := dashboardOrigin(origin); got != want {
			t.Errorf("dashboardOrigin(%q) = %v, want %v", origin, got, want)
		}
	}
}
