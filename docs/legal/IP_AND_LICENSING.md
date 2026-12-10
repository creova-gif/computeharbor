# IP & Licensing — computeharbor

## License posture

- **Core repo (Go control plane, Python worker, docs, site): MIT**
  (`LICENSE`, `pyproject.toml`). Fully open — anyone can use, modify,
  sublicense.
- **Consequence:** code secrecy is NOT a moat. Defensibility comes from
  accumulated data, verified results, and commercial terms (see
  `docs/strategy/COMPETITIVE_MOATS.md`).

## What MIT means for us

- We cannot claim exclusive rights over the implementation.
- We CAN claim copyright on brand assets, docs, and the benchmark corpus
  (attribution required, not permission).
- Customers can self-host everything — the commercial layer must be
  something they can't trivially replicate (managed ops, corpus,
  support, outcomes).

## Trademark

- "ComputeHarbor" + hull-and-wake mark are unregistered as of 2026-12.
- **Action:** file a trademark application before public launch if the
  discovery wave produces traction — do this with counsel, not DIY.
- Domain/site already live at creova-gif.github.io/computeharbor.

## Data rights

See `docs/legal/DATA_RIGHTS.md` — job history and profiles are
org-scoped and portable by design.

## Third-party obligations

- Standard OSS deps only; dependabot configured; no copyleft deps in
  the critical path (verify at each release).
- GPU catalog prices are compiled from public listings — cite sources
  in `pkg/cost` comments; no exclusive rights, keep them dated.

## Open-core boundary (when monetization lands)

| Open (MIT, forever) | Commercial (future) |
|---|---|
| Control plane, worker, console | Managed multi-tenant hosting |
| Chaos harness + benchmark corpus | Opt-in cross-org profile corpus |
| Docs, OpenAPI, CLI | SLA support, SSO/audit, concierge migration |

Never retroactively enclose MIT-licensed code. New commercial features
must be additive (new services/endpoints), not license changes.

## Collaborative/IP hygiene

- Single-author repo today; if contributors appear, require CLA or
  explicit license grant before merge (add `CONTRIBUTING.md` section
  when first external PR arrives).
- Agent-generated code (Devin et al.) — current commits carry
  co-author trailers; IP assignment to Creova is assumed under the
  agent terms of service; verify once with counsel at first revenue.
