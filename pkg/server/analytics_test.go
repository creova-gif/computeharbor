package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/creova-gif/computeharbor/pkg/cost"
	"github.com/creova-gif/computeharbor/pkg/history"
	"github.com/creova-gif/computeharbor/pkg/orchestrator"
)

func TestAnalyticsSummaryEndpoint(t *testing.T) {
	coord := orchestrator.NewCoordinator()
	srv := New(coord)

	// History disabled -> 503.
	req := httptest.NewRequest(http.MethodGet, "/v1/analytics/summary", nil)
	req.Header.Set("X-Org-ID", "org-a")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 without history store, got %d", rec.Code)
	}

	store, err := history.Open(filepath.Join(t.TempDir(), "history.jsonl"))
	if err != nil {
		t.Fatalf("open history: %v", err)
	}
	defer store.Close()
	srv.WithHistory(store)

	// Drive a job through the API so handlers record history.
	submit := httptest.NewRequest(http.MethodPost, "/v1/jobs", strings.NewReader(
		`{"job_id":"job-1","org_id":"org-a","gpu":"nvidia-h100-80gb","target_steps":10,"max_preemptions":2}`))
	submit.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, submit)
	if rec.Code != http.StatusCreated {
		t.Fatalf("submit: %d %s", rec.Code, rec.Body.String())
	}

	assign := httptest.NewRequest(http.MethodPost, "/v1/jobs/job-1/assign",
		strings.NewReader(`{"worker_node_id":"node-1"}`))
	assign.Header.Set("Content-Type", "application/json")
	assign.Header.Set("X-Org-ID", "org-a")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, assign)
	if rec.Code != http.StatusOK {
		t.Fatalf("assign: %d %s", rec.Code, rec.Body.String())
	}

	hb := httptest.NewRequest(http.MethodPost, "/v1/jobs/job-1/heartbeat",
		strings.NewReader(`{"worker_node_id":"node-1","telemetry":{"step":5,"loss":0.4,"step_time_ms":900,"train_elapsed_sec":4.5}}`))
	hb.Header.Set("Content-Type", "application/json")
	hb.Header.Set("X-Org-ID", "org-a")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, hb)
	if rec.Code != http.StatusOK {
		t.Fatalf("heartbeat: %d %s", rec.Code, rec.Body.String())
	}

	// Missing org header -> 403.
	req = httptest.NewRequest(http.MethodGet, "/v1/analytics/summary", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without X-Org-ID, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/v1/analytics/summary", nil)
	req.Header.Set("X-Org-ID", "org-a")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var sum history.Summary
	if err := json.Unmarshal(rec.Body.Bytes(), &sum); err != nil {
		t.Fatalf("decode summary: %v", err)
	}
	if sum.TotalJobs != 1 {
		t.Fatalf("expected 1 job, got %d", sum.TotalJobs)
	}
	if sum.AvgStepTimeMs != 900 {
		t.Fatalf("expected avg step 900ms, got %f", sum.AvgStepTimeMs)
	}
	if sum.GPUBreakdown[string(cost.GPUH100_80G)].Jobs != 1 {
		t.Fatalf("expected GPU breakdown entry, got %+v", sum.GPUBreakdown)
	}
}
