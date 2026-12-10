# Defensibility Roadmap — computeharbor

Tracks each moat's path up the M0–M6 maturity scale. Mirrors
`docs/strategy/moat-register.yaml` — update both together.

## M3 → M4 transitions (need customers, not code)

| Moat | What M4 requires | First action |
|---|---|---|
| MOAT-01 flywheel | A customer deployment generating organic profiles | First managed/self-hosted customer |
| MOAT-02 recovery | A customer betting production runs on parity claim | Concierge migration (E2) or self-serve adoption |
| MOAT-03 billing | A real invoice at 12% of verified savings | Fee-as-contract + invoice export (P1) |
| MOAT-04 scheduling | Two real provider pools placing real jobs | Two-pool live test (P0) |
| MOAT-05 ledger | An org with >30d retained history | First long-lived deployment |
| MOAT-06 trust | Discovery wave conversion | Human sends/calls — deadline 12/14 |

## M4 → M5/M6 (compounding — post-revenue)

- Profiles corpus grows with every customer job → placement improves →
  savings grow → fee base grows (MOAT-01/04 flywheel)
- Org ledgers deepen → switching costs rise honestly (MOAT-05)
- Benchmark corpus grows with every verified run → trust compounds (MOAT-06)
- Opt-in cross-customer profiles (privacy-gated) → cold-start moat for
  new customers (MOAT-01 extension)

## Defensibility kill-criteria (revisit quarterly)

- If discovery wave fails: all moats freeze at M3 — pivot per
  GO_TO_MARKET.md contingency.
- If a competitor ships measured-placement first: accelerate customer
  acquisition; our counter is adoption speed + outcome pricing.
- If cloud providers bundle checkpoint-safe spot scheduling: double
  down on provider-agnostic placement + honest benchmarks.

## What we will NOT do for defensibility

- No artificial lock-in (data is portable — MOAT-05 by design)
- No fabricated benchmarks or savings claims
- No proprietary-enclosure of MIT code
- No network-effect features without demonstrated relevance
