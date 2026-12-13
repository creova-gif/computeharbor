# ADR-016: Billing Fee as Deployment Contract + Invoice Export
- **Status:** Accepted
- **Owner:** Justin Mafie

## Context
`docs/business/PRICING_PACKAGING.md` flagged two gaps between the billing math
and a chargeable product: the fee fraction was only a per-request `?fee=`
query parameter (no contract semantics), and there was no invoice-shaped
export — only an aggregate summary. Outcome-priced billing (moat MOAT-03)
needs both before the first design partner can be invoiced, even manually.

## Decision
1. **Contract fee at the deployment level.** `serve -billing-fee-fraction`
   (default 0.12, validated 0–0.5 downstream) configures the fee applied by
   `/v1/billing/summary`, `/v1/billing/invoice`, and `/v1/cost/rank` when a
   request omits `?fee=`. An explicit `?fee=` still wins — it is a what-if
   override for estimation, not the billed rate. Per-org contracts require
   an org registry that does not exist yet; the flag is the honest
   single-deployment equivalent and is documented as such.
2. **Invoice export, not payment collection.** `GET /v1/billing/invoice`
   returns `{org_id, period?, fee_fraction, generated_at, summary, lines[]}`
   where `lines[]` is one cost breakdown per job (GPU, status, workload,
   active hours, on-demand/spot/fee/net amounts). `?period=YYYY-MM` filters
   by submission month. This is deliberately report-shaped: charging money
   (Stripe or manual) is a business decision deferred to first customers.
3. **`JobLease.CreatedAt`.** Added for period filtering; snapshots written
   before the field existed load with zero `CreatedAt` and fall back to
   `UpdatedAt`, which can misattribute boundary months for old jobs —
   accepted and documented in the moat register risks.

## Alternatives Considered
- **Org registry with per-org fee:** correct long-term, but no org entity
  exists (orgs are header strings + API-key map entries). Deferred until
  multi-org deployments are real.
- **Stripe Checkout now:** rejected — no customers, no legal entity
  decision; invoice export unblocks concierge manual invoicing first.
- **Period filtering on `UpdatedAt`:** rejected — a job submitted in January
  and finished in February would bill to the wrong month; `CreatedAt` is the
  honest attribution point.

## Consequences
- Billing responses now expose `created_at` on job leases (API + snapshot
  round-trip; backward compatible).
- The moat register's MOAT-03 next milestone narrows to payment collection;
  the invoice document is the artifact manual invoicing consumes.
