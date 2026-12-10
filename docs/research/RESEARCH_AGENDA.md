# Research Agenda — computeharbor

Research runs alongside engineering (directive §6). Each item: hypothesis,
method, baseline, where results land. Nothing here is claimed novel until
compared against prior art.

## Active / near-term

### R1 — Step-time modeling for ETA bounds
- **Status:** shipped (PR #94, #100). Lag-1 autocorrelation estimator +
  √n-scaled bound `n·mean + 1.645σ·√(n(1+ρ)/(1−ρ))`.
- **Open question:** does ρ estimated on heartbeat samples (not per-step
  series) bias the bound? Needs production-length runs to validate.
- **Method:** replay retained step-time series from real deployments;
  compare bound coverage vs actual completion times.

### R2 — Preemption prediction from node telemetry
- **Hypothesis:** GPU util drops, heartbeat gaps, and cloud metadata
  signals precede SIGTERM by seconds–minutes; a predictor could trigger
  proactive checkpointing.
- **Method:** collect preemption event timelines (already recorded in
  history events) + preceding telemetry window; measure lead time.
- **Baseline:** reactive SIGTERM flush (current).
- **Commercial angle:** fewer lost records per preemption = harder savings
  claim. Feeds MOAT-02.

### R3 — Profile decay granularity
- **Status:** cliff TTL via `?window=` (PR #98). Documented limitation:
  job-level activity, not per-sample decay.
- **Open question:** is exponential decay on step-time/preemption samples
  worth the storage cost? Needs >90d history to matter — blocked on
  deployments.

### R4 — Batch-inference dedup/ordering semantics
- **Hypothesis:** cursor-based resume can produce duplicate records if a
  flush races a preemption; exactly-once needs an idempotency key scheme.
- **Method:** chaos-test the inference runner the way trainer is tested;
  define record-level idempotency contract before customers rely on it.
- **Feeds:** MOAT-02 (batch segment of discovery wave).

## Deferred until customers exist

- Cross-customer opt-in benchmark corpus (privacy review required first)
- Per-workload step-time priors (training vs batch_inference have different
  step semantics — analytics currently pool them; flagged in ADR-015)
- Forecast calibration (predicted vs actual ETA error tracking)

## Prior art to respect

- Spot-instance checkpointing: standard practice (Karpenter,
  sky pilot, kube-batch) — our differentiation is *verified parity*, not
  the concept.
- Autocorrelation-aware ETA bounds: standard statistics; our contribution
  is applying retained per-job series correctly, not inventing the math.
- Cost-aware scheduling: bin-packing + spot pricing is well-trodden;
  measured-history ranking is the differentiated part.
