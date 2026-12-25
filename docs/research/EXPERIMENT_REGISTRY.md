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

## EXP-003 — ETA calibration (harness + first Lab measurement)

- **Hypothesis:** autocorrelation-aware bound `n·mean + 1.645σ·√(n(1+ρ)/(1−ρ))`
  is less conservative than per-step p95 while retaining coverage; and
  forecast ETAs track actual completion times.
- **Method (unit):** `lag1Autocorr` + forecast path with synthetic
  step-time series (PR #100).
- **Method (live, EXP-003 harness):** `experiments/eta-calibration/run_calibration.py`
  (`make eta-calibration`) — real serve+worker jobs (training + batch
  inference, incl. SIGTERM preemption + resume), polls
  `/v1/analytics/forecast` every 250 ms, scores `eta_sec` /
  `eta_sec_upper` against actual remaining wall-clock time.
- **Result (unit):** estimator verified sign/clamp/degenerate cases;
  bound formula implemented (PR #100).
- **Result (Lab, 2026-12-24/25):** three estimator iterations measured
  live. (1) Instantaneous last-step `step_time_ms` is not viable —
  GC/scheduling spikes produced ETA swings of ~1 s → ~2800 s (baseline
  median APE ~80%, upper coverage ~48%). (2) Median-of-series
  (`smoothed`) and marginal/windowed rates were evaluated via an
  offline bake-off over captured heartbeat traces
  (`(step, train_elapsed_sec)` at 0.2 s polling): dev-machine training
  step times are strongly non-stationary (BLAS warmup, scheduler
  noise), so marginal rates swing 10–100× between regimes while the
  cumulative observed rate stays stable. (3) Shipped: cumulative
  observed wall-clock rate — `ObservedTrainingSeconds() / progress`,
  folded across preemption attempts (`step_time_source: "rate"`,
  `TestAnalyticsForecastRate`). Lab runs
  (`experiments/eta-calibration/results.json`): training medAPE
  28–95% across runs (machine-contention dependent), inference
  medAPE 2–25%.
- **Upper bound (fixed):** the sqrt-scaled step-time-distribution
  bound covered only 44–74% of samples — remaining time is dominated
  by regime shifts (BLAS warmup, scheduler noise, preemption gap)
  that step-time dispersion cannot model. Offline multiplier sweep
  over both captured trace sets selected per-workload factors —
  `eta_sec_upper = eta_sec × 8` training, `× 2` batch_inference —
  reaching ~95–100% coverage; verified live at 0.97–1.00 on the
  final run. Factors are Lab-calibrated, expected to tighten on
  steadier hardware.
- **Side finding (fixed):** the harness exposed a real bug —
  `run_batch_inference_daemon` wedged preempted jobs in CHECKPOINTING
  because it never committed cursor progress after `notify_sigterm`;
  fixed + regression-tested (`worker/tests/test_daemon.py`).
- **Limitations:** Lab class — dev machine, synthetic workloads,
  single node, local SIGTERM only. ~65% training medAPE is dominated
  by machine-contention regime flips, not estimator defect; real GPU
  nodes with steadier step times should calibrate far better, but that
  is unverified. Rerun on pilot hardware before claiming calibrated
  ETAs externally.
- **Status:** instrument + Lab measurement complete (roadmap P2 #7);
  production calibration still open (needs pilot telemetry).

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
