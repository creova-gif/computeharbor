package server

import "net/http"

func (s *Server) handleUI(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(uiHTML))
}

const uiHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ComputeHarbor Console</title>
<meta name="description" content="ComputeHarbor control-plane console: workloads, worker fleet, observability, and governance.">
<link rel="preconnect" href="https://fonts.googleapis.com">
<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
<link href="https://fonts.googleapis.com/css2?family=Space+Grotesk:wght@500;600;700&family=Inter:wght@400;500;600&family=JetBrains+Mono:wght@400;500&display=swap" rel="stylesheet">
<style>
  :root {
    --bg: #131917;
    --bg-2: #1C2623;
    --hairline: #2C3833;
    --hairline-soft: rgba(242, 238, 227, 0.07);
    --text-hi: #F2EEE3;
    --text-mid: #A8B4AE;
    --text-low: #8A9A93;
    --patina: #2E7D6B;
    --patina-deep: #1F5A4C;
    --patina-bright: #6FBFA9;
    --copper: #B26A3B;
    --ochre: #C08A28;
    --rust: #B0492F;
    --slate: #4E7183;
    --font-display: "Space Grotesk", system-ui, sans-serif;
    --font-body: "Inter", system-ui, sans-serif;
    --font-mono: "JetBrains Mono", ui-monospace, SFMono-Regular, Menlo, monospace;
  }
  * { box-sizing: border-box; }
  .skip-link {
    position: absolute; left: -9999px; top: 0; z-index: 100;
    background: var(--patina); color: #0E1A16; padding: 8px 14px;
    border-radius: 6px; font-size: 0.875rem; font-weight: 600; text-decoration: none;
  }
  .skip-link:focus { position: fixed; left: 16px; top: 16px; }
  .sr-only {
    position: absolute; width: 1px; height: 1px; padding: 0; margin: -1px;
    overflow: hidden; clip: rect(0,0,0,0); white-space: nowrap; border: 0;
  }
  body {
    margin: 0; background: var(--bg); color: var(--text-hi);
    font-family: var(--font-body); font-size: 14px; line-height: 1.55;
    -webkit-font-smoothing: antialiased;
  }
  a:focus-visible, button:focus-visible, input:focus-visible,
  select:focus-visible, [tabindex]:focus-visible {
    outline: 2px solid var(--patina-bright); outline-offset: 2px;
  }

  /* ---------- App shell ---------- */
  .shell { display: flex; min-height: 100vh; }

  .sidebar {
    width: 64px; flex-shrink: 0; background: var(--bg);
    border-right: 1px solid var(--hairline);
    display: flex; flex-direction: column; align-items: center;
    padding: 20px 0; gap: 24px; position: sticky; top: 0; height: 100vh;
  }
  .brand-mark { display: flex; flex-direction: column; align-items: center; gap: 0; }
  .brand-mark .hull {
    width: 22px; height: 16px; box-sizing: border-box;
    border: 4px solid var(--patina);
    border-bottom-width: 4px;
    display: flex; justify-content: flex-end; align-items: flex-start;
  }
  .brand-mark .hull i { width: 7px; height: 7px; background: var(--patina); display: block; margin: 1px 1px 0 0; }
  .brand-mark .wake { display: flex; align-items: center; gap: 4px; margin-top: 2px; }
  .brand-mark .wake b { display: block; height: 4px; background: var(--patina); }
  .brand-mark .wake b:nth-child(1) { width: 9px; }
  .brand-mark .wake b:nth-child(2) { width: 4px; background: var(--copper); }
  .nav { display: flex; flex-direction: column; gap: 8px; }
  .nav-btn {
    width: 36px; height: 36px; border-radius: 6px; border: none;
    background: transparent; color: var(--text-low); cursor: pointer;
    display: flex; align-items: center; justify-content: center;
    position: relative;
  }
  .nav-btn:hover { color: var(--text-hi); background: rgba(242,238,227,0.05); }
  .nav-btn.active { color: var(--patina-bright); background: var(--bg-2); }
  .nav-btn.active::before {
    content: ""; position: absolute; left: -14px; top: 8px; bottom: 8px;
    width: 3px; background: var(--patina); border-radius: 0 2px 2px 0;
  }
  .nav-btn svg { width: 18px; height: 18px; }
  .sidebar .spacer { flex: 1; }
  .health-dot {
    width: 8px; height: 8px; border-radius: 50%;
    background: var(--text-low); margin-bottom: 8px;
  }
  .health-dot.ok { background: var(--patina); }
  .health-dot.err { background: var(--rust); }

  .main-col { flex: 1; min-width: 0; display: flex; flex-direction: column; }

  .topbar {
    display: flex; align-items: center; justify-content: space-between;
    gap: 20px; padding: 20px 32px;
    border-bottom: 1px solid var(--hairline); flex-wrap: wrap;
  }
  .topbar h1 {
    font-family: var(--font-display); font-size: 19px; font-weight: 600;
    color: var(--text-hi); margin: 0; letter-spacing: -0.01em;
  }
  .topbar-right { display: flex; align-items: center; gap: 20px; flex-wrap: wrap; }
  .org-label {
    font-family: var(--font-mono); font-size: 12px; color: var(--text-low);
    letter-spacing: 0.04em;
  }
  .org-label b { color: var(--text-mid); font-weight: 500; }
  .controls { display: flex; flex-wrap: wrap; align-items: center; gap: 10px; }
  .field { display: inline-flex; align-items: center; gap: 6px; }
  label.flabel {
    font-size: 11px; color: var(--text-low); font-weight: 500;
    font-family: var(--font-mono); letter-spacing: 0.04em;
  }
  input[type="text"], input[type="password"], input[type="number"], select {
    background: var(--bg-2); color: var(--text-hi);
    border: 1px solid var(--hairline); border-radius: 6px;
    padding: 7px 11px; font-size: 0.82rem; font-family: var(--font-mono);
    min-width: 130px;
  }
  input::placeholder { color: var(--text-low); }
  button.btn {
    background: var(--patina); color: #0E1A16; border: none;
    border-radius: 6px; padding: 8px 14px; font-size: 0.78rem;
    font-weight: 600; font-family: var(--font-mono); letter-spacing: 0.04em;
    cursor: pointer; text-transform: uppercase;
  }
  button.btn:hover { background: var(--patina-bright); }
  button.btn.ghost {
    background: transparent; color: var(--text-mid);
    border: 1px solid var(--hairline);
  }
  button.btn.ghost:hover { color: var(--text-hi); border-color: var(--text-low); }
  button.btn.danger { background: transparent; color: #E08A72; border: 1px solid rgba(176,73,47,0.55); }
  button.btn:disabled { opacity: 0.6; cursor: wait; }
  button.btn-sm { padding: 5px 10px; font-size: 0.7rem; }

  .content { padding: 24px 32px 48px; max-width: 1360px; width: 100%; }

  .auth-banner {
    display: none; background: rgba(176,73,47,0.14);
    border: 1px solid rgba(176,73,47,0.55); color: #F0C4B4;
    border-radius: 8px; padding: 10px 14px; margin-bottom: 18px;
    font-size: 13px; font-weight: 500;
  }
  .auth-banner.visible { display: block; }
  .view[hidden] { display: none; }

  /* ---------- KPI stat cards (design: big display number + mono label) ---------- */
  .kpi-row {
    display: grid; grid-template-columns: repeat(auto-fit, minmax(230px, 1fr));
    gap: 20px; margin-bottom: 20px;
  }
  .kpi {
    border-bottom: 1px solid var(--hairline); padding-bottom: 16px;
  }
  .kpi .lbl {
    font-family: var(--font-mono); font-size: 11px; letter-spacing: 2px;
    color: var(--text-low); text-transform: uppercase;
  }
  .kpi .val {
    font-family: var(--font-display); font-size: 36px; font-weight: 700;
    line-height: 44px; margin-top: 8px; color: var(--text-hi);
    font-variant-numeric: tabular-nums;
  }
  .kpi .val.patina { color: var(--patina); }
  .kpi .val.copper { color: var(--copper); }
  .kpi .val.ochre { color: var(--ochre); }
  .kpi .sub2 { font-family: var(--font-mono); font-size: 11px; color: var(--text-low); margin-top: 4px; }

  .split { display: grid; grid-template-columns: 1.6fr 1fr; gap: 20px; margin-bottom: 20px; }
  .split-even { display: grid; grid-template-columns: 1fr 1fr; gap: 20px; margin-bottom: 20px; }
  .span-2 { grid-column: 1 / -1; }

  .panel {
    background: var(--bg-2); border: 1px solid var(--hairline);
    border-radius: 8px; overflow: hidden; margin-bottom: 20px;
  }
  .panel-header {
    display: flex; justify-content: space-between; align-items: center;
    gap: 12px; padding: 13px 18px; border-bottom: 1px solid var(--hairline);
  }
  .panel-title { font-size: 13px; font-weight: 600; margin: 0; color: var(--text-hi); }
  .panel-meta { font-size: 10px; color: var(--text-low); font-family: var(--font-mono); }
  .panel-foot {
    border-top: 1px solid var(--hairline); padding: 10px 18px;
    font-size: 11px; color: var(--text-low);
  }

  .table-wrap { overflow-x: auto; }
  table { width: 100%; border-collapse: collapse; font-size: 12px; }
  th, td { padding: 10px 18px; text-align: left; border-bottom: 1px solid var(--hairline-soft); white-space: nowrap; }
  th {
    color: var(--text-low); font-weight: 500; font-size: 10px;
    font-family: var(--font-mono); letter-spacing: 0.08em;
    text-transform: uppercase; background: rgba(19,25,23,0.5);
  }
  tr:last-child td { border-bottom: none; }
  td { font-family: var(--font-mono); font-size: 12px; color: var(--text-mid); }
  td.hi { color: var(--text-hi); }
  td.dim { color: var(--text-low); }
  td.body { font-family: var(--font-body); }
  .num { text-align: right; font-variant-numeric: tabular-nums; }
  tr.job-row { cursor: pointer; }
  tr.job-row:hover td { background: rgba(242,238,227,0.04); }

  .status-pill {
    display: inline-block; padding: 3px 8px; border-radius: 3px;
    font-size: 10.5px; font-weight: 600; font-family: var(--font-mono);
    letter-spacing: 0.02em; background: rgba(242,238,227,0.06); color: var(--text-mid);
  }
  .status-running, .status-completed, .pill-ok { background: rgba(46,125,107,0.22); color: var(--patina-bright); }
  .status-migrating, .status-preempted, .status-pending, .status-checkpointing, .pill-warn { background: rgba(192,138,40,0.18); color: var(--ochre); }
  .status-queued { background: rgba(78,113,131,0.22); color: #9CC3D4; }
  .status-failed, .status-cancelled, .pill-err { background: rgba(176,73,47,0.22); color: #E08A72; }

  .kv-rows { display: flex; flex-direction: column; gap: 8px; padding: 14px 18px; }
  .kv-row { display: flex; justify-content: space-between; align-items: baseline; gap: 10px; }
  .kv-row .k { font-family: var(--font-mono); font-size: 11px; color: var(--text-mid); }
  .kv-row .v { font-family: var(--font-mono); font-size: 10px; }
  .v.ok { color: var(--patina-bright); }
  .v.warn { color: var(--ochre); }
  .v.err { color: #E08A72; }
  .v.info { color: #9CC3D4; }
  .v.dim { color: var(--text-low); }

  .bars { display: flex; align-items: flex-end; gap: 6px; padding: 18px; min-height: 120px; }
  .bar { flex: 1 1 0; border-radius: 2px; min-height: 4px; }
  .bar.b2xx { background: var(--patina); }
  .bar.b3xx { background: var(--slate); }
  .bar.b4xx { background: var(--ochre); }
  .bar.b5xx { background: var(--rust); }
  .bar-legend { display: flex; gap: 14px; flex-wrap: wrap; padding: 0 18px 12px; font-family: var(--font-mono); font-size: 10px; color: var(--text-low); }
  .bar-legend i { display: inline-block; width: 8px; height: 8px; border-radius: 2px; margin-right: 5px; vertical-align: -1px; }

  .ledger { border: 1px solid var(--hairline); border-radius: 8px; overflow: hidden; }
  .ledger-row { display: flex; padding: 14px 20px; }
  .ledger-row + .ledger-row { border-top: 1px solid var(--hairline-soft); }
  .ledger-row .k { flex: 1; font-family: var(--font-mono); font-size: 11px; letter-spacing: 0.06em; color: var(--text-low); text-transform: uppercase; }
  .ledger-row .v { font-family: var(--font-mono); font-size: 13px; color: var(--text-mid); }
  .ledger-row.total { background: rgba(46,125,107,0.08); }
  .ledger-row.total .k { color: var(--patina-bright); }
  .ledger-row.total .v { font-family: var(--font-display); font-size: 19px; font-weight: 600; color: var(--copper); }

  .place-list { display: flex; flex-direction: column; gap: 10px; padding: 16px 18px; }
  .place-card {
    display: flex; align-items: center; justify-content: space-between;
    gap: 14px; border: 1px solid var(--hairline); border-radius: 6px;
    padding: 12px 14px;
  }
  .place-card.top { border-color: var(--patina); background: rgba(46,125,107,0.10); }
  .place-card .p-name { font-family: var(--font-mono); font-size: 12px; font-weight: 500; color: var(--text-hi); }
  .place-card .p-sub { font-family: var(--font-body); font-size: 11px; color: var(--text-low); margin-top: 2px; }
  .place-card .p-price { font-family: var(--font-mono); font-size: 13px; font-weight: 500; color: var(--text-hi); white-space: nowrap; }
  .place-card.top .p-price { color: var(--patina-bright); font-weight: 600; }

  .note-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; margin-bottom: 20px; }
  .note-card { background: var(--bg-2); border: 1px solid var(--hairline); border-radius: 8px; padding: 14px 16px; }
  .note-card h3 { font-size: 12px; font-weight: 600; color: var(--text-hi); margin: 0 0 6px; }
  .note-card p { font-size: 11.5px; color: var(--text-mid); margin: 0; line-height: 1.5; }

  pre.metrics {
    margin: 0; padding: 16px 18px; background: rgba(19,25,23,0.6);
    color: var(--text-mid); font-family: var(--font-mono); font-size: 11px;
    line-height: 1.5; overflow-x: auto; max-height: 340px;
  }
  .empty { padding: 18px; color: var(--text-low); font-size: 12px; }
  .empty.error-text { color: #E08A72; }
  .badge {
    display: inline-flex; align-items: center; gap: 6px; padding: 4px 10px;
    border-radius: 9999px; font-size: 0.72rem; font-weight: 600;
    font-family: var(--font-mono); background: var(--bg-2);
    border: 1px solid var(--hairline); color: var(--text-mid);
  }
  .badge.ok { color: var(--patina-bright); border-color: rgba(46,125,107,0.55); }
  .badge.err { color: #E08A72; border-color: rgba(176,73,47,0.6); }

  /* Job detail */
  .detail-head { display: flex; align-items: center; gap: 14px; margin-bottom: 20px; flex-wrap: wrap; }
  .detail-head h2 { font-family: var(--font-display); font-size: 22px; font-weight: 600; margin: 0; }
  .detail-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 20px; }
  .timeline { display: flex; align-items: stretch; gap: 0; padding: 18px; overflow-x: auto; }
  .tl-node { flex: 1; min-width: 120px; position: relative; padding-top: 18px; }
  .tl-node::before {
    content: ""; position: absolute; top: 4px; left: 0; right: 0; height: 2px;
    background: var(--hairline);
  }
  .tl-node::after {
    content: ""; position: absolute; top: 0; left: 0; width: 10px; height: 10px;
    border-radius: 50%; background: var(--hairline); border: 2px solid var(--bg);
  }
  .tl-node.done::before { background: var(--patina); }
  .tl-node.done::after { background: var(--patina); }
  .tl-node.now::after { background: var(--ochre); }
  .tl-node.warn::before { background: var(--ochre); }
  .tl-node.warn::after { background: var(--ochre); }
  .tl-node.bad::before { background: var(--rust); }
  .tl-node.bad::after { background: var(--rust); }
  .tl-node .t { font-family: var(--font-mono); font-size: 10px; color: var(--text-low); margin-top: 8px; }
  .tl-node .d { font-family: var(--font-mono); font-size: 11px; color: var(--text-mid); margin-top: 2px; }

  /* Report */
  .report-head { display: flex; align-items: flex-start; justify-content: space-between; gap: 16px; margin-bottom: 18px; flex-wrap: wrap; }
  .report-title { font-family: var(--font-display); font-size: 22px; font-weight: 600; }
  .report-sub { font-family: var(--font-mono); font-size: 11px; color: var(--text-low); margin-top: 4px; }
  .report-controls { display: flex; align-items: center; gap: 12px; }
  .report-window { display: flex; align-items: center; gap: 8px; font-family: var(--font-mono); font-size: 11px; color: var(--text-mid); }
  .report-window select {
    background: var(--bg-2); color: var(--text-hi); border: 1px solid var(--hairline);
    border-radius: 6px; padding: 4px 8px; font-family: var(--font-mono); font-size: 11px;
  }

  @media print {
    .sidebar, .controls, .footer, .report-controls { display: none !important; }
    .topbar-right { display: none !important; }
    .shell { display: block; }
    .content { padding: 0; max-width: none; }
    .panel { break-inside: avoid; }
    body { background: #fff; }
  }

  /* Submit modal */
  .modal-backdrop {
    display: none; position: fixed; inset: 0; background: rgba(10,14,13,0.7);
    z-index: 50; align-items: center; justify-content: center; padding: 20px;
  }
  .modal-backdrop.open { display: flex; }
  .modal {
    background: var(--bg-2); border: 1px solid var(--hairline);
    border-radius: 10px; width: 560px; max-width: 100%; max-height: 90vh;
    overflow-y: auto; padding: 24px;
  }
  .modal h2 { font-family: var(--font-display); font-size: 18px; font-weight: 600; margin: 0 0 4px; }
  .modal .sub { font-size: 12px; color: var(--text-low); margin-bottom: 18px; }
  .form-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 14px; }
  .form-grid .full { grid-column: 1 / -1; }
  .form-grid label { display: block; font-family: var(--font-mono); font-size: 10px; letter-spacing: 0.08em; color: var(--text-low); text-transform: uppercase; margin-bottom: 5px; }
  .form-grid input, .form-grid select { width: 100%; min-width: 0; }
  .modal-actions { display: flex; justify-content: flex-end; gap: 10px; margin-top: 20px; }
  .form-msg { font-size: 12px; font-family: var(--font-mono); margin-top: 10px; min-height: 16px; }
  .form-msg.err { color: #E08A72; }
  .form-msg.ok { color: var(--patina-bright); }
  .wl-badge {
    display: inline-block; margin-left: 8px; padding: 1px 7px;
    font-family: var(--font-mono); font-size: 9px; letter-spacing: 0.06em;
    color: var(--ochre); border: 1px solid rgba(192,138,40,0.4); border-radius: 8px;
    vertical-align: 1px; text-transform: uppercase;
  }

  .footer {
    margin-top: 28px; padding-top: 16px; border-top: 1px solid var(--hairline);
    color: var(--text-low); font-size: 11px; display: flex; flex-wrap: wrap;
    justify-content: space-between; gap: 8px; font-family: var(--font-mono);
  }

  @media (max-width: 1100px) {
    .split, .split-even, .detail-grid { grid-template-columns: 1fr; }
    .sidebar { width: 56px; }
    .content, .topbar { padding-left: 18px; padding-right: 18px; }
  }
  @media (max-width: 720px) {
    .shell { flex-direction: column; }
    .sidebar { width: 100%; height: auto; flex-direction: row; padding: 10px 14px; gap: 12px; position: static; border-right: none; border-bottom: 1px solid var(--hairline); }
    .nav { flex-direction: row; }
    .sidebar .spacer { display: none; }
    .health-dot { display: none; }
    .topbar { flex-direction: column; align-items: stretch; }
    .controls { flex-direction: column; align-items: stretch; }
    .field { flex-direction: column; align-items: stretch; }
    input, select, button.btn { width: 100%; }
    .kpi .val { font-size: 28px; line-height: 34px; }
  }
</style>
</head>
<body>
<a class="skip-link" href="#main-content">Skip to main content</a>

<div class="shell">
  <aside class="sidebar" aria-label="Console navigation">
    <a class="brand-mark" href="/ui" aria-label="ComputeHarbor console home">
      <span class="hull"><i></i></span>
      <span class="wake"><b></b><b></b></span>
    </a>
    <nav class="nav" role="navigation" aria-label="Views">
      <button class="nav-btn active" id="nav-workloads" type="button" data-view="workloads" title="Workloads" aria-label="Workloads">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="8" height="8" rx="1"/><rect x="13" y="3" width="8" height="8" rx="1"/><rect x="3" y="13" width="8" height="8" rx="1"/><rect x="13" y="13" width="8" height="8" rx="1"/></svg>
      </button>
      <button class="nav-btn" id="nav-fleet" type="button" data-view="fleet" title="Fleet" aria-label="Fleet">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="7" rx="1"/><rect x="3" y="13" width="18" height="7" rx="1"/><circle cx="7" cy="7.5" r="0.8" fill="currentColor"/><circle cx="7" cy="16.5" r="0.8" fill="currentColor"/></svg>
      </button>
      <button class="nav-btn" id="nav-ops" type="button" data-view="ops" title="Observability" aria-label="Observability">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M2 12h4l3-8 4 16 3-8h6"/></svg>
      </button>
      <button class="nav-btn" id="nav-gov" type="button" data-view="gov" title="Governance" aria-label="Governance">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="8" cy="15" r="4"/><path d="M10.9 12.1L21 2m-4 2l3 3"/></svg>
      </button>
      <button class="nav-btn" id="nav-report" type="button" data-view="report" title="Report" aria-label="Report">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><path d="M14 2v6h6M9 13h6M9 17h6"/></svg>
      </button>
    </nav>
    <div class="spacer"></div>
    <span id="health-dot" class="health-dot" title="Control plane health"></span>
  </aside>

  <div class="main-col">
    <header class="topbar">
      <h1 id="view-title">Workloads</h1>
      <div class="topbar-right">
        <span class="org-label">ORG: <b id="org-label">org-demo</b></span>
        <button id="submit-job-btn" class="btn" type="button">+ Submit Job</button>
      </div>
    </header>

    <div class="content">
      <main id="main-content" tabindex="-1">
        <div class="controls" role="search" aria-label="Console filters and authentication" style="margin-bottom:16px;">
          <span id="health-badge" class="badge" role="status" aria-live="polite">Checking...</span>
          <div class="field">
            <label class="flabel" for="orgInput">X-Org-ID</label>
            <input id="orgInput" type="text" value="org-demo" autocomplete="off">
          </div>
          <div class="field">
            <label class="flabel" for="apiKeyInput">API Key</label>
            <input id="apiKeyInput" type="password" placeholder="Optional Bearer API key" autocomplete="off">
          </div>
          <button id="refresh-btn" class="btn ghost" type="button">Refresh</button>
        </div>
        <div id="auth-error-banner" class="auth-banner" role="alert" aria-live="polite">API key required or invalid</div>

        <!-- ============ WORKLOADS ============ -->
        <section id="view-workloads" class="view" aria-label="Workloads">
          <div class="kpi-row" aria-live="polite">
            <div class="kpi"><div class="lbl">Active Jobs</div><div id="kpi-active" class="val">--</div><div id="kpi-active-sub" class="sub2">queued + running</div></div>
            <div class="kpi"><div class="lbl">GPUs Leased</div><div id="kpi-gpus" class="val">--</div><div id="kpi-gpus-sub" class="sub2">assigned units</div></div>
            <div class="kpi"><div class="lbl">Preemptions Ridden</div><div id="kpi-preempt" class="val patina">--</div><div id="kpi-preempt-sub" class="sub2">recovered</div></div>
            <div class="kpi"><div class="lbl">Est. Savings 30d</div><div id="kpi-savings" class="val copper">--</div><div id="kpi-savings-sub" class="sub2">net of fee</div></div>
          </div>

          <div class="split">
            <section class="panel" aria-labelledby="leases-heading">
              <div class="panel-header">
                <h2 id="leases-heading" class="panel-title">Job Leases</h2>
                <span class="panel-meta">/v1/jobs · click a row for detail</span>
              </div>
              <div id="jobs-body" class="table-wrap" aria-live="polite">
                <table aria-label="Job leases">
                  <thead><tr>
                    <th scope="col">Job</th><th scope="col">Status</th>
                    <th scope="col">GPU</th><th scope="col">Worker</th>
                    <th scope="col" class="num">Progress</th>
                    <th scope="col" class="num">ETA</th>
                    <th scope="col">Updated</th>
                  </tr></thead>
                  <tbody><tr><td colspan="7" class="empty">Loading jobs...</td></tr></tbody>
                </table>
              </div>
            </section>

            <section class="panel" aria-labelledby="forecast-heading">
              <div class="panel-header">
                <h2 id="forecast-heading" class="panel-title">Queue &amp; Forecast</h2>
                <span class="panel-meta">/v1/analytics/forecast</span>
              </div>
              <div id="forecast-body" class="kv-rows" aria-live="polite">
                <div class="empty">Loading forecast...</div>
              </div>
              <div class="panel-foot">ETA from measured step times where available; capacity = free GPU units on live nodes.</div>
            </section>
          </div>
        </section>

        <!-- ============ FLEET ============ -->
        <section id="view-fleet" class="view" hidden aria-label="Fleet">
          <div class="kpi-row" aria-live="polite">
            <div class="kpi"><div class="lbl">Fleet Nodes</div><div id="fleet-kpi-nodes" class="val">--</div><div id="fleet-kpi-nodes-sub" class="sub2">registered</div></div>
            <div class="kpi"><div class="lbl">Free GPU Units</div><div id="fleet-kpi-free" class="val">--</div><div id="fleet-kpi-free-sub" class="sub2">across SKUs</div></div>
            <div class="kpi"><div class="lbl">Top Spot Pool</div><div id="fleet-kpi-top" class="val" style="font-size:22px;line-height:28px;">--</div><div id="fleet-kpi-top-sub" class="sub2">min_vram 24</div></div>
          </div>

          <section class="panel" aria-labelledby="nodes-heading">
            <div class="panel-header">
              <h2 id="nodes-heading" class="panel-title">Worker Nodes</h2>
              <span class="panel-meta">/v1/nodes · 90s heartbeat TTL</span>
            </div>
            <div id="nodes-body" class="table-wrap" aria-live="polite">
              <table aria-label="Worker nodes">
                <thead><tr>
                  <th scope="col">Node</th><th scope="col">Org</th><th scope="col">Pool</th>
                  <th scope="col">GPUs</th><th scope="col" class="num">Free</th>
                  <th scope="col" class="num">Active Jobs</th><th scope="col">Last Seen</th><th scope="col">State</th>
                </tr></thead>
                <tbody><tr><td colspan="8" class="empty">Loading nodes...</td></tr></tbody>
              </table>
            </div>
          </section>

          <div class="split-even">
            <section class="panel" aria-labelledby="fleetrank-heading">
              <div class="panel-header">
                <h2 id="fleetrank-heading" class="panel-title">Spot Fleet Rankings</h2>
                <span class="panel-meta">/v1/fleet/rank?min_vram=24</span>
              </div>
              <div id="fleet-body" class="table-wrap" aria-live="polite">
                <table aria-label="Spot fleet rankings">
                  <thead><tr>
                    <th scope="col">GPU</th><th scope="col">Provider</th><th scope="col">Region</th>
                    <th scope="col" class="num">Spot/hr</th><th scope="col" class="num">Effective/hr</th>
                    <th scope="col" class="num">Net Savings</th><th scope="col" class="num">Score</th>
                  </tr></thead>
                  <tbody><tr><td colspan="7" class="empty">Loading fleet rankings...</td></tr></tbody>
                </table>
              </div>
            </section>

            <section class="panel" aria-labelledby="placement-heading">
              <div class="panel-header">
                <h2 id="placement-heading" class="panel-title">Placement ranking</h2>
                <span class="panel-meta">/v1/cost/rank</span>
              </div>
              <div id="placement-body" aria-live="polite">
                <div class="place-list"><div class="empty">Loading placement estimates...</div></div>
              </div>
              <div class="panel-foot">Catalog pricing + preemption overhead — measured profiles blended where available.</div>
            </section>
          </div>

          <section class="panel" aria-labelledby="ledger-heading">
            <div class="panel-header">
              <h2 id="ledger-heading" class="panel-title">Cost ledger — org spend estimate</h2>
              <span class="panel-meta">/v1/billing/summary</span>
            </div>
            <div class="ledger" id="billing-ledger" style="margin:14px 18px 18px;" aria-live="polite">
              <div class="ledger-row"><span class="k">On-demand estimate</span><span class="v" id="ledger-ondemand">--</span></div>
              <div class="ledger-row"><span class="k">Raw spot estimate</span><span class="v" id="ledger-spot">--</span></div>
              <div class="ledger-row"><span class="k">Platform fee (12% of savings)</span><span class="v" id="ledger-fee">--</span></div>
              <div class="ledger-row total"><span class="k">Net spot savings</span><span class="v" id="ledger-net">--</span></div>
            </div>
          </section>
        </section>

        <!-- ============ OBSERVABILITY ============ -->
        <section id="view-ops" class="view" hidden aria-label="Observability">
          <div class="kpi-row" aria-live="polite">
            <div class="kpi"><div class="lbl">Control Plane</div><div id="ops-ready" class="val" style="font-size:26px;line-height:32px;">--</div><div id="ops-ready-sub" class="sub2">/readyz</div></div>
            <div class="kpi"><div class="lbl">Jobs by State</div><div id="ops-jobs" class="val">--</div><div id="ops-jobs-sub" class="sub2">from /metrics</div></div>
            <div class="kpi"><div class="lbl">Worker Heartbeats</div><div id="ops-hb" class="val">--</div><div id="ops-hb-sub" class="sub2">fresh / assigned</div></div>
            <div class="kpi"><div class="lbl">Webhooks</div><div id="ops-wh" class="val">--</div><div id="ops-wh-sub" class="sub2">delivery counters</div></div>
          </div>

          <div class="split-even">
            <section class="panel" aria-labelledby="latency-heading">
              <div class="panel-header">
                <h2 id="latency-heading" class="panel-title">HTTP requests by status class</h2>
                <span class="panel-meta">/metrics</span>
              </div>
              <div id="latency-body" class="bars" aria-live="polite"><div class="empty">Loading metrics...</div></div>
              <div class="bar-legend" id="latency-legend">
                <span><i style="background:var(--patina)"></i>2xx</span>
                <span><i style="background:var(--slate)"></i>3xx</span>
                <span><i style="background:var(--ochre)"></i>4xx</span>
                <span><i style="background:var(--rust)"></i>5xx</span>
              </div>
              <div class="panel-foot" id="latency-foot">Bar height = share of requests by status class.</div>
            </section>

            <section class="panel" aria-labelledby="ckpt-heading">
              <div class="panel-header">
                <h2 id="ckpt-heading" class="panel-title">Checkpoint activity</h2>
                <span class="panel-meta">org jobs</span>
              </div>
              <div id="ckpt-body" class="kv-rows" aria-live="polite"><div class="empty">Loading checkpoints...</div></div>
              <div class="panel-foot">Latest committed checkpoint per job.</div>
            </section>
          </div>

          <div class="split-even">
            <section class="panel" aria-labelledby="summary-heading">
              <div class="panel-header">
                <h2 id="summary-heading" class="panel-title">Job history summary</h2>
                <span class="panel-meta">/v1/analytics/summary</span>
              </div>
              <div id="summary-body" class="kv-rows" aria-live="polite"><div class="empty">Loading analytics...</div></div>
            </section>

            <section class="panel" aria-labelledby="fail-heading">
              <div class="panel-header">
                <h2 id="fail-heading" class="panel-title">Recovery &amp; failures</h2>
                <span class="panel-meta">preemptions + terminal states</span>
              </div>
              <div id="fail-body" class="kv-rows" aria-live="polite"><div class="empty">Loading job events...</div></div>
            </section>
          </div>

          <section class="panel" aria-labelledby="metrics-heading">
            <div class="panel-header">
              <h2 id="metrics-heading" class="panel-title">Raw control-plane metrics</h2>
              <span class="panel-meta">/metrics · Prometheus text</span>
            </div>
            <pre id="metrics-body" class="metrics" aria-live="polite">Loading metrics...</pre>
          </section>
        </section>

        <!-- ============ GOVERNANCE ============ -->
        <section id="view-gov" class="view" hidden aria-label="Governance">
          <div class="split-even">
            <section class="panel" aria-labelledby="keys-heading">
              <div class="panel-header">
                <h2 id="keys-heading" class="panel-title">API keys — session credential</h2>
                <span class="panel-meta">masked · no key-management API</span>
              </div>
              <div class="table-wrap">
                <table aria-label="API keys">
                  <thead><tr>
                    <th scope="col">Key</th><th scope="col">Scope</th>
                    <th scope="col">Rate Limit</th><th scope="col">Status</th>
                  </tr></thead>
                  <tbody id="keys-body">
                    <tr><td colspan="4" class="empty">No credential entered — paste a Bearer API key above.</td></tr>
                  </tbody>
                </table>
              </div>
              <div class="panel-foot">Provisioned server-side (<code>WithOrgAPIKeys</code>). No <code>/v1/keys</code> endpoint — nothing simulated.</div>
            </section>

            <section class="panel" aria-labelledby="gov-wh-heading">
              <div class="panel-header">
                <h2 id="gov-wh-heading" class="panel-title">Webhook delivery</h2>
                <span class="panel-meta">/metrics · HMAC-signed</span>
              </div>
              <div id="gov-wh-body" class="kv-rows" aria-live="polite"><div class="empty">Loading webhook stats...</div></div>
              <div class="panel-foot">Failed deliveries dead-letter; dropped events are counted.</div>
            </section>
          </div>

          <section class="panel" aria-labelledby="tenant-heading">
            <div class="panel-header">
              <h2 id="tenant-heading" class="panel-title">Tenant boundaries</h2>
            </div>
            <div class="kv-rows">
              <div class="kv-row"><span class="k body" style="font-size:11.5px;">· Jobs scoped to organization on every coordinator op (X-Org-ID)</span></div>
              <div class="kv-row"><span class="k body" style="font-size:11.5px;">· Org-scoped Bearer tokens map token → org server-side</span></div>
              <div class="kv-row"><span class="k body" style="font-size:11.5px;">· Per-org token-bucket rate limiting at the API layer</span></div>
              <div class="kv-row"><span class="k body" style="font-size:11.5px;">· Graceful worker drain before lease revocation</span></div>
              <div class="kv-row"><span class="k" style="color:var(--text-low);font-size:11.5px;">No SOC2/ISO claims — controls as implemented in code only.</span></div>
            </div>
          </section>
        </section>

        <!-- ============ REPORT ============ -->
        <section id="view-report" class="view" hidden aria-label="Cost and workload report">
          <div class="report-head">
            <div>
              <div class="report-title">Cost &amp; Workload Report</div>
              <div class="report-sub" id="report-sub">—</div>
            </div>
            <div class="report-controls">
              <label class="report-window" for="report-window">
                Window
                <select id="report-window">
                  <option value="">All history</option>
                  <option value="24h">Last 24h</option>
                  <option value="168h">Last 7d</option>
                  <option value="720h">Last 30d</option>
                </select>
              </label>
              <button id="report-print" class="btn ghost btn-sm" type="button">Print / PDF</button>
            </div>
          </div>

          <div class="kpi-row" id="report-kpis" aria-live="polite">
            <div class="kpi"><div class="lbl">Jobs</div><div id="rpt-jobs" class="val">--</div><div id="rpt-jobs-sub" class="sub2">in window</div></div>
            <div class="kpi"><div class="lbl">Completed</div><div id="rpt-completed" class="val patina">--</div><div id="rpt-completed-sub" class="sub2">rate</div></div>
            <div class="kpi"><div class="lbl">Preemptions</div><div id="rpt-preempt" class="val ochre">--</div><div id="rpt-preempt-sub" class="sub2">ridden</div></div>
            <div class="kpi"><div class="lbl">Net Savings</div><div id="rpt-savings" class="val">--</div><div id="rpt-savings-sub" class="sub2">vs on-demand</div></div>
          </div>

          <div class="split-even">
            <section class="panel" aria-labelledby="rpt-status-heading">
              <div class="panel-header">
                <h2 id="rpt-status-heading" class="panel-title">Jobs by status</h2>
                <span class="panel-meta">/v1/analytics/summary</span>
              </div>
              <div class="table-wrap">
                <table aria-label="Jobs by status">
                  <thead><tr><th scope="col">Status</th><th scope="col">Jobs</th><th scope="col">Share</th></tr></thead>
                  <tbody id="rpt-status-body"><tr><td colspan="3" class="empty">Loading...</td></tr></tbody>
                </table>
              </div>
            </section>

            <section class="panel" aria-labelledby="rpt-gpu-heading">
              <div class="panel-header">
                <h2 id="rpt-gpu-heading" class="panel-title">Per-GPU outcomes</h2>
                <span class="panel-meta">measured telemetry</span>
              </div>
              <div class="table-wrap">
                <table aria-label="Per-GPU outcomes">
                  <thead><tr>
                    <th scope="col">GPU</th><th scope="col">Jobs</th><th scope="col">Done</th>
                    <th scope="col">Preempt/h</th><th scope="col">Avg step</th><th scope="col">Recov ms</th>
                  </tr></thead>
                  <tbody id="rpt-gpu-body"><tr><td colspan="6" class="empty">Loading...</td></tr></tbody>
                </table>
              </div>
            </section>
          </div>

          <div class="split-even">
            <section class="panel" aria-labelledby="rpt-pool-heading">
              <div class="panel-header">
                <h2 id="rpt-pool-heading" class="panel-title">Per-pool outcomes</h2>
                <span class="panel-meta">gpu · provider · region</span>
              </div>
              <div class="table-wrap">
                <table aria-label="Per-pool outcomes">
                  <thead><tr>
                    <th scope="col">Pool</th><th scope="col">Jobs</th><th scope="col">Done</th>
                    <th scope="col">Preempt/h</th><th scope="col">Avg step</th>
                  </tr></thead>
                  <tbody id="rpt-pool-body"><tr><td colspan="5" class="empty">Loading...</td></tr></tbody>
                </table>
              </div>
              <div class="panel-foot">Unlabeled workers bucket as <code>gpu||</code> — register nodes with provider/region labels for per-pool stats.</div>
            </section>

            <section class="panel" aria-labelledby="rpt-demand-heading">
              <div class="panel-header">
                <h2 id="rpt-demand-heading" class="panel-title">Demand &amp; billing</h2>
                <span class="panel-meta">trailing windows</span>
              </div>
              <div id="rpt-demand-body" class="kv-rows" aria-live="polite"><div class="empty">Loading...</div></div>
              <div id="rpt-billing-body" class="kv-rows" aria-live="polite"><div class="empty">Loading...</div></div>
            </section>

            <section class="panel span-2" aria-labelledby="rpt-workload-heading">
              <div class="panel-header">
                <h2 id="rpt-workload-heading" class="panel-title">Per-workload outcomes</h2>
                <span class="panel-meta">training vs batch_inference</span>
              </div>
              <div class="table-wrap">
                <table aria-label="Per-workload outcomes">
                  <thead><tr>
                    <th scope="col">Workload</th><th scope="col">Jobs</th><th scope="col">Done</th>
                    <th scope="col">Preempt/h</th><th scope="col">Avg step</th>
                  </tr></thead>
                  <tbody id="rpt-workload-body"><tr><td colspan="5" class="empty">Loading...</td></tr></tbody>
                </table>
              </div>
              <div class="panel-foot">Step-time and recovery semantics differ by workload — compare within a row, not across the pooled averages.</div>
            </section>
          </div>
        </section>

        <!-- ============ JOB DETAIL ============ -->
        <section id="view-job" class="view" hidden aria-label="Job detail">
          <div class="detail-head">
            <button id="job-back" class="btn ghost btn-sm" type="button">← Back</button>
            <h2 id="job-title">Job</h2>
            <span id="job-status"></span>
            <span style="flex:1"></span>
            <button id="job-cancel" class="btn danger btn-sm" type="button" hidden>Cancel Job</button>
          </div>
          <div class="detail-grid">
            <section class="panel" aria-labelledby="job-lease-heading">
              <div class="panel-header">
                <h2 id="job-lease-heading" class="panel-title">Lease</h2>
                <span class="panel-meta">/v1/jobs/{id}</span>
              </div>
              <div id="job-lease-body" class="kv-rows" aria-live="polite"><div class="empty">Loading...</div></div>
            </section>
            <section class="panel" aria-labelledby="job-telemetry-heading">
              <div class="panel-header">
                <h2 id="job-telemetry-heading" class="panel-title">Telemetry &amp; ETA</h2>
                <span class="panel-meta">heartbeat + forecast</span>
              </div>
              <div id="job-telemetry-body" class="kv-rows" aria-live="polite"><div class="empty">Loading...</div></div>
            </section>
          </div>
          <section class="panel" aria-labelledby="job-timeline-heading">
            <div class="panel-header">
              <h2 id="job-timeline-heading" class="panel-title">Lease timeline</h2>
              <span class="panel-meta">submit → assign → steps → preemptions → checkpoints</span>
            </div>
            <div id="job-timeline-body" class="timeline" aria-live="polite"><div class="empty">Loading...</div></div>
          </section>
        </section>
      </main>

      <footer class="footer">
        <span>ComputeHarbor Control Plane Console · MIT licensed · Built by Creova</span>
        <span id="footer-clock">--</span>
      </footer>
    </div>
  </div>
</div>

<!-- Submit job modal -->
<div id="submit-modal" class="modal-backdrop" role="dialog" aria-modal="true" aria-labelledby="submit-title">
  <div class="modal">
    <h2 id="submit-title">New job</h2>
    <div class="sub" id="submit-sub">Submit a spot lease — the scheduler places it on the cheapest measured pool with capacity.</div>
    <form id="submit-form">
      <div class="form-grid">
        <div class="full">
          <label for="f-job-id">Job ID</label>
          <input id="f-job-id" type="text" required placeholder="job-001" autocomplete="off">
        </div>
        <div>
          <label for="f-workload">Workload</label>
          <select id="f-workload">
            <option value="training">training — LoRA fine-tune</option>
            <option value="batch_inference">batch_inference — records</option>
          </select>
        </div>
        <div>
          <label for="f-gpu">GPU SKU</label>
          <input id="f-gpu" type="text" list="gpu-list" required placeholder="nvidia-a100-80gb" autocomplete="off">
          <datalist id="gpu-list"></datalist>
        </div>
        <div>
          <label for="f-steps" id="f-steps-label">Target steps</label>
          <input id="f-steps" type="number" min="1" value="30" required>
        </div>
        <div>
          <label for="f-preempt">Max preemptions</label>
          <input id="f-preempt" type="number" min="0" value="3" required>
        </div>
        <div class="full" id="f-params-wrap" hidden>
          <label for="f-params">Params (JSON, optional)</label>
          <input id="f-params" type="text" placeholder='{"prompts_file":"/data/prompts.json","batch_size":8,"seed":42}' autocomplete="off">
        </div>
      </div>
      <div id="submit-msg" class="form-msg"></div>
      <div class="modal-actions">
        <button type="button" id="submit-cancel" class="btn ghost">Cancel</button>
        <button type="submit" id="submit-go" class="btn">Submit</button>
      </div>
    </form>
  </div>
</div>

<script>
(function () {
  "use strict";
  var orgInput = document.getElementById("orgInput");
  var apiKeyInput = document.getElementById("apiKeyInput");
  var authBanner = document.getElementById("auth-error-banner");
  var refreshBtn = document.getElementById("refresh-btn");
  var healthBadge = document.getElementById("health-badge");
  var healthDot = document.getElementById("health-dot");
  var orgLabel = document.getElementById("org-label");
  var viewTitle = document.getElementById("view-title");
  var API_KEY_STORAGE_KEY = "ch_api_key";
  var lastJobs = [];
  var lastMetrics = "";
  var lastForecast = null;
  var currentView = "workloads";
  var currentJobId = null;

  var TITLES = {
    workloads: "Workloads",
    fleet: "Fleet & Placement",
    ops: "Observability & Ops",
    gov: "Governance & API Keys",
    report: "Cost & Workload Report",
    job: "Job Detail"
  };

  try {
    var savedKey = sessionStorage.getItem(API_KEY_STORAGE_KEY);
    if (savedKey) apiKeyInput.value = savedKey;
  } catch (e) {}

  function orgId() { return (orgInput.value || "").trim() || "org-demo"; }

  function persistApiKey() {
    try {
      var val = (apiKeyInput.value || "").trim();
      if (val) sessionStorage.setItem(API_KEY_STORAGE_KEY, val);
      else sessionStorage.removeItem(API_KEY_STORAGE_KEY);
    } catch (e) {}
  }

  function buildHeaders(extra) {
    var headers = {};
    if (extra) Object.keys(extra).forEach(function (k) { headers[k] = extra[k]; });
    var token = (apiKeyInput.value || "").trim();
    if (token) headers["Authorization"] = "Bearer " + token;
    return headers;
  }

  function showAuthError() {
    authBanner.textContent = "API key required or invalid";
    authBanner.className = "auth-banner visible";
  }
  function clearAuthError() { authBanner.className = "auth-banner"; }

  async function fetchJSON(url, extraHeaders) {
    var res = await fetch(url, { headers: buildHeaders(extraHeaders) });
    if (res.status === 401) showAuthError();
    var data = await res.json();
    if (!res.ok) throw new Error(data.error || ("HTTP " + res.status));
    return data;
  }
  async function fetchText(url) {
    var res = await fetch(url, { headers: buildHeaders() });
    if (res.status === 401) showAuthError();
    var text = await res.text();
    if (!res.ok) throw new Error("HTTP " + res.status);
    return text;
  }

  function usd(v) { return "$" + Number(v || 0).toFixed(2); }
  function pct(v) { return (Number(v || 0) * 100).toFixed(1) + "%"; }
  function esc(s) {
    return String(s == null ? "" : s)
      .replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;").replace(/'/g, "&#39;");
  }
  function pick(obj) {
    for (var i = 1; i < arguments.length; i++) {
      var v = obj[arguments[i]];
      if (v !== undefined && v !== null) return v;
    }
    return undefined;
  }
  function clearAndMsg(el, text, isErr) {
    el.textContent = "";
    var d = document.createElement("div");
    d.className = isErr ? "empty error-text" : "empty";
    d.textContent = text;
    el.appendChild(d);
  }
  function buildTable(headers, rows, numericCols) {
    var table = document.createElement("table");
    var thead = document.createElement("thead");
    var hr = document.createElement("tr");
    headers.forEach(function (h, i) {
      var th = document.createElement("th");
      th.setAttribute("scope", "col");
      th.textContent = h;
      if (numericCols[i]) th.className = "num";
      hr.appendChild(th);
    });
    thead.appendChild(hr);
    table.appendChild(thead);
    var tbody = document.createElement("tbody");
    rows.forEach(function (cells) {
      var tr = document.createElement("tr");
      cells.forEach(function (cell, i) {
        var td = document.createElement("td");
        if (numericCols[i]) td.className = "num";
        if (cell && cell.nodeType) td.appendChild(cell);
        else td.textContent = String(cell);
        tr.appendChild(td);
      });
      tbody.appendChild(tr);
    });
    table.appendChild(tbody);
    return table;
  }
  function statusPill(status) {
    var s = String(status || "unknown");
    var pill = document.createElement("span");
    pill.className = "status-pill status-" + s.toLowerCase();
    pill.textContent = s;
    return pill;
  }
  function heartbeatAge(iso) {
    if (!iso) return null;
    var t = Date.parse(iso);
    if (isNaN(t)) return null;
    return Math.max(0, Math.round((Date.now() - t) / 1000));
  }
  function fmtAge(sec) {
    if (sec === null || sec === undefined) return "—";
    if (sec < 60) return sec + "s";
    if (sec < 3600) return Math.floor(sec / 60) + "m";
    return Math.floor(sec / 3600) + "h";
  }
  function fmtEta(sec) {
    if (sec === null || sec === undefined) return "—";
    if (sec < 90) return Math.round(sec) + "s";
    if (sec < 5400) return Math.round(sec / 60) + "m";
    return (sec / 3600).toFixed(1) + "h";
  }
  function parseMetrics(text) {
    var out = { jobsByStatus: {}, preemptions: 0, checkpoints: 0, maxRecoveryMs: 0,
                webhookDelivered: null, webhookFailed: null, webhookDropped: null,
                httpByClass: { "2xx": 0, "3xx": 0, "4xx": 0, "5xx": 0 },
                httpTotal: 0, httpDurSum: 0, draining: 0 };
    String(text || "").split("\n").forEach(function (line) {
      if (line.indexOf("computeharbor_jobs_total{") === 0) {
        var m = line.match(/status="([^"]+)"\}\s+([0-9.eE+-]+)/);
        if (m) out.jobsByStatus[m[1]] = parseFloat(m[2]);
      } else if (line.indexOf("computeharbor_preemptions_total ") === 0) {
        out.preemptions = parseFloat(line.split(/\s+/).pop()) || 0;
      } else if (line.indexOf("computeharbor_checkpoints_total ") === 0) {
        out.checkpoints = parseFloat(line.split(/\s+/).pop()) || 0;
      } else if (line.indexOf("computeharbor_max_recovery_duration_ms ") === 0) {
        out.maxRecoveryMs = parseFloat(line.split(/\s+/).pop()) || 0;
      } else if (line.indexOf("computeharbor_webhook_delivered_total ") === 0) {
        out.webhookDelivered = parseFloat(line.split(/\s+/).pop()) || 0;
      } else if (line.indexOf("computeharbor_webhook_failed_total ") === 0) {
        out.webhookFailed = parseFloat(line.split(/\s+/).pop()) || 0;
      } else if (line.indexOf("computeharbor_webhook_dropped_total ") === 0) {
        out.webhookDropped = parseFloat(line.split(/\s+/).pop()) || 0;
      } else if (line.indexOf("computeharbor_draining ") === 0) {
        out.draining = parseFloat(line.split(/\s+/).pop()) || 0;
      } else if (line.indexOf("computeharbor_http_requests_total{") === 0) {
        var hm = line.match(/status="(\d)"\}\s+([0-9.eE+-]+)/);
        if (hm) {
          var cls = hm[1] + "xx";
          var n = parseFloat(hm[2]) || 0;
          if (out.httpByClass[cls] !== undefined) out.httpByClass[cls] += n;
          out.httpTotal += n;
        }
      } else if (line.indexOf("computeharbor_http_request_duration_seconds_sum ") === 0) {
        out.httpDurSum = parseFloat(line.split(/\s+/).pop()) || 0;
      }
    });
    return out;
  }

  /* ---------- View switching ---------- */
  var views = ["workloads", "fleet", "ops", "gov", "report", "job"];
  function showView(name) {
    currentView = name;
    viewTitle.textContent = name === "job" ? ("Job · " + (currentJobId || "")) : TITLES[name];
    views.forEach(function (v) {
      var el = document.getElementById("view-" + v);
      if (el) el.hidden = v !== name;
    });
    document.querySelectorAll(".nav-btn").forEach(function (b) {
      b.classList.toggle("active", b.getAttribute("data-view") === name);
    });
    if (name === "gov") renderKeys();
    refreshCurrent();
  }
  document.querySelectorAll(".nav-btn").forEach(function (b) {
    b.addEventListener("click", function () { showView(b.getAttribute("data-view")); });
  });
  document.getElementById("job-back").addEventListener("click", function () {
    currentJobId = null;
    showView("workloads");
  });

  /* ---------- Health ---------- */
  async function fetchHealth() {
    try {
      var res = await fetch("/healthz", { headers: buildHeaders() });
      if (res.status === 401) showAuthError();
      var data = await res.json();
      var ok = res.ok && data.status === "ok";
      healthBadge.textContent = ok ? "Health: OK" : "Health: Degraded";
      healthBadge.className = "badge " + (ok ? "ok" : "err");
      healthDot.className = "health-dot " + (ok ? "ok" : "err");
    } catch (err) {
      healthBadge.textContent = "Health: Unreachable";
      healthBadge.className = "badge err";
      healthDot.className = "health-dot err";
    }
  }

  async function fetchReadyz() {
    var val = document.getElementById("ops-ready");
    var sub = document.getElementById("ops-ready-sub");
    try {
      var res = await fetch("/readyz", { headers: buildHeaders() });
      var data = await res.json();
      if (res.status === 401) showAuthError();
      if (res.ok && data.status === "ready") {
        val.textContent = "READY"; val.className = "val patina"; sub.textContent = "/readyz 200";
      } else {
        val.textContent = String(data.status || "DEGRADED").toUpperCase();
        val.className = "val"; val.style.color = "var(--rust)";
        sub.textContent = "/readyz " + res.status;
      }
    } catch (err) {
      val.textContent = "UNREACHABLE"; val.className = "val";
      val.style.color = "var(--rust)"; sub.textContent = "request failed";
    }
  }

  /* ---------- Workloads ---------- */
  async function fetchJobs() {
    var container = document.getElementById("jobs-body");
    try {
      var data = await fetchJSON("/v1/jobs", { "X-Org-ID": orgId() });
      lastJobs = Array.isArray(data) ? data : [];
      renderWorkloadKPIs();
      renderJobsTable();
      renderCheckpoints();
      renderFailures();
      renderHeartbeatStat();
      if (currentView === "job" && currentJobId) loadJobDetail(currentJobId);
    } catch (err) {
      lastJobs = [];
      clearAndMsg(container, "Failed to load jobs: " + err.message, true);
    }
  }

  function renderWorkloadKPIs() {
    var active = lastJobs.filter(function (j) {
      return j.status === "RUNNING" || j.status === "QUEUED" || j.status === "MIGRATING" || j.status === "CHECKPOINTING";
    });
    var gpus = 0;
    active.forEach(function (j) { if (j.worker_node_id) gpus += 1; });
    var preempt = lastJobs.reduce(function (s, j) { return s + (j.preemption_count || 0); }, 0);
    var set = function (id, v) { document.getElementById(id).textContent = v; };
    set("kpi-active", String(active.length));
    set("kpi-active-sub", lastJobs.length + " total leases");
    set("kpi-gpus", String(gpus));
    set("kpi-gpus-sub", "assigned units");
    set("kpi-preempt", String(preempt));
    set("kpi-preempt-sub", "across " + lastJobs.length + " jobs");
    fetchBilling().then(function (savings) {
      set("kpi-savings", savings !== null ? usd(savings) : "--");
      set("kpi-savings-sub", savings !== null ? "net of platform fee" : "billing unavailable");
    });
    orgLabel.textContent = orgId();
  }

  function etaForJob(job) {
    if (!lastForecast || !lastForecast.jobs) return null;
    for (var i = 0; i < lastForecast.jobs.length; i++) {
      if (lastForecast.jobs[i].job_id === job.job_id) return lastForecast.jobs[i];
    }
    return null;
  }

  function renderJobsTable() {
    var container = document.getElementById("jobs-body");
    if (lastJobs.length === 0) {
      clearAndMsg(container, "No jobs found for organization " + orgId() + ". Submit one to get started.", false);
      return;
    }
    var rows = lastJobs.map(function (job) {
      var fc = etaForJob(job);
      var etaCell = document.createElement("span");
      etaCell.className = "dim";
      etaCell.textContent = fc && fc.eta_sec != null ? fmtEta(fc.eta_sec) : "—";
      var jobCell = document.createElement("span");
      jobCell.textContent = job.job_id;
      if (job.workload && job.workload !== "training") {
        var badge = document.createElement("span");
        badge.className = "wl-badge";
        badge.textContent = job.workload;
        jobCell.appendChild(badge);
      }
      var tr = document.createElement("tr");
      tr.className = "job-row";
      tr.setAttribute("data-job", job.job_id);
      [
        jobCell, statusPill(job.status), job.gpu,
        job.worker_node_id || "—",
        (job.current_step || 0) + " / " + (job.target_steps || 0),
        etaCell,
        job.updated_at ? new Date(job.updated_at).toLocaleString() : "—"
      ].forEach(function (cell, i) {
        var td = document.createElement("td");
        if (i === 4) td.className = "num";
        if (cell && cell.nodeType) td.appendChild(cell);
        else td.textContent = String(cell);
        tr.appendChild(td);
      });
      tr.addEventListener("click", function () { openJob(job.job_id); });
      return tr;
    });
    var table = document.createElement("table");
    var thead = document.createElement("thead");
    var hr = document.createElement("tr");
    ["Job", "Status", "GPU", "Worker", "Progress", "ETA", "Updated"].forEach(function (h) {
      var th = document.createElement("th");
      th.setAttribute("scope", "col");
      th.textContent = h;
      if (h === "Progress") th.className = "num";
      hr.appendChild(th);
    });
    thead.appendChild(hr);
    table.appendChild(thead);
    var tbody = document.createElement("tbody");
    rows.forEach(function (tr) { tbody.appendChild(tr); });
    table.appendChild(tbody);
    container.textContent = "";
    container.appendChild(table);
  }

  async function fetchForecast() {
    var el = document.getElementById("forecast-body");
    try {
      lastForecast = await fetchJSON("/v1/analytics/forecast", { "X-Org-ID": orgId() });
      el.textContent = "";
      if (lastForecast.history_enabled === false) {
        clearAndMsg(el, "History store disabled — ETA and demand stats unavailable.", false);
      }
      var cap = lastForecast.capacity || [];
      cap.forEach(function (c) {
        var row = document.createElement("div");
        row.className = "kv-row";
        var k = document.createElement("span"); k.className = "k";
        k.textContent = c.gpu + " · queued " + c.queued_jobs + " / active " + c.active_jobs;
        var v = document.createElement("span");
        v.className = "v " + (c.fits_queued ? "ok" : "warn");
        v.textContent = c.free_units + " free units" + (c.fits_queued ? " · fits" : " · short");
        row.appendChild(k); row.appendChild(v);
        el.appendChild(row);
      });
      if (cap.length === 0) {
        var d = lastForecast.demand;
        if (d) {
          var row = document.createElement("div");
          row.className = "kv-row";
          var k = document.createElement("span"); k.className = "k";
          k.textContent = "demand · submits 1h/24h";
          var v = document.createElement("span"); v.className = "v info";
          v.textContent = (d.submits_1h || 0) + " / " + (d.submits_24h || 0);
          row.appendChild(k); row.appendChild(v);
          el.appendChild(row);
        } else {
          clearAndMsg(el, "No capacity data yet.", false);
        }
      }
      renderJobsTable();
    } catch (err) {
      lastForecast = null;
      clearAndMsg(el, "Forecast unavailable: " + err.message, true);
    }
  }

  async function fetchBilling() {
    try {
      var data = await fetchJSON("/v1/billing/summary", { "X-Org-ID": orgId() });
      var set = function (id, v) { document.getElementById(id).textContent = v; };
      set("ledger-ondemand", usd(data.estimated_on_demand_usd));
      set("ledger-spot", usd(data.estimated_spot_usd));
      set("ledger-fee", usd(data.platform_fee_usd));
      set("ledger-net", usd(data.net_savings_usd) + " saved (" + pct(data.net_savings_fraction) + ")");
      return data.net_savings_usd;
    } catch (err) {
      ["ledger-ondemand", "ledger-spot", "ledger-fee", "ledger-net"].forEach(function (id) {
        document.getElementById(id).textContent = "unavailable";
      });
      return null;
    }
  }

  /* ---------- Job detail ---------- */
  function openJob(jobId) {
    currentJobId = jobId;
    showView("job");
  }

  function kv(el, k, v, cls) {
    var row = document.createElement("div");
    row.className = "kv-row";
    var ks = document.createElement("span"); ks.className = "k"; ks.textContent = k;
    var vs = document.createElement("span"); vs.className = "v " + (cls || ""); vs.textContent = v;
    row.appendChild(ks); row.appendChild(vs);
    el.appendChild(row);
  }

  async function loadJobDetail(jobId) {
    var leaseEl = document.getElementById("job-lease-body");
    var telEl = document.getElementById("job-telemetry-body");
    var tlEl = document.getElementById("job-timeline-body");
    var title = document.getElementById("job-title");
    var statusEl = document.getElementById("job-status");
    var cancelBtn = document.getElementById("job-cancel");
    try {
      var job = await fetchJSON("/v1/jobs/" + encodeURIComponent(jobId), { "X-Org-ID": orgId() });
      title.textContent = job.job_id;
      statusEl.innerHTML = "";
      statusEl.appendChild(statusPill(job.status));
      var terminal = ["COMPLETED", "FAILED", "CANCELLED"].indexOf(job.status) >= 0;
      cancelBtn.hidden = terminal;

      leaseEl.textContent = "";
      kv(leaseEl, "job_id", job.job_id);
      kv(leaseEl, "workload", job.workload || "training", job.workload && job.workload !== "training" ? "warn" : "");
      kv(leaseEl, "gpu", job.gpu);
      kv(leaseEl, "worker_node_id", job.worker_node_id || "—");
      kv(leaseEl, "target_steps", String(job.target_steps || 0));
      kv(leaseEl, "current_step", String(job.current_step || 0));
      kv(leaseEl, "preemptions", (job.preemption_count || 0) + " / " + (job.max_preemptions || 0));
      kv(leaseEl, "last_heartbeat", job.last_heartbeat_at ? fmtAge(heartbeatAge(job.last_heartbeat_at)) + " ago" : "—");
      kv(leaseEl, "updated_at", job.updated_at ? new Date(job.updated_at).toLocaleString() : "—");
      if (job.latest_checkpoint) {
        var c = job.latest_checkpoint;
        kv(leaseEl, "latest_checkpoint", "step " + c.step + " · epoch " + (c.epoch || 0) + " · loss " + Number(c.loss || 0).toFixed(4), "ok");
      }
      if (job.last_recovery_dur_ms) {
        kv(leaseEl, "last_recovery", job.last_recovery_dur_ms + " ms", "info");
      }
      if (job.preempted_at) {
        kv(leaseEl, "preempted_at", new Date(job.preempted_at).toLocaleString(), "warn");
      }

      telEl.textContent = "";
      var fc = etaForJob(job);
      var t = job.telemetry || {};
      kv(telEl, "step_time_ms", t.step_time_ms ? Number(t.step_time_ms).toFixed(1) : "—", "info");
      kv(telEl, "telemetry_step", t.step !== undefined ? String(t.step) : "—");
      kv(telEl, "loss", t.loss !== undefined ? Number(t.loss).toFixed(4) : "—");
      kv(telEl, "train_elapsed", t.train_elapsed_sec !== undefined ? Number(t.train_elapsed_sec).toFixed(1) + "s" : "—");
      kv(telEl, "checkpoint_bytes", t.checkpoint_bytes ? (t.checkpoint_bytes / 1048576).toFixed(1) + " MiB" : "—");
      if (t.gpu_util_pct !== undefined && t.gpu_util_pct !== null) {
        kv(telEl, "gpu_util", Number(t.gpu_util_pct).toFixed(0) + "%", "info");
      }
      kv(telEl, "observed_active", job.observed_active_sec ? Number(job.observed_active_sec).toFixed(1) + "s" : "—");
      if (fc) {
        kv(telEl, "eta_sec", fc.eta_sec != null ? fmtEta(fc.eta_sec) : "—", "ok");
        if (fc.eta_sec_upper != null) kv(telEl, "eta_upper", fmtEta(fc.eta_sec_upper), "warn");
        if (fc.step_time_ms) kv(telEl, "step_time_src", fc.step_time_source || "—");
      } else {
        kv(telEl, "eta_sec", "—", "dim");
      }

      renderTimeline(jobId, job);
    } catch (err) {
      leaseEl.textContent = "";
      clearAndMsg(leaseEl, "Failed to load job: " + err.message, true);
      telEl.textContent = "";
      tlEl.textContent = "";
      clearAndMsg(tlEl, "No timeline data.", false);
    }
  }

  var EVENT_LABELS = {
    "job.submitted": "SUBMITTED",
    "job.assigned": "ASSIGNED",
    "job.checkpointed": "CHECKPOINT",
    "job.preempted": "PREEMPTED",
    "job.completed": "COMPLETED",
    "job.failed": "FAILED",
    "job.cancelled": "CANCELLED"
  };

  function timelineNode(label, detail, cls) {
    var d = document.createElement("div");
    d.className = "tl-node " + (cls || "");
    var t = document.createElement("div"); t.className = "t"; t.textContent = label;
    var dd = document.createElement("div"); dd.className = "d"; dd.textContent = detail;
    d.appendChild(t); d.appendChild(dd);
    return d;
  }

  function renderSynthesizedTimeline(el, job) {
    var unit = job.workload === "batch_inference" ? "records" : "steps";
    var nodes = [
      { label: "SUBMITTED", detail: job.updated_at ? new Date(job.updated_at).toLocaleTimeString() : "—", cls: "done" },
      { label: "ASSIGNED", detail: job.worker_node_id || "—", cls: job.worker_node_id ? "done" : "" },
      { label: "TRAINING", detail: (job.current_step || 0) + "/" + (job.target_steps || 0) + " " + unit, cls: job.status === "RUNNING" || job.status === "COMPLETED" ? "done" : "" },
      { label: "PREEMPTED ×" + (job.preemption_count || 0), detail: job.last_recovery_dur_ms ? "recovered " + job.last_recovery_dur_ms + "ms" : "—", cls: (job.preemption_count || 0) > 0 && !!job.last_recovery_dur_ms ? "warn" : "" },
      { label: "CHECKPOINT", detail: job.latest_checkpoint ? "step " + job.latest_checkpoint.step : "—", cls: job.latest_checkpoint ? "done" : "" },
      { label: job.status, detail: job.status === "COMPLETED" ? "done" : "", cls: job.status === "COMPLETED" ? "done" : (["RUNNING", "QUEUED", "MIGRATING", "CHECKPOINTING"].indexOf(job.status) >= 0 ? "now" : "") }
    ];
    nodes.forEach(function (n) { el.appendChild(timelineNode(n.label, n.detail, n.cls)); });
  }

  async function renderTimeline(jobId, job) {
    var el = document.getElementById("job-timeline-body");
    el.textContent = "";
    var events = null;
    try {
      var data = await fetchJSON("/v1/jobs/" + encodeURIComponent(jobId) + "/events", { "X-Org-ID": orgId() });
      if (data && Array.isArray(data.events)) events = data.events;
    } catch (e) { /* history unavailable — fall back to lease-derived nodes */ }
    var named = events ? events.filter(function (ev) { return ev.event; }) : [];
    if (named.length === 0) {
      renderSynthesizedTimeline(el, job);
      return;
    }
    var terminal = ["COMPLETED", "FAILED", "CANCELLED"].indexOf(job.status) >= 0;
    var lastTs = null;
    named.forEach(function (ev, i) {
      var isLast = i === named.length - 1;
      var cls = "done";
      if (ev.event === "job.preempted") cls = "warn";
      if (ev.event === "job.failed" || ev.event === "job.cancelled") cls = "bad";
      if (isLast && !terminal) cls = "now";
      var parts = [];
      if (ev.ts) {
        var d = new Date(ev.ts);
        parts.push(d.toLocaleTimeString());
        if (lastTs) parts.push("+" + ((d - lastTs) / 1000).toFixed(0) + "s");
        lastTs = d;
      }
      if (ev.current_step) parts.push("step " + ev.current_step);
      if (ev.worker_node_id) parts.push(ev.worker_node_id);
      if (ev.last_recovery_dur_ms) parts.push("recovered " + ev.last_recovery_dur_ms + "ms");
      el.appendChild(timelineNode(EVENT_LABELS[ev.event] || ev.event, parts.join(" · ") || ev.status || "—", cls));
    });
    if (!terminal && named.length > 0) {
      var live = events.slice().reverse().find(function (ev) { return !ev.event && ev.status === "RUNNING"; });
      if (live) {
        var unit = job.workload === "batch_inference" ? "records" : "steps";
        el.appendChild(timelineNode("TRAINING", (live.current_step || 0) + "/" + (job.target_steps || 0) + " " + unit, "now"));
      }
    }
  }

  (function () {
    var cancelBtn = document.getElementById("job-cancel");
    cancelBtn.addEventListener("click", async function () {
      if (!currentJobId) return;
      if (!confirm("Cancel job " + currentJobId + "?")) return;
      cancelBtn.disabled = true;
      try {
        await fetchJSON("/v1/jobs/" + encodeURIComponent(currentJobId) + "/cancel",
          { "X-Org-ID": orgId() });
        loadJobDetail(currentJobId);
        fetchJobs();
      } catch (err) {
        alert("Cancel failed: " + err.message);
      } finally {
        cancelBtn.disabled = false;
      }
    });
  })();

  /* ---------- Fleet ---------- */
  async function fetchNodes() {
    var container = document.getElementById("nodes-body");
    var kNodes = document.getElementById("fleet-kpi-nodes");
    var kFree = document.getElementById("fleet-kpi-free");
    try {
      var data = await fetchJSON("/v1/nodes", { "X-Org-ID": orgId() });
      var nodes = Array.isArray(data) ? data : [];
      var totalFree = 0;
      nodes.forEach(function (n) {
        (n.gpus || []).forEach(function (g) { totalFree += g.available || 0; });
      });
      kNodes.textContent = String(nodes.length);
      kNodes.className = "val" + (nodes.length ? " patina" : "");
      document.getElementById("fleet-kpi-nodes-sub").textContent = nodes.filter(function (n) { return n.stale; }).length + " stale";
      kFree.textContent = String(totalFree);
      document.getElementById("fleet-kpi-free-sub").textContent = "units across " + nodes.length + " nodes";
      if (nodes.length === 0) {
        clearAndMsg(container, "No nodes registered. Start a worker with --node-gpus to join the fleet.", false);
        return;
      }
      var rows = nodes.map(function (n) {
        var gpus = (n.gpus || []).map(function (g) {
          return g.gpu + " ×" + g.count + " (" + (g.available || 0) + " free)";
        }).join(", ") || "—";
        var free = (n.gpus || []).reduce(function (s, g) { return s + (g.available || 0); }, 0);
        var labels = n.labels ? Object.keys(n.labels).map(function (k) { return k + "=" + n.labels[k]; }).join(" ") : "—";
        var state = document.createElement("span");
        state.className = "status-pill " + (n.stale ? "status-failed" : "status-running");
        state.textContent = n.stale ? "STALE" : "LIVE";
        return [
          n.node_id, n.org_id || "shared", labels, gpus,
          String(free), String(n.active_jobs || 0),
          n.last_seen_at ? fmtAge(heartbeatAge(n.last_seen_at)) + " ago" : "—",
          state
        ];
      });
      container.textContent = "";
      container.appendChild(buildTable(
        ["Node", "Org", "Pool", "GPUs", "Free", "Active Jobs", "Last Seen", "State"],
        rows, [false, false, false, false, true, true, false, false]
      ));
    } catch (err) {
      kNodes.textContent = "--"; kFree.textContent = "--";
      clearAndMsg(container, "Failed to load nodes: " + err.message, true);
    }
  }

  async function fetchFleetRank() {
    var container = document.getElementById("fleet-body");
    var topEl = document.getElementById("fleet-kpi-top");
    var topSub = document.getElementById("fleet-kpi-top-sub");
    try {
      var data = await fetchJSON("/v1/fleet/rank?min_vram=24");
      if (!Array.isArray(data) || data.length === 0) {
        topEl.textContent = "None"; topSub.textContent = "no matching pools";
        clearAndMsg(container, "No fleet pools matched min_vram=24.", false);
        return;
      }
      var best = data[0];
      topEl.textContent = best.pool.gpu;
      topEl.style.fontSize = "22px"; topEl.style.lineHeight = "28px";
      topSub.textContent = best.pool.provider + " " + best.pool.region + " · " + usd(best.effective_hourly_usd) + "/hr";
      var rows = data.map(function (item) {
        var p = item.pool;
        return [p.gpu, p.provider, p.region, usd(p.spot_hourly_usd),
          usd(item.effective_hourly_usd), pct(item.net_savings_fraction),
          Number(item.composite_score || 0).toFixed(3)];
      });
      container.textContent = "";
      container.appendChild(buildTable(
        ["GPU", "Provider", "Region", "Spot/hr", "Effective/hr", "Net Savings", "Score"],
        rows, [false, false, false, true, true, true, true]
      ));
    } catch (err) {
      topEl.textContent = "--";
      clearAndMsg(container, "Failed to load fleet rankings: " + err.message, true);
    }
  }

  async function fetchPlacement() {
    var container = document.getElementById("placement-body");
    try {
      var data = await fetchJSON("/v1/cost/rank?min_vram=24&count=1&hours=6&fee=0.12");
      if (!Array.isArray(data) || data.length === 0) {
        clearAndMsg(container, "No pools matched min_vram=24.", false);
        return;
      }
      var list = document.createElement("div");
      list.className = "place-list";
      data.slice(0, 6).forEach(function (item, i) {
        var q = pick(item, "Quote", "quote") || {};
        var gpu = pick(q, "GPU", "gpu") || "?";
        var provider = pick(q, "Provider", "provider") || "";
        var region = pick(q, "Region", "region") || "";
        var spot = pick(q, "SpotHourlyUSD", "spot_hourly_usd") || 0;
        var netCost = pick(item, "NetCustomerCostUSD", "net_customer_cost_usd") || 0;
        var netFrac = pick(item, "NetSavingsFraction", "net_savings_fraction") || 0;
        var card = document.createElement("div");
        card.className = "place-card" + (i === 0 ? " top" : "");
        var left = document.createElement("div");
        var name = document.createElement("div");
        name.className = "p-name";
        name.textContent = gpu + " · " + provider + " " + region;
        var sub = document.createElement("div");
        sub.className = "p-sub";
        sub.textContent = "net " + usd(netCost) + " est. · " + pct(netFrac) + " saved · spot " + usd(spot) + "/h";
        left.appendChild(name); left.appendChild(sub);
        var price = document.createElement("div");
        price.className = "p-price";
        price.textContent = usd(spot) + "/h";
        card.appendChild(left); card.appendChild(price);
        list.appendChild(card);
      });
      container.textContent = "";
      container.appendChild(list);
    } catch (err) {
      clearAndMsg(container, "Failed to load placement estimates: " + err.message, true);
    }
  }

  /* ---------- Observability ---------- */
  function renderCheckpoints() {
    var el = document.getElementById("ckpt-body");
    var withCkpt = lastJobs.filter(function (j) { return j.latest_checkpoint; });
    if (withCkpt.length === 0) {
      clearAndMsg(el, "No committed checkpoints on record for this org.", false);
      return;
    }
    el.textContent = "";
    withCkpt.slice(0, 8).forEach(function (job) {
      var c = job.latest_checkpoint;
      var row = document.createElement("div");
      row.className = "kv-row";
      var k = document.createElement("span"); k.className = "k";
      k.textContent = "ckpt_" + String(c.step).padStart(4, "0") + " · " + job.job_id;
      var v = document.createElement("span");
      v.className = "v " + (job.status === "COMPLETED" || job.status === "RUNNING" ? "ok" : "warn");
      v.textContent = (job.status === "COMPLETED" ? "verified" : "step " + c.step + (c.flush_latency_ms ? " · " + c.flush_latency_ms + "ms flush" : " · committed"));
      row.appendChild(k); row.appendChild(v);
      el.appendChild(row);
    });
  }

  function renderFailures() {
    var el = document.getElementById("fail-body");
    var interesting = lastJobs.filter(function (j) {
      return j.status === "FAILED" || j.status === "CANCELLED" || (j.preemption_count || 0) > 0 || j.last_recovery_dur_ms;
    });
    if (interesting.length === 0) {
      clearAndMsg(el, "No preemptions, recoveries, or terminal failures in org jobs.", false);
      return;
    }
    el.textContent = "";
    interesting.slice(0, 10).forEach(function (job) {
      var row = document.createElement("div");
      row.className = "kv-row";
      var k = document.createElement("span"); k.className = "k";
      k.textContent = job.job_id + (job.worker_node_id ? " · " + job.worker_node_id : "");
      var v = document.createElement("span");
      var cls = "v"; var txt;
      if (job.status === "FAILED") { cls += " err"; txt = "failed"; }
      else if (job.status === "CANCELLED") { cls += " warn"; txt = "cancelled"; }
      else if (job.last_recovery_dur_ms) { cls += " info"; txt = "recovered in " + job.last_recovery_dur_ms + "ms"; }
      else { cls += " warn"; txt = "preempted ×" + job.preemption_count; }
      v.className = cls; v.textContent = txt;
      row.appendChild(k); row.appendChild(v);
      el.appendChild(row);
    });
  }

  function renderHeartbeatStat() {
    var assigned = lastJobs.filter(function (j) { return j.worker_node_id; });
    var fresh = assigned.filter(function (j) {
      var age = heartbeatAge(j.last_heartbeat_at);
      return age !== null && age < 30;
    }).length;
    var el = document.getElementById("ops-hb");
    var sub = document.getElementById("ops-hb-sub");
    if (assigned.length === 0) {
      el.textContent = "0/0"; sub.textContent = "no assigned workers";
      return;
    }
    el.textContent = fresh + "/" + assigned.length;
    el.className = "val" + (fresh === assigned.length ? " patina" : " copper");
    sub.textContent = (assigned.length - fresh) + " stale or missing heartbeat";
  }

  async function fetchAnalyticsSummary() {
    var el = document.getElementById("summary-body");
    try {
      var s = await fetchJSON("/v1/analytics/summary", { "X-Org-ID": orgId() });
      el.textContent = "";
      kv(el, "total_jobs", String(s.total_jobs || 0));
      var statuses = s.jobs_by_status || {};
      Object.keys(statuses).forEach(function (k) {
        kv(el, "status_" + k.toLowerCase(), String(statuses[k]));
      });
      kv(el, "total_steps", String(s.total_steps || 0));
      kv(el, "total_preemptions", String(s.total_preemptions || 0));
      kv(el, "observed_active", (s.total_observed_active_sec || 0).toFixed(1) + "s");
      kv(el, "avg_step_time", s.avg_step_time_ms ? Number(s.avg_step_time_ms).toFixed(1) + "ms" : "—");
      kv(el, "avg_recovery", s.avg_recovery_dur_ms ? s.avg_recovery_dur_ms + "ms" : "—");
      var gpus = s.gpu_breakdown || {};
      Object.keys(gpus).slice(0, 6).forEach(function (g) {
        var r = gpus[g];
        kv(el, "gpu_" + g, r.jobs + " jobs · " + (r.completed || 0) + " done · " + (r.preemptions || 0) + " preempt");
      });
    } catch (err) {
      clearAndMsg(el, "Analytics unavailable: " + err.message, true);
    }
  }

  async function fetchMetrics() {
    var pre = document.getElementById("metrics-body");
    try {
      lastMetrics = await fetchText("/metrics");
      pre.textContent = lastMetrics;
      renderOpsStats();
      renderLatency();
      renderGovWebhooks();
    } catch (err) {
      pre.textContent = "Failed to load /metrics: " + err.message;
      document.getElementById("ops-jobs").textContent = "--";
      document.getElementById("ops-wh").textContent = "--";
    }
  }

  function renderOpsStats() {
    var m = parseMetrics(lastMetrics);
    var jobsEl = document.getElementById("ops-jobs");
    var jobsSub = document.getElementById("ops-jobs-sub");
    var statuses = Object.keys(m.jobsByStatus);
    var total = 0;
    statuses.forEach(function (s) { total += m.jobsByStatus[s]; });
    if (statuses.length === 0) {
      jobsEl.textContent = "--"; jobsSub.textContent = "no job metrics";
    } else {
      jobsEl.textContent = String(total); jobsEl.className = "val";
      jobsSub.textContent = statuses.map(function (s) {
        return s.toLowerCase().slice(0, 4) + " " + m.jobsByStatus[s];
      }).join(" · ");
    }
    var whEl = document.getElementById("ops-wh");
    var whSub = document.getElementById("ops-wh-sub");
    if (m.webhookDelivered === null && m.webhookFailed === null && m.webhookDropped === null) {
      whEl.textContent = "—"; whSub.textContent = "no webhook dispatcher configured";
    } else {
      var d = m.webhookDelivered || 0, f = m.webhookFailed || 0, dr = m.webhookDropped || 0;
      var denom = d + f + dr;
      whEl.textContent = denom > 0 ? pct(d / denom) : "0%";
      whEl.className = "val" + (denom > 0 && (f + dr) / denom > 0.05 ? " copper" : " patina");
      whSub.textContent = d + " delivered · " + f + " failed · " + dr + " dropped";
    }
  }

  function renderLatency() {
    var m = parseMetrics(lastMetrics);
    var body = document.getElementById("latency-body");
    var foot = document.getElementById("latency-foot");
    var classes = ["2xx", "3xx", "4xx", "5xx"];
    if (m.httpTotal === 0) {
      clearAndMsg(body, "No HTTP request metrics recorded yet.", false);
      foot.textContent = "Bar height = share of requests by status class. Avg latency: --";
      return;
    }
    body.textContent = "";
    var clsMap = { "2xx": "b2xx", "3xx": "b3xx", "4xx": "b4xx", "5xx": "b5xx" };
    classes.forEach(function (c) {
      var bar = document.createElement("div");
      bar.className = "bar " + clsMap[c];
      bar.style.height = Math.max(4, Math.round(100 * m.httpByClass[c] / m.httpTotal)) + "px";
      bar.title = c + ": " + m.httpByClass[c] + " requests";
      body.appendChild(bar);
    });
    var avg = m.httpTotal > 0 ? (m.httpDurSum / m.httpTotal * 1000).toFixed(1) : "--";
    foot.textContent = "Bar height = share of requests by status class. Avg latency: " + avg + "ms · total " + m.httpTotal;
  }

  function renderGovWebhooks() {
    var el = document.getElementById("gov-wh-body");
    var m = parseMetrics(lastMetrics);
    el.textContent = "";
    if (m.webhookDelivered === null && m.webhookFailed === null && m.webhookDropped === null) {
      clearAndMsg(el, "No webhook dispatcher configured.", false);
      return;
    }
    kv(el, "delivered", String(m.webhookDelivered || 0), "ok");
    kv(el, "failed", String(m.webhookFailed || 0), (m.webhookFailed || 0) > 0 ? "err" : "");
    kv(el, "dropped", String(m.webhookDropped || 0), (m.webhookDropped || 0) > 0 ? "warn" : "");
  }

  function renderKeys() {
    var tbody = document.getElementById("keys-body");
    var token = (apiKeyInput.value || "").trim();
    tbody.textContent = "";
    if (!token) {
      var tr = document.createElement("tr");
      var td = document.createElement("td");
      td.colSpan = 4; td.className = "empty";
      td.textContent = "No credential entered — paste a Bearer API key above.";
      tr.appendChild(td); tbody.appendChild(tr);
      return;
    }
    var masked = token.length > 8 ? token.slice(0, 4) + "…" + token.slice(-4) : "••••";
    var rows = [[masked, orgId(), "per-org token bucket", "session"]];
    rows.forEach(function (r) {
      var tr = document.createElement("tr");
      r.forEach(function (c) {
        var td = document.createElement("td"); td.textContent = c; tr.appendChild(td);
      });
      tbody.appendChild(tr);
    });
  }

  /* ---------- Submit job ---------- */
  var modal = document.getElementById("submit-modal");
  document.getElementById("submit-job-btn").addEventListener("click", function () {
    document.getElementById("submit-msg").textContent = "";
    document.getElementById("submit-msg").className = "form-msg";
    modal.classList.add("open");
    document.getElementById("f-job-id").focus();
  });
  document.getElementById("submit-cancel").addEventListener("click", function () {
    modal.classList.remove("open");
  });
  modal.addEventListener("click", function (e) { if (e.target === modal) modal.classList.remove("open"); });

  var workloadSel = document.getElementById("f-workload");
  function syncWorkloadFields() {
    var inf = workloadSel.value === "batch_inference";
    document.getElementById("f-params-wrap").hidden = !inf;
    document.getElementById("f-steps-label").textContent = inf ? "Records to process" : "Target steps";
    document.getElementById("submit-sub").textContent = inf
      ? "Batch inference lease — the runner checkpoints its cursor and resumes after preemption. target = record count."
      : "Submit a spot lease — the scheduler places it on the cheapest measured pool with capacity.";
  }
  workloadSel.addEventListener("change", syncWorkloadFields);
  syncWorkloadFields();

  document.getElementById("submit-form").addEventListener("submit", async function (e) {
    e.preventDefault();
    var msg = document.getElementById("submit-msg");
    var go = document.getElementById("submit-go");
    msg.textContent = ""; msg.className = "form-msg";
    go.disabled = true;
    var payload = {
      job_id: document.getElementById("f-job-id").value.trim(),
      org_id: orgId(),
      gpu: document.getElementById("f-gpu").value.trim(),
      target_steps: parseInt(document.getElementById("f-steps").value, 10),
      max_preemptions: parseInt(document.getElementById("f-preempt").value, 10),
      workload: workloadSel.value
    };
    var paramsRaw = document.getElementById("f-params").value.trim();
    if (paramsRaw) {
      try {
        payload.params = JSON.parse(paramsRaw);
        if (typeof payload.params !== "object" || payload.params === null || Array.isArray(payload.params)) {
          throw new Error("params must be a JSON object");
        }
      } catch (err) {
        msg.textContent = "Params is not valid JSON: " + err.message;
        msg.className = "form-msg err";
        go.disabled = false;
        return;
      }
    }
    try {
      var res = await fetch("/v1/jobs", {
        method: "POST",
        headers: buildHeaders({ "Content-Type": "application/json" }),
        body: JSON.stringify(payload)
      });
      var data = await res.json();
      if (!res.ok) throw new Error(data.error || ("HTTP " + res.status));
      msg.textContent = "Submitted " + data.job_id + " — QUEUED. Workers will pick it up.";
      msg.className = "form-msg ok";
      setTimeout(function () { modal.classList.remove("open"); fetchJobs(); }, 1200);
    } catch (err) {
      msg.textContent = "Submit failed: " + err.message;
      msg.className = "form-msg err";
    } finally {
      go.disabled = false;
    }
  });

  async function fetchGpuList() {
    try {
      var data = await fetchJSON("/v1/fleet/rank?min_vram=0");
      var dl = document.getElementById("gpu-list");
      dl.textContent = "";
      var seen = {};
      (Array.isArray(data) ? data : []).forEach(function (item) {
        var p = item.pool || {};
        if (p.gpu && !seen[p.gpu]) {
          seen[p.gpu] = true;
          var o = document.createElement("option");
          o.value = p.gpu;
          dl.appendChild(o);
        }
      });
    } catch (e) {}
  }

  /* ---------- Report ---------- */
  async function fetchReport() {
    var win = document.getElementById("report-window").value;
    var q = win ? "?window=" + encodeURIComponent(win) : "";
    var headers = { "X-Org-ID": orgId() };
    document.getElementById("report-sub").textContent =
      orgId() + " · generated " + new Date().toLocaleString() + (win ? " · window " + win : " · all recorded history");
    var settle = function (p) { return p.catch(function () { return null; }); };
    Promise.all([
      settle(fetchJSON("/v1/analytics/summary" + q, headers)),
      settle(fetchJSON("/v1/analytics/forecast" + q, headers)),
      settle(fetchJSON("/v1/billing/summary", headers))
    ]).then(function (results) {
      var sum = results[0], fc = results[1], bill = results[2];
      if (!sum && !bill) {
        document.getElementById("report-sub").textContent =
          orgId() + " · analytics and billing unavailable (history disabled?)";
        return;
      }

      sum = sum || {};
      var total = sum.total_jobs || 0;
      var byStatus = sum.jobs_by_status || {};
      var completed = byStatus.COMPLETED || 0;
      document.getElementById("rpt-jobs").textContent = String(total);
      document.getElementById("rpt-jobs-sub").textContent =
        (sum.total_observed_active_sec ? (sum.total_observed_active_sec / 3600).toFixed(1) + " GPU-h observed" : "no telemetry yet");
      document.getElementById("rpt-completed").textContent = total ? Math.round(completed / total * 100) + "%" : "—";
      document.getElementById("rpt-completed-sub").textContent = completed + " of " + total;
      document.getElementById("rpt-preempt").textContent = String(sum.total_preemptions || 0);
      document.getElementById("rpt-preempt-sub").textContent =
        sum.avg_recovery_dur_ms ? "avg recovery " + Math.round(sum.avg_recovery_dur_ms) + "ms" : "no preemptions";
      document.getElementById("rpt-savings").textContent = bill ? usd(bill.net_savings_usd) : "—";
      document.getElementById("rpt-savings-sub").textContent = bill
        ? pct(bill.net_savings_fraction) + " net of fee"
        : "billing unavailable";

      var statusBody = document.getElementById("rpt-status-body");
      statusBody.textContent = "";
      var statusNames = Object.keys(byStatus).sort();
      if (statusNames.length === 0) {
        statusBody.innerHTML = '<tr><td colspan="3" class="empty">No jobs in window.</td></tr>';
      }
      statusNames.forEach(function (st) {
        var tr = document.createElement("tr");
        var td1 = document.createElement("td"); td1.appendChild(statusPill(st));
        var td2 = document.createElement("td"); td2.textContent = String(byStatus[st]);
        var td3 = document.createElement("td"); td3.textContent = total ? pct(byStatus[st] / total) : "—";
        tr.appendChild(td1); tr.appendChild(td2); tr.appendChild(td3);
        statusBody.appendChild(tr);
      });

      var gpuBody = document.getElementById("rpt-gpu-body");
      gpuBody.textContent = "";
      var gpus = sum.gpu_breakdown || {};
      var gpuNames = Object.keys(gpus).sort();
      if (gpuNames.length === 0) {
        gpuBody.innerHTML = '<tr><td colspan="6" class="empty">No measured GPU data in window.</td></tr>';
      }
      gpuNames.forEach(function (g) {
        var r = gpus[g];
        var tr = document.createElement("tr");
        [g, r.jobs, r.completed, r.preemption_rate_h ? r.preemption_rate_h.toFixed(2) : "0",
         r.avg_step_time_ms ? r.avg_step_time_ms.toFixed(0) + "ms" : "—",
         r.avg_recovery_dur_ms ? Math.round(r.avg_recovery_dur_ms) + "ms" : "—"
        ].forEach(function (v, i) {
          var td = document.createElement("td"); td.textContent = String(v); tr.appendChild(td);
        });
        gpuBody.appendChild(tr);
      });

      var poolBody = document.getElementById("rpt-pool-body");
      poolBody.textContent = "";
      var pools = sum.pool_breakdown || {};
      var poolNames = Object.keys(pools).sort();
      if (poolNames.length === 0) {
        poolBody.innerHTML = '<tr><td colspan="5" class="empty">No pool data — label nodes with provider/region.</td></tr>';
      }
      poolNames.forEach(function (p) {
        var r = pools[p];
        var label = p.indexOf("||") >= 0
          ? p.replace(/\|\|$/, "· unlabeled")
          : p.split("|").join(" · ");
        var tr = document.createElement("tr");
        [label, r.jobs, r.completed,
         r.preemption_rate_h ? r.preemption_rate_h.toFixed(2) : "0",
         r.avg_step_time_ms ? r.avg_step_time_ms.toFixed(0) + "ms" : "—"
        ].forEach(function (v) {
          var td = document.createElement("td"); td.textContent = String(v); tr.appendChild(td);
        });
        poolBody.appendChild(tr);
      });

      var wlBody = document.getElementById("rpt-workload-body");
      wlBody.textContent = "";
      var wls = sum.workload_breakdown || {};
      var wlNames = Object.keys(wls).sort();
      if (wlNames.length === 0) {
        wlBody.innerHTML = '<tr><td colspan="5" class="empty">No workload data in window.</td></tr>';
      }
      wlNames.forEach(function (w) {
        var r = wls[w];
        var tr = document.createElement("tr");
        [w === "batch_inference" ? "Batch inference" : "Training",
         r.jobs, r.completed,
         r.preemption_rate_h ? r.preemption_rate_h.toFixed(2) : "0",
         r.avg_step_time_ms ? r.avg_step_time_ms.toFixed(0) + "ms" : "—"
        ].forEach(function (v) {
          var td = document.createElement("td"); td.textContent = String(v); tr.appendChild(td);
        });
        wlBody.appendChild(tr);
      });

      var dEl = document.getElementById("rpt-demand-body");
      dEl.textContent = "";
      if (fc && fc.demand) {
        kv(dEl, "submits_1h", String(fc.demand.submits_1h));
        kv(dEl, "submits_24h", String(fc.demand.submits_24h));
        kv(dEl, "completions_1h", String(fc.demand.completions_1h));
        kv(dEl, "completions_24h", String(fc.demand.completions_24h));
        kv(dEl, "preemptions_24h", String(fc.demand.preemptions_24h), "warn");
      } else {
        kv(dEl, "demand", "history disabled", "dim");
      }

      var bEl = document.getElementById("rpt-billing-body");
      bEl.textContent = "";
      if (bill) {
        kv(bEl, "jobs", String(bill.total_jobs) + " (" + bill.completed_jobs + " done)", "info");
        kv(bEl, "on_demand", usd(bill.estimated_on_demand_usd));
        kv(bEl, "spot", usd(bill.estimated_spot_usd));
        kv(bEl, "platform_fee", usd(bill.platform_fee_usd));
        kv(bEl, "net_savings", usd(bill.net_savings_usd) + " (" + pct(bill.net_savings_fraction) + ")", "ok");
        kv(bEl, "observed_active", bill.observed_active_sec ? Number(bill.observed_active_sec).toFixed(1) + "s" : "—");
      } else {
        kv(bEl, "billing", "unavailable", "dim");
      }
    }).catch(function (err) {
      document.getElementById("report-sub").textContent = "Report failed: " + err.message;
    });
  }

  /* ---------- Refresh orchestration ---------- */
  function refreshCurrent() {
    fetchHealth();
    if (currentView === "workloads") {
      fetchJobs(); fetchForecast();
    } else if (currentView === "fleet") {
      fetchNodes(); fetchFleetRank(); fetchPlacement(); fetchBilling();
    } else if (currentView === "ops") {
      fetchMetrics(); fetchReadyz(); fetchAnalyticsSummary(); fetchJobs();
    } else if (currentView === "gov") {
      fetchMetrics();
    } else if (currentView === "report") {
      fetchReport();
    } else if (currentView === "job" && currentJobId) {
      loadJobDetail(currentJobId);
    }
  }

  orgInput.addEventListener("change", function () { orgLabel.textContent = orgId(); refreshCurrent(); });
  document.getElementById("report-window").addEventListener("change", fetchReport);
  document.getElementById("report-print").addEventListener("click", function () { window.print(); });
  apiKeyInput.addEventListener("change", persistApiKey);
  refreshBtn.addEventListener("click", refreshCurrent);
  document.addEventListener("keydown", function (e) {
    if (e.key === "Escape" && modal.classList.contains("open")) modal.classList.remove("open");
  });

  setInterval(function () {
    document.getElementById("footer-clock").textContent = new Date().toLocaleTimeString();
  }, 1000);
  document.getElementById("footer-clock").textContent = new Date().toLocaleTimeString();

  fetchGpuList();
  showView("workloads");
  setInterval(refreshCurrent, 5000);
})();
</script>
</body>
</html>`
