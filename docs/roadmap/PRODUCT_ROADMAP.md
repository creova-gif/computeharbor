# Product Roadmap — computeharbor

Current state: v0.2.7, all Paper design-kit concepts implemented, moat
loop closed end-to-end. Ordered by customer/discovery value.

## Now — discovery wave (human-blocked)

Deadline 2026-12-14: 20 conversations, ≥5 qualifying. Agent-side is done;
the list, sends, and calls are human work (`docs/discovery/`).

## Next engineering (post-wave or parallel-safe)

### P0 — Evidence hardening (unblocks outreach claims)
1. **Cloud-GPU chaos trial** — run EXP-001 methodology on a real spot
   instance (Lambda/Vast/RunPod), commit the artifact. Converts the
   flagship claim from Lab to Pilot evidence.
2. **Two-pool live placement test** — two real provider nodes in one
   deployment; verify cost-aware auto-assign end-to-end (MOAT-04 gap).

### P1 — Commercial plumbing (needed for first revenue)
3. **Fee as org contract field** — move `fee` from query param to org
   setting; groundwork for invoicing.
4. **Invoice/billing export** — per-org billing ledger → invoice-ready
   report (data exists; it's a reporting feature).
5. **First-customer onboarding path** — `make demo` → docs → first job
   in <30 min, formalized.

### P2 — Moat compounding (needs customers first)
6. ~~**R4 batch-inference chaos trial**~~ — done: OS-level SIGTERM resume
   trial asserts byte-identical output + exact index dedup
   (`tests/chaos/test_batch_inference_preemption.py`).
7. ~~**ETA calibration (R1)**~~ — instrument + Lab measurement done
   (`experiments/eta-calibration`, EXP-003): cumulative observed-rate
   estimator shipped; training medAPE ~63–68%, inference ~3–16% on dev
   machine. Production calibration still needs pilot telemetry.
8. ~~**Per-workload analytics split**~~ — done: `workload_breakdown` in
   `/v1/analytics/summary` + report panel (#113).

### P3 — Scale (only with demand)
9. Multi-tenant managed hosting (if managed tier sells)
10. Opt-in cross-customer benchmark corpus (privacy review first)
11. Preemption prediction (R2) — proactive checkpointing

## Explicitly NOT on the roadmap

- Marketplace/network features (no evidence of relevance — MOAT F)
- Model serving/inference APIs (we orchestrate training, not serve)
- Patent filings (deferred; see IP register)
