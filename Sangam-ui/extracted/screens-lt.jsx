// screens-lt.jsx — Long-term (Phase 2-4) screens: Pipelines, Drift, DLQ, Lineage, Catalog, Multi-cluster, Alerts

const I = window.SgI;
const { Topbar, Sidebar, PageHead, Pill, Btn, Sparkline, Motif, KV, Tabs, CodeBlock,
  DagNode, DagEdge, ArrowDef, NAV_PHASE1_PLUS } = window;

// ─────────────────────────────────────────────────────────────────
// PIPELINES LIST (Phase 2)
// ─────────────────────────────────────────────────────────────────
const PIPELINES = [
  { n: 'kafka_orders_v2',           src: 'kafka', topic: 'orders.v2',          tgt: 'bronze_orders',          mode: 'active', lag: '2.4k msgs',   tp: 'k=4.2/s',  drift: 0, dlq: 0,    color: 'success' },
  { n: 'kafka_pageviews_raw',       src: 'kafka', topic: 'web.pageviews',      tgt: 'pageviews',              mode: 'active', lag: '128 msgs',    tp: '12.4k/s',  drift: 1, dlq: 124,  color: 'success' },
  { n: 'kafka_sessions',            src: 'kafka', topic: 'web.sessions',       tgt: 'sessions_raw',           mode: 'active', lag: '24k msgs',    tp: '8.2k/s',   drift: 0, dlq: 0,    color: 'warning' },
  { n: 'kafka_inventory_changes',   src: 'kafka', topic: 'inv.changes',        tgt: 'inventory_cdc_raw',      mode: 'active', lag: '42 msgs',     tp: '12/s',     drift: 0, dlq: 4,    color: 'success' },
  { n: 's3_shopify_daily_dumps',    src: 's3',    topic: 's3://hk-data/shopify/dt=*', tgt: 'shopify_orders_raw', mode: 'active', lag: '0 files',  tp: 'last 02:00', drift: 2, dlq: 0,   color: 'warning' },
  { n: 's3_gcp_marketing_events',   src: 's3',    topic: 's3://hk-data/marketing/*.parquet', tgt: 'marketing_events', mode: 'active', lag: '0 files', tp: 'last 04:00', drift: 0, dlq: 0, color: 'success' },
  { n: 'kafka_fulfilment_status',   src: 'kafka', topic: 'wms.status',         tgt: 'fulfilment_raw',         mode: 'error',  lag: '184k msgs',   tp: '—',        drift: 0, dlq: 1842, color: 'danger' },
  { n: 's3_legacy_logs',            src: 's3',    topic: 's3://hk-data/legacy/year=*', tgt: 'legacy_logs',     mode: 'paused', lag: '—',           tp: '—',        drift: 0, dlq: 0,    color: 'neutral' },
];

const SrcIcon = ({ s }) => s === 'kafka' ? <I.Kafka size={14}/> : <I.S3 size={14}/>;

const PipelinesList = () => (
  <div className="sg-frame">
    <Topbar/>
    <div className="sg-body">
      <Sidebar active="pipelines" items={NAV_PHASE1_PLUS}/>
      <main className="sg-main">
        <PageHead
          title="Pipelines"
          desc={<>Ingest from Kafka topics and S3 buckets. Schema drift is auto-detected; safe changes auto-apply, risky ones queue for review.</>}
          actions={<>
            <Btn icon={I.External}>Brokers & buckets</Btn>
            <Btn variant="primary" icon={I.Plus}>New pipeline</Btn>
          </>}
        />
        <div style={{ display: 'flex', gap: 8, marginBottom: 16, alignItems: 'center' }}>
          <div className="sg-search"><I.Search/><input className="sg-input" placeholder="Search pipelines, topics, paths…"/></div>
          <div className="sg-chip"><I.Kafka size={11}/>Kafka <span className="sg-chip-val">6</span></div>
          <div className="sg-chip"><I.S3 size={11}/>S3 <span className="sg-chip-val">3</span></div>
          <div className="sg-chip">Mode <span className="sg-chip-val">active</span><I.ChevronDown size={11}/></div>
          <div style={{ marginLeft: 'auto', display: 'flex', alignItems: 'center', gap: 12, fontSize: 12.5, color: 'var(--text-secondary)' }}>
            <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}><I.Warning size={12} style={{ color: 'var(--status-warning)' }}/><strong>3</strong> drift events pending review</span>
            <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}><I.Error size={12} style={{ color: 'var(--status-danger)' }}/><strong>1,966</strong> DLQ rows</span>
          </div>
        </div>
        <div className="sg-card" style={{ overflow: 'hidden' }}>
          <table className="sg-table">
            <thead>
              <tr>
                <th>Pipeline</th>
                <th style={{ width: 60 }}>Source</th>
                <th>Topic / Path</th>
                <th style={{ width: 200 }}>Target table</th>
                <th style={{ width: 100 }}>Mode</th>
                <th style={{ width: 130 }}>Throughput</th>
                <th style={{ width: 130 }}>Lag</th>
                <th style={{ width: 80 }}>Drift</th>
                <th style={{ width: 60 }}>DLQ</th>
                <th style={{ width: 40 }}></th>
              </tr>
            </thead>
            <tbody>
              {PIPELINES.map((p, i) => (
                <tr key={i}>
                  <td><span className="sg-mono" style={{ color: 'var(--accent-primary)', fontSize: 13 }}>{p.n}</span></td>
                  <td><SrcIcon s={p.src}/></td>
                  <td><span className="sg-mono" style={{ fontSize: 12, color: 'var(--text-secondary)' }}>{p.topic}</span></td>
                  <td><span className="sg-mono" style={{ fontSize: 12.5 }}>{p.tgt}</span></td>
                  <td><Pill kind={p.color === 'danger' ? 'danger' : p.color === 'warning' ? 'warning' : p.color === 'neutral' ? 'neutral' : 'success'} label={p.mode === 'error' ? 'Error' : p.mode === 'paused' ? 'Paused' : 'Active'} pulse={p.mode === 'active' && p.color !== 'warning'}/></td>
                  <td>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                      <Sparkline values={Array.from({length: 24}, (_, k) => 50 + Math.sin((i*3+k)/3) * 25 + (p.mode === 'error' && k > 20 ? -30 : 0))} width={48} height={16}/>
                      <span className="sg-mono sg-tnum" style={{ fontSize: 12 }}>{p.tp}</span>
                    </div>
                  </td>
                  <td><span className="sg-mono sg-tnum" style={{ fontSize: 12, color: p.mode === 'error' ? 'var(--status-danger)' : 'var(--text-secondary)' }}>{p.lag}</span></td>
                  <td>{p.drift > 0 ? <span className="sg-pill sg-pill-warning"><span className="sg-pill-dot"></span>{p.drift}</span> : <span style={{ color: 'var(--text-muted)' }}>—</span>}</td>
                  <td>{p.dlq > 0 ? <span className="sg-mono sg-tnum" style={{ color: p.dlq > 100 ? 'var(--status-danger)' : 'var(--status-warning)' }}>{p.dlq.toLocaleString()}</span> : <span style={{ color: 'var(--text-muted)' }}>0</span>}</td>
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
// SCHEMA DRIFT REVIEW (Phase 2)
// ─────────────────────────────────────────────────────────────────
const SchemaDrift = () => (
  <div className="sg-frame">
    <Topbar/>
    <div className="sg-body">
      <Sidebar active="pipelines" items={NAV_PHASE1_PLUS}/>
      <main className="sg-main">
        <div style={{ display: 'flex', alignItems: 'center', gap: 8, fontSize: 12.5, color: 'var(--text-muted)', marginBottom: 8 }}>
          <span style={{ cursor: 'pointer' }}>Pipelines</span>
          <I.ChevronRight size={11}/>
          <span className="sg-mono" style={{ cursor: 'pointer', color: 'var(--accent-primary)' }}>kafka_pageviews_raw</span>
          <I.ChevronRight size={11}/>
          <span style={{ color: 'var(--text-primary)' }}>Schema drift</span>
        </div>
        <PageHead
          title={<><span className="sg-mono">kafka_pageviews_raw</span> · Schema drift</>}
          desc={<>Differences between the latest sample and the current target schema.</>}
          actions={<><Btn icon={I.Refresh}>Resample now</Btn></>}
        />
        <div style={{ display: 'flex', alignItems: 'center', gap: 16, marginBottom: 16, fontSize: 13, color: 'var(--text-secondary)' }}>
          <span>Last sample: <span className="sg-mono">14:25:00 UTC</span> · 1,000 messages</span>
          <span style={{ color: 'var(--text-muted)' }}>·</span>
          <span>Fingerprint <span className="sg-mono">a3f8…d12</span> differs from <span className="sg-mono">b002…7e1</span></span>
          <span style={{ marginLeft: 'auto', color: 'var(--status-warning)', display: 'inline-flex', alignItems: 'center', gap: 6 }}>
            <I.Warning size={13}/>3 changes detected · 2 auto-applied · 1 requires approval
          </span>
        </div>

        <div className="sg-stack-md">
          {/* Change 1 — auto-applied */}
          <div className="sg-card">
            <div style={{ padding: '14px 18px', display: 'flex', alignItems: 'center', gap: 14, borderBottom: '1px solid var(--border-default)' }}>
              <div style={{ width: 28, height: 28, borderRadius: 6, background: 'var(--status-success-bg)', color: 'var(--status-success)', display: 'inline-flex', alignItems: 'center', justifyContent: 'center' }}><I.Check size={16}/></div>
              <div style={{ flex: 1 }}>
                <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                  <span style={{ fontSize: 14, fontWeight: 500 }}>Add field <span className="sg-mono" style={{ color: 'var(--accent-primary)' }}>experiment_variant</span></span>
                  <Pill kind="info" label="Added field" dot={false}/>
                  <Pill kind="success" label="Auto-applied"/>
                </div>
                <div style={{ fontSize: 12.5, color: 'var(--text-secondary)', marginTop: 3 }}>
                  Observed in 87% of sampled messages · inferred type <span className="sg-mono" style={{ color: 'var(--status-info)' }}>Nullable(String)</span> · LowCardinality (4 distinct values)
                </div>
              </div>
              <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>4 min ago</span>
              <Btn size="sm" icon={I.Cycle}>Rollback</Btn>
            </div>
            <div style={{ padding: 14, background: 'var(--bg-base)' }}>
              <CodeBlock lang="sql" code={`ALTER TABLE healthkart_prod.pageviews
  ADD COLUMN experiment_variant LowCardinality(Nullable(String)) AFTER user_id;
-- Audit: auto-applied by sangam @ 14:25:14 UTC · request 01HMXY9P21…`}/>
            </div>
          </div>

          {/* Change 2 — needs approval */}
          <div className="sg-card" style={{ borderColor: 'var(--status-warning)' }}>
            <div style={{ padding: '14px 18px', display: 'flex', alignItems: 'center', gap: 14, borderBottom: '1px solid var(--border-default)', background: 'var(--status-warning-bg)' }}>
              <div style={{ width: 28, height: 28, borderRadius: 6, background: 'var(--bg-surface)', color: 'var(--status-warning)', display: 'inline-flex', alignItems: 'center', justifyContent: 'center' }}><I.Warning size={16}/></div>
              <div style={{ flex: 1 }}>
                <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                  <span style={{ fontSize: 14, fontWeight: 500 }}>Type change on <span className="sg-mono" style={{ color: 'var(--accent-primary)' }}>session_duration_ms</span></span>
                  <Pill kind="warning" label="Type narrowing"/>
                  <Pill kind="neutral" label="Pending approval"/>
                </div>
                <div style={{ fontSize: 12.5, color: 'var(--text-primary)', marginTop: 3 }}>
                  <span className="sg-mono" style={{ color: 'var(--status-info)' }}>UInt64</span> → <span className="sg-mono" style={{ color: 'var(--status-info)' }}>UInt32</span> · narrowing requires mutation. Risk: existing rows with values &gt; 2³² will fail.
                </div>
              </div>
              <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>4 min ago</span>
            </div>
            <div style={{ padding: 14 }}>
              <CodeBlock lang="sql" code={`-- Proposed change
ALTER TABLE healthkart_prod.pageviews
  MODIFY COLUMN session_duration_ms UInt32;

-- Sangam pre-flight check: 0 of 8,213,422,991 rows would overflow.
-- Estimated mutation duration: ~14 minutes`}/>
            </div>
            <div style={{ padding: '0 14px 14px', display: 'flex', gap: 8 }}>
              <Btn variant="primary" icon={I.Check}>Approve & apply</Btn>
              <Btn icon={I.X}>Reject</Btn>
              <Btn variant="ghost" icon={I.Sparkles}>Keep wider (UInt64)</Btn>
              <span style={{ marginLeft: 'auto', fontSize: 12, color: 'var(--text-muted)', display: 'flex', alignItems: 'center', gap: 4 }}>
                <I.Lock size={11}/>Admin only
              </span>
            </div>
          </div>

          {/* Change 3 — auto-applied widening */}
          <div className="sg-card">
            <div style={{ padding: '14px 18px', display: 'flex', alignItems: 'center', gap: 14 }}>
              <div style={{ width: 28, height: 28, borderRadius: 6, background: 'var(--status-success-bg)', color: 'var(--status-success)', display: 'inline-flex', alignItems: 'center', justifyContent: 'center' }}><I.Check size={16}/></div>
              <div style={{ flex: 1 }}>
                <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                  <span style={{ fontSize: 14, fontWeight: 500 }}>Widen <span className="sg-mono" style={{ color: 'var(--accent-primary)' }}>page_load_time</span></span>
                  <Pill kind="info" label="Type widening"/>
                  <Pill kind="success" label="Auto-applied"/>
                </div>
                <div style={{ fontSize: 12.5, color: 'var(--text-secondary)', marginTop: 3 }}>
                  <span className="sg-mono">Int32</span> → <span className="sg-mono">Float64</span> · safe widening, decimal values now observed
                </div>
              </div>
              <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>4 min ago</span>
              <Btn size="sm" icon={I.Cycle}>Rollback</Btn>
            </div>
          </div>
        </div>

        {/* Schema delta preview */}
        <div className="sg-card" style={{ marginTop: 24 }}>
          <div className="sg-card-head"><h2>Full schema delta</h2><span style={{ marginLeft: 'auto', fontSize: 11.5, color: 'var(--text-muted)' }}>side-by-side · 64 fields total</span></div>
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', borderTop: '1px solid var(--border-default)' }}>
            <div style={{ padding: 14, borderRight: '1px solid var(--border-default)' }}>
              <div style={{ fontSize: 11.5, color: 'var(--text-muted)', textTransform: 'uppercase', letterSpacing: '.04em', marginBottom: 6 }}>Current target schema</div>
              <CodeBlock lang="sql" code={`event_time      DateTime64(3)
user_id         UInt64
session_id      String
page_url        String
referrer        Nullable(String)
session_duration_ms  UInt64
page_load_time  Int32`}/>
            </div>
            <div style={{ padding: 14, background: 'color-mix(in oklab, var(--accent-primary) 4%, transparent)' }}>
              <div style={{ fontSize: 11.5, color: 'var(--accent-primary)', textTransform: 'uppercase', letterSpacing: '.04em', marginBottom: 6 }}>Sampled schema</div>
              <CodeBlock lang="sql" code={`event_time      DateTime64(3)
user_id         UInt64
session_id      String
page_url        String
referrer        Nullable(String)
session_duration_ms  UInt32   -- narrowed
page_load_time  Float64       -- widened
experiment_variant   LowCardinality(Nullable(String))  -- new`}/>
            </div>
          </div>
        </div>
      </main>
    </div>
  </div>
);

// ─────────────────────────────────────────────────────────────────
// LINEAGE (Phase 3) — column-level lineage view
// ─────────────────────────────────────────────────────────────────
const Lineage = () => (
  <div className="sg-frame">
    <Topbar/>
    <div className="sg-body">
      <Sidebar active="lineage" items={NAV_PHASE1_PLUS}/>
      <main className="sg-main sg-main-wide">
        <PageHead
          title="Lineage"
          desc={<>Column-level lineage parsed from MVs, workflow SELECTs, and pipeline targets. Focused on <span className="sg-mono" style={{ color: 'var(--accent-primary)' }}>gold_revenue_by_brand.gmv</span>.</>}
          actions={<>
            <Btn icon={I.Filter}>Filter columns</Btn>
            <Btn icon={I.External}>Export DOT</Btn>
          </>}
        />
        <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 16 }}>
          <div className="sg-search" style={{ width: 320 }}><I.Search/><input className="sg-input sg-mono" defaultValue="gold_revenue_by_brand.gmv"/></div>
          <span className="sg-chip active">Direction <span className="sg-chip-val">both</span><I.ChevronDown size={11}/></span>
          <span className="sg-chip">Depth <span className="sg-chip-val">5</span><I.ChevronDown size={11}/></span>
          <span className="sg-chip">Show <span className="sg-chip-val">columns</span><I.ChevronDown size={11}/></span>
          <span style={{ marginLeft: 'auto', fontSize: 12.5, color: 'var(--text-muted)' }}>3 upstream sources · 4 downstream consumers</span>
        </div>

        <div className="sg-card" style={{ padding: 16, height: 560, background:
          'radial-gradient(circle at 1px 1px, var(--border-default) 1px, transparent 1.2px) 0 0 / 18px 18px' }}>
          <svg viewBox="0 0 1280 520" width="100%" height="100%">
            <ArrowDef/>
            {/* Layer 1: source tables (left) */}
            <DagNode x={20}  y={30}   w={200} h={66} title="bronze_orders"        sub="kafka_orders_v2" status="pending"/>
            <DagNode x={20}  y={130}  w={200} h={66} title="bronze_order_items"   sub="kafka_orders_v2" status="pending"/>
            <DagNode x={20}  y={230}  w={200} h={66} title="dim_brands"           sub="s3 dump (daily)" status="pending"/>
            <DagNode x={20}  y={330}  w={200} h={66} title="bronze_promotions"    sub="kafka_promotions" status="pending"/>

            {/* Layer 2: silver MVs */}
            <DagNode x={300} y={30}  w={220} h={66} title="silver_orders_daily"    sub="mv · AggregatingMT" status="success"/>
            <DagNode x={300} y={180} w={220} h={66} title="silver_promo_attribution" sub="workflow · daily 02:00" status="success"/>

            {/* Layer 3: target (focused) */}
            <DagNode x={580} y={100} w={240} h={80} title="gold_revenue_by_brand"  sub="mv · gmv column" status="accent" accent badge="FOCUS"/>

            {/* Layer 4: downstream consumers */}
            <DagNode x={900} y={30}   w={220} h={66} title="Cube · revenue_cube"   sub="BI · refreshed daily"  status="pending"/>
            <DagNode x={900} y={130}  w={220} h={66} title="Metabase · revenue"    sub="dashboard · 14 charts" status="pending"/>
            <DagNode x={900} y={230}  w={220} h={66} title="weekly_finance_report" sub="workflow · email"     status="pending"/>
            <DagNode x={900} y={330}  w={220} h={66} title="ml_forecast_features"  sub="workflow · python"    status="pending"/>

            {/* Edges */}
            {[
              [[220, 63],  [300, 63]],
              [[220, 163], [300, 63]],
              [[220, 263], [300, 213]],
              [[220, 363], [300, 213]],
              [[520, 63],  [580, 140]],
              [[520, 213], [580, 140]],
              [[820, 140], [900, 63]],
              [[820, 140], [900, 163]],
              [[820, 140], [900, 263]],
              [[820, 140], [900, 363]],
            ].map(([f, t], i) => <DagEdge key={i} from={f} to={t}/>)}

            {/* Column path highlight (yellow trace) */}
            <g opacity="0.9">
              <path d="M 220 90 C 260 90, 260 50, 300 50" stroke="var(--accent-primary)" strokeWidth="2.5" fill="none"/>
              <path d="M 520 50 C 550 50, 550 130, 580 130" stroke="var(--accent-primary)" strokeWidth="2.5" fill="none"/>
              <path d="M 820 130 C 850 130, 850 60, 900 60" stroke="var(--accent-primary)" strokeWidth="2.5" fill="none"/>
            </g>
            <text x="240" y="20" fontSize="11" fill="var(--accent-primary)" fontFamily="JetBrains Mono">.gmv (Float64)</text>
            <text x="540" y="40" fontSize="11" fill="var(--accent-primary)" fontFamily="JetBrains Mono">sumState(gmv)</text>
            <text x="840" y="50" fontSize="11" fill="var(--accent-primary)" fontFamily="JetBrains Mono">.gmv</text>
          </svg>
        </div>

        <div style={{ marginTop: 16, display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 16 }}>
          <div className="sg-card" style={{ padding: 16 }}>
            <h2 style={{ margin: '0 0 8px', fontSize: 13, fontWeight: 500 }}>What upstream produces <span className="sg-mono">gmv</span>?</h2>
            <ul style={{ margin: 0, padding: 0, listStyle: 'none', fontSize: 13 }}>
              {[
                ['bronze_orders.gmv',  'Float64',    'raw'],
                ['bronze_order_items.price * quantity', 'Float64', 'derived'],
                ['silver_orders_daily.gmv', 'AggregateFunction(sum, Float64)', 'aggregated'],
              ].map(([c, t, k], i) => (
                <li key={i} style={{ padding: '8px 0', borderBottom: i < 2 ? '1px solid var(--border-default)' : 'none', display: 'flex', alignItems: 'center', gap: 8 }}>
                  <I.ArrowRight size={12} style={{ color: 'var(--text-muted)' }}/>
                  <span className="sg-mono" style={{ fontSize: 12.5, flex: 1 }}>{c}</span>
                  <span className="sg-mono" style={{ fontSize: 11.5, color: 'var(--status-info)' }}>{t}</span>
                  <span className="sg-pill sg-pill-neutral" style={{ fontSize: 10.5 }}>{k}</span>
                </li>
              ))}
            </ul>
          </div>
          <div className="sg-card" style={{ padding: 16 }}>
            <h2 style={{ margin: '0 0 8px', fontSize: 13, fontWeight: 500 }}>Who downstream depends on <span className="sg-mono">gmv</span>?</h2>
            <ul style={{ margin: 0, padding: 0, listStyle: 'none', fontSize: 13 }}>
              {[
                ['Cube · revenue_cube',     'BI',     'last refresh 6m ago'],
                ['Metabase · Revenue Dash', 'BI',     '14 charts depend'],
                ['weekly_finance_report',   'Workflow','runs Mondays 09:00'],
                ['ml_forecast_features',    'Workflow','runs daily 03:00'],
              ].map(([c, t, k], i) => (
                <li key={i} style={{ padding: '8px 0', borderBottom: i < 3 ? '1px solid var(--border-default)' : 'none', display: 'flex', alignItems: 'center', gap: 8 }}>
                  <I.ArrowRight size={12} style={{ color: 'var(--text-muted)' }}/>
                  <span style={{ fontSize: 13, flex: 1 }}>{c}</span>
                  <span className="sg-pill sg-pill-info" style={{ fontSize: 10.5 }}>{t}</span>
                  <span style={{ fontSize: 11.5, color: 'var(--text-muted)' }}>{k}</span>
                </li>
              ))}
            </ul>
          </div>
        </div>
      </main>
    </div>
  </div>
);

// ─────────────────────────────────────────────────────────────────
// MULTI-CLUSTER OVERVIEW (Phase 4)
// ─────────────────────────────────────────────────────────────────
const MultiCluster = () => (
  <div className="sg-frame">
    {/* Override topbar with cluster picker */}
    <div className="sg-topbar">
      <div className="sg-wordmark">Sangam</div>
      <div className="sg-cluster-badge" style={{ padding: '6px 10px', minWidth: 280 }}>
        <I.Cluster size={13}/>
        <span style={{ fontSize: 12.5, color: 'var(--text-muted)' }}>Cluster</span>
        <span className="sg-mono" style={{ fontSize: 12.5, color: 'var(--text-primary)' }}>all 4 clusters</span>
        <I.ChevronDown size={11} style={{ marginLeft: 'auto' }}/>
      </div>
      <div className="sg-topbar-right">
        <div className="sg-cmdk">
          <I.Search size={13}/>
          <span>Search across all clusters…</span>
          <kbd>⌘K</kbd>
        </div>
        <div className="sg-user-pill">
          <div className="sg-avatar">HV</div>
          <span style={{ fontSize: 13 }}>Harsh V</span>
          <I.ChevronDown size={13} style={{ color: 'var(--text-muted)' }}/>
        </div>
      </div>
    </div>

    <div className="sg-body">
      <Sidebar active="cluster" items={[
        { id: 'overview', label: 'Cluster overview', icon: I.Cluster, _new: true },
        ...NAV_PHASE1_PLUS,
      ]}/>
      <main className="sg-main">
        <PageHead
          title="Cluster overview"
          desc="All ClickHouse clusters Sangam manages. Switch into one to scope every page to it."
          actions={<>
            <Btn icon={I.External}>Replication queue</Btn>
            <Btn variant="primary" icon={I.Plus}>Add cluster</Btn>
          </>}
        />
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(2, 1fr)', gap: 16 }}>
          {[
            { n: 'prod-blr',     env: 'production',  v: '25.3.2.39', nodes: 6, tbl: 412, mvs: 84, lag: '0.4s', cpu: 42, mem: 68, role: 'admin', s: 'success', region: 'Mumbai · 3 shards × 2 replicas' },
            { n: 'prod-sg',      env: 'production',  v: '25.3.2.39', nodes: 6, tbl: 412, mvs: 84, lag: '0.6s', cpu: 38, mem: 71, role: 'admin', s: 'success', region: 'Singapore · 3 × 2' },
            { n: 'staging-blr',  env: 'staging',     v: '25.4.1.18', nodes: 3, tbl: 318, mvs: 64, lag: '0.2s', cpu: 14, mem: 22, role: 'engineer', s: 'success', region: 'Mumbai · 1 × 3' },
            { n: 'analytics',    env: 'standalone',  v: '24.12.4',   nodes: 1, tbl: 127, mvs: 34, lag: '—',    cpu: 22, mem: 38, role: 'admin', s: 'warning', region: 'standalone · upgrade available', warn: 'CH 24.12 — upgrade to 25.x recommended' },
          ].map((c, i) => (
            <div key={i} className="sg-card" style={{ padding: 0, overflow: 'hidden' }}>
              <div style={{ padding: '14px 18px', borderBottom: '1px solid var(--border-default)', display: 'flex', alignItems: 'center', gap: 12 }}>
                <I.Cluster size={20} style={{ color: 'var(--accent-primary)' }}/>
                <div style={{ flex: 1 }}>
                  <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                    <span style={{ fontSize: 15, fontWeight: 500 }} className="sg-mono">{c.n}</span>
                    <Pill kind={c.env === 'production' ? 'success' : c.env === 'staging' ? 'info' : 'neutral'} label={c.env} dot={false}/>
                    <Pill kind={c.s} label={c.s === 'success' ? 'Healthy' : 'Warning'} pulse={c.s === 'success'}/>
                  </div>
                  <div style={{ fontSize: 12, color: 'var(--text-muted)', marginTop: 2 }}>{c.region}</div>
                </div>
                <div style={{ fontSize: 11, color: 'var(--text-muted)', textAlign: 'right' }}>
                  Your role<br/>
                  <span className="sg-pill sg-pill-info" style={{ marginTop: 2 }}>{c.role}</span>
                </div>
              </div>
              <div style={{ padding: 14, display: 'grid', gridTemplateColumns: 'repeat(4, 1fr)', gap: 12, fontSize: 12 }}>
                {[
                  ['Version', c.v, true],
                  ['Nodes', c.nodes, false],
                  ['Tables', c.tbl, false],
                  ['MVs', c.mvs, false],
                ].map(([k, v, mono], i) => (
                  <div key={i}>
                    <div style={{ fontSize: 11, color: 'var(--text-muted)', textTransform: 'uppercase', letterSpacing: '.04em' }}>{k}</div>
                    <div className={mono ? 'sg-mono sg-tnum' : 'sg-tnum'} style={{ fontSize: 14, marginTop: 2 }}>{v}</div>
                  </div>
                ))}
              </div>
              <div style={{ padding: '0 14px 14px', display: 'grid', gridTemplateColumns: 'repeat(3, 1fr)', gap: 12 }}>
                {[
                  { k: 'MV lag', v: c.lag, sub: <Sparkline values={Array.from({length: 24}, (_,k) => 50 + Math.sin((i*5+k)/3) * 12)} width="100%" height={28}/> },
                  { k: 'CPU', v: c.cpu + '%', sub: <div style={{ height: 6, background: 'var(--bg-subtle)', borderRadius: 3, overflow: 'hidden', marginTop: 6 }}><div style={{ width: `${c.cpu}%`, height: '100%', background: c.cpu > 80 ? 'var(--status-danger)' : 'var(--accent-primary)' }}/></div> },
                  { k: 'Memory', v: c.mem + '%', sub: <div style={{ height: 6, background: 'var(--bg-subtle)', borderRadius: 3, overflow: 'hidden', marginTop: 6 }}><div style={{ width: `${c.mem}%`, height: '100%', background: c.mem > 80 ? 'var(--status-danger)' : 'var(--accent-primary)' }}/></div> },
                ].map((m, i) => (
                  <div key={i}>
                    <div style={{ fontSize: 11, color: 'var(--text-muted)' }}>{m.k}</div>
                    <div className="sg-mono sg-tnum" style={{ fontSize: 13, marginTop: 2 }}>{m.v}</div>
                    <div style={{ height: 28 }}>{m.sub}</div>
                  </div>
                ))}
              </div>
              {c.warn && (
                <div style={{ padding: '8px 14px', borderTop: '1px solid var(--border-default)', background: 'var(--status-warning-bg)', color: 'var(--status-warning)', fontSize: 12, display: 'flex', alignItems: 'center', gap: 8 }}>
                  <I.Warning size={13}/>{c.warn}
                </div>
              )}
              <div style={{ padding: '10px 14px', borderTop: '1px solid var(--border-default)', display: 'flex', gap: 8 }}>
                <Btn size="sm" variant="primary">Open<I.ArrowRight size={11}/></Btn>
                <Btn size="sm" variant="ghost" icon={I.External}>Replication</Btn>
                <Btn size="sm" variant="ghost" icon={I.Settings}>Settings</Btn>
              </div>
            </div>
          ))}
        </div>
      </main>
    </div>
  </div>
);

window.LT = { PipelinesList, SchemaDrift, Lineage, MultiCluster };
