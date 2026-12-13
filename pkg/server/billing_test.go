package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/creova-gif/computeharbor/pkg/cost"
	"github.com/creova-gif/computeharbor/pkg/orchestrator"
)

func TestBillingSummaryEndpoint(t *testing.T) {
	coord := orchestrator.NewCoordinator()
	if _, err := coord.SubmitJob("job-1", "org-acme", cost.GPUH100_80G, 1000, 3); err != nil {
		t.Fatalf("submit job-1: %v", err)
	}
	if _, err := coord.AssignWorker("job-1", "node-1"); err != nil {
		t.Fatalf("assign job-1: %v", err)
	}
	if _, err := coord.CommitCheckpoint("job-1", orchestrator.CheckpointRef{Step: 360}); err != nil {
		t.Fatalf("checkpoint job-1: %v", err)
	}
	if _, err := coord.SubmitJob("job-other", "org-other", cost.GPUL4, 500, 1); err != nil {
		t.Fatalf("submit job-other: %v", err)
	}

	srv := New(coord)

	// Missing X-Org-ID -> 403.
	req := httptest.NewRequest(http.MethodGet, "/v1/billing/summary", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without X-Org-ID, got %d: %s", rec.Code, rec.Body.String())
	}

	// Non-numeric fee -> 400.
	req = httptest.NewRequest(http.MethodGet, "/v1/billing/summary?fee=abc", nil)
	req.Header.Set("X-Org-ID", "org-acme")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid fee, got %d: %s", rec.Code, rec.Body.String())
	}

	// Out-of-range fee -> 422.
	req = httptest.NewRequest(http.MethodGet, "/v1/billing/summary?fee=0.75", nil)
	req.Header.Set("X-Org-ID", "org-acme")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for out-of-range fee, got %d: %s", rec.Code, rec.Body.String())
	}

	// Valid request with default fee.
	req = httptest.NewRequest(http.MethodGet, "/v1/billing/summary", nil)
	req.Header.Set("X-Org-ID", "org-acme")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var summary orchestrator.BillingSummary
	if err := json.NewDecoder(rec.Body).Decode(&summary); err != nil {
		t.Fatalf("decode summary: %v", err)
	}
	if summary.OrgID != "org-acme" || summary.TotalJobs != 1 || summary.TotalSteps != 360 {
		t.Fatalf("unexpected billing summary: %+v", summary)
	}
	if summary.EstimatedOnDemandUSD <= 0 || summary.NetSavingsUSD <= 0 {
		t.Fatalf("expected positive cost and savings, got %+v", summary)
	}

	// Custom fee query parameter overrides default.
	req = httptest.NewRequest(http.MethodGet, "/v1/billing/summary?fee=0.25", nil)
	req.Header.Set("X-Org-ID", "org-acme")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for custom fee, got %d: %s", rec.Code, rec.Body.String())
	}
	var custom orchestrator.BillingSummary
	if err := json.NewDecoder(rec.Body).Decode(&custom); err != nil {
		t.Fatalf("decode custom summary: %v", err)
	}
	if custom.PlatformFeeUSD <= summary.PlatformFeeUSD {
		t.Fatalf("expected higher fee at 0.25 (%v) vs 0.12 (%v)", custom.PlatformFeeUSD, summary.PlatformFeeUSD)
	}
}

func TestBillingInvoiceEndpoint(t *testing.T) {
	coord := orchestrator.NewCoordinator()
	if _, err := coord.SubmitJob("job-inv", "org-inv", cost.GPUH100_80G, 800, 2); err != nil {
		t.Fatalf("submit job-inv: %v", err)
	}
	if _, err := coord.AssignWorker("job-inv", "node-1"); err != nil {
		t.Fatalf("assign job-inv: %v", err)
	}
	if _, err := coord.CommitCheckpoint("job-inv", orchestrator.CheckpointRef{Step: 800}); err != nil {
		t.Fatalf("checkpoint job-inv: %v", err)
	}

	srv := New(coord)

	// Missing X-Org-ID -> 403.
	req := httptest.NewRequest(http.MethodGet, "/v1/billing/invoice", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without X-Org-ID, got %d", rec.Code)
	}

	// Malformed period -> 400.
	req = httptest.NewRequest(http.MethodGet, "/v1/billing/invoice?period=2026-13", nil)
	req.Header.Set("X-Org-ID", "org-inv")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for malformed period, got %d: %s", rec.Code, rec.Body.String())
	}

	// Valid invoice with one billable line.
	req = httptest.NewRequest(http.MethodGet, "/v1/billing/invoice", nil)
	req.Header.Set("X-Org-ID", "org-inv")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var invoice orchestrator.BillingInvoice
	if err := json.NewDecoder(rec.Body).Decode(&invoice); err != nil {
		t.Fatalf("decode invoice: %v", err)
	}
	if invoice.OrgID != "org-inv" || len(invoice.Lines) != 1 || invoice.Lines[0].JobID != "job-inv" {
		t.Fatalf("unexpected invoice: %+v", invoice)
	}
	if invoice.FeeFraction != 0.12 {
		t.Fatalf("expected default fee 0.12, got %v", invoice.FeeFraction)
	}
}

func TestBillingContractFeeFraction(t *testing.T) {
	coord := orchestrator.NewCoordinator()
	if _, err := coord.SubmitJob("job-fee", "org-fee", cost.GPUH100_80G, 500, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := coord.AssignWorker("job-fee", "node-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := coord.CommitCheckpoint("job-fee", orchestrator.CheckpointRef{Step: 500}); err != nil {
		t.Fatal(err)
	}

	// Deployment contract fee of 0.30 (within the 0.5 cap) applies when no
	// ?fee= override is passed.
	srv := New(coord).WithBillingFeeFraction(0.30)
	req := httptest.NewRequest(http.MethodGet, "/v1/billing/summary", nil)
	req.Header.Set("X-Org-ID", "org-fee")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var summary orchestrator.BillingSummary
	if err := json.NewDecoder(rec.Body).Decode(&summary); err != nil {
		t.Fatal(err)
	}

	defaultSrv := New(coord)
	req = httptest.NewRequest(http.MethodGet, "/v1/billing/summary", nil)
	req.Header.Set("X-Org-ID", "org-fee")
	rec = httptest.NewRecorder()
	defaultSrv.ServeHTTP(rec, req)
	var baseline orchestrator.BillingSummary
	if err := json.NewDecoder(rec.Body).Decode(&baseline); err != nil {
		t.Fatal(err)
	}
	if summary.PlatformFeeUSD <= baseline.PlatformFeeUSD {
		t.Fatalf("contract fee 0.30 (%v) not above default 0.12 (%v)",
			summary.PlatformFeeUSD, baseline.PlatformFeeUSD)
	}

	// Explicit ?fee= still wins over the contract default.
	req = httptest.NewRequest(http.MethodGet, "/v1/billing/summary?fee=0.05", nil)
	req.Header.Set("X-Org-ID", "org-fee")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	var overridden orchestrator.BillingSummary
	if err := json.NewDecoder(rec.Body).Decode(&overridden); err != nil {
		t.Fatal(err)
	}
	if overridden.PlatformFeeUSD >= summary.PlatformFeeUSD {
		t.Fatalf("explicit fee override ignored: %+v vs %+v", overridden, summary)
	}
}

func TestBillingOrgFeeContracts(t *testing.T) {
	coord := orchestrator.NewCoordinator()
	for _, org := range []string{"org-partner", "org-regular"} {
		if _, err := coord.SubmitJob("job-"+org, org, cost.GPUH100_80G, 500, 1); err != nil {
			t.Fatal(err)
		}
		if _, err := coord.AssignWorker("job-"+org, "node-1"); err != nil {
			t.Fatal(err)
		}
		if _, err := coord.CommitCheckpoint("job-"+org, orchestrator.CheckpointRef{Step: 500}); err != nil {
			t.Fatal(err)
		}
	}

	// Partner org has a contracted 0.05 fee; deployment default is 0.12.
	srv := New(coord).WithBillingFeeFraction(0.12).WithOrgFees(map[string]float64{"org-partner": 0.05})

	invoiceFor := func(org, query string) orchestrator.BillingInvoice {
		req := httptest.NewRequest(http.MethodGet, "/v1/billing/invoice"+query, nil)
		req.Header.Set("X-Org-ID", org)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 for %s%s, got %d: %s", org, query, rec.Code, rec.Body.String())
		}
		var inv orchestrator.BillingInvoice
		if err := json.NewDecoder(rec.Body).Decode(&inv); err != nil {
			t.Fatal(err)
		}
		return inv
	}

	partner := invoiceFor("org-partner", "")
	if partner.FeeFraction != 0.05 {
		t.Fatalf("expected contracted fee 0.05 for org-partner, got %v", partner.FeeFraction)
	}
	regular := invoiceFor("org-regular", "")
	if regular.FeeFraction != 0.12 {
		t.Fatalf("expected deployment fee 0.12 for org-regular, got %v", regular.FeeFraction)
	}

	// Explicit ?fee= still overrides the org contract.
	override := invoiceFor("org-partner", "?fee=0.20")
	if override.FeeFraction != 0.20 {
		t.Fatalf("expected ?fee= override 0.20, got %v", override.FeeFraction)
	}

	summaryFor := func(org string) orchestrator.BillingSummary {
		req := httptest.NewRequest(http.MethodGet, "/v1/billing/summary", nil)
		req.Header.Set("X-Org-ID", org)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 for %s, got %d", org, rec.Code)
		}
		var s orchestrator.BillingSummary
		if err := json.NewDecoder(rec.Body).Decode(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	if summaryFor("org-partner").PlatformFeeUSD >= summaryFor("org-regular").PlatformFeeUSD {
		t.Fatal("org contract fee not applied on billing summary")
	}
}
