# ADR-017: Per-Org Fee Contracts via Deployment Flag
- **Status:** Accepted
- **Owner:** Justin Mafie
- **Amends:** ADR-016 (per-org contract caveat)

## Context
ADR-016 shipped `-billing-fee-fraction` as the deployment-wide contract fee and
explicitly deferred per-org contracts "until an org registry exists." Design
partners will negotiate different fee fractions before any registry does — the
billing moat (MOAT-03) needs per-org rates to invoice correctly without a
code change per customer.

## Decision
1. **`serve -org-fees org_id=fee,...`** (env `COMPUTEHARBOR_ORG_FEES`) accepts
   comma-separated `org=fee` pairs; fees must parse to `(0, 0.5]` or the flag
   fails fast at startup. Orgs are matched against the `X-Org-ID` header —
   the same identity billing endpoints already require.
2. **Precedence:** explicit `?fee=` what-if override → org contract fee →
   `-billing-fee-fraction` → built-in 0.12. `?fee=` remains a simulation
   tool and never changes the billed rate.
3. **Scope:** applies to `/v1/billing/summary` and `/v1/billing/invoice`.
   `/v1/cost/rank` is org-agnostic fleet tooling and keeps the deployment
   fee. This is a map on `Server`, not a registry: org lifecycle, validation,
   and audit remain out-of-band until a real org store exists. Contract
   changes require a serve-flag edit + restart — acceptable at current
   customer counts, documented as a limitation.
4. **No new API surface.** Responses already echo `fee_fraction`, so clients
   can verify which rate applied without a new endpoint.

## Consequences
- Concierge/manual invoicing can honor negotiated rates today: set
  `-org-fees partner-a=0.05 -billing-fee-fraction 0.12`, then
  `GET /v1/billing/invoice` per org returns the contracted math.
- When an org registry lands, `WithOrgFees` is replaced by registry lookups
  behind the same `feeOrDefault` seam — no handler changes needed.
