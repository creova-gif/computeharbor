# ComputeHarbor Brand Assets

Canonical brand tokens and the Berth Mark, exported from the design source of
truth: Paper file **"ComputeHarbor — Brand Identity System"**
(`01M8MC56VH7VM6DGNNF0PEGFE1`, team CREOVA).

## Files

| File | Purpose |
|---|---|
| `tokens.json` | Canonical token set: color, state colors, type, layout. |
| `tokens.css` | CSS custom properties, byte-equivalent to `tokens.json`. |
| `berth-mark.svg` | Primary mark: C-bracket wall + workload node + lane + copper checkpoint tick. |
| `berth-mark-favicon.svg` | Small-size variant: node removed below 32px; wall, lane, and tick carry the mark. |
| `render_mark.py` | Deterministic PNG renderer (Pillow) — regenerates every `*.png` in this directory from the canonical geometry. |
| `favicon-16/24/32/48.png` | Transparent favicon set; 16/24px use the node-dropped variant. |
| `apple-touch-icon-180.png`, `icon-64-dark.png`, `icon-512.png` | Tiled icon variants (basalt tile where noted). |

## Rules

- **State colors map 1:1 to the coordinator state machine**
  (`pkg/orchestrator/coordinator.go`): `QUEUED → RUNNING → CHECKPOINTING →
  MIGRATING → COMPLETED/FAILED`. Do not introduce additional state colors.
- **Copper (`#B26A3B`) is reserved** for committed-checkpoint cues — the tick in
  the mark, checkpoint-confirmed states. Do not use it as a generic accent.
- **Favicon variant** applies below 32px (node dropped); the full mark applies
  at 32px and above.
- **Claims discipline:** any copy shipped alongside these assets must carry
  the evidence class of the claim. "0.737 ms flush / 25.147 ms restore" is
  *measured, local, Apple Silicon* (median, n=5) — never present it as
  production GPU latency.
- Fonts: Space Grotesk (display), Inter (body), JetBrains Mono (code/data) —
  all open-licensed; load from Google Fonts or self-host.

Parity between `tokens.css` and `tokens.json` is enforced by
`worker/tests/test_brand_tokens.py`.
