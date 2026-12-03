# ADR-013: Forecasting and capacity planning endpoint

## Status

Accepted (2026-12)

## Context

Phase 5 of the moat roadmap calls for forecasting and capacity planning:
duration/ETA prediction, queue-depth answers ("how many jobs fit"), and
spot-interruption forecasting per pool from accumulated telemetry. Phases 1–4
produced the inputs — live lease telemetry, the durable JSONL job history
(`pkg/history`), and the fleet registry (`Coordinator.ListNodes`) — but no
surface combined them into a planning view.

## Decision

Add `GET /v1/analytics/forecast` (org-scoped via `X-Org-ID`), computed on
demand from three sources rather than a new store:

1. **Per-job ETA** — for every non-terminal lease, `remaining_steps ×
   step_time`. Progress uses the furthest of `current_step` (checkpoint
   commits) and `telemetry.step` (live progress). Step time prefers the
   job's measured `telemetry.step_time_ms` (`step_time_source: measured`),
   falling back to the observed per-SKU average from history
   (`historical`); QUEUED jobs and unknown step times get `eta_sec: null`.
   `predicted_total_sec` = observed active seconds + ETA.
2. **Capacity answers** — per GPU SKU: queued/active job counts vs free
   units summed across **non-stale** nodes visible to the org
   (`fits_queued` = free ≥ queued). Stale nodes are excluded because
   auto-assign cannot place on them.
3. **Interruption forecasting** — `GPURollup` gains `preemptions`,
   `preemption_rate_h` (preemptions per observed active hour), and
   `avg_recovery_dur_ms`, so `/v1/analytics/summary` and the forecast's
   `gpu_stats` expose observed spot-interruption rates per SKU. These are
   the same numbers operators can feed back into `-profiles-file`.

The endpoint degrades gracefully: with no history store it still returns
jobs + capacity with `history_enabled: false` and no `gpu_stats` — unlike
`/v1/analytics/summary` which requires history.

## Addendum (same day): ETA bounds and demand rates

Two extensions shipped with the same endpoint:

- **`eta_sec_upper` / `step_time_std_ms`** — `JobRollup` accumulates
  per-job step-time sum/sumsq/sample-count across every recorded
  heartbeat; `GPURollup` exposes pooled `step_time_std_ms` per SKU. The
  forecast reports an approximate upper ETA bound at
  `mean + 1.645σ` of observed step time (per-step independence assumed,
  conservative), preferring the job's own samples (≥3) over the pooled
  SKU stddev.
- **`demand`** — the store retains a bounded index of lifecycle events
  (`job.submitted`, terminal states, `job.preempted`) rebuilt on replay
  and trimmed by compaction; `Store.Demand` reports submit/completion
  rates in trailing 1h/24h windows for queue-depth planning.

## Addendum 2: history → profiles export

`GET /v1/analytics/profiles` closes the loop back into the cost ranker:
it emits a `-profiles-file`-loadable document built from `GPUBreakdown` —
one SKU-scoped `PoolProfile` per GPU (empty provider/region) carrying
observed `recovery_seconds`, `preemption_rate_h`, and heartbeat sample
count. `validateProfile` was relaxed to allow provider/region both empty;
`LookupGPU` aggregates these for per-GPU ranking (`RankPoolsForWorkload`,
`/v1/cost/rank`) while exact per-pool `Lookup` (`RankFleet`) never matches
them, so fleet ranking keeps catalog constants until per-pool telemetry
attribution exists. `steps_per_sec` is deliberately omitted — organic
step times are workload-dependent and would misrepresent pool performance.
`GPURollup` gained `step_time_samples` (pooled heartbeat count) as the
profile `samples` value.

## Addendum 3: per-pool telemetry attribution

`Summary.PoolBreakdown` attributes every job to a `(gpu, provider, region)`
pool resolved from the worker node's `provider`/`region` labels at record
time (`Coordinator.NodePool` + `Store.RecordPool`; `Record` delegates with
empty labels for compatibility). Worker daemon gains `--node-labels
k=v,...` / `COMPUTEHARBOR_NODE_LABELS` passed to `register_node`; the
benchmark CLI already sent these labels. Aggregation was refactored onto a
shared `bucketAcc` so `GPUBreakdown` and `PoolBreakdown` compute identical
statistics — unlabeled nodes land in `gpu||` buckets (SKU-scoped).
`/v1/analytics/profiles` now emits one profile per pool bucket: labeled
pools produce per-pool `PoolProfile`s that exact-match `ProfileSet.Lookup`
(fleet ranking on measured data), unlabeled pools produce SKU-scoped
profiles for `LookupGPU` — no double-counting since every job occupies
exactly one bucket. Additive JSON fields; replayed history records carry
provider/region forward.

## Addendum 4: profile decay via recency window

`Store.SummaryWindow(orgID, since)` restricts aggregation to jobs whose
`LastSeen` is at or after the cutoff; `Summary` delegates with a zero
time (all retained history). All three analytics endpoints accept
`?window=<Go duration>` (e.g. `720h`): `/v1/analytics/summary`,
`/v1/analytics/forecast` (history-derived `gpu_stats` and step-time
fallbacks/rollups), and `/v1/analytics/profiles`. Operators feeding
`-profiles-file` should export with a bounded window so stale pools stop
influencing `RankFleet` and cost-aware auto-placement; the default
remains all-history for backwards compatibility. This is a cliff TTL on
job-level activity, not per-sample exponential decay — per-record series
would be needed for the latter and is deliberately out of scope.

## Addendum 5: autocorrelation-aware ETA bound

`JobRollup` now retains the most recent 512 `step_time_ms` samples per
job (`StepSeries`, in-memory only, rebuilt on replay). Forecast jobs with
>=8 samples report `step_autocorr` — lag-1 autocorrelation clamped to
[-0.95, 0.95]. `eta_sec_upper` changed from the O(n) bound
`remaining * (mean + 1.645*sigma)` (every remaining step at +1.645 sigma)
to the statistically correct sum bound `remaining*mean +
1.645*sigma*sqrt(remaining*(1+rho)/(1-rho))` — O(sqrt(n)) for
independent steps, wider for positively autocorrelated regimes, tighter
for negative. Jobs without a series use rho=0. Existing `eta_sec`,
`step_time_ms`, and `step_time_std_ms` semantics unchanged.

## Consequences

- No new persistence: forecasts are computed per request from leases,
  nodes, and the history index — always fresh, no staleness to manage.
- `GPURollup` JSON gains three fields (additive; existing consumers
  unaffected).
- ETA accuracy is bounded by step-time stationarity; the `step_time_source`
  field lets clients distinguish measured from historical estimates.
- A future scheduler could consume the same capacity math for
  queue-aware placement; the endpoint is the read-side contract first.
