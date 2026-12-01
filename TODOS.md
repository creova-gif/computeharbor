# TODOS

## Discovery

### Concierge migration offer — first 3 willing respondents

**What:** Offer up to 3 discovery-conversation participants a done-for-you spot migration: we run their fine-tune or batch workload on ComputeHarbor manually and hand them the savings report.

**Why:** The strongest demand evidence that exists — real workloads, real savings, possibly real revenue — and it teaches the spec per run. Services-first is the wedge.

**Context:** Deferred from the 2026-11-30 CEO review (E2). Not pre-committed because it needs takers first. Trigger: a conversation participant volunteers a real workload. When triggered, scope each engagement to a single workload, cap effort at ~2 days each, and reuse the existing stack (adapter-only checkpoints, fleet scoring, savings ledger). Log each engagement in docs/discovery/conversations.md.

**Effort:** L (human) / M (CC+gstack)
**Priority:** P1
**Depends on:** A discovery-conversation participant volunteering a real workload

## Completed

### Publish worker to PyPI + container images to GHCR

**What:** `computeharbor-worker` on PyPI via trusted publishing (OIDC, `release.yml`, `pypi` environment) and both images to `ghcr.io/creova-gif/` on every `v*` tag.

**Why:** Distribution was source-only — no way for a prospect to `pip install` or `docker pull` without cloning.

**Done:** v0.2.4 released 2026-12-01 — PyPI trusted publisher registered, `computeharbor-worker 0.2.4` live (wheel + sdist), `computeharbor-control-plane`/`computeharbor-worker` images on GHCR, GitHub Release binaries. Skip-if-exists guard handles re-runs.

### Extend pkg/cost GPU catalog beyond the 5-SKU hardcoded set

**What:** Added `nvidia-t4-16gb`, `nvidia-v100-16gb`, `nvidia-l40s-48gb`, `nvidia-h200-141gb` to `defaultCatalog` and `regionalFleetCatalog`; OpenAPI enum updated. A10 covered by existing A10G; RTX/consumer/AMD skipped (no meaningful spot-cloud presence — report template's nearest-SKU disclosure still applies).

**Done:** 2026-12-01 — prices from public AWS/GCP listings (g4dn/g6e/p3/p5e, T4/V100/a3-ultragpu), dated in CHANGELOG. All `go test ./...` green; T4 estimate verified via CLI.
