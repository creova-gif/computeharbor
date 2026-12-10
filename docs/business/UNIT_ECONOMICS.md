# Unit Economics — computeharbor

Pre-revenue model. Numbers are structural estimates, not measured —
update when the first customer lands.

## Cost structure (per customer, self-hosted tier)

| Cost | Estimate | Notes |
|---|---|---|
| Control-plane hosting | ~$0 (customer's infra) | Self-hosted = their problem |
| Our support time | ~2–4 hrs/mo early | Dominant real cost at this stage |
| Payment processing | ~3% of fee | When billing exists |
| **COGS** | **near-zero** | We orchestrate; we don't serve models |

## Revenue per customer (managed tier, 12% fee)

Savings fraction depends on spot-vs-on-demand spread and workload
interruptibility. Catalog math (`pkg/cost`) suggests 50–70% gross savings
on spot-friendly workloads before preemption overhead.

| Monthly GPU spend | Est. savings (60%) | Net savings | Our fee (12%) |
|---|---|---|---|
| $2k | $1,200 | ~$1,080 | ~$130/mo |
| $5k | $3,000 | ~$2,700 | ~$325/mo |
| $20k | $12,000 | ~$10,800 | ~$1,300/mo |
| $100k | $60,000 | ~$54,000 | ~$6,500/mo |

(Estimates assume ~10% preemption-recovery overhead on savings; actuals
come from `/v1/billing/summary` on real workloads.)

## Break-even thinking

- Founder-time bound, not infra bound: at ~$300/mo average fee, ~30
  customers ≈ $9k MRR covers meaningful founder time.
- The discovery wave targets ≥$2k/mo spenders — the table's low end.
  The kill line (<5 qualifying) exists precisely because below that,
  unit economics don't work.

## What improves unit economics over time

- **MOAT-01 flywheel:** better placement → higher savings fraction →
  larger fee base per customer (and better retention).
- **Profiles corpus:** if opt-in cross-customer profiles ever exist,
  cold-start savings improve for every new customer.
- **Batch inference:** record-count billing maps cleanly to per-record
  fees — potentially better margin than wall-clock training.

## What kills unit economics

- Preemption-heavy workloads where recovery overhead eats savings —
  the billing math already nets this out honestly (PR #93 fix), which
  means *we* earn less too. Aligned incentives, but thin margins on
  hostile workloads. Discovery scoring flags this via the workaround
  question.
