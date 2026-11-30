# Paid-signs scoring rubric

A conversation **qualifies** toward the kill/continue test iff BOTH are true:

1. **Spend ≥ $2k/month** on GPU compute (reported by the decision-maker, or revealed by their bill in a savings audit)
2. **Active hand-rolled preemption/checkpoint workaround** — babysat checkpoints, retry scripts, shard re-runs. A pure "we avoid spot" policy qualifies only if they state they'd adopt spot given reliable recovery. Fully managed solutions do not count.

**Corroborating signal (not required):** a preemption or node-loss incident in the last 30 days.

**Strong qualifier:** qualifying + a concrete next step agreed (pilot, technical deep-dive, workload handoff).

**Economics flag:** log actual spend; flag <$10k/mo as weak economics — at 60% savings × 10–15% fee, $2k/mo yields only $120–270/mo, too thin to fund a concierge migration. The spend distribution across the sample is itself an output, and it gates "strong continue" (see verdict).

**Not qualifying:** nice-to-have interest, spend below $2k/mo, no workaround, curiosity without decision authority.

## Interview flow

Open de-biased — "walk me through your last costly GPU interruption/failure and your current workflow" — then the segment probe:

- **Fine-tune shops:** "How do you handle spot preemption on training runs?"
- **Batch-inference / synthetic-data shops:** "How do you handle node loss mid-shard and duplicate outputs on resume?"

Probe further: current tooling (SkyPilot/K8s/Ray/managed?), checkpoint sizes, deployment blockers, willingness to pay, and whether they'd take a next step.
