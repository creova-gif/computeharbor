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

// analyticsWindow parses the optional ?window= query parameter (a Go
// duration like "720h" or "8760h") into a recency cutoff: only history
// records with activity at or after now-window contribute. Absent or
// non-positive values mean all retained history.
func analyticsWindow(r *http.Request) (time.Time, error) {
	raw := strings.TrimSpace(r.URL.Query().Get("window"))
	if raw == "" {
		return time.Time{}, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return time.Time{}, err
	}
	if d <= 0 {
		return time.Time{}, nil
	}
	return time.Now().Add(-d), nil
}

// handleAnalyticsSummary returns aggregated job history analytics for the
// requesting org: throughput, observed active compute, step timing, recovery
// latency, and per-GPU breakdowns accumulated in the history store.
// ?window= bounds the aggregation to jobs active within that duration.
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
	since, err := analyticsWindow(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid window parameter")
		return
	}
	writeJSON(w, http.StatusOK, s.historyStore.SummaryWindow(orgID, since))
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
	StepAutocorr      *float64 `json:"step_autocorr,omitempty"`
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

	since, err := analyticsWindow(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid window parameter")
		return
	}

	var gpuStats map[string]history.GPURollup
	var rollups map[string]history.JobRollup
	historyEnabled := s.historyStore != nil
	if historyEnabled {
		sum := s.historyStore.SummaryWindow(orgID, since)
		gpuStats = sum.GPUBreakdown
		rollups = make(map[string]history.JobRollup)
		for _, j := range s.historyStore.Jobs(orgID) {
			if since.IsZero() || !j.LastSeen.Before(since) {
				rollups[j.JobID] = j
			}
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
		source := ""
		// Preferred estimator: cumulative observed rate = active seconds /
		// steps done. Offline evaluation over live heartbeat captures
		// (EXP-003) showed it beats marginal/windowed rates: dev-machine
		// step times are non-stationary (BLAS warmup, scheduler noise),
		// so short-window rates swing 10-100x while the cumulative average
		// stays within ~0.7 median APE. It also includes per-step overhead
		// that last-step telemetry misses and is resume-safe (prior
		// attempts fold into ObservedActiveSec at reassignment).
		if observed := job.ObservedTrainingSeconds(); observed >= 0.2 && progress >= 50 {
			stepMs = observed * 1000.0 / float64(progress)
			source = "rate"
		}
		// Fallback: median of the job's retained per-heartbeat step-time
		// samples — robust to single-sample spikes once >=8 exist.
		if stepMs == 0 {
			if r, ok := rollups[job.JobID]; ok && len(r.StepSeries) >= 8 {
				if med := medianStepSeries(r.StepSeries); med > 0 {
					stepMs = med
					source = "smoothed"
				}
			}
		}
		if stepMs == 0 {
			if job.Telemetry != nil && job.Telemetry.StepTimeMs > 0 {
				stepMs = job.Telemetry.StepTimeMs
				source = "measured"
			} else if g, ok := gpuStats[fv.GPU]; ok && g.AvgStepTimeMs > 0 {
				stepMs = g.AvgStepTimeMs
				source = "historical"
			}
		}
		if stepMs > 0 {
			fv.StepTimeMs = stepMs
			fv.StepTimeSource = source
		}
		if job.Status != orchestrator.StatusQueued && stepMs > 0 && remaining > 0 {
			eta := float64(remaining) * stepMs / 1000.0
			total := fv.ObservedActiveSec + eta
			fv.EtaSec = &eta
			fv.PredictedTotalSec = &total

			// Step-time dispersion diagnostics: std prefers the job's own
			// heartbeat samples (>=3), else the pooled per-SKU stddev from
			// history; rho is lag-1 autocorrelation of the retained series
			// (>=8 samples). Reported for observability — the upper bound
			// below is a calibrated multiplier, not this distribution.
			stdMs := 0.0
			rho := 0.0
			if r, ok := rollups[job.JobID]; ok {
				if r.StepTimeSamples >= 3 {
					mean := r.StepTimeMsSum / float64(r.StepTimeSamples)
					variance := r.StepTimeMsSqSum/float64(r.StepTimeSamples) - mean*mean
					if variance > 0 {
						stdMs = math.Sqrt(variance)
					}
				}
				if len(r.StepSeries) >= 8 {
					rho = lag1Autocorr(r.StepSeries)
					fv.StepAutocorr = &rho
				}
			}
			if stdMs == 0 {
				if g, ok := gpuStats[fv.GPU]; ok {
					stdMs = g.StepTimeStdMs
				}
			}
			if stdMs > 0 {
				fv.StepTimeStdMs = stdMs
			}

			// ETA upper bound: calibrated multiplier on the point ETA.
			// EXP-003's live calibration (experiments/eta-calibration)
			// showed remaining time is dominated by regime shifts —
			// BLAS/scheduler noise, preemption gap — that a
			// step-time-distribution bound cannot model: the old
			// sqrt-scaled bound covered 44-74% of samples. Offline
			// evaluation over two captured trace sets found fixed
			// per-workload multipliers reach ~95-100% coverage:
			// training step times are far less stationary than batch
			// inference's cumulative-average record time, so it gets
			// the wider factor. Lab-calibrated — revisit on pilot
			// hardware before external claims.
			factor := 8.0
			if job.Workload == orchestrator.WorkloadBatchInference {
				factor = 2.0
			}
			upper := eta * factor
			fv.EtaSecUpper = &upper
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
// -profiles-file-loadable document: one profile per (gpu, provider,
// region) pool bucket with observed recovery seconds, preemption rate, and
// sample count. Labeled pools produce per-pool profiles (exact Lookup
// match for fleet ranking and auto-placement); unlabeled pools produce
// SKU-scoped profiles for LookupGPU. ?window= decays stale observations —
// pass e.g. window=720h so only recently-active pools feed the ranker.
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
	since, err := analyticsWindow(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid window parameter")
		return
	}

	sum := s.historyStore.SummaryWindow(orgID, since)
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

// lag1Autocorr estimates the lag-1 autocorrelation of a step-time series,
// clamped to [-0.95, 0.95] so the ETA bound's (1+rho)/(1-rho) variance
// inflation factor stays finite. Returns 0 for degenerate (zero-variance)
// series.
// medianStepSeries returns the median of a step-time sample series. The
// input is copied before sorting so the retained ring is not mutated.
func medianStepSeries(series []float64) float64 {
	if len(series) == 0 {
		return 0
	}
	sorted := make([]float64, len(series))
	copy(sorted, series)
	sort.Float64s(sorted)
	n := len(sorted)
	if n%2 == 1 {
		return sorted[n/2]
	}
	return (sorted[n/2-1] + sorted[n/2]) / 2
}

func lag1Autocorr(series []float64) float64 {
	n := len(series)
	if n < 3 {
		return 0
	}
	var mean float64
	for _, v := range series {
		mean += v
	}
	mean /= float64(n)
	var num, denom float64
	for i := 0; i < n-1; i++ {
		d0 := series[i] - mean
		d1 := series[i+1] - mean
		num += d0 * d1
		denom += d0 * d0
	}
	denom += (series[n-1] - mean) * (series[n-1] - mean)
	if denom == 0 {
		return 0
	}
	rho := num / denom
	if rho > 0.95 {
		return 0.95
	}
	if rho < -0.95 {
		return -0.95
	}
	return rho
}
