package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/creova-gif/computeharbor/pkg/cost"
	"github.com/creova-gif/computeharbor/pkg/history"
	"github.com/creova-gif/computeharbor/pkg/orchestrator"
)

func TestOrgExportEndpoint(t *testing.T) {
	coord := orchestrator.NewCoordinator()
	if _, err := coord.SubmitJob("job-x1", "org-exports", cost.GPUH100_80G, 200, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := coord.AssignWorker("job-x1", "node-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := coord.SubmitJob("job-x2", "org-exports", cost.GPUL4, 100, 0); err != nil {
		t.Fatal(err)
	}
	// Other org must not leak.
	if _, err := coord.SubmitJob("job-y1", "org-other", cost.GPUA10G, 50, 0); err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	store, err := history.Open(filepath.Join(dir, "history.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := coord.SubmitJob("job-hist", "org-exports", cost.GPUV100_16G, 10, 0); err != nil {
		t.Fatal(err)
	}
	// Record a history event the way the server would.
	lease, err := coord.GetJob("job-hist")
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Record(lease, "job.submitted"); err != nil {
		t.Fatal(err)
	}

	srv := New(coord).WithHistory(store)

	// Missing X-Org-ID -> 403.
	req := httptest.NewRequest(http.MethodGet, "/v1/orgs/org-exports/export", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without X-Org-ID, got %d", rec.Code)
	}

	// Mismatched org -> 403.
	req = httptest.NewRequest(http.MethodGet, "/v1/orgs/org-exports/export", nil)
	req.Header.Set("X-Org-ID", "org-other")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on org mismatch, got %d", rec.Code)
	}

	// Valid export.
	req = httptest.NewRequest(http.MethodGet, "/v1/orgs/org-exports/export", nil)
	req.Header.Set("X-Org-ID", "org-exports")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var exp struct {
		Format string `json:"format"`
		OrgID  string `json:"org_id"`
		Jobs   []struct {
			JobID string `json:"job_id"`
		} `json:"jobs"`
		History *struct {
			Enabled bool                         `json:"enabled"`
			Events  map[string][]json.RawMessage `json:"events"`
		} `json:"history"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&exp); err != nil {
		t.Fatal(err)
	}
	if exp.Format != orgExportFormat || exp.OrgID != "org-exports" {
		t.Fatalf("bad export envelope: %+v", exp)
	}
	if len(exp.Jobs) != 3 {
		t.Fatalf("expected 3 org jobs, got %d", len(exp.Jobs))
	}
	for _, j := range exp.Jobs {
		if j.JobID == "job-y1" {
			t.Fatal("other org's job leaked into export")
		}
	}
	if exp.History == nil || !exp.History.Enabled {
		t.Fatal("expected history section when store configured")
	}
}

func TestOrgExportWithoutHistory(t *testing.T) {
	coord := orchestrator.NewCoordinator()
	srv := New(coord)

	req := httptest.NewRequest(http.MethodGet, "/v1/orgs/org-empty/export", nil)
	req.Header.Set("X-Org-ID", "org-empty")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var exp orgExportResponse
	if err := json.NewDecoder(rec.Body).Decode(&exp); err != nil {
		t.Fatal(err)
	}
	if exp.History != nil {
		t.Fatal("history should be omitted when no store configured")
	}
	if len(exp.Jobs) != 0 {
		t.Fatalf("expected no jobs, got %d", len(exp.Jobs))
	}
}
