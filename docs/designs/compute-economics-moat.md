# Compute Economics Moat — Capability Audit & Roadmap

Mandate: workload-aware scheduling, heterogeneous compute placement, hardware
profiling, resource allocation, utilization optimization, interruption
recovery, provider-independent execution, a proprietary performance/cost
profiling engine with reproducible benchmarks and authorized telemetry,
distributed scheduling, forecasting, capacity planning, cost-aware placement,
and measured unit economics — without capital-intensive infrastructure until
demand is demonstrated.

Audit date: 2026-12-02, against `main` @ v0.2.5.

## Capability matrix

| Mandate item | Status | Notes |
|---|---|---|
| Interruption recovery | Strong | SIGTERM→CHECKPOINTING→MIGRATING state machine, atomic Safetensors+manifest, bit-parity chaos suite, real GCP/AWS preemption metadata polling |
| Provider-independent execution | Partial | Provider-agnostic Python worker; GCP/AWS/AWS/OCI price catalog; no OCI/Azure preemption watcher; no native GCS/S3 SDK (HTTP presigned + local mirror) |
| Cost-aware placement | Partial | `RankPoolsForWorkload`/`RankFleet`/`/v1/schedule` rank a static catalog — advisory only, never wired to assignment |
| Heterogeneous placement | Partial | 30 regional pools × 3 providers; no live prices, no gang/mixed-SKU scheduling |
| Workload-aware scheduling | Missing → building | Job input is `gpu + target_steps + max_preemptions`; telemetry tranche adds measured step-time/loss/GPU metrics as scheduling inputs |
| Hardware profiling | Missing → building | No GPU metrics before ADR-009; opt-in `nvidia-smi` probe now reports util/mem on heartbeats |
| Resource allocation | Minimal | Lease bookkeeping only; `GPUCount` exists in cost math, not scheduling |
| Utilization optimization | Missing | No utilization data existed; telemetry tranche creates the data source |
| Distributed scheduling | Missing | No scheduler; `assign` trusts caller-supplied `worker_node_id`; single-process in-memory coordinator |
| Forecasting / capacity planning | Missing | `AvailabilityScore` hardcoded; no capacity inventory |
| Metrics | Partial → improved | `/metrics` gained `observed_active_seconds` + `jobs_with_telemetry`; still no cost-per-workload gauge or scheduling latency |
| Profiling engine + benchmarks | Partial | Deterministic cost math + reproducible chaos benchmarks; telemetry pipeline now accepts authorized workload metrics |
| Defensibility | Weak | No history store; `emptyDir` state-loss bug fixed via PVC; unbounded in-memory job map |

## Phased roadmap

### Phase 1 — Measured telemetry (shipped, ADR-009)
Worker heartbeats carry step/loss/step-time/elapsed/checkpoint-bytes plus
opt-in GPU metrics; billing uses measured durations; `/metrics` exposes
observed compute seconds.

### Phase 2 — Durable state & history (shipped, ADR-010)
- `pkg/history`: append-only JSONL job history recording every lease
  mutation (throttled heartbeats), replayed on startup, compacted at 32 MiB.
  Chose JSONL over SQLite — zero deps, portable dataset for the profiling
  engine; reversible because the format is the asset.
- `GET /v1/analytics/summary` (org-scoped): status counts, observed active
  seconds, avg step time, avg recovery latency, per-GPU breakdown.
- Enabled via `-history-file`, defaulting to `<state-file dir>/history.jsonl`;
  pairs with the PVC-backed `-state-file` in `deploy/k8s`.
- Remaining: bounded retention policy for old jobs (currently compaction
  bounds disk, not job count).

### Phase 3 — Real scheduler (shipped, ADR-011)
- Fleet registry shipped: `POST/GET/DELETE /v1/nodes` + node heartbeat,
  org-owned vs shared capacity, per-SKU availability, 90s node TTL.
- Auto-assignment: empty `worker_node_id` on `POST /v1/jobs/{id}/assign`
  places the job on the best node (org-owned → bin-packing → deterministic
  tiebreak); 409 when no capacity.
- Worker daemon self-registers via `--node-gpus`/`--shared-node` and
  heartbeats every 15s.
- Snapshot v2 persists nodes; v1 snapshots still load.
- Remaining: history-informed node ranking (observed step-time/recovery per
  node from `pkg/history`), worker-pool daemon that idles between jobs,
  scheduling-latency metric (queue wait = assign TS − submit TS, derivable
  from history records).

### Phase 4 — Profiling engine & benchmark artifact (shipped, ADR-012)
- `computeharbor-benchmark` CLI: fixed LoRA workload × N iterations against
  a live control plane, optional `--preempt-at-step` SIGTERM injection,
  emits reproducible JSON (steps/sec, step-time p50/p95, flush latency,
  SIGTERM→RUNNING recovery latency, success rate) per gpu/provider/region.
- `pkg/cost` profiles overlay + `serve -profiles-file`: observed
  recovery_seconds / availability / preemption_rate_h blend into
  `RankFleet`, `RankPoolsForWorkload`, `/v1/fleet/rank`, `/v1/cost/rank`,
  `/v1/schedule` in place of catalog constants. Benchmark `--profile-out`
  emits the loadable format directly.
- Remaining: profile decay/TTL, API exposure of active profiles
  (`GET /v1/analytics/profiles` now exports history-derived profiles;
  decay/TTL still open).

### Phase 5 — Forecasting & capacity planning ✅
- `GET /v1/analytics/forecast` (ADR-013): per-job ETA for non-terminal
  leases (measured `telemetry.step_time_ms` preferred, per-SKU historical
  average fallback, `step_time_source` distinguishes them), per-SKU
  capacity answers (queued/active vs free units on non-stale nodes,
  `fits_queued`), and per-GPU interruption stats (`preemptions`,
  `preemption_rate_h`, `avg_recovery_dur_ms`) surfaced on both the forecast
  `gpu_stats` and `/v1/analytics/summary` `GPURollup`.
- Shipped addendum: `eta_sec_upper`/`step_time_std_ms` (per-job then
  pooled per-SKU step-time variance, mean + 1.645σ bound), `demand`
  submit/completion rates in trailing 1h/24h windows, and
  `GET /v1/analytics/profiles` exporting history as a `-profiles-file`
  document (SKU-scoped profiles feed `LookupGPU`; per-pool fleet ranking
  still needs provider/region attribution).
- Shipped addendum: per-pool telemetry attribution — history records carry
  `provider`/`region` from worker node labels (`--node-labels` /
  `COMPUTEHARBOR_NODE_LABELS` on the daemon), `pool_breakdown` on
  `/v1/analytics/summary`, and per-pool profiles in the export so
  `RankFleet` runs on measured data too.
- Shipped addendum: cost-aware auto-placement — `AutoAssignWorker` ranks
  candidates by `EffectiveHourlyUSD` of the node's labeled pool (catalog +
  observed profiles), so the scheduler consumes the same cost math as
  `RankFleet`; org-owned preference and capacity heuristic preserved for
  unscored nodes.
- Shipped addendum: profile decay/TTL — `?window=` on all analytics
  endpoints bounds observed stats to recently-active jobs, so stale pools
  stop feeding `-profiles-file`/`RankFleet`/auto-placement.
- Shipped addendum: persistent worker-pool daemon — `computeharbor-worker
  --pool` registers node inventory once, then polls QUEUED/MIGRATING jobs,
  triggers cost-aware auto-assign, and adopts whatever lands on it within
  per-SKU capacity (ADR-014).
- Shipped addendum: autocorrelation-aware ETA bound — `JobRollup` retains
  the last 512 step-time samples per job; `eta_sec_upper` is now the
  sqrt-scaled sum bound `n*mean + 1.645*sigma*sqrt(n*(1+rho)/(1-rho))`
  with lag-1 autocorrelation `step_autocorr` (ADR-013 addendum 5). Every
  roadmap item is now shipped.

## Explicit non-goals (until demand demonstrated)
- No GPU/cloud provisioning or capital spend.
- No real PyTorch training path required for the control-plane moat — the
  synthetic NumPy trainer exercises the same orchestration contracts; a real
  backend plugs into the same telemetry/checkpoint interfaces.
- No multi-region active-active control plane yet (single-writer coordinator
  with durable snapshot is sufficient pre-revenue).
