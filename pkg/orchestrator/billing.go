package orchestrator

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/creova-gif/computeharbor/pkg/cost"
)

const (
	defaultSecondsPerStep  = 10.0
	defaultRecoverySeconds = 12.0
)

// ErrInvalidOrgID is returned when an empty organization identifier is provided.
var ErrInvalidOrgID = errors.New("org_id is required")

// BillingSummary aggregates spot vs on-demand cost estimates and savings for an organization.
type BillingSummary struct {
	OrgID                string  `json:"org_id"`
	TotalJobs            int     `json:"total_jobs"`
	CompletedJobs        int     `json:"completed_jobs"`
	TotalSteps           int     `json:"total_steps"`
	TotalPreemptions     int     `json:"total_preemptions"`
	EstimatedOnDemandUSD float64 `json:"estimated_on_demand_usd"`
	EstimatedSpotUSD     float64 `json:"estimated_spot_usd"`
	PlatformFeeUSD       float64 `json:"platform_fee_usd"`
	NetSavingsUSD        float64 `json:"net_savings_usd"`
	NetSavingsFraction   float64 `json:"net_savings_fraction"`
	JobsWithTelemetry    int     `json:"jobs_with_telemetry"`
	ObservedActiveSec    float64 `json:"observed_active_sec"`
}

// jobCostEstimate computes the spot-vs-on-demand estimate for a single job.
// ok is false for jobs with no completed steps (nothing billable yet).
func jobCostEstimate(job JobLease, feeFraction float64) (cost.EstimateResult, bool, error) {
	if job.CurrentStep <= 0 {
		return cost.EstimateResult{}, false, nil
	}

	// Prefer worker-measured wall-clock training time; fall back to the
	// per-step estimate for jobs that have not reported telemetry yet.
	activeHrs := float64(job.CurrentStep) * (defaultSecondsPerStep / 3600.0)
	if observed := job.ObservedTrainingSeconds(); observed > 0 {
		activeHrs = observed / 3600.0
	}
	recoverySeconds := defaultRecoverySeconds
	if job.LastRecoveryDurMs > 0 {
		recoverySeconds = float64(job.LastRecoveryDurMs) / 1000.0
	}
	est, err := cost.Calculate(cost.EstimateRequest{
		GPU:                job.GPU,
		GPUCount:           1,
		ActiveTrainingHrs:  activeHrs,
		ExpectedPreempts:   job.PreemptionCount,
		RecoverySeconds:    recoverySeconds,
		SavingsFeeFraction: feeFraction,
	})
	if err != nil {
		return cost.EstimateResult{}, false, err
	}
	return est, true, nil
}

// jobCreatedAt returns the job submission time, falling back to UpdatedAt
// for leases restored from snapshots predating the CreatedAt field.
func jobCreatedAt(job JobLease) time.Time {
	if !job.CreatedAt.IsZero() {
		return job.CreatedAt
	}
	return job.UpdatedAt
}

// summarizeJobs aggregates billing totals over an explicit job set.
func summarizeJobs(jobs []JobLease, orgID string, feeFraction float64) (BillingSummary, error) {
	summary := BillingSummary{
		OrgID:     orgID,
		TotalJobs: len(jobs),
	}

	var totalOnDemand, totalSpot, totalFee, totalNetSavings float64
	var rawOnDemand, rawNetCustomer float64
	for _, job := range jobs {
		if job.Status == StatusCompleted {
			summary.CompletedJobs++
		}
		summary.TotalSteps += job.CurrentStep
		summary.TotalPreemptions += job.PreemptionCount

		if job.Telemetry != nil {
			summary.JobsWithTelemetry++
		}
		summary.ObservedActiveSec += job.ObservedTrainingSeconds()

		est, ok, err := jobCostEstimate(job, feeFraction)
		if err != nil {
			return BillingSummary{}, err
		}
		if !ok {
			continue
		}

		totalOnDemand += est.OnDemandCostUSD
		totalSpot += est.RawSpotCostUSD
		totalFee += est.PlatformFeeUSD
		totalNetSavings += est.OnDemandCostUSD - est.NetCustomerCostUSD
		rawOnDemand += est.OnDemandCostUSDRaw
		rawNetCustomer += est.NetCustomerCostUSDRaw
	}

	summary.EstimatedOnDemandUSD = round4(totalOnDemand)
	summary.EstimatedSpotUSD = round4(totalSpot)
	summary.PlatformFeeUSD = round4(totalFee)
	summary.NetSavingsUSD = round4(totalNetSavings)
	summary.ObservedActiveSec = round4(summary.ObservedActiveSec)
	// Prefer unrounded per-job costs: rounded fields collapse sub-cent jobs
	// (fast synthetic workloads) to zero and would zero out the fraction.
	if rawOnDemand > 0 {
		summary.NetSavingsFraction = round4((rawOnDemand - rawNetCustomer) / rawOnDemand)
	} else if totalOnDemand > 0 {
		summary.NetSavingsFraction = round4(totalNetSavings / totalOnDemand)
	}

	return summary, nil
}

// BillingSummary aggregates estimated on-demand vs spot costs, platform fees,
// and net savings across all jobs belonging to orgID.
func (c *Coordinator) BillingSummary(orgID string, feeFraction float64) (BillingSummary, error) {
	orgID = strings.TrimSpace(orgID)
	if orgID == "" {
		return BillingSummary{}, ErrInvalidOrgID
	}
	if math.IsNaN(feeFraction) || math.IsInf(feeFraction, 0) || feeFraction < 0 || feeFraction > 0.5 {
		return BillingSummary{}, cost.ErrInvalidFee
	}

	return summarizeJobs(c.ListJobs(orgID), orgID, feeFraction)
}

// InvoiceLine is one billable job's cost breakdown for invoice export.
type InvoiceLine struct {
	JobID           string    `json:"job_id"`
	GPU             string    `json:"gpu"`
	Status          string    `json:"status"`
	Workload        string    `json:"workload"`
	CreatedAt       time.Time `json:"created_at"`
	Steps           int       `json:"steps"`
	Preemptions     int       `json:"preemptions"`
	ActiveHours     float64   `json:"active_hours"`
	OnDemandCostUSD float64   `json:"on_demand_cost_usd"`
	SpotCostUSD     float64   `json:"spot_cost_usd"`
	PlatformFeeUSD  float64   `json:"platform_fee_usd"`
	NetCustomerUSD  float64   `json:"net_customer_cost_usd"`
	NetSavingsUSD   float64   `json:"net_savings_usd"`
}

// BillingInvoice is an invoice-ready export: the billing summary plus one
// cost line per job. Period, when non-empty, must be YYYY-MM and filters
// jobs by submission month (jobs predating CreatedAt fall back to
// UpdatedAt, which can misattribute boundary months).
type BillingInvoice struct {
	OrgID       string         `json:"org_id"`
	Period      string         `json:"period,omitempty"`
	FeeFraction float64        `json:"fee_fraction"`
	GeneratedAt time.Time      `json:"generated_at"`
	Summary     BillingSummary `json:"summary"`
	Lines       []InvoiceLine  `json:"lines"`
}

// BillingInvoiceForOrg builds an invoice for orgID. feeFraction is the
// contracted platform fee; period optionally restricts to "YYYY-MM".
func (c *Coordinator) BillingInvoiceForOrg(orgID string, feeFraction float64, period string) (BillingInvoice, error) {
	orgID = strings.TrimSpace(orgID)
	if orgID == "" {
		return BillingInvoice{}, ErrInvalidOrgID
	}
	if math.IsNaN(feeFraction) || math.IsInf(feeFraction, 0) || feeFraction < 0 || feeFraction > 0.5 {
		return BillingInvoice{}, cost.ErrInvalidFee
	}

	var start, end time.Time
	if period != "" {
		parsed, err := time.Parse("2006-01", period)
		if err != nil {
			return BillingInvoice{}, fmt.Errorf("%w: period must be YYYY-MM", ErrInvalidTransition)
		}
		start = parsed.UTC()
		end = start.AddDate(0, 1, 0)
	}

	inv := BillingInvoice{
		OrgID:       orgID,
		Period:      period,
		FeeFraction: feeFraction,
		GeneratedAt: c.now().UTC(),
		Lines:       []InvoiceLine{},
	}

	var jobs []JobLease
	for _, job := range c.ListJobs(orgID) {
		if !start.IsZero() {
			created := jobCreatedAt(job)
			if created.Before(start) || !created.Before(end) {
				continue
			}
		}
		jobs = append(jobs, job)
	}

	summary, err := summarizeJobs(jobs, orgID, feeFraction)
	if err != nil {
		return BillingInvoice{}, err
	}
	inv.Summary = summary

	for _, job := range jobs {
		est, ok, err := jobCostEstimate(job, feeFraction)
		if err != nil {
			return BillingInvoice{}, err
		}
		if !ok {
			continue
		}
		line := InvoiceLine{
			JobID:           job.JobID,
			GPU:             string(job.GPU),
			Status:          string(job.Status),
			Workload:        job.Workload,
			CreatedAt:       jobCreatedAt(job),
			Steps:           job.CurrentStep,
			Preemptions:     job.PreemptionCount,
			OnDemandCostUSD: est.OnDemandCostUSD,
			SpotCostUSD:     est.RawSpotCostUSD,
			PlatformFeeUSD:  est.PlatformFeeUSD,
			NetCustomerUSD:  est.NetCustomerCostUSD,
			NetSavingsUSD:   round4(est.OnDemandCostUSD - est.NetCustomerCostUSD),
		}
		if observed := job.ObservedTrainingSeconds(); observed > 0 {
			line.ActiveHours = round4(observed / 3600.0)
		} else {
			line.ActiveHours = round4(float64(job.CurrentStep) * (defaultSecondsPerStep / 3600.0))
		}
		inv.Lines = append(inv.Lines, line)
	}

	return inv, nil
}

func round4(v float64) float64 {
	return math.Round(v*10000) / 10000
}
