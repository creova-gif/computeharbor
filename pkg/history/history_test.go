package history

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/creova-gif/computeharbor/pkg/cost"
	"github.com/creova-gif/computeharbor/pkg/orchestrator"
)

func testLease(jobID, orgID string, status orchestrator.JobStatus) orchestrator.JobLease {
	return orchestrator.JobLease{
		JobID:           jobID,
		OrgID:           orgID,
		GPU:             cost.GPUH100_80G,
		Status:          status,
		TargetSteps:     100,
		CurrentStep:     10,
		WorkerNodeID:    "node-1",
		LastHeartbeatAt: time.Now().UTC(),
	}
}

func TestRecordAndSummary(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.jsonl")

	st, err := Open(path)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	util := 87.5
	lease := testLease("job-1", "org-a", orchestrator.StatusRunning)
	lease.Telemetry = &orchestrator.JobTelemetry{
		Step:            10,
		StepTimeMs:      950,
		TrainElapsedSec: 9.5,
		GPUUtilPct:      &util,
	}
	if err := st.Record(lease, "job.submitted"); err != nil {
		t.Fatalf("record submitted: %v", err)
	}
	if err := st.Record(lease, "job.assigned"); err != nil {
		t.Fatalf("record assigned: %v", err)
	}
	done := testLease("job-2", "org-a", orchestrator.StatusCompleted)
	done.CurrentStep = 100
	done.ObservedActiveSec = 95.0
	done.PreemptionCount = 2
	done.LastRecoveryDurMs = 120
	if err := st.Record(done, "job.completed"); err != nil {
		t.Fatalf("record completed: %v", err)
	}
	other := testLease("job-3", "org-b", orchestrator.StatusFailed)
	if err := st.Record(other, "job.failed"); err != nil {
		t.Fatalf("record other org: %v", err)
	}

	sum := st.Summary("org-a")
	if sum.TotalJobs != 2 {
		t.Fatalf("expected 2 org-a jobs, got %d", sum.TotalJobs)
	}
	if sum.JobsByStatus[string(orchestrator.StatusRunning)] != 1 ||
		sum.JobsByStatus[string(orchestrator.StatusCompleted)] != 1 {
		t.Fatalf("unexpected status breakdown: %v", sum.JobsByStatus)
	}
	if sum.TotalPreemptions != 2 {
		t.Fatalf("expected 2 preemptions, got %d", sum.TotalPreemptions)
	}
	if sum.AvgRecoveryDurMs != 120 {
		t.Fatalf("expected avg recovery 120ms, got %f", sum.AvgRecoveryDurMs)
	}
	gpu := sum.GPUBreakdown[string(cost.GPUH100_80G)]
	if gpu.Jobs != 2 || gpu.Completed != 1 {
		t.Fatalf("unexpected GPU rollup: %+v", gpu)
	}
	if gpu.AvgStepTimeMs != 950 {
		t.Fatalf("expected avg step 950ms, got %f", gpu.AvgStepTimeMs)
	}
}

func TestHeartbeatThrottleAndReplay(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.jsonl")

	old := heartbeatMinInterval
	heartbeatMinInterval = time.Hour
	defer func() { heartbeatMinInterval = old }()

	st, err := Open(path)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	lease := testLease("job-1", "org-a", orchestrator.StatusRunning)
	for i := 0; i < 5; i++ {
		if err := st.Record(lease, ""); err != nil {
			t.Fatalf("record heartbeat %d: %v", i, err)
		}
	}
	if err := st.Record(lease, "job.checkpointed"); err != nil {
		t.Fatalf("record event: %v", err)
	}
	if err := st.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read history: %v", err)
	}
	lines := strings.Count(strings.TrimSpace(string(data)), "\n") + 1
	// 1st plain record + 1 event record; the other 4 heartbeats are throttled.
	if lines != 2 {
		t.Fatalf("expected 2 history lines after throttle, got %d", lines)
	}

	// Reopen and verify replay restores the latest-per-job index.
	st2, err := Open(path)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	defer st2.Close()
	jobs := st2.Jobs("org-a")
	if len(jobs) != 1 {
		t.Fatalf("expected 1 replayed job, got %d", len(jobs))
	}
	if jobs[0].Event != "job.checkpointed" {
		t.Fatalf("expected latest event job.checkpointed, got %q", jobs[0].Event)
	}
}

func TestCompaction(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.jsonl")

	oldThreshold := compactThreshold
	compactThreshold = 1 // force compaction on next Open
	defer func() { compactThreshold = oldThreshold }()

	st, err := Open(path)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	lease := testLease("job-1", "org-a", orchestrator.StatusRunning)
	for i := 0; i < recordsKeptPerJob+20; i++ {
		lease.CurrentStep = i
		if err := st.Record(lease, "job.checkpointed"); err != nil {
			t.Fatalf("record %d: %v", i, err)
		}
	}
	if err := st.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	st2, err := Open(path)
	if err != nil {
		t.Fatalf("reopen with compaction: %v", err)
	}
	defer st2.Close()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read compacted history: %v", err)
	}
	lines := strings.Count(strings.TrimSpace(string(data)), "\n") + 1
	if lines != recordsKeptPerJob {
		t.Fatalf("expected %d lines after compaction, got %d", recordsKeptPerJob, lines)
	}
	// Latest record must be the final step.
	var last Record
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if err := json.Unmarshal([]byte(line), &last); err != nil {
			t.Fatalf("unmarshal line: %v", err)
		}
	}
	if last.CurrentStep != recordsKeptPerJob+19 {
		t.Fatalf("expected last step %d, got %d", recordsKeptPerJob+19, last.CurrentStep)
	}
}

func TestSummaryWindowExcludesStaleJobs(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.jsonl")

	st, err := Open(path)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	if err := st.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatalf("open history: %v", err)
	}
	oldTS := time.Now().Add(-40 * 24 * time.Hour).UTC().Format(time.RFC3339Nano)
	fmt.Fprintf(f, `{"ts":%q,"job_id":"job-old","org_id":"org-a","gpu":"nvidia-h100-80gb","status":"COMPLETED","target_steps":10,"current_step":10,"preemption_count":0,"max_preemptions":1,"updated_at":%q}`+"\n", oldTS, oldTS)
	f.Close()

	st, err = Open(path)
	if err != nil {
		t.Fatalf("reopen store: %v", err)
	}
	defer st.Close()

	fresh := testLease("job-new", "org-a", orchestrator.StatusRunning)
	if err := st.Record(fresh, "job.assigned"); err != nil {
		t.Fatalf("record fresh: %v", err)
	}

	if got := st.Summary("org-a").TotalJobs; got != 2 {
		t.Fatalf("unwindowed summary = %d jobs, want 2", got)
	}
	since := time.Now().Add(-30 * 24 * time.Hour)
	win := st.SummaryWindow("org-a", since)
	if win.TotalJobs != 1 {
		t.Fatalf("30d window = %d jobs, want 1", win.TotalJobs)
	}
	if _, ok := win.GPUBreakdown[string(cost.GPUH100_80G)]; !ok {
		t.Fatalf("expected h100 rollup in window, got %+v", win.GPUBreakdown)
	}
	if len(win.PoolBreakdown) != 1 {
		t.Fatalf("expected 1 pool bucket in window, got %+v", win.PoolBreakdown)
	}
}

func TestSummaryWorkloadBreakdown(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(filepath.Join(dir, "history.jsonl"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	train := testLease("job-train", "org-a", orchestrator.StatusCompleted)
	train.CurrentStep = 100
	train.ObservedActiveSec = 90
	train.Workload = orchestrator.WorkloadTraining
	if err := st.Record(train, "job.completed"); err != nil {
		t.Fatal(err)
	}
	infer := testLease("job-infer", "org-a", orchestrator.StatusCompleted)
	infer.CurrentStep = 40
	infer.ObservedActiveSec = 30
	infer.Workload = orchestrator.WorkloadBatchInference
	if err := st.Record(infer, "job.completed"); err != nil {
		t.Fatal(err)
	}
	legacy := testLease("job-legacy", "org-a", orchestrator.StatusCompleted)
	legacy.CurrentStep = 10
	legacy.Workload = "" // pre-workload history
	if err := st.Record(legacy, "job.completed"); err != nil {
		t.Fatal(err)
	}

	sum := st.Summary("org-a")
	if sum.TotalJobs != 3 {
		t.Fatalf("expected 3 jobs, got %d", sum.TotalJobs)
	}
	tr, ok := sum.WorkloadBreakdown[orchestrator.WorkloadTraining]
	if !ok {
		t.Fatalf("missing training breakdown: %+v", sum.WorkloadBreakdown)
	}
	if tr.Jobs != 2 || tr.TotalSteps != 110 {
		t.Fatalf("training rollup should pool explicit+legacy jobs: %+v", tr)
	}
	bi, ok := sum.WorkloadBreakdown[orchestrator.WorkloadBatchInference]
	if !ok || bi.Jobs != 1 || bi.TotalSteps != 40 {
		t.Fatalf("unexpected batch_inference rollup: %+v", bi)
	}
}
