# Data Rights — computeharbor

What data exists, who owns it, and the portability/consent posture.

## Data inventory

| Data | Where | Contains | Owner |
|---|---|---|---|
| `job-history.jsonl` | Deploying org's disk/PVC | Job lifecycle events, telemetry (step, loss, step_time, GPU util), pool labels (provider/region), billing inputs | **The org** |
| Coordinator snapshot | Deploying org | Lease state, node registry, labels | The org |
| `-profiles-file` output | Generated artifact | Derived pool statistics | The org that generated it |
| Committed benchmark JSON | This repo | Synthetic-workload chaos results | Creova |
| API keys | Server config | Org credentials | The org |

## Ownership rule

**Customer telemetry belongs to the customer.** The control plane is
self-hosted; we never see it unless a customer explicitly sends it to us
(e.g., a savings audit — which is their choice and their data).

## Portability & offboarding (switching-cost honesty)

- History is append-only JSONL — trivially exportable.
- `GET /v1/orgs/{org}/export` (or `computeharbor export -org <id> -o file.json`)
  returns the complete org dataset — jobs, nodes, history rollups, and
  per-job event series — as one versioned JSON document
  (`computeharbor-export/v1`).
- Checkpoints live in the org's own object store (`safetensors_uri`,
  `manifest_uri` are URIs, not our storage).
- No proprietary data format locks a customer in: snapshots are JSON,
  events are JSONL, OpenAPI is public.
- **Offboarding = call the export endpoint (or copy the files), stop the
  server.**

## Consent & aggregation

- **No cross-customer data sharing by default.** Profiles are
  per-deployment; a customer's history never influences another's
  rankings.
- Any future opt-in corpus (benchmark aggregation, shared profiles)
  requires: explicit opt-in flag, documented schema, revocation path,
  and a privacy review before build (research agenda R-items).
- Webhook payloads carry job metadata only — never prompt content or
  training data.

## Secrets & PII

- API keys: org-scoped Bearer tokens; masked in console (Governance view).
- No PII/PHI fixtures in repo (AGENTS.md rule); prompts in batch
  inference params are customer-controlled paths/URIs.
- `docs/discovery/` is anonymized — real prospect names live outside
  the repo (`.gstack/` is gitignored).

## Retention

- History compaction at 32 MiB keeps recent + replayed state; there is
  no automatic deletion policy yet — orgs control their own files.
- When managed hosting exists, retention windows become a contract term.
