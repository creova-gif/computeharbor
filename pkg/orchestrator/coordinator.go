package orchestrator

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/creova-gif/computeharbor/pkg/cost"
	"github.com/creova-gif/computeharbor/pkg/events"
)

type JobStatus string

const (
	StatusQueued        JobStatus = "QUEUED"
	StatusRunning       JobStatus = "RUNNING"
	StatusCheckpointing JobStatus = "CHECKPOINTING"
	StatusMigrating     JobStatus = "MIGRATING"
	StatusCompleted     JobStatus = "COMPLETED"
	StatusFailed        JobStatus = "FAILED"
	StatusCancelled     JobStatus = "CANCELLED"
)

var (
	ErrJobNotFound       = errors.New("job not found")
	ErrJobExists         = errors.New("job already exists")
	ErrInvalidTransition = errors.New("invalid state transition")
	ErrMaxPreemptions    = errors.New("exceeded maximum preemption retries")
	ErrInvalidStep       = errors.New("checkpoint step cannot regress")
	ErrWorkerMismatch    = errors.New("worker node id does not match active lease")
)

type CheckpointRef struct {
	Step           int       `json:"step"`
	Epoch          int       `json:"epoch"`
	Loss           float64   `json:"loss"`
	SafetensorsURI string    `json:"safetensors_uri"`
	ManifestURI    string    `json:"manifest_uri"`
	FlushedAt      time.Time `json:"flushed_at"`
	FlushLatencyMs int64     `json:"flush_latency_ms"`
}

// JobTelemetry is worker-reported training progress and optional hardware
// metrics carried on a heartbeat. All fields are best-effort observations.
type JobTelemetry struct {
	Step            int       `json:"step"`
	Loss            float64   `json:"loss"`
	StepTimeMs      float64   `json:"step_time_ms"`
	TrainElapsedSec float64   `json:"train_elapsed_sec"`
	CheckpointBytes int64     `json:"checkpoint_bytes,omitempty"`
	GPUUtilPct      *float64  `json:"gpu_util_pct,omitempty"`
	GPUMemUsedMB    *float64  `json:"gpu_mem_used_mb,omitempty"`
	GPUMemTotalMB   *float64  `json:"gpu_mem_total_mb,omitempty"`
	ReportedAt      time.Time `json:"reported_at"`
}

// Workload kinds a job lease can carry. Empty or WorkloadTraining is the
// default LoRA fine-tune; WorkloadBatchInference runs the deterministic
// checkpointed batch-inference runner where TargetSteps is the record
// count to process.
const (
	WorkloadTraining       = "training"
	WorkloadBatchInference = "batch_inference"
)

// NormalizeWorkload maps an empty workload string to WorkloadTraining and
// reports whether the value is a recognized workload kind.
func NormalizeWorkload(w string) (string, bool) {
	switch w {
	case "", WorkloadTraining:
		return WorkloadTraining, true
	case WorkloadBatchInference:
		return WorkloadBatchInference, true
	default:
		return "", false
	}
}

type JobLease struct {
	JobID             string
	OrgID             string
	GPU               cost.GPUType
	WorkerNodeID      string
	Status            JobStatus
	TargetSteps       int
	CurrentStep       int
	PreemptionCount   int
	MaxPreemptions    int
	LatestCheckpoint  *CheckpointRef
	UpdatedAt         time.Time
	LastHeartbeatAt   time.Time
	PreemptedAt       time.Time
	LastRecoveryDurMs int64
	// CreatedAt is the submission time; zero for leases restored from
	// snapshots written before the field existed (callers fall back to
	// UpdatedAt).
	CreatedAt         time.Time
	Telemetry         *JobTelemetry
	ObservedActiveSec float64
	// Workload is the job kind (training or batch_inference); empty in
	// snapshots written before workloads existed and treated as training.
	Workload string
	// Params carries workload-specific options as a raw JSON object
	// (e.g. batch_inference prompts_file, batch_size, seed). Nil for
	// training jobs.
	Params json.RawMessage
}

// ObservedTrainingSeconds returns measured active training seconds across all
// worker attempts: prior attempts folded at reassignment plus the elapsed time
// reported by the latest heartbeat telemetry.
func (j JobLease) ObservedTrainingSeconds() float64 {
	total := j.ObservedActiveSec
	if j.Telemetry != nil && j.Telemetry.TrainElapsedSec > 0 {
		total += j.Telemetry.TrainElapsedSec
	}
	return total
}

type CoordinatorStats struct {
	JobsByStatus           map[JobStatus]int
	TotalPreemptions       int
	TotalCheckpoints       int
	MaxRecoveryDurMs       int64
	TotalObservedActiveSec float64
	JobsWithTelemetry      int
}

type Coordinator struct {
	mu               sync.RWMutex
	jobs             map[string]*JobLease
	nodes            map[string]*WorkerNode
	nodeTTL          time.Duration
	now              func() time.Time
	totalCheckpoints int
	sink             events.Sink
	eventSeq         atomic.Uint64
	placement        PlacementScore
}

// DefaultNodeTTL is how long a node may go without a heartbeat before the
// auto-assigner stops considering it.
const DefaultNodeTTL = 90 * time.Second

func NewCoordinator() *Coordinator {
	return &Coordinator{
		jobs:    make(map[string]*JobLease),
		nodes:   make(map[string]*WorkerNode),
		nodeTTL: DefaultNodeTTL,
		now:     time.Now,
	}
}

func (c *Coordinator) WithClock(clock func() time.Time) *Coordinator {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = clock
	return c
}

// WithEventSink configures an optional event sink for job lifecycle transitions.
func (c *Coordinator) WithEventSink(sink events.Sink) *Coordinator {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sink = sink
	return c
}

// WithNodeTTL configures how long a registered node may go without a
// heartbeat before auto-assignment treats it as offline.
func (c *Coordinator) WithNodeTTL(ttl time.Duration) *Coordinator {
	c.mu.Lock()
	defer c.mu.Unlock()
	if ttl > 0 {
		c.nodeTTL = ttl
	}
	return c
}

// WithPlacementScorer sets the cost model used to rank auto-assign
// candidates. The scorer must not call back into the Coordinator (it runs
// under the coordinator lock). A nil scorer preserves the capacity-only
// heuristic.
func (c *Coordinator) WithPlacementScorer(scorer PlacementScore) *Coordinator {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.placement = scorer
	return c
}

func (c *Coordinator) newEvent(eventType events.EventType, lease JobLease) events.Event {
	seq := c.eventSeq.Add(1)
	return events.Event{
		ID:        fmt.Sprintf("evt-%d", seq),
		Type:      eventType,
		OrgID:     lease.OrgID,
		JobID:     lease.JobID,
		Step:      lease.CurrentStep,
		Status:    string(lease.Status),
		Timestamp: lease.UpdatedAt,
	}
}

// SubmitJobOption customizes job submission.
type SubmitJobOption func(*submitJobConfig)

type submitJobConfig struct {
	workload string
	params   json.RawMessage
}

// WithWorkload sets the job workload kind and its params object. workload
// must be "training" (default) or "batch_inference"; params must be a
// valid JSON object or nil.
func WithWorkload(workload string, params json.RawMessage) SubmitJobOption {
	return func(c *submitJobConfig) {
		c.workload = workload
		c.params = params
	}
}

func (c *Coordinator) SubmitJob(jobID, orgID string, gpu cost.GPUType, targetSteps, maxPreemptions int, opts ...SubmitJobOption) (JobLease, error) {
	if jobID == "" || orgID == "" || targetSteps <= 0 || maxPreemptions < 0 {
		return JobLease{}, fmt.Errorf("%w: invalid job parameters", ErrInvalidTransition)
	}
	if _, err := cost.LookupQuote(gpu); err != nil {
		return JobLease{}, err
	}
	cfg := submitJobConfig{}
	for _, opt := range opts {
		opt(&cfg)
	}
	workload, ok := NormalizeWorkload(cfg.workload)
	if !ok {
		return JobLease{}, fmt.Errorf("%w: unknown workload %q", ErrInvalidTransition, cfg.workload)
	}
	if len(cfg.params) > 0 {
		var probe map[string]json.RawMessage
		if err := json.Unmarshal(cfg.params, &probe); err != nil || probe == nil {
			return JobLease{}, fmt.Errorf("%w: params must be a JSON object", ErrInvalidTransition)
		}
	}

	var sink events.Sink
	var evt *events.Event
	defer func() {
		if sink != nil && evt != nil {
			sink.Emit(*evt)
		}
	}()

	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.jobs[jobID]; exists {
		return JobLease{}, fmt.Errorf("%w: %s", ErrJobExists, jobID)
	}

	lease := &JobLease{
		JobID:          jobID,
		OrgID:          orgID,
		GPU:            gpu,
		Status:         StatusQueued,
		TargetSteps:    targetSteps,
		MaxPreemptions: maxPreemptions,
		UpdatedAt:      c.now(),
		CreatedAt:      c.now(),
		Workload:       workload,
	}
	if len(cfg.params) > 0 {
		lease.Params = append(json.RawMessage(nil), cfg.params...)
	}
	c.jobs[jobID] = lease
	cloned := cloneLease(lease)
	if c.sink != nil {
		sink = c.sink
		e := c.newEvent(events.EventJobSubmitted, cloned)
		evt = &e
	}
	return cloned, nil
}

func (c *Coordinator) AssignWorker(jobID, workerNodeID string) (JobLease, error) {
	var sink events.Sink
	var evt *events.Event
	defer func() {
		if sink != nil && evt != nil {
			sink.Emit(*evt)
		}
	}()

	c.mu.Lock()
	defer c.mu.Unlock()

	job, ok := c.jobs[jobID]
	if !ok {
		return JobLease{}, fmt.Errorf("%w: %s", ErrJobNotFound, jobID)
	}
	if job.Status != StatusQueued && job.Status != StatusMigrating {
		return JobLease{}, fmt.Errorf("%w: cannot assign worker in state %s", ErrInvalidTransition, job.Status)
	}

	cloned, err := c.assignWorkerLocked(job, workerNodeID)
	if err != nil {
		return JobLease{}, err
	}
	if c.sink != nil {
		sink = c.sink
		e := c.newEvent(events.EventJobAssigned, cloned)
		evt = &e
	}
	return cloned, nil
}

func (c *Coordinator) Heartbeat(jobID, workerNodeID string) (JobLease, error) {
	return c.HeartbeatWithTelemetry(jobID, workerNodeID, nil)
}

// HeartbeatWithTelemetry records a worker heartbeat, optionally storing
// worker-reported training telemetry on the lease. Negative telemetry values
// are clamped to zero.
func (c *Coordinator) HeartbeatWithTelemetry(jobID, workerNodeID string, tel *JobTelemetry) (JobLease, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	job, ok := c.jobs[jobID]
	if !ok {
		return JobLease{}, fmt.Errorf("%w: %s", ErrJobNotFound, jobID)
	}
	if job.Status != StatusRunning {
		return JobLease{}, fmt.Errorf("%w: cannot heartbeat job in state %s", ErrInvalidTransition, job.Status)
	}
	if job.WorkerNodeID != workerNodeID {
		return JobLease{}, fmt.Errorf("%w: got %q, active %q", ErrWorkerMismatch, workerNodeID, job.WorkerNodeID)
	}

	now := c.now()
	job.LastHeartbeatAt = now
	job.UpdatedAt = now
	if tel != nil {
		cp := *tel
		cp.Step = max(cp.Step, 0)
		cp.Loss = max(cp.Loss, 0)
		cp.StepTimeMs = max(cp.StepTimeMs, 0)
		cp.TrainElapsedSec = max(cp.TrainElapsedSec, 0)
		cp.CheckpointBytes = max(cp.CheckpointBytes, 0)
		cp.ReportedAt = now
		job.Telemetry = &cp
	}
	return cloneLease(job), nil
}

func (c *Coordinator) ReapStaleLeases(ttl time.Duration) []JobLease {
	if ttl <= 0 {
		return nil
	}

	var sink events.Sink
	var evts []events.Event
	defer func() {
		if sink != nil {
			for _, e := range evts {
				sink.Emit(e)
			}
		}
	}()

	c.mu.Lock()
	defer c.mu.Unlock()

	now := c.now()
	var reaped []JobLease
	for _, job := range c.jobs {
		if job.Status != StatusRunning {
			continue
		}
		if now.Sub(job.LastHeartbeatAt) <= ttl {
			continue
		}
		evtType := events.EventJobPreempted
		if job.PreemptionCount >= job.MaxPreemptions {
			job.Status = StatusFailed
			evtType = events.EventJobFailed
		} else {
			job.Status = StatusMigrating
		}
		job.PreemptionCount++
		job.PreemptedAt = now
		job.UpdatedAt = now
		job.WorkerNodeID = ""
		cloned := cloneLease(job)
		reaped = append(reaped, cloned)
		if c.sink != nil {
			sink = c.sink
			evts = append(evts, c.newEvent(evtType, cloned))
		}
	}
	return reaped
}

func (c *Coordinator) NotifySIGTERM(jobID string) (JobLease, error) {
	var sink events.Sink
	var evt *events.Event
	defer func() {
		if sink != nil && evt != nil {
			sink.Emit(*evt)
		}
	}()

	c.mu.Lock()
	defer c.mu.Unlock()

	job, ok := c.jobs[jobID]
	if !ok {
		return JobLease{}, fmt.Errorf("%w: %s", ErrJobNotFound, jobID)
	}
	if job.Status == StatusCheckpointing || job.Status == StatusMigrating {
		return cloneLease(job), nil
	}
	if job.Status != StatusRunning {
		return JobLease{}, fmt.Errorf("%w: cannot preempt job in state %s", ErrInvalidTransition, job.Status)
	}
	if job.PreemptionCount >= job.MaxPreemptions {
		job.Status = StatusFailed
		job.UpdatedAt = c.now()
		cloned := cloneLease(job)
		if c.sink != nil {
			sink = c.sink
			e := c.newEvent(events.EventJobFailed, cloned)
			evt = &e
		}
		return cloned, ErrMaxPreemptions
	}

	now := c.now()
	job.Status = StatusCheckpointing
	job.PreemptionCount++
	job.PreemptedAt = now
	job.UpdatedAt = now
	cloned := cloneLease(job)
	if c.sink != nil {
		sink = c.sink
		e := c.newEvent(events.EventJobPreempted, cloned)
		evt = &e
	}
	return cloned, nil
}

func (c *Coordinator) CommitCheckpoint(jobID string, ref CheckpointRef) (JobLease, error) {
	var sink events.Sink
	var evt *events.Event
	defer func() {
		if sink != nil && evt != nil {
			sink.Emit(*evt)
		}
	}()

	c.mu.Lock()
	defer c.mu.Unlock()

	job, ok := c.jobs[jobID]
	if !ok {
		return JobLease{}, fmt.Errorf("%w: %s", ErrJobNotFound, jobID)
	}
	if ref.Step < job.CurrentStep {
		return JobLease{}, fmt.Errorf("%w: got %d, current %d", ErrInvalidStep, ref.Step, job.CurrentStep)
	}
	if job.Status != StatusRunning && job.Status != StatusCheckpointing {
		return JobLease{}, fmt.Errorf("%w: cannot commit checkpoint in state %s", ErrInvalidTransition, job.Status)
	}

	cp := ref
	job.LatestCheckpoint = &cp
	job.CurrentStep = ref.Step
	job.UpdatedAt = c.now()
	c.totalCheckpoints++

	evtType := events.EventJobCheckpointed
	if ref.Step >= job.TargetSteps {
		job.Status = StatusCompleted
		evtType = events.EventJobCompleted
	} else if job.Status == StatusCheckpointing {
		job.Status = StatusMigrating
		job.WorkerNodeID = ""
	}
	cloned := cloneLease(job)
	if c.sink != nil {
		sink = c.sink
		e := c.newEvent(evtType, cloned)
		evt = &e
	}
	return cloned, nil
}

// CancelJob transitions a non-terminal job to StatusCancelled, clearing its
// active worker assignment. Cancelling an already-cancelled job is idempotent.
func (c *Coordinator) CancelJob(jobID string) (JobLease, error) {
	var sink events.Sink
	var evt *events.Event
	defer func() {
		if sink != nil && evt != nil {
			sink.Emit(*evt)
		}
	}()

	c.mu.Lock()
	defer c.mu.Unlock()

	job, ok := c.jobs[jobID]
	if !ok {
		return JobLease{}, fmt.Errorf("%w: %s", ErrJobNotFound, jobID)
	}
	if job.Status == StatusCancelled {
		return cloneLease(job), nil
	}
	if job.Status == StatusCompleted || job.Status == StatusFailed {
		return JobLease{}, fmt.Errorf("%w: cannot cancel job in state %s", ErrInvalidTransition, job.Status)
	}

	job.Status = StatusCancelled
	job.WorkerNodeID = ""
	job.UpdatedAt = c.now()
	cloned := cloneLease(job)
	if c.sink != nil {
		sink = c.sink
		e := c.newEvent(events.EventJobCancelled, cloned)
		evt = &e
	}
	return cloned, nil
}

func (c *Coordinator) GetJob(jobID string) (JobLease, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	job, ok := c.jobs[jobID]
	if !ok {
		return JobLease{}, fmt.Errorf("%w: %s", ErrJobNotFound, jobID)
	}
	return cloneLease(job), nil
}

// ListJobs returns cloned leases belonging to orgID sorted by JobID.
func (c *Coordinator) ListJobs(orgID string) []JobLease {
	c.mu.RLock()
	defer c.mu.RUnlock()

	var out []JobLease
	for _, job := range c.jobs {
		if job.OrgID == orgID {
			out = append(out, cloneLease(job))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].JobID < out[j].JobID
	})
	return out
}

// Stats returns an aggregate snapshot of coordinator job counts, preemptions,
// checkpoints, and maximum recovery duration.
func (c *Coordinator) Stats() CoordinatorStats {
	c.mu.RLock()
	defer c.mu.RUnlock()

	stats := CoordinatorStats{
		JobsByStatus: map[JobStatus]int{
			StatusQueued:        0,
			StatusRunning:       0,
			StatusCheckpointing: 0,
			StatusMigrating:     0,
			StatusCompleted:     0,
			StatusFailed:        0,
			StatusCancelled:     0,
		},
		TotalCheckpoints: c.totalCheckpoints,
	}

	for _, job := range c.jobs {
		stats.JobsByStatus[job.Status]++
		stats.TotalPreemptions += job.PreemptionCount
		stats.TotalObservedActiveSec += job.ObservedTrainingSeconds()
		if job.Telemetry != nil {
			stats.JobsWithTelemetry++
		}
		if job.LastRecoveryDurMs > stats.MaxRecoveryDurMs {
			stats.MaxRecoveryDurMs = job.LastRecoveryDurMs
		}
	}

	return stats
}

func cloneLease(src *JobLease) JobLease {
	out := *src
	out.Workload, _ = NormalizeWorkload(src.Workload)
	if src.LatestCheckpoint != nil {
		cp := *src.LatestCheckpoint
		out.LatestCheckpoint = &cp
	}
	if src.Telemetry != nil {
		t := *src.Telemetry
		out.Telemetry = &t
	}
	if src.Params != nil {
		out.Params = append(json.RawMessage(nil), src.Params...)
	}
	return out
}
