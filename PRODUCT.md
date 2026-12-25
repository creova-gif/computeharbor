# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Primary: small ML team leads and platform/SRE operators running
ComputeHarbor deployments — people who submit LoRA fine-tuning and
batch-inference jobs onto heterogeneous preemptible spot GPU pools and
need to trust what the fleet is doing and what it costs. Secondary:
prospective evaluators reading the honest-benchmarks/open-core story.

## Product Purpose

ComputeHarbor orchestrates LoRA fine-tuning and batch inference across
preemptible spot GPU pools with verified checkpoint/resume: when a
provider sends SIGTERM for spot eviction, workers flush adapter
matrices, optimizer state, and PRNG to Safetensors and resume elsewhere.
The `/ui` console is the operator surface: submit and manage jobs,
watch fleet health, forecasts, and per-org cost/billing.

Success means an operator can answer "is my job going to finish, on
which GPU, at what cost, and what happens if it's preempted" without
reading logs — and a team lead can produce an invoice-ready cost report
from the org's own retained history.

## Positioning

Measured-economics orchestration: every claim (ETA bounds, preemption
recovery, savings) is backed by a committed calibration harness and
labeled evidence class (Lab/Pilot/Production). Neighbors sell
scheduling; ComputeHarbor sells *verified* scheduling outcomes —
open-core, MIT, no hostage-taking (org export is a first-class API).

## Operating Context

- Self-hosted control plane (`computeharbor serve`) + Python worker
  daemons on GPU nodes; console at `GET /ui`, JSON API under `/v1/*`.
- Used during live job runs: submit → assign → heartbeat/telemetry →
  checkpoint → preemption/resume → billing/analytics review.
- Surfaces: Workloads, Fleet, Observability, Governance views; job
  detail with lease timeline, telemetry, forecast ETA; document-style
  printable cost/workload report; submit-job modal; cancel action.

## Capabilities and Constraints

- Jobs: training (LoRA) and batch_inference workloads, per-org
  scoping, max_preemptions budgets, org fee contracts, billing
  summary/invoice, org export.
- Analytics: per-job forecast ETA + calibrated upper bound, per-SKU
  capacity, interruption stats, per-workload breakdown, profiles.
- Constraints: single-binary Go server renders the console as one
  embedded HTML/JS page (no frontend build step); dark-first brand
  kit from `docs/brand/`; must stay readable as a printable report.

## Brand Commitments

- Name: ComputeHarbor; lockups in `docs/brand/computeharbor-lockup-*.svg`.
- Positioning language: "open tool — working open-source software,
  not a company" (README banner); honest evidence-class labeling is a
  brand value, not just policy.

## Evidence on Hand

- Live API + console against real job lifecycle (verified repeatedly).
- Calibration artifacts: `experiments/eta-calibration/results*.json`.
- Chaos trials: `tests/chaos/` (SIGTERM resume parity, batch-inference
  cursor dedup). No customer testimonials — do not fabricate.

## Product Principles

1. Numbers before adjectives — every metric shown is measured, and
   evidence class is visible.
2. Operate surfaces optimize for scanability during live incidents,
   not marketing flourish.
3. Portability is a feature: nothing in the UI should imply lock-in.
4. One page, no build step — the console must remain a single
   server-rendered artifact.

## Accessibility & Inclusion

No formal standard adopted; console should meet WCAG 2.2 AA basics
(contrast, keyboard reachability, readable at print sizes) as the de
facto bar for a technical operator tool.
