package server

import (
	"math"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/creova-gif/computeharbor/pkg/cost"
	"github.com/creova-gif/computeharbor/pkg/history"
	"github.com/creova-gif/computeharbor/pkg/orchestrator"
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

// forecastJobView is one non-terminal job with its predicted completion.
type forecastJobView struct {
	JobID             string   `json:"job_id"`
	GPU               string   `json:"gpu"`
	Status            string   `json:"status"`
	WorkerNodeID      string   `json:"worker_node_id,omitempty"`
	CurrentStep       int      `json:"current_step"`
	TargetSteps       int      `json:"target_steps"`
	RemainingSteps    int      `json:"remaining_steps"`
	StepTimeMs        float64  `json:"step_time_ms,omitempty"`
	StepTimeStdMs     float64  `json:"step_time_std_ms,omitempty"`
	StepTimeSource    string   `json:"step_time_source,omitempty"`
	EtaSec            *float64 `json:"eta_sec"`
	EtaSecUpper       *float64 `json:"eta_sec_upper"`
	PredictedTotalSec *float64 `json:"predicted_total_sec"`
	PreemptionCount   int      `json:"preemption_count"`
	ObservedActiveSec float64  `json:"observed_active_sec"`
}

// capacitySKUView answers "how many jobs of this SKU fit right now" by
// comparing queued/active demand against free units on non-stale nodes.
type capacitySKUView struct {
	GPU        string `json:"gpu"`
	QueuedJobs int    `json:"queued_jobs"`
	ActiveJobs int    `json:"active_jobs"`
	FreeUnits  int    `json:"free_units"`
	FitsQueued bool   `json:"fits_queued"`
}

// forecastView is the capacity-planning response: per-job ETAs, per-SKU
// capacity answers, and observed per-GPU interruption/step statistics from
// accumulated job history.
type forecastView struct {
	OrgID          string                       `json:"org_id"`
	GeneratedAt    time.Time                    `json:"generated_at"`
	Jobs           []forecastJobView            `json:"jobs"`
	Capacity       []capacitySKUView            `json:"capacity"`
	GPUStats       map[string]history.GPURollup `json:"gpu_stats,omitempty"`
	Demand         *history.DemandStats         `json:"demand,omitempty"`
	HistoryEnabled bool                         `json:"history_enabled"`
}

// handleAnalyticsForecast returns duration/ETA predictions for non-terminal
// jobs, per-SKU queue-depth capacity answers from the fleet registry, and
// per-GPU interruption statistics derived from job history. Step times come
// from live job telemetry when present, falling back to the observed
// historical average for the SKU.
func (s *Server) handleAnalyticsForecast(w http.ResponseWriter, r *http.Request) {
	orgID := strings.TrimSpace(r.Header.Get("X-Org-ID"))
	if orgID == "" {
		writeError(w, http.StatusForbidden, "X-Org-ID header is required")
		return
	}

	var gpuStats map[string]history.GPURollup
	var rollups map[string]history.JobRollup
	historyEnabled := s.historyStore != nil
	if historyEnabled {
		sum := s.historyStore.Summary(orgID)
		gpuStats = sum.GPUBreakdown
		rollups = make(map[string]history.JobRollup)
		for _, j := range s.historyStore.Jobs(orgID) {
			rollups[j.JobID] = j
		}
	}

	view := forecastView{
		OrgID:          orgID,
		GeneratedAt:    time.Now().UTC(),
		Jobs:           []forecastJobView{},
		Capacity:       []capacitySKUView{},
		GPUStats:       gpuStats,
		HistoryEnabled: historyEnabled,
	}
	if historyEnabled {
		d := s.historyStore.Demand(orgID)
		view.Demand = &d
	}

	queued := make(map[string]int)
	active := make(map[string]int)
	freeUnits := make(map[string]int)

	for _, job := range s.coord.ListJobs(orgID) {
		switch job.Status {
		case orchestrator.StatusQueued:
			queued[string(job.GPU)]++
		case orchestrator.StatusRunning, orchestrator.StatusCheckpointing, orchestrator.StatusMigrating:
			active[string(job.GPU)]++
		default:
			continue
		}

		progress := job.CurrentStep
		if job.Telemetry != nil && job.Telemetry.Step > progress {
			progress = job.Telemetry.Step
		}
		remaining := job.TargetSteps - progress
		if remaining < 0 {
			remaining = 0
		}

		fv := forecastJobView{
			JobID:             job.JobID,
			GPU:               string(job.GPU),
			Status:            string(job.Status),
			WorkerNodeID:      job.WorkerNodeID,
			CurrentStep:       progress,
			TargetSteps:       job.TargetSteps,
			RemainingSteps:    remaining,
			PreemptionCount:   job.PreemptionCount,
			ObservedActiveSec: job.ObservedTrainingSeconds(),
		}

		stepMs := 0.0
		if job.Telemetry != nil && job.Telemetry.StepTimeMs > 0 {
			stepMs = job.Telemetry.StepTimeMs
			fv.StepTimeSource = "measured"
		} else if g, ok := gpuStats[fv.GPU]; ok && g.AvgStepTimeMs > 0 {
			stepMs = g.AvgStepTimeMs
			fv.StepTimeSource = "historical"
		}
		if stepMs > 0 {
			fv.StepTimeMs = stepMs
		}
		if job.Status != orchestrator.StatusQueued && stepMs > 0 && remaining > 0 {
			eta := float64(remaining) * stepMs / 1000.0
			total := fv.ObservedActiveSec + eta
			fv.EtaSec = &eta
			fv.PredictedTotalSec = &total

			// Approximate upper ETA bound: remaining steps at mean + 1.645
			// standard deviations of observed step time (per-step
			// independence assumed, so this is conservative). Std prefers
			// the job's own heartbeat samples (>=3), else the pooled
			// per-SKU stddev from history.
			stdMs := 0.0
			if r, ok := rollups[job.JobID]; ok && r.StepTimeSamples >= 3 {
				mean := r.StepTimeMsSum / float64(r.StepTimeSamples)
				variance := r.StepTimeMsSqSum/float64(r.StepTimeSamples) - mean*mean
				if variance > 0 {
					stdMs = math.Sqrt(variance)
				}
			} else if g, ok := gpuStats[fv.GPU]; ok {
				stdMs = g.StepTimeStdMs
			}
			if stdMs > 0 {
				fv.StepTimeStdMs = stdMs
				upper := float64(remaining) * (stepMs + 1.645*stdMs) / 1000.0
				fv.EtaSecUpper = &upper
			}
		}
		view.Jobs = append(view.Jobs, fv)
	}

	skUs := make(map[string]bool)
	for gpu := range queued {
		skUs[gpu] = true
	}
	for gpu := range active {
		skUs[gpu] = true
	}
	for _, node := range s.coord.ListNodes(orgID) {
		if node.Stale {
			continue
		}
		for _, g := range node.GPUs {
			gpu := string(g.GPU)
			skUs[gpu] = true
			freeUnits[gpu] += g.Available
		}
	}
	for gpu := range skUs {
		view.Capacity = append(view.Capacity, capacitySKUView{
			GPU:        gpu,
			QueuedJobs: queued[gpu],
			ActiveJobs: active[gpu],
			FreeUnits:  freeUnits[gpu],
			FitsQueued: freeUnits[gpu] >= queued[gpu],
		})
	}
	sort.Slice(view.Capacity, func(i, j int) bool { return view.Capacity[i].GPU < view.Capacity[j].GPU })

	writeJSON(w, http.StatusOK, view)
}

// handleAnalyticsProfiles exports accumulated job history as a
// -profiles-file-loadable document: one SKU-scoped profile per GPU with
// observed recovery seconds, preemption rate, and sample count. SKU-scoped
// profiles (empty provider/region) feed LookupGPU in per-GPU cost ranking
// but never match per-pool fleet ranking, which keeps catalog constants —
// honest degradation until per-pool telemetry attribution exists.
// steps_per_sec is intentionally omitted: organic step times are
// workload-dependent and would misrepresent pool performance.
func (s *Server) handleAnalyticsProfiles(w http.ResponseWriter, r *http.Request) {
	orgID := strings.TrimSpace(r.Header.Get("X-Org-ID"))
	if orgID == "" {
		writeError(w, http.StatusForbidden, "X-Org-ID header is required")
		return
	}
	if s.historyStore == nil {
		writeError(w, http.StatusServiceUnavailable, "history store is not enabled")
		return
	}

	sum := s.historyStore.Summary(orgID)
	file := cost.ProfilesFile{Profiles: []cost.PoolProfile{}}
	// Every job lands in exactly one pool bucket: labeled nodes produce
	// per-pool profiles (exact Lookup match for fleet ranking), unlabeled
	// nodes produce SKU-scoped profiles (LookupGPU only). No double-counting.
	for _, p := range sum.PoolBreakdown {
		if p.StepTimeSamples < cost.MinProfileSamples {
			continue
		}
		file.Profiles = append(file.Profiles, cost.PoolProfile{
			GPU:             cost.GPUType(p.GPU),
			Provider:        p.Provider,
			Region:          p.Region,
			Samples:         p.StepTimeSamples,
			RecoverySeconds: p.AvgRecoveryDurMs / 1000.0,
			// Availability is unused by LookupGPU; per-pool Lookup matches
			// labeled profiles for fleet ranking where 1.0 is neutral.
			Availability:    1.0,
			PreemptionRateH: p.PreemptionRateH,
		})
	}
	sort.Slice(file.Profiles, func(i, j int) bool {
		pi, pj := file.Profiles[i], file.Profiles[j]
		return string(pi.GPU)+pi.Provider+pi.Region < string(pj.GPU)+pj.Provider+pj.Region
	})
	writeJSON(w, http.StatusOK, file)
}
