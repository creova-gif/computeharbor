# ADR-014: Persistent worker-pool daemon

## Status

Accepted (2026-12)

## Context

The worker daemon was single-job: one process, one `--job-id`, assign →
train → exit. Real GPU capacity sits idle between jobs, and preemption
recovery required an external supervisor to relaunch the process. The moat
mandate calls for distributed scheduling and provider-independent
execution — workers should behave like a pool that registers once and picks
up whatever the scheduler places on it.

## Decision

Add a `--pool` mode to `computeharbor-worker` (`daemon.py::run_worker_pool`):

- The node registers once via the existing `POST /v1/nodes` path (same
  `--node-gpus`/`--node-labels`/`--shared-node` flags) and heartbeats
  liveness on a background thread for the life of the process.
- Each poll cycle (`--pool-poll-sec`, default 5s) the pool:
  1. Lists QUEUED and MIGRATING jobs via `GET /v1/jobs?status=…` and calls
     `POST /v1/jobs/{id}/assign` with an empty `worker_node_id` for jobs
     whose GPU SKU the node advertises. The coordinator's cost-aware
     `AutoAssignWorker` (ADR-011 addendum) picks the winning node; racing
     workers get a harmless 409.
  2. Lists RUNNING jobs and adopts any whose `worker_node_id` is this node
     and which it isn't already executing, subject to per-SKU capacity
     (`advertised count − in-flight jobs`).
- Adopted jobs run `run_worker_daemon` in a thread with `skip_assign=True`
  (the lease is already RUNNING), one checkpoint dir per job
  (`<checkpoint-dir>/<job_id>`), using the job's own `target_steps`.
- SIGINT/SIGTERM set a stop event that ends the poll loop; in-flight job
  threads are daemonic and their last committed checkpoints survive — the
  lease goes stale, the reaper moves it to MIGRATING, and any pool node
  (including this one after restart) resumes it.

`PreemptionSignalGuard` (trainer.py) now no-ops its `signal.signal` installs
on non-main threads — required because pool jobs run in threads; per-job
SIGTERM injection remains a single-job-mode feature, while cloud metadata
preemption watchers are likewise single-job-mode only.

## Consequences

- A single command (`computeharbor-worker --pool --node-gpus …`) turns any
  GPU host into schedulable capacity: submit jobs, the cheapest measured
  pool wins, the worker executes and reports telemetry — the full moat loop
  with zero per-job process management.
- Pull-based claiming keeps the control plane single-writer; no new
  endpoints or coordination protocol.
- Trade-off: SIGTERM drains the pool but does not gracefully finish
  in-flight jobs (documented; leases recover via checkpoint resume).
