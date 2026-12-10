# Experiment Registry — computeharbor

Reproducible experiments and benchmark runs. Each entry records what was
tested, where the artifact lives, and the verified result. Negative results
are recorded too (directive §6).

## EXP-001 — SIGTERM chaos parity (the flagship)

- **Hypothesis:** LoRA adapter checkpoints resume bit-for-bit after real
  OS SIGTERMs.
- **Method:** `run_os_sigterm_chaos_trial` — baseline run vs chaos run with
  3 injected SIGTERMs per trial; compare loss curves + adapter SHA-256.
- **Artifact:** `docs/benchmark_results.json`, `tests/chaos/test_sigterm_preemption.py`
- **Result:** 15 SIGTERMs across 5 trials, **0 parity failures**,
  median recovery 20.904ms (max 48.774ms), flush median 0.706ms,
  SLA ceiling 30,000ms.
- **Limitations:** dev-machine (Apple Silicon) LoRA runs, synthetic
  workload, `step_delay_sec` artificial. NOT production GPU evidence.
- **Status:** verified, reproducible via `make demo` / `make chaos`.

## EXP-002 — Cost-aware placement flip

- **Hypothesis:** observed pool profiles override catalog cost rankings.
- **Method:** `TestAutoAssignProfilesOverrideCatalogCost` — two catalog
  pools (AWS $1.48 vs OCI $1.30 effective hourly); inject observed profile
  of 30 preemptions/h + 300s recovery on OCI.
- **Result:** placement flips from OCI to AWS once profile loaded.
- **Status:** verified (PR #97). Unit-level, not fleet-level.

## EXP-003 — ETA bound calibration (partial)

- **Hypothesis:** autocorrelation-aware bound `n·mean + 1.645σ·√(n(1+ρ)/(1−ρ))`
  is less conservative than per-step p95 while retaining coverage.
- **Method:** unit tests on `lag1Autocorr` + forecast path with synthetic
  step-time series.
- **Result:** estimator verified sign/clamp/degenerate cases; bound formula
  implemented (PR #100).
- **Limitations:** no production-length series yet — coverage vs actual
  completion times unmeasured. **Open calibration item (R1).**

## EXP-004 — Billing aggregation correctness

- **Hypothesis:** `net_savings_fraction` survives sub-cent jobs.
- **Method:** regression test reproducing the CI flake (on-demand collapse).
- **Result:** fixed by aggregating unrounded costs (PR #93).
- **Status:** verified.

## EXP-005 — Pool-mode job claim (worker daemon)

- **Hypothesis:** `--pool` worker auto-claims QUEUED jobs via cost-aware
  auto-assign and completes them.
- **Method:** live e2e — registered node, submitted job, observed
  QUEUED→RUNNING→COMPLETED.
- **Result:** verified (PR #99). Single node only.

## EXP-006 — Batch inference end-to-end

- **Hypothesis:** `workload=batch_inference` jobs complete under the
  standard lease lifecycle.
- **Method:** live e2e — API submit with params → worker daemon →
  COMPLETED 25/25 records, checkpoint events at interval boundaries.
- **Result:** verified (PR #103).
- **Limitations:** no preemption-during-inference chaos trial yet (R4).

## Negative / open findings

- Billing e2e flake root-caused and fixed (EXP-004) — recorded because
  the failure mode (measured wall-clock dominating estimated savings)
  is a real product risk for very short jobs.
- No experiment yet shows customer outcomes — all results are synthetic
  or single-node. This is the honest gap the discovery wave must close.
