package api

import (
	_ "embed"
	"net/http"
	"strings"
)

// dashboardHTML is the read-only browser dashboard served at "/" in the
// readonly-credentials build. It only reads GET /api/v1/usage.
//
//go:embed dashboard.html
var dashboardHTML []byte

func (h *handler) dashboard(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self' http://127.0.0.1:7823 http://127.0.0.1:7824 http://localhost:7823 http://localhost:7824; frame-ancestors 'none'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(dashboardHTML)
}

// dashboardOrigin reports whether origin is one of this machine's dashboard
// origins, which may read GET /api/v1/usage across the two local instances.
func dashboardOrigin(origin string) bool {
	switch strings.ToLower(origin) {
	case "http://127.0.0.1:7823", "http://127.0.0.1:7824", "http://localhost:7823", "http://localhost:7824":
		return true
	}
	return false
}
