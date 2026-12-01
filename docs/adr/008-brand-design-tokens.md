# ADR-008: Brand design tokens and Berth Mark assets

- **Status:** Accepted
- **Owner:** Justin Mafie

## Context

The ComputeHarbor brand identity system was developed in the Paper file
"ComputeHarbor — Brand Identity System" (6 pages, 33 artboards). Product UIs,
marketing surfaces, and third-party contributions need a canonical,
version-controlled copy of the token set and the primary mark so colors and
the logo do not drift across surfaces.

## Decision

Check the brand primitives into the repo under `docs/brand/`:

- `tokens.json` — canonical token set (surfaces, text, brand accents, job-state
  colors mapped to `pkg/orchestrator/coordinator.go`, type ramp, layout).
- `tokens.css` — CSS custom properties, kept byte-equivalent to the JSON.
- `berth-mark.svg` / `berth-mark-favicon.svg` — the Berth Mark at full and
  sub-32px (node-dropped) variants.

Parity between the two token files is enforced by a deterministic unit test,
`worker/tests/test_brand_tokens.py`. The Paper file remains the design source
of truth; `docs/brand/` is the distributable export.

## Alternatives Considered

- A token build pipeline (Style Dictionary): rejected for now — the set is
  small and hand-maintained; a test guards parity instead of codegen.
- Storing tokens in `control-plane/` or `worker/`: rejected — brand assets are
  cross-cutting documentation artifacts, not service code.

## Consequences & Failure Modes

- Drift between Paper and repo copies is possible; mitigation: `tokens.json`
  records the canonical source file ID, and updates must flow Paper → repo,
  never the reverse.
- Adding a new job state in the coordinator without updating `stateMap` will
  fail the parity/coverage test — intentional coupling.
