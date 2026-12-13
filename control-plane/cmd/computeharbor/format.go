package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"text/tabwriter"
	"time"

	"github.com/creova-gif/computeharbor/pkg/cost"
)

// jobJSON mirrors pkg/server's jobLeaseResponse wire shape (snake_case).
type jobJSON struct {
	JobID             string  `json:"job_id"`
	OrgID             string  `json:"org_id"`
	GPU               string  `json:"gpu"`
	WorkerNodeID      string  `json:"worker_node_id"`
	Status            string  `json:"status"`
	TargetSteps       int     `json:"target_steps"`
	CurrentStep       int     `json:"current_step"`
	PreemptionCount   int     `json:"preemption_count"`
	MaxPreemptions    int     `json:"max_preemptions"`
	LastRecoveryDurMs int64   `json:"last_recovery_dur_ms"`
	UpdatedAt         string  `json:"updated_at"`
	LastHeartbeatAt   *string `json:"last_heartbeat_at"`
}

// fleetPlacementJSON mirrors pkg/cost.FleetPlacement wire shape.
type fleetPlacementJSON struct {
	Pool struct {
		GPU               string  `json:"gpu"`
		Provider          string  `json:"provider"`
		Region            string  `json:"region"`
		VRAMGB            int     `json:"vram_gb"`
		OnDemandHourlyUSD float64 `json:"on_demand_hourly_usd"`
		SpotHourlyUSD     float64 `json:"spot_hourly_usd"`
		AvailabilityScore float64 `json:"availability_score"`
	} `json:"pool"`
	EffectiveHourlyUSD float64 `json:"effective_hourly_usd"`
	NetSavingsFraction float64 `json:"net_savings_fraction"`
	CompositeScore     float64 `json:"composite_score"`
}

// billingJSON mirrors pkg/orchestrator.BillingSummary wire shape.
type billingJSON struct {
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
}

func newTable(w io.Writer) *tabwriter.Writer {
	return tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
}

func pct1(f float64) string { return fmt.Sprintf("%.1f%%", f*100) }
func usd2(f float64) string { return fmt.Sprintf("$%.2f", f) }

func renderJobsTable(body []byte, out io.Writer) error {
	trimmed := bytes.TrimSpace(body)
	var jobs []jobJSON
	if len(trimmed) > 0 && trimmed[0] == '[' {
		if err := json.Unmarshal(trimmed, &jobs); err != nil {
			return fmt.Errorf("invalid jobs response: %w", err)
		}
	} else {
		var single jobJSON
		if err := json.Unmarshal(trimmed, &single); err != nil {
			return fmt.Errorf("invalid job response: %w", err)
		}
		jobs = []jobJSON{single}
	}

	tw := newTable(out)
	fmt.Fprintln(tw, "JOB\tORG\tGPU\tSTATUS\tSTEP\tPREEMPTS\tRECOVERY\tUPDATED")
	for _, j := range jobs {
		rec := "-"
		if j.LastRecoveryDurMs > 0 {
			rec = fmt.Sprintf("%dms", j.LastRecoveryDurMs)
		}
		updated := j.UpdatedAt
		if t, err := time.Parse(time.RFC3339, j.UpdatedAt); err == nil {
			updated = t.Local().Format("2006-01-02 15:04:05")
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%d/%d\t%d/%d\t%s\t%s\n",
			j.JobID, j.OrgID, j.GPU, j.Status, j.CurrentStep, j.TargetSteps,
			j.PreemptionCount, j.MaxPreemptions, rec, updated)
	}
	return tw.Flush()
}

func renderFleetTable(body []byte, out io.Writer) error {
	var placements []fleetPlacementJSON
	if err := json.Unmarshal(bytes.TrimSpace(body), &placements); err != nil {
		return fmt.Errorf("invalid fleet response: %w", err)
	}

	tw := newTable(out)
	fmt.Fprintln(tw, "RANK\tGPU\tPROVIDER\tREGION\tVRAM\tSPOT$/HR\tEFFECTIVE$/HR\tAVAIL\tNET SAVINGS")
	for i, p := range placements {
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%dGB\t%s\t%s\t%s\t%s\n",
			i+1, p.Pool.GPU, p.Pool.Provider, p.Pool.Region, p.Pool.VRAMGB,
			usd2(p.Pool.SpotHourlyUSD), usd2(p.EffectiveHourlyUSD),
			pct1(p.Pool.AvailabilityScore), pct1(p.NetSavingsFraction))
	}
	return tw.Flush()
}

func renderBillingTable(body []byte, out io.Writer) error {
	var b billingJSON
	if err := json.Unmarshal(bytes.TrimSpace(body), &b); err != nil {
		return fmt.Errorf("invalid billing response: %w", err)
	}

	tw := newTable(out)
	fmt.Fprintln(tw, "METRIC\tVALUE")
	fmt.Fprintf(tw, "org_id\t%s\n", b.OrgID)
	fmt.Fprintf(tw, "total_jobs\t%d\n", b.TotalJobs)
	fmt.Fprintf(tw, "completed_jobs\t%d\n", b.CompletedJobs)
	fmt.Fprintf(tw, "total_steps\t%d\n", b.TotalSteps)
	fmt.Fprintf(tw, "total_preemptions\t%d\n", b.TotalPreemptions)
	fmt.Fprintf(tw, "estimated_on_demand_usd\t%s\n", usd2(b.EstimatedOnDemandUSD))
	fmt.Fprintf(tw, "estimated_spot_usd\t%s\n", usd2(b.EstimatedSpotUSD))
	fmt.Fprintf(tw, "platform_fee_usd\t%s\n", usd2(b.PlatformFeeUSD))
	fmt.Fprintf(tw, "net_savings_usd\t%s\n", usd2(b.NetSavingsUSD))
	fmt.Fprintf(tw, "net_savings_fraction\t%s\n", pct1(b.NetSavingsFraction))
	return tw.Flush()
}

func renderEstimateTable(res cost.EstimateResult, out io.Writer) error {
	tw := newTable(out)
	fmt.Fprintln(tw, "METRIC\tVALUE")
	fmt.Fprintf(tw, "gpu\t%s\n", res.Quote.GPU)
	fmt.Fprintf(tw, "provider\t%s\n", res.Quote.Provider)
	fmt.Fprintf(tw, "region\t%s\n", res.Quote.Region)
	fmt.Fprintf(tw, "vram_gb\t%d\n", res.Quote.VRAMGB)
	fmt.Fprintf(tw, "total_wall_hours\t%.2f\n", res.TotalWallHours)
	fmt.Fprintf(tw, "recovery_overhead_hours\t%.3f\n", res.RecoveryOverheadHrs)
	fmt.Fprintf(tw, "on_demand_cost_usd\t%s\n", usd2(res.OnDemandCostUSD))
	fmt.Fprintf(tw, "raw_spot_cost_usd\t%s\n", usd2(res.RawSpotCostUSD))
	fmt.Fprintf(tw, "gross_savings_usd\t%s\n", usd2(res.GrossSavingsUSD))
	fmt.Fprintf(tw, "platform_fee_usd\t%s\n", usd2(res.PlatformFeeUSD))
	fmt.Fprintf(tw, "net_customer_cost_usd\t%s\n", usd2(res.NetCustomerCostUSD))
	fmt.Fprintf(tw, "gross_savings_fraction\t%s\n", pct1(res.GrossSavingsFraction))
	fmt.Fprintf(tw, "net_savings_fraction\t%s\n", pct1(res.NetSavingsFraction))
	fmt.Fprintf(tw, "meets_target_savings\t%t\n", res.MeetsTargetSavings)
	return tw.Flush()
}

func renderRankTable(ranked []cost.EstimateResult, out io.Writer) error {
	tw := newTable(out)
	fmt.Fprintln(tw, "RANK\tGPU\tPROVIDER\tREGION\tVRAM\tNET COST\tNET SAVINGS")
	for i, r := range ranked {
		fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%dGB\t%s\t%s\n",
			i+1, r.Quote.GPU, r.Quote.Provider, r.Quote.Region, r.Quote.VRAMGB,
			usd2(r.NetCustomerCostUSD), pct1(r.NetSavingsFraction))
	}
	return tw.Flush()
}

// invoiceJSON mirrors pkg/orchestrator.BillingInvoice wire shape.
type invoiceJSON struct {
	OrgID       string      `json:"org_id"`
	Period      string      `json:"period,omitempty"`
	FeeFraction float64     `json:"fee_fraction"`
	Summary     billingJSON `json:"summary"`
	Lines       []struct {
		JobID           string  `json:"job_id"`
		GPU             string  `json:"gpu"`
		Status          string  `json:"status"`
		Workload        string  `json:"workload"`
		Steps           int     `json:"steps"`
		Preemptions     int     `json:"preemptions"`
		ActiveHours     float64 `json:"active_hours"`
		OnDemandCostUSD float64 `json:"on_demand_cost_usd"`
		SpotCostUSD     float64 `json:"spot_cost_usd"`
		PlatformFeeUSD  float64 `json:"platform_fee_usd"`
		NetCustomerUSD  float64 `json:"net_customer_cost_usd"`
		NetSavingsUSD   float64 `json:"net_savings_usd"`
	} `json:"lines"`
}

func renderInvoiceTable(body []byte, out io.Writer) error {
	var inv invoiceJSON
	if err := json.Unmarshal(bytes.TrimSpace(body), &inv); err != nil {
		return fmt.Errorf("invalid invoice response: %w", err)
	}

	tw := newTable(out)
	fmt.Fprintln(tw, "JOB\tGPU\tSTATUS\tWORKLOAD\tSTEPS\tACTIVE_HRS\tON_DEMAND\tSPOT\tFEE\tNET\tSAVINGS")
	for _, l := range inv.Lines {
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%d\t%.2f\t%s\t%s\t%s\t%s\t%s\n",
			l.JobID, l.GPU, l.Status, l.Workload, l.Steps, l.ActiveHours,
			usd2(l.OnDemandCostUSD), usd2(l.SpotCostUSD), usd2(l.PlatformFeeUSD),
			usd2(l.NetCustomerUSD), usd2(l.NetSavingsUSD))
	}
	fmt.Fprintf(tw, "\nTOTALS\t\t\t\t%d\t\t%s\t%s\t%s\t%s\t%s\n",
		inv.Summary.TotalJobs, usd2(inv.Summary.EstimatedOnDemandUSD),
		usd2(inv.Summary.EstimatedSpotUSD), usd2(inv.Summary.PlatformFeeUSD),
		"", usd2(inv.Summary.NetSavingsUSD))
	return tw.Flush()
}
