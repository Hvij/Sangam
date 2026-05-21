// screens-p1c.jsx — Workflows list, Queries (slow + EXPLAIN), Settings (ClickHouse connection), New MV wizard

const I = window.SgI;
const { Topbar, Sidebar, PageHead, Pill, Btn, Sparkline, Motif, KV, Tabs, CodeBlock, NAV_PHASE1 } = window;

// ─────────────────────────────────────────────────────────────────
// WORKFLOWS LIST
// ─────────────────────────────────────────────────────────────────
const WFS = [
  { n: 'refresh_silver_orders',     sched: 'every 2h',        last: 'success', lastAgo: '12m ago', sr: [1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,0,1,1,1,1,1,1,1,1,1,1,1,1,1,1], next: 'in 1h 48m' },
  { n: 'daily_revenue_rollup',      sched: 'daily 02:00 IST', last: 'success', lastAgo: '12h ago', sr: [1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1], next: 'tomorrow 02:00' },
  { n: 'cohort_retention_rebuild',  sched: 'weekly Sun 04:00',last: 'success', lastAgo: '2d ago',  sr: [1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1], next: 'Sun 04:00' },
  { n: 'cleanup_old_partitions',    sched: 'paused',          last: 'success', lastAgo: '3d ago',  sr: [1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1], next: '—', paused: true },
  { n: 'pageview_funnel_hourly',    sched: 'every 1h',        last: 'success', lastAgo: '8m ago',  sr: [1,1,1,1,0,1,1,1,1,1,1,0,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1], next: 'in 52m' },
  { n: 'inventory_snapshot',        sched: 'every 30m',       last: 'failed',  lastAgo: '4m ago',  sr: [1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,0], next: 'in 26m', warn: true },
  { n: 'shopify_sync_aggregate',    sched: 'every 4h',        last: 'success', lastAgo: '2h ago',  sr: [1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1], next: 'in 1h 58m' },
  { n: 'churn_features_daily',      sched: 'daily 03:00 UTC', last: 'success', lastAgo: '11h ago', sr: [1,1,1,1,1,1,1,1,1,0,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1,1], next: 'in 16h 32m' },
];

const WorkflowsList = () => (
  <div className="sg-frame">
    <Topbar/>
    <div className="sg-body">
      <Sidebar active="workflows"/>
      <main className="sg-main">
        <PageHead
          title="Workflows"
          desc="SQL pipelines defined as YAML DAGs. Scheduled, retried, observed."
          actions={<>
            <Btn icon={I.External}>Templates</Btn>
            <Btn variant="primary" icon={I.Plus}>New workflow</Btn>
          </>}
        />
        <div style={{ display: 'flex', gap: 8, marginBottom: 16, alignItems: 'center' }}>
          <div className="sg-search"><I.Search/><input className="sg-input" placeholder="Search workflows…"/></div>
          <div className="sg-chip">Last run <span className="sg-chip-val">any</span><I.ChevronDown size={11}/></div>
          <div className="sg-chip">Schedule <span className="sg-chip-val">any</span><I.ChevronDown size={11}/></div>
          <div style={{ marginLeft: 'auto', display: 'flex', gap: 16, fontSize: 12.5, color: 'var(--text-secondary)' }}>
            <span><strong style={{ color: 'var(--status-success)' }}>11</strong> active</span>
            <span><strong style={{ color: 'var(--status-warning)' }}>1</strong> paused</span>
            <span><strong style={{ color: 'var(--status-danger)' }}>0</strong> failing</span>
          </div>
        </div>
        <div className="sg-card" style={{ overflow: 'hidden' }}>
          <table className="sg-table">
            <thead>
              <tr>
                <th>Name</th>
                <th style={{ width: 170 }}>Schedule</th>
                <th style={{ width: 180 }}>Last run</th>
                <th style={{ width: 200 }}>Success rate (last 30)</th>
                <th style={{ width: 140 }}>Next run</th>
                <th style={{ width: 40 }}></th>
              </tr>
            </thead>
            <tbody>
              {WFS.map((w, i) => {
                const success = w.sr.filter(x => x).length;
                const rate = Math.round(success / w.sr.length * 100);
                return (
                  <tr key={i}>
                    <td>
                      <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                        <I.GitBranch size={14} style={{ color: 'var(--text-muted)' }}/>
                        <span className="sg-mono" style={{ color: 'var(--accent-primary)', fontSize: 13 }}>{w.n}</span>
                      </div>
                    </td>
                    <td>
                      <div style={{ display: 'flex', alignItems: 'center', gap: 6, fontSize: 12.5 }}>
                        {w.paused ? <I.Pause size={13} style={{ color: 'var(--status-warning)' }}/> : <I.Clock size={13} style={{ color: 'var(--text-muted)' }}/>}
                        <span style={{ color: w.paused ? 'var(--status-warning)' : 'var(--text-secondary)' }}>{w.sched}</span>
                      </div>
                    </td>
                    <td>
                      <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                        <Pill kind={w.last === 'success' ? 'success' : 'danger'} label={w.last === 'success' ? 'Succeeded' : 'Failed'}/>
                        <span style={{ fontSize: 12, color: 'var(--text-muted)' }}>{w.lastAgo}</span>
                      </div>
                    </td>
                    <td>
                      <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
                        <div style={{ display: 'flex', gap: 1.5 }}>
                          {w.sr.map((s, k) => <div key={k} style={{ width: 4, height: 14, background: s ? 'var(--status-success)' : 'var(--status-danger)', opacity: s ? 0.85 : 1, borderRadius: 1 }}/>)}
                        </div>
                        <span className="sg-mono sg-tnum" style={{ fontSize: 12, color: rate === 100 ? 'var(--status-success)' : rate < 95 ? 'var(--status-danger)' : 'var(--text-primary)' }}>{rate}%</span>
                      </div>
                    </td>
                    <td><span style={{ fontSize: 12.5, color: 'var(--text-muted)' }}>{w.next}</span></td>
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

// ─────────────────────────────────────────────────────────────────
// QUERIES — Slow queries page
// ─────────────────────────────────────────────────────────────────
const SLOWQ = [
  { sample: "SELECT toDate(event_time) AS day, brand_id, count() FROM healthkart_prod.bronze_orders WHERE event_time >= ? GROUP BY day, brand_id…", hash: '0x4f8e21…', exec: 1842, avg: 4_212, p95: 8_408, mem: '14.2 GB', fails: 0 },
  { sample: "INSERT INTO healthkart_prod.silver_orders_daily SELECT toDate(event_time) AS day, brand_id, countState(*), countIfState(status='shipped')…", hash: '0xc0d31a…', exec: 412, avg: 2_184, p95: 4_822, mem: '8.4 GB', fails: 2 },
  { sample: "SELECT count(DISTINCT user_id) FROM healthkart_prod.sessions_raw WHERE _inserted_at >= now() - INTERVAL 7 DAY", hash: '0xa11b42…', exec: 88, avg: 12_847, p95: 22_412, mem: '32.1 GB', fails: 4 },
  { sample: "ALTER TABLE healthkart_prod.bronze_orders MODIFY COLUMN session_id String", hash: '0xfe04…', exec: 1, avg: 482_400, p95: 482_400, mem: '2.1 GB', fails: 0 },
  { sample: "SELECT * FROM analytics.fct_funnel_steps WHERE conversion_rate > 0.5 ORDER BY ts DESC LIMIT 100", hash: '0x8721…', exec: 2_412, avg: 1_842, p95: 3_104, mem: '4.2 GB', fails: 12 },
  { sample: "EXPLAIN SELECT day, brand_id, finalizeAggregation(orders_state) FROM healthkart_prod.silver_orders_daily", hash: '0xb002…', exec: 8, avg: 412, p95: 802, mem: '128 MB', fails: 0 },
  { sample: "SELECT page_url, count() FROM healthkart_prod.pageviews WHERE event_time >= now() - INTERVAL 1 HOUR GROUP BY page_url ORDER BY count() DESC", hash: '0x7321…', exec: 412, avg: 8_242, p95: 18_004, mem: '24.8 GB', fails: 8 },
];

const QueriesPage = () => (
  <div className="sg-frame">
    <Topbar/>
    <div className="sg-body">
      <Sidebar active="queries"/>
      <main className="sg-main">
        <PageHead
          title="Queries"
          desc="Slow queries from system.query_log and an EXPLAIN runner."
          actions={<>
            <Btn variant="primary" icon={I.Terminal}>EXPLAIN runner</Btn>
          </>}
        />
        <Tabs tabs={[
          { id: 'slow', label: 'Slow queries', count: 47 },
          { id: 'explain', label: 'EXPLAIN runner' },
          { id: 'hist', label: 'Query history' },
        ]} active="slow"/>
        <div style={{ display: 'flex', gap: 8, marginBottom: 16, alignItems: 'center' }}>
          <div className="sg-chip active">Last <span className="sg-chip-val">24h</span><I.ChevronDown size={11}/></div>
          <div className="sg-chip">Min duration <span className="sg-chip-val">1s</span><I.ChevronDown size={11}/></div>
          <div className="sg-chip">User <span className="sg-chip-val">all</span><I.ChevronDown size={11}/></div>
          <div className="sg-chip">Has exception <span className="sg-chip-val">any</span><I.ChevronDown size={11}/></div>
          <div style={{ marginLeft: 'auto', fontSize: 12.5, color: 'var(--text-muted)' }}>Grouped by normalized hash · 47 distinct queries</div>
        </div>
        <div className="sg-card" style={{ overflow: 'hidden' }}>
          <table className="sg-table">
            <thead>
              <tr>
                <th>Query sample</th>
                <th className="sg-td-num" style={{ width: 80 }}>Execs</th>
                <th className="sg-td-num" style={{ width: 90 }}>Avg ms</th>
                <th className="sg-td-num" style={{ width: 90 }}>P95 ms</th>
                <th className="sg-td-num" style={{ width: 100 }}>Peak mem</th>
                <th className="sg-td-num" style={{ width: 70 }}>Fails</th>
                <th style={{ width: 40 }}></th>
              </tr>
            </thead>
            <tbody>
              {SLOWQ.map((q, i) => (
                <tr key={i}>
                  <td>
                    <div className="sg-mono" style={{ fontSize: 12.5, color: 'var(--text-primary)', whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis', maxWidth: 540 }}>{q.sample}</div>
                    <div className="sg-mono" style={{ fontSize: 11, color: 'var(--text-muted)', marginTop: 2 }}>{q.hash}</div>
                  </td>
                  <td className="sg-td-num sg-tnum">{q.exec.toLocaleString()}</td>
                  <td className="sg-td-num sg-tnum" style={{ color: q.avg > 5000 ? 'var(--status-warning)' : 'var(--text-primary)' }}>{q.avg.toLocaleString()}</td>
                  <td className="sg-td-num sg-tnum" style={{ color: q.p95 > 10000 ? 'var(--status-danger)' : q.p95 > 5000 ? 'var(--status-warning)' : 'var(--text-primary)' }}>{q.p95.toLocaleString()}</td>
                  <td className="sg-td-num sg-tnum sg-mono" style={{ fontSize: 12.5 }}>{q.mem}</td>
                  <td className="sg-td-num sg-tnum" style={{ color: q.fails > 0 ? 'var(--status-danger)' : 'var(--text-muted)' }}>{q.fails}</td>
                  <td><Btn size="sm" variant="ghost" icon={I.ChevronRight}></Btn></td>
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
// SETTINGS — ClickHouse connection
// ─────────────────────────────────────────────────────────────────
const SettingsPage = () => (
  <div className="sg-frame">
    <Topbar/>
    <div className="sg-body">
      <nav className="sg-sidebar">
        <div className="sg-sidebar-section">general</div>
        <div className="sg-nav-item active"><I.Connection size={17}/>ClickHouse</div>
        <div className="sg-nav-item"><I.User size={17}/>Users <span className="sg-nav-badge">4</span></div>
        <div className="sg-nav-item"><I.Lock size={17}/>API tokens</div>
        <div className="sg-nav-item"><I.Shield size={17}/>Security</div>
        <div className="sg-nav-divider"></div>
        <div className="sg-sidebar-section">your account</div>
        <div className="sg-nav-item"><I.User size={17}/>Profile</div>
        <div className="sg-nav-item"><I.Bell size={17}/>Notifications</div>
        <div style={{ marginTop: 'auto' }}>
          <div className="sg-nav-item"><I.ArrowRight size={17}/>Back to Sangam</div>
        </div>
      </nav>
      <main className="sg-main">
        <PageHead
          title="ClickHouse connection"
          desc={<>Sangam connects to one standalone ClickHouse in Phase 1. Multi-cluster support arrives in Phase 4.</>}
        />
        <div style={{ maxWidth: 720 }}>
          <div className="sg-card" style={{ marginBottom: 16, padding: 16, background: 'var(--status-success-bg)', borderColor: 'var(--status-success)' }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
              <I.Check size={18} style={{ color: 'var(--status-success)' }}/>
              <div style={{ flex: 1 }}>
                <div style={{ fontSize: 13.5, fontWeight: 500, color: 'var(--status-success)' }}>Connected to ClickHouse 25.3.2.39</div>
                <div style={{ fontSize: 12.5, color: 'var(--text-secondary)', marginTop: 2 }}>
                  Last verified 14s ago · 2 connection pools healthy · 127 user tables visible
                </div>
              </div>
              <Btn size="sm" icon={I.Refresh}>Test again</Btn>
            </div>
          </div>

          <div className="sg-card">
            <div className="sg-card-head"><h2>Connection details</h2><span style={{ marginLeft: 'auto', fontSize: 12, color: 'var(--text-muted)' }}>cluster: default</span></div>
            <div style={{ padding: 20, display: 'grid', gridTemplateColumns: '2fr 1fr', gap: 16 }}>
              <div>
                <label style={{ fontSize: 12.5, color: 'var(--text-secondary)', display: 'block', marginBottom: 6 }}>Host</label>
                <input className="sg-input sg-mono" defaultValue="ch-1.internal.healthkart.com"/>
              </div>
              <div>
                <label style={{ fontSize: 12.5, color: 'var(--text-secondary)', display: 'block', marginBottom: 6 }}>Port</label>
                <input className="sg-input sg-mono" defaultValue="9000"/>
              </div>
              <div>
                <label style={{ fontSize: 12.5, color: 'var(--text-secondary)', display: 'block', marginBottom: 6 }}>Default database</label>
                <input className="sg-input sg-mono" defaultValue="healthkart_prod"/>
              </div>
              <div>
                <label style={{ fontSize: 12.5, color: 'var(--text-secondary)', display: 'block', marginBottom: 6 }}>Protocol</label>
                <div style={{ display: 'flex', gap: 8 }}>
                  <span className="sg-chip active">Native (9000)</span>
                  <span className="sg-chip">HTTPS (8443)</span>
                </div>
              </div>
              <div>
                <label style={{ fontSize: 12.5, color: 'var(--text-secondary)', display: 'block', marginBottom: 6 }}>Username</label>
                <input className="sg-input sg-mono" defaultValue="sangam_svc"/>
              </div>
              <div>
                <label style={{ fontSize: 12.5, color: 'var(--text-secondary)', display: 'block', marginBottom: 6 }}>Password</label>
                <div style={{ position: 'relative' }}>
                  <input className="sg-input sg-mono" type="password" defaultValue="••••••••••••••••"/>
                  <I.Eye size={14} style={{ position: 'absolute', right: 10, top: '50%', transform: 'translateY(-50%)', color: 'var(--text-muted)' }}/>
                </div>
                <div style={{ fontSize: 11.5, color: 'var(--text-muted)', marginTop: 4 }}>Encrypted at rest with AES-256-GCM</div>
              </div>
              <div style={{ gridColumn: '1 / -1' }}>
                <label style={{ fontSize: 13, color: 'var(--text-secondary)', display: 'flex', alignItems: 'center', gap: 8 }}>
                  <input type="checkbox" defaultChecked/> Verify TLS certificate (recommended)
                </label>
              </div>
              <div style={{ gridColumn: '1 / -1' }}>
                <div style={{ fontSize: 12.5, color: 'var(--text-secondary)', marginBottom: 8, display: 'flex', alignItems: 'center', gap: 6, cursor: 'pointer' }}>
                  <I.ChevronRight size={12}/>Advanced settings
                </div>
              </div>
              <div style={{ gridColumn: '1 / -1', display: 'flex', gap: 8, marginTop: 8 }}>
                <Btn icon={I.Connection}>Test connection</Btn>
                <Btn variant="primary">Save changes</Btn>
                <span style={{ marginLeft: 'auto', fontSize: 12, color: 'var(--text-muted)', display: 'flex', alignItems: 'center' }}>
                  <I.Lock size={11} style={{ marginRight: 4 }}/>Admin only — saving resets all open pools
                </span>
              </div>
            </div>
          </div>
        </div>
      </main>
    </div>
  </div>
);

// ─────────────────────────────────────────────────────────────────
// NEW MV — 3-step wizard
// ─────────────────────────────────────────────────────────────────
const NewMVWizard = () => (
  <div className="sg-frame">
    <Topbar/>
    <div className="sg-body">
      <Sidebar active="mvs"/>
      <main className="sg-main">
        <div style={{ display: 'flex', alignItems: 'center', gap: 8, fontSize: 12.5, color: 'var(--text-muted)', marginBottom: 8 }}>
          <span style={{ cursor: 'pointer' }}>Materialized views</span>
          <I.ChevronRight size={11}/>
          <span style={{ color: 'var(--text-primary)' }}>New materialized view</span>
        </div>
        <PageHead title="New materialized view"
          desc="Define the source, the transformation, and the target. Sangam generates valid ClickHouse DDL."
        />
        {/* Stepper */}
        <div style={{ display: 'flex', alignItems: 'center', gap: 16, marginBottom: 24, padding: '0 4px' }}>
          {[
            { n: 1, l: 'Source', s: 'done' },
            { n: 2, l: 'Transform', s: 'active' },
            { n: 3, l: 'Target', s: 'pending' },
            { n: 4, l: 'Review', s: 'pending' },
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

        <div style={{ display: 'grid', gridTemplateColumns: '1fr 360px', gap: 16 }}>
          <div className="sg-card">
            <div className="sg-card-head">
              <h2>Transform</h2>
              <span className="sg-mono" style={{ fontSize: 12, color: 'var(--text-muted)' }}>SELECT</span>
              <Pill kind="success" label="Parsed · 0 syntax errors" dot={false}/>
            </div>
            <div style={{ padding: 12 }}>
              <CodeBlock lang="sql" lineNos code={`SELECT
  toDate(event_time)                              AS day,
  brand_id,
  countState(*)                                   AS orders,
  countIfState(status = 'shipped')                AS shipped,
  sumState(gmv)                                   AS gmv,
  uniqExactState(user_id)                         AS unique_users
FROM healthkart_prod.bronze_orders
WHERE event_time >= today() - INTERVAL 90 DAY
GROUP BY day, brand_id`}/>
            </div>
            <div style={{ padding: '0 16px 16px', display: 'flex', gap: 8 }}>
              <Btn variant="ghost" size="sm" icon={I.Sparkles}>Format</Btn>
              <Btn variant="ghost" size="sm" icon={I.Check}>Validate</Btn>
              <Btn variant="ghost" size="sm">⌘+Enter to validate</Btn>
            </div>
          </div>

          <div className="sg-stack-md">
            <div className="sg-card">
              <div className="sg-card-head"><h2>Inferred output schema</h2><span style={{ marginLeft: 'auto', fontSize: 11.5, color: 'var(--text-muted)' }}>preview · LIMIT 0</span></div>
              <table className="sg-table">
                <thead><tr><th>Column</th><th>Type</th></tr></thead>
                <tbody>
                  {[
                    ['day',          'Date'],
                    ['brand_id',     'UInt32'],
                    ['orders',       'AggregateFunction(count)'],
                    ['shipped',      'AggregateFunction(countIf, UInt8)'],
                    ['gmv',          'AggregateFunction(sum, Float64)'],
                    ['unique_users', 'AggregateFunction(uniqExact, UInt64)'],
                  ].map(([c, t], i) => (
                    <tr key={i}>
                      <td><span className="sg-mono" style={{ fontSize: 12.5 }}>{c}</span></td>
                      <td><span className="sg-mono" style={{ fontSize: 12, color: 'var(--status-info)' }}>{t}</span></td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
            <div className="sg-card" style={{ padding: 14, background: 'var(--status-info-bg)', borderColor: 'var(--status-info-bg)' }}>
              <div style={{ display: 'flex', gap: 10 }}>
                <I.Info size={16} style={{ color: 'var(--status-info)', flexShrink: 0, marginTop: 2 }}/>
                <div style={{ fontSize: 12.5, color: 'var(--text-primary)' }}>
                  Sangam detected aggregate functions in the SELECT. The recommended target engine is <strong className="sg-mono">AggregatingMergeTree</strong>. You can change this in Step 3.
                </div>
              </div>
            </div>
          </div>
        </div>

        <div style={{ display: 'flex', marginTop: 16, gap: 8 }}>
          <Btn variant="secondary"><I.ChevronRight size={12} style={{ transform: 'rotate(180deg)' }}/>Back to source</Btn>
          <Btn variant="ghost">Cancel</Btn>
          <div style={{ marginLeft: 'auto' }}><Btn variant="primary">Continue to target<I.ChevronRight size={12}/></Btn></div>
        </div>
      </main>
    </div>
  </div>
);

window.P1C = { WorkflowsList, QueriesPage, SettingsPage, NewMVWizard };
