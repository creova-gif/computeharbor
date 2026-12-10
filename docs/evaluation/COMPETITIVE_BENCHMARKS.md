# Competitive Benchmarks — computeharbor

What we measure, against whom, and what the numbers actually show.
Honesty rule (directive §9): distinguish synthetic/lab/pilot/production
results; never claim superiority without evidence.

## Benchmark 1 — Preemption recovery (flagship, verified)

| Metric | Result | Evidence class |
|---|---|---|
| SIGTERMs survived | 15/15, 0 parity failures | **Lab** (dev machine, synthetic LoRA workload) |
| Recovery latency | median 20.9ms, max 48.8ms | Lab |
| Checkpoint flush | median 0.71ms | Lab |
| SLA ceiling | 30,000ms (met with 600× headroom) | Lab |

**vs. baselines:** naive restart-from-scratch loses all progress —
implicit baseline, not a measured competitor run. **vs. competitors:**
no head-to-head run exists yet. SkyPilot/kube-batch offer checkpoint
ingestion but publish no parity-verified recovery numbers we could find;
their resumes are best-effort, not bit-for-bit verified.

**Gap:** numbers are Apple-Silicon dev runs. A cloud-GPU spot trial is
the required next evidence before outreach claims harden (MOAT-02 risk).

## Benchmark 2 — Cost placement quality

| Metric | Result | Evidence class |
|---|---|---|
| Cheaper-pool selection | OCI ($1.30 eff.) beats AWS ($1.48) | Unit test |
| Observed-profile override | 30 preempt/hr + 300s recovery flips decision | Unit test |

**vs. baselines:** free-units bin-packing without cost scoring (our own
prior behavior). **vs. competitors:** no comparison — catalog-priced
estimates vs our measured-history ranking is the claim; unbenchmarked
against any specific competitor.

## Benchmark 3 — Savings estimates

`computeharbor savings` + `/v1/cost/rank` produce catalog-priced
spot-vs-on-demand estimates with disclosed assumptions. **Evidence
class:** modeled, not measured — until customer telemetry exists.

## What we do NOT have (honest gaps)

- No production-traffic benchmarks
- No head-to-head competitor runs
- No multi-node fleet verification
- No customer outcome data (zero customers)

## Rule for adding benchmarks

Every new benchmark entry needs: methodology, baseline, raw artifact
(committed JSON where possible), evidence class label, and limitations.
Register experiments in `docs/research/EXPERIMENT_REGISTRY.md`.
