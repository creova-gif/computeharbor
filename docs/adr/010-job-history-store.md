# ADR-010: Append-only JSONL job history store

## Status

Accepted (2026-12)

## Context

The compute-economics moat requires accumulated compute intelligence: cost per
completed workload, utilization, throughput, latency, reliability, and
scheduling efficiency measured over time. Today the coordinator keeps job
state in an unbounded in-memory map plus a periodic JSON snapshot — history is
lost on every restart and no analytics are possible.

Options considered:

1. **SQLite** (`modernc.org/sqlite`, pure Go) — real queries, indexes, ACID.
   Heavy dependency (~large transitive tree), schema migrations, and overkill
   for pre-revenue write volumes (a few records/sec at most).
2. **Postgres/external DB** — correct at scale, but adds operational
   infrastructure the mandate explicitly defers ("no capital-intensive
   infrastructure without demonstrated demand").
3. **Append-only JSONL + in-memory index** — zero dependencies, matches the
   existing file-based snapshot style, trivially exportable to any analytics
   tool (DuckDB, BigQuery, pandas) later.

## Decision

Ship `pkg/history`: an append-only JSONL store (`history.jsonl`) that records
a lease snapshot on every successful mutation — submit, assign, heartbeat
(throttled to one plain record per 2s per job), checkpoint, preemption,
cancel, and terminal transitions — plus leases reaped by the stale-lease
reaper. On open it replays the file to rebuild a latest-per-job index and
compacts (keeping the last 50 records per job) once the file exceeds 32 MiB.

Enabled via `-history-file`; defaults to `<state-file dir>/history.jsonl`
when `-state-file` is set; `off` disables. Exposed read-side via
`GET /v1/analytics/summary` (org-scoped), returning status counts, observed
active seconds, average step time, average recovery latency, and a per-GPU
breakdown.

## Consequences

- History survives restarts and pod reschedules (pairs with the PVC-backed
  `-state-file` in `deploy/k8s`).
- The JSONL file is a portable dataset: the profiling engine and any future
  forecasting model can consume it directly without an export pipeline.
- Latest-per-job indexing bounds memory by job count; compaction bounds disk.
- Trade-off accepted: no ad-hoc querying inside the control plane. If query
  needs outgrow `Summary`, the file exports cleanly to SQLite/DuckDB — the
  storage decision is reversible because the format is the asset, not the
  engine.
