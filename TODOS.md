# TODOS

## Discovery

### Concierge migration offer — first 3 willing respondents

**What:** Offer up to 3 discovery-conversation participants a done-for-you spot migration: we run their fine-tune or batch workload on ComputeHarbor manually and hand them the savings report.

**Why:** The strongest demand evidence that exists — real workloads, real savings, possibly real revenue — and it teaches the spec per run. Services-first is the wedge.

**Context:** Deferred from the 2026-11-30 CEO review (E2). Not pre-committed because it needs takers first. Trigger: a conversation participant volunteers a real workload. When triggered, scope each engagement to a single workload, cap effort at ~2 days each, and reuse the existing stack (adapter-only checkpoints, fleet scoring, savings ledger). Log each engagement in docs/discovery/conversations.md.

**Effort:** L (human) / M (CC+gstack)
**Priority:** P1
**Depends on:** A discovery-conversation participant volunteering a real workload

### Extend pkg/cost GPU catalog beyond the 5-SKU hardcoded set

**What:** Extend `pkg/cost/calculator.go:62-127` (L4, A10G, A100-40/80, H100 only — `ErrUnknownGPU` otherwise) with the SKUs seed-stage GPU shops actually run: T4, L40/L40S, A10, V100, H200, RTX-class, and AMD equivalents, plus their spot/on-demand pricing.

**Why:** The E1 savings-audit report cannot price the first real bill naming a non-catalog GPU, breaking the 24h report SLA. The interim fallback (map to nearest catalog SKU + disclose) is a workaround, not a fix.

**Context:** Surfaced by the 2026-11-30 eng-review outside voice (calculator.go:62-127, 122-127, 154-178). Until this lands, T2's report spec uses the nearest-SKU fallback and is explicitly catalog-priced, not bill-derived.

**Effort:** M (human) / S (CC+gstack) — pricing research + catalog table
**Priority:** P2
**Depends on:** Pricing data per SKU/provider; the T2 report template must stay valid with the fallback until then

## Completed

### Publish worker to PyPI + container images to GHCR

**What:** `computeharbor-worker` on PyPI via trusted publishing (OIDC, `release.yml`, `pypi` environment) and both images to `ghcr.io/creova-gif/` on every `v*` tag.

**Why:** Distribution was source-only — no way for a prospect to `pip install` or `docker pull` without cloning.

**Done:** v0.2.4 released 2026-12-01 — PyPI trusted publisher registered, `computeharbor-worker 0.2.4` live (wheel + sdist), `computeharbor-control-plane`/`computeharbor-worker` images on GHCR, GitHub Release binaries. Skip-if-exists guard handles re-runs.
