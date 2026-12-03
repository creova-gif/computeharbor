# ADR-012: Per-SKU benchmark harness and observed pool profiles

## Status

Accepted (2026-12)

## Context

The moat mandate calls for a "proprietary performance and cost profiling
engine supported by reproducible benchmarks and authorized workload
telemetry." Cost ranking (`RankFleet`, `RankPoolsForWorkload`) ran entirely
on hand-maintained catalog constants: `fleetRecoverySeconds = 12.0`,
per-pool `AvailabilityScore`/`PreemptionRateH` literals, and
`MeanPreemptionRateH` per GPU. None of it was measured.

Phases 1–3 created the data sources (worker telemetry, durable job history,
fleet registry), but there was no way to (a) produce a reproducible
performance number per GPU/region, or (b) feed measured numbers back into
ranking.

## Decision

Two halves, joined by a file format:

1. **`computeharbor-benchmark`** (`worker/src/computeharbor_worker/benchmark.py`,
   new PyPI console script): drives the fixed LoRA workload against a running
   control plane for N iterations. It registers a node advertising the target
   SKU, submits jobs, spawns the real worker daemon, optionally injects a
   SIGTERM at `--preempt-at-step` to exercise the checkpoint→migrate→resume
   path, samples job telemetry while polling, and emits a JSON report:
   steps/sec, step-time distribution (mean/p50/p95), checkpoint flush
   latency, end-to-end recovery latency (SIGTERM → RUNNING), preemption
   count, success rate. `--profile-out` writes a `{"profiles": [...]}` file.

2. **Observed pool profiles** (`pkg/cost/profiles.go`): a JSON document —
   `{"profiles": [{gpu, provider, region, samples, recovery_seconds,
   availability, preemption_rate_h, steps_per_sec}]}` or a bare array —
   loaded once at startup via `computeharbor serve -profiles-file`. The
   ranking functions gained `RankFleetWithProfiles` /
   `RankPoolsForWorkloadWithProfiles` variants; the originals delegate with
   a nil profile set, so all existing callers are unchanged.

Blending rules (deterministic, documented):

- `RankFleet`: for a pool with a matching profile (`samples >= 1`), observed
  `preemption_rate_h`, `availability`, and `recovery_seconds` replace the
  catalog constants in effective-hourly and composite-score math; the
  `min_availability` filter also uses the observed value. Fields left at 0
  in the profile keep the catalog value.
- `RankPoolsForWorkload`: per-GPU sample-weighted means of recovery seconds
  and preemption rate replace the `12.0`s and `MeanPreemptionRateH`.

The benchmark's `preemption_rate_h` is deliberately emitted as 0: injected
SIGTERMs measure recovery latency, not organic spot eviction rates, so they
must not overwrite catalog preemption estimates. Organic rates are a Phase
5 concern (aggregating real preemption events from job history).

## Consequences

- Reproducible per-SKU numbers exist as an artifact: run the benchmark on
  each GPU host/region, merge the `--profile-out` files, restart the control
  plane with `-profiles-file`, and `/v1/fleet/rank`, `/v1/cost/rank`, and
  `/v1/schedule` rank on measured data.
- Profiles are operator-supplied config, not tenant-writable — no new auth
  surface. File is validated strictly (known GPU SKUs, ranges, duplicate
  keys rejected); a bad file fails server startup loudly rather than
  silently mispricing.
- This is the seed of the profiling engine: the report format is stable,
  versioned (`benchmark: computeharbor-lora-v1`), and the profile schema is
  the contract future telemetry aggregation will also emit.
- Not yet done: automatic profile generation from production history,
  per-profile TTL/decay, and exposing active profiles via the API/UI.
