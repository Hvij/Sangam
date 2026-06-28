// screens-p1.jsx — Phase 1 screens: Tables, MV, Workflows, Optimizer, Queries, Audit, Auth, Settings
// Each function returns a React fragment representing the FULL app frame at the given screen.

const I = window.SgI;
const { Topbar, Sidebar, PageHead, Pill, Btn, Sparkline, Motif, KV, Tabs, CodeBlock,
  DagNode, DagEdge, ArrowDef, NAV_PHASE1 } = window;

// ─────────────────────────────────────────────────────────────────
// Helper: format number, bytes, relative time
// ─────────────────────────────────────────────────────────────────
const fmt = {
  num: (n) => n.toLocaleString('en-US'),
  bytes: (b) => {
    const u = ['B','KB','MB','GB','TB'];
    let i = 0; while (b >= 1024 && i < u.length-1) { b /= 1024; i++; }
    return `${b.toFixed(b < 10 && i > 0 ? 1 : 0)} ${u[i]}`;
  },
};

// Random-ish sparkline values seeded by string
const spark = (seed, n = 24, base = 50, range = 30) => {
  let s = 0; for (let i = 0; i < seed.length; i++) s += seed.charCodeAt(i);
  return Array.from({ length: n }, (_, i) => {
    s = (s * 9301 + 49297) % 233280;
    return base + (s / 233280 - 0.5) * range * 2;
  });
};

// ─────────────────────────────────────────────────────────────────
// 1. TABLES LIST
// ─────────────────────────────────────────────────────────────────
const TABLES = [
  { db: 'healthkart_prod', t: 'bronze_orders',         eng: 'MergeTree',                rows: 412_891_223, b: 84.2 * 1024**3, mod: '2 min ago' },
  { db: 'healthkart_prod', t: 'bronze_order_items',    eng: 'MergeTree',                rows: 1_204_550_881, b: 218.6 * 1024**3, mod: '2 min ago' },
  { db: 'healthkart_prod', t: 'silver_orders_daily',   eng: 'AggregatingMergeTree',     rows: 1_823_445, b: 412 * 1024**2, mod: '8 min ago' },
  { db: 'healthkart_prod', t: 'silver_users_daily',    eng: 'SummingMergeTree',         rows: 945_120, b: 198 * 1024**2, mod: '6 min ago' },
  { db: 'healthkart_prod', t: 'gold_revenue_by_brand', eng: 'AggregatingMergeTree',     rows: 124_500, b: 38 * 1024**2, mod: '14 min ago' },
  { db: 'healthkart_prod', t: 'sessions_raw',          eng: 'MergeTree',                rows: 2_894_220_104, b: 540 * 1024**3, mod: '1 min ago' },
  { db: 'healthkart_prod', t: 'pageviews',             eng: 'MergeTree',                rows: 8_217_005_004, b: 1.4 * 1024**4, mod: '< 1 min' },
  { db: 'analytics',       t: 'fct_funnel_steps',      eng: 'ReplacingMergeTree',       rows: 5_412_889, b: 2.1 * 1024**3, mod: '32 min ago' },
  { db: 'analytics',       t: 'dim_users',             eng: 'ReplacingMergeTree',       rows: 12_493_211, b: 4.8 * 1024**3, mod: '1 h ago' },
  { db: 'analytics',       t: 'dim_products',          eng: 'ReplacingMergeTree',       rows: 84_119, b: 22 * 1024**2, mod: '4 h ago' },
  { db: 'analytics',       t: 'mv_funnel_target',      eng: 'AggregatingMergeTree',     rows: 1_204_882, b: 318 * 1024**2, mod: '7 min ago' },
  { db: 'staging',         t: 'shopify_orders_raw',    eng: 'MergeTree',                rows: 9_812_004, b: 6.4 * 1024**3, mod: '2 h ago' },
];

const TablesList = () => (
  <div className="sg-frame">
    <Topbar/>
    <div className="sg-body">
      <Sidebar active="tables"/>
      <main className="sg-main">
        <PageHead
          title="Tables"
          desc="All tables in your ClickHouse, excluding system schemas."
          actions={<>
            <Btn icon={I.Refresh}>Resync</Btn>
            <Btn variant="primary" icon={I.Plus}>New table</Btn>
          </>}
        />
        <div style={{ display: 'flex', gap: 8, marginBottom: 16, alignItems: 'center', flexWrap: 'wrap' }}>
          <div className="sg-search">
            <I.Search/>
            <input className="sg-input" placeholder="Search by database or table…" defaultValue=""/>
          </div>
          <div className="sg-chip"><I.Database size={12}/>Database: <span className="sg-chip-val">healthkart_prod, analytics</span><I.X size={11}/></div>
          <div className="sg-chip"><I.Filter size={12}/>Engine: <span className="sg-chip-val">all</span><I.ChevronDown size={11}/></div>
          <div style={{ marginLeft: 'auto', display: 'flex', alignItems: 'center', gap: 8, fontSize: 12.5, color: 'var(--text-secondary)' }}>
            <span>Show system tables</span>
            <span style={{ width: 28, height: 16, borderRadius: 16, background: 'var(--bg-subtle)', position: 'relative', border: '1px solid var(--border-default)' }}>
              <span style={{ position: 'absolute', left: 2, top: 1, width: 12, height: 12, borderRadius: '50%', background: 'var(--bg-surface)', boxShadow: '0 1px 1px rgba(0,0,0,.1)' }}></span>
            </span>
            <span style={{ color: 'var(--text-muted)', marginLeft: 8 }}>{TABLES.length} tables</span>
          </div>
        </div>
        <div className="sg-card" style={{ overflow: 'hidden' }}>
          <table className="sg-table">
            <thead>
              <tr>
                <th style={{ width: 160 }}>Database</th>
                <th>Table</th>
                <th>Engine</th>
                <th className="sg-td-num" style={{ width: 130 }}>Rows</th>
                <th className="sg-td-num" style={{ width: 90 }}>Size</th>
                <th style={{ width: 120 }}>Last modified</th>
                <th style={{ width: 40 }}></th>
              </tr>
            </thead>
            <tbody>
              {TABLES.map((r, i) => (
                <tr key={i}>
                  <td><span className="sg-mono" style={{ color: 'var(--text-secondary)', fontSize: 12.5 }}>{r.db}</span></td>
                  <td><span className="sg-mono" style={{ color: 'var(--accent-primary)', fontSize: 13 }}>{r.t}</span></td>
                  <td><span style={{ fontSize: 12.5, color: 'var(--text-secondary)' }}>{r.eng}</span></td>
                  <td className="sg-td-num sg-tnum">{fmt.num(r.rows)}</td>
                  <td className="sg-td-num sg-tnum">{fmt.bytes(r.b)}</td>
                  <td><span style={{ fontSize: 12.5, color: 'var(--text-muted)' }}>{r.mod}</span></td>
                  <td><Btn size="sm" variant="ghost" icon={I.Dots}></Btn></td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </main>
    </div>
  </div>
);

// ─────────────────────────────────────────────────────────────────
// 2. WORKFLOW DETAIL — Definition tab (YAML + DAG split pane)
// ─────────────────────────────────────────────────────────────────
const WORKFLOW_YAML = `id: refresh_silver_orders
description: Rebuild silver_orders aggregates after bronze CDC
schedule: "0 */2 * * *"          # every 2h
timezone: Asia/Kolkata
concurrency: 1

defaults:
  timeout: 5m
  retry:
    max_attempts: 3
    backoff: exponential
    on:
      - "DB::Exception: Memory limit"

steps:
  - id: wait_for_bronze
    type: sensor
    sql: |
      SELECT max(_inserted_at) > now() - INTERVAL 10 MINUTE
      FROM healthkart_prod.bronze_orders
    poll_interval: 30s
    timeout: 10m

  - id: build_aggregate
    depends_on: [wait_for_bronze]
    sql: |
      INSERT INTO healthkart_prod.silver_orders_daily
      SELECT toDate(event_time) AS day,
             brand_id,
             countIf(status='shipped') AS shipped,
             sum(gmv) AS gmv
      FROM healthkart_prod.bronze_orders
      WHERE event_time >= today() - 2
      GROUP BY day, brand_id

  - id: refresh_cube
    depends_on: [build_aggregate]
    type: http
    method: POST
    url: "http://cube:4000/cubejs-api/refresh"

  - id: notify
    depends_on: [build_aggregate, refresh_cube]
    when: "any_failed(build_aggregate, refresh_cube)"
    type: webhook
    url: "https://hooks.slack.com/services/..."
`;

const WorkflowDAG = ({ readonly, statuses }) => {
  // 4 nodes: wait_for_bronze -> build_aggregate -> refresh_cube -> notify
  // notify also depends on build_aggregate
  const w = 200, h = 60;
  const nodes = [
    { id: 'wait', x: 24,  y: 100, title: 'wait_for_bronze', sub: 'sensor · poll 30s' },
    { id: 'build', x: 264, y: 100, title: 'build_aggregate', sub: 'sql · INSERT INTO' },
    { id: 'refresh', x: 504, y: 40, title: 'refresh_cube', sub: 'http · POST' },
    { id: 'notify', x: 504, y: 170, title: 'notify', sub: 'webhook · slack', dashed: true },
  ];
  const edges = [
    [['wait','build'], false],
    [['build','refresh'], false],
    [['build','notify'], true],
    [['refresh','notify'], true],
  ];
  const byId = Object.fromEntries(nodes.map(n => [n.id, n]));
  return (
    <svg viewBox="0 0 740 280" width="100%" style={{ display: 'block' }}>
      <ArrowDef/>
      {edges.map(([[a,b], d], i) => {
        const A = byId[a], B = byId[b];
        return <DagEdge key={i} from={[A.x + w, A.y + h/2]} to={[B.x, B.y + h/2]} dashed={d}/>;
      })}
      {nodes.map(n => (
        <DagNode key={n.id} x={n.x} y={n.y} w={w} h={h}
          title={n.title} sub={n.sub}
          status={statuses ? statuses[n.id] : 'pending'}
          dashed={n.dashed}
          badge={statuses && statuses[n.id] === 'success' ? '2.4s' : statuses && statuses[n.id] === 'running' ? '12s' : null}
        />
      ))}
    </svg>
  );
};

const WorkflowDetailDef = () => (
  <div className="sg-frame">
    <Topbar/>
    <div className="sg-body">
      <Sidebar active="workflows"/>
      <main className="sg-main">
        <PageHead
          title={<span>refresh_silver_orders <span className="sg-mono" style={{ fontSize: 13, color: 'var(--text-muted)', marginLeft: 8, fontWeight: 400 }}>01HMXY3K8RZAB2P9N0T</span></span>}
          desc={<>Every 2 hours · <span className="sg-mono">Asia/Kolkata</span> · concurrency 1 · <span style={{ color: 'var(--status-success)' }}>● active</span></>}
          actions={<>
            <Btn icon={I.Pause}>Pause</Btn>
            <Btn icon={I.Dots}></Btn>
            <Btn variant="primary" icon={I.Run}>Run now</Btn>
          </>}
        />
        <Tabs tabs={[
          { id: 'def', label: 'Definition' },
          { id: 'runs', label: 'Runs', count: 184 },
          { id: 'sched', label: 'Schedule' },
        ]} active="def"/>
        <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 16, height: 540 }}>
          <div className="sg-card sg-col" style={{ overflow: 'hidden' }}>
            <div className="sg-card-head">
              <h2>workflow.yaml</h2>
              <span className="sg-mono" style={{ fontSize: 11.5, color: 'var(--text-muted)' }}>YAML · validated</span>
              <span className="sg-pill sg-pill-success" style={{ marginLeft: 'auto' }}><I.Check size={11}/>Valid</span>
            </div>
            <div style={{ flex: 1, overflow: 'auto', padding: '8px 0' }}>
              <CodeBlock lang="yaml" code={WORKFLOW_YAML} lineNos/>
            </div>
          </div>
          <div className="sg-card sg-col">
            <div className="sg-card-head">
              <h2>Live DAG</h2>
              <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>4 steps · 2 parallel branches</span>
              <div className="sg-card-actions">
                <Btn size="sm" variant="ghost">LR</Btn>
                <Btn size="sm" variant="ghost"><I.Refresh size={12}/></Btn>
              </div>
            </div>
            <div style={{ flex: 1, padding: 16, position: 'relative', background:
              'radial-gradient(circle at 1px 1px, var(--border-default) 1px, transparent 1.2px) 0 0 / 16px 16px' }}>
              <WorkflowDAG/>
              <div style={{ position: 'absolute', bottom: 12, right: 12, display: 'flex', gap: 4 }}>
                <Btn size="sm" variant="secondary">−</Btn>
                <Btn size="sm" variant="secondary">+</Btn>
                <Btn size="sm" variant="secondary">Fit</Btn>
              </div>
              <div style={{ position: 'absolute', bottom: 12, left: 12, display: 'flex', gap: 12, fontSize: 11, color: 'var(--text-muted)' }}>
                <span style={{ display: 'inline-flex', alignItems: 'center', gap: 4 }}><span style={{ width: 8, height: 8, background: 'var(--border-strong)', borderRadius: 2 }}></span>pending</span>
                <span style={{ display: 'inline-flex', alignItems: 'center', gap: 4 }}><span style={{ width: 8, height: 8, background: 'var(--status-info)', borderRadius: 2 }}></span>running</span>
                <span style={{ display: 'inline-flex', alignItems: 'center', gap: 4 }}><span style={{ width: 8, height: 8, background: 'var(--status-success)', borderRadius: 2 }}></span>succeeded</span>
                <span style={{ display: 'inline-flex', alignItems: 'center', gap: 4 }}>dashed = conditional</span>
              </div>
            </div>
          </div>
        </div>
      </main>
    </div>
  </div>
);

// ─────────────────────────────────────────────────────────────────
// 3. WORKFLOW RUN DETAIL — live log streaming
// ─────────────────────────────────────────────────────────────────
const RunDetail = () => {
  const statuses = { wait: 'success', build: 'running', refresh: 'pending', notify: 'pending' };
  const logs = [
    { t: '14:30:00.012', lvl: 'info',  m: 'Run 01HMXY7K… triggered by schedule', src: '' },
    { t: '14:30:00.052', lvl: 'info',  m: 'Step wait_for_bronze → started (attempt 1)', src: 'wait_for_bronze' },
    { t: '14:30:00.120', lvl: 'info',  m: 'Submitted query_id sangam:workflow:01HMXY7K…:wait', src: 'wait_for_bronze' },
    { t: '14:30:00.241', lvl: 'info',  m: 'poll #1 → fail_if=false (data present)', src: 'wait_for_bronze' },
    { t: '14:30:00.244', lvl: 'info',  m: 'Step wait_for_bronze → succeeded (240ms)', src: 'wait_for_bronze' },
    { t: '14:30:00.250', lvl: 'info',  m: 'Step build_aggregate → started (attempt 1)', src: 'build_aggregate' },
    { t: '14:30:00.301', lvl: 'info',  m: 'INSERT INTO healthkart_prod.silver_orders_daily', src: 'build_aggregate' },
    { t: '14:30:02.412', lvl: 'info',  m: '418k rows read · 12 MB processed · memory 84 MB', src: 'build_aggregate' },
    { t: '14:30:05.114', lvl: 'info',  m: '1.2M rows read · 36 MB processed · memory 142 MB', src: 'build_aggregate' },
    { t: '14:30:08.502', lvl: 'info',  m: '2.4M rows read · 78 MB processed · memory 268 MB', src: 'build_aggregate' },
    { t: '14:30:11.117', lvl: 'warn',  m: 'Partition (2026-05-18) approaching max parts threshold', src: 'build_aggregate' },
    { t: '14:30:12.318', lvl: 'info',  m: '3.1M rows read · 102 MB processed · memory 312 MB', src: 'build_aggregate' },
  ];
  const lvlColor = { info: 'var(--text-secondary)', warn: 'var(--status-warning)', error: 'var(--status-danger)' };
  return (
    <div className="sg-frame">
      <Topbar/>
      <div className="sg-body">
        <Sidebar active="workflows"/>
        <main className="sg-main sg-main-wide">
          <PageHead
            title={<span>Run <span className="sg-mono" style={{ color: 'var(--text-muted)' }}>01HMXY7K8N</span></span>}
            desc={<>refresh_silver_orders · started 12s ago · triggered by schedule</>}
            actions={<>
              <Btn icon={I.External}>Open workflow</Btn>
              <Btn variant="secondary" icon={I.X}>Cancel run</Btn>
            </>}
          />
          <div style={{ display: 'flex', gap: 16, marginBottom: 16, fontSize: 13 }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
              <Pill kind="info" label="Running" pulse/>
              <span className="sg-muted">since 14:30:00 UTC</span>
            </div>
            <div className="sg-mono sg-tnum" style={{ color: 'var(--text-secondary)' }}>00:00:12.412</div>
            <div style={{ marginLeft: 'auto', display: 'flex', gap: 16, color: 'var(--text-secondary)' }}>
              <span><strong style={{ color: 'var(--status-success)' }}>1</strong> succeeded</span>
              <span><strong style={{ color: 'var(--status-info)' }}>1</strong> running</span>
              <span><strong>2</strong> pending</span>
              <span><strong>0</strong> failed</span>
            </div>
          </div>
          <div className="sg-card" style={{ padding: 16, marginBottom: 16 }}>
            <svg viewBox="0 0 740 240" width="100%" style={{ display: 'block' }}>
              <ArrowDef/>
              <DagEdge from={[224, 130]} to={[264, 130]}/>
              <DagEdge from={[464, 130]} to={[504, 70]}/>
              <DagEdge from={[464, 130]} to={[504, 200]} dashed/>
              <DagEdge from={[704, 70]} to={[704, 170]} dashed/>
              <DagNode x={24} y={100} title="wait_for_bronze" sub="0.24s · sensor" status="success" badge="✓ 240ms"/>
              <DagNode x={264} y={100} title="build_aggregate" sub="running · 12s · 312MB" status="running" badge="…12s"/>
              <DagNode x={504} y={40}  title="refresh_cube"    sub="pending" status="pending"/>
              <DagNode x={504} y={170} title="notify"          sub="conditional · skipped if ok" status="skipped" dashed/>
            </svg>
          </div>
          <div style={{ display: 'grid', gridTemplateColumns: '260px 1fr', gap: 16, height: 380 }}>
            <div className="sg-card" style={{ overflow: 'hidden', display: 'flex', flexDirection: 'column' }}>
              <div className="sg-card-head"><h2>Steps</h2></div>
              <div style={{ overflow: 'auto', flex: 1 }}>
                {[
                  { id: 'wait_for_bronze', s: 'success', dur: '240ms', selected: false },
                  { id: 'build_aggregate', s: 'running', dur: '12.4s', selected: true },
                  { id: 'refresh_cube',    s: 'pending', dur: '—' },
                  { id: 'notify',          s: 'skipped', dur: '—' },
                ].map((st, i) => (
                  <div key={i} style={{
                    padding: '10px 12px',
                    borderBottom: '1px solid var(--border-default)',
                    background: st.selected ? 'var(--accent-primary-subtle)' : 'transparent',
                    borderLeft: st.selected ? '2px solid var(--accent-primary)' : '2px solid transparent',
                    cursor: 'pointer',
                  }}>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                      <Pill kind={st.s === 'success' ? 'success' : st.s === 'running' ? 'info' : 'neutral'} label="" dot pulse={st.s === 'running'}/>
                      <span className="sg-mono" style={{ fontSize: 12.5, color: 'var(--text-primary)' }}>{st.id}</span>
                    </div>
                    <div className="sg-mono sg-tnum" style={{ fontSize: 11, color: 'var(--text-muted)', marginTop: 2, paddingLeft: 20 }}>{st.dur}</div>
                  </div>
                ))}
              </div>
            </div>
            <div className="sg-card" style={{ overflow: 'hidden', display: 'flex', flexDirection: 'column' }}>
              <div className="sg-card-head">
                <h2><span className="sg-mono">build_aggregate</span> · logs</h2>
                <span className="sg-pill sg-pill-info"><span className="sg-pill-dot" style={{ background: 'var(--status-info)' }}></span>streaming</span>
                <div className="sg-card-actions">
                  <Btn size="sm" variant="ghost">Auto-scroll</Btn>
                  <Btn size="sm" variant="ghost"><I.Copy size={12}/></Btn>
                </div>
              </div>
              <div className="sg-mono" style={{ flex: 1, overflow: 'auto', padding: '10px 14px', fontSize: 12, lineHeight: 1.6, background: 'var(--bg-base)' }}>
                {logs.map((l, i) => (
                  <div key={i} style={{ display: 'flex', gap: 10 }}>
                    <span style={{ color: 'var(--text-muted)', width: 100, flexShrink: 0 }}>{l.t}</span>
                    <span style={{ color: lvlColor[l.lvl], width: 40, flexShrink: 0, textTransform: 'uppercase', fontSize: 10.5, fontWeight: 500, paddingTop: 1 }}>{l.lvl}</span>
                    <span style={{ color: 'var(--text-primary)' }}>{l.m}</span>
                  </div>
                ))}
                <div style={{ display: 'flex', gap: 10, opacity: 0.7 }}>
                  <span style={{ color: 'var(--text-muted)', width: 100, flexShrink: 0 }}>14:30:12.4_</span>
                  <span style={{ background: 'var(--accent-primary)', display: 'inline-block', width: 7, height: 14, animation: 'sg-cursor 1.2s steps(2) infinite' }}></span>
                </div>
              </div>
            </div>
          </div>
        </main>
      </div>
      <style>{`@keyframes sg-cursor { 50% { opacity: 0; } }`}</style>
    </div>
  );
};

window.P1 = { TablesList, WorkflowDetailDef, RunDetail };
