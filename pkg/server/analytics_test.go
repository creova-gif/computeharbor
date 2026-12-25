package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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

	// Second job on the same node (count=2 leaves one free unit) with a very
	// different step time -> pooled per-SKU stddev -> eta_sec_upper via the
	// GPU fallback (each job has only one step-time sample).
	submit2 := httptest.NewRequest(http.MethodPost, "/v1/jobs", strings.NewReader(
		`{"job_id":"job-f2","org_id":"org-a","gpu":"nvidia-h100-80gb","target_steps":10,"max_preemptions":2}`))
	submit2.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, submit2)
	if rec.Code != http.StatusCreated {
		t.Fatalf("submit2: %d %s", rec.Code, rec.Body.String())
	}
	assign2 := httptest.NewRequest(http.MethodPost, "/v1/jobs/job-f2/assign",
		strings.NewReader(`{"worker_node_id":""}`))
	assign2.Header.Set("Content-Type", "application/json")
	assign2.Header.Set("X-Org-ID", "org-a")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, assign2)
	if rec.Code != http.StatusOK {
		t.Fatalf("auto-assign2: %d %s", rec.Code, rec.Body.String())
	}
	hb2 := httptest.NewRequest(http.MethodPost, "/v1/jobs/job-f2/heartbeat",
		strings.NewReader(`{"worker_node_id":"node-f1","telemetry":{"step":5,"step_time_ms":3000,"train_elapsed_sec":15}}`))
	hb2.Header.Set("Content-Type", "application/json")
	hb2.Header.Set("X-Org-ID", "org-a")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, hb2)
	if rec.Code != http.StatusOK {
		t.Fatalf("heartbeat2: %d %s", rec.Code, rec.Body.String())
	}

	v = forecast()
	if len(v.Jobs) != 2 {
		t.Fatalf("expected 2 forecast jobs, got %+v", v.Jobs)
	}
	var f1 *forecastJobView
	for i := range v.Jobs {
		if v.Jobs[i].JobID == "job-f1" {
			f1 = &v.Jobs[i]
		}
	}
	if f1 == nil || f1.EtaSecUpper == nil || *f1.EtaSecUpper <= *f1.EtaSec {
		t.Fatalf("expected eta_sec_upper > eta_sec, got %+v", f1)
	}
	if f1.StepTimeStdMs <= 0 {
		t.Fatalf("expected pooled step std, got %+v", f1)
	}
	// Pooled samples {1000, 3000}: mean 2000, std 1000.
	wantStd := 1000.0
	if f1.StepTimeStdMs != wantStd {
		t.Fatalf("expected std %v, got %v", wantStd, f1.StepTimeStdMs)
	}
	if v.GPUStats["nvidia-h100-80gb"].StepTimeStdMs != wantStd {
		t.Fatalf("expected gpu std %v, got %+v", wantStd, v.GPUStats["nvidia-h100-80gb"])
	}
	if v.Demand == nil || v.Demand.Submits24h != 2 || v.Demand.Submits1h != 2 {
		t.Fatalf("expected 2 submits in demand windows, got %+v", v.Demand)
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

func TestAnalyticsProfilesEndpoint(t *testing.T) {
	coord := orchestrator.NewCoordinator()
	srv := New(coord)

	// 503 without history store.
	req := httptest.NewRequest(http.MethodGet, "/v1/analytics/profiles", nil)
	req.Header.Set("X-Org-ID", "org-a")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 without history, got %d", rec.Code)
	}

	store, err := history.Open(filepath.Join(t.TempDir(), "history.jsonl"))
	if err != nil {
		t.Fatalf("open history: %v", err)
	}
	defer store.Close()
	srv.WithHistory(store)

	// Drive a job with telemetry so the SKU accumulates step samples.
	for _, tc := range []struct{ id, node string }{{"job-p1", "node-p1"}} {
		submit := httptest.NewRequest(http.MethodPost, "/v1/jobs", strings.NewReader(
			`{"job_id":"`+tc.id+`","org_id":"org-a","gpu":"nvidia-a100-80gb","target_steps":10,"max_preemptions":1}`))
		submit.Header.Set("Content-Type", "application/json")
		rec = httptest.NewRecorder()
		srv.ServeHTTP(rec, submit)
		if rec.Code != http.StatusCreated {
			t.Fatalf("submit: %d %s", rec.Code, rec.Body.String())
		}
		assign := httptest.NewRequest(http.MethodPost, "/v1/jobs/"+tc.id+"/assign",
			strings.NewReader(`{"worker_node_id":"`+tc.node+`"}`))
		assign.Header.Set("Content-Type", "application/json")
		assign.Header.Set("X-Org-ID", "org-a")
		rec = httptest.NewRecorder()
		srv.ServeHTTP(rec, assign)
		if rec.Code != http.StatusOK {
			t.Fatalf("assign: %d %s", rec.Code, rec.Body.String())
		}
		hb := httptest.NewRequest(http.MethodPost, "/v1/jobs/"+tc.id+"/heartbeat",
			strings.NewReader(`{"worker_node_id":"`+tc.node+`","telemetry":{"step":5,"step_time_ms":640,"train_elapsed_sec":3.2}}`))
		hb.Header.Set("Content-Type", "application/json")
		hb.Header.Set("X-Org-ID", "org-a")
		rec = httptest.NewRecorder()
		srv.ServeHTTP(rec, hb)
		if rec.Code != http.StatusOK {
			t.Fatalf("heartbeat: %d %s", rec.Code, rec.Body.String())
		}
	}

	// A second job on a pool-labeled node produces a per-pool profile.
	reg := httptest.NewRequest(http.MethodPost, "/v1/nodes", strings.NewReader(
		`{"node_id":"node-p2","org_id":"org-a","gpus":[{"gpu":"nvidia-a100-80gb","count":1}],"labels":{"provider":"aws","region":"us-east-1"}}`))
	reg.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, reg)
	if rec.Code != http.StatusCreated && rec.Code != http.StatusOK {
		t.Fatalf("register node: %d %s", rec.Code, rec.Body.String())
	}
	submit := httptest.NewRequest(http.MethodPost, "/v1/jobs", strings.NewReader(
		`{"job_id":"job-p2","org_id":"org-a","gpu":"nvidia-a100-80gb","target_steps":10,"max_preemptions":1}`))
	submit.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, submit)
	if rec.Code != http.StatusCreated {
		t.Fatalf("submit2: %d %s", rec.Code, rec.Body.String())
	}
	assign := httptest.NewRequest(http.MethodPost, "/v1/jobs/job-p2/assign",
		strings.NewReader(`{"worker_node_id":"node-p2"}`))
	assign.Header.Set("Content-Type", "application/json")
	assign.Header.Set("X-Org-ID", "org-a")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, assign)
	if rec.Code != http.StatusOK {
		t.Fatalf("assign2: %d %s", rec.Code, rec.Body.String())
	}
	hb := httptest.NewRequest(http.MethodPost, "/v1/jobs/job-p2/heartbeat",
		strings.NewReader(`{"worker_node_id":"node-p2","telemetry":{"step":7,"step_time_ms":700,"train_elapsed_sec":4.9}}`))
	hb.Header.Set("Content-Type", "application/json")
	hb.Header.Set("X-Org-ID", "org-a")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, hb)
	if rec.Code != http.StatusOK {
		t.Fatalf("heartbeat2: %d %s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/v1/analytics/profiles", nil)
	req.Header.Set("X-Org-ID", "org-a")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("profiles: %d %s", rec.Code, rec.Body.String())
	}

	// The emitted document must round-trip through cost.LoadProfiles and
	// feed LookupGPU (the per-GPU ranking aggregation path).
	set, err := cost.LoadProfiles(bytes.NewReader(rec.Body.Bytes()))
	if err != nil {
		t.Fatalf("emitted profiles failed to load: %v", err)
	}
	recSec, premH, ok := set.LookupGPU(cost.GPUA100_80G)
	if !ok {
		t.Fatalf("expected SKU profile for a100, got %+v", set.Profiles())
	}
	if recSec != 0 || premH != 0 {
		t.Fatalf("expected zero recovery/preemption with no preemption events, got %v %v", recSec, premH)
	}
	var file cost.ProfilesFile
	if err := json.Unmarshal(rec.Body.Bytes(), &file); err != nil {
		t.Fatalf("decode profiles file: %v", err)
	}
	if len(file.Profiles) != 2 {
		t.Fatalf("expected SKU + pool profiles, got %+v", file.Profiles)
	}
	var sku, pool *cost.PoolProfile
	for i := range file.Profiles {
		p := &file.Profiles[i]
		if p.Provider == "" && p.Region == "" {
			sku = p
		} else {
			pool = p
		}
	}
	if sku == nil || sku.GPU != cost.GPUA100_80G || sku.Samples < 1 {
		t.Fatalf("missing SKU-scoped profile: %+v", file.Profiles)
	}
	if pool == nil || pool.GPU != cost.GPUA100_80G ||
		pool.Provider != "aws" || pool.Region != "us-east-1" {
		t.Fatalf("missing per-pool profile: %+v", file.Profiles)
	}
	// The per-pool profile must exact-match fleet Lookup for its pool.
	if _, ok := set.Lookup(pool.GPU, pool.Provider, pool.Region); !ok {
		t.Fatalf("expected exact pool Lookup match, got %+v", set.Profiles())
	}
}

func TestAnalyticsWindowParameter(t *testing.T) {
	coord := orchestrator.NewCoordinator()
	srv := New(coord)
	store, err := history.Open(filepath.Join(t.TempDir(), "history.jsonl"))
	if err != nil {
		t.Fatalf("open history: %v", err)
	}
	defer store.Close()
	srv.WithHistory(store)

	// Invalid duration -> 400.
	req := httptest.NewRequest(http.MethodGet, "/v1/analytics/summary?window=bogus", nil)
	req.Header.Set("X-Org-ID", "org-a")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad window = %d, want 400", rec.Code)
	}

	// Valid window -> 200 with empty summary.
	req = httptest.NewRequest(http.MethodGet, "/v1/analytics/summary?window=720h", nil)
	req.Header.Set("X-Org-ID", "org-a")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("windowed summary = %d: %s", rec.Code, rec.Body.String())
	}
}

func TestLag1Autocorr(t *testing.T) {
	// Positively correlated (smoothly drifting) series.
	rising := []float64{1000, 1050, 1100, 1150, 1200, 1250, 1300, 1350}
	if rho := lag1Autocorr(rising); rho <= 0 {
		t.Fatalf("expected positive autocorr for drifting series, got %v", rho)
	}
	// Alternating series is negatively autocorrelated.
	alt := []float64{1000, 2000, 1000, 2000, 1000, 2000, 1000, 2000}
	if rho := lag1Autocorr(alt); rho >= 0 {
		t.Fatalf("expected negative autocorr for alternating series, got %v", rho)
	}
	// Constant series has zero variance -> 0.
	flat := []float64{1000, 1000, 1000, 1000}
	if rho := lag1Autocorr(flat); rho != 0 {
		t.Fatalf("expected 0 for constant series, got %v", rho)
	}
	// Too few samples -> 0.
	if rho := lag1Autocorr([]float64{1, 2}); rho != 0 {
		t.Fatalf("expected 0 for short series, got %v", rho)
	}
	// Clamped to [-0.95, 0.95].
	perfect := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	if rho := lag1Autocorr(perfect); rho > 0.95 || rho < -0.95 {
		t.Fatalf("expected clamped rho, got %v", rho)
	}
}

func TestAnalyticsForecastStepAutocorr(t *testing.T) {
	coord := orchestrator.NewCoordinator()
	srv := New(coord)

	histPath := filepath.Join(t.TempDir(), "history.jsonl")
	store, err := history.Open(histPath)
	if err != nil {
		t.Fatalf("open history: %v", err)
	}
	srv.WithHistory(store)

	// Submit, register a node, assign, and heartbeat so the job is RUNNING
	// with measured telemetry.
	post := func(path, body string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Org-ID", "org-a")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code >= 300 {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body.String())
		}
	}
	post("/v1/jobs", `{"job_id":"job-a1","org_id":"org-a","gpu":"nvidia-h100-80gb","target_steps":100,"max_preemptions":2}`)
	post("/v1/nodes", `{"node_id":"node-a1","org_id":"org-a","gpus":[{"gpu":"nvidia-h100-80gb","count":1}]}`)
	post("/v1/jobs/job-a1/assign", `{"worker_node_id":"node-a1"}`)
	post("/v1/jobs/job-a1/heartbeat",
		`{"worker_node_id":"node-a1","telemetry":{"step":50,"step_time_ms":1000,"train_elapsed_sec":50}}`)
	if err := store.Close(); err != nil {
		t.Fatalf("close history: %v", err)
	}

	// Replay bypasses the heartbeat throttle: append an autocorrelated
	// step-time series directly, then reopen.
	series := []float64{1000, 1050, 1100, 1150, 1200, 1250, 1300, 1350, 1400, 1450}
	f, err := os.OpenFile(histPath, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatalf("open history for append: %v", err)
	}
	for _, ms := range series {
		rec := history.Record{
			TS:          time.Now().UTC(),
			JobID:       "job-a1",
			OrgID:       "org-a",
			GPU:         "nvidia-h100-80gb",
			Status:      "RUNNING",
			TargetSteps: 100,
			CurrentStep: 50,
			StepTimeMs:  ms,
		}
		data, err := json.Marshal(rec)
		if err != nil {
			t.Fatalf("marshal record: %v", err)
		}
		if _, err := f.Write(append(data, '\n')); err != nil {
			t.Fatalf("write record: %v", err)
		}
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close history file: %v", err)
	}

	store2, err := history.Open(histPath)
	if err != nil {
		t.Fatalf("reopen history: %v", err)
	}
	defer store2.Close()
	srv.WithHistory(store2)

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
	if len(v.Jobs) != 1 {
		t.Fatalf("expected 1 job, got %+v", v.Jobs)
	}
	fj := v.Jobs[0]
	if fj.StepAutocorr == nil || *fj.StepAutocorr <= 0 {
		t.Fatalf("expected positive step_autocorr, got %+v", fj)
	}
	// Calibrated bound (EXP-003): training jobs get eta_sec_upper =
	// eta_sec * 8 — regime shifts dominate over step-time dispersion,
	// so the multiplier replaces the old sqrt-scaled statistical bound.
	if fj.EtaSec == nil || fj.EtaSecUpper == nil {
		t.Fatalf("expected eta_sec and eta_sec_upper, got %+v", fj)
	}
	if math.Abs(*fj.EtaSecUpper-*fj.EtaSec*8.0) > 0.01 {
		t.Fatalf("expected upper = 8x eta, got upper=%v eta=%v", *fj.EtaSecUpper, *fj.EtaSec)
	}
}

// TestAnalyticsForecastStepTimeSmoothing verifies that once a job has >=8
// retained step-time samples, the forecast ETA uses the median of the
// series ("smoothed") rather than a single instantaneous telemetry sample
// that can spike on GC/scheduling noise (EXP-003 calibration finding).
func TestAnalyticsForecastStepTimeSmoothing(t *testing.T) {
	coord := orchestrator.NewCoordinator()
	srv := New(coord)

	histPath := filepath.Join(t.TempDir(), "history.jsonl")
	store, err := history.Open(histPath)
	if err != nil {
		t.Fatalf("open history: %v", err)
	}
	srv.WithHistory(store)

	post := func(path, body string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Org-ID", "org-a")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code >= 300 {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body.String())
		}
	}
	post("/v1/jobs", `{"job_id":"job-s1","org_id":"org-a","gpu":"nvidia-h100-80gb","target_steps":100,"max_preemptions":2}`)
	post("/v1/nodes", `{"node_id":"node-s1","org_id":"org-a","gpus":[{"gpu":"nvidia-h100-80gb","count":1}]}`)
	post("/v1/jobs/job-s1/assign", `{"worker_node_id":"node-s1"}`)
	post("/v1/jobs/job-s1/heartbeat",
		`{"worker_node_id":"node-s1","telemetry":{"step":19,"step_time_ms":5000,"train_elapsed_sec":2}}`)
	if err := store.Close(); err != nil {
		t.Fatalf("close history: %v", err)
	}

	// Live heartbeat records are throttled to heartbeatMinInterval, so append
	// the step-time series directly and reopen (same pattern as the autocorr
	// test). Eight steady samples plus one extreme spike.
	steady := []float64{100, 102, 99, 101, 100, 103, 98, 101}
	f, err := os.OpenFile(histPath, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatalf("open history for append: %v", err)
	}
	for _, ms := range append(steady, 5000) {
		rec := history.Record{
			TS:          time.Now().UTC(),
			JobID:       "job-s1",
			OrgID:       "org-a",
			GPU:         "nvidia-h100-80gb",
			Status:      "RUNNING",
			TargetSteps: 100,
			CurrentStep: 19,
			StepTimeMs:  ms,
		}
		data, err := json.Marshal(rec)
		if err != nil {
			t.Fatalf("marshal record: %v", err)
		}
		if _, err := f.Write(append(data, '\n')); err != nil {
			t.Fatalf("write record: %v", err)
		}
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close history file: %v", err)
	}

	store2, err := history.Open(histPath)
	if err != nil {
		t.Fatalf("reopen history: %v", err)
	}
	defer store2.Close()
	srv.WithHistory(store2)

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
	if len(v.Jobs) != 1 {
		t.Fatalf("expected 1 job, got %+v", v.Jobs)
	}
	fj := v.Jobs[0]
	// Series = 8 steady + spike + heartbeat-recorded samples. Median must be
	// ~100ms, not the spiked 5000ms instantaneous value.
	if fj.StepTimeSource != "smoothed" {
		t.Fatalf("expected smoothed step time source, got %+v", fj)
	}
	if fj.StepTimeMs > 110 {
		t.Fatalf("expected median ~100ms step time, got %v", fj.StepTimeMs)
	}
	if fj.EtaSec == nil {
		t.Fatalf("expected ETA, got %+v", fj)
	}
	wantEta := float64(fj.RemainingSteps) * fj.StepTimeMs / 1000.0
	if math.Abs(*fj.EtaSec-wantEta) > 0.001 {
		t.Fatalf("ETA %v does not match remaining*step_time %v", *fj.EtaSec, wantEta)
	}
}

// TestAnalyticsForecastRate verifies that once a job has enough observed
// active time and progress, the forecast ETA uses the cumulative observed
// wall-clock rate (active seconds / steps done) rather than a single
// instantaneous step_time_ms sample — the estimator EXP-003's offline
// evaluation showed is most robust to non-stationary dev-machine step times
// ("rate").
func TestAnalyticsForecastRate(t *testing.T) {
	coord := orchestrator.NewCoordinator()
	srv := New(coord)

	post := func(path, body string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Org-ID", "org-a")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code >= 300 {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body.String())
		}
	}
	post("/v1/jobs", `{"job_id":"job-m1","org_id":"org-a","gpu":"nvidia-h100-80gb","target_steps":1000,"max_preemptions":2}`)
	post("/v1/nodes", `{"node_id":"node-m1","org_id":"org-a","gpus":[{"gpu":"nvidia-h100-80gb","count":1}]}`)
	post("/v1/jobs/job-m1/assign", `{"worker_node_id":"node-m1"}`)

	// Five heartbeats, 100 steps per 0.5s -> cumulative observed rate
	// 3.0s/500 steps = 6ms/step. step_time_ms=999 is a decoy: the rate
	// estimator must win over the instantaneous sample.
	for i, step := range []int{100, 200, 300, 400, 500} {
		elapsed := 1.0 + float64(i)*0.5
		body := fmt.Sprintf(
			`{"worker_node_id":"node-m1","telemetry":{"step":%d,"step_time_ms":999,"train_elapsed_sec":%f}}`,
			step, elapsed,
		)
		post("/v1/jobs/job-m1/heartbeat", body)
	}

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
	if len(v.Jobs) != 1 {
		t.Fatalf("expected 1 job, got %+v", v.Jobs)
	}
	fj := v.Jobs[0]
	if fj.StepTimeSource != "rate" {
		t.Fatalf("expected rate step time source, got %+v", fj)
	}
	if math.Abs(fj.StepTimeMs-6.0) > 0.001 {
		t.Fatalf("expected 6ms cumulative rate step time, got %v", fj.StepTimeMs)
	}
	if fj.EtaSec == nil || math.Abs(*fj.EtaSec-3.0) > 0.001 {
		t.Fatalf("expected ETA 3.0s (500 steps * 6ms), got %+v", fj.EtaSec)
	}
}

// TestAnalyticsForecastUpperBatchInference verifies the calibrated
// upper bound uses the tighter batch_inference factor (eta*2 vs the
// training default eta*8) — inference record times are far more
// stationary (EXP-003 calibration).
func TestAnalyticsForecastUpperBatchInference(t *testing.T) {
	coord := orchestrator.NewCoordinator()
	srv := New(coord)

	post := func(path, body string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Org-ID", "org-a")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code >= 300 {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body.String())
		}
	}
	post("/v1/jobs", `{"job_id":"job-i1","org_id":"org-a","gpu":"nvidia-h100-80gb","target_steps":1000,"workload":"batch_inference","max_preemptions":1}`)
	post("/v1/nodes", `{"node_id":"node-i1","org_id":"org-a","gpus":[{"gpu":"nvidia-h100-80gb","count":1}]}`)
	post("/v1/jobs/job-i1/assign", `{"worker_node_id":"node-i1"}`)
	post("/v1/jobs/job-i1/heartbeat",
		`{"worker_node_id":"node-i1","telemetry":{"step":500,"step_time_ms":100,"train_elapsed_sec":50}}`)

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
	if len(v.Jobs) != 1 {
		t.Fatalf("expected 1 job, got %+v", v.Jobs)
	}
	fj := v.Jobs[0]
	if fj.EtaSec == nil || fj.EtaSecUpper == nil {
		t.Fatalf("expected eta_sec and eta_sec_upper, got %+v", fj)
	}
	if math.Abs(*fj.EtaSecUpper-*fj.EtaSec*2.0) > 0.01 {
		t.Fatalf("expected upper = 2x eta for batch_inference, got upper=%v eta=%v", *fj.EtaSecUpper, *fj.EtaSec)
	}
}

func TestJobEventsEndpoint(t *testing.T) {
	coord := orchestrator.NewCoordinator()
	srv := New(coord)

	store, err := history.Open(filepath.Join(t.TempDir(), "history.jsonl"))
	if err != nil {
		t.Fatalf("open history: %v", err)
	}
	defer store.Close()
	srv.WithHistory(store)

	submit := httptest.NewRequest(http.MethodPost, "/v1/jobs", strings.NewReader(
		`{"job_id":"job-ev","org_id":"org-a","gpu":"nvidia-h100-80gb","target_steps":10,"max_preemptions":2}`))
	submit.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, submit)
	if rec.Code != http.StatusCreated {
		t.Fatalf("submit: %d %s", rec.Code, rec.Body.String())
	}

	assign := httptest.NewRequest(http.MethodPost, "/v1/jobs/job-ev/assign",
		strings.NewReader(`{"worker_node_id":"node-1"}`))
	assign.Header.Set("Content-Type", "application/json")
	assign.Header.Set("X-Org-ID", "org-a")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, assign)
	if rec.Code != http.StatusOK {
		t.Fatalf("assign: %d %s", rec.Code, rec.Body.String())
	}

	// Wrong org -> 403.
	req := httptest.NewRequest(http.MethodGet, "/v1/jobs/job-ev/events", nil)
	req.Header.Set("X-Org-ID", "org-b")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for wrong org, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/v1/jobs/job-ev/events", nil)
	req.Header.Set("X-Org-ID", "org-a")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp jobEventsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode events: %v", err)
	}
	if resp.JobID != "job-ev" {
		t.Fatalf("expected job_id job-ev, got %q", resp.JobID)
	}
	if len(resp.Events) < 2 {
		t.Fatalf("expected submit+assign events, got %+v", resp.Events)
	}
	if resp.Events[0].Event != "job.submitted" {
		t.Fatalf("expected first event job.submitted, got %+v", resp.Events[0])
	}
	foundAssign := false
	for _, ev := range resp.Events {
		if ev.Event == "job.assigned" {
			foundAssign = true
		}
	}
	if !foundAssign {
		t.Fatalf("expected job.assigned event, got %+v", resp.Events)
	}
}
