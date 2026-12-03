package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/creova-gif/computeharbor/pkg/cost"
	"github.com/creova-gif/computeharbor/pkg/orchestrator"
)

func TestNodeEndpointsAndAutoAssign(t *testing.T) {
	coord := orchestrator.NewCoordinator()
	srv := New(coord)

	// List without org -> 403.
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/nodes", nil))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("list nodes without org = %d, want 403", rec.Code)
	}

	// Register a node.
	body := `{"node_id":"node-1","org_id":"org-a","gpus":[{"gpu":"nvidia-a100-80gb","count":2,"vram_gb":80}]}`
	req := httptest.NewRequest(http.MethodPost, "/v1/nodes", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("register node = %d: %s", rec.Code, rec.Body.String())
	}

	// Invalid register -> 422 (unknown GPU).
	bad := `{"node_id":"node-bad","gpus":[{"gpu":"not-a-gpu","count":1}]}`
	req = httptest.NewRequest(http.MethodPost, "/v1/nodes", strings.NewReader(bad))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("register bad gpu = %d, want 422", rec.Code)
	}

	// List shows availability.
	req = httptest.NewRequest(http.MethodGet, "/v1/nodes", nil)
	req.Header.Set("X-Org-ID", "org-a")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list nodes = %d", rec.Code)
	}
	var nodes []orchestrator.NodeView
	if err := json.Unmarshal(rec.Body.Bytes(), &nodes); err != nil {
		t.Fatalf("decode nodes: %v", err)
	}
	if len(nodes) != 1 || nodes[0].GPUs[0].Available != 2 {
		t.Fatalf("unexpected nodes: %+v", nodes)
	}

	// Submit job and auto-assign via empty worker_node_id.
	submit := httptest.NewRequest(http.MethodPost, "/v1/jobs", strings.NewReader(
		`{"job_id":"job-1","org_id":"org-a","gpu":"nvidia-a100-80gb","target_steps":10,"max_preemptions":1}`))
	submit.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, submit)
	if rec.Code != http.StatusCreated {
		t.Fatalf("submit = %d: %s", rec.Code, rec.Body.String())
	}

	assign := httptest.NewRequest(http.MethodPost, "/v1/jobs/job-1/assign",
		strings.NewReader(`{}`))
	assign.Header.Set("Content-Type", "application/json")
	assign.Header.Set("X-Org-ID", "org-a")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, assign)
	if rec.Code != http.StatusOK {
		t.Fatalf("auto-assign = %d: %s", rec.Code, rec.Body.String())
	}
	var lease jobLeaseResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &lease); err != nil {
		t.Fatalf("decode lease: %v", err)
	}
	if lease.WorkerNodeID != "node-1" || lease.Status != orchestrator.StatusRunning {
		t.Fatalf("unexpected auto-assigned lease: %+v", lease)
	}

	// Availability dropped to 1.
	req = httptest.NewRequest(http.MethodGet, "/v1/nodes", nil)
	req.Header.Set("X-Org-ID", "org-a")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if err := json.Unmarshal(rec.Body.Bytes(), &nodes); err != nil {
		t.Fatalf("decode nodes: %v", err)
	}
	if nodes[0].GPUs[0].Available != 1 || nodes[0].ActiveJobs != 1 {
		t.Fatalf("expected available=1 active=1, got %+v", nodes[0])
	}

	// Node heartbeat -> 200; unknown node -> 404.
	hb := httptest.NewRequest(http.MethodPost, "/v1/nodes/node-1/heartbeat", nil)
	hb.Header.Set("X-Org-ID", "org-a")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, hb)
	if rec.Code != http.StatusOK {
		t.Fatalf("node heartbeat = %d", rec.Code)
	}
	hb = httptest.NewRequest(http.MethodPost, "/v1/nodes/nope/heartbeat", nil)
	hb.Header.Set("X-Org-ID", "org-a")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, hb)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown node heartbeat = %d, want 404", rec.Code)
	}

	// Cross-org cannot heartbeat org-a's node.
	hb = httptest.NewRequest(http.MethodPost, "/v1/nodes/node-1/heartbeat", nil)
	hb.Header.Set("X-Org-ID", "org-b")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, hb)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("cross-org heartbeat = %d, want 404", rec.Code)
	}

	// Deregister -> capacity gone; next auto-assign fails 409.
	del := httptest.NewRequest(http.MethodDelete, "/v1/nodes/node-1", nil)
	del.Header.Set("X-Org-ID", "org-a")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, del)
	if rec.Code != http.StatusOK {
		t.Fatalf("deregister = %d", rec.Code)
	}
	submit2 := httptest.NewRequest(http.MethodPost, "/v1/jobs", strings.NewReader(
		`{"job_id":"job-2","org_id":"org-a","gpu":"nvidia-a100-80gb","target_steps":10,"max_preemptions":1}`))
	submit2.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, submit2)
	if rec.Code != http.StatusCreated {
		t.Fatalf("submit2 = %d", rec.Code)
	}
	assign2 := httptest.NewRequest(http.MethodPost, "/v1/jobs/job-2/assign",
		strings.NewReader(`{}`))
	assign2.Header.Set("Content-Type", "application/json")
	assign2.Header.Set("X-Org-ID", "org-a")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, assign2)
	if rec.Code != http.StatusConflict {
		t.Fatalf("auto-assign after deregister = %d, want 409", rec.Code)
	}
}

func TestAutoAssignPrefersCheaperCatalogPool(t *testing.T) {
	srv := New(orchestrator.NewCoordinator())

	register := func(nodeID, provider, region string) {
		body := `{"node_id":"` + nodeID + `","gpus":[{"gpu":"nvidia-a100-80gb","count":1}],"labels":{"provider":"` + provider + `","region":"` + region + `"}}`
		req := httptest.NewRequest(http.MethodPost, "/v1/nodes", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("register %s = %d: %s", nodeID, rec.Code, rec.Body.String())
		}
	}
	// aws us-east-1 A100 spot $1.48/h vs oci us-phoenix-1 $1.30/h — OCI is
	// cheaper even after preemption-recovery overhead.
	register("node-aws", "aws", "us-east-1")
	register("node-oci", "oci", "us-phoenix-1")

	submit := httptest.NewRequest(http.MethodPost, "/v1/jobs", strings.NewReader(
		`{"job_id":"job-cost","org_id":"org-a","gpu":"nvidia-a100-80gb","target_steps":10,"max_preemptions":1}`))
	submit.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, submit)
	if rec.Code != http.StatusCreated {
		t.Fatalf("submit = %d: %s", rec.Code, rec.Body.String())
	}
	assign := httptest.NewRequest(http.MethodPost, "/v1/jobs/job-cost/assign",
		strings.NewReader(`{}`))
	assign.Header.Set("Content-Type", "application/json")
	assign.Header.Set("X-Org-ID", "org-a")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, assign)
	if rec.Code != http.StatusOK {
		t.Fatalf("auto-assign = %d: %s", rec.Code, rec.Body.String())
	}
	var lease jobLeaseResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &lease); err != nil {
		t.Fatalf("decode lease: %v", err)
	}
	if lease.WorkerNodeID != "node-oci" {
		t.Fatalf("expected cheaper oci pool, got %q", lease.WorkerNodeID)
	}
}

func TestAutoAssignProfilesOverrideCatalogCost(t *testing.T) {
	srv := New(orchestrator.NewCoordinator())

	for _, n := range []struct{ id, provider, region string }{
		{"node-aws", "aws", "us-east-1"},
		{"node-oci", "oci", "us-phoenix-1"},
	} {
		body := `{"node_id":"` + n.id + `","gpus":[{"gpu":"nvidia-a100-80gb","count":1}],"labels":{"provider":"` + n.provider + `","region":"` + n.region + `"}}`
		req := httptest.NewRequest(http.MethodPost, "/v1/nodes", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("register %s = %d", n.id, rec.Code)
		}
	}

	// Observed telemetry says OCI preempts constantly with slow recovery —
	// its effective cost now exceeds AWS, flipping placement.
	set, err := cost.LoadProfiles(strings.NewReader(`{"profiles":[{
		"gpu":"nvidia-a100-80gb","provider":"oci","region":"us-phoenix-1",
		"samples":10,"recovery_seconds":300,"availability":0.5,
		"preemption_rate_h":30.0}]}`))
	if err != nil {
		t.Fatalf("load profiles: %v", err)
	}
	srv.WithProfiles(set)

	submit := httptest.NewRequest(http.MethodPost, "/v1/jobs", strings.NewReader(
		`{"job_id":"job-prof","org_id":"org-a","gpu":"nvidia-a100-80gb","target_steps":10,"max_preemptions":1}`))
	submit.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, submit)
	if rec.Code != http.StatusCreated {
		t.Fatalf("submit = %d", rec.Code)
	}
	assign := httptest.NewRequest(http.MethodPost, "/v1/jobs/job-prof/assign",
		strings.NewReader(`{}`))
	assign.Header.Set("Content-Type", "application/json")
	assign.Header.Set("X-Org-ID", "org-a")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, assign)
	if rec.Code != http.StatusOK {
		t.Fatalf("auto-assign = %d: %s", rec.Code, rec.Body.String())
	}
	var lease jobLeaseResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &lease); err != nil {
		t.Fatalf("decode lease: %v", err)
	}
	if lease.WorkerNodeID != "node-aws" {
		t.Fatalf("expected aws after profile override, got %q", lease.WorkerNodeID)
	}
}
