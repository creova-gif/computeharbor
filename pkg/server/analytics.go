package server

import (
	"net/http"
	"strings"
)

// handleAnalyticsSummary returns aggregated job history analytics for the
// requesting org: throughput, observed active compute, step timing, recovery
// latency, and per-GPU breakdowns accumulated in the history store.
func (s *Server) handleAnalyticsSummary(w http.ResponseWriter, r *http.Request) {
	orgID := strings.TrimSpace(r.Header.Get("X-Org-ID"))
	if orgID == "" {
		writeError(w, http.StatusForbidden, "X-Org-ID header is required")
		return
	}
	if s.historyStore == nil {
		writeError(w, http.StatusServiceUnavailable, "history store is not enabled")
		return
	}
	writeJSON(w, http.StatusOK, s.historyStore.Summary(orgID))
}
