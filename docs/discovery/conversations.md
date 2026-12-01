# Discovery conversation log — wave ending 2026-12-14

One row per conversation. A "conversation" = a live call or substantive async exchange producing all logged fields. A savings-bill sender counts iff the sender is a decision-maker — for audit-only respondents, workaround/incident fields come from the report-delivery exchange.

**Hygiene:** anonymized IDs only (C01, C02…) — real names, employers, verbatim notes and any bill data live in a private system outside this repo (AGENTS.md: no PII/confidential fixtures). Log derived spend numbers only.

**Mid-wave checkpoint:** on day 7 (2026-12-07), tally conversations completed vs target and follow-ups sent. If below ~8 booked, the realistic route is the channel-failure verdict path — new cold names added on day 7 cannot convert to completed conversations in the remaining days. Salvage = push warm intros + tighten the savings-audit ask. If still <8 by day 11 (2026-12-11), mark the wave as *likely* channel failure and shift all effort to warm-intro conversion — this is an early warning, not the verdict; the formal verdict (including any last-minute completions) is still scored on 2026-12-14 per the rules below.

| # | Date | ID (private ref) | Segment (FT/BI) | Status quo workflow | GPU spend/mo | Workaround? | Incident <30d? | Workload fit | Next step agreed | Qualifies? | Notes ref |
|---|------|------------------|-----------------|---------------------|--------------|-------------|----------------|--------------|------------------|------------|-----------|

## Score

- Completed: __ | Qualifying: __ | Next steps agreed: __
- Fine-tune: __ qual/__ done | Batch-inference: __ qual/__ done | Spend <$10k/mo flagged: __ | Qualifiers ≥$10k/mo: __
- Verdict on 2026-12-14 — evaluate top-down, first match wins:
  - **channel failure**: <10 completed (regardless of qualifier count)
  - **strong continue**: ≥10 done AND ≥5 qual AND ≥1 next step AND ≥2 qualifiers at ≥$10k/mo spend
  - **weak continue**: ≥10 done AND ≥5 qual but fails any strong-continue condition → one 7-day cycle (to 2026-12-21) to convert
  - **change direction**: ≥10 done AND <5 qual
