# Business Model — computeharbor

## One-liner

The savings company for GPU training: run fault-tolerant workloads on spot
GPUs, pay a fee only on *verified* savings.

## Customer

Seed–Series A teams fine-tuning open-weight models or running batch
inference/synthetic-data pipelines on rented GPUs — spending ≥$2k/mo,
currently hand-rolling checkpoint/retry around spot preemption or paying
on-demand rates to avoid it. (Discovery wave validates this; see
`docs/discovery/`.)

## Value proposition

1. **Verified savings** — billing is computed from worker-measured active
   seconds and measured recovery durations, not estimates (PRs #88, #93).
2. **Safe spot** — chaos-verified checkpoint resume (15 SIGTERMs, 0 parity
   failures) makes interruptible GPUs usable for real workloads.
3. **Measured placement** — cost-aware scheduling on the customer's own
   accumulated telemetry, not catalog guesses.

## Revenue model

**Outcome-based platform fee** — default 12% (`defaultBillingFeeFraction`)
of verified net savings, computed by `/v1/billing/summary`. Deliberately
aligned: we earn only when the customer saves. Fee fraction is a query
parameter today (0–0.5 validated); productizing it means a plan/contract
field, not a code change.

Why this is counter-positioning (MOAT-03): GPU clouds (Lambda, CoreWeave,
Vast) sell compute and cannot adopt savings-fee pricing without
cannibalizing on-demand margins. We are provider-agnostic — we route
their spot capacity, we don't compete with it.

## Open-core posture

- **Open (MIT):** control plane, worker, console, chaos harness, docs.
- **Commercial (future):** managed hosting, cross-org benchmark corpus
  (opt-in), SLA support, concierge migration.
- Boundary rationale in `docs/research/PROPRIETARY_IP_REGISTER.md`.

## Unit economics (honest, pre-revenue)

- **Infrastructure cost to us:** near-zero per customer — self-hosted
  control plane, customer owns their GPU spend. Our COGS is support +
  hosting if we offer managed tier.
- **Revenue per customer:** 12% × verified monthly savings. A $5k/mo
  on-demand spender saving ~60% nets ~$360/mo fee; $20k/mo → ~$1,440/mo.
- **Gross margin:** ~100% on self-hosted tier (no inference cost — we
  orchestrate, we don't serve models). Managed tier adds hosting COGS.
- **Bottleneck:** not unit economics — it's proof. Zero customers today.

## Go-to-market

Discovery wave (deadline 2026-12-14): savings-audit CTA → conversations →
first design partners. E2 concierge migration offer deferred until a
participant volunteers a workload. Full scripts in `docs/discovery/`.
