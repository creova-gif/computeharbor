# Replication Challenge — computeharbor

Per directive §8: assume a competitor has frontier models, coding agents,
open source, good engineers, funding, and our public site. What could they
reproduce, and how fast?

## Surface area inventory (what exists publicly)

- MIT-licensed Go control plane + Python worker (all source public)
- OpenAPI spec, console UI, docs site, PyPI + GHCR artifacts
- Committed benchmark results + reproducible chaos harness
- The *design* of the telemetry→profiles→placement loop (ADRs are public)

## Timeline assessment

### 24 hours — trivially copyable
- Console UI layout, CLI flags, API endpoint shapes
- Job status model, basic checkpoint/resume *concept*
- Anyone can clone the repo — it's MIT. The code itself is not the moat.

### 1 week — copyable with effort
- Lease state machine + preemption/recovery protocol
- Worker daemon + pool mode
- Billing summary math
- A competent team with AI agents could reimplement the visible API surface.
  **This is why the moat cannot be the code.**

### 1 month — hard but doable
- The full telemetry→history→analytics→profiles→placement data path,
  *correctly*: replay-safe history, per-pool attribution, windowed decay,
  profile export that actually feeds the ranker.
- Verified SIGTERM-safe checkpoint semantics with bit-for-bit parity —
  the failure modes (partial flush, cursor drift, epoch handling) take
  iteration to get right, and our chaos harness is what proves it.
- Cost-aware scheduling consuming measured stats — requires the whole
  upstream pipeline first.

### 6 months — genuinely hard
- **Accumulated per-customer operational history** — cannot be copied;
  it must be earned deployment by deployment (MOAT-01/05).
- **Verified production recovery at scale** — our chaos numbers are
  dev-machine LoRA runs; a competitor must prove theirs on real spot
  fleets, which takes real incidents to validate.
- **Outcome-priced billing with real invoices** — requires payment
  integration + customer trust; structurally blocked for incumbent
  compute sellers (MOAT-03).

### Years — structural
- An org's own ledger: forecasts calibrated on *their* step times,
  interruption rates on *their* pools, savings reports on *their* bills.
- If profiles ever aggregate opt-in across customers, a benchmark corpus
  no new entrant can backfill.

## Weakest assumptions to watch

1. **Cold-start is our enemy, theirs too** — but they may have existing
   customer fleets to seed history. If a competitor already runs GPU
   orchestration (e.g., a cloud provider), they start with data we lack.
2. **Single-deployment history doesn't aggregate** — our moat-01 data is
   per-customer. Cross-customer learning is deliberately off (privacy);
   the benchmark corpus is the only shared asset and it's small.
3. **MIT means fast followers** — the defense is speed of adoption +
   verified numbers + outcome pricing, not secrecy.

## What we do about it

- Ship the cloud-GPU chaos trial before outreach hardens claims (MOAT-02 risk)
- Get the first paying deployment before any well-funded fast-follower ships
- Keep the benchmark corpus growing — every `make demo` run and every
  customer profile export adds to the only shared proprietary asset
- Do NOT open-source the profiles schema aggregation or any future
  cross-customer learning — that boundary is documented in
  `docs/legal/IP_AND_LICENSING.md`
