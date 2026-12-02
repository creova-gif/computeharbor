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
<title>ComputeHarbor Status &amp; Ops Console</title>
<meta name="description" content="ComputeHarbor control-plane console: worker fleet and placement, observability and ops health, governance and API keys.">
<link rel="preconnect" href="https://fonts.googleapis.com">
<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>
<link href="https://fonts.googleapis.com/css2?family=Space+Grotesk:wght@500;600;700&family=Inter:wght@400;500;600&family=JetBrains+Mono:wght@400;500&display=swap" rel="stylesheet">
<style>
  :root {
    --bg: #131917;
    --card: #1C2623;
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
    position: absolute;
    left: -9999px;
    top: 0;
    background: var(--patina);
    color: #0E1A16;
    padding: 8px 14px;
    border-radius: 6px;
    font-size: 0.875rem;
    font-weight: 600;
    text-decoration: none;
    z-index: 100;
  }
  .skip-link:focus {
    position: fixed;
    left: 16px;
    top: 16px;
  }
  .sr-only {
    position: absolute;
    width: 1px;
    height: 1px;
    padding: 0;
    margin: -1px;
    overflow: hidden;
    clip: rect(0, 0, 0, 0);
    white-space: nowrap;
    border: 0;
  }
  body {
    margin: 0;
    background: var(--bg);
    color: var(--text-hi);
    font-family: var(--font-body);
    font-size: 14px;
    line-height: 1.55;
    -webkit-font-smoothing: antialiased;
  }
  .container { max-width: 1280px; margin: 0 auto; padding: 0 32px 48px; }

  /* Top bar */
  .topbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 20px;
    padding: 20px 32px;
    border-bottom: 1px solid var(--hairline);
    flex-wrap: wrap;
    max-width: 1280px;
    margin: 0 auto;
  }
  .brand { display: flex; align-items: center; gap: 12px; text-decoration: none; }
  .brand .mark { display: flex; align-items: center; }
  .brand .mark .hull { width: 18px; height: 27px; border: 4px solid var(--patina); box-sizing: border-box; display: flex; justify-content: flex-end; align-items: flex-start; }
  .brand .mark .hull i { width: 7px; height: 7px; background: var(--patina); display: block; margin: 1px 1px 0 0; }
  .brand .mark .wake { display: flex; align-items: center; gap: 4px; }
  .brand .mark .wake b { display: block; height: 4px; background: var(--patina); }
  .brand .mark .wake b:nth-child(1) { width: 9px; }
  .brand .mark .wake b:nth-child(2) { width: 4px; background: var(--copper); }
  .brand .name { font-family: var(--font-display); font-size: 17px; font-weight: 700; color: var(--text-hi); }
  .brand .tag { font-family: var(--font-mono); font-size: 10px; letter-spacing: 0.14em; color: var(--text-low); text-transform: uppercase; margin-left: 4px; }

  /* View tabs */
  .tabs { display: flex; gap: 4px; }
  .tab {
    background: none;
    border: none;
    border-bottom: 2px solid transparent;
    color: var(--text-mid);
    font-family: var(--font-body);
    font-size: 13px;
    font-weight: 500;
    padding: 10px 14px;
    cursor: pointer;
    border-radius: 6px 6px 0 0;
  }
  .tab:hover { color: var(--text-hi); }
  .tab[aria-selected="true"] { color: var(--text-hi); border-bottom-color: var(--patina); }
  .tab:focus-visible { outline: 2px solid var(--patina-bright); outline-offset: 2px; }

  /* Controls */
  .controls { display: flex; flex-wrap: wrap; align-items: center; gap: 10px; }
  .field { display: inline-flex; align-items: center; gap: 6px; }
  label { font-size: 11px; color: var(--text-low); font-weight: 500; font-family: var(--font-mono); letter-spacing: 0.04em; }
  input[type="text"], input[type="password"] {
    background: var(--card);
    color: var(--text-hi);
    border: 1px solid var(--hairline);
    border-radius: 6px;
    padding: 7px 11px;
    font-size: 0.82rem;
    font-family: var(--font-mono);
    min-width: 150px;
  }
  input::placeholder { color: var(--text-low); }
  a:focus-visible,
  button:focus-visible,
  input:focus-visible,
  [tabindex]:focus-visible {
    outline: 2px solid var(--patina-bright);
    outline-offset: 2px;
  }
  button.btn {
    background: var(--patina);
    color: #0E1A16;
    border: none;
    border-radius: 6px;
    padding: 8px 16px;
    font-size: 0.82rem;
    font-weight: 600;
    font-family: var(--font-body);
    cursor: pointer;
  }
  button.btn:hover { background: var(--patina-bright); }
  button.btn:disabled { opacity: 0.6; cursor: wait; }

  .badge {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 4px 10px;
    border-radius: 9999px;
    font-size: 0.72rem;
    font-weight: 600;
    font-family: var(--font-mono);
    background: var(--card);
    border: 1px solid var(--hairline);
    color: var(--text-mid);
  }
  .badge.ok { color: var(--patina-bright); border-color: rgba(46, 125, 107, 0.55); }
  .badge.err { color: #E08A72; border-color: rgba(176, 73, 47, 0.6); }

  /* View headers */
  .view-head { padding: 28px 0 20px; border-bottom: 1px solid var(--hairline); margin-bottom: 20px; }
  .kicker { font-family: var(--font-mono); font-size: 11px; letter-spacing: 0.12em; color: var(--text-low); text-transform: uppercase; }
  .view-head h1 { font-family: var(--font-display); font-size: 26px; font-weight: 600; color: var(--text-hi); margin: 8px 0 6px; letter-spacing: -0.01em; }
  .view-head .sub { font-size: 13px; color: var(--text-mid); max-width: 760px; }
  .view-head .meta { font-family: var(--font-mono); font-size: 11px; color: var(--text-low); margin-top: 8px; }

  /* Stat strip */
  .stat-strip {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(210px, 1fr));
    gap: 14px;
    margin-bottom: 20px;
  }
  .stat-card {
    background: var(--card);
    border: 1px solid var(--hairline);
    border-radius: 8px;
    padding: 14px 16px;
  }
  .stat-card .lbl { font-family: var(--font-mono); font-size: 10px; letter-spacing: 0.08em; color: var(--text-low); text-transform: uppercase; }
  .stat-card .val { font-family: var(--font-display); font-size: 24px; font-weight: 600; color: var(--text-hi); margin-top: 6px; line-height: 1.2; }
  .stat-card .val.patina { color: var(--patina-bright); }
  .stat-card .val.copper { color: var(--copper); }
  .stat-card .val.ochre { color: var(--ochre); }
  .stat-card .val.rust { color: #E08A72; }
  .stat-card .sub2 { font-family: var(--font-mono); font-size: 10px; color: var(--text-low); margin-top: 6px; }

  /* Panels */
  .panel {
    background: var(--card);
    border: 1px solid var(--hairline);
    border-radius: 8px;
    margin-bottom: 20px;
    overflow: hidden;
  }
  .panel-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 12px;
    padding: 13px 18px;
    border-bottom: 1px solid var(--hairline);
  }
  .panel-title { font-size: 13px; font-weight: 600; margin: 0; color: var(--text-hi); font-family: var(--font-body); }
  .panel-meta { font-size: 10px; color: var(--text-low); font-family: var(--font-mono); }
  .panel-foot {
    border-top: 1px solid var(--hairline);
    padding: 10px 18px;
    font-size: 11px;
    color: var(--text-low);
  }
  .grid-2 { display: grid; grid-template-columns: 1.35fr 1fr; gap: 20px; margin-bottom: 20px; }
  .grid-2-even { display: grid; grid-template-columns: 1fr 1fr; gap: 20px; margin-bottom: 20px; }
  .grid-ops { display: grid; grid-template-columns: 1.4fr 1fr; gap: 16px; margin-bottom: 16px; }

  .table-wrap { overflow-x: auto; }
  table { width: 100%; border-collapse: collapse; font-size: 12px; }
  th, td { padding: 10px 18px; text-align: left; border-bottom: 1px solid var(--hairline-soft); white-space: nowrap; }
  th {
    color: var(--text-low);
    font-weight: 500;
    font-size: 10px;
    font-family: var(--font-mono);
    letter-spacing: 0.08em;
    text-transform: uppercase;
    background: rgba(19, 25, 23, 0.5);
  }
  tr:last-child td { border-bottom: none; }
  td { font-family: var(--font-mono); font-size: 12px; color: var(--text-mid); }
  td.hi { color: var(--text-hi); }
  td.dim { color: var(--text-low); }
  .num { text-align: right; font-variant-numeric: tabular-nums; }
  .mono-body { font-family: var(--font-mono); }
  .body-text { font-family: var(--font-body); }

  .status-pill {
    display: inline-block;
    padding: 3px 8px;
    border-radius: 3px;
    font-size: 10.5px;
    font-weight: 600;
    font-family: var(--font-body);
    letter-spacing: 0.02em;
    background: rgba(242, 238, 227, 0.06);
    color: var(--text-mid);
  }
  .status-running, .status-completed, .pill-ok { background: rgba(46, 125, 107, 0.22); color: var(--patina-bright); }
  .status-migrating, .status-preempted, .status-pending, .pill-warn { background: rgba(192, 138, 40, 0.18); color: var(--ochre); }
  .status-queued { background: rgba(78, 113, 131, 0.22); color: #9CC3D4; }
  .status-failed, .status-cancelled, .pill-err { background: rgba(176, 73, 47, 0.22); color: #E08A72; }

  /* Placement cards */
  .place-list { display: flex; flex-direction: column; gap: 10px; padding: 16px 18px; }
  .place-card {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 14px;
    border: 1px solid var(--hairline);
    border-radius: 6px;
    padding: 12px 14px;
  }
  .place-card.top { border-color: var(--patina); background: rgba(46, 125, 107, 0.10); }
  .place-card .p-name { font-family: var(--font-mono); font-size: 12px; font-weight: 500; color: var(--text-hi); }
  .place-card .p-sub { font-family: var(--font-body); font-size: 11px; color: var(--text-low); margin-top: 2px; }
  .place-card .p-price { font-family: var(--font-mono); font-size: 13px; font-weight: 500; color: var(--text-hi); white-space: nowrap; }
  .place-card.top .p-price { color: var(--patina-bright); font-weight: 600; }
  .place-card.dimmed .p-price { color: var(--text-low); }

  /* Latency bars */
  .bars { display: flex; align-items: flex-end; gap: 6px; padding: 18px; min-height: 120px; }
  .bar { flex: 1 1 0; border-radius: 2px; min-height: 4px; }
  .bar.b2xx { background: var(--patina); }
  .bar.b3xx { background: var(--slate); }
  .bar.b4xx { background: var(--ochre); }
  .bar.b5xx { background: var(--rust); }
  .bar-legend { display: flex; gap: 14px; flex-wrap: wrap; padding: 0 18px 12px; font-family: var(--font-mono); font-size: 10px; color: var(--text-low); }
  .bar-legend i { display: inline-block; width: 8px; height: 8px; border-radius: 2px; margin-right: 5px; vertical-align: -1px; }

  /* Checkpoint / webhook rows */
  .kv-rows { display: flex; flex-direction: column; gap: 8px; padding: 14px 18px; }
  .kv-row { display: flex; justify-content: space-between; align-items: baseline; gap: 10px; }
  .kv-row .k { font-family: var(--font-mono); font-size: 11px; color: var(--text-mid); }
  .kv-row .v { font-family: var(--font-mono); font-size: 10px; }
  .v.ok { color: var(--patina-bright); }
  .v.warn { color: var(--ochre); }
  .v.err { color: #E08A72; }
  .v.info { color: #9CC3D4; }

  /* Ledger */
  .ledger { border: 1px solid var(--hairline); border-radius: 8px; overflow: hidden; margin-bottom: 20px; }
  .ledger-row { display: flex; padding: 14px 20px; }
  .ledger-row + .ledger-row { border-top: 1px solid var(--hairline-soft); }
  .ledger-row .k { flex: 1; font-family: var(--font-mono); font-size: 11px; letter-spacing: 0.06em; color: var(--text-low); text-transform: uppercase; }
  .ledger-row .v { font-family: var(--font-mono); font-size: 13px; color: var(--text-mid); }
  .ledger-row.total { background: rgba(46, 125, 107, 0.08); }
  .ledger-row.total .k { color: var(--patina-bright); }
  .ledger-row.total .v { font-family: var(--font-display); font-size: 19px; font-weight: 600; color: var(--copper); }

  /* Note cards */
  .note-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; margin-bottom: 20px; }
  .note-card { background: var(--card); border: 1px solid var(--hairline); border-radius: 8px; padding: 14px 16px; }
  .note-card h3 { font-size: 12px; font-weight: 600; color: var(--text-hi); margin: 0 0 6px; font-family: var(--font-body); }
  .note-card p { font-size: 11.5px; color: var(--text-mid); margin: 0; line-height: 1.5; }

  pre.metrics {
    margin: 0;
    padding: 16px 18px;
    background: rgba(19, 25, 23, 0.6);
    color: var(--text-mid);
    font-family: var(--font-mono);
    font-size: 11px;
    line-height: 1.5;
    overflow-x: auto;
    max-height: 340px;
  }
  .empty { padding: 18px; color: var(--text-low); font-size: 12px; font-family: var(--font-body); }
  .empty.error-text { color: #E08A72; }
  .auth-banner {
    display: none;
    background: rgba(176, 73, 47, 0.14);
    border: 1px solid rgba(176, 73, 47, 0.55);
    color: #F0C4B4;
    border-radius: 8px;
    padding: 10px 14px;
    margin-bottom: 18px;
    font-size: 13px;
    font-weight: 500;
  }
  .auth-banner.visible { display: block; }
  .view[hidden] { display: none; }

  .footer {
    margin-top: 28px;
    padding-top: 16px;
    border-top: 1px solid var(--hairline);
    color: var(--text-low);
    font-size: 11px;
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    gap: 8px;
    font-family: var(--font-mono);
  }

  @media (max-width: 960px) {
    .grid-2, .grid-2-even, .grid-ops, .note-grid { grid-template-columns: 1fr; }
    .topbar { flex-direction: column; align-items: stretch; }
    .tabs { overflow-x: auto; }
    .controls { flex-direction: column; align-items: stretch; }
    .field { flex-direction: column; align-items: stretch; }
    input[type="text"], input[type="password"], button.btn { width: 100%; min-width: 0; }
    .container, .topbar { padding-left: 18px; padding-right: 18px; }
  }
</style>
</head>
<body>
<a class="skip-link" href="#main-content">Skip to main content</a>

<header class="topbar">
  <a class="brand" href="/ui" aria-label="ComputeHarbor console home">
    <span class="mark">
      <span class="hull"><i></i></span>
      <span class="wake"><b></b><b></b></span>
    </span>
    <span class="name">ComputeHarbor</span>
    <span class="tag">Control Plane Console</span>
  </a>
  <nav class="tabs" role="tablist" aria-label="Console views">
    <button class="tab" id="tab-fleet" type="button" role="tab" aria-selected="true" aria-controls="view-fleet">Fleet &amp; Placement</button>
    <button class="tab" id="tab-ops" type="button" role="tab" aria-selected="false" aria-controls="view-ops">Observability &amp; Ops</button>
    <button class="tab" id="tab-gov" type="button" role="tab" aria-selected="false" aria-controls="view-gov">Governance &amp; Keys</button>
  </nav>
  <div class="controls" role="search" aria-label="Console filters and authentication">
    <span id="health-badge" class="badge" role="status" aria-live="polite">Checking...</span>
    <div class="field">
      <label for="orgInput">X-Org-ID</label>
      <input id="orgInput" type="text" value="org-demo" autocomplete="off">
    </div>
    <div class="field">
      <label for="apiKeyInput">API Key</label>
      <input id="apiKeyInput" type="password" placeholder="Optional Bearer API key" autocomplete="off">
    </div>
    <button id="refresh-btn" class="btn" type="button">Refresh</button>
  </div>
</header>

<div class="container">
  <main id="main-content" tabindex="-1">
    <div id="auth-error-banner" class="auth-banner" role="alert" aria-live="polite">API key required or invalid</div>

    <!-- ============ VIEW 1 · FLEET & PLACEMENT ============ -->
    <section id="view-fleet" class="view" role="tabpanel" aria-labelledby="tab-fleet">
      <div class="view-head">
        <div class="kicker">Section 10 · Console — Workers &amp; Scheduling</div>
        <h1>Worker Fleet &amp; Placement</h1>
        <div class="sub">Worker inventory, lease &amp; heartbeat state, spot-fleet rankings, and placement estimates from the cost model.</div>
        <div class="meta">/v1/jobs · /v1/fleet/rank · /v1/cost/rank · /v1/billing/summary</div>
      </div>

      <section class="stat-strip" aria-label="Fleet and savings indicators" aria-live="polite">
        <div class="stat-card">
          <div class="lbl">Net Spot Savings</div>
          <div id="kpi-savings" class="val patina">--</div>
          <div id="kpi-savings-sub" class="sub2">Waiting for billing summary</div>
        </div>
        <div class="stat-card">
          <div class="lbl">Est. Spot vs On-Demand</div>
          <div id="kpi-spend" class="val">--</div>
          <div id="kpi-spend-sub" class="sub2">--</div>
        </div>
        <div class="stat-card">
          <div class="lbl">Organization Jobs</div>
          <div id="kpi-jobs" class="val">--</div>
          <div id="kpi-jobs-sub" class="sub2">--</div>
        </div>
        <div class="stat-card">
          <div class="lbl">Top Spot Pool (24GB+ VRAM)</div>
          <div id="kpi-top-pool" class="val">--</div>
          <div id="kpi-top-pool-sub" class="sub2">--</div>
        </div>
      </section>

      <div class="grid-2">
        <section class="panel" aria-labelledby="workers-heading">
          <div class="panel-header">
            <h2 id="workers-heading" class="panel-title">Workers</h2>
            <span class="panel-meta">lease · heartbeat · job</span>
          </div>
          <div id="workers-body" class="table-wrap" aria-live="polite">
            <table aria-label="Worker assignments">
              <thead>
                <tr>
                  <th scope="col">Node</th>
                  <th scope="col">Job</th>
                  <th scope="col">Lease</th>
                  <th scope="col">Heartbeat</th>
                  <th scope="col" class="num">Progress</th>
                </tr>
              </thead>
              <tbody>
                <tr><td colspan="5" class="empty">Loading workers...</td></tr>
              </tbody>
            </table>
          </div>
          <div class="panel-foot">Derived from org job leases — no dedicated worker-inventory endpoint exists yet. Stale leases are reclaimed by the coordinator; the job requeues rather than fails.</div>
        </section>

        <section class="panel" aria-labelledby="placement-heading">
          <div class="panel-header">
            <h2 id="placement-heading" class="panel-title">Placement ranking</h2>
            <span class="panel-meta">/v1/cost/rank?min_vram=24&amp;hours=6</span>
          </div>
          <div id="placement-body" aria-live="polite">
            <div class="place-list"><div class="empty">Loading placement estimates...</div></div>
          </div>
          <div class="panel-foot">Estimates from the cost model — catalog pricing + preemption overhead. Not a live quote.</div>
        </section>
      </div>

      <section class="panel" aria-labelledby="fleet-heading">
        <div class="panel-header">
          <h2 id="fleet-heading" class="panel-title">Spot Fleet Rankings (min_vram=24)</h2>
          <span id="fleet-meta" class="panel-meta">/v1/fleet/rank?min_vram=24</span>
        </div>
        <div id="fleet-body" class="table-wrap" aria-live="polite">
          <table aria-label="Spot Fleet Rankings">
            <thead>
              <tr>
                <th scope="col">GPU</th>
                <th scope="col">Provider</th>
                <th scope="col">Region</th>
                <th scope="col" class="num">VRAM</th>
                <th scope="col" class="num">Spot/hr</th>
                <th scope="col" class="num">On-Demand/hr</th>
                <th scope="col" class="num">Effective/hr</th>
                <th scope="col" class="num">Net Savings</th>
                <th scope="col" class="num">Availability</th>
                <th scope="col" class="num">Score</th>
              </tr>
            </thead>
            <tbody>
              <tr><td colspan="10" class="empty">Loading fleet rankings...</td></tr>
            </tbody>
          </table>
        </div>
      </section>

      <section class="panel" aria-labelledby="jobs-heading">
        <div class="panel-header">
          <h2 id="jobs-heading" class="panel-title">Organization Jobs</h2>
          <span id="jobs-meta" class="panel-meta">/v1/jobs</span>
        </div>
        <div id="jobs-body" class="table-wrap" aria-live="polite">
          <table aria-label="Organization Jobs">
            <thead>
              <tr>
                <th scope="col">Job ID</th>
                <th scope="col">GPU</th>
                <th scope="col">Status</th>
                <th scope="col">Worker</th>
                <th scope="col" class="num">Progress</th>
                <th scope="col" class="num">Preemptions</th>
                <th scope="col" class="num">Last Recovery</th>
                <th scope="col">Updated</th>
              </tr>
            </thead>
            <tbody>
              <tr><td colspan="8" class="empty">Loading jobs...</td></tr>
            </tbody>
          </table>
        </div>
      </section>

      <section class="panel" aria-labelledby="ledger-heading">
        <div class="panel-header">
          <h2 id="ledger-heading" class="panel-title">Cost ledger — org spend estimate</h2>
          <span class="panel-meta">/v1/billing/summary</span>
        </div>
        <div class="ledger" id="billing-ledger" aria-live="polite">
          <div class="ledger-row"><span class="k">On-demand estimate</span><span class="v" id="ledger-ondemand">--</span></div>
          <div class="ledger-row"><span class="k">Raw spot estimate</span><span class="v" id="ledger-spot">--</span></div>
          <div class="ledger-row"><span class="k">Platform fee (12% of savings)</span><span class="v" id="ledger-fee">--</span></div>
          <div class="ledger-row total"><span class="k">Net spot savings</span><span class="v" id="ledger-net">--</span></div>
        </div>
        <div class="note-grid">
          <div class="note-card">
            <h3>Lease model</h3>
            <p>Assignment, heartbeat, stale-lease reclaim and graceful drain map 1:1 to <code>pkg/orchestrator</code>. SIGTERM → checkpoint → re-berth is the core loop.</p>
          </div>
          <div class="note-card">
            <h3>Scope</h3>
            <p>Fleet rankings and placement estimates come from the static cost catalog — catalog pricing, not live provider inventory. Your bill may differ.</p>
          </div>
        </div>
      </section>
    </section>

    <!-- ============ VIEW 2 · OBSERVABILITY & OPS ============ -->
    <section id="view-ops" class="view" role="tabpanel" aria-labelledby="tab-ops" hidden>
      <div class="view-head">
        <div class="kicker">Section 11 · Console — Telemetry</div>
        <h1>Observability &amp; Ops Health</h1>
        <div class="sub">Extends the documented /healthz, /readyz and /metrics endpoints. Live counters below — no fabricated telemetry.</div>
        <div class="meta">/healthz · /readyz · /metrics · /v1/jobs</div>
      </div>

      <section class="stat-strip" aria-label="Operations health indicators" aria-live="polite">
        <div class="stat-card">
          <div class="lbl">Control Plane</div>
          <div id="ops-ready" class="val patina">--</div>
          <div id="ops-ready-sub" class="sub2">/readyz</div>
        </div>
        <div class="stat-card">
          <div class="lbl">Jobs by State</div>
          <div id="ops-jobs" class="val">--</div>
          <div id="ops-jobs-sub" class="sub2">from /metrics</div>
        </div>
        <div class="stat-card">
          <div class="lbl">Worker Heartbeats</div>
          <div id="ops-hb" class="val">--</div>
          <div id="ops-hb-sub" class="sub2">fresh / assigned (org jobs)</div>
        </div>
        <div class="stat-card">
          <div class="lbl">Webhooks</div>
          <div id="ops-wh" class="val">--</div>
          <div id="ops-wh-sub" class="sub2">delivery counters</div>
        </div>
      </section>

      <div class="grid-ops">
        <section class="panel" aria-labelledby="latency-heading">
          <div class="panel-header">
            <h2 id="latency-heading" class="panel-title">HTTP requests by status class</h2>
            <span class="panel-meta">request_id correlated · /metrics</span>
          </div>
          <div id="latency-body" class="bars" aria-live="polite">
            <div class="empty">Loading metrics...</div>
          </div>
          <div class="bar-legend" id="latency-legend">
            <span><i style="background:var(--patina)"></i>2xx</span>
            <span><i style="background:var(--slate)"></i>3xx</span>
            <span><i style="background:var(--ochre)"></i>4xx</span>
            <span><i style="background:var(--rust)"></i>5xx</span>
          </div>
          <div class="panel-foot" id="latency-foot">Bar height = share of requests by status class. Avg latency: --</div>
        </section>

        <section class="panel" aria-labelledby="ckpt-heading">
          <div class="panel-header">
            <h2 id="ckpt-heading" class="panel-title">Checkpoint activity</h2>
            <span class="panel-meta">commit + verify · org jobs</span>
          </div>
          <div id="ckpt-body" class="kv-rows" aria-live="polite">
            <div class="empty">Loading checkpoints...</div>
          </div>
          <div class="panel-foot">Latest committed checkpoint per job. Failed integrity → job re-queues; never silently marked recovered.</div>
        </section>
      </div>

      <section class="panel" aria-labelledby="fail-heading">
        <div class="panel-header">
          <h2 id="fail-heading" class="panel-title">Recovery &amp; failures</h2>
          <span class="panel-meta">org jobs · preemptions + terminal states</span>
        </div>
        <div id="fail-body" class="kv-rows" aria-live="polite">
          <div class="empty">Loading job events...</div>
        </div>
      </section>

      <section class="panel" aria-labelledby="metrics-heading">
        <div class="panel-header">
          <h2 id="metrics-heading" class="panel-title">Raw control-plane metrics</h2>
          <span id="metrics-meta" class="panel-meta">/metrics · Prometheus text format</span>
        </div>
        <pre id="metrics-body" class="metrics" aria-live="polite">Loading metrics...</pre>
      </section>
    </section>

    <!-- ============ VIEW 3 · GOVERNANCE & API KEYS ============ -->
    <section id="view-gov" class="view" role="tabpanel" aria-labelledby="tab-gov" hidden>
      <div class="view-head">
        <div class="kicker">Section 12 · Console — Governance</div>
        <h1>Governance &amp; API Keys</h1>
        <div class="sub">Org-scoped Bearer auth, per-org rate limits, and webhook delivery counters — matching documented controls. Key material is masked only; there is no key-management API endpoint, so this view shows the session credential state.</div>
        <div class="meta">ScopedBearerAuthMiddleware · OrgRateLimiter · X-Org-ID</div>
      </div>

      <div class="grid-2">
        <section class="panel" aria-labelledby="keys-heading">
          <div class="panel-header">
            <h2 id="keys-heading" class="panel-title">API keys — session credential</h2>
            <span class="panel-meta">masked · never rendered in full</span>
          </div>
          <div class="table-wrap">
            <table aria-label="API keys">
              <thead>
                <tr>
                  <th scope="col">Key</th>
                  <th scope="col">Scope</th>
                  <th scope="col">Rate Limit</th>
                  <th scope="col">Status</th>
                </tr>
              </thead>
              <tbody id="keys-body">
                <tr><td colspan="4" class="empty">No credential entered — paste a Bearer API key above.</td></tr>
              </tbody>
            </table>
          </div>
          <div class="panel-foot">Key provisioning is server-side (<code>WithOrgAPIKeys</code> / <code>COMPUTEHARBOR_ORG_API_KEYS</code>). There is no <code>/v1/keys</code> endpoint — no create/revoke/rotate UI is shown rather than simulating one.</div>
        </section>

        <div style="display:flex;flex-direction:column;gap:20px;">
          <section class="panel" aria-labelledby="wh-heading">
            <div class="panel-header">
              <h2 id="wh-heading" class="panel-title">Webhook delivery counters</h2>
              <span class="panel-meta">/metrics · HMAC-signed</span>
            </div>
            <div id="gov-wh-body" class="kv-rows" aria-live="polite">
              <div class="empty">Loading webhook stats...</div>
            </div>
            <div class="panel-foot">Counters from the webhook dispatcher. Failed deliveries dead-letter; dropped events are counted, never silently lost.</div>
          </section>

          <section class="panel" aria-labelledby="tenant-heading">
            <div class="panel-header">
              <h2 id="tenant-heading" class="panel-title">Tenant boundaries</h2>
            </div>
            <div class="kv-rows">
              <div class="kv-row"><span class="k body-text" style="font-family:var(--font-body);font-size:11.5px;">· Jobs scoped to organization on every coordinator op (X-Org-ID)</span></div>
              <div class="kv-row"><span class="k body-text" style="font-family:var(--font-body);font-size:11.5px;">· Org-scoped Bearer tokens map token → org server-side</span></div>
              <div class="kv-row"><span class="k body-text" style="font-family:var(--font-body);font-size:11.5px;">· Per-org token-bucket rate limiting at the API layer</span></div>
              <div class="kv-row"><span class="k body-text" style="font-family:var(--font-body);font-size:11.5px;">· Graceful worker drain before lease revocation</span></div>
              <div class="kv-row"><span class="k" style="color:var(--text-low);font-family:var(--font-body);font-size:11.5px;">No SOC2/ISO claims — controls as implemented in code only.</span></div>
            </div>
          </section>
        </div>
      </div>
    </section>
  </main>

  <footer class="footer">
    <span>ComputeHarbor Control Plane Console · MIT licensed · Built by Creova</span>
    <span>Keyboard: Tab to navigate · Enter to refresh</span>
  </footer>
</div>

<script>
(function () {
  var orgInput = document.getElementById("orgInput");
  var apiKeyInput = document.getElementById("apiKeyInput");
  var authBanner = document.getElementById("auth-error-banner");
  var refreshBtn = document.getElementById("refresh-btn");
  var healthBadge = document.getElementById("health-badge");
  var API_KEY_STORAGE_KEY = "ch_api_key";
  var lastJobs = [];
  var lastMetrics = "";

  try {
    var savedKey = sessionStorage.getItem(API_KEY_STORAGE_KEY);
    if (savedKey) {
      apiKeyInput.value = savedKey;
    }
  } catch (e) {}

  function persistApiKey() {
    try {
      var val = (apiKeyInput.value || "").trim();
      if (val) {
        sessionStorage.setItem(API_KEY_STORAGE_KEY, val);
      } else {
        sessionStorage.removeItem(API_KEY_STORAGE_KEY);
      }
    } catch (e) {}
  }

  function buildHeaders(extra) {
    var headers = {};
    if (extra) {
      Object.keys(extra).forEach(function (k) { headers[k] = extra[k]; });
    }
    var token = (apiKeyInput.value || "").trim();
    if (token) {
      headers["Authorization"] = "Bearer " + token;
    }
    return headers;
  }

  function showAuthError() {
    authBanner.textContent = "API key required or invalid";
    authBanner.className = "auth-banner visible";
  }

  function clearAuthError() {
    authBanner.className = "auth-banner";
  }

  async function fetchJSON(url, extraHeaders) {
    var res = await fetch(url, { headers: buildHeaders(extraHeaders) });
    if (res.status === 401) {
      showAuthError();
    }
    var data = await res.json();
    if (!res.ok) {
      throw new Error(data.error || ("HTTP " + res.status));
    }
    return data;
  }

  function usd(v) {
    return "$" + Number(v || 0).toFixed(2);
  }
  function pct(v) {
    return (Number(v || 0) * 100).toFixed(1) + "%";
  }
  function esc(s) {
    return String(s == null ? "" : s)
      .replace(/&/g, "&amp;").replace(/</g, "&lt;").replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;").replace(/'/g, "&#39;");
  }
  // Pick first defined value across key spellings (Go structs without json tags
  // serialize with capitalized field names).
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
        if (cell && cell.nodeType) {
          td.appendChild(cell);
        } else {
          td.textContent = String(cell);
        }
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

  /* ---------- View tabs ---------- */
  var tabs = {
    fleet: document.getElementById("tab-fleet"),
    ops: document.getElementById("tab-ops"),
    gov: document.getElementById("tab-gov")
  };
  var views = {
    fleet: document.getElementById("view-fleet"),
    ops: document.getElementById("view-ops"),
    gov: document.getElementById("view-gov")
  };
  function switchView(name) {
    Object.keys(tabs).forEach(function (k) {
      var active = k === name;
      tabs[k].setAttribute("aria-selected", active ? "true" : "false");
      views[k].hidden = !active;
    });
  }
  tabs.fleet.addEventListener("click", function () { switchView("fleet"); });
  tabs.ops.addEventListener("click", function () { switchView("ops"); });
  tabs.gov.addEventListener("click", function () { switchView("gov"); renderKeys(); });

  /* ---------- Fleet view fetchers ---------- */
  async function fetchHealth() {
    try {
      var res = await fetch("/healthz", { headers: buildHeaders() });
      if (res.status === 401) {
        showAuthError();
      }
      var data = await res.json();
      if (res.ok && data.status === "ok") {
        healthBadge.textContent = "Health: OK";
        healthBadge.className = "badge ok";
      } else {
        healthBadge.textContent = "Health: Degraded";
        healthBadge.className = "badge err";
      }
    } catch (err) {
      healthBadge.textContent = "Health: Unreachable";
      healthBadge.className = "badge err";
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
        val.textContent = "READY";
        val.className = "val patina";
        sub.textContent = "/readyz 200";
      } else {
        val.textContent = String(data.status || "DEGRADED").toUpperCase();
        val.className = "val rust";
        sub.textContent = "/readyz " + res.status;
      }
    } catch (err) {
      val.textContent = "UNREACHABLE";
      val.className = "val rust";
      sub.textContent = "request failed";
    }
  }

  async function fetchBilling(orgId) {
    var savingsEl = document.getElementById("kpi-savings");
    var savingsSub = document.getElementById("kpi-savings-sub");
    var spendEl = document.getElementById("kpi-spend");
    var spendSub = document.getElementById("kpi-spend-sub");
    var set = function (id, v) { document.getElementById(id).textContent = v; };
    try {
      var data = await fetchJSON("/v1/billing/summary", { "X-Org-ID": orgId });
      savingsEl.textContent = usd(data.net_savings_usd);
      savingsEl.className = "val patina";
      savingsSub.textContent = pct(data.net_savings_fraction) + " net savings (" + usd(data.platform_fee_usd) + " fee)";
      spendEl.textContent = usd(data.estimated_spot_usd);
      spendEl.className = "val copper";
      spendSub.textContent = "vs " + usd(data.estimated_on_demand_usd) + " on-demand";
      set("kpi-jobs", String(data.total_jobs || 0));
      set("kpi-jobs-sub", (data.completed_jobs || 0) + " completed · " + (data.total_steps || 0) + " steps · " + (data.total_preemptions || 0) + " preemptions");
      set("ledger-ondemand", usd(data.estimated_on_demand_usd));
      set("ledger-spot", usd(data.estimated_spot_usd));
      set("ledger-fee", usd(data.platform_fee_usd));
      set("ledger-net", usd(data.net_savings_usd) + " saved (" + pct(data.net_savings_fraction) + ")");
    } catch (err) {
      savingsEl.textContent = "--";
      savingsSub.textContent = "Error: " + err.message;
      spendEl.textContent = "--";
      spendSub.textContent = "--";
      ["ledger-ondemand", "ledger-spot", "ledger-fee", "ledger-net"].forEach(function (id) {
        set(id, "unavailable");
      });
    }
  }

  async function fetchFleet() {
    var container = document.getElementById("fleet-body");
    var topPool = document.getElementById("kpi-top-pool");
    var topPoolSub = document.getElementById("kpi-top-pool-sub");
    try {
      var data = await fetchJSON("/v1/fleet/rank?min_vram=24");
      if (!Array.isArray(data) || data.length === 0) {
        topPool.textContent = "None";
        topPoolSub.textContent = "No matching pools";
        clearAndMsg(container, "No fleet pools matched min_vram=24.", false);
        return;
      }
      var best = data[0];
      topPool.textContent = best.pool.gpu + " (" + best.pool.provider + ")";
      topPoolSub.textContent = best.pool.region + " · " + usd(best.effective_hourly_usd) + "/hr · " + pct(best.net_savings_fraction) + " saved";

      var rows = data.map(function (item) {
        var p = item.pool;
        return [
          p.gpu,
          p.provider,
          p.region,
          p.vram_gb + " GB",
          usd(p.spot_hourly_usd),
          usd(p.on_demand_hourly_usd),
          usd(item.effective_hourly_usd),
          pct(item.net_savings_fraction),
          pct(p.availability_score),
          Number(item.composite_score || 0).toFixed(3)
        ];
      });
      container.textContent = "";
      container.appendChild(buildTable(
        ["GPU", "Provider", "Region", "VRAM", "Spot/hr", "On-Demand/hr", "Effective/hr", "Net Savings", "Availability", "Score"],
        rows,
        [false, false, false, true, true, true, true, true, true, true]
      ));
    } catch (err) {
      topPool.textContent = "--";
      topPoolSub.textContent = "Error: " + err.message;
      clearAndMsg(container, "Failed to load fleet rankings: " + err.message, true);
    }
  }

  async function fetchPlacement() {
    var container = document.getElementById("placement-body");
    try {
      // /v1/cost/rank serializes EstimateResult/PoolQuote without json tags,
      // so keys arrive capitalized (Quote.GPU, NetCustomerCostUSD, ...).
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
        var preempt = pick(q, "MeanPreemptionRateH", "mean_preemption_rate_h") || 0;
        var netCost = pick(item, "NetCustomerCostUSD", "net_customer_cost_usd") || 0;
        var netFrac = pick(item, "NetSavingsFraction", "net_savings_fraction") || 0;
        var onDemand = pick(item, "OnDemandCostUSD", "on_demand_cost_usd") || 0;

        var card = document.createElement("div");
        card.className = "place-card" + (i === 0 ? " top" : "");
        var left = document.createElement("div");
        var name = document.createElement("div");
        name.className = "p-name";
        name.textContent = gpu + " · " + provider + " " + region;
        var sub = document.createElement("div");
        sub.className = "p-sub";
        sub.textContent = "net " + usd(netCost) + " / " + (onDemand > 0 ? usd(onDemand) : "—") +
          " est. · " + pct(netFrac) + " saved · preempt " + Number(preempt).toFixed(2) + "/h · spot " + usd(spot) + "/h";
        left.appendChild(name);
        left.appendChild(sub);
        var price = document.createElement("div");
        price.className = "p-price";
        price.textContent = usd(spot) + "/h";
        card.appendChild(left);
        card.appendChild(price);
        list.appendChild(card);
      });
      container.textContent = "";
      container.appendChild(list);
    } catch (err) {
      clearAndMsg(container, "Failed to load placement estimates: " + err.message, true);
    }
  }

  async function fetchJobs(orgId) {
    var container = document.getElementById("jobs-body");
    var workersBody = document.getElementById("workers-body");
    try {
      var data = await fetchJSON("/v1/jobs", { "X-Org-ID": orgId });
      lastJobs = Array.isArray(data) ? data : [];
      renderWorkers();
      renderCheckpoints();
      renderFailures();
      if (lastJobs.length === 0) {
        clearAndMsg(container, "No jobs found for organization " + orgId + ".", false);
        return;
      }
      var rows = lastJobs.map(function (job) {
        return [
          job.job_id,
          job.gpu,
          statusPill(job.status),
          job.worker_node_id || "-",
          (job.current_step || 0) + " / " + (job.target_steps || 0),
          (job.preemption_count || 0) + " / " + (job.max_preemptions || 0),
          job.last_recovery_dur_ms ? (job.last_recovery_dur_ms + " ms") : "-",
          job.updated_at ? new Date(job.updated_at).toLocaleString() : "-"
        ];
      });
      container.textContent = "";
      container.appendChild(buildTable(
        ["Job ID", "GPU", "Status", "Worker", "Progress", "Preemptions", "Last Recovery", "Updated"],
        rows,
        [false, false, false, false, true, true, true, false]
      ));
      renderHeartbeatStat();
    } catch (err) {
      lastJobs = [];
      clearAndMsg(container, "Failed to load jobs: " + err.message, true);
      clearAndMsg(workersBody, "Failed to load jobs: " + err.message, true);
    }
  }

  function renderWorkers() {
    var workersBody = document.getElementById("workers-body");
    var assigned = lastJobs.filter(function (j) { return j.worker_node_id; });
    if (assigned.length === 0) {
      clearAndMsg(workersBody, "No worker assignments for organization " + (orgInput.value || "").trim() + ".", false);
      return;
    }
    var rows = assigned.map(function (job) {
      var hb = heartbeatAge(job.last_heartbeat_at);
      var hbCell = document.createElement("span");
      hbCell.style.color = hb !== null && hb < 30 ? "var(--patina-bright)" : (hb !== null && hb < 120 ? "var(--ochre)" : "var(--rust)");
      hbCell.textContent = "● " + fmtAge(hb);
      var pctCell = document.createElement("span");
      var denom = job.target_steps || 0;
      pctCell.textContent = denom > 0 ? Math.round(100 * (job.current_step || 0) / denom) + "%" : "—";
      return [
        job.worker_node_id,
        job.job_id,
        statusPill(job.status),
        hbCell,
        pctCell
      ];
    });
    workersBody.textContent = "";
    workersBody.appendChild(buildTable(
      ["Node", "Job", "Lease", "Heartbeat", "Progress"],
      rows,
      [false, false, false, false, true]
    ));
  }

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
      var k = document.createElement("span");
      k.className = "k";
      k.textContent = "ckpt_" + String(c.step).padStart(4, "0") + " · " + job.job_id;
      var v = document.createElement("span");
      v.className = "v " + (job.status === "COMPLETED" || job.status === "RUNNING" ? "ok" : "warn");
      v.textContent = (job.status === "COMPLETED" ? "verified ✓" : "step " + c.step + " · " + (c.flush_latency_ms ? c.flush_latency_ms + "ms flush" : "committed"));
      row.appendChild(k);
      row.appendChild(v);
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
      var k = document.createElement("span");
      k.className = "k";
      k.textContent = job.job_id + (job.worker_node_id ? " · " + job.worker_node_id : "");
      var v = document.createElement("span");
      var cls = "v";
      var txt;
      if (job.status === "FAILED") { cls += " err"; txt = "failed"; }
      else if (job.status === "CANCELLED") { cls += " warn"; txt = "cancelled"; }
      else if (job.last_recovery_dur_ms) { cls += " info"; txt = "recovered in " + job.last_recovery_dur_ms + "ms"; }
      else { cls += " warn"; txt = "preempted ×" + job.preemption_count; }
      v.className = cls;
      v.textContent = txt;
      row.appendChild(k);
      row.appendChild(v);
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
      el.textContent = "0/0";
      sub.textContent = "no assigned workers";
      return;
    }
    el.textContent = fresh + "/" + assigned.length;
    el.className = "val" + (fresh === assigned.length ? " patina" : " copper");
    sub.textContent = (assigned.length - fresh) + " stale or missing heartbeat";
  }

  async function fetchMetrics() {
    var pre = document.getElementById("metrics-body");
    try {
      var res = await fetch("/metrics", { headers: buildHeaders() });
      if (res.status === 401) {
        showAuthError();
      }
      var text = await res.text();
      if (!res.ok) {
        throw new Error("HTTP " + res.status);
      }
      lastMetrics = text;
      pre.textContent = text;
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
      jobsEl.textContent = "--";
      jobsSub.textContent = "no job metrics";
    } else {
      jobsEl.textContent = String(total);
      jobsEl.className = "val";
      jobsSub.textContent = statuses.map(function (s) {
        return s.toLowerCase().slice(0, 4) + " " + m.jobsByStatus[s];
      }).join(" · ");
    }

    var whEl = document.getElementById("ops-wh");
    var whSub = document.getElementById("ops-wh-sub");
    if (m.webhookDelivered === null && m.webhookFailed === null && m.webhookDropped === null) {
      whEl.textContent = "—";
      whSub.textContent = "no webhook dispatcher configured";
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
    var max = 0;
    classes.forEach(function (c) { if (m.httpByClass[c] > max) max = m.httpByClass[c]; });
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
      var share = max > 0 ? Math.max(4, Math.round(100 * m.httpByClass[c] / max)) : 4;
      bar.style.height = share + "%";
      bar.title = c + ": " + m.httpByClass[c] + " requests";
      body.appendChild(bar);
    });
    var avgMs = m.httpTotal > 0 ? (m.httpDurSum / m.httpTotal) * 1000 : 0;
    foot.textContent = "Bar height = share of requests by status class · " + m.httpTotal + " total · avg latency " + avgMs.toFixed(1) + "ms · preemptions " + m.preemptions + " · checkpoints " + m.checkpoints;
  }

  function renderGovWebhooks() {
    var el = document.getElementById("gov-wh-body");
    var m = parseMetrics(lastMetrics);
    if (m.webhookDelivered === null && m.webhookFailed === null && m.webhookDropped === null) {
      clearAndMsg(el, "No webhook dispatcher configured on this server — counters unavailable.", false);
      return;
    }
    el.textContent = "";
    var rows = [
      ["webhook.delivered", m.webhookDelivered || 0, "ok"],
      ["webhook.failed", m.webhookFailed || 0, (m.webhookFailed || 0) > 0 ? "err" : "ok"],
      ["webhook.dropped", m.webhookDropped || 0, (m.webhookDropped || 0) > 0 ? "warn" : "ok"]
    ];
    rows.forEach(function (r) {
      var row = document.createElement("div");
      row.className = "kv-row";
      var k = document.createElement("span");
      k.className = "k";
      k.textContent = r[0];
      var v = document.createElement("span");
      v.className = "v " + r[2];
      v.textContent = String(r[1]);
      row.appendChild(k);
      row.appendChild(v);
      el.appendChild(row);
    });
  }

  function maskKey(token) {
    if (!token) return "";
    if (token.length <= 8) return "••••••••";
    var head = token.slice(0, 3);
    var tail = token.slice(-4);
    return head + "…" + "•".repeat(Math.max(4, Math.min(12, token.length - 7))) + tail;
  }

  function renderKeys() {
    var tbody = document.getElementById("keys-body");
    var token = (apiKeyInput.value || "").trim();
    tbody.textContent = "";
    var tr = document.createElement("tr");
    var cells = [
      maskKey(token) || "—",
      "org-scoped Bearer · all /v1 routes",
      "server-configured (OrgRateLimiter)",
      token ? "ACTIVE" : "EMPTY"
    ];
    cells.forEach(function (c, i) {
      var td = document.createElement("td");
      if (i === 0) { td.className = "hi"; }
      if (i === 3) {
        var pill = document.createElement("span");
        pill.className = "status-pill " + (token ? "pill-ok" : "pill-warn");
        pill.textContent = c;
        td.appendChild(pill);
      } else {
        td.textContent = c;
      }
      tr.appendChild(td);
    });
    tbody.appendChild(tr);
  }

  async function refreshAll() {
    var orgId = (orgInput.value || "").trim() || "org-demo";
    orgInput.value = orgId;
    persistApiKey();
    clearAuthError();
    refreshBtn.disabled = true;
    try {
      await Promise.all([
        fetchHealth(),
        fetchReadyz(),
        fetchBilling(orgId),
        fetchFleet(),
        fetchPlacement(),
        fetchJobs(orgId),
        fetchMetrics()
      ]);
      renderKeys();
      renderHeartbeatStat();
    } finally {
      refreshBtn.disabled = false;
    }
  }

  refreshBtn.addEventListener("click", refreshAll);
  orgInput.addEventListener("keydown", function (e) {
    if (e.key === "Enter") refreshAll();
  });
  apiKeyInput.addEventListener("input", function () { persistApiKey(); renderKeys(); });
  apiKeyInput.addEventListener("keydown", function (e) {
    if (e.key === "Enter") refreshAll();
  });
  refreshAll();
})();
</script>
</body>
</html>
`
