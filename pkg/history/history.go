// Package history provides an append-only JSONL job history store. Every
// lease mutation (submit, assign, heartbeat, checkpoint, preemption, terminal
// state) is recorded as one JSON line, giving the control plane an accumulated
// compute-intelligence dataset for analytics, benchmarking, and future
// workload-aware scheduling.
package history

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/creova-gif/computeharbor/pkg/orchestrator"
)

const (
	// recordsKeptPerJob is the number of trailing records retained per job
	// during compaction.
	recordsKeptPerJob = 50
)

var (
	// heartbeatMinInterval throttles plain heartbeat records so a 0.5s
	// heartbeat cadence does not write a line every beat. A var so tests can
	// shorten it.
	heartbeatMinInterval = 2 * time.Second
	// compactThreshold triggers a rewrite keeping the most recent records
	// per job once the log exceeds this size.
	compactThreshold = int64(32 << 20) // 32 MiB
)

// Record is one line in the history log: a point-in-time lease snapshot plus
// the lifecycle event that produced it (empty for plain heartbeats).
type Record struct {
	TS                time.Time `json:"ts"`
	Event             string    `json:"event,omitempty"`
	JobID             string    `json:"job_id"`
	OrgID             string    `json:"org_id"`
	GPU               string    `json:"gpu"`
	Status            string    `json:"status"`
	WorkerNodeID      string    `json:"worker_node_id,omitempty"`
	TargetSteps       int       `json:"target_steps"`
	CurrentStep       int       `json:"current_step"`
	PreemptionCount   int       `json:"preemption_count"`
	ObservedActiveSec float64   `json:"observed_active_sec"`
	LastRecoveryDurMs int64     `json:"last_recovery_dur_ms,omitempty"`
	StepTimeMs        float64   `json:"step_time_ms,omitempty"`
	Loss              float64   `json:"loss,omitempty"`
	CheckpointBytes   int64     `json:"checkpoint_bytes,omitempty"`
	GPUUtilPct        *float64  `json:"gpu_util_pct,omitempty"`
}

// JobRollup is the latest-known state of a single job, used for analytics.
type JobRollup struct {
	Record
	FirstSeen time.Time `json:"first_seen"`
	LastSeen  time.Time `json:"last_seen"`

	// Step-time sample accumulators for ETA confidence bounds, pooled over
	// every recorded heartbeat for this job. Not serialized.
	StepTimeMsSum   float64 `json:"-"`
	StepTimeMsSqSum float64 `json:"-"`
	StepTimeSamples int     `json:"-"`
}

// Summary aggregates per-org job history for the analytics endpoint.
type Summary struct {
	OrgID                  string               `json:"org_id"`
	TotalJobs              int                  `json:"total_jobs"`
	JobsByStatus           map[string]int       `json:"jobs_by_status"`
	TotalSteps             int                  `json:"total_steps"`
	TotalPreemptions       int                  `json:"total_preemptions"`
	TotalObservedActiveSec float64              `json:"total_observed_active_sec"`
	AvgStepTimeMs          float64              `json:"avg_step_time_ms"`
	AvgRecoveryDurMs       float64              `json:"avg_recovery_dur_ms"`
	GPUBreakdown           map[string]GPURollup `json:"gpu_breakdown"`
}

// GPURollup aggregates job outcomes per GPU SKU.
type GPURollup struct {
	Jobs              int     `json:"jobs"`
	Completed         int     `json:"completed"`
	Failed            int     `json:"failed"`
	TotalSteps        int     `json:"total_steps"`
	Preemptions       int     `json:"preemptions"`
	ObservedActiveSec float64 `json:"observed_active_sec"`
	PreemptionRateH   float64 `json:"preemption_rate_h"`
	AvgStepTimeMs     float64 `json:"avg_step_time_ms"`
	StepTimeStdMs     float64 `json:"step_time_std_ms"`
	StepTimeSamples   int     `json:"step_time_samples"`
	AvgRecoveryDurMs  float64 `json:"avg_recovery_dur_ms"`
}

// EventRecord is a lifecycle event retained for demand time-series queries.
type EventRecord struct {
	TS    time.Time `json:"ts"`
	OrgID string    `json:"org_id"`
	Event string    `json:"event"`
}

// DemandStats counts lifecycle events in trailing windows for capacity
// planning: submit/completion rates and preemption frequency.
type DemandStats struct {
	Submits1h      int `json:"submits_1h"`
	Submits24h     int `json:"submits_24h"`
	Completions1h  int `json:"completions_1h"`
	Completions24h int `json:"completions_24h"`
	Preemptions24h int `json:"preemptions_24h"`
}

// Store appends lease snapshots to a JSONL file and maintains a latest-per-job
// index for analytics. It is safe for concurrent use.
type Store struct {
	mu        sync.Mutex
	file      *os.File
	path      string
	jobs      map[string]*JobRollup
	lastPlain map[string]time.Time
	events    []EventRecord
}

// Open opens (creating if needed) the history file at path and replays it to
// rebuild the per-job index. Compacting rewrites the file when it exceeds
// compactThreshold.
func Open(path string) (*Store, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("history path cannot be empty")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return nil, fmt.Errorf("create history directory: %w", err)
	}

	st := &Store{
		path:      path,
		jobs:      make(map[string]*JobRollup),
		lastPlain: make(map[string]time.Time),
	}

	if info, err := os.Stat(path); err == nil && info.Size() > compactThreshold {
		if err := st.compact(); err != nil {
			return nil, err
		}
	}

	if err := st.replay(); err != nil {
		return nil, err
	}

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open history file: %w", err)
	}
	st.file = f
	return st, nil
}

// Path returns the underlying file path.
func (s *Store) Path() string { return s.path }

func (s *Store) replay() error {
	f, err := os.Open(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("open history for replay: %w", err)
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var rec Record
		if err := json.Unmarshal(line, &rec); err != nil {
			continue // skip corrupt lines rather than failing startup
		}
		s.apply(rec)
	}
	return sc.Err()
}

func (s *Store) apply(rec Record) {
	job, ok := s.jobs[rec.JobID]
	if !ok {
		job = &JobRollup{FirstSeen: rec.TS}
		s.jobs[rec.JobID] = job
	}
	job.Record = rec
	job.LastSeen = rec.TS
	if rec.StepTimeMs > 0 {
		job.StepTimeMsSum += rec.StepTimeMs
		job.StepTimeMsSqSum += rec.StepTimeMs * rec.StepTimeMs
		job.StepTimeSamples++
	}
	if rec.Event != "" {
		s.events = append(s.events, EventRecord{TS: rec.TS, OrgID: rec.OrgID, Event: rec.Event})
	}
	if rec.Event == "" {
		s.lastPlain[rec.JobID] = rec.TS
	}
}

// Record appends a lease snapshot. event should be a lifecycle event name
// (e.g. "job.submitted") or "" for plain heartbeats, which are throttled to
// at most one record per heartbeatMinInterval per job.
func (s *Store) Record(lease orchestrator.JobLease, event string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	if event == "" {
		if last, ok := s.lastPlain[lease.JobID]; ok && now.Sub(last) < heartbeatMinInterval {
			return nil
		}
	}

	rec := Record{
		TS:                now,
		Event:             event,
		JobID:             lease.JobID,
		OrgID:             lease.OrgID,
		GPU:               string(lease.GPU),
		Status:            string(lease.Status),
		WorkerNodeID:      lease.WorkerNodeID,
		TargetSteps:       lease.TargetSteps,
		CurrentStep:       lease.CurrentStep,
		PreemptionCount:   lease.PreemptionCount,
		ObservedActiveSec: lease.ObservedTrainingSeconds(),
		LastRecoveryDurMs: lease.LastRecoveryDurMs,
	}
	if lease.Telemetry != nil {
		rec.StepTimeMs = lease.Telemetry.StepTimeMs
		rec.Loss = lease.Telemetry.Loss
		rec.CheckpointBytes = lease.Telemetry.CheckpointBytes
		rec.GPUUtilPct = lease.Telemetry.GPUUtilPct
	}

	data, err := json.Marshal(rec)
	if err != nil {
		return fmt.Errorf("marshal history record: %w", err)
	}
	if _, err := s.file.Write(append(data, '\n')); err != nil {
		return fmt.Errorf("write history record: %w", err)
	}
	s.apply(rec)
	return nil
}

// Close flushes and closes the underlying file. The store must not be used
// after Close.
func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.file == nil {
		return nil
	}
	err := s.file.Close()
	s.file = nil
	return err
}

// Jobs returns latest-per-job rollups for orgID, sorted by job ID.
func (s *Store) Jobs(orgID string) []JobRollup {
	s.mu.Lock()
	defer s.mu.Unlock()

	var out []JobRollup
	for _, job := range s.jobs {
		if orgID != "" && job.OrgID != orgID {
			continue
		}
		out = append(out, *job)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].JobID < out[j].JobID })
	return out
}

// Summary aggregates the latest-per-job rollups for orgID.
func (s *Store) Summary(orgID string) Summary {
	jobs := s.Jobs(orgID)
	sum := Summary{
		OrgID:        orgID,
		TotalJobs:    len(jobs),
		JobsByStatus: make(map[string]int),
		GPUBreakdown: make(map[string]GPURollup),
	}

	var stepTimeSum, stepTimeN, recoverySum, recoveryN float64
	gpuStepTimeSum := make(map[string]float64)
	gpuStepTimeN := make(map[string]int)
	gpuStepSqSum := make(map[string]float64)
	gpuStepSampleN := make(map[string]int)
	gpuStepSampleSum := make(map[string]float64)
	gpuRecoverySum := make(map[string]float64)
	gpuRecoveryN := make(map[string]int)
	for _, j := range jobs {
		sum.JobsByStatus[j.Status]++
		sum.TotalSteps += j.CurrentStep
		sum.TotalPreemptions += j.PreemptionCount
		sum.TotalObservedActiveSec += j.ObservedActiveSec

		gpu := sum.GPUBreakdown[j.GPU]
		gpu.Jobs++
		gpu.TotalSteps += j.CurrentStep
		gpu.Preemptions += j.PreemptionCount
		gpu.ObservedActiveSec += j.ObservedActiveSec
		switch j.Status {
		case string(orchestrator.StatusCompleted):
			gpu.Completed++
		case string(orchestrator.StatusFailed):
			gpu.Failed++
		}
		if j.StepTimeMs > 0 {
			stepTimeSum += j.StepTimeMs
			stepTimeN++
			gpuStepTimeSum[j.GPU] += j.StepTimeMs
			gpuStepTimeN[j.GPU]++
		}
		if j.StepTimeSamples > 0 {
			gpuStepSampleSum[j.GPU] += j.StepTimeMsSum
			gpuStepSqSum[j.GPU] += j.StepTimeMsSqSum
			gpuStepSampleN[j.GPU] += j.StepTimeSamples
		}
		if j.LastRecoveryDurMs > 0 {
			recoverySum += float64(j.LastRecoveryDurMs)
			recoveryN++
			gpuRecoverySum[j.GPU] += float64(j.LastRecoveryDurMs)
			gpuRecoveryN[j.GPU]++
		}
		sum.GPUBreakdown[j.GPU] = gpu
	}

	if stepTimeN > 0 {
		sum.AvgStepTimeMs = stepTimeSum / stepTimeN
	}
	for gpu, n := range gpuStepTimeN {
		if n > 0 {
			g := sum.GPUBreakdown[gpu]
			g.AvgStepTimeMs = gpuStepTimeSum[gpu] / float64(n)
			sum.GPUBreakdown[gpu] = g
		}
	}
	for gpu, g := range sum.GPUBreakdown {
		if g.ObservedActiveSec > 0 {
			g.PreemptionRateH = float64(g.Preemptions) / (g.ObservedActiveSec / 3600.0)
		}
		if n := gpuRecoveryN[gpu]; n > 0 {
			g.AvgRecoveryDurMs = gpuRecoverySum[gpu] / float64(n)
		}
		if n := gpuStepSampleN[gpu]; n > 1 {
			mean := gpuStepSampleSum[gpu] / float64(n)
			variance := gpuStepSqSum[gpu]/float64(n) - mean*mean
			if variance > 0 {
				g.StepTimeStdMs = math.Sqrt(variance)
			}
		}
		g.StepTimeSamples = gpuStepSampleN[gpu]
		sum.GPUBreakdown[gpu] = g
	}
	if recoveryN > 0 {
		sum.AvgRecoveryDurMs = recoverySum / recoveryN
	}
	return sum
}

// Demand returns lifecycle event counts in trailing 1h/24h windows for
// orgID, used by the forecast endpoint for queue-depth and submit-rate
// capacity planning. Events older than 24h are ignored.
func (s *Store) Demand(orgID string) DemandStats {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	var d DemandStats
	for _, e := range s.events {
		if e.OrgID != orgID {
			continue
		}
		age := now.Sub(e.TS)
		if age > 24*time.Hour {
			continue
		}
		switch e.Event {
		case "job.submitted":
			d.Submits24h++
			if age <= time.Hour {
				d.Submits1h++
			}
		case "job.completed", "job.failed", "job.cancelled":
			d.Completions24h++
			if age <= time.Hour {
				d.Completions1h++
			}
		case "job.preempted":
			d.Preemptions24h++
		}
	}
	return d
}

// compact rewrites the file keeping only the most recent recordsKeptPerJob
// records per job. Callers must hold no locks; invoked before the file is
// opened for append.
func (s *Store) compact() error {
	// Replay fully to collect per-job record tails. We reuse apply() but need
	// ordered records, so scan into per-job slices first.
	perJob := make(map[string][][]byte)
	f, err := os.Open(s.path)
	if err != nil {
		return fmt.Errorf("open history for compaction: %w", err)
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := append([]byte(nil), sc.Bytes()...)
		if len(line) == 0 {
			continue
		}
		var rec Record
		if err := json.Unmarshal(line, &rec); err != nil {
			continue
		}
		perJob[rec.JobID] = append(perJob[rec.JobID], line)
	}
	f.Close()
	if err := sc.Err(); err != nil {
		return fmt.Errorf("scan history for compaction: %w", err)
	}

	tmp := s.path + ".compact"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("create compacted history: %w", err)
	}
	w := bufio.NewWriter(out)
	for _, lines := range perJob {
		start := 0
		if len(lines) > recordsKeptPerJob {
			start = len(lines) - recordsKeptPerJob
		}
		for _, line := range lines[start:] {
			if _, err := w.Write(append(line, '\n')); err != nil {
				out.Close()
				return fmt.Errorf("write compacted history: %w", err)
			}
		}
	}
	if err := w.Flush(); err != nil {
		out.Close()
		return fmt.Errorf("flush compacted history: %w", err)
	}
	if err := out.Close(); err != nil {
		return fmt.Errorf("close compacted history: %w", err)
	}
	if err := os.Rename(tmp, s.path); err != nil {
		return fmt.Errorf("replace history with compacted file: %w", err)
	}
	return nil
}
