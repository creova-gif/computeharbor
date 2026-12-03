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

func TestAnalyticsForecastEndpoint(t *testing.T) {
	coord := orchestrator.NewCoordinator()
	srv := New(coord)

	store, err := history.Open(filepath.Join(t.TempDir(), "history.jsonl"))
	if err != nil {
		t.Fatalf("open history: %v", err)
	}
	defer store.Close()
	srv.WithHistory(store)

	forecast := func() forecastView {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, "/v1/analytics/forecast", nil)
		req.Header.Set("X-Org-ID", "org-a")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("forecast: %d %s", rec.Code, rec.Body.String())
		}
		var v forecastView
		if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
			t.Fatalf("decode forecast: %v", err)
		}
		return v
	}

	// Submit a job and register a node with capacity for it.
	submit := httptest.NewRequest(http.MethodPost, "/v1/jobs", strings.NewReader(
		`{"job_id":"job-f1","org_id":"org-a","gpu":"nvidia-h100-80gb","target_steps":10,"max_preemptions":2}`))
	submit.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, submit)
	if rec.Code != http.StatusCreated {
		t.Fatalf("submit: %d %s", rec.Code, rec.Body.String())
	}

	reg := httptest.NewRequest(http.MethodPost, "/v1/nodes", strings.NewReader(
		`{"node_id":"node-f1","org_id":"org-a","gpus":[{"gpu":"nvidia-h100-80gb","count":2}]}`))
	reg.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, reg)
	if rec.Code != http.StatusCreated && rec.Code != http.StatusOK {
		t.Fatalf("register node: %d %s", rec.Code, rec.Body.String())
	}

	// Queued job: capacity answer shows demand vs free units; no ETA yet.
	v := forecast()
	if len(v.Capacity) != 1 {
		t.Fatalf("expected 1 capacity row, got %+v", v.Capacity)
	}
	cap := v.Capacity[0]
	if cap.GPU != "nvidia-h100-80gb" || cap.QueuedJobs != 1 || cap.FreeUnits != 2 || !cap.FitsQueued {
		t.Fatalf("unexpected capacity row: %+v", cap)
	}
	if len(v.Jobs) != 1 || v.Jobs[0].EtaSec != nil {
		t.Fatalf("expected queued job without ETA, got %+v", v.Jobs)
	}

	// Assign + heartbeat with telemetry -> measured ETA.
	assign := httptest.NewRequest(http.MethodPost, "/v1/jobs/job-f1/assign",
		strings.NewReader(`{"worker_node_id":"node-f1"}`))
	assign.Header.Set("Content-Type", "application/json")
	assign.Header.Set("X-Org-ID", "org-a")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, assign)
	if rec.Code != http.StatusOK {
		t.Fatalf("assign: %d %s", rec.Code, rec.Body.String())
	}
	hb := httptest.NewRequest(http.MethodPost, "/v1/jobs/job-f1/heartbeat",
		strings.NewReader(`{"worker_node_id":"node-f1","telemetry":{"step":4,"step_time_ms":1000,"train_elapsed_sec":4}}`))
	hb.Header.Set("Content-Type", "application/json")
	hb.Header.Set("X-Org-ID", "org-a")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, hb)
	if rec.Code != http.StatusOK {
		t.Fatalf("heartbeat: %d %s", rec.Code, rec.Body.String())
	}

	v = forecast()
	if len(v.Jobs) != 1 {
		t.Fatalf("expected 1 forecast job, got %+v", v.Jobs)
	}
	fj := v.Jobs[0]
	if fj.StepTimeSource != "measured" || fj.StepTimeMs != 1000 {
		t.Fatalf("expected measured 1000ms step, got %+v", fj)
	}
	if fj.RemainingSteps != 6 || fj.EtaSec == nil || *fj.EtaSec != 6.0 {
		t.Fatalf("expected 6s ETA for 6 remaining steps, got %+v", fj)
	}
	if fj.PredictedTotalSec == nil || *fj.PredictedTotalSec <= 0 {
		t.Fatalf("expected predicted total, got %+v", fj)
	}
	g := v.GPUStats["nvidia-h100-80gb"]
	if g.Jobs != 1 || g.AvgStepTimeMs != 1000 {
		t.Fatalf("expected gpu stats with avg step 1000, got %+v", g)
	}

	// Without history store the endpoint still answers (jobs + capacity only).
	srv2 := New(orchestrator.NewCoordinator())
	req := httptest.NewRequest(http.MethodGet, "/v1/analytics/forecast", nil)
	req.Header.Set("X-Org-ID", "org-a")
	rec = httptest.NewRecorder()
	srv2.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("forecast without history: %d %s", rec.Code, rec.Body.String())
	}
	var v2 forecastView
	if err := json.Unmarshal(rec.Body.Bytes(), &v2); err != nil {
		t.Fatalf("decode forecast2: %v", err)
	}
	if v2.HistoryEnabled || v2.GPUStats != nil {
		t.Fatalf("expected history disabled, got %+v", v2)
	}

	// Missing org header -> 403.
	req = httptest.NewRequest(http.MethodGet, "/v1/analytics/forecast", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without X-Org-ID, got %d", rec.Code)
	}
}
