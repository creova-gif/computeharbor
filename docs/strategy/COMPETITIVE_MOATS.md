# Competitive Moats — computeharbor

Living assessment of the seven moats against what is **actually shipped**
(v0.2.7). Machine-readable detail lives in `moat-register.yaml`; maturity
scale M0–M6 per directive §17. This document is the narrative layer —
update it when the register changes.

## Maturity snapshot (2026-12-10)

| ID | Moat | Category | Status | Blocking factor to next level |
|----|------|----------|--------|-------------------------------|
| MOAT-01 | Measured-economics flywheel | scale / proprietary / switching | **M3** | No customer traffic yet (M4 = first paying deployment) |
| MOAT-02 | Verified preemption-safe recovery | process / brand | **M3** | Numbers are dev-machine; need cloud-GPU run (M4 = customer bet) |
| MOAT-03 | Outcome-priced billing | counter-positioning | **M2** | No payment rails — fee computed, not charged |
| MOAT-04 | Fleet registry + cost-aware scheduling | process / scale | **M3** | Single-node verification only |
| MOAT-05 | Per-org operational ledger | switching / proprietary | **M3** | No org has >30d history yet |
| MOAT-06 | Open-core + honest benchmarks | brand / counter | **M3** | Trust unconverted — discovery wave pending |

**Honest headline:** the *technical* moats are verified; the *commercial*
moats are all blocked on the same thing — the discovery wave (deadline
2026-12-14). No code closes that gap.

## The seven moats, assessed

### A. Process power — STRONG (M3)
The orchestration loop is genuinely refined: lease lifecycle, checkpoint
resume, SIGTERM flush, cost-aware placement, pool daemon, measured billing.
A competitor can copy the *shape* in weeks; matching the verified recovery
semantics + measured-placement quality takes real operational iteration.
Weakest link: single-node verification — a real multi-provider fleet has
never run this code.

### B. Proprietary resources — EMERGING (M3 for telemetry data)
The only real proprietary asset today is **accumulated per-pool operational
statistics** (MOAT-01) plus the committed benchmark corpus. There is no
proprietary dataset, model, or algorithm beyond that — and we should not
pretend otherwise. The dataset compounds only with customer deployments;
it is currently empty in production terms.

### C. Switching costs — FOUNDATION ONLY (M3 tech, M0 value)
History, forecasts, and billing give an org accumulating value, but no org
has stayed long enough for it to matter. Deliberately portable (JSONL
export) — we trade lock-in for trust, which is correct for this market.

### D. Counter-positioning — REAL BUT UNMONETIZED (M2)
"Pay a fee on verified savings" is structurally hard for GPU clouds
(Lambda, CoreWeave, Vast) to copy — it cannibalizes their pricing. But the
fee is computed, not collected: no payment rails exist. This is the
highest-leverage *commercial* gap.

### E. Brand trust — STRONGEST ASSET (M3)
Reproducible chaos benchmarks (`make demo`, committed
`benchmark_results.json`), honest docs, MIT core, public console. This is
the moat that sells the discovery wave — and it is the only one already
working in the market.

### F. Network effects — NOT APPLICABLE (yet)
Single-tenant control plane; no marketplace, community, or shared
workflow library exists or should be fabricated (§directive: don't invent
network effects without relevance). Revisit if a profiles-sharing or
benchmark-corpus community emerges organically.

### G. Scale economies — REAL (M3)
Cost-aware placement + measured profiles mean marginal cost per job trends
down with history. Again: empty until customers exist.

## Replication challenge (summary — full analysis in REPLICATION_CHALLENGE.md)

- **24h:** console UI, CLI, OpenAPI surface — copyable
- **1 week:** job lease API, checkpoint format, pool daemon — copyable with effort
- **1 month:** telemetry→history→profiles→placement loop — copyable but requires rebuilding the whole data path correctly
- **6 months:** verified recovery semantics + measured-placement quality + accumulated customer history — hard
- **Years:** an org's own operational ledger + our aggregated (opt-in) benchmark corpus

## What would actually kill us

1. **Discovery wave fails** (<5 qualifying by 12/14) — moot point, all moats
2. **A well-funded competitor ships equivalent measured-placement** before
   we have customers — the flywheel needs adoption to compound
3. **Cloud providers bundle spot orchestration into their GPU products**
   (e.g., Lambda adds checkpoint-safe scheduling) — counter: we're
   provider-agnostic and outcome-priced; they won't cannibalize on-demand
4. **Benchmark numbers don't replicate on real cloud GPUs** — must run
   the cloud-GPU chaos trial before outreach claims harden
