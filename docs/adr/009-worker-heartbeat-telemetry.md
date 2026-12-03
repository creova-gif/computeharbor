# ADR-009: Worker Heartbeat Telemetry & Measured-Cost Billing
- **Status:** Accepted
- **Owner:** Justin Mafie

## Context

`/v1/billing/summary` estimated job cost from hardcoded constants
(`defaultSecondsPerStep = 10.0`, `defaultRecoverySeconds = 12.0`) because the
control plane had no measured workload data. The worker already tracked step
timing internally but never reported it. The compute-economics mandate requires
real cost-per-completed-workload figures and is the prerequisite for
workload-aware scheduling and capacity planning.

## Decision

Workers attach an optional `telemetry` object to each heartbeat
(`POST /v1/jobs/{id}/heartbeat`): `step`, `loss`, `step_time_ms`,
`train_elapsed_sec`, `checkpoint_bytes`, and — only when opted in via
`--gpu-telemetry` / `COMPUTEHARBOR_GPU_TELEMETRY=1` — `gpu_util_pct`,
`gpu_mem_used_mb`, `gpu_mem_total_mb` probed from `nvidia-smi`. The control
plane stores the latest snapshot on the `JobLease` and exposes it in job
responses and `/metrics`.

Measured active training time is accumulated across preemption attempts:
`AssignWorker` folds the outgoing attempt's `train_elapsed_sec` into
`ObservedActiveSec` before clearing telemetry for the new attempt, so
`ObservedTrainingSeconds()` always equals prior attempts + current attempt.

`BillingSummary` prefers observed seconds and the last measured recovery
duration (`LastRecoveryDurMs`) over the constants, falling back to the
estimate for jobs without telemetry. `jobs_with_telemetry` and
`observed_active_sec` are reported so consumers can see coverage.

## Alternatives Considered

- **Separate telemetry endpoint / batch upload** — rejected: heartbeat already
  flows at sub-second intervals; a second channel adds auth, ordering, and
  retry complexity for no benefit at this scale.
- **Persist telemetry to a database now** — deferred: the in-memory lease is
  snapshotted to disk already; a durable telemetry store is the next tranche
  (scheduler + history analytics) and will consume this same payload shape.
- **Blocking GPU metric dependency (pynvml)** — rejected: `nvidia-smi` via
  subprocess with a short timeout and TTL cache adds zero Python deps and
  degrades silently on non-NVIDIA or container-restricted hosts.

## Consequences & Failure Modes

- Old workers keep working: `telemetry` is optional; billing falls back to
  estimates per job.
- `train_elapsed_sec` measures the trainer loop only (excludes checkpoint
  flush and reschedule latency); recovery time is covered separately by
  `LastRecoveryDurMs`. Both are documented approximations.
- Only the *last* recovery duration is retained, so per-preemption recovery is
  approximated by the most recent sample.
- GPU metrics are opt-in ("authorized workload telemetry"): nothing is
  collected unless the operator enables it.
