# EXP-003 — ETA calibration harness

Reproducible harness for roadmap P2 item #7 / experiment registry EXP-003:
measure whether `GET /v1/analytics/forecast` ETAs (`eta_sec`,
`eta_sec_upper`) predict actual completion times on real runs.

**Evidence class: Lab.** Dev machine, synthetic workloads, single node,
no cloud GPUs, no preemption infrastructure beyond local SIGTERM. Results
are NOT production or pilot evidence.

## Method

`run_calibration.py`:

1. Builds `./control-plane/cmd/computeharbor` with the local Go toolchain.
2. Starts `computeharbor serve` with `-state-file` (history enabled).
3. For each job spec: submits via `POST /v1/jobs`, launches the real
   `computeharbor_worker.daemon` subprocess, polls
   `/v1/analytics/forecast` + `/v1/jobs/{id}` every 250 ms, and records
   every ETA sample with wall-clock timestamps.
4. Preemption scenarios send an OS-level SIGTERM to the worker mid-run,
   wait for `MIGRATING`, then respawn the worker against the same
   checkpoint dir (training) / cursor manifest (batch inference).
5. Scores each sample: `error = predicted_eta - actual_remaining`,
   APE, and upper-bound coverage (`actual_remaining <= eta_sec_upper`).

## Jobs

| name | workload | target | preemption |
|---|---|---|---|
| train-a / train-b | training | 60k / 120k steps | none |
| train-preempt | training | 120k steps | SIGTERM at ~40% elapsed |
| infer-a | batch_inference | 120 records @ 0.1s | none |
| infer-preempt | batch_inference | 160 records @ 0.1s | SIGTERM at ~50% elapsed |

`--quick` runs a 2-job smoke subset (~35 s).

## Run

```sh
make eta-calibration   # full run (~4 min, writes results.json)
.venv/bin/python experiments/eta-calibration/run_calibration.py --quick   # smoke subset
```

Requires: Go toolchain, `.venv` with the worker package importable
(`PYTHONPATH=worker/src` is set for worker subprocesses automatically).

## Artifacts

- `results.json` — latest full run (per-sample predictions + scores).
- `results-baseline.json` — pre-fix baseline (instantaneous step time).
- `results-smoothed-median.json`, `results-cumulative-rate.json`,
  `results-marginal24.json` — intermediate estimator iterations kept
  for the audit trail.

## Findings (2026-12-25, Lab)

- **Instantaneous step time is not a viable ETA input.** Training
  `step_time_ms` is the *last completed step's* duration; occasional
  GC/scheduling spikes (12–48 ms on a ~0.5 ms step) produced ETA swings
  of ~1 s → ~2800 s for the same job. Baseline median APE was ~80%.
- **Marginal/windowed rates lose to the cumulative rate.** An offline
  bake-off over captured `(step, train_elapsed_sec)` heartbeat traces
  (0.2 s polling, real jobs incl. SIGTERM resume) compared cumulative,
  median-of-last-K marginal, and windowed (0.5–8 s) rates. Dev-machine
  training step times are strongly non-stationary (BLAS warmup,
  scheduler noise), so short-window rates swing 10–100× between
  regimes (medAPE 2–6×) while the cumulative observed rate stays
  stable (medAPE ~0.65).
- **Shipped estimator:** cumulative observed wall-clock rate —
  `ObservedTrainingSeconds() / progress`, folded across preemption
  attempts (`step_time_source: "rate"`; fallbacks `smoothed` →
  `measured` → `historical`). Final run: training medAPE 63–68%,
  batch-inference medAPE 3–16%; all biases negative
  (under-estimate).
- **Upper bound is a calibrated multiplier, not a distribution bound.**
  The old sqrt-scaled step-time bound covered only 44–74% of samples —
  remaining time is dominated by regime shifts (BLAS warmup, scheduler
  noise, preemption gap) that step-time dispersion cannot model.
  Offline evaluation over two captured trace sets picked fixed
  per-workload multipliers: `eta_sec_upper = eta_sec × 8` (training)
  / `× 2` (batch_inference). Verified live: coverage 0.97–1.00 across
  all five jobs in the final `results.json` (was 0.44–0.74). Lab-
  calibrated; expected to tighten on steadier pilot hardware.
- **Harness found a real bug:** preempted batch-inference jobs wedged
  in CHECKPOINTING (missing cursor commit after `notify_sigterm`);
  fixed in `worker/src/computeharbor_worker/daemon.py`.
