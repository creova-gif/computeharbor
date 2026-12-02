# Savings report template — E1 audit deliverable

Fill from prospect input, run the calculator, deliver within 24h. **Never commit a filled report or raw bill to this repo** — derived numbers only (AGENTS.md).

## Input

Prospect provides either:
- **Bill shape (expected case is actually the 3-field shape — bills are the bonus):** monthly GPU spend, dominant GPU type, rough monthly active GPU-hours. A raw CUR/GCP export is welcome but not required.
- **Fallback if bill is malformed:** ask for the 3 fields above; reject and re-ask if still missing.

## Run

```
make build
./bin/computeharbor -gpu <catalog-pool-id> -count <GPUs per job> \
  -hours <per-GPU active hours/mo> -preemptions <expected during window> \
  -recovery-sec 2 -fee 0.15
```

Flag semantics (verified against `control-plane/cmd/computeharbor/main.go` + `pkg/cost/calculator.go`):

- `-hours` is **per-GPU** active hours — the calculator multiplies `hours × count`. If the prospect reports aggregate GPU-hours/month, **divide by `-count`** before passing it, or the estimate doubles.
- `-count` = GPUs per job. The audit ask is spend + GPU type + GPU-hours; if GPU count is unknown, ask once — do not guess silently. If they can't say, run `-count 1` and disclose "single-GPU assumption" in the report.
- `-preemptions` = expected preemptions during the modeled window (not per-GPU, not per-month unless hours is monthly).
- `-recovery-sec 2` = 2s conservative per-preemption allowance (checkpoint restore measured at ~20–30ms median in the SIGTERM benchmark; the extra covers reschedule + startup). Must be ≤30 — larger values error out.
- `-fee 0.15` — the commercial fee is 15% of **gross savings**. The calculator's `meets_target_savings` gate is hardcoded at 0.60 net; at a 15% fee the net is ~51% — **do not quote meets_target_savings verbatim; quote net_savings_fraction and gross_savings_fraction separately and disclose both.**

## GPU mapping (unknown-SKU fallback — REQUIRED)

`pkg/cost/calculator.go` prices only: `nvidia-l4-24gb`, `nvidia-a10g-24gb`, `nvidia-a100-40gb`, `nvidia-a100-80gb`, `nvidia-h100-80gb`.

| Prospect GPU | Map to | Disclosure line |
|---|---|---|
| T4 | nvidia-l4-24gb | "mapped to L4-class pricing" |
| L40 / L40S | nvidia-a100-40gb | "mapped to A100-40GB-class pricing (conservative)" |
| A10 | nvidia-a10g-24gb | "mapped to A10G pricing" |
| V100 | nvidia-a10g-24gb | "mapped to A10G pricing (older-gen conservative)" |
| H200 | nvidia-h100-80gb | "mapped to H100 pricing (conservative)" |
| RTX / consumer / AMD | closest catalog SKU by VRM | "mapped to <SKU> by VRAM class — indicative only" |

Every mapped report MUST carry: "GPU pricing mapped to <catalog SKU> — indicative estimate."

## Report body (fill-in)

```
# ComputeHarbor savings estimate — <Month Year>

Prepared for: <company> — <anonymized ID from list.md>
Price basis: ComputeHarbor catalog prices, dated <YYYY-MM-DD>. This is an
estimate from catalog pricing — NOT derived from your actual bill rates.
Your bill may reflect committed-use discounts, EDPs, or existing spot usage;
actual savings will differ.

## Your workload (as reported)
- GPU type: <type> → mapped to <catalog SKU>  [disclosure line above]
- GPUs: <count> | Monthly active GPU-hours: <hours> | Expected preemptions/mo: <n>

## Estimate (catalog-priced)
- On-demand cost:        $<on_demand_cost_usd>
- Raw spot cost:         $<raw_spot_cost_usd>
- Gross savings:         $<gross_savings_usd>  (<gross_savings_fraction × 100>% of on-demand)
- Platform fee (15%):    $<platform_fee_usd>
- Net cost to you:       $<net_customer_cost_usd>
- Net savings:           <net_savings_fraction × 100>%

(All `*Fraction` fields are 0–1 ratios — multiply by 100 before writing the %.)

## What this assumes
- Recovery/resume allowance ≈ 2s per preemption (measured benchmark: ~20–30ms
  median checkpoint restore; allowance covers reschedule + startup).
- 100% loss/adapter parity on resume (verified: 15-SIGTERM chaos benchmark,
  0 parity failures).
- Spot capacity availability at catalog rates.

## Next step
Reply with: (a) your real monthly bill total for validation, or (b) "show me"
and we'll walk the live demo (15 real SIGTERMs, ~30s).
```

## After delivery

Log in `docs/discovery/conversations.md` under the prospect's anonymized ID — bill-sender counts as a conversation iff they're a decision-maker; collect workaround/incident fields during the delivery exchange.
