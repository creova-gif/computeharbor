# Savings report template — E1 audit deliverable

Fill from prospect input, run the calculator, deliver within 24h. **Never commit a filled report or raw bill to this repo** — derived numbers only (AGENTS.md).

## Input

Prospect provides either:
- **Bill shape (expected case is actually the 3-field shape — bills are the bonus):** monthly GPU spend, dominant GPU type, rough monthly active GPU-hours. A raw CUR/GCP export is welcome but not required.
- **Fallback if bill is malformed:** ask for the 3 fields above; reject and re-ask if still missing.

## Run

```
make build
./bin/computeharbor -gpu <catalog-pool-id> -count <GPUs> -hours <monthly active GPU-hours> \
  -preemptions <expected/mo> -recovery-sec 21 -fee 0.15
```

- `recovery-sec 21` ≈ measured 20.9ms median recovery rounded up to a conservative per-preemption resume cost (verify current benchmark before quoting).
- `-fee 0.15` — the commercial fee is 15% of verified savings. The calculator's `MeetsTargetSavings` gate is hardcoded at 0.60 gross; at a 15% fee the net is ~51% — **do not quote MeetsTargetSavings verbatim; quote NetSavingsFraction and GrossSavingsFraction separately and disclose both.**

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
- On-demand cost:        $<OnDemandCostUSD>
- Raw spot cost:         $<RawSpotCostUSD>
- Gross savings:         $<GrossSavingsUSD>  (<GrossSavingsFraction>% of on-demand)
- Platform fee (15%):    $<PlatformFeeUSD>
- Net cost to you:       $<NetCustomerCostUSD>
- Net savings:           <NetSavingsFraction>%

## What this assumes
- Recovery/resume overhead ≈ 21s per preemption (measured benchmark: median
  20.9ms checkpoint restore; conservative allowance for reschedule+startup).
- 100% loss/adapter parity on resume (verified: 15-SIGTERM chaos benchmark,
  0 parity failures).
- Spot capacity availability at catalog rates.

## Next step
Reply with: (a) your real monthly bill total for validation, or (b) "show me"
and we'll walk the live demo (15 real SIGTERMs, ~30s).
```

## After delivery

Log in `docs/discovery/conversations.md` under the prospect's anonymized ID — bill-sender counts as a conversation iff they're a decision-maker; collect workaround/incident fields during the delivery exchange.
