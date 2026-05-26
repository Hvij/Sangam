// screens-extras.jsx — extra Phase 1 + Phase 2/3 screens for the refined template
// CommandPalette overlay, Empty workflows state, New Kafka pipeline wizard, Alerting rules

const I = window.SgI;
const { Topbar, Sidebar, PageHead, Pill, Btn, Sparkline, Motif, KV, Tabs, CodeBlock,
  DagNode, DagEdge, ArrowDef, NAV_PHASE1, NAV_PHASE1_PLUS } = window;
const { WorkflowsList } = window.P1C;

// ─────────────────────────────────────────────────────────────────
// COMMAND PALETTE — overlay on top of Workflows list
// ─────────────────────────────────────────────────────────────────
const CmdK = () => {
  const groups = [
    { label: 'Navigate', items: [
      { icon: I.GitBranch, l: 'Go to Workflows',  hint: 'g w' },
      { icon: I.Layers,    l: 'Go to Materialized views', hint: 'g m' },
      { icon: I.Database,  l: 'Go to Tables',     hint: 'g t' },
      { icon: I.Wand,      l: 'Go to Optimizer',  hint: 'g o' },
    ]},
    { label: 'Resources matching "rev"', items: [
      { icon: I.GitBranch, l: 'daily_revenue_rollup',     sub: 'workflow · daily 02:00 IST', mono: true },
      { icon: I.Layers,    l: 'mv_revenue_by_brand_d',    sub: 'MV · AggregatingMergeTree',  mono: true },
      { icon: I.Database,  l: 'gold_revenue_by_brand',    sub: 'table · 124k rows · 38 MB',  mono: true },
    ]},
    { label: 'Actions', items: [
      { icon: I.Wand,      l: 'Run optimizer scan now',   hint: '↵' },
      { icon: I.Refresh,   l: 'Resync materialized view registry' },
      { icon: I.Lock,      l: 'Log out' },
    ]},
  ];
  return (
    <div className="sg-frame">
      <Topbar/>
      <div className="sg-body">
        <Sidebar active="workflows"/>
        <main className="sg-main" style={{ filter: 'blur(2px) saturate(0.8)', opacity: 0.6, pointerEvents: 'none' }}>
          <WorkflowsList/>
        </main>
      </div>
      {/* Overlay */}
      <div style={{
        position: 'absolute', inset: 0,
        background: 'rgba(26,26,24,0.32)', backdropFilter: 'blur(2px)',
        display: 'flex', justifyContent: 'center', paddingTop: 96,
      }}>
        <div className="sg-card" style={{
          width: 640, height: 'fit-content',
          background: 'var(--bg-surface)',
          boxShadow: '0 24px 60px rgba(0,0,0,0.18), 0 0 0 1px rgba(0,0,0,0.04)',
          borderRadius: 12, overflow: 'hidden',
        }}>
          {/* Input */}
          <div style={{ padding: '14px 18px', borderBottom: '1px solid var(--border-default)', display: 'flex', alignItems: 'center', gap: 12 }}>
            <I.Search size={18} style={{ color: 'var(--text-muted)' }}/>
            <input style={{
              flex: 1, border: 0, outline: 'none', background: 'transparent',
              fontFamily: 'inherit', fontSize: 16, color: 'var(--text-primary)',
            }} placeholder="Search Sangam…" defaultValue="rev"/>
            <kbd style={{
              fontFamily: 'JetBrains Mono', fontSize: 11,
              padding: '2px 6px', borderRadius: 4,
              background: 'var(--bg-subtle)', border: '1px solid var(--border-default)',
              color: 'var(--text-secondary)',
            }}>esc</kbd>
          </div>
          {/* Results */}
          <div style={{ maxHeight: 480, overflow: 'auto' }}>
            {groups.map((g, gi) => (
              <div key={gi}>
                <div style={{ padding: '10px 18px 4px', fontSize: 11, color: 'var(--text-muted)', textTransform: 'uppercase', letterSpacing: '.06em' }}>{g.label}</div>
                {g.items.map((it, i) => {
                  const Ic = it.icon;
                  const selected = gi === 1 && i === 0;
                  return (
                    <div key={i} style={{
                      padding: '8px 18px', display: 'flex', alignItems: 'center', gap: 12,
                      background: selected ? 'var(--accent-primary-subtle)' : 'transparent',
                      borderLeft: selected ? '2px solid var(--accent-primary)' : '2px solid transparent',
                      cursor: 'pointer',
                    }}>
                      <Ic size={16} style={{ color: selected ? 'var(--accent-primary)' : 'var(--text-muted)' }}/>
                      <div style={{ flex: 1 }}>
                        <div className={it.mono ? 'sg-mono' : ''} style={{ fontSize: it.mono ? 13.5 : 13.5, color: 'var(--text-primary)' }}>{it.l}</div>
                        {it.sub && <div style={{ fontSize: 12, color: 'var(--text-muted)', marginTop: 1 }}>{it.sub}</div>}
                      </div>
                      {it.hint && <kbd style={{
                        fontFamily: 'JetBrains Mono', fontSize: 10.5,
                        padding: '2px 6px', borderRadius: 3,
                        background: 'var(--bg-subtle)', border: '1px solid var(--border-default)',
                        color: 'var(--text-secondary)',
                      }}>{it.hint}</kbd>}
                    </div>
                  );
                })}
              </div>
            ))}
          </div>
          <div style={{ padding: '10px 18px', borderTop: '1px solid var(--border-default)', display: 'flex', gap: 16, fontSize: 11.5, color: 'var(--text-muted)' }}>
            <span><kbd style={{ fontFamily: 'JetBrains Mono', padding: '1px 4px', background: 'var(--bg-subtle)', border: '1px solid var(--border-default)', borderRadius: 3 }}>↑</kbd> <kbd style={{ fontFamily: 'JetBrains Mono', padding: '1px 4px', background: 'var(--bg-subtle)', border: '1px solid var(--border-default)', borderRadius: 3 }}>↓</kbd> navigate</span>
            <span><kbd style={{ fontFamily: 'JetBrains Mono', padding: '1px 4px', background: 'var(--bg-subtle)', border: '1px solid var(--border-default)', borderRadius: 3 }}>↵</kbd> open</span>
            <span style={{ marginLeft: 'auto' }}>Synced 14s ago · 127 tables · 34 MVs · 12 workflows</span>
          </div>
        </div>
      </div>
    </div>
  );
};

// ─────────────────────────────────────────────────────────────────
// EMPTY STATE — no workflows yet (fresh install)
// ─────────────────────────────────────────────────────────────────
const EmptyWorkflows = () => (
  <div className="sg-frame">
    <Topbar/>
    <div className="sg-body">
      <Sidebar active="workflows"/>
      <main className="sg-main">
        <PageHead
          title="Workflows"
          desc="SQL pipelines defined as YAML DAGs. Scheduled, retried, observed."
          actions={<><Btn variant="primary" icon={I.Plus}>New workflow</Btn></>}
        />
        <div className="sg-card" style={{ padding: '80px 24px', textAlign: 'center' }}>
          {/* Illustration: branching DAG */}
          <svg width="120" height="120" viewBox="0 0 120 120" style={{ margin: '0 auto', display: 'block' }}>
            <defs>
              <marker id="emp-arr" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto">
                <path d="M0,0 L10,5 L0,10 Z" fill="var(--accent-primary)" opacity="0.65"/>
              </marker>
            </defs>
            <g fill="none" stroke="var(--accent-primary)" strokeWidth="1.6" opacity="0.85">
              <rect x="10" y="48" width="32" height="24" rx="4"/>
              <rect x="52" y="20" width="32" height="24" rx="4"/>
              <rect x="52" y="76" width="32" height="24" rx="4"/>
              <rect x="94" y="48" width="22" height="24" rx="4"/>
              <path d="M42 60 C 48 60, 48 32, 52 32" markerEnd="url(#emp-arr)"/>
              <path d="M42 60 C 48 60, 48 88, 52 88" markerEnd="url(#emp-arr)"/>
              <path d="M84 32 C 90 32, 90 60, 94 60" markerEnd="url(#emp-arr)"/>
              <path d="M84 88 C 90 88, 90 60, 94 60" markerEnd="url(#emp-arr)"/>
              <circle cx="26" cy="60" r="2" fill="var(--accent-primary)" stroke="none"/>
              <circle cx="68" cy="32" r="2" fill="var(--accent-primary)" stroke="none"/>
              <circle cx="68" cy="88" r="2" fill="var(--accent-primary)" stroke="none"/>
              <circle cx="105" cy="60" r="2" fill="var(--accent-primary)" stroke="none"/>
            </g>
          </svg>
          <h3 style={{ fontSize: 18, fontWeight: 500, margin: '24px 0 6px' }}>No workflows yet</h3>
          <p style={{ fontSize: 14, color: 'var(--text-secondary)', margin: '0 auto 24px', maxWidth: 380, lineHeight: 1.55 }}>
            Workflows run scheduled SQL pipelines as YAML DAGs. Sangam handles retries, parallel branches, conditional steps, and live logs — so you can stop juggling cron and Slack.
          </p>
          <div style={{ display: 'flex', gap: 10, justifyContent: 'center', alignItems: 'center' }}>
            <Btn variant="primary" icon={I.Plus}>Create your first workflow</Btn>
            <span style={{ color: 'var(--text-muted)', fontSize: 13 }}>or</span>
            <Btn variant="ghost">Start from a template<I.ChevronRight size={12}/></Btn>
          </div>
          <div style={{ marginTop: 56, paddingTop: 32, borderTop: '1px solid var(--border-default)', maxWidth: 720, margin: '56px auto 0' }}>
            <div style={{ fontSize: 11.5, color: 'var(--text-muted)', textTransform: 'uppercase', letterSpacing: '.06em', marginBottom: 16 }}>Templates</div>
            <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, 1fr)', gap: 12, textAlign: 'left' }}>
              {[
                { t: 'Refresh aggregate',     d: 'Sensor → INSERT INTO MV target → notify on failure', icon: I.Refresh },
                { t: 'Wait, then transform',  d: 'Wait for upstream sentinel, then transform', icon: I.Clock },
                { t: 'Multi-source merge',    d: 'Three parallel sources → join → ALTER target', icon: I.GitBranch },
              ].map((tpl, i) => {
                const Ic = tpl.icon;
                return (
                  <div key={i} style={{
                    padding: 14, borderRadius: 8, border: '1px solid var(--border-default)',
                    background: 'var(--bg-surface)', cursor: 'pointer',
                  }}>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 6 }}>
                      <Ic size={15} style={{ color: 'var(--accent-primary)' }}/>
                      <span style={{ fontSize: 13.5, fontWeight: 500 }}>{tpl.t}</span>
                    </div>
                    <div style={{ fontSize: 12.5, color: 'var(--text-secondary)', lineHeight: 1.5 }}>{tpl.d}</div>
                  </div>
                );
              })}
            </div>
          </div>
        </div>
      </main>
    </div>
  </div>
);

// ─────────────────────────────────────────────────────────────────
// NEW KAFKA PIPELINE WIZARD (Phase 2)
// ─────────────────────────────────────────────────────────────────
const NewKafkaPipeline = () => (
  <div className="sg-frame">
    <Topbar/>
    <div className="sg-body">
      <Sidebar active="pipelines" items={NAV_PHASE1_PLUS}/>
      <main className="sg-main">
        <div style={{ display: 'flex', alignItems: 'center', gap: 8, fontSize: 12.5, color: 'var(--text-muted)', marginBottom: 8 }}>
          <span>Pipelines</span>
          <I.ChevronRight size={11}/>
          <span style={{ color: 'var(--text-primary)' }}>New Kafka pipeline</span>
        </div>
        <PageHead
          title="New Kafka pipeline"
          desc={<>Sample a topic, infer the schema, preview the generated <span className="sg-mono">Kafka engine + MV + MergeTree</span> stack.</>}
        />

        {/* Stepper */}
        <div style={{ display: 'flex', alignItems: 'center', gap: 16, marginBottom: 24, padding: '0 4px' }}>
          {[
            { n: 1, l: 'Broker',    s: 'done' },
            { n: 2, l: 'Topic',     s: 'done' },
            { n: 3, l: 'Sample & infer', s: 'active' },
            { n: 4, l: 'Target',    s: 'pending' },
            { n: 5, l: 'Review',    s: 'pending' },
          ].map((step, i, arr) => (
            <React.Fragment key={i}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                <div style={{
                  width: 24, height: 24, borderRadius: '50%',
                  background: step.s === 'done' ? 'var(--accent-primary)' : step.s === 'active' ? 'var(--bg-surface)' : 'var(--bg-subtle)',
                  border: step.s === 'active' ? '1.5px solid var(--accent-primary)' : 'none',
                  color: step.s === 'done' ? 'white' : step.s === 'active' ? 'var(--accent-primary)' : 'var(--text-muted)',
                  display: 'inline-flex', alignItems: 'center', justifyContent: 'center',
                  fontSize: 11.5, fontWeight: 500,
                }}>{step.s === 'done' ? <I.Check size={13}/> : step.n}</div>
                <span style={{ fontSize: 13, color: step.s === 'pending' ? 'var(--text-muted)' : 'var(--text-primary)', fontWeight: step.s === 'active' ? 500 : 400 }}>{step.l}</span>
              </div>
              {i < arr.length - 1 && <div style={{ flex: 1, height: 1, background: 'var(--border-default)' }}/>}
            </React.Fragment>
          ))}
        </div>

        {/* Topic + sample status */}
        <div className="sg-card" style={{ padding: '14px 18px', marginBottom: 16, display: 'flex', alignItems: 'center', gap: 14 }}>
          <I.Kafka size={20} style={{ color: 'var(--accent-primary)' }}/>
          <div style={{ flex: 1 }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
              <span style={{ fontSize: 14, fontWeight: 500 }}>Broker</span>
              <span className="sg-mono" style={{ fontSize: 13, color: 'var(--text-secondary)' }}>kafka-prod-blr.internal:9092</span>
              <span style={{ color: 'var(--text-muted)' }}>·</span>
              <span style={{ fontSize: 14, fontWeight: 500 }}>Topic</span>
              <span className="sg-mono" style={{ fontSize: 13, color: 'var(--accent-primary)' }}>orders.v2</span>
            </div>
            <div style={{ fontSize: 12, color: 'var(--text-muted)', marginTop: 3 }}>
              3 partitions · earliest offset 1.2T · latest 4.8T · message format: JSON
            </div>
          </div>
          <Pill kind="success" label="Sampled 1,000 messages"/>
        </div>

        <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 16 }}>
          {/* Inferred schema */}
          <div className="sg-card">
            <div className="sg-card-head">
              <h2>Inferred schema</h2>
              <span style={{ marginLeft: 'auto', fontSize: 11.5, color: 'var(--text-muted)' }}>fingerprint <span className="sg-mono">a3f8…d12</span></span>
            </div>
            <table className="sg-table">
              <thead>
                <tr>
                  <th>Field</th>
                  <th style={{ width: 180 }}>Inferred type</th>
                  <th className="sg-td-num" style={{ width: 64 }}>Coverage</th>
                </tr>
              </thead>
              <tbody>
                {[
                  ['order_id',         'String',                              100],
                  ['user_id',          'UInt64',                              100],
                  ['brand_id',         'UInt32',                              100],
                  ['status',           'LowCardinality(String)',              100, '7 distinct'],
                  ['gmv',              'Float64',                             100],
                  ['quantity',         'UInt32',                              100],
                  ['shipping_address', 'Tuple(city String, pin String, …)',   98],
                  ['promo_codes',      'Array(String)',                       42, 'sparse'],
                  ['session_id',       'Nullable(String)',                    87],
                  ['event_time',       'DateTime64(3)',                       100],
                  ['_inserted_at',     'DateTime64(3, \'UTC\')',              100, 'generated'],
                  ['extra_attrs',      'JSON',                                12, 'dynamic keys'],
                ].map(([f, t, cov, note], i) => (
                  <tr key={i}>
                    <td><span className="sg-mono" style={{ fontSize: 12.5 }}>{f}</span></td>
                    <td>
                      <span className="sg-mono" style={{ fontSize: 12, color: 'var(--status-info)' }}>{t}</span>
                      {note && <div style={{ fontSize: 11, color: 'var(--text-muted)', marginTop: 1 }}>{note}</div>}
                    </td>
                    <td className="sg-td-num sg-tnum" style={{ fontSize: 12, color: cov < 90 ? 'var(--status-warning)' : 'var(--text-secondary)' }}>{cov}%</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          {/* Generated DDL preview */}
          <div className="sg-card">
            <div className="sg-card-head">
              <h2>Generated stack</h2>
              <Pill kind="info" label="3 statements"/>
              <span style={{ marginLeft: 'auto', fontSize: 11.5, color: 'var(--text-muted)' }}>read-only preview</span>
            </div>
            <div style={{ padding: 12, maxHeight: 520, overflow: 'auto' }}>
              <CodeBlock lang="sql" code={`-- 1/3 Kafka engine table (consumes the topic)
CREATE TABLE healthkart_prod.kafka_orders_v2_in
(
  raw String
)
ENGINE = Kafka
SETTINGS
  kafka_broker_list   = 'kafka-prod-blr.internal:9092',
  kafka_topic_list    = 'orders.v2',
  kafka_group_name    = 'sangam_orders_v2',
  kafka_format        = 'JSONAsString',
  kafka_num_consumers = 3,
  kafka_handle_error_mode = 'stream';

-- 2/3 Target MergeTree table
CREATE TABLE healthkart_prod.bronze_orders
(
  order_id         String,
  user_id          UInt64,
  brand_id         UInt32,
  status           LowCardinality(String),
  gmv              Float64,
  quantity         UInt32,
  shipping_address Tuple(city String, pin String),
  promo_codes      Array(String),
  session_id       Nullable(String),
  event_time       DateTime64(3),
  _inserted_at     DateTime64(3, 'UTC') DEFAULT now64()
)
ENGINE = MergeTree
PARTITION BY toYYYYMM(event_time)
ORDER BY (event_time, brand_id, order_id)
TTL event_time + INTERVAL 2 YEAR DELETE;

-- 3/3 Materialized view bridging Kafka → target
CREATE MATERIALIZED VIEW healthkart_prod.mv_orders_v2_ingest
TO healthkart_prod.bronze_orders AS
SELECT
  JSONExtractString(raw, 'order_id')          AS order_id,
  JSONExtractUInt(raw, 'user_id')             AS user_id,
  JSONExtractUInt(raw, 'brand_id')            AS brand_id,
  JSONExtractString(raw, 'status')            AS status,
  JSONExtractFloat(raw, 'gmv')                AS gmv,
  JSONExtractUInt(raw, 'quantity')            AS quantity,
  -- … and so on …
FROM healthkart_prod.kafka_orders_v2_in;`}/>
            </div>
          </div>
        </div>

        <div style={{ marginTop: 16, padding: '12px 16px', background: 'var(--status-info-bg)', borderRadius: 8, display: 'flex', gap: 12, alignItems: 'flex-start' }}>
          <I.Info size={18} style={{ color: 'var(--status-info)', flexShrink: 0, marginTop: 1 }}/>
          <div style={{ fontSize: 13, color: 'var(--text-primary)', lineHeight: 1.55 }}>
            Sangam will sample this topic again every <strong>5 minutes</strong>. If the schema changes, safe drifts (new nullable field, type widening, LowCardinality candidates) auto-apply with an audit entry. Narrowing types, dropped columns, and PRIMARY KEY changes queue for your approval.
          </div>
        </div>

        <div style={{ display: 'flex', marginTop: 16, gap: 8 }}>
          <Btn variant="secondary"><I.ChevronRight size={12} style={{ transform: 'rotate(180deg)' }}/>Back</Btn>
          <Btn variant="ghost">Cancel</Btn>
          <div style={{ marginLeft: 'auto' }}><Btn variant="primary">Continue to target<I.ChevronRight size={12}/></Btn></div>
        </div>
      </main>
    </div>
  </div>
);

// ─────────────────────────────────────────────────────────────────
// ALERTING RULES (Phase 3)
// ─────────────────────────────────────────────────────────────────
const AlertingRules = () => {
  const rules = [
    { sev: 'critical', t: 'MV lag above 10 minutes',           on: 'mv_silver_orders_daily, mv_session_aggregates, +28', ch: ['slack', 'pagerduty'], state: 'firing', firedAgo: '12m ago' },
    { sev: 'critical', t: 'Workflow failed 3 consecutive runs', on: 'all workflows',                    ch: ['slack'],     state: 'healthy' },
    { sev: 'warning',  t: 'Parts count above 300 per partition', on: 'pageviews, bronze_orders, +5',     ch: ['slack'],     state: 'firing', firedAgo: '2h ago' },
    { sev: 'warning',  t: 'Schema drift requires approval',     on: 'all pipelines',                    ch: ['slack', 'email'], state: 'healthy' },
    { sev: 'warning',  t: 'Memory >80% for 5 minutes',           on: 'cluster: prod-blr',                ch: ['pagerduty'],  state: 'healthy' },
    { sev: 'info',     t: 'New optimizer finding (critical only)', on: 'all clusters',                   ch: ['slack'],      state: 'healthy' },
  ];
  const sevIcon = { critical: I.Error, warning: I.Warning, info: I.Info };
  const sevColor = { critical: 'var(--status-danger)', warning: 'var(--status-warning)', info: 'var(--status-info)' };
  return (
    <div className="sg-frame">
      <Topbar/>
      <div className="sg-body">
        <Sidebar active="alerts" items={[
          ...NAV_PHASE1_PLUS,
          { id: 'alerts', label: 'Alerts & rules', icon: I.Bell, badge: '2', _new: true },
        ]}/>
        <main className="sg-main">
          <PageHead
            title="Alerts & rules"
            desc="Rules that watch system state and notify your team. Channels: Slack, email, PagerDuty, generic webhook."
            actions={<>
              <Btn icon={I.External}>Notification channels</Btn>
              <Btn variant="primary" icon={I.Plus}>New rule</Btn>
            </>}
          />
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4, 1fr)', gap: 12, marginBottom: 20 }}>
            {[
              { k: 'Active rules', v: '17', sub: 'across 4 clusters' },
              { k: 'Firing now',   v: '2',  sub: '1 critical, 1 warning', warn: true },
              { k: 'Fired 24h',    v: '14', sub: '12 resolved · 2 acknowledged' },
              { k: 'MTTA',         v: '4m', sub: 'last 7 days' },
            ].map((m, i) => (
              <div key={i} className="sg-card" style={{ padding: 14 }}>
                <div style={{ fontSize: 11.5, color: 'var(--text-muted)', textTransform: 'uppercase', letterSpacing: '.04em' }}>{m.k}</div>
                <div className="sg-mono sg-tnum" style={{ fontSize: 24, fontWeight: 500, marginTop: 4, color: m.warn ? 'var(--status-warning)' : 'var(--text-primary)' }}>{m.v}</div>
                <div style={{ fontSize: 12, color: 'var(--text-muted)', marginTop: 2 }}>{m.sub}</div>
              </div>
            ))}
          </div>
          <div className="sg-card" style={{ overflow: 'hidden' }}>
            <table className="sg-table">
              <thead>
                <tr>
                  <th style={{ width: 40 }}></th>
                  <th>Rule</th>
                  <th style={{ width: 280 }}>Target</th>
                  <th style={{ width: 220 }}>Channels</th>
                  <th style={{ width: 160 }}>State</th>
                  <th style={{ width: 40 }}></th>
                </tr>
              </thead>
              <tbody>
                {rules.map((r, i) => {
                  const Sev = sevIcon[r.sev];
                  return (
                    <tr key={i}>
                      <td><Sev size={16} style={{ color: sevColor[r.sev] }}/></td>
                      <td><span style={{ fontSize: 13.5 }}>{r.t}</span></td>
                      <td><span className="sg-mono" style={{ fontSize: 12, color: 'var(--text-secondary)' }}>{r.on}</span></td>
                      <td>
                        <div style={{ display: 'flex', gap: 4 }}>
                          {r.ch.map(c => (
                            <span key={c} className="sg-pill sg-pill-neutral" style={{ fontSize: 11 }}>
                              {c === 'slack' ? '#' : c === 'pagerduty' ? '⚡' : c === 'email' ? '✉' : '⌘'} {c}
                            </span>
                          ))}
                        </div>
                      </td>
                      <td>
                        {r.state === 'firing' ?
                          <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                            <Pill kind="danger" label="Firing" pulse/>
                            <span style={{ fontSize: 11.5, color: 'var(--text-muted)' }}>{r.firedAgo}</span>
                          </div> :
                          <Pill kind="success" label="Healthy"/>
                        }
                      </td>
                      <td><Btn size="sm" variant="ghost" icon={I.Dots}></Btn></td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        </main>
      </div>
    </div>
  );
};

window.EX = { CmdK, EmptyWorkflows, NewKafkaPipeline, AlertingRules };
