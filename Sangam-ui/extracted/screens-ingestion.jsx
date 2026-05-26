// screens-ingestion.jsx — Refined ingestion (Phase 1 priority per docs/phase-1.md §6–7)
// • IngestionOverview: monitoring dashboard across all pipelines
// • NewS3Pipeline: the 7-step S3 wizard from phase-1.md §7.3
// • PipelineDetailKafka: Overview / DLQ / Drift tabs

const I = window.SgI;
const { Topbar, Sidebar, PageHead, Pill, Btn, Sparkline, Motif, KV, Tabs, CodeBlock,
  NAV_PHASE1_PLUS } = window;

// ──────────────────────────────────────────────────────────────────
// INGESTION OVERVIEW — top-of-funnel monitoring dashboard
// ──────────────────────────────────────────────────────────────────
const IngestionOverview = () => {
  // Per-pipeline lag bars
  const lagPipelines = [
    { n: 'kafka_orders_v2',         lag: 2_400,   max: 200_000, src: 'kafka', tp: '4.2k/s' },
    { n: 'kafka_pageviews_raw',     lag: 128,     max: 200_000, src: 'kafka', tp: '12.4k/s' },
    { n: 'kafka_sessions',          lag: 24_000,  max: 200_000, src: 'kafka', tp: '8.2k/s', warn: true },
    { n: 'kafka_inventory_changes', lag: 42,      max: 200_000, src: 'kafka', tp: '12/s' },
    { n: 'kafka_fulfilment_status', lag: 184_000, max: 200_000, src: 'kafka', tp: '—', err: true },
    { n: 's3_shopify_daily_dumps',  lag: 0,       max: 1,       src: 's3',    tp: 'last 02:00' },
    { n: 's3_gcp_marketing_events', lag: 0,       max: 1,       src: 's3',    tp: 'last 04:00' },
  ];
  return (
    <div className="sg-frame">
      <Topbar/>
      <div className="sg-body">
        <Sidebar active="pipelines" items={NAV_PHASE1_PLUS}/>
        <main className="sg-main">
          <PageHead
            title="Ingestion"
            desc="Live health of every Kafka and S3 pipeline. Sangam generates native ClickHouse Kafka engine + MV + MergeTree for Kafka, and pattern-based polling for S3."
            actions={<>
              <Btn icon={I.External}>Sources</Btn>
              <Btn icon={I.Kafka}>New Kafka pipeline</Btn>
              <Btn variant="primary" icon={I.S3}>New S3 pipeline</Btn>
            </>}
          />

          {/* KPI strip */}
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(5, 1fr)', gap: 12, marginBottom: 20 }}>
            {[
              { k: 'Active pipelines',  v: '7',  sub: '5 Kafka · 2 S3' },
              { k: 'Throughput',        v: '24.8k/s', sub: 'last minute', spark: [40, 42, 38, 44, 50, 48, 52, 56, 58, 60, 58, 60] },
              { k: 'Total lag',         v: '210k', sub: 'across 5 Kafka pipelines', warn: true },
              { k: 'Drift pending',     v: '3',  sub: '1 narrowing waiting approval', warn: true },
              { k: 'DLQ (24h)',         v: '1,966',  sub: '1 pipeline contributes 94%', danger: true },
            ].map((m, i) => (
              <div key={i} className="sg-card" style={{ padding: 14 }}>
                <div style={{ fontSize: 11.5, color: 'var(--text-muted)', textTransform: 'uppercase', letterSpacing: '.04em' }}>{m.k}</div>
                <div className="sg-mono sg-tnum" style={{ fontSize: 24, fontWeight: 500, marginTop: 4, color: m.danger ? 'var(--status-danger)' : m.warn ? 'var(--status-warning)' : 'var(--text-primary)' }}>{m.v}</div>
                <div style={{ fontSize: 12, color: 'var(--text-muted)', marginTop: 2 }}>{m.sub}</div>
                {m.spark && <div style={{ marginTop: 4 }}><Sparkline values={m.spark} width={120} height={20}/></div>}
              </div>
            ))}
          </div>

          {/* Two-column: throughput + lag */}
          <div style={{ display: 'grid', gridTemplateColumns: '1.4fr 1fr', gap: 16, marginBottom: 20 }}>
            <div className="sg-card">
              <div className="sg-card-head">
                <h2>Throughput · last 1h</h2>
                <span style={{ marginLeft: 'auto', fontSize: 11.5, color: 'var(--text-muted)' }}>messages / second · all Kafka pipelines</span>
              </div>
              <div style={{ padding: 16, height: 200 }}>
                <ThroughputChart/>
              </div>
            </div>
            <div className="sg-card">
              <div className="sg-card-head">
                <h2>Top lag</h2>
                <span style={{ marginLeft: 'auto', fontSize: 11.5, color: 'var(--text-muted)' }}>by messages or files</span>
              </div>
              <ul style={{ margin: 0, padding: 0, listStyle: 'none' }}>
                {lagPipelines.map((p, i) => {
                  const pct = Math.min(100, (p.lag / (p.max || 1)) * 100);
                  const colorVar = p.err ? 'var(--status-danger)' : p.warn ? 'var(--status-warning)' : pct > 30 ? 'var(--status-warning)' : 'var(--status-success)';
                  return (
                    <li key={i} style={{ padding: '10px 14px', borderBottom: i < lagPipelines.length - 1 ? '1px solid var(--border-default)' : 'none' }}>
                      <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 5 }}>
                        {p.src === 'kafka' ? <I.Kafka size={12} style={{ color: 'var(--text-muted)' }}/> : <I.S3 size={12} style={{ color: 'var(--text-muted)' }}/>}
                        <span className="sg-mono" style={{ fontSize: 12, flex: 1 }}>{p.n}</span>
                        <span className="sg-mono sg-tnum" style={{ fontSize: 11.5, color: colorVar }}>{p.src === 's3' ? p.tp : `${p.lag.toLocaleString()} msgs`}</span>
                      </div>
                      <div style={{ height: 4, background: 'var(--bg-subtle)', borderRadius: 2, overflow: 'hidden' }}>
                        <div style={{ width: `${pct || 2}%`, height: '100%', background: colorVar }}/>
                      </div>
                    </li>
                  );
                })}
              </ul>
            </div>
          </div>

          {/* Recent events stream */}
          <div className="sg-card">
            <div className="sg-card-head">
              <h2>Recent events</h2>
              <span style={{ marginLeft: 'auto', fontSize: 11.5, color: 'var(--text-muted)' }}>across all pipelines · last 1h</span>
            </div>
            <ul style={{ margin: 0, padding: 0, listStyle: 'none' }}>
              {[
                { at: '14:25:14', ic: I.Plus,     c: 'success', t: 'Auto-applied: ADD COLUMN experiment_variant LowCardinality(Nullable(String))', sub: 'kafka_pageviews_raw · drift event 01HMXY9P21…' },
                { at: '14:23:02', ic: I.Warning,  c: 'warning', t: 'Drift pending approval: type narrowing on session_duration_ms', sub: 'kafka_pageviews_raw · requires admin · 0 rows would overflow' },
                { at: '14:18:44', ic: I.Error,    c: 'danger',  t: 'DLQ batch: 184 messages rejected (deserialization)', sub: 'kafka_fulfilment_status · cause: missing field "status_code"' },
                { at: '14:14:00', ic: I.Refresh,  c: 'info',    t: 'S3 sync completed', sub: 's3_shopify_daily_dumps · 4 files ingested · 824,121 rows' },
                { at: '14:00:00', ic: I.Sparkles, c: 'info',    t: 'Schema sampled', sub: 'kafka_orders_v2 · fingerprint matches · no drift' },
                { at: '13:42:10', ic: I.Pause,    c: 'neutral', t: 'Pipeline resumed', sub: 's3_gcp_marketing_events · by arjun@healthkart.com' },
              ].map((e, i, arr) => {
                const Ic = e.ic;
                const col = `var(--status-${e.c})`;
                return (
                  <li key={i} style={{ padding: '10px 16px', borderBottom: i < arr.length - 1 ? '1px solid var(--border-default)' : 'none', display: 'flex', gap: 12, alignItems: 'flex-start' }}>
                    <span className="sg-mono" style={{ fontSize: 11.5, color: 'var(--text-muted)', minWidth: 56 }}>{e.at}</span>
                    <div style={{ width: 22, height: 22, borderRadius: 5, background: `color-mix(in oklab, ${col} 12%, transparent)`, color: col, display: 'inline-flex', alignItems: 'center', justifyContent: 'center', flexShrink: 0 }}>
                      <Ic size={12}/>
                    </div>
                    <div style={{ flex: 1, minWidth: 0 }}>
                      <div style={{ fontSize: 13 }}>{e.t}</div>
                      <div style={{ fontSize: 11.5, color: 'var(--text-muted)', marginTop: 1 }}>{e.sub}</div>
                    </div>
                  </li>
                );
              })}
            </ul>
          </div>
        </main>
      </div>
    </div>
  );
};

const ThroughputChart = () => {
  // Stacked area chart for two streams
  const W = 720, H = 168, N = 60;
  const a = Array.from({ length: N }, (_, i) => 50 + Math.sin(i / 4) * 18 + Math.sin(i / 9) * 8);  // pageviews
  const b = Array.from({ length: N }, (_, i) => 18 + Math.sin(i / 3 + 1) * 6 + (i > 48 ? -10 : 0)); // sessions
  const c = Array.from({ length: N }, (_, i) => 12 + Math.sin(i / 5 + 2) * 3);                       // orders
  const series = [a, b, c];
  const colors = ['var(--accent-primary)', '#7A6B3E', '#A86E3F'];
  const labels = ['pageviews', 'sessions', 'orders'];
  // Build stacked points
  const stacked = a.map((_, i) => series.reduce((acc, s) => acc + s[i], 0));
  const maxStack = Math.max(...stacked) * 1.1;
  const scaleX = (i) => (i / (N - 1)) * W;
  const scaleY = (v) => H - (v / maxStack) * (H - 24) - 4;
  let cumulative = new Array(N).fill(0);
  return (
    <svg width="100%" height="100%" viewBox={`0 0 ${W} ${H + 32}`}>
      {/* Y grid */}
      {[0, 25, 50, 75, 100].map((p, i) => {
        const y = scaleY(maxStack * p / 100);
        return (
          <g key={i}>
            <line x1="0" x2={W} y1={y} y2={y} stroke="var(--border-default)" strokeWidth="0.5" strokeDasharray={p === 0 ? '0' : '2 3'}/>
            <text x="0" y={y - 3} fontSize="10" fontFamily="JetBrains Mono" fill="var(--text-muted)">{Math.round(maxStack * p / 100)}</text>
          </g>
        );
      })}
      {series.map((s, si) => {
        const pts = s.map((v, i) => [scaleX(i), scaleY(cumulative[i] + v)]);
        const base = cumulative.map((v, i) => [scaleX(i), scaleY(v)]);
        const areaPath = `M${pts.map(p => p.join(',')).join(' L')} L${base.slice().reverse().map(p => p.join(',')).join(' L')} Z`;
        const linePath = `M${pts.map(p => p.join(',')).join(' L')}`;
        cumulative = cumulative.map((v, i) => v + s[i]);
        return (
          <g key={si}>
            <path d={areaPath} fill={colors[si]} opacity="0.22"/>
            <path d={linePath} fill="none" stroke={colors[si]} strokeWidth="1.5"/>
          </g>
        );
      })}
      {/* Legend */}
      <g transform={`translate(0,${H + 18})`}>
        {labels.map((l, i) => (
          <g key={i} transform={`translate(${i * 110},0)`}>
            <rect width="10" height="10" fill={colors[i]} opacity="0.6"/>
            <text x="14" y="9" fontSize="11" fontFamily="Inter" fill="var(--text-secondary)">{l}</text>
          </g>
        ))}
      </g>
    </svg>
  );
};

// ──────────────────────────────────────────────────────────────────
// NEW S3 PIPELINE — 7-step wizard (phase-1.md §7.3)
// Showing step 3 (preview matched files) — the visually richest
// ──────────────────────────────────────────────────────────────────
const NewS3Pipeline = () => (
  <div className="sg-frame">
    <Topbar/>
    <div className="sg-body">
      <Sidebar active="pipelines" items={NAV_PHASE1_PLUS}/>
      <main className="sg-main">
        <div style={{ display: 'flex', alignItems: 'center', gap: 8, fontSize: 12.5, color: 'var(--text-muted)', marginBottom: 8 }}>
          <span style={{ cursor: 'pointer' }}>Pipelines</span>
          <I.ChevronRight size={11}/>
          <span style={{ color: 'var(--text-primary)' }}>New S3 pipeline</span>
        </div>
        <PageHead
          title="New S3 pipeline"
          desc={<>Sangam polls a bucket on your schedule, matches files against a path pattern, and applies your chosen upsert strategy.</>}
        />

        {/* 7-step stepper */}
        <div style={{ display: 'flex', alignItems: 'center', gap: 12, marginBottom: 24, padding: '0 4px' }}>
          {[
            { n: 1, l: 'Bucket',         s: 'done' },
            { n: 2, l: 'Path pattern',   s: 'done' },
            { n: 3, l: 'Preview',        s: 'active' },
            { n: 4, l: 'Schedule',       s: 'pending' },
            { n: 5, l: 'Upsert',         s: 'pending' },
            { n: 6, l: 'Target DDL',     s: 'pending' },
            { n: 7, l: 'Review',         s: 'pending' },
          ].map((step, i, arr) => (
            <React.Fragment key={i}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                <div style={{
                  width: 22, height: 22, borderRadius: '50%',
                  background: step.s === 'done' ? 'var(--accent-primary)' : step.s === 'active' ? 'var(--bg-surface)' : 'var(--bg-subtle)',
                  border: step.s === 'active' ? '1.5px solid var(--accent-primary)' : 'none',
                  color: step.s === 'done' ? 'white' : step.s === 'active' ? 'var(--accent-primary)' : 'var(--text-muted)',
                  display: 'inline-flex', alignItems: 'center', justifyContent: 'center',
                  fontSize: 11, fontWeight: 500,
                }}>{step.s === 'done' ? <I.Check size={12}/> : step.n}</div>
                <span style={{ fontSize: 12.5, color: step.s === 'pending' ? 'var(--text-muted)' : 'var(--text-primary)', fontWeight: step.s === 'active' ? 500 : 400 }}>{step.l}</span>
              </div>
              {i < arr.length - 1 && <div style={{ flex: 1, height: 1, background: 'var(--border-default)' }}/>}
            </React.Fragment>
          ))}
        </div>

        {/* Bucket + pattern summary */}
        <div className="sg-card" style={{ padding: '14px 18px', marginBottom: 16, display: 'flex', alignItems: 'center', gap: 14 }}>
          <I.S3 size={20} style={{ color: 'var(--accent-primary)' }}/>
          <div style={{ flex: 1 }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: 10, flexWrap: 'wrap' }}>
              <span style={{ fontSize: 14, fontWeight: 500 }}>Bucket</span>
              <span className="sg-mono" style={{ fontSize: 13, color: 'var(--text-secondary)' }}>hk-data <span style={{ color: 'var(--text-muted)' }}>·</span> ap-south-1</span>
              <span style={{ color: 'var(--text-muted)' }}>·</span>
              <span style={{ fontSize: 14, fontWeight: 500 }}>Pattern</span>
              <span className="sg-mono" style={{ fontSize: 13, color: 'var(--accent-primary)' }}>shopify/dt=&#123;day&#125;/orders_*.parquet</span>
            </div>
            <div style={{ fontSize: 11.5, color: 'var(--text-muted)', marginTop: 4, display: 'flex', alignItems: 'center', gap: 6 }}>
              <span className="sg-pill sg-pill-info" style={{ fontSize: 10 }}>{'{day}'}</span>
              <span>partition key extracted from the path</span>
            </div>
          </div>
          <Btn size="sm" variant="ghost">Edit pattern<I.Pencil size={11}/></Btn>
        </div>

        {/* Two-column: matched files + inferred schema */}
        <div style={{ display: 'grid', gridTemplateColumns: '1.2fr 1fr', gap: 16 }}>
          {/* Matched files */}
          <div className="sg-card">
            <div className="sg-card-head">
              <h2>Matched files</h2>
              <Pill kind="success" label="824 files match"/>
              <span style={{ marginLeft: 'auto', fontSize: 11.5, color: 'var(--text-muted)' }}>previewing 10 of 824</span>
            </div>
            <table className="sg-table">
              <thead>
                <tr>
                  <th>Key</th>
                  <th style={{ width: 90 }}>day</th>
                  <th className="sg-td-num" style={{ width: 70 }}>Size</th>
                  <th style={{ width: 110 }}>Modified</th>
                </tr>
              </thead>
              <tbody>
                {[
                  ['shopify/dt=2026-05-24/orders_001.parquet', '2026-05-24', '14.2 MB', '02:14 UTC'],
                  ['shopify/dt=2026-05-24/orders_002.parquet', '2026-05-24', '12.8 MB', '02:14 UTC'],
                  ['shopify/dt=2026-05-23/orders_001.parquet', '2026-05-23', '13.4 MB', '02:14 UTC'],
                  ['shopify/dt=2026-05-23/orders_002.parquet', '2026-05-23', '12.1 MB', '02:14 UTC'],
                  ['shopify/dt=2026-05-22/orders_001.parquet', '2026-05-22', '14.0 MB', '02:14 UTC'],
                  ['shopify/dt=2026-05-22/orders_002.parquet', '2026-05-22', '11.9 MB', '02:14 UTC'],
                  ['shopify/dt=2026-05-21/orders_001.parquet', '2026-05-21', '13.7 MB', '02:14 UTC'],
                  ['shopify/dt=2026-05-20/orders_001.parquet', '2026-05-20', '12.4 MB', '02:14 UTC'],
                  ['shopify/dt=2026-05-19/orders_001.parquet', '2026-05-19', '13.1 MB', '02:14 UTC'],
                  ['shopify/dt=2026-05-18/orders_001.parquet', '2026-05-18', '12.8 MB', '02:14 UTC'],
                ].map(([k, d, sz, t], i) => (
                  <tr key={i}>
                    <td><span className="sg-mono" style={{ fontSize: 12, color: 'var(--text-primary)' }}>{k}</span></td>
                    <td><span className="sg-mono" style={{ fontSize: 12, color: 'var(--accent-primary)' }}>{d}</span></td>
                    <td className="sg-td-num sg-mono" style={{ fontSize: 12 }}>{sz}</td>
                    <td><span className="sg-mono" style={{ fontSize: 11.5, color: 'var(--text-muted)' }}>{t}</span></td>
                  </tr>
                ))}
              </tbody>
            </table>
            <div style={{ padding: '10px 14px', borderTop: '1px solid var(--border-default)', display: 'flex', alignItems: 'center', gap: 16, fontSize: 12, color: 'var(--text-secondary)' }}>
              <span>Detected format: <span className="sg-mono" style={{ color: 'var(--status-info)' }}>Parquet</span></span>
              <span style={{ color: 'var(--text-muted)' }}>·</span>
              <span>Total: <span className="sg-mono sg-tnum">10.4 GB</span></span>
              <span style={{ color: 'var(--text-muted)' }}>·</span>
              <span>Date range: <span className="sg-mono">2025-08-19 → 2026-05-24</span></span>
              <Btn size="sm" variant="ghost" style={{ marginLeft: 'auto' }} icon={I.Refresh}>Re-scan</Btn>
            </div>
          </div>

          {/* Inferred schema + partitions */}
          <div className="sg-stack-md">
            <div className="sg-card">
              <div className="sg-card-head">
                <h2>Inferred schema</h2>
                <span style={{ marginLeft: 'auto', fontSize: 11.5, color: 'var(--text-muted)' }}>from first matched file</span>
              </div>
              <table className="sg-table">
                <thead><tr><th>Field</th><th>Type</th></tr></thead>
                <tbody>
                  {[
                    ['order_id',     'String'],
                    ['user_id',      'UInt64'],
                    ['brand_id',     'UInt32'],
                    ['status',       'LowCardinality(String)'],
                    ['gmv',          'Decimal(18, 2)'],
                    ['quantity',     'UInt32'],
                    ['promo_code',   'Nullable(String)'],
                    ['order_time',   'DateTime64(3)'],
                    ['_meta_etag',   'String'],
                    ['_meta_loaded', 'DateTime64(3) DEFAULT now64()'],
                  ].map(([f, t], i) => (
                    <tr key={i}>
                      <td><span className="sg-mono" style={{ fontSize: 12 }}>{f}</span></td>
                      <td><span className="sg-mono" style={{ fontSize: 12, color: 'var(--status-info)' }}>{t}</span></td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>

            <div className="sg-card" style={{ padding: 14 }}>
              <div style={{ fontSize: 11.5, color: 'var(--text-muted)', textTransform: 'uppercase', letterSpacing: '.04em', marginBottom: 8 }}>Partition keys</div>
              <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
                <span className="sg-pill sg-pill-info"><span className="sg-mono">{'{day}'}</span></span>
                <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>extracted from path · Date type · 280 distinct values</span>
              </div>
            </div>

            <div className="sg-card" style={{ padding: 14, background: 'var(--status-info-bg)', borderColor: 'var(--status-info-bg)' }}>
              <div style={{ display: 'flex', gap: 10 }}>
                <I.Info size={15} style={{ color: 'var(--status-info)', flexShrink: 0, marginTop: 1 }}/>
                <div style={{ fontSize: 12.5, lineHeight: 1.55 }}>
                  S3 incremental tracking will use <span className="sg-mono">etag</span> — every file is ingested at most once, even if the bucket lists it again. Detection by <span className="sg-mono">last_modified</span> falls back automatically if the bucket does not return etags.
                </div>
              </div>
            </div>
          </div>
        </div>

        <div style={{ display: 'flex', marginTop: 16, gap: 8 }}>
          <Btn variant="secondary"><I.ChevronRight size={12} style={{ transform: 'rotate(180deg)' }}/>Edit pattern</Btn>
          <Btn variant="ghost">Cancel</Btn>
          <div style={{ marginLeft: 'auto' }}><Btn variant="primary">Continue to schedule<I.ChevronRight size={12}/></Btn></div>
        </div>
      </main>
    </div>
  </div>
);

// ──────────────────────────────────────────────────────────────────
// NEW S3 PIPELINE · Step 5 — UPSERT STRATEGY (the interesting one)
// ──────────────────────────────────────────────────────────────────
const NewS3PipelineUpsert = () => (
  <div className="sg-frame">
    <Topbar/>
    <div className="sg-body">
      <Sidebar active="pipelines" items={NAV_PHASE1_PLUS}/>
      <main className="sg-main">
        <div style={{ display: 'flex', alignItems: 'center', gap: 8, fontSize: 12.5, color: 'var(--text-muted)', marginBottom: 8 }}>
          <span>Pipelines</span>
          <I.ChevronRight size={11}/>
          <span style={{ color: 'var(--text-primary)' }}>New S3 pipeline</span>
        </div>
        <PageHead
          title="Upsert strategy"
          desc="How should Sangam reconcile newly-arrived files with what's already in ClickHouse?"
        />

        {/* Mini stepper */}
        <div style={{ display: 'flex', alignItems: 'center', gap: 12, marginBottom: 24, padding: '0 4px' }}>
          {[
            { n: 1, l: 'Bucket',  s: 'done' },
            { n: 2, l: 'Pattern', s: 'done' },
            { n: 3, l: 'Preview', s: 'done' },
            { n: 4, l: 'Schedule',s: 'done' },
            { n: 5, l: 'Upsert',  s: 'active' },
            { n: 6, l: 'Target',  s: 'pending' },
            { n: 7, l: 'Review',  s: 'pending' },
          ].map((step, i, arr) => (
            <React.Fragment key={i}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                <div style={{
                  width: 22, height: 22, borderRadius: '50%',
                  background: step.s === 'done' ? 'var(--accent-primary)' : step.s === 'active' ? 'var(--bg-surface)' : 'var(--bg-subtle)',
                  border: step.s === 'active' ? '1.5px solid var(--accent-primary)' : 'none',
                  color: step.s === 'done' ? 'white' : step.s === 'active' ? 'var(--accent-primary)' : 'var(--text-muted)',
                  display: 'inline-flex', alignItems: 'center', justifyContent: 'center',
                  fontSize: 11, fontWeight: 500,
                }}>{step.s === 'done' ? <I.Check size={12}/> : step.n}</div>
                <span style={{ fontSize: 12.5, color: step.s === 'pending' ? 'var(--text-muted)' : 'var(--text-primary)', fontWeight: step.s === 'active' ? 500 : 400 }}>{step.l}</span>
              </div>
              {i < arr.length - 1 && <div style={{ flex: 1, height: 1, background: 'var(--border-default)' }}/>}
            </React.Fragment>
          ))}
        </div>

        {/* Three big radio cards */}
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, 1fr)', gap: 14, marginBottom: 20 }}>
          {[
            {
              key: 'append',
              icon: I.Plus,
              t: 'Append only',
              tag: 'Simplest',
              tagKind: 'neutral',
              d: 'Every new file → INSERT INTO target. Re-arriving files would duplicate.',
              engine: 'MergeTree',
              fit: 'append-only event logs · immutable dumps',
              caveat: 'If a producer overwrites yesterday\'s file with corrected data, old rows remain.',
            },
            {
              key: 'pk',
              icon: I.Key,
              t: 'Replace by primary key',
              tag: 'Recommended',
              tagKind: 'success',
              d: 'Target uses ReplacingMergeTree keyed on your PK. Latest version wins on merge.',
              engine: 'ReplacingMergeTree(_meta_loaded)',
              fit: 'CDC dumps · daily snapshots with stable IDs',
              caveat: 'Queries should add FINAL or use argMax/_meta_loaded to read latest.',
              selected: true,
            },
            {
              key: 'range',
              icon: I.Calendar,
              t: 'Replace by date range',
              tag: 'Most invasive',
              tagKind: 'warning',
              d: 'DELETE rows in the detected date window, then INSERT. Use when files redefine a whole period.',
              engine: 'MergeTree + ALTER ... DELETE',
              fit: 'reporting cubes · period-bounded restatements',
              caveat: 'DELETE is a mutation — heavy. Will be queued behind active queries.',
            },
          ].map((opt) => {
            const Ic = opt.icon;
            return (
              <label key={opt.key} style={{
                padding: 18, borderRadius: 8, cursor: 'pointer',
                border: opt.selected ? '1.5px solid var(--accent-primary)' : '1px solid var(--border-default)',
                background: opt.selected ? 'color-mix(in oklab, var(--accent-primary) 5%, var(--bg-surface))' : 'var(--bg-surface)',
                display: 'flex', flexDirection: 'column', position: 'relative',
              }}>
                <div style={{ display: 'flex', alignItems: 'flex-start', gap: 10, marginBottom: 12 }}>
                  <input type="radio" name="upsert" defaultChecked={opt.selected} style={{ marginTop: 3 }}/>
                  <div style={{ width: 32, height: 32, borderRadius: 7, background: opt.selected ? 'var(--accent-primary)' : 'var(--bg-subtle)', color: opt.selected ? 'white' : 'var(--text-secondary)', display: 'inline-flex', alignItems: 'center', justifyContent: 'center' }}><Ic size={16}/></div>
                  <div style={{ flex: 1 }}>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                      <span style={{ fontSize: 14.5, fontWeight: 500 }}>{opt.t}</span>
                      <Pill kind={opt.tagKind} label={opt.tag} dot={false}/>
                    </div>
                  </div>
                </div>
                <div style={{ fontSize: 13, color: 'var(--text-secondary)', lineHeight: 1.5, marginBottom: 12 }}>{opt.d}</div>
                <div style={{ marginTop: 'auto', paddingTop: 12, borderTop: '1px solid var(--border-default)' }}>
                  <div style={{ fontSize: 11, color: 'var(--text-muted)', textTransform: 'uppercase', letterSpacing: '.04em' }}>Target engine</div>
                  <div className="sg-mono" style={{ fontSize: 12, color: 'var(--status-info)', marginTop: 2 }}>{opt.engine}</div>
                  <div style={{ fontSize: 11, color: 'var(--text-muted)', textTransform: 'uppercase', letterSpacing: '.04em', marginTop: 8 }}>Good for</div>
                  <div style={{ fontSize: 12, color: 'var(--text-secondary)', marginTop: 2 }}>{opt.fit}</div>
                  <div style={{ fontSize: 11, color: 'var(--status-warning)', textTransform: 'uppercase', letterSpacing: '.04em', marginTop: 8 }}>Caveat</div>
                  <div style={{ fontSize: 12, color: 'var(--text-secondary)', marginTop: 2 }}>{opt.caveat}</div>
                </div>
              </label>
            );
          })}
        </div>

        {/* PK config (visible because PK is selected) */}
        <div className="sg-card" style={{ marginBottom: 20 }}>
          <div className="sg-card-head">
            <I.Key size={14} style={{ color: 'var(--accent-primary)' }}/>
            <h2>Primary key configuration</h2>
            <span style={{ marginLeft: 'auto', fontSize: 11.5, color: 'var(--text-muted)' }}>required for ReplacingMergeTree</span>
          </div>
          <div style={{ padding: 18, display: 'grid', gridTemplateColumns: '2fr 1fr', gap: 16 }}>
            <div>
              <div style={{ fontSize: 12.5, color: 'var(--text-secondary)', marginBottom: 6 }}>PK columns (uniqueness within partition)</div>
              <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
                <span className="sg-pill" style={{ background: 'var(--accent-primary-subtle)', color: 'var(--accent-primary)', fontSize: 12 }}>
                  <span className="sg-mono">order_id</span>
                  <I.X size={10} style={{ marginLeft: 4, cursor: 'pointer' }}/>
                </span>
                <span className="sg-pill" style={{ background: 'var(--accent-primary-subtle)', color: 'var(--accent-primary)', fontSize: 12 }}>
                  <span className="sg-mono">day</span>
                  <I.X size={10} style={{ marginLeft: 4, cursor: 'pointer' }}/>
                </span>
                <span className="sg-chip"><I.Plus size={11}/>Add column</span>
              </div>
            </div>
            <div>
              <div style={{ fontSize: 12.5, color: 'var(--text-secondary)', marginBottom: 6 }}>Version column</div>
              <div className="sg-chip active"><span className="sg-mono">_meta_loaded</span><I.ChevronDown size={11}/></div>
              <div style={{ fontSize: 11.5, color: 'var(--text-muted)', marginTop: 5 }}>Newer values win during merge</div>
            </div>
          </div>
        </div>

        {/* Generated DDL preview */}
        <div className="sg-card">
          <div className="sg-card-head">
            <h2>Generated target DDL</h2>
            <Pill kind="info" label="read-only preview · edit in step 6"/>
          </div>
          <div style={{ padding: 12 }}>
            <CodeBlock lang="sql" code={`CREATE TABLE healthkart_prod.shopify_orders_raw
(
  order_id      String,
  day           Date,
  user_id       UInt64,
  brand_id      UInt32,
  status        LowCardinality(String),
  gmv           Decimal(18, 2),
  quantity      UInt32,
  promo_code    Nullable(String),
  order_time    DateTime64(3),
  _meta_etag    String,
  _meta_loaded  DateTime64(3) DEFAULT now64()
)
ENGINE = ReplacingMergeTree(_meta_loaded)
PARTITION BY toYYYYMM(day)
ORDER BY (day, order_id)
TTL day + INTERVAL 3 YEAR DELETE;`}/>
          </div>
        </div>

        <div style={{ display: 'flex', marginTop: 16, gap: 8 }}>
          <Btn variant="secondary"><I.ChevronRight size={12} style={{ transform: 'rotate(180deg)' }}/>Back to schedule</Btn>
          <Btn variant="ghost">Cancel</Btn>
          <div style={{ marginLeft: 'auto' }}><Btn variant="primary">Continue to target DDL<I.ChevronRight size={12}/></Btn></div>
        </div>
      </main>
    </div>
  </div>
);

// ──────────────────────────────────────────────────────────────────
// PIPELINE DETAIL — Kafka (Overview tab with DLQ + drift sections)
// ──────────────────────────────────────────────────────────────────
const PipelineDetailKafka = () => (
  <div className="sg-frame">
    <Topbar/>
    <div className="sg-body">
      <Sidebar active="pipelines" items={NAV_PHASE1_PLUS}/>
      <main className="sg-main">
        <div style={{ display: 'flex', alignItems: 'center', gap: 8, fontSize: 12.5, color: 'var(--text-muted)', marginBottom: 8 }}>
          <span style={{ cursor: 'pointer' }}>Pipelines</span>
          <I.ChevronRight size={11}/>
          <span style={{ color: 'var(--text-primary)' }} className="sg-mono">kafka_pageviews_raw</span>
        </div>
        <PageHead
          title={<><span className="sg-mono">kafka_pageviews_raw</span></>}
          desc={<>
            <I.Kafka size={11} style={{ verticalAlign: -1 }}/> <span className="sg-mono">kafka-prod-blr.internal:9092</span>
            <span style={{ color: 'var(--text-muted)', margin: '0 8px' }}>·</span>
            topic <span className="sg-mono">web.pageviews</span>
            <span style={{ color: 'var(--text-muted)', margin: '0 8px' }}>·</span>
            target <span className="sg-mono">healthkart_prod.pageviews</span>
          </>}
          actions={<>
            <Btn icon={I.Pause}>Pause</Btn>
            <Btn icon={I.Refresh}>Resample schema</Btn>
            <Btn variant="primary" icon={I.Code}>Edit pipeline</Btn>
          </>}
        />

        {/* Status banner */}
        <div className="sg-card" style={{ padding: '12px 16px', marginBottom: 16, display: 'flex', alignItems: 'center', gap: 12 }}>
          <Pill kind="success" label="Active" pulse/>
          <span style={{ fontSize: 13, color: 'var(--text-secondary)' }}>3 consumers · since 18d ago</span>
          <span style={{ color: 'var(--text-muted)' }}>·</span>
          <span style={{ fontSize: 13, color: 'var(--text-secondary)' }}>Created by <span className="sg-mono">arjun@healthkart.com</span></span>
          <div style={{ marginLeft: 'auto', display: 'flex', alignItems: 'center', gap: 14, fontSize: 12, color: 'var(--text-secondary)' }}>
            <span><I.Bolt size={11} style={{ color: 'var(--status-warning)' }}/> 3 drift events</span>
            <span><I.Error size={11} style={{ color: 'var(--status-danger)' }}/> 124 DLQ rows</span>
          </div>
        </div>

        <Tabs tabs={[
          { id: 'overview', label: 'Overview' },
          { id: 'config',   label: 'Configuration' },
          { id: 'drift',    label: 'Schema drift', count: 3 },
          { id: 'dlq',      label: 'Dead-letter queue', count: 124 },
          { id: 'runs',     label: 'Recent runs' },
        ]} active="overview"/>

        {/* KPI strip */}
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4, 1fr)', gap: 12, marginBottom: 16 }}>
          {[
            { k: 'Throughput', v: '12.4k/s', sub: 'last minute', spark: [40, 42, 45, 48, 50, 52, 50, 48, 52, 56, 58, 60] },
            { k: 'Lag',        v: '128', sub: 'messages · all partitions' },
            { k: 'Total ingested', v: '8.2B', sub: 'rows since pipeline start' },
            { k: 'Disk', v: '412 GB', sub: 'partitioned by month' },
          ].map((m, i) => (
            <div key={i} className="sg-card" style={{ padding: 14 }}>
              <div style={{ fontSize: 11.5, color: 'var(--text-muted)', textTransform: 'uppercase', letterSpacing: '.04em' }}>{m.k}</div>
              <div className="sg-mono sg-tnum" style={{ fontSize: 22, fontWeight: 500, marginTop: 4 }}>{m.v}</div>
              <div style={{ fontSize: 12, color: 'var(--text-muted)', marginTop: 2 }}>{m.sub}</div>
              {m.spark && <div style={{ marginTop: 4 }}><Sparkline values={m.spark} width="100%" height={20}/></div>}
            </div>
          ))}
        </div>

        {/* Two-column: throughput chart + generated stack */}
        <div style={{ display: 'grid', gridTemplateColumns: '1.4fr 1fr', gap: 16, marginBottom: 16 }}>
          <div className="sg-card">
            <div className="sg-card-head">
              <h2>Throughput &amp; lag · last 6h</h2>
              <span style={{ marginLeft: 'auto', fontSize: 11.5, color: 'var(--text-muted)' }}>per partition · 3 partitions</span>
            </div>
            <div style={{ padding: 16, height: 220 }}>
              <PartitionChart/>
            </div>
          </div>

          <div className="sg-card">
            <div className="sg-card-head">
              <h2>Generated stack</h2>
              <span style={{ marginLeft: 'auto', fontSize: 11.5, color: 'var(--text-muted)' }}>3 objects · 1 MV</span>
            </div>
            <ul style={{ margin: 0, padding: 0, listStyle: 'none' }}>
              {[
                { ic: I.Kafka,    n: 'kafka_pageviews_raw_in', t: 'Kafka engine',   sub: '3 consumers · group sangam_pageviews' },
                { ic: I.Layers,   n: 'mv_pageviews_ingest',    t: 'Materialized view', sub: 'JSON → typed rows · 0 errors / min' },
                { ic: I.Database, n: 'pageviews',              t: 'MergeTree',      sub: 'ORDER BY (event_time, user_id) · 64 columns' },
                { ic: I.Error,    n: 'pageviews_dlq',          t: 'DLQ table',      sub: 'TTL 30d · 124 rows', dlq: true },
              ].map((s, i) => {
                const Ic = s.ic;
                return (
                  <li key={i} style={{ padding: '11px 14px', borderBottom: i < 3 ? '1px solid var(--border-default)' : 'none', display: 'flex', gap: 10, alignItems: 'center' }}>
                    <div style={{ width: 28, height: 28, borderRadius: 6, background: s.dlq ? 'var(--status-danger-bg)' : 'var(--bg-subtle)', color: s.dlq ? 'var(--status-danger)' : 'var(--accent-primary)', display: 'inline-flex', alignItems: 'center', justifyContent: 'center', flexShrink: 0 }}>
                      <Ic size={14}/>
                    </div>
                    <div style={{ flex: 1, minWidth: 0 }}>
                      <div className="sg-mono" style={{ fontSize: 12.5, color: 'var(--text-primary)' }}>{s.n}</div>
                      <div style={{ fontSize: 11.5, color: 'var(--text-muted)', marginTop: 1 }}>
                        <span style={{ color: 'var(--text-secondary)' }}>{s.t}</span> · {s.sub}
                      </div>
                    </div>
                    <I.ChevronRight size={12} style={{ color: 'var(--text-muted)' }}/>
                  </li>
                );
              })}
            </ul>
          </div>
        </div>

        {/* DLQ preview */}
        <div className="sg-card">
          <div className="sg-card-head">
            <I.Error size={15} style={{ color: 'var(--status-danger)' }}/>
            <h2>Dead-letter queue · recent rows</h2>
            <span style={{ marginLeft: 'auto', fontSize: 11.5, color: 'var(--text-muted)' }}>124 total · showing 5 most recent</span>
            <Btn size="sm" variant="ghost" icon={I.ArrowRight}>Open DLQ</Btn>
          </div>
          <table className="sg-table">
            <thead>
              <tr>
                <th style={{ width: 130 }}>When</th>
                <th style={{ width: 60 }}>Part</th>
                <th className="sg-td-num" style={{ width: 100 }}>Offset</th>
                <th style={{ width: 200 }}>Error</th>
                <th>Raw message</th>
                <th style={{ width: 80 }}></th>
              </tr>
            </thead>
            <tbody>
              {[
                { at: '14:22:01', p: 2, off: 4_812_402, err: 'missing required field: event_time', msg: '{"user_id":4124,"page_url":"/cart","session_id":"e8…"}' },
                { at: '14:18:44', p: 1, off: 4_811_188, err: 'JSON parse error at byte 142',         msg: '{"user_id":4123,"page_url":"/products/sku-…' },
                { at: '14:14:12', p: 0, off: 4_809_402, err: 'type mismatch: event_time not DateTime', msg: '{"user_id":4118,"event_time":"yesterday at 4pm",…' },
                { at: '14:10:08', p: 2, off: 4_810_244, err: 'missing required field: page_url',     msg: '{"user_id":4115,"event_time":"2026-05-25T14:10:08Z"}' },
                { at: '14:02:18', p: 1, off: 4_808_801, err: 'JSON parse error at byte 0',           msg: '<html><body>404 Not Found' },
              ].map((r, i) => (
                <tr key={i}>
                  <td><span className="sg-mono" style={{ fontSize: 11.5, color: 'var(--text-muted)' }}>{r.at}</span></td>
                  <td><span className="sg-mono sg-tnum">{r.p}</span></td>
                  <td className="sg-td-num sg-mono sg-tnum" style={{ fontSize: 12 }}>{r.off.toLocaleString()}</td>
                  <td><span className="sg-pill sg-pill-danger" style={{ fontSize: 11 }}>{r.err}</span></td>
                  <td><span className="sg-mono" style={{ fontSize: 11.5, color: 'var(--text-secondary)', whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis', display: 'block', maxWidth: 360 }}>{r.msg}</span></td>
                  <td><Btn size="sm" variant="ghost">Retry</Btn></td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </main>
    </div>
  </div>
);

const PartitionChart = () => {
  const W = 680, H = 200, N = 72;
  // throughput per partition (msgs/s)
  const p0 = Array.from({ length: N }, (_, i) => 3800 + Math.sin(i / 6) * 700 + Math.sin(i / 13) * 200);
  const p1 = Array.from({ length: N }, (_, i) => 4200 + Math.sin(i / 5 + 1) * 600);
  const p2 = Array.from({ length: N }, (_, i) => 4100 + Math.sin(i / 4 + 2) * 800);
  const series = [p0, p1, p2];
  const colors = ['var(--accent-primary)', '#7A6B3E', '#A86E3F'];
  const labels = ['partition 0', 'partition 1', 'partition 2'];
  const all = series.flat();
  const max = Math.max(...all) * 1.15;
  const scaleX = (i) => (i / (N - 1)) * W;
  const scaleY = (v) => H - (v / max) * (H - 20) - 4;
  return (
    <svg width="100%" height="100%" viewBox={`0 0 ${W} ${H + 32}`}>
      {[0, 25, 50, 75, 100].map((pp, i) => {
        const y = scaleY(max * pp / 100);
        return (
          <g key={i}>
            <line x1="0" x2={W} y1={y} y2={y} stroke="var(--border-default)" strokeWidth="0.5" strokeDasharray={pp === 0 ? '0' : '2 3'}/>
            <text x="0" y={y - 3} fontSize="10" fontFamily="JetBrains Mono" fill="var(--text-muted)">{((max * pp / 100) / 1000).toFixed(1)}k</text>
          </g>
        );
      })}
      {series.map((s, si) => {
        const pts = s.map((v, i) => `${scaleX(i).toFixed(1)},${scaleY(v).toFixed(1)}`).join(' L');
        return (
          <path key={si} d={`M${pts}`} fill="none" stroke={colors[si]} strokeWidth="1.6" opacity="0.95"/>
        );
      })}
      <g transform={`translate(0,${H + 18})`}>
        {labels.map((l, i) => (
          <g key={i} transform={`translate(${i * 110},0)`}>
            <rect width="10" height="2" y="4" fill={colors[i]}/>
            <text x="14" y="9" fontSize="11" fontFamily="Inter" fill="var(--text-secondary)">{l}</text>
          </g>
        ))}
      </g>
    </svg>
  );
};

window.ING = { IngestionOverview, NewS3Pipeline, NewS3PipelineUpsert, PipelineDetailKafka };
