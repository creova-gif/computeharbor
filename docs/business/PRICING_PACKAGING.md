# Pricing & Packaging — computeharbor

Status: **design, not yet productized**. The fee math exists in code;
there is no checkout, subscription, or invoice path. This document defines
the intended packaging so engineering can build toward it.

## Packaging hypothesis

| Tier | Price | Includes | Target |
|---|---|---|---|
| **Self-hosted OSS** | $0 | Everything in the MIT repo: control plane, worker, console, chaos harness | Evaluation, sovereignty-sensitive teams |
| **Managed** | 12% of verified savings (default `fee` param) | We host the control plane; customer runs workers on their chosen spot pools | Teams that want zero ops |
| **Enterprise** | Custom (likely lower % + platform fee) | SSO/SCIM, audit log export, SLA, dedicated support, private profiles corpus | >$50k/mo GPU spend |

## Design rules

- **Never charge for the control plane itself** — it's the adoption
  engine. Monetize the outcome.
- **Fee only on verified savings** — `net_savings_usd` from
  `/v1/billing/summary` using measured active seconds; never on gross
  spend or estimated savings.
- **Fee cap** — `fee` validated 0–0.5; product default 0.12. Enterprise
  discounts are contract terms, not code.
- **No per-seat pricing** — GPU spend is the value metric, seats are not.

## Metering (already exists)

- `/v1/billing/summary` returns `platform_fee_usd`, `net_savings_usd`,
  `net_savings_fraction`, `jobs_with_telemetry`, `observed_active_sec`.
- Per-job billing attribution exists in history records.
- `GET /v1/billing/invoice` exports an invoice-ready document: aggregate
  summary plus one cost line per job, optionally filtered by `period=YYYY-MM`.
- The fee fraction is a deployment contract: `serve -billing-fee-fraction`
  sets the default applied to billing summary, invoice, and cost ranking;
  `?fee=` remains a per-request override for what-if analysis.

## What's missing for commercialization

1. **Invoice/checkout path** — Stripe or manual invoicing for first
   customers (concierge: manual is fine for <5 customers). The invoice
   export now provides the line-item document a manual invoice needs.
2. ~~**Plan/entitlement field**~~ — done: `-billing-fee-fraction` is the
   org/deployment contract setting (per-request `?fee=` still allowed for
   estimation). Per-org contracts need an org registry first.
3. **Trial/onboarding** — `make demo` + docs get a prospect running in
   ~30 min; formalize as the trial.
4. **Cancellation/offboarding** — history JSONL is portable by design;
   document export path as a feature, not an afterthought.
