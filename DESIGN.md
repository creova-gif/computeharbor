---
name: ComputeHarbor
description: Spot-GPU orchestration console and marketing surface — measured-economics, dark-first, nautical brand mark.
colors:
  basalt: "#131917"
  basalt-2: "#1C2623"
  bone: "#F2EEE3"
  surface: "#FBFAF5"
  fog: "#DDD9CB"
  fog-dark: "#2C3833"
  ink: "#1C2624"
  ink-muted: "#5A6663"
  patina: "#2E7D6B"
  patina-deep: "#1F5A4C"
  patina-text: "#4AAB8F"
  patina-bright: "#6FBFA9"
  copper: "#B26A3B"
  copper-text: "#D08A54"
  ochre: "#C08A28"
  rust: "#B0492F"
  rust-text: "#E07A5E"
  slate: "#4E7183"
  slate-text: "#6E93A8"
  text-hi: "#F2EEE3"
  text-mid: "#A8B4AE"
  text-low: "#8A9A93"
typography:
  display:
    fontFamily: "Space Grotesk, system-ui, sans-serif"
    fontSize: "56px"
    fontWeight: 700
    lineHeight: 1
    letterSpacing: "-0.02em"
  headline:
    fontFamily: "Space Grotesk, system-ui, sans-serif"
    fontSize: "34px"
    fontWeight: 600
  body:
    fontFamily: "Inter, system-ui, sans-serif"
    fontSize: "14px"
    fontWeight: 400
    lineHeight: 1.55
  label-mono:
    fontFamily: "JetBrains Mono, ui-monospace, monospace"
    fontSize: "11px"
    fontWeight: 500
    letterSpacing: "0.06em"
rounded:
  card: "8px"
  chip: "4px"
  pill: "9999px"
spacing:
  unit: "8px"
  section: "64px"
components:
  button-primary:
    backgroundColor: "{colors.patina}"
    textColor: "{colors.surface}"
    rounded: "{rounded.chip}"
    padding: "16px 28px"
  button-bone:
    backgroundColor: "{colors.bone}"
    textColor: "{colors.basalt}"
    rounded: "{rounded.chip}"
    padding: "10px 20px"
  button-primary-console:
    backgroundColor: "{colors.patina-bright}"
    textColor: "#0E1A16"
    rounded: "6px"
    padding: "8px 14px"
  card:
    backgroundColor: "{colors.basalt-2}"
    textColor: "{colors.text-hi}"
    rounded: "{rounded.card}"
    padding: "32px"
  status-pill:
    backgroundColor: "{colors.fog-dark}"
    textColor: "{colors.text-mid}"
    rounded: "{rounded.pill}"
    padding: "3px 10px"
---

# Design System: ComputeHarbor

## Overview

**Creative North Star: "The Harbor at Night"**

ComputeHarbor's surfaces are working instruments, not marketing theater.
Deep basalt fields carry bone-white text the way a night harbor carries
running lights: patina marks live/healthy signal, copper marks money,
ochre marks in-flight work, rust marks failure, slate marks queued or
migrating capacity. Every accent color doubles as a state color, so the
palette an operator learns on the marketing page is the same palette the
console uses during an incident.

The brand mark — a hull outline with a wake — is literal: jobs berth,
preempt, and re-berth. Visual language stays flat, hairline-bordered, and
monospace-annotated. There are no shadows, no gradients, no glassmorphism.
Depth comes from tonal steps (basalt → basalt-2 → fog-dark hairlines) and
from type contrast, never from elevation.

**Key Characteristics:**
- Dark-first basalt surfaces; bone (#F2EEE3) is the light-mode paper tone.
- One accent family (patina) for action/health; semantic hues reserved for state.
- JetBrains Mono for every label, metric, flag, and code path — the console reads like a log.
- Flat surfaces divided by 1px hairlines, not shadows.
- Radii are small and functional: 8px cards, 4–6px controls, pill status chips.

## Colors

Warm mineral palette: basalt night, bone paper, patina growth, copper coin.
Dark surfaces use `text-hi/mid/low`; light "paper" surfaces (report template)
swap to `ink/ink-muted`.

### Primary
- **Patina** (#2E7D6B): brand accent, healthy/running state, primary buttons on light surfaces. Use `patina-text` (#4AAB8F) when patina itself is text on dark — raw patina on basalt is only 3.6:1.
- **Patina-deep** (#1F5A4C): hover/pressed state, CTA band background.
- **Patina-bright** (#6FBFA9): console primary buttons and focus rings on dark.

### Secondary
- **Copper** (#B26A3B): money, savings, net-cost figures. Use `copper-text` (#D08A54) as text on dark.
- **Ochre** (#C08A28): checkpointing/in-flight state.

### Tertiary / State
- **Rust** (#B0492F): failure, preemption alerts. `rust-text` (#E07A5E) for text on dark.
- **Slate** (#4E7183): queued/migrating/running-adjacent state. `slate-text` (#6E93A8) for text on dark.

### Neutral
- **Basalt** (#131917): page background.
- **Basalt-2** (#1C2623): card/panel surface.
- **Fog-dark** (#2C3833): hairlines and borders.
- **Bone** (#F2EEE3): primary light surface and light-button fill.
- **Fog** (#DDD9CB): hover state on bone fills.
- **Text-hi/mid/low** (#F2EEE3 / #A8B4AE / #8A9A93): dark-surface text ramp; low is the floor for functional text.

### Named Rules
**The State-Is-Color Rule.** Every semantic hue maps to a job lifecycle state via `stateMap` in `docs/brand/tokens.json`. Never reuse a state color decoratively.

**The Text-Variant Rule.** Brand accents are fill colors, not text colors. When an accent renders as text on basalt/bone, use the `*-text` variant that holds 4.5:1 — never the raw swatch.

## Typography

**Display:** Space Grotesk (500–700) — technical grotesk, tight negative tracking on large sizes.
**Body:** Inter (400–600) — neutral workhorse for prose and UI labels.
**Mono:** JetBrains Mono (400–500) — all metrics, flags, code, timestamps, uppercase tracked labels.

### Hierarchy
- **Display** (Space Grotesk 700, clamp 3rem–88px, line-height 1, tracking -0.02em): hero headlines only.
- **Headline** (Space Grotesk 600, 22–44px): section and panel titles.
- **Title** (Space Grotesk 600, 18–20px): card titles, detail headers.
- **Body** (Inter 400, 13–15px, line-height 1.55): prose; floor is 12px for secondary text, 11px absolute minimum for functional labels.
- **Label/Mono** (JetBrains Mono, 11–13px, uppercase + 0.06–0.12em tracking for section labels): table headers, KPIs, breadcrumbs, flag names.

## Layout

- 8px spacing unit; section padding 64px on marketing pages, 28–40px gutters in the console.
- Marketing pages: single-column hero → stat strip → card row → ledger → CTA band → footer, all on a 64px inline grid.
- Console: fixed sidebar (nav) + fluid content grid; panels use a 2-column grid that collapses under 1100px.
- Breakpoints: marketing collapses at 900px; console sidebar stacks under 1100px.
- Density is high but disciplined: hairline-separated rows, no card-in-card nesting beyond one level.

## Elevation & Depth

**Flat by doctrine.** No `box-shadow` anywhere in the system. Depth is tonal layering: basalt page → basalt-2 panels → fog-dark hairlines. The report template's "paper" variant is the only light surface and stays equally flat.

**Shadow Vocabulary:** none — do not introduce shadows; use a hairline border or a tonal step instead.

## Shapes

- Cards/panels: 8px radius (`--ch-radius-card`, tokens.json `radius-card`).
- Buttons/inputs/chips: 4–6px radius; status pills fully rounded (9999px).
- Borders are always 1px `fog-dark`/`hairline`; accent bars are 3px left/top rules, never rounded side-tabs.
- Terminal chrome: 6px radius with three 10px traffic-light dots (rust/ochre/patina).

## Components

**Buttons** — square-shouldered, mono or semibold sans, uppercase tracking on console.
- *Primary (site):* patina fill, surface text, 16×28 padding; hover patina-deep.
- *Primary (console):* patina-bright fill, #0E1A16 text; hover #8FD9C8.
- *Bone:* bone fill, basalt text (used on dark nav); hover fog with basalt text — the hover must keep dark text.
- *Ghost:* 1px fog-dark border, text-hi; hover border text-mid.
- *Danger:* transparent, rust-tinted border and #E08A72 text.

**Status pills** — lifecycle state colors at ~10–11px mono, pill radius, used in job tables and fleet views.

**Cards** — basalt-2 fill, 1px fog-dark border, 8px radius, 32px padding; tag row (mono, state-colored) → title → body → optional footer link in patina-text.

**Tables** — hairline row separators, 11px uppercase mono headers in text-low, mono 12px cells; horizontal scroll wrapper on narrow widths.

**Terminals** — basalt-2 window with traffic-light bar; `$` prompt in patina-text, timestamps in text-low, output in text-hi.

**Navigation** — brand lockup (hull + wake mark) left, text-mid links right; active state is patina-text + weight, never an underline.

**Ledger** — border-only table with mono keys and display-size total row; total value in copper-text.

## Do's and Don'ts

### Do:
- **Do** use the `*-text` accent variants whenever an accent color renders as text (patina-text, copper-text, rust-text, slate-text).
- **Do** keep functional text at ≥11px and body copy at ≥12px; mono labels may track 0.06–0.12em.
- **Do** label evidence class (Lab/Pilot/Production) wherever a number is shown — it is a brand commitment.
- **Do** use hairline borders and tonal steps for separation; the system is flat.
- **Do** keep the console a single server-rendered HTML artifact — no build step, no external JS framework.

### Don't:
- **Don't** use raw patina/copper/rust/slate as text on dark or light surfaces — contrast fails below 4.5:1.
- **Don't** add `box-shadow`, gradients, glassmorphism, or rounded side-tab accent bars.
- **Don't** place a tiny tracked uppercase label directly above a heading (kicker-above-heading is banned).
- **Don't** introduce fonts beyond Space Grotesk / Inter / JetBrains Mono.
- **Don't** fabricate testimonials, benchmarks, or customer outcomes — evidence on hand is listed in PRODUCT.md.
