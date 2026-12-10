# Evaluation Methodology — computeharbor

How we measure, so results are reproducible and honestly labeled.

## Evidence classes (use these labels everywhere)

| Label | Meaning |
|---|---|
| **Unit** | Deterministic test on synthetic fixtures |
| **Lab** | Real code path, dev/synthetic environment |
| **Pilot** | Real workload, limited production-like conditions |
| **Production** | Customer traffic at scale |

Current flagship benchmark (chaos parity) is **Lab** — say so.

## Chaos recovery protocol (EXP-001)

1. Baseline: train fixed LoRA workload to `target_steps`, record loss
   curve + adapter SHA-256.
2. Chaos: same workload, inject N real OS SIGTERMs at varied steps;
   worker flushes checkpoint, exits; supervisor restarts from cursor.
3. Compare: loss curve parity (tolerance 0) + adapter hash parity.
4. Measure: flush latency, SIGTERM→RUNNING recovery latency vs 30s SLA.
5. Artifact: `docs/benchmark_results.json` committed per verified run.

Reproduce: `make demo` (5 trials) or `make chaos` (pytest suite).

## Placement evaluation

- Unit: `TestAutoAssign*` — assert cheaper measured pool wins,
  unlabeled fleets unchanged, profile override flips decision.
- Live: register two labeled nodes, submit job, observe assignment.
- **Required before claims harden:** two real provider pools in one
  deployment (currently single-node only).

## Savings/billing evaluation

- Unit: aggregation correctness incl. sub-cent edge cases (PR #93).
- Live: `/v1/billing/summary` on a driven job; verify
  `net_savings_fraction` ∈ [0,1] and fee == fraction × net savings.
- **Pending:** invoice-path verification once billing exists.

## Statistics rules

- Report median + max for latencies; never mean-only.
- Report sample counts ("15 SIGTERMs") alongside percentages.
- ETA bounds: state the estimator (mean + 1.645σ autocorrelation-aware)
  and its assumptions; calibration vs actuals is open item R1.
- Never extrapolate Lab results to Production without saying so.

## Regression gates (CI)

- `go test -race ./...` — all packages
- `ruff check` + `mypy --strict` + `pytest` — worker incl. tests dir
- Chaos suite runs in `python-worker-and-chaos` CI job
