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

### Phase 3 — Real scheduler
- Fleet registry: workers self-register GPU SKU/VRAM/capacity via
  `POST /v1/nodes` heartbeats.
- Auto-assignment consuming `RankPoolsForWorkload`/`RankFleet` scoring +
  measured step-time and observed recovery durations per pool.
- Queue wait / scheduling latency metrics.

### Phase 4 — Profiling engine & benchmark artifact
- Package chaos harness + per-SKU benchmark script (fixed LoRA config →
  steps/sec, flush latency, recovery latency per GPU/region) emitting
  reproducible JSON reports.
- Feed measured per-pool performance back into the cost ranker (replace
  hand-maintained `AvailabilityScore` and recovery constants with observed
  distributions).

### Phase 5 — Forecasting & capacity planning
- Time-series over job history → duration/ETA prediction, queue-depth
  capacity answers ("how many jobs fit"), spot-interruption forecasting per
  pool from accumulated telemetry.

## Explicit non-goals (until demand demonstrated)
- No GPU/cloud provisioning or capital spend.
- No real PyTorch training path required for the control-plane moat — the
  synthetic NumPy trainer exercises the same orchestration contracts; a real
  backend plugs into the same telemetry/checkpoint interfaces.
- No multi-region active-active control plane yet (single-writer coordinator
  with durable snapshot is sufficient pre-revenue).
