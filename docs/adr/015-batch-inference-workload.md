# ADR-015: Batch Inference as a First-Class Workload
- **Status:** Accepted
- **Owner:** Justin Mafie

## Context
The console design kit includes a batch-inference workload concept, but jobs
were implicitly LoRA fine-tunes: `target_steps` meant optimizer steps and only
the training daemon knew how to run a lease. Batch inference needs the same
lease lifecycle — spot placement, heartbeats, preemption, checkpoint resume,
billing — without inventing a second job model.

## Decision
Add `workload` (`training` default | `batch_inference`) and a free-form `params`
JSON object to `POST /v1/jobs`, carried on `JobLease` through snapshot v2,
API responses, and history records. For `batch_inference`, `target_steps`
means record count; the worker's `BatchInferenceRunner` (already
checkpoint-cursor based and SIGTERM-safe) executes the job and the final
`CommitCheckpoint(step=target)` completes it — reusing the entire existing
completion path. The worker daemon branches on `workload` in both single-job
and `--pool` modes; pool workers read `workload`/`params` from the lease, so
no scheduler changes were needed. The console submit modal exposes the
workload selector and params JSON; the jobs table and job detail surface the
workload.

## Alternatives Considered
- **Separate `/v1/inference-jobs` endpoint + job type:** rejected — duplicates
  lease state machine, preemption, billing, and history for no gain.
- **Params as typed schema:** rejected for now — `params` is pass-through to
  the worker; typing it server-side would couple the control plane to each
  workload's option set. Validation stays worker-side (`_inference_params`
  defaults).

## Consequences & Failure Modes
- Old snapshots and API clients without `workload` deserialize as `training`
  (`NormalizeWorkload` maps empty → training); `params` is `omitempty`.
- A `batch_inference` job on an old worker (pre-0.2.7) will be adopted and run
  as training — the daemon ignores unknown fields rather than failing. Pool
  deployments should roll workers before submitting inference jobs.
- `step` semantics differ by workload (optimizer step vs records processed);
  analytics treat them uniformly, so per-workload breakdowns in
  `/v1/analytics/summary` should consume `workload` on records before comparing
  step rates across workloads.
