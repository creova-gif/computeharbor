# Proprietary IP Register — computeharbor

What is actually protectable, what is open, and where the boundary sits.
MIT license on the core repo — see `docs/legal/IP_AND_LICENSING.md` for
the full licensing picture.

## Copyrightable assets (in-repo, MIT-licensed but attributable)

| Asset | Location | Notes |
|---|---|---|
| Brand identity | `site/` brand kit, hull-and-wake mark, palette, typography | Copyrightable; trademark candidate ("ComputeHarbor", mark) — needs professional filing decision |
| Benchmark corpus | `docs/benchmark_results.json` + chaos methodology | The *numbers* are the asset; reproducibility is the moat |
| Docs/ADRs | `docs/adr/` | Architectural record; prior-art evidence |
| Console UI | `pkg/server/ui.go` | Copyrightable expression |

## Trade-secret candidates (do NOT open-source)

| Asset | Why | Status |
|---|---|---|
| Profiles schema aggregation internals | Cross-customer learning boundary — future moat | Not built yet; keep server-side |
| Chaos trial tuning parameters | Methodology that produces the verified numbers | In public repo today — acceptable: reproducibility IS the trust asset |
| Catalog price curation + dating | `pkg/cost` regional pricing with as-of dates | Public; low sensitivity |

## Potentially patentable (assess before filing — do not file pro se)

- Autocorrelation-aware ETA bounding applied to retained per-job step
  series (likely obvious — statistical prior art exists; low value)
- Cost-aware placement consuming org-scoped measured profiles
  (mechanism may be novel in combination; needs prior-art search)
- **Recommendation:** defer all patent spend until post-discovery; the
  defensibility comes from data + verification, not filings.

## Data assets

| Dataset | Owner | Rights |
|---|---|---|
| `job-history.jsonl` | The deploying org | Org-scoped, portable — see DATA_RIGHTS.md |
| `-profiles-file` output | The deploying org | Derived from their own telemetry |
| Committed benchmark JSON | Creova | Generated on dev hardware; safe to publish |
| GPU catalog prices | Public listings | Cite sources; no exclusive rights |

## Open-source obligations

- Core repo + worker: **MIT** — everything in-tree is freely usable;
  moat must come from data, verification, and commercial terms, not
  secrecy of this code.
- Third-party deps: standard OSS (check `go.mod`, `pyproject.toml` at
  release time; dependabot configured).

## Boundary decision (open-core)

Current posture: **fully open core, commercial layer not yet built**.
When monetization lands, the natural boundary is:

- **Open:** control plane, worker, console, chaos harness, benchmark corpus
- **Commercial (future):** managed multi-tenant hosting, cross-org
  benchmark aggregation (opt-in), SLA'd support, concierge migration
  (E2 deferred item)

Do not retroactively enclose anything already MIT-licensed.
