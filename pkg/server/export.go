package server

import (
	"net/http"
	"strings"
	"time"

	"github.com/creova-gif/computeharbor/pkg/history"
	"github.com/creova-gif/computeharbor/pkg/orchestrator"
)

// orgExportFormat versions the export document so consumers can detect
// schema changes.
const orgExportFormat = "computeharbor-export/v1"

// orgExportHistory carries the retained job history for the org when a
// history store is configured; nil/omitted otherwise.
type orgExportHistory struct {
	Enabled bool                          `json:"enabled"`
	Jobs    []history.JobRollup           `json:"jobs,omitempty"`
	Events  map[string][]history.JobEvent `json:"events,omitempty"`
}

// orgExportResponse is the single-call portability export for an org:
// every lease, visible node, and retained history record. See
// docs/legal/DATA_RIGHTS.md — offboarding is "stop the server, copy the
// files"; this endpoint is the API equivalent.
type orgExportResponse struct {
	Format     string                  `json:"format"`
	OrgID      string                  `json:"org_id"`
	ExportedAt time.Time               `json:"exported_at"`
	Jobs       []jobLeaseResponse      `json:"jobs"`
	Nodes      []orchestrator.NodeView `json:"nodes"`
	History    *orgExportHistory       `json:"history,omitempty"`
}

func (s *Server) handleOrgExport(w http.ResponseWriter, r *http.Request) {
	orgID := strings.TrimSpace(r.PathValue("org"))
	reqOrg := strings.TrimSpace(r.Header.Get("X-Org-ID"))
	if reqOrg == "" {
		writeError(w, http.StatusForbidden, "X-Org-ID header is required")
		return
	}
	if reqOrg != orgID {
		writeError(w, http.StatusForbidden, "X-Org-ID does not match export organization")
		return
	}

	leases := s.coord.ListJobs(orgID)
	jobs := make([]jobLeaseResponse, 0, len(leases))
	for _, lease := range leases {
		jobs = append(jobs, toJobLeaseResponse(lease))
	}

	resp := orgExportResponse{
		Format:     orgExportFormat,
		OrgID:      orgID,
		ExportedAt: time.Now().UTC(),
		Jobs:       jobs,
		Nodes:      s.coord.ListNodes(orgID),
	}

	if s.historyStore != nil {
		rollups := s.historyStore.Jobs(orgID)
		hist := &orgExportHistory{Enabled: true, Jobs: rollups}
		if len(rollups) > 0 {
			hist.Events = make(map[string][]history.JobEvent, len(rollups))
			for _, job := range rollups {
				if events := s.historyStore.JobEvents(orgID, job.JobID); len(events) > 0 {
					hist.Events[job.JobID] = events
				}
			}
		}
		resp.History = hist
	}

	writeJSON(w, http.StatusOK, resp)
}
