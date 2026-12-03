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

## Consequences

- No new persistence: forecasts are computed per request from leases,
  nodes, and the history index — always fresh, no staleness to manage.
- `GPURollup` JSON gains three fields (additive; existing consumers
  unaffected).
- ETA accuracy is bounded by step-time stationarity; the `step_time_source`
  field lets clients distinguish measured from historical estimates.
- A future scheduler could consume the same capacity math for
  queue-aware placement; the endpoint is the read-side contract first.
