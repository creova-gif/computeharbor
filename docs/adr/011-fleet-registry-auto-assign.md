# ADR-011: Fleet registry and capacity-based auto-assignment

## Status

Accepted (2026-12)

## Context

Until now `POST /v1/jobs/{id}/assign` trusted a caller-supplied
`worker_node_id` — there was no notion of a node, its GPU inventory, or its
capacity. The moat mandate requires real scheduling: heterogeneous placement,
resource allocation, and scheduling efficiency measurement.

## Decision

Add a fleet registry to the coordinator (`pkg/orchestrator/fleet.go`):

- `WorkerNode` advertises GPU SKUs (`gpu`, `count`, optional `vram_gb`),
  labels, and an optional `org_id`. Empty `org_id` = shared fleet capacity.
- `POST /v1/nodes` upserts registration; `POST /v1/nodes/{id}/heartbeat`
  refreshes liveness; `GET /v1/nodes` lists nodes visible to an org with live
  per-SKU availability (`advertised − active jobs`); `DELETE` deregisters.
- `AutoAssignWorker` picks a node for a QUEUED/MIGRATING job: candidates must
  have heartbeated within `nodeTTL` (default 90s) and have free units of the
  job's GPU SKU. Preference order: org-owned node → most free units
  (bin-packing) → lowest node_id (deterministic).
- `POST /v1/jobs/{id}/assign` with empty `worker_node_id` now auto-assigns
  (409 `ErrNoCapacity` when the fleet is full or stale); explicit IDs keep
  working unchanged.
- Nodes persist in the coordinator snapshot (version 2; v1 snapshots load
  with an empty registry).
- The Python worker daemon gains `--node-gpus gpu:count,...`,
  `--shared-node`, and `--node-heartbeat-sec` (default 15s): it registers on
  startup and heartbeats in the background during the run.

## Addendum: cost-aware placement scoring

`Coordinator.WithPlacementScorer` lets the server inject a cost model
into auto-assignment. The server's scorer maps a node's `provider`/`region`
labels plus the job's GPU to a catalog `RegionalPool` via
`cost.LookupRegionalPool` and scores it by `EffectiveHourlyUSD` — spot
price inflated by expected preemption-recovery overhead, blended with
observed `-profiles-file` stats (and, through the profiles export,
organic telemetry). Lower score wins.

Ordering within each ownership group is now: scored nodes by ascending
cost, then unscored nodes by free units (bin-packing), then node_id.
Org-owned nodes still win first, preserving the existing policy. Nodes
without matching pool labels stay unscored and keep the pure capacity
heuristic — behavior is unchanged for unlabeled fleets.

The scorer runs under the coordinator lock and must not call back into
the Coordinator; the server implementation only reads node labels and the
immutable profile set.

## Consequences

- First real scheduler: placement decisions are capacity- and
  org-aware rather than caller-trusted.
- Auto-assign is deliberately simple (SKU match + bin-packing + org
  preference). History-informed placement — ranking nodes by observed
  step-time/recovery distributions from `pkg/history` — is the Phase 5
  upgrade path; the registry already captures the inputs it needs.
- Node registration is unauthenticated beyond the existing optional Bearer
  layer — acceptable pre-revenue; org-scoped keys already bind workers to
  tenants where required.
- A worker only registers while running a job today; a persistent
  worker-pool daemon that registers, idles, and picks up auto-assigned jobs
  is future work.

