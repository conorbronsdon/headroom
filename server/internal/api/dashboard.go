package api

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"io"
	"net/http"
	"time"
)

// dashboardHTML is the read-only browser dashboard served at "/" in the
// readonly-credentials build. It reads only same-origin GET /api/v1/usage and
// GET /api/v1/peer-usage; there is no cross-origin access.
//
//go:embed dashboard.html
var dashboardHTML []byte

// peerUsageURL is the second local instance (second Grok/Gemini account). It is
// fixed: the browser never chooses what this server fetches.
var peerUsageURL = "http://127.0.0.1:7824/api/v1/usage"

var peerClient = &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func (h *handler) dashboard(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(dashboardHTML)
}

// peerUsage relays the second instance's usage list. Anything other than a
// 200 JSON array (instance down, error, oversize) becomes an empty list.
func (h *handler) peerUsage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, peerUsageURL, nil)
	if err == nil {
		req.Host = "127.0.0.1:7824"
		if resp, err := peerClient.Do(req); err == nil {
			defer resp.Body.Close()
			body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
			var list []json.RawMessage
			if err == nil && resp.StatusCode == http.StatusOK && json.Unmarshal(bytes.TrimSpace(body), &list) == nil {
				_ = json.NewEncoder(w).Encode(list)
				return
			}
		}
	}
	_, _ = w.Write([]byte("[]\n"))
}
