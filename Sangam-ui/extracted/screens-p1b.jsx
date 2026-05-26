// screens-p1b.jsx — More Phase 1: MV detail, Optimizer, Audit, Queries, Login, Settings, Workflows list, MV list

const I = window.SgI;
const { Topbar, Sidebar, PageHead, Pill, Btn, Sparkline, Motif, KV, Tabs, CodeBlock,
  DagNode, DagEdge, ArrowDef, NAV_PHASE1 } = window;

// ─────────────────────────────────────────────────────────────────
// MV LIST
// ─────────────────────────────────────────────────────────────────
const MVS = [
  { n: 'mv_silver_orders_daily', tgt: 'silver_orders_daily',     eng: 'AggregatingMergeTree', s: 'success', lagSec: 42,   lag: '42s',   rows: 1_823_445 },
  { n: 'mv_silver_users_daily',  tgt: 'silver_users_daily',      eng: 'SummingMergeTree',     s: 'success', lagSec: 28,   lag: '28s',   rows: 945_120 },
  { n: 'mv_funnel_steps',        tgt: 'mv_funnel_target',        eng: 'AggregatingMergeTree', s: 'warning', lagSec: 412,  lag: '6m 52s', rows: 1_204_882 },
  { n: 'mv_session_aggregates',  tgt: 'session_aggregates',      eng: 'AggregatingMergeTree', s: 'success', lagSec: 12,   lag: '12s',   rows: 8_492_104 },
  { n: 'mv_pageview_rollup_1m',  tgt: 'pageview_rollup_1m',      eng: 'SummingMergeTree',     s: 'success', lagSec: 4,    lag: '4s',    rows: 412_005_882 },
  { n: 'mv_pageview_rollup_1h',  tgt: 'pageview_rollup_1h',      eng: 'SummingMergeTree',     s: 'success', lagSec: 18,   lag: '18s',   rows: 6_891_402 },
  { n: 'mv_revenue_by_brand_d',  tgt: 'gold_revenue_by_brand',   eng: 'AggregatingMergeTree', s: 'danger',  lagSec: 1820, lag: '30m+',  rows: 124_500 },
  { n: 'mv_cohort_retention',    tgt: 'cohort_retention_daily',  eng: 'AggregatingMergeTree', s: 'neutral', lagSec: null, lag: 'no source data', rows: 0 },
];

const MVList = () => (
  <div className="sg-frame">
    <Topbar/>
    <div className="sg-body">
      <Sidebar active="mvs"/>
      <main className="sg-main">
        <PageHead
          title="Materialized views"
          desc="Registry of MVs in your ClickHouse with health and lag tracking."
          actions={<>
            <Btn icon={I.Refresh}>Resync registry</Btn>
            <Btn variant="primary" icon={I.Plus}>New MV</Btn>
          </>}
        />
        <div style={{ display: 'flex', gap: 8, marginBottom: 16, alignItems: 'center' }}>
          <div className="sg-search"><I.Search/><input className="sg-input" placeholder="Search by MV or target table…"/></div>
          <div className="sg-chip">Health <span className="sg-chip-val">all</span><I.ChevronDown size={11}/></div>
          <div className="sg-chip">Database <span className="sg-chip-val">healthkart_prod</span><I.X size={11}/></div>
          <div style={{ marginLeft: 'auto', display: 'flex', gap: 12, fontSize: 12.5, color: 'var(--text-secondary)' }}>
            <span><strong style={{ color: 'var(--status-success)' }}>30</strong> healthy</span>
            <span><strong style={{ color: 'var(--status-warning)' }}>3</strong> lagging</span>
            <span><strong style={{ color: 'var(--status-danger)' }}>1</strong> failing</span>
          </div>
        </div>
        <div className="sg-card" style={{ overflow: 'hidden' }}>
          <table className="sg-table">
            <thead>
              <tr>
                <th>Name</th>
                <th>Target table</th>
                <th>Engine</th>
                <th>Status</th>
                <th style={{ width: 200 }}>Lag</th>
                <th className="sg-td-num" style={{ width: 140 }}>Rows</th>
                <th style={{ width: 40 }}></th>
              </tr>
            </thead>
            <tbody>
              {MVS.map((r, i) => (
                <tr key={i}>
                  <td><span className="sg-mono" style={{ color: 'var(--accent-primary)', fontSize: 13 }}>{r.n}</span></td>
                  <td><span className="sg-mono" style={{ color: 'var(--text-secondary)', fontSize: 12.5 }}>{r.tgt}</span></td>
                  <td><span style={{ fontSize: 12.5, color: 'var(--text-secondary)' }}>{r.eng}</span></td>
                  <td><Pill kind={r.s} label={r.s === 'success' ? 'Healthy' : r.s === 'warning' ? 'Lagging' : r.s === 'danger' ? 'Failing' : 'Unknown'}/></td>
                  <td>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
                      <span className="sg-mono sg-tnum" style={{ fontSize: 12, color: r.s === 'danger' ? 'var(--status-danger)' : r.s === 'warning' ? 'var(--status-warning)' : 'var(--text-secondary)' }}>{r.lag}</span>
                      {r.lagSec != null && <Sparkline values={Array.from({length: 24}, (_,k) => r.lagSec * (0.7 + Math.sin((i*7+k)/3) * 0.3))} width={80} height={16} color={r.s === 'danger' ? 'var(--status-danger)' : r.s === 'warning' ? 'var(--status-warning)' : 'var(--accent-primary)'}/>}
                    </div>
                  </td>
                  <td className="sg-td-num sg-tnum">{r.rows ? r.rows.toLocaleString() : '—'}</td>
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
// MV DETAIL — Overview tab with dependency graph
// ─────────────────────────────────────────────────────────────────
const MVDetail = () => {
  // dep graph: source tables -> this MV -> dependent MVs
  return (
    <div className="sg-frame">
      <Topbar/>
      <div className="sg-body">
        <Sidebar active="mvs"/>
        <main className="sg-main">
          <PageHead
            title={<span className="sg-mono" style={{ fontSize: 22, fontWeight: 500 }}>mv_silver_orders_daily</span>}
            desc={<><span className="sg-mono">healthkart_prod.silver_orders_daily</span> · AggregatingMergeTree · incremental</>}
            actions={<>
              <Btn icon={I.Run}>Backfill</Btn>
              <Btn icon={I.Dots}></Btn>
            </>}
          />
          <Tabs tabs={[
            { id: 'ov', label: 'Overview' },
            { id: 'sql', label: 'SQL' },
            { id: 'lag', label: 'Lag history' },
            { id: 'bf', label: 'Backfill', count: 4 },
          ]} active="ov"/>

          <div style={{ display: 'grid', gridTemplateColumns: '1fr 320px', gap: 16 }}>
            <div className="sg-stack-md">
              {/* Health card */}
              <div className="sg-card">
                <div className="sg-card-head">
                  <h2>Health</h2>
                  <Pill kind="success" label="Healthy"/>
                  <span style={{ marginLeft: 'auto', fontSize: 12, color: 'var(--text-muted)' }}>last checked 18s ago</span>
                </div>
                <div style={{ padding: 16, display: 'grid', gridTemplateColumns: 'repeat(4, 1fr)', gap: 16 }}>
                  <div>
                    <div style={{ fontSize: 11.5, color: 'var(--text-muted)', textTransform: 'uppercase', letterSpacing: '.04em' }}>Lag</div>
                    <div className="sg-mono sg-tnum" style={{ fontSize: 22, fontWeight: 500, marginTop: 4 }}>42<span style={{ fontSize: 14, color: 'var(--text-secondary)' }}>s</span></div>
                    <Sparkline values={Array.from({length: 24}, (_,k) => 40 + Math.sin(k/2) * 8)} width={180} height={32}/>
                  </div>
                  <div>
                    <div style={{ fontSize: 11.5, color: 'var(--text-muted)', textTransform: 'uppercase', letterSpacing: '.04em' }}>Source latest</div>
                    <div className="sg-mono" style={{ fontSize: 14, marginTop: 4 }}>14:30:12<span style={{ color: 'var(--text-secondary)' }}> UTC</span></div>
                    <div style={{ fontSize: 12, color: 'var(--text-muted)', marginTop: 6 }}>bronze_orders._inserted_at</div>
                  </div>
                  <div>
                    <div style={{ fontSize: 11.5, color: 'var(--text-muted)', textTransform: 'uppercase', letterSpacing: '.04em' }}>Target latest</div>
                    <div className="sg-mono" style={{ fontSize: 14, marginTop: 4 }}>14:29:30<span style={{ color: 'var(--text-secondary)' }}> UTC</span></div>
                    <div style={{ fontSize: 12, color: 'var(--text-muted)', marginTop: 6 }}>silver_orders_daily.day</div>
                  </div>
                  <div>
                    <div style={{ fontSize: 11.5, color: 'var(--text-muted)', textTransform: 'uppercase', letterSpacing: '.04em' }}>Rows in target</div>
                    <div className="sg-mono sg-tnum" style={{ fontSize: 22, fontWeight: 500, marginTop: 4 }}>1,823,445</div>
                    <div style={{ fontSize: 12, color: 'var(--text-muted)', marginTop: 6 }}>412 MB on disk</div>
                  </div>
                </div>
              </div>

              {/* Dependency graph */}
              <div className="sg-card">
                <div className="sg-card-head">
                  <h2>Dependency graph</h2>
                  <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>2 source tables · 2 dependent MVs</span>
                </div>
                <div style={{ padding: 16, height: 240, background:
                  'radial-gradient(circle at 1px 1px, var(--border-default) 1px, transparent 1.2px) 0 0 / 16px 16px' }}>
                  <svg viewBox="0 0 800 200" width="100%" height="100%">
                    <ArrowDef/>
                    {/* sources */}
                    <DagEdge from={[160, 40]} to={[300, 100]}/>
                    <DagEdge from={[160, 130]} to={[300, 100]}/>
                    {/* this -> deps */}
                    <DagEdge from={[500, 100]} to={[640, 40]}/>
                    <DagEdge from={[500, 100]} to={[640, 130]}/>
                    <DagNode x={20}  y={10}  w={140} h={50} title="bronze_orders"        sub="source table" status="pending"/>
                    <DagNode x={20}  y={100} w={140} h={50} title="bronze_order_items"   sub="source table" status="pending"/>
                    <DagNode x={300} y={70}  w={200} h={62} title="mv_silver_orders_daily" sub="this MV · 1.8M rows" status="accent" accent badge="HEALTHY"/>
                    <DagNode x={640} y={10}  w={140} h={50} title="mv_gold_revenue"      sub="dependent MV" status="pending"/>
                    <DagNode x={640} y={100} w={140} h={50} title="mv_cohort_retention"  sub="dependent MV" status="pending"/>
                  </svg>
                </div>
              </div>

              {/* SQL preview */}
              <div className="sg-card">
                <div className="sg-card-head">
                  <h2>SELECT statement</h2>
                  <span style={{ fontSize: 12, color: 'var(--text-muted)', marginLeft: 'auto' }}>parsed dependencies: bronze_orders, bronze_order_items</span>
                </div>
                <div style={{ padding: 12 }}>
                  <CodeBlock lang="sql" code={`SELECT
  toDate(event_time)                              AS day,
  brand_id,
  countState(*)                                   AS orders,
  countIfState(status = 'shipped')                AS shipped,
  sumState(gmv)                                   AS gmv,
  uniqExactState(user_id)                         AS unique_users
FROM healthkart_prod.bronze_orders
LEFT JOIN healthkart_prod.bronze_order_items USING (order_id)
WHERE event_time >= today() - INTERVAL 90 DAY
GROUP BY day, brand_id`}/>
                </div>
              </div>
            </div>

            {/* Sidebar */}
            <aside className="sg-stack-md">
              <div className="sg-card" style={{ padding: 16 }}>
                <h2 style={{ margin: '0 0 12px', fontSize: 13, fontWeight: 500 }}>Engine</h2>
                <KV items={[
                  { k: 'Type',         v: 'Incremental', mono: false },
                  { k: 'Engine',       v: 'AggregatingMergeTree', mono: true },
                  { k: 'ORDER BY',     v: '(day, brand_id)', mono: true },
                  { k: 'PARTITION BY', v: 'toYYYYMM(day)', mono: true },
                  { k: 'PRIMARY KEY',  v: '(day, brand_id)', mono: true },
                  { k: 'TTL',          v: 'day + INTERVAL 2 YEAR DELETE', mono: true },
                ]}/>
              </div>
              <div className="sg-card" style={{ padding: 16 }}>
                <h2 style={{ margin: '0 0 12px', fontSize: 13, fontWeight: 500 }}>Discovery</h2>
                <KV items={[
                  { k: 'Discovered',   v: '14 days ago' },
                  { k: 'Last sync',    v: '18 seconds ago' },
                  { k: 'Created by',   v: 'sangam' },
                  { k: 'CH version',   v: '25.3.2.39', mono: true },
                ]}/>
              </div>
            </aside>
          </div>
        </main>
      </div>
    </div>
  );
};

// ─────────────────────────────────────────────────────────────────
// OPTIMIZER — findings list
// ─────────────────────────────────────────────────────────────────
const OPT_FINDINGS = [
  { sev: 'critical', check: 'too_many_parts',        tbl: 'healthkart_prod.pageviews',      col: '—',         det: '2h ago',  desc: 'Partition 2026-05-18 has 412 active parts (threshold: 300). This will slow down SELECTs and increase merge load.' },
  { sev: 'warning', check: 'nullable_with_zero_nulls', tbl: 'healthkart_prod.bronze_orders', col: 'session_id', det: '6h ago', desc: 'Column session_id is Nullable(String) but has had 0 nulls in the last 412M rows. Making it non-nullable saves ~3.2 GB.' },
  { sev: 'warning', check: 'lowcardinality_candidate', tbl: 'healthkart_prod.bronze_orders', col: 'status',     det: '6h ago', desc: 'String column status has 7 distinct values across 412M rows. LowCardinality(String) is recommended.' },
  { sev: 'warning', check: 'missing_t64_codec',        tbl: 'healthkart_prod.bronze_orders', col: 'order_id',   det: '6h ago', desc: 'Int64 column order_id has narrow range (max−min < 2^16). T64 codec will compress better than default.' },
  { sev: 'info', check: 'missing_delta_codec',         tbl: 'healthkart_prod.sessions_raw',  col: '_inserted_at', det: '6h ago', desc: 'DateTime column is monotonic. Delta + ZSTD codec recommended.' },
  { sev: 'info', check: 'missing_gorilla_codec',       tbl: 'analytics.fct_funnel_steps',    col: 'conversion_rate', det: '6h ago', desc: 'Float64 column has low variance (stddev/avg < 0.1). Gorilla codec will improve compression.' },
  { sev: 'info', check: 'lowcardinality_candidate',    tbl: 'staging.shopify_orders_raw',    col: 'country',    det: '6h ago', desc: 'String column country has 87 distinct values across 9.8M rows.' },
  { sev: 'critical', check: 'missing_ttl',             tbl: 'healthkart_prod.pageviews',     col: '—',         det: '2h ago',  desc: 'Table has DateTime column event_time and >1B rows, but no TTL. Recommend TTL event_time + INTERVAL 90 DAY DELETE.' },
];

const sevIcon = { critical: I.Error, warning: I.Warning, info: I.Info };
const sevColor = { critical: 'var(--status-danger)', warning: 'var(--status-warning)', info: 'var(--status-info)' };

const OptimizerPage = () => (
  <div className="sg-frame">
    <Topbar/>
    <div className="sg-body">
      <Sidebar active="optimizer"/>
      <main className="sg-main">
        <PageHead
          title="Optimizer"
          desc="Suggestions to improve table layout, compression, and query performance."
          actions={<>
            <Btn icon={I.Refresh}>Run scan now</Btn>
            <Btn variant="primary" icon={I.Check}>Apply 4 safe</Btn>
          </>}
        />
        <div style={{ display: 'flex', gap: 8, marginBottom: 16, alignItems: 'center' }}>
          <span className="sg-chip active"><span className="sg-pill-dot" style={{ background: 'var(--accent-primary)' }}></span>All <span className="sg-chip-val">8</span></span>
          <span className="sg-chip"><I.Error size={12} style={{ color: 'var(--status-danger)' }}/>Critical <span className="sg-chip-val">2</span></span>
          <span className="sg-chip"><I.Warning size={12} style={{ color: 'var(--status-warning)' }}/>Warning <span className="sg-chip-val">3</span></span>
          <span className="sg-chip"><I.Info size={12} style={{ color: 'var(--status-info)' }}/>Info <span className="sg-chip-val">3</span></span>
          <span style={{ width: 1, height: 16, background: 'var(--border-default)', margin: '0 4px' }}></span>
          <span className="sg-chip">Status <span className="sg-chip-val">Open</span><I.ChevronDown size={11}/></span>
          <span style={{ marginLeft: 'auto', fontSize: 12.5, color: 'var(--text-muted)' }}>
            Last scan <span style={{ color: 'var(--text-secondary)' }}>2 hours ago</span> · scanned 127 tables · next scan in 3h 58m
          </span>
        </div>
        <div className="sg-card" style={{ overflow: 'hidden' }}>
          {OPT_FINDINGS.map((f, i) => {
            const Sev = sevIcon[f.sev];
            const expanded = i === 1;
            return (
              <div key={i} style={{ borderBottom: i < OPT_FINDINGS.length-1 ? '1px solid var(--border-default)' : 'none' }}>
                <div style={{ padding: '12px 16px', display: 'flex', alignItems: 'flex-start', gap: 14, background: expanded ? 'var(--bg-base)' : 'transparent' }}>
                  <Sev size={16} style={{ color: sevColor[f.sev], marginTop: 2, flexShrink: 0 }}/>
                  <div style={{ flex: 1, minWidth: 0 }}>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 12, flexWrap: 'wrap' }}>
                      <span className="sg-mono" style={{ fontSize: 13, fontWeight: 500 }}>{f.check}</span>
                      <span style={{ fontSize: 12.5, color: 'var(--text-secondary)' }}>on <span className="sg-mono">{f.tbl}</span>{f.col !== '—' && <>· <span className="sg-mono">{f.col}</span></>}</span>
                      <span style={{ fontSize: 11.5, color: 'var(--text-muted)', marginLeft: 'auto' }}>detected {f.det}</span>
                      <Btn size="sm" variant="ghost"><I.ChevronDown size={12} style={{ transform: expanded ? 'rotate(180deg)' : '' }}/></Btn>
                    </div>
                    {!expanded && <div style={{ fontSize: 12.5, color: 'var(--text-secondary)', marginTop: 4, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>{f.desc}</div>}
                  </div>
                </div>
                {expanded && (
                  <div style={{ padding: '0 16px 16px 46px', background: 'var(--bg-base)' }}>
                    <p style={{ fontSize: 13, color: 'var(--text-secondary)', marginTop: 0, marginBottom: 12 }}>{f.desc}</p>
                    <div style={{ marginBottom: 12 }}>
                      <div style={{ fontSize: 11.5, color: 'var(--text-muted)', textTransform: 'uppercase', letterSpacing: '.04em', marginBottom: 6 }}>Suggested ALTER</div>
                      <CodeBlock lang="sql" code={`ALTER TABLE healthkart_prod.bronze_orders
  MODIFY COLUMN session_id String;
-- Estimated mutation duration: ~8 minutes
-- Disk savings: ~3.2 GB (5.4% of table)`}/>
                    </div>
                    <div style={{ display: 'flex', gap: 8 }}>
                      <Btn variant="primary" icon={I.Check}>Apply ALTER</Btn>
                      <Btn icon={I.X}>Dismiss…</Btn>
                      <Btn variant="ghost" icon={I.External}>Open table</Btn>
                      <div style={{ marginLeft: 'auto', display: 'flex', alignItems: 'center', gap: 8, fontSize: 12, color: 'var(--text-muted)' }}>
                        <I.Lock size={12}/>Admin only
                      </div>
                    </div>
                  </div>
                )}
              </div>
            );
          })}
        </div>
      </main>
    </div>
  </div>
);

// ─────────────────────────────────────────────────────────────────
// LOGIN
// ─────────────────────────────────────────────────────────────────
const Login = () => (
  <div className="sg-frame" style={{ background: 'var(--bg-base)', justifyContent: 'space-between' }}>
    <div style={{ padding: '40px 60px 0' }}><Motif width={220} /></div>
    <div style={{ display: 'flex', justifyContent: 'center', flex: 1, alignItems: 'center' }}>
      <div className="sg-card" style={{ width: 400, padding: 32, borderRadius: 12 }}>
        <div style={{ marginBottom: 24, display: 'flex', alignItems: 'center', gap: 12 }}>
          <span className="sg-wordmark" style={{ fontSize: 24 }}>Sangam</span>
        </div>
        <h1 style={{ fontSize: 18, fontWeight: 500, margin: '0 0 4px' }}>Sign in</h1>
        <p style={{ fontSize: 13, color: 'var(--text-secondary)', margin: '0 0 24px' }}>ClickHouse control plane for your team.</p>
        <div className="sg-stack-md">
          <div>
            <label style={{ fontSize: 12.5, color: 'var(--text-secondary)', display: 'block', marginBottom: 6 }}>Email</label>
            <input className="sg-input" defaultValue="harsh@healthkart.com"/>
          </div>
          <div>
            <label style={{ fontSize: 12.5, color: 'var(--text-secondary)', display: 'block', marginBottom: 6, display: 'flex', justifyContent: 'space-between' }}>
              <span>Password</span>
              <a style={{ color: 'var(--accent-primary)', fontSize: 12.5, textDecoration: 'none' }}>Forgot?</a>
            </label>
            <div style={{ position: 'relative' }}>
              <input className="sg-input" type="password" defaultValue="••••••••••••"/>
              <I.Eye size={14} style={{ position: 'absolute', right: 10, top: '50%', transform: 'translateY(-50%)', color: 'var(--text-muted)' }}/>
            </div>
          </div>
          <label style={{ fontSize: 13, color: 'var(--text-secondary)', display: 'flex', alignItems: 'center', gap: 8 }}>
            <input type="checkbox" defaultChecked/> Remember me on this device
          </label>
          <Btn variant="primary" style={{ width: '100%', justifyContent: 'center', padding: '10px' }}>Sign in</Btn>
          <p style={{ fontSize: 12.5, color: 'var(--text-muted)', textAlign: 'center', margin: 0 }}>
            Don't have an account? <span style={{ color: 'var(--text-secondary)' }}>Ask your admin.</span>
          </p>
        </div>
      </div>
    </div>
    <div style={{ padding: '0 60px 40px' }}><Motif width={220}/></div>
  </div>
);

// ─────────────────────────────────────────────────────────────────
// AUDIT LOG
// ─────────────────────────────────────────────────────────────────
const AUDIT = [
  { at: '14:32:18', who: 'Harsh V',  act: 'workflow.run',      res: 'refresh_silver_orders',     reqId: '01HMXY7K8N…', icon: I.Run, color: 'info' },
  { at: '14:28:02', who: 'Harsh V',  act: 'optimizer.apply',   res: 'bronze_orders.session_id',  reqId: '01HMXY3K1P…', icon: I.Wand, color: 'warning' },
  { at: '14:24:50', who: 'sangam',   act: 'mv.sync',           res: '34 MVs synced (1 new)',     reqId: '—', icon: I.Refresh, color: 'neutral' },
  { at: '14:18:14', who: 'Priya N',  act: 'workflow.create',   res: 'daily_revenue_rollup',      reqId: '01HMXX42N9…', icon: I.Plus, color: 'success' },
  { at: '14:14:08', who: 'Priya N',  act: 'mv.create',         res: 'mv_cohort_retention',       reqId: '01HMXX1J42…', icon: I.Plus, color: 'success' },
  { at: '13:42:11', who: 'Arjun K',  act: 'cluster.test',      res: 'default',                   reqId: '01HMXW8L00…', icon: I.Connection, color: 'neutral' },
  { at: '12:00:00', who: 'sangam',   act: 'optimizer.scan',    res: '8 new findings · 2 critical', reqId: '—',         icon: I.Wand, color: 'warning' },
  { at: '11:58:30', who: 'Harsh V',  act: 'workflow.pause',    res: 'cleanup_old_partitions',    reqId: '01HMXV3P8M…', icon: I.Pause, color: 'warning' },
  { at: '11:30:14', who: 'Arjun K',  act: 'user.role.change',  res: 'priya@healthkart.com → engineer', reqId: '01HMXTKM2D…', icon: I.Shield, color: 'info' },
  { at: '11:02:18', who: 'system',   act: 'auth.login.fail',   res: 'unknown@external.com',      reqId: '01HMXT0J42…', icon: I.Lock, color: 'danger' },
];

const AuditPage = () => (
  <div className="sg-frame">
    <Topbar/>
    <div className="sg-body">
      <Sidebar active="audit"/>
      <main className="sg-main">
        <PageHead
          title="Audit log"
          desc="Every state-changing action by users, API tokens, and Sangam itself."
          actions={<>
            <Btn icon={I.External}>Export CSV</Btn>
          </>}
        />
        <div style={{ display: 'flex', gap: 8, marginBottom: 16, alignItems: 'center' }}>
          <div className="sg-search"><I.Search/><input className="sg-input" placeholder="Filter…"/></div>
          <div className="sg-chip">Actor <span className="sg-chip-val">all</span><I.ChevronDown size={11}/></div>
          <div className="sg-chip">Action <span className="sg-chip-val">all</span><I.ChevronDown size={11}/></div>
          <div className="sg-chip">Resource <span className="sg-chip-val">all</span><I.ChevronDown size={11}/></div>
          <div className="sg-chip"><I.Calendar size={11}/>Today<I.ChevronDown size={11}/></div>
          <div style={{ marginLeft: 'auto', fontSize: 12.5, color: 'var(--text-muted)' }}>2,184 events today · retained 90 days</div>
        </div>
        <div className="sg-card" style={{ overflow: 'hidden' }}>
          <table className="sg-table">
            <thead>
              <tr>
                <th style={{ width: 90 }}>Time</th>
                <th style={{ width: 130 }}>Actor</th>
                <th style={{ width: 180 }}>Action</th>
                <th>Resource</th>
                <th style={{ width: 140 }}>Request ID</th>
                <th style={{ width: 40 }}></th>
              </tr>
            </thead>
            <tbody>
              {AUDIT.map((e, i) => {
                const Ic = e.icon;
                return (
                  <tr key={i}>
                    <td><span className="sg-mono" style={{ fontSize: 12, color: 'var(--text-muted)' }}>{e.at}</span></td>
                    <td>
                      <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                        {e.who === 'sangam' || e.who === 'system' ?
                          <div style={{ width: 22, height: 22, borderRadius: '50%', background: 'var(--bg-subtle)', display: 'inline-flex', alignItems: 'center', justifyContent: 'center', color: 'var(--text-muted)' }}><I.Bolt size={12}/></div> :
                          <div className="sg-avatar" style={{ width: 22, height: 22, fontSize: 10 }}>{e.who.split(' ').map(s => s[0]).join('')}</div>
                        }
                        <span style={{ fontSize: 13 }}>{e.who}</span>
                      </div>
                    </td>
                    <td>
                      <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                        <Ic size={14} style={{ color: `var(--status-${e.color})` }}/>
                        <span className="sg-mono" style={{ fontSize: 12.5 }}>{e.act}</span>
                      </div>
                    </td>
                    <td><span className="sg-mono" style={{ fontSize: 12.5, color: 'var(--accent-primary)' }}>{e.res}</span></td>
                    <td><span className="sg-mono" style={{ fontSize: 12, color: 'var(--text-muted)' }}>{e.reqId}</span></td>
                    <td><Btn size="sm" variant="ghost" icon={I.ChevronRight}></Btn></td>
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

window.P1B = { MVList, MVDetail, OptimizerPage, Login, AuditPage };
