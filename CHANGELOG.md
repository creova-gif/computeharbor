# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- **ETA Calibration Harness (`experiments/eta-calibration`):** `make eta-calibration` builds the control plane, drives real training + batch-inference jobs (including OS-level SIGTERM preemption with checkpoint/cursor resume), polls `/v1/analytics/forecast` every 250 ms, and scores `eta_sec`/`eta_sec_upper` against actual remaining wall-clock time. Writes per-sample results to `results.json`. Closes the instrument half of roadmap P2 "ETA calibration (R1)" / EXP-003.
- **Rate-Based Forecast Step Time (`pkg/server/analytics.go`):** `/v1/analytics/forecast` now derives the ETA step time from the cumulative observed wall-clock rate — active training seconds (folded across preemption attempts) divided by steps completed — once a job has ≥50 steps and ≥0.2 s observed (`step_time_source: "rate"`). EXP-003's live calibration harness plus an offline estimator bake-off over captured heartbeat traces showed this beats both instantaneous last-step samples (GC/scheduling spikes → ETA swings of ~1 s → ~2800 s) and marginal/windowed rates (non-stationary dev-machine step times swing 10–100× between regimes): post-fix Lab medAPE is ~63–68% on training and ~3–16% on batch inference, vs ~80% baseline. Fallback chain: `rate` → `smoothed` (median of retained step-time series, ≥8 samples) → `measured` → `historical`. `step_time_source` gains `rate`/`smoothed` enum values in OpenAPI.
- **Calibrated ETA Upper Bound (`pkg/server/analytics.go`):** `eta_sec_upper` is now a per-workload calibrated multiplier on `eta_sec` — 8× for training, 2× for batch inference — replacing the sqrt-scaled step-time-distribution bound. EXP-003 showed the statistical bound covered only 44–74% of live samples because remaining time is dominated by regime shifts and preemption gap that step-time dispersion cannot model; offline multiplier sweeps over captured heartbeat traces plus live reruns verify 0.97–1.00 coverage. `step_time_std_ms`/`step_autocorr` remain as diagnostics.
- **Batch-Inference Preemption Chaos Trial (`tests/chaos`):** New `test_batch_inference_sigterm_resume_parity` sends real OS SIGTERMs to a running `batch_inference` worker mid-batch, resumes via the cursor manifest, and asserts the final `output.jsonl` is byte-identical (SHA-256) to an uninterrupted baseline with exact index dedup — closes roadmap P2 "R4 batch-inference chaos trial".
- **Per-Workload Analytics (`pkg/history`, `pkg/server/ui.go`):** `GET /v1/analytics/summary` now returns `workload_breakdown` — per-workload rollups (jobs, completion, preemption rate, step/recovery timing) keyed by `training`/`batch_inference`. Records predating the workload field count as training. Pooled averages mix step-time semantics that differ between workloads, so the report view gains a Per-workload outcomes panel and clients should compare within a workload row. Closes roadmap P2 "per-workload analytics split".
- **Per-Org Fee Contracts (`pkg/server`, `control-plane`):** `serve -org-fees org_id=fee,...` (env `COMPUTEHARBOR_ORG_FEES`) configures per-organization contracted platform fee fractions in `(0, 0.5]`. Resolution order for `/v1/billing/summary` and `/v1/billing/invoice`: explicit `?fee=` what-if override → org contract → `-billing-fee-fraction` → built-in 0.12. `/v1/cost/rank` remains deployment-scoped (no org context). Closes the "per-org contracts require an org registry" caveat from ADR-016 for deployments that manage orgs out-of-band (ADR-017).
- **Org Data Export (`pkg/server`, `control-plane`):** New `GET /v1/orgs/{org}/export` returns a versioned single-call portability document (`computeharbor-export/v1`) — every job lease, visible node, and retained history rollups + per-job event series when a history store is configured. Path org must match `X-Org-ID` (403 otherwise). New `computeharbor export -org <id> [-o file]` CLI command writes the document to a file or stdout. Makes the DATA_RIGHTS portability promise executable in one call.
- **Invoice CLI (`control-plane`):** New `computeharbor invoice -org <id> [-period YYYY-MM] [-fee f] [-format json|table]` renders the `/v1/billing/invoice` document as indented JSON or a per-job cost-line table.
- **Billing Contract Fee & Invoice Export (`pkg/orchestrator`, `pkg/server`, `control-plane`):** `serve -billing-fee-fraction` sets the deployment's contracted platform fee (default 0.12, capped 0.5) applied to `/v1/billing/summary`, `/v1/billing/invoice`, and `/v1/cost/rank` when no `?fee=` override is passed. New `GET /v1/billing/invoice` returns an invoice-ready document — aggregate `BillingSummary` plus one cost line per job (GPU, status, workload, active hours, on-demand/spot/fee/net amounts) — with optional `?period=YYYY-MM` filtering by submission month. `JobLease` gains `CreatedAt` (snapshot-compatible; old leases fall back to `UpdatedAt`) and job API responses expose `created_at` (ADR-016).

### Fixed
- **Batch-Inference Preemption Wedge (`worker`):** `run_batch_inference_daemon` now commits cursor progress after `notify_sigterm` on the preempted path, so the lease transitions CHECKPOINTING→MIGRATING instead of wedging (the lease reaper only handles RUNNING). Found by the ETA calibration harness; regression-covered in `worker/tests/test_daemon.py`.

## [0.2.7] - 2026-12-03

### Added
- **Job Event Timeline (`pkg/history`, `pkg/server`):** New `GET /v1/jobs/{id}/events` returns the job's retained lifecycle event series (submit, assign, checkpoint, preemption, terminal states, throttled heartbeat snapshots), oldest first, capped at 256 records/job and rebuilt on replay. Powers the console job-detail lease timeline with real events.
- **Cost & Workload Report (`pkg/server/ui.go`):** New Report view in `/ui` — document-style, print/PDF-friendly report combining analytics summary (jobs by status, per-GPU and per-pool outcomes), forecast demand windows, and the billing ledger, with an All/24h/7d/30d history window selector.
- **Batch Inference Workload (`pkg/orchestrator`, `pkg/server`, `pkg/history`, `worker/`, `pkg/server/ui.go`):** `POST /v1/jobs` accepts `workload` (`training` default | `batch_inference`) and a pass-through `params` object; `target_steps` is the record count for inference. The worker daemon runs `BatchInferenceRunner` under the standard lease lifecycle — heartbeats report records processed, periodic checkpoint commits carry the batch cursor, and the final commit completes the job — in both single-job and `--pool` modes. Console submit modal gains a workload selector with params JSON, and jobs show a workload badge (ADR-015).

## [0.2.6] - 2026-12-03

### Added
- **Worker Heartbeat Telemetry (`worker/`, `pkg/orchestrator`, `pkg/server`):** Workers now report `step`, `loss`, `step_time_ms`, `train_elapsed_sec`, and `checkpoint_bytes` on every heartbeat; `--gpu-telemetry` / `COMPUTEHARBOR_GPU_TELEMETRY=1` adds opt-in `nvidia-smi` GPU utilization/memory metrics. Job responses expose `telemetry` and `observed_active_sec`; `/metrics` exports `computeharbor_observed_active_seconds` and `computeharbor_jobs_with_telemetry` (ADR-009).
- **Measured-Cost Billing (`pkg/orchestrator/billing.go`):** `/v1/billing/summary` now prefers worker-measured active training seconds (accumulated across preemption attempts) and the last measured recovery duration over the previous 10s/step and 12s constants; adds `jobs_with_telemetry` and `observed_active_sec` fields.
- **Durable K8s State (`deploy/k8s/`):** Control-plane state moved from `emptyDir` to a PVC (`storage.yaml`) so job state survives pod rescheduling; fixed image reference to `ghcr.io/creova-gif/computeharbor-control-plane`.
- **Fleet Registry & Auto-Assignment (`pkg/orchestrator`, `pkg/server`, `worker/`):** Workers now self-register GPU inventory via `POST /v1/nodes` (org-owned or shared fleet capacity), heartbeat liveness, and appear in `GET /v1/nodes` with live per-SKU availability. `POST /v1/jobs/{id}/assign` with an empty `worker_node_id` auto-assigns to the best node with free capacity (org-owned preferred, then bin-packing, deterministic tiebreak); returns 409 when no node has capacity. Nodes persist in coordinator snapshot v2 (v1 snapshots still load). Worker daemon gains `--node-gpus gpu:count,...`, `--shared-node`, and `--node-heartbeat-sec` (ADR-011).
- **Job History Store & Analytics (`pkg/history`, `pkg/server`, `control-plane/`):** New append-only JSONL history (`-history-file`, defaults to `<state-file dir>/history.jsonl` when `-state-file` is set; `off` disables) recording every lease mutation — submit, assign, throttled heartbeats with telemetry, checkpoints, preemptions, cancels, and reaper transitions — replayed on startup and compacted at 32 MiB. New org-scoped `GET /v1/analytics/summary` reports jobs by status, observed active seconds, average step time, average recovery latency, and per-GPU breakdowns (ADR-010).
- **Console App Redesign (`pkg/server/ui.go`):** `/ui` rebuilt as the full brand-kit console — 64px icon sidebar (Workloads, Fleet, Observability, Governance), top bar with view title + org label + Submit Job action, KPI stat cards, job-detail drill-down with lease timeline/telemetry/forecast ETA, submit-job modal, and cancel action — all wired to live endpoints.
- **Per-SKU Benchmark Harness (`worker/`, new `computeharbor-benchmark` script):** Drives the fixed LoRA workload against a live control plane for N iterations, optionally injecting a SIGTERM at `--preempt-at-step`, and emits a reproducible JSON report — steps/sec, step-time p50/p95, checkpoint flush latency, SIGTERM→RUNNING recovery latency, and success rate — keyed by gpu/provider/region. `--profile-out` writes a `profiles-file`-loadable document directly (ADR-012).
- **Observed Pool Profiles (`pkg/cost`, `control-plane`):** New `serve -profiles-file` flag loads measured per-pool stats (`recovery_seconds`, `availability`, `preemption_rate_h`) that blend into `RankFleet`, `RankPoolsForWorkload`, `/v1/fleet/rank`, `/v1/cost/rank`, and `/v1/schedule` in place of catalog constants — the cost ranker now runs on measured data where benchmarks exist (ADR-012).
- **Forecasting & Capacity Planning (`pkg/server`, `pkg/history`):** New org-scoped `GET /v1/analytics/forecast` returns per-job ETA predictions for non-terminal jobs (measured step time preferred, per-SKU historical average fallback), per-SKU capacity answers (queued/active jobs vs free units on non-stale nodes, `fits_queued`), and per-GPU interruption statistics (`preemptions`, `preemption_rate_h`, `avg_recovery_dur_ms`) derived from job history. `GPURollup` gains the same fields on `/v1/analytics/summary`. Works without a history store (`history_enabled: false`) (ADR-013).
- **ETA Confidence Bounds & Demand Rates (`pkg/history`, `pkg/server`):** Forecast jobs now report `step_time_std_ms` and `eta_sec_upper` (approximate bound at mean + 1.645σ of observed step times — job's own heartbeat samples preferred, per-SKU pooled stddev as fallback); `gpu_stats` exposes pooled `step_time_std_ms` and `step_time_samples`. New `demand` object reports submit/completion rates in trailing 1h/24h windows and 24h preemptions from retained lifecycle events (ADR-013 addendum).
- **History → Profiles Export (`pkg/server`, `pkg/cost`, `pkg/history`):** New `GET /v1/analytics/profiles` emits a `-profiles-file`-loadable document from accumulated job history — one SKU-scoped profile per GPU with observed recovery seconds, preemption rate, and sample count — so organic telemetry feeds `RankPoolsForWorkload`/`/v1/cost/rank` automatically. `PoolProfile` validation now permits empty provider+region (SKU-scoped); such profiles never match per-pool fleet `Lookup`, which keeps catalog constants (ADR-013 addendum).
- **Per-Pool Telemetry Attribution (`pkg/history`, `pkg/server`, `pkg/orchestrator`, `worker/`):** History records now carry `provider`/`region` resolved from worker node labels (`Coordinator.NodePool`), and `/v1/analytics/summary` gains `pool_breakdown` — per-`(gpu,provider,region)` rollups with the same statistics as `gpu_breakdown`. `/v1/analytics/profiles` emits per-pool profiles for labeled nodes (exact `ProfileSet.Lookup` match → `RankFleet` runs on measured data) alongside SKU-scoped profiles for unlabeled nodes. Worker daemon gains `--node-labels k=v,...` / `COMPUTEHARBOR_NODE_LABELS` (ADR-013 addendum 3).
- **Profile Decay / Recency Window (`pkg/history`, `pkg/server`):** `GET /v1/analytics/summary`, `/v1/analytics/forecast`, and `/v1/analytics/profiles` accept `?window=<Go duration>` (e.g. `720h`) restricting aggregation to jobs active within that period — the TTL knob for observed stats feeding `-profiles-file`, `RankFleet`, and cost-aware auto-placement. Default remains all retained history (ADR-013 addendum 4).
- **Cost-Aware Auto-Placement (`pkg/orchestrator`, `pkg/server`, `pkg/cost`):** `POST /v1/jobs/{id}/assign` with empty `worker_node_id` now ranks candidate nodes by expected effective hourly cost — node `provider`/`region` labels resolve to a catalog pool scored by spot price plus preemption-recovery overhead, blended with `-profiles-file` observed stats. Cheapest scored pool wins within each ownership group (org-owned still preferred); unlabeled/uncatalogued nodes keep the free-units bin-packing heuristic. `cost` gains `LookupRegionalPool`, `PoolStats`, and `RegionalPool.EffectiveHourlyUSD` shared with `RankFleet` (ADR-011 addendum).
- **Multi-Arch Container Images (`.github/workflows/release.yml`):** GHCR `computeharbor-control-plane` and `computeharbor-worker` images now publish `linux/amd64` + `linux/arm64` manifest lists — Apple Silicon and ARM GPU hosts (GH200, Jetson) run natively without `--platform` overrides.
- **Autocorrelation-Aware ETA Bound (`pkg/history`, `pkg/server`):** `JobRollup` retains the last 512 step-time samples per job; forecast jobs with ≥8 samples report `step_autocorr` (lag-1, clamped ±0.95) and `eta_sec_upper` becomes the sqrt-scaled bound `n·mean + 1.645σ·√(n·(1+ρ)/(1−ρ))` instead of the old every-step-at-p95 O(n) bound — tighter for long jobs, wider under positively correlated step regimes (ADR-013 addendum 5).
- **Persistent Worker-Pool Daemon (`worker/`):** `computeharbor-worker --pool` (or `COMPUTEHARBOR_POOL=1`) registers advertised GPU inventory once, then idles between jobs: each `--pool-poll-sec` (default 5s) it triggers cost-aware auto-assign for QUEUED/MIGRATING jobs it could host and adopts any RUNNING job placed on its node within per-SKU capacity — one checkpoint dir per job (`<checkpoint-dir>/<job_id>`), SIGINT/SIGTERM drains cleanly with in-flight work resuming via checkpoint on any node (ADR-014). `PreemptionSignalGuard` now no-ops signal installs off the main thread so pool job threads can train.

### Fixed
- **Billing Summary Sub-Cent Rounding (`pkg/orchestrator/billing.go`, `pkg/cost`):** `net_savings_fraction` in `/v1/billing/summary` is now computed from unrounded per-job costs (`OnDemandCostUSDRaw`/`NetCustomerCostUSDRaw`, `json:"-"`). Previously, jobs whose measured wall-clock cost rounded to $0.0000 zeroed the aggregate denominator and produced `net_savings_fraction: 0` — observed as an e2e flake on fast CI runners.

## [0.2.5] - 2026-12-02

### Added
- **Extended GPU Catalog (`pkg/cost/`):** Added `nvidia-t4-16gb`, `nvidia-v100-16gb`, `nvidia-l40s-48gb`, and `nvidia-h200-141gb` to the spot pricing catalog and regional fleet ranking — the SKUs seed-stage GPU shops actually run. Prices sourced from public on-demand/spot listings (AWS g4dn/g6e/p3/p5e, GCP T4/V100/a3-ultragpu), dated 2026-12. `docs/openapi.yaml` GPUType enum updated.
- **Paper Product Interfaces (`site/`, `pkg/server/ui.go`):** Implemented all 13 artboards from the brand design file — rewritten marketing homepage, docs site (`site/docs/`), product surface pages (`site/product/`), and a three-tab `/ui` console (Fleet & Placement, Observability & Ops, Governance & Keys) wired to existing endpoints.
- **CLI Table Output (`control-plane/cmd/computeharbor`):** `-format table` flag on the cost estimate, `-rank-vram`, `status`, `savings`, and `billing` commands renders aligned terminal tables; `json` remains the default for scripting.

### Fixed
- **OpenAPI BillingSummary Schema (`docs/openapi.yaml`):** Corrected field names to match the Go `BillingSummary` struct (`estimated_on_demand_usd`, `net_savings_fraction`, etc.).
- **Snake-Case Cost API (`pkg/cost`, `docs/openapi.yaml`):** `PoolQuote` and `EstimateResult` now serialize with `snake_case` JSON tags, so `/v1/cost/rank`, `/v1/schedule`, and the CLI estimate emit consistent keys (`quote.gpu`, `net_customer_cost_usd`, …) matching the rest of the API. **Breaking change** for clients reading PascalCase keys — update `examples/quickstart.py` and e2e assertions accordingly.

## [0.2.4] - 2026-12-01

### Added
- **Live SIGTERM Demo (`Makefile`, `tests/chaos/`):** `make demo` runs the 15-preemption chaos benchmark with live per-trial progress output, JSON report, and human summary for sales/customer calls.
- **Discovery Wave Assets (`docs/discovery/`):** Anonymized prospect list, conversation log, scoring rubric, savings-report template, and outreach script for the 2026-12 discovery wave.
- **Marketing Site (`site/`):** Self-contained on-brand landing page with verified benchmark numbers and catalog-priced savings table; deploys to GitHub Pages via `.github/workflows/pages.yml`.
- **CANCELLED Brand State (`docs/brand/`):** `cancelled` token (`#5A6663`) completing 1:1 coverage of the coordinator state machine; parity test now derives expected states from `pkg/orchestrator/coordinator.go`.

### Fixed
- **macOS Editable Install Docs (`README.md`):** Documented `chflags -R nohidden .venv` workaround for Python ≥3.12 skipping hidden `.pth` files (cpython#148121).

## [0.2.3] - 2026-11-26

### Added
- **Org-Scoped Bearer API Keys (`pkg/server`, `control-plane/`, `THREAT_MODEL.md`):** Added `-org-api-keys` flag and `COMPUTEHARBOR_ORG_API_KEYS` (`org=token,...`) support to bind Bearer tokens to specific `X-Org-ID` tenants and `POST /v1/jobs` `org_id` payloads (`#74`).
- **Python Client Readiness & Request ID Tracking (`worker/`):** Added `ControlPlaneClient.readyz()` and `last_request_id` (`X-Request-ID`) tracking across HTTP control-plane calls (`#73`).
- **SRE Operations Runbook & ADR-007 (`docs/RUNBOOK.md`, `docs/adr/007-scoped-org-api-keys.md`):** Added production operations runbook and architecture decision record for org-scoped API key enforcement (`#72`).
- **Job Listing Filtering & Pagination (`pkg/server`, `docs/openapi.yaml`):** Documented `status`, `limit`, and `offset` query parameters and `X-Total-Count` response header on `GET /v1/jobs`.
- **Worker Presigned Store Retries & Control-Plane RED Metrics (`worker/`, `pkg/server`):** Added transient HTTP retry backoff to `HTTPPresignedStore` (`#69`) and exported draining state plus HTTP RED metrics on `GET /metrics` (`#71`).

## [0.2.2] - 2026-11-26

### Added
- **Kubernetes Readiness Probe & Request Correlation (`pkg/server`, `docs/openapi.yaml`, `ADR-006`):** Unauthenticated `GET /readyz` endpoint with graceful-drain (`503 {"status":"draining"}` vs `200 {"status":"ready"}`) semantics and `X-Request-ID` correlation middleware echoed on responses and logged via `slog` (`#62`).
- **Remote Checkpoint Job-Namespacing & Cross-Node E2E (`worker/`, `tests/e2e/`):** Namespaced remote `latest.json` checkpoint pointers per `job_id` (`#58`) and added cross-node remote spot migration end-to-end verification (`#59`).
- **Accessible & Responsive Web Console (`pkg/server/ui.go`):** WCAG 2.1 AA accessible and responsive `/ui` control-plane console (`#60`).
- **Enterprise Governance & Threat Model (`CODEOWNERS`, `.github/dependabot.yml`, `.env.example`, `THREAT_MODEL.md`):** Added repository governance, automated dependency updates, environment template, and expanded threat model (`#61`).

### Security
- **Snapshot Permissions & Webhook Hardening (`pkg/orchestrator`, `pkg/events`, `ADR-006`):** Enforced `0o600` permissions on atomic coordinator snapshot files and hardened webhook delivery with `ValidateWebhookURL` (HTTP/HTTPS, non-empty host, no embedded userinfo) and `http.ErrUseLastResponse` redirect blocking (`#63`).

## [0.2.1] - 2026-11-26

### Added
- **Ring Barrier HTTP Endpoint (`pkg/server`, `docs/openapi.yaml`, `worker/`):** `POST /v1/jobs/{id}/barrier` and `ControlPlaneClient.barrier` for multi-worker `RingBarrier` step synchronization (`world_size`, `rank`, `step`).
- **Web Console Bearer Auth Input (`pkg/server/ui.go`):** Optional Bearer API-key input in the `GET /ui` console for authenticated control-plane deployments.
- **Periodic Coordinator Snapshots (`control-plane/`):** `-snapshot-interval` flag on `computeharbor serve` (default `5s`) for background coordinator state persistence when `-state-file` is configured.
- **Go Control-Plane Benchmarks (`Makefile`, `pkg/cost`, `pkg/orchestrator`):** `make bench` microbenchmark suite covering cost calculation, fleet ranking, job submission/heartbeats, and zero-alloc healthy-fleet stale-lease reaping.

## [0.2.0] - 2026-11-26

### Added
- **Security Policy (`SECURITY.md`):** Supported versions (`0.2.x`, `0.1.x`), private vulnerability reporting instructions, and summary of authentication, tenant isolation, webhook signing, checkpoint integrity, and CI secret-scanning controls.
- **HTTP Security Hardening (`pkg/server`, `control-plane/`):** Slowloris HTTP server timeouts (`ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`), bounded `OrgRateLimiter` stale-bucket eviction, and constant-time Bearer API-key authentication (`-api-key` / `COMPUTEHARBOR_API_KEY`).
- **Webhook Retry Backoff & Delivery Counters (`pkg/events`):** Bounded exponential retry backoff (`WithRetry`) plus `DeliveredCount`, `FailedCount`, and `DroppedCount` counters on `WebhookDispatcher`.
- **Bounded Checkpoint Retention (`worker/`):** `CheckpointManager` `max_checkpoints` pruning (`--max-checkpoints` on `computeharbor-worker`, default `5`, `0` for unlimited) to bound local disk usage.
- **Prometheus Observability & Grafana Dashboard (`pkg/server`, `deploy/`):** `GET /metrics` endpoint emitting Prometheus `0.0.4` text metrics (`ADR-003`) and pre-built `deploy/grafana-dashboard.json`.
- **Coordinator Snapshot Persistence (`pkg/orchestrator`, `control-plane/`):** `CoordinatorSnapshot` atomic JSON persistence and `-state-file` flag on `computeharbor serve` for crash/restart recovery.
- **Presigned Object Store (`worker/`):** `HTTPPresignedStore` and `store_from_uri` factory supporting `http://`, `https://`, `file://`, `gs://`, and `s3://` checkpoint replication targets.
- **Cloud Metadata Spot Watcher (`worker/`):** `MetadataPreemptionWatcher` with `--metadata-provider gcp|aws` in `computeharbor_worker.daemon` to poll cloud preemption endpoints and trigger `SIGTERM` checkpointing.
- **Container, Compose & Kubernetes Deployment (`Dockerfile`, `Dockerfile.worker`, `docker-compose.yml`, `deploy/`):** Distroless Go control-plane image, Python 3.12 worker image, Docker Compose stack with Prometheus scraping, and Kubernetes manifests (`deploy/k8s/control-plane.yaml`, `deploy/k8s/worker-job.yaml`).
- **Spot Pool Failover & Supervisor (`pkg/server`, `worker/`):** `POST /v1/schedule` endpoint for pool selection with exclusions, bounded exponential backoff retry in `ControlPlaneClient`, `run_job_with_failover` supervisor, and `computeharbor-worker` / `computeharbor-supervisor` CLI entrypoints.
- **Rate Limiting & Structured Logging (`pkg/server`, `control-plane/`):** Per-org `OrgRateLimiter` token-bucket middleware, `slog` JSON HTTP request logging, and `-rate-limit-rps`, `-rate-limit-burst`, `-log-json` flags (`ADR-004`).
- **Job Cancellation & Lifecycle Webhooks (`pkg/orchestrator`, `pkg/server`, `pkg/events`):** Idempotent `CancelJob` (`POST /v1/jobs/{id}/cancel`) and async HMAC-SHA256 webhook event dispatcher wired via `-webhook-url` and `-webhook-secret` (`ADR-005`).
- **Multi-Region Fleet Scoring (`pkg/cost`, `pkg/server`):** `GET /v1/fleet/rank` endpoint scoring spot pools by price and regional availability.
- **Checkpointed Batch Inference (`worker/`):** `BatchInferenceRunner` and `computeharbor-batch` CLI with atomic `SIGTERM` cursor recovery, throughput, and estimated cost-per-million-records telemetry.
- **Distributed Ring Barrier & Org Billing (`pkg/orchestrator`, `pkg/server`):** `RingBarrier` multi-worker synchronization primitive and `BillingSummary` (`GET /v1/billing/summary`).
- **CLI Subcommands & API Docs (`control-plane/`, `docs/`, `examples/`):** `computeharbor status` and `computeharbor savings` subcommands, OpenAPI 3.1 specification (`docs/openapi.yaml`), and Python/Go quickstart examples (`examples/quickstart.py`, `examples/control_plane_client.go`).

## [0.1.0] - 2026-11-25

### Added
- **Go Control Plane (`control-plane/`, `pkg/cost`, `pkg/orchestrator`, `pkg/server`):**
  - Spot-vs-on-demand cost calculator (`pkg/cost`) supporting L4, A100, and H100 pricing comparisons.
  - Thread-safe job lease state machine (`pkg/orchestrator`) with `QUEUED`, `RUNNING`, `CHECKPOINTING`, `MIGRATING`, `COMPLETED`, and `FAILED` states, idempotent `SIGTERM` preemption handling, worker heartbeats, and stale-lease reaping.
  - Stdlib `net/http` JSON API (`pkg/server`) with `X-Org-ID` tenant isolation and `/healthz` liveness probe.
- **Python Spot Worker (`worker/`):**
  - `SIGTERM` preemption handler streaming LoRA adapter weights, AdamW optimizer states, and PRNG/step cursor manifests in deterministic Safetensors format with atomic write-and-rename commits.
  - Local and object-store replication storage backends plus control-plane HTTP client loop.
- **Chaos & E2E Test Suites (`tests/chaos/`, `tests/e2e/`):**
  - Chaos suite verifying bit-for-bit deterministic loss parity across `SIGTERM` interruptions.
  - End-to-end suite exercising the Go control plane HTTP server together with the Python `SIGTERM` worker.
- **Architecture Decision Records (`docs/adr/`):**
  - `ADR-001`: Stream lightweight LoRA adapter and RNG state checkpoints on spot preemption.
  - `ADR-002`: Stdlib `net/http` JSON control plane with `X-Org-ID` tenant isolation.
- **Release & CI Automation (`.github/workflows/`):**
  - Tag-triggered (`v*`) release workflow building `linux/amd64`, `linux/arm64`, and `darwin/arm64` binaries with `SHA256SUMS`.
