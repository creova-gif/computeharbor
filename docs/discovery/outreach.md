# Outreach script — discovery wave

Two asks, one per prospect. Savings audit is the CTA; the conversation is the fallback ask. Match `scoring.md` question text exactly.

## Primary ask — savings audit (value-first)

> Subject: free GPU spend estimate for <company>
>
> Hi <name> — I built ComputeHarbor, spot-GPU orchestration for LLM training
> with verified checkpoint recovery (15 real SIGTERMs, bit-for-bit parity,
> ~21ms median resume).
>
> I'll run a free savings estimate on your GPU workload — you send me roughly
> monthly GPU spend + GPU type + active hours (a bill export works too, but
> isn't required), and you get a number back within 24h. No strings, no demo
> pitch.
>
> The benchmark numbers are reproducible: https://creova-gif.github.io/computeharbor/
>
> Want me to run it?

## Fallback ask — the open question (if they decline the audit)

> No problem — one question while I have you: **how do you handle spot
> preemption on training runs?** (For batch shops: **how do you handle node
> loss mid-shard and duplicate outputs on resume?**)

## Day-4 follow-up (non-responders)

> Following up once — the estimate takes me ~10 min of compute on my side.
> Still happy to run it, or happy to just compare notes on preemption handling.

## On the call / in the exchange

1. De-biased open: "Walk me through your last costly GPU interruption and your current workflow."
2. Segment probe (exact scoring.md text):
   - Fine-tune: "How do you handle spot preemption on training runs?"
   - Batch-inference: "How do you handle node loss mid-shard and duplicate outputs on resume?"
3. Probe: current tooling, checkpoint sizes, deployment blockers, willingness to pay, next step.
4. Demo (if they engage): `make demo` — 15 SIGTERMs live, ~30s. Fallback if it fails: static benchmark table from the last verified run.
5. Log immediately in `docs/discovery/conversations.md` under the anonymized ID; keep real names/notes outside the repo.

## Never say

- "We're raising" / "investors love this" — this is a demand test, not a pitch.
- Guaranteed savings % — quotes are catalog-priced estimates with disclosed assumptions.
- Feature lists — lead with their workflow and their number.
