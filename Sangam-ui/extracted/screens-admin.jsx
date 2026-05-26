// screens-admin.jsx — Admin section: overview, ClickHouse credentials (refined),
// Users & access (RBAC matrix), Sources (Kafka brokers + S3 buckets).
//
// References Sangam CLAUDE.md and docs/architecture.md §5 (env-based admin),
// §3 (state DB credentials encrypted with AES-256-GCM), and docs/phase-1.md.

const I = window.SgI;
const { Topbar, Sidebar, PageHead, Pill, Btn, Sparkline, Motif, KV, Tabs, CodeBlock,
  NAV_PHASE1_PLUS } = window;

// Admin sidebar used across all admin screens
const AdminSidebar = ({ active }) => (
  <nav className="sg-sidebar">
    <div className="sg-sidebar-section">administration</div>
    <div className={`sg-nav-item ${active === 'overview' ? 'active' : ''}`}>
      <I.Shield size={17}/><span>Overview</span>
    </div>
    <div className={`sg-nav-item ${active === 'clickhouse' ? 'active' : ''}`}>
      <I.Database size={17}/><span>ClickHouse</span>
      <span className="sg-nav-badge">1</span>
    </div>
    <div className={`sg-nav-item ${active === 'sources' ? 'active' : ''}`}>
      <I.Link size={17}/><span>Sources</span>
      <span className="sg-nav-badge">5</span>
    </div>
    <div className={`sg-nav-item ${active === 'users' ? 'active' : ''}`}>
      <I.Users size={17}/><span>Users &amp; access</span>
      <span className="sg-nav-badge">7</span>
    </div>
    <div className={`sg-nav-item ${active === 'tokens' ? 'active' : ''}`}>
      <I.Key size={17}/><span>API tokens</span>
    </div>
    <div className={`sg-nav-item ${active === 'security' ? 'active' : ''}`}>
      <I.Lock size={17}/><span>Security</span>
    </div>
    <div className="sg-nav-divider"></div>
    <div className="sg-sidebar-section">system</div>
    <div className={`sg-nav-item ${active === 'audit' ? 'active' : ''}`}>
      <I.History size={17}/><span>Audit log</span>
    </div>
    <div className={`sg-nav-item ${active === 'env' ? 'active' : ''}`}>
      <I.Server size={17}/><span>Environment</span>
    </div>
    <div style={{ marginTop: 'auto', paddingTop: 8 }}>
      <div className="sg-nav-item">
        <I.ArrowRight size={17}/><span>Back to Sangam</span>
      </div>
    </div>
  </nav>
);

// ──────────────────────────────────────────────────────────────────
// ADMIN OVERVIEW — system status, stack versions, recent admin activity
// ──────────────────────────────────────────────────────────────────
const AdminOverview = () => {
  const services = [
    { n: 'Sangam backend', sub: 'sangam-api · sangam-api-7d4f8b · 5d 12h uptime', s: 'ok', v: 'v0.4.2',           ic: I.Server,    rt: '0.4 GB / 2 GB' },
    { n: 'Postgres',       sub: 'state DB · 16 connections in pool',                s: 'ok', v: '18.1',             ic: I.Postgres,  rt: '142 MB · 47 tables' },
    { n: 'ClickHouse',     sub: 'ch-1.internal.healthkart.com · target cluster',    s: 'ok', v: '25.3.2.39',        ic: I.Database,  rt: '127 tables · 34 MVs' },
    { n: 'River job queue','sub': 'River 0.18 · 14 workers · 0 dead jobs',           s: 'ok', v: '0.18.1',           ic: I.Cycle,     rt: '8 active · 0 retrying' },
  ];
  const env = [
    ['SANGAM_DB_URL',          'postgres://sangam:•••••@postgres:5432/sangam',     'set'],
    ['SANGAM_ENCRYPTION_KEY',  '32-byte key loaded · fingerprint a3f8…d12',         'set'],
    ['SANGAM_ADMIN_EMAIL',     'admin@healthkart.com',                              'set'],
    ['SANGAM_ADMIN_PASSWORD',  '••••••••••••••• · changed via .env 18d ago',         'set'],
    ['SANGAM_SESSION_SECRET',  'loaded',                                            'set'],
    ['SANGAM_OTLP_ENDPOINT',   'not set — telemetry off',                           'unset'],
    ['LINEAGE_EXTERNAL_URL',   'not set',                                           'unset'],
  ];
  return (
    <div className="sg-frame">
      <Topbar/>
      <div className="sg-body">
        <AdminSidebar active="overview"/>
        <main className="sg-main">
          <PageHead
            title="Administration"
            desc="System status, credentials, team access. Most settings here require admin role."
            actions={<>
              <Btn icon={I.External}>Open ops runbook</Btn>
              <Btn icon={I.Refresh}>Re-check health</Btn>
            </>}
          />

          {/* Identity banner — important for env-admin model */}
          <div className="sg-card" style={{ padding: '14px 18px', marginBottom: 20, background: 'var(--status-info-bg)', borderColor: 'var(--status-info-bg)', display: 'flex', alignItems: 'center', gap: 14 }}>
            <div style={{ width: 36, height: 36, borderRadius: 8, background: 'var(--bg-surface)', display: 'inline-flex', alignItems: 'center', justifyContent: 'center', color: 'var(--status-info)' }}>
              <I.Shield size={18}/>
            </div>
            <div style={{ flex: 1 }}>
              <div style={{ fontSize: 14, fontWeight: 500 }}>You are signed in as the <span className="sg-mono">.env</span>-controlled bootstrap admin.</div>
              <div style={{ fontSize: 12.5, color: 'var(--text-secondary)', marginTop: 3 }}>
                <span className="sg-mono">admin@healthkart.com</span> · this identity lives only in <span className="sg-mono">.env</span> — it cannot be deleted, renamed, or disabled from the UI. To rotate the password, edit <span className="sg-mono">SANGAM_ADMIN_PASSWORD</span> and restart the backend.
              </div>
            </div>
            <Btn variant="secondary" icon={I.Server}>How to rotate</Btn>
          </div>

          {/* Service grid */}
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(2, 1fr)', gap: 12, marginBottom: 24 }}>
            {services.map((s, i) => {
              const Ic = s.ic;
              return (
                <div key={i} className="sg-card" style={{ padding: '14px 16px', display: 'flex', alignItems: 'center', gap: 12 }}>
                  <div style={{ width: 36, height: 36, borderRadius: 8, background: 'var(--bg-subtle)', display: 'inline-flex', alignItems: 'center', justifyContent: 'center', color: 'var(--accent-primary)' }}>
                    <Ic size={18}/>
                  </div>
                  <div style={{ flex: 1, minWidth: 0 }}>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                      <span style={{ fontSize: 14, fontWeight: 500 }}>{s.n}</span>
                      <span className="sg-mono" style={{ fontSize: 11.5, color: 'var(--text-muted)' }}>{s.v}</span>
                    </div>
                    <div style={{ fontSize: 12, color: 'var(--text-muted)', marginTop: 2, whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis' }}>{s.sub}</div>
                  </div>
                  <div style={{ textAlign: 'right', minWidth: 130 }}>
                    <Pill kind="success" label="Healthy" pulse/>
                    <div className="sg-mono" style={{ fontSize: 11.5, color: 'var(--text-muted)', marginTop: 4 }}>{s.rt}</div>
                  </div>
                </div>
              );
            })}
          </div>

          {/* Build info — locked stack */}
          <div className="sg-card" style={{ marginBottom: 24 }}>
            <div className="sg-card-head">
              <h2>Build &amp; stack</h2>
              <span style={{ marginLeft: 'auto', fontSize: 11.5, color: 'var(--text-muted)' }}>locked per docs/architecture.md §3</span>
            </div>
            <div style={{ padding: 18, display: 'grid', gridTemplateColumns: 'repeat(4, 1fr)', gap: 18 }}>
              {[
                { ic: I.Go,       k: 'Backend',   v: 'Go 1.26.0',        sub: 'chi v5 · River 0.18 · sqlc 1.27' },
                { ic: I.Postgres, k: 'State DB',  v: 'Postgres 18.1',    sub: 'pgx v5 · migrate v4 · 12 migrations' },
                { ic: I.ReactLogo, k: 'Frontend',  v: 'React 19.0',       sub: 'Vite 6 · TS 5.6 · TanStack Query 5' },
                { ic: I.Database, k: 'ClickHouse driver', v: 'go-driver v2.30', sub: 'native (9000) · clickhouse-sql-parser' },
              ].map((b, i) => {
                const Ic = b.ic;
                return (
                  <div key={i} style={{ paddingLeft: i === 0 ? 0 : 16, borderLeft: i === 0 ? 'none' : '1px solid var(--border-default)' }}>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8, color: 'var(--text-muted)', fontSize: 11.5, textTransform: 'uppercase', letterSpacing: '.04em' }}>
                      <Ic size={13}/>{b.k}
                    </div>
                    <div className="sg-mono sg-tnum" style={{ fontSize: 17, fontWeight: 500, marginTop: 6, color: 'var(--text-primary)' }}>{b.v}</div>
                    <div style={{ fontSize: 11.5, color: 'var(--text-muted)', marginTop: 3 }}>{b.sub}</div>
                  </div>
                );
              })}
            </div>
          </div>

          <div style={{ display: 'grid', gridTemplateColumns: '1.4fr 1fr', gap: 16 }}>
            {/* Env vars surface */}
            <div className="sg-card">
              <div className="sg-card-head">
                <h2>Environment</h2>
                <span style={{ marginLeft: 'auto', fontSize: 11.5, color: 'var(--text-muted)' }}>read at boot · last 18d ago</span>
              </div>
              <table className="sg-table">
                <thead><tr><th>Variable</th><th>Value</th><th style={{ width: 80 }}>State</th></tr></thead>
                <tbody>
                  {env.map(([k, v, s], i) => (
                    <tr key={i}>
                      <td><span className="sg-mono" style={{ fontSize: 12 }}>{k}</span></td>
                      <td><span style={{ fontSize: 12.5, color: 'var(--text-secondary)' }}>{v}</span></td>
                      <td>{s === 'set'
                        ? <Pill kind="success" label="set"/>
                        : <Pill kind="neutral" label="unset"/>}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
              <div style={{ padding: '10px 14px', borderTop: '1px solid var(--border-default)', fontSize: 11.5, color: 'var(--text-muted)', display: 'flex', alignItems: 'center', gap: 8 }}>
                <I.Info size={12}/>To change, edit <span className="sg-mono">.env</span> on the host and run <span className="sg-mono">docker compose restart sangam-api</span>.
              </div>
            </div>

            {/* Recent admin activity */}
            <div className="sg-card">
              <div className="sg-card-head"><h2>Recent admin activity</h2><span style={{ marginLeft: 'auto', fontSize: 11.5, color: 'var(--text-muted)' }}>last 24h</span></div>
              <ul style={{ margin: 0, padding: 0, listStyle: 'none' }}>
                {[
                  { ic: I.Database, c: 'var(--accent-primary)', t: 'ClickHouse credentials rotated', sub: 'admin@healthkart.com · 2h ago' },
                  { ic: I.Users,    c: 'var(--status-info)',    t: 'priya@healthkart.com role changed', sub: 'engineer → admin · by admin@ · 6h ago' },
                  { ic: I.Plus,     c: 'var(--status-success)', t: 'New API token issued', sub: 'name: ci-promote · scope: engineer · 1d ago' },
                  { ic: I.Lock,     c: 'var(--status-danger)',  t: 'Failed login attempt', sub: 'unknown@external.com · 1d ago' },
                  { ic: I.Link,     c: 'var(--text-secondary)', t: 'Kafka broker registered', sub: 'kafka-prod-blr:9092 · 3d ago' },
                ].map((a, i) => {
                  const Ic = a.ic;
                  return (
                    <li key={i} style={{ padding: '11px 16px', borderBottom: i < 4 ? '1px solid var(--border-default)' : 'none', display: 'flex', gap: 10, alignItems: 'flex-start' }}>
                      <div style={{ width: 24, height: 24, borderRadius: 6, background: 'var(--bg-subtle)', color: a.c, display: 'inline-flex', alignItems: 'center', justifyContent: 'center', flexShrink: 0 }}>
                        <Ic size={13}/>
                      </div>
                      <div style={{ flex: 1, minWidth: 0 }}>
                        <div style={{ fontSize: 13 }}>{a.t}</div>
                        <div style={{ fontSize: 11.5, color: 'var(--text-muted)', marginTop: 1 }}>{a.sub}</div>
                      </div>
                    </li>
                  );
                })}
              </ul>
            </div>
          </div>
        </main>
      </div>
    </div>
  );
};

// ──────────────────────────────────────────────────────────────────
// CLICKHOUSE CREDENTIALS — refined: rotation flow + history
// ──────────────────────────────────────────────────────────────────
const ClickHouseCredentials = ({ rotating }) => (
  <div className="sg-frame">
    <Topbar/>
    <div className="sg-body">
      <AdminSidebar active="clickhouse"/>
      <main className="sg-main">
        <PageHead
          title="ClickHouse connection"
          desc={<>Sangam connects to one standalone ClickHouse in Phase 1. Credentials are encrypted at rest with <span className="sg-mono">AES-256-GCM</span> using <span className="sg-mono">SANGAM_ENCRYPTION_KEY</span>.</>}
          actions={<>
            <Btn icon={I.External}>View DDL audit</Btn>
            <Btn variant="primary" icon={I.Key}>Rotate password</Btn>
          </>}
        />

        {/* Connected banner */}
        <div className="sg-card" style={{ padding: '14px 18px', marginBottom: 16, background: 'var(--status-success-bg)', borderColor: 'var(--status-success)', display: 'flex', alignItems: 'center', gap: 14 }}>
          <I.Check size={18} style={{ color: 'var(--status-success)' }}/>
          <div style={{ flex: 1 }}>
            <div style={{ fontSize: 14, fontWeight: 500, color: 'var(--status-success)' }}>Connected to ClickHouse 25.3.2.39</div>
            <div style={{ fontSize: 12.5, color: 'var(--text-secondary)', marginTop: 2 }}>
              Last verified <span className="sg-mono">14s ago</span> · 2 connection pools healthy · 127 user tables visible · query_id prefix <span className="sg-mono">sangam:*</span>
            </div>
          </div>
          <Btn size="sm" icon={I.Refresh}>Test again</Btn>
        </div>

        <div style={{ display: 'grid', gridTemplateColumns: '1fr 360px', gap: 16 }}>
          {/* Main form */}
          <div className="sg-card">
            <div className="sg-card-head">
              <h2>Connection details</h2>
              <span style={{ marginLeft: 'auto', fontSize: 11.5, color: 'var(--text-muted)' }}>cluster: <span className="sg-mono">default</span></span>
            </div>
            <div style={{ padding: 20, display: 'grid', gridTemplateColumns: '2fr 1fr', gap: 16 }}>
              <FormField label="Host">
                <input className="sg-input sg-mono" defaultValue="ch-1.internal.healthkart.com"/>
              </FormField>
              <FormField label="Port" hint="Native protocol (9000) by default · 9440 for TLS">
                <input className="sg-input sg-mono" defaultValue="9000"/>
              </FormField>
              <FormField label="Default database" wide>
                <input className="sg-input sg-mono" defaultValue="healthkart_prod"/>
              </FormField>
              <FormField label="Protocol" wide>
                <div style={{ display: 'flex', gap: 8 }}>
                  <span className="sg-chip active">Native (9000)</span>
                  <span className="sg-chip">TLS Native (9440)</span>
                  <span className="sg-chip">HTTPS (8443)</span>
                </div>
              </FormField>
              <FormField label="Username">
                <input className="sg-input sg-mono" defaultValue="sangam_svc"/>
              </FormField>
              <FormField label="Password" hint={<><I.Lock size={10}/> AES-256-GCM encrypted · fingerprint <span className="sg-mono">a3f8…d12</span></>}>
                <div style={{ position: 'relative' }}>
                  <input className="sg-input sg-mono" type="password" defaultValue="••••••••••••••••"/>
                  <I.Eye size={14} style={{ position: 'absolute', right: 10, top: '50%', transform: 'translateY(-50%)', color: 'var(--text-muted)' }}/>
                </div>
              </FormField>
              <div style={{ gridColumn: '1 / -1' }}>
                <label style={{ fontSize: 13, color: 'var(--text-secondary)', display: 'flex', alignItems: 'center', gap: 8 }}>
                  <input type="checkbox" defaultChecked/> Verify TLS certificate (recommended)
                </label>
              </div>

              {/* Pool settings expander */}
              <div style={{ gridColumn: '1 / -1', borderTop: '1px solid var(--border-default)', paddingTop: 16, marginTop: 4 }}>
                <div style={{ fontSize: 12.5, color: 'var(--text-secondary)', marginBottom: 12, display: 'flex', alignItems: 'center', gap: 6 }}>
                  <I.ChevronDown size={12}/>Advanced — pool &amp; timeouts
                </div>
                <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4, 1fr)', gap: 12 }}>
                  {[
                    ['Max open', '20'],
                    ['Max idle', '5'],
                    ['Conn timeout', '5s'],
                    ['Read timeout', '60s'],
                  ].map(([k, v], i) => (
                    <div key={i}>
                      <div style={{ fontSize: 11.5, color: 'var(--text-muted)', marginBottom: 4 }}>{k}</div>
                      <input className="sg-input sg-mono" defaultValue={v}/>
                    </div>
                  ))}
                </div>
              </div>

              <div style={{ gridColumn: '1 / -1', display: 'flex', gap: 8, marginTop: 12, borderTop: '1px solid var(--border-default)', paddingTop: 16 }}>
                <Btn icon={I.Connection}>Test connection</Btn>
                <Btn variant="primary" icon={I.Check}>Save changes</Btn>
                <span style={{ marginLeft: 'auto', fontSize: 12, color: 'var(--text-muted)', display: 'flex', alignItems: 'center', gap: 4 }}>
                  <I.Lock size={11}/>Saving resets all open pools
                </span>
              </div>
            </div>
          </div>

          {/* Side: rotation history + tips */}
          <div className="sg-stack-md">
            <div className="sg-card">
              <div className="sg-card-head"><h2>Rotation history</h2></div>
              <ul style={{ margin: 0, padding: 0, listStyle: 'none' }}>
                {[
                  { ic: I.Key,      t: 'Password rotated',        sub: 'by admin@healthkart.com',  ago: '2h ago',  ok: true },
                  { ic: I.User,     t: 'Username changed',        sub: 'sangam_user → sangam_svc', ago: '14d ago', ok: true },
                  { ic: I.Database, t: 'Host changed',            sub: '… → ch-1.internal',        ago: '42d ago', ok: true },
                  { ic: I.Key,      t: 'Password rotated',        sub: 'by admin@healthkart.com',  ago: '90d ago', ok: true },
                ].map((h, i) => {
                  const Ic = h.ic;
                  return (
                    <li key={i} style={{ padding: '10px 14px', borderBottom: i < 3 ? '1px solid var(--border-default)' : 'none', display: 'flex', gap: 10, alignItems: 'flex-start' }}>
                      <div style={{ width: 22, height: 22, borderRadius: 5, background: 'var(--status-success-bg)', color: 'var(--status-success)', display: 'inline-flex', alignItems: 'center', justifyContent: 'center', flexShrink: 0 }}>
                        <Ic size={11}/>
                      </div>
                      <div style={{ flex: 1, minWidth: 0 }}>
                        <div style={{ fontSize: 12.5 }}>{h.t}</div>
                        <div style={{ fontSize: 11, color: 'var(--text-muted)', marginTop: 1 }}>{h.sub}</div>
                      </div>
                      <div style={{ fontSize: 11, color: 'var(--text-muted)' }}>{h.ago}</div>
                    </li>
                  );
                })}
              </ul>
              <div style={{ padding: '10px 14px', borderTop: '1px solid var(--border-default)', fontSize: 11.5, color: 'var(--text-muted)' }}>
                Old credentials are encrypted and held for 30 days for rollback, then purged.
              </div>
            </div>

            <div className="sg-card" style={{ padding: 14, background: 'color-mix(in oklab, var(--accent-primary) 4%, transparent)' }}>
              <div style={{ display: 'flex', gap: 10 }}>
                <I.Vault size={16} style={{ color: 'var(--accent-primary)', flexShrink: 0, marginTop: 2 }}/>
                <div style={{ fontSize: 12.5, lineHeight: 1.55 }}>
                  <strong>What gets encrypted?</strong> Only the password and any TLS client-cert key. Host, port, database, username are stored in cleartext for audit. Encryption uses <span className="sg-mono">SANGAM_ENCRYPTION_KEY</span> — losing this env value bricks all stored credentials, so back it up.
                </div>
              </div>
            </div>
          </div>
        </div>
      </main>
    </div>

    {/* Rotation modal overlay */}
    {rotating && (
      <div style={{
        position: 'absolute', inset: 0,
        background: 'rgba(26,26,24,0.32)', backdropFilter: 'blur(2px)',
        display: 'flex', justifyContent: 'center', alignItems: 'flex-start', paddingTop: 120,
      }}>
        <div className="sg-card" style={{ width: 520, background: 'var(--bg-surface)', boxShadow: '0 24px 60px rgba(0,0,0,0.18)' }}>
          <div className="sg-card-head" style={{ padding: '16px 20px' }}>
            <I.Key size={18} style={{ color: 'var(--accent-primary)' }}/>
            <h2 style={{ fontSize: 15 }}>Rotate ClickHouse password</h2>
            <Btn size="sm" variant="ghost" icon={I.X} style={{ marginLeft: 'auto' }}></Btn>
          </div>
          <div style={{ padding: 20 }}>
            <div className="sg-stack-md">
              <div>
                <div style={{ fontSize: 12.5, color: 'var(--text-secondary)', marginBottom: 6 }}>Current user</div>
                <div className="sg-mono" style={{ fontSize: 13, padding: '8px 10px', background: 'var(--bg-subtle)', borderRadius: 6 }}>sangam_svc <span style={{ color: 'var(--text-muted)' }}>@</span> ch-1.internal.healthkart.com:9000</div>
              </div>
              <FormField label="New password" hint="Will be sent to ClickHouse via ALTER USER, then encrypted and stored.">
                <div style={{ position: 'relative' }}>
                  <input className="sg-input sg-mono" type="text" defaultValue="●●●●●●●●●●●●●●●●"/>
                  <I.EyeOff size={14} style={{ position: 'absolute', right: 10, top: '50%', transform: 'translateY(-50%)', color: 'var(--text-muted)' }}/>
                </div>
              </FormField>
              <FormField label="Confirm new password">
                <input className="sg-input sg-mono" type="password" defaultValue="••••••••••••••••"/>
              </FormField>

              <div style={{ padding: 12, background: 'var(--status-warning-bg)', borderRadius: 6, display: 'flex', gap: 10 }}>
                <I.Warning size={15} style={{ color: 'var(--status-warning)', flexShrink: 0, marginTop: 1 }}/>
                <div style={{ fontSize: 12.5, color: 'var(--text-primary)', lineHeight: 1.5 }}>
                  Sangam will run <span className="sg-mono">ALTER USER sangam_svc IDENTIFIED BY '…'</span> on ClickHouse, then encrypt and persist the new value. <strong>All open connection pools reset.</strong> In-flight queries may fail with retryable errors.
                </div>
              </div>

              <label style={{ fontSize: 13, color: 'var(--text-secondary)', display: 'flex', alignItems: 'center', gap: 8 }}>
                <input type="checkbox"/> Also update Kafka engine pipelines that consume with this user (3 pipelines affected)
              </label>
            </div>
          </div>
          <div style={{ padding: '14px 20px', borderTop: '1px solid var(--border-default)', display: 'flex', gap: 8, alignItems: 'center' }}>
            <span style={{ fontSize: 11.5, color: 'var(--text-muted)' }}>Audit: this action is logged as <span className="sg-mono">clickhouse.password.rotate</span></span>
            <div style={{ marginLeft: 'auto', display: 'flex', gap: 8 }}>
              <Btn variant="ghost">Cancel</Btn>
              <Btn variant="primary" icon={I.Key}>Rotate password</Btn>
            </div>
          </div>
        </div>
      </div>
    )}
  </div>
);

const FormField = ({ label, hint, children, wide }) => (
  <div style={{ gridColumn: wide ? '1 / -1' : 'auto' }}>
    <label style={{ fontSize: 12.5, color: 'var(--text-secondary)', display: 'block', marginBottom: 6 }}>{label}</label>
    {children}
    {hint && <div style={{ fontSize: 11.5, color: 'var(--text-muted)', marginTop: 5, display: 'flex', alignItems: 'center', gap: 4 }}>{hint}</div>}
  </div>
);

// ──────────────────────────────────────────────────────────────────
// USERS & ACCESS — list + RBAC matrix
// ──────────────────────────────────────────────────────────────────
const USERS = [
  { e: 'admin@healthkart.com',  n: 'Bootstrap admin',       r: 'admin',    src: 'env',     active: true,  last: 'now',         init: 'BA', envAdmin: true },
  { e: 'harsh@healthkart.com',  n: 'Harsh Vijayvargiya',    r: 'admin',    src: 'db',      active: true,  last: '3m ago',      init: 'HV' },
  { e: 'priya@healthkart.com',  n: 'Priya Sharma',          r: 'admin',    src: 'db',      active: true,  last: '2h ago',      init: 'PS' },
  { e: 'arjun@healthkart.com',  n: 'Arjun Krishnan',        r: 'engineer', src: 'db',      active: true,  last: '12m ago',     init: 'AK' },
  { e: 'meera@healthkart.com',  n: 'Meera Iyer',            r: 'engineer', src: 'db',      active: true,  last: '1d ago',      init: 'MI' },
  { e: 'sahil@healthkart.com',  n: 'Sahil Mehta',           r: 'engineer', src: 'db',      active: true,  last: '4d ago',      init: 'SM' },
  { e: 'ananya@healthkart.com', n: 'Ananya Rao',            r: 'viewer',   src: 'db',      active: true,  last: '6h ago',      init: 'AR' },
  { e: 'rohan@healthkart.com',  n: 'Rohan Das',             r: 'viewer',   src: 'db',      active: false, last: '38d ago',     init: 'RD' },
];

const MATRIX_ROWS = [
  { cat: 'Tables',   actions: [
    { a: 'List databases & tables',         admin: true,   eng: true,   view: true  },
    { a: 'View table DDL & metadata',       admin: true,   eng: true,   view: true  },
    { a: 'Run ALTER / DROP',                admin: true,   eng: 'queue', view: false },
  ]},
  { cat: 'MVs / Workflows', actions: [
    { a: 'Create, edit, run workflows',     admin: true,   eng: true,   view: false },
    { a: 'Create / drop MVs',               admin: true,   eng: 'queue', view: false },
    { a: 'Trigger backfill',                admin: true,   eng: true,   view: false },
  ]},
  { cat: 'Pipelines', actions: [
    { a: 'Create Kafka / S3 pipeline',      admin: true,   eng: true,   view: false },
    { a: 'Approve drift requiring narrowing', admin: true, eng: false,  view: false },
    { a: 'View DLQ + retry',                admin: true,   eng: true,   view: true  },
  ]},
  { cat: 'Sources',  actions: [
    { a: 'Add / edit Kafka broker',         admin: true,   eng: false,  view: false },
    { a: 'Add / edit S3 bucket',            admin: true,   eng: false,  view: false },
    { a: 'Rotate ClickHouse credentials',   admin: true,   eng: false,  view: false },
  ]},
  { cat: 'Admin',    actions: [
    { a: 'Manage users & roles',            admin: true,   eng: false,  view: false },
    { a: 'Issue API tokens',                admin: true,   eng: 'self', view: 'self'},
    { a: 'View audit log',                  admin: true,   eng: true,   view: true  },
  ]},
];

const Cell = ({ v }) => {
  if (v === true)  return <I.Check size={14} style={{ color: 'var(--status-success)' }}/>;
  if (v === false) return <I.X size={13} style={{ color: 'var(--text-muted)', opacity: 0.5 }}/>;
  if (v === 'queue') return <span className="sg-pill sg-pill-warning" style={{ fontSize: 10.5 }}>queues for admin</span>;
  if (v === 'self')  return <span className="sg-pill sg-pill-info" style={{ fontSize: 10.5 }}>own only</span>;
  return null;
};

const RolePill = ({ r }) => {
  const map = { admin: 'info', engineer: 'success', viewer: 'neutral' };
  return <Pill kind={map[r]} label={r} dot={false}/>;
};

const UsersAndAccess = ({ adding }) => (
  <div className="sg-frame">
    <Topbar/>
    <div className="sg-body">
      <AdminSidebar active="users"/>
      <main className="sg-main">
        <PageHead
          title="Users &amp; access"
          desc={<>Manage team members and their roles. The <span className="sg-mono">.env</span> admin is the break-glass identity — it can never be modified from this page.</>}
          actions={<>
            <Btn icon={I.External}>Permission matrix</Btn>
            <Btn variant="primary" icon={I.Plus}>Add user</Btn>
          </>}
        />

        {/* Role summary cards */}
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4, 1fr)', gap: 12, marginBottom: 20 }}>
          {[
            { k: 'Total users',  v: '8',  sub: '7 active · 1 inactive' },
            { k: 'Admins',       v: '3',  sub: '1 from .env, 2 in DB', kind: 'info' },
            { k: 'Engineers',    v: '3',  sub: 'can run & queue',       kind: 'success' },
            { k: 'Viewers',      v: '2',  sub: 'read-only',             kind: 'neutral' },
          ].map((m, i) => (
            <div key={i} className="sg-card" style={{ padding: 14 }}>
              <div style={{ fontSize: 11.5, color: 'var(--text-muted)', textTransform: 'uppercase', letterSpacing: '.04em' }}>{m.k}</div>
              <div className="sg-tnum" style={{ fontSize: 26, fontWeight: 500, marginTop: 4 }}>{m.v}</div>
              <div style={{ fontSize: 12, color: 'var(--text-muted)', marginTop: 2 }}>{m.sub}</div>
            </div>
          ))}
        </div>

        {/* USER TABLE */}
        <div className="sg-card" style={{ overflow: 'hidden', marginBottom: 24 }}>
          <div className="sg-card-head">
            <h2>Members</h2>
            <div style={{ marginLeft: 'auto', display: 'flex', gap: 8 }}>
              <div className="sg-search" style={{ width: 240 }}><I.Search/><input className="sg-input" placeholder="Search by name or email…"/></div>
              <div className="sg-chip">Role <span className="sg-chip-val">all</span><I.ChevronDown size={11}/></div>
            </div>
          </div>
          <table className="sg-table">
            <thead>
              <tr>
                <th>User</th>
                <th style={{ width: 110 }}>Role</th>
                <th style={{ width: 110 }}>Source</th>
                <th style={{ width: 130 }}>Last login</th>
                <th style={{ width: 100 }}>Status</th>
                <th style={{ width: 40 }}></th>
              </tr>
            </thead>
            <tbody>
              {USERS.map((u, i) => (
                <tr key={i} style={{ background: u.envAdmin ? 'color-mix(in oklab, var(--status-info) 4%, transparent)' : 'transparent' }}>
                  <td>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
                      <div className="sg-avatar" style={{ background: u.envAdmin ? 'var(--status-info)' : u.r === 'admin' ? 'var(--accent-primary)' : u.r === 'engineer' ? '#7A6B3E' : 'var(--text-muted)' }}>{u.init}</div>
                      <div>
                        <div style={{ fontSize: 13.5, display: 'flex', alignItems: 'center', gap: 6 }}>
                          {u.n}
                          {u.envAdmin && <span className="sg-pill sg-pill-info" style={{ fontSize: 10 }}>.env</span>}
                        </div>
                        <div className="sg-mono" style={{ fontSize: 11.5, color: 'var(--text-muted)' }}>{u.e}</div>
                      </div>
                    </div>
                  </td>
                  <td><RolePill r={u.r}/></td>
                  <td>
                    {u.src === 'env'
                      ? <span style={{ fontSize: 12, color: 'var(--text-muted)', display: 'inline-flex', alignItems: 'center', gap: 4 }}><I.Lock size={11}/>.env</span>
                      : <span style={{ fontSize: 12, color: 'var(--text-secondary)', display: 'inline-flex', alignItems: 'center', gap: 4 }}><I.Postgres size={11}/>postgres</span>
                    }
                  </td>
                  <td><span style={{ fontSize: 12.5, color: 'var(--text-secondary)' }}>{u.last}</span></td>
                  <td>{u.active ? <Pill kind="success" label="Active"/> : <Pill kind="neutral" label="Inactive"/>}</td>
                  <td>{u.envAdmin
                    ? <span style={{ fontSize: 11, color: 'var(--text-muted)' }}>—</span>
                    : <Btn size="sm" variant="ghost" icon={I.Dots}></Btn>}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>

        {/* RBAC MATRIX */}
        <div className="sg-card">
          <div className="sg-card-head">
            <h2>Permission matrix</h2>
            <span style={{ marginLeft: 'auto', fontSize: 11.5, color: 'var(--text-muted)' }}>
              <span className="sg-pill sg-pill-warning" style={{ fontSize: 10, marginRight: 6 }}>queues for admin</span>
              <span className="sg-pill sg-pill-info" style={{ fontSize: 10 }}>own only</span>
            </span>
          </div>
          <table className="sg-table" style={{ tableLayout: 'fixed' }}>
            <thead>
              <tr>
                <th style={{ width: '40%' }}>Action</th>
                <th style={{ textAlign: 'center' }}>
                  <RolePill r="admin"/>
                  <div style={{ fontSize: 10.5, color: 'var(--text-muted)', marginTop: 4, fontWeight: 400 }}>full · env + DB</div>
                </th>
                <th style={{ textAlign: 'center' }}>
                  <RolePill r="engineer"/>
                  <div style={{ fontSize: 10.5, color: 'var(--text-muted)', marginTop: 4, fontWeight: 400 }}>build &amp; propose</div>
                </th>
                <th style={{ textAlign: 'center' }}>
                  <RolePill r="viewer"/>
                  <div style={{ fontSize: 10.5, color: 'var(--text-muted)', marginTop: 4, fontWeight: 400 }}>read-only</div>
                </th>
              </tr>
            </thead>
            <tbody>
              {MATRIX_ROWS.map((grp, gi) => (
                <React.Fragment key={gi}>
                  <tr>
                    <td colSpan={4} style={{ background: 'var(--bg-base)', padding: '7px 12px', fontSize: 11, color: 'var(--text-muted)', textTransform: 'uppercase', letterSpacing: '.04em', fontWeight: 500 }}>
                      {grp.cat}
                    </td>
                  </tr>
                  {grp.actions.map((row, i) => (
                    <tr key={`${gi}-${i}`}>
                      <td style={{ fontSize: 13 }}>{row.a}</td>
                      <td style={{ textAlign: 'center' }}><Cell v={row.admin}/></td>
                      <td style={{ textAlign: 'center' }}><Cell v={row.eng}/></td>
                      <td style={{ textAlign: 'center' }}><Cell v={row.view}/></td>
                    </tr>
                  ))}
                </React.Fragment>
              ))}
            </tbody>
          </table>
          <div style={{ padding: '12px 14px', borderTop: '1px solid var(--border-default)', fontSize: 11.5, color: 'var(--text-muted)', display: 'flex', alignItems: 'center', gap: 8 }}>
            <I.Info size={12}/>Permissions are role-based. Per-resource grants (e.g. team-level workflow scopes) ship in Phase 3.
          </div>
        </div>
      </main>
    </div>

    {/* Add user modal */}
    {adding && (
      <div style={{ position: 'absolute', inset: 0, background: 'rgba(26,26,24,0.32)', backdropFilter: 'blur(2px)', display: 'flex', justifyContent: 'center', alignItems: 'flex-start', paddingTop: 100 }}>
        <div className="sg-card" style={{ width: 480, background: 'var(--bg-surface)', boxShadow: '0 24px 60px rgba(0,0,0,0.18)' }}>
          <div className="sg-card-head" style={{ padding: '16px 20px' }}>
            <I.Plus size={16} style={{ color: 'var(--accent-primary)' }}/>
            <h2 style={{ fontSize: 15 }}>Add user</h2>
            <Btn size="sm" variant="ghost" icon={I.X} style={{ marginLeft: 'auto' }}></Btn>
          </div>
          <div style={{ padding: 20 }}>
            <div className="sg-stack-md">
              <FormField label="Email" wide>
                <input className="sg-input" placeholder="name@healthkart.com" defaultValue="kavya@healthkart.com"/>
              </FormField>
              <FormField label="Full name" wide>
                <input className="sg-input" defaultValue="Kavya Nair"/>
              </FormField>
              <FormField label="Role" wide hint="Engineers can build pipelines and workflows; risky ALTERs queue for admin approval.">
                <div style={{ display: 'flex', gap: 8 }}>
                  {[
                    { r: 'admin',    d: 'Full control · approve risky changes' },
                    { r: 'engineer', d: 'Build, run, propose', sel: true },
                    { r: 'viewer',   d: 'Read-only' },
                  ].map((opt) => (
                    <label key={opt.r} style={{
                      flex: 1, padding: 12, borderRadius: 6, cursor: 'pointer',
                      border: opt.sel ? '1.5px solid var(--accent-primary)' : '1px solid var(--border-default)',
                      background: opt.sel ? 'var(--accent-primary-subtle)' : 'var(--bg-surface)',
                    }}>
                      <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                        <input type="radio" name="role" defaultChecked={opt.sel}/>
                        <span style={{ fontSize: 13, fontWeight: 500, textTransform: 'capitalize' }}>{opt.r}</span>
                      </div>
                      <div style={{ fontSize: 11.5, color: 'var(--text-muted)', marginTop: 4 }}>{opt.d}</div>
                    </label>
                  ))}
                </div>
              </FormField>
              <FormField label="Temporary password" wide hint="User will be required to change on first login.">
                <div style={{ display: 'flex', gap: 8 }}>
                  <input className="sg-input sg-mono" defaultValue="Tx9!kP4nQv2zRm" style={{ flex: 1 }}/>
                  <Btn icon={I.Refresh}>Regenerate</Btn>
                </div>
              </FormField>
              <label style={{ fontSize: 13, color: 'var(--text-secondary)', display: 'flex', alignItems: 'center', gap: 8 }}>
                <input type="checkbox" defaultChecked/> Email the credentials to this user (SMTP must be configured)
              </label>
            </div>
          </div>
          <div style={{ padding: '14px 20px', borderTop: '1px solid var(--border-default)', display: 'flex', gap: 8 }}>
            <Btn variant="ghost">Cancel</Btn>
            <div style={{ marginLeft: 'auto', display: 'flex', gap: 8 }}>
              <Btn icon={I.Plus}>Create &amp; add another</Btn>
              <Btn variant="primary">Create user</Btn>
            </div>
          </div>
        </div>
      </div>
    )}
  </div>
);

// ──────────────────────────────────────────────────────────────────
// SOURCES — Kafka brokers + S3 buckets registry
// ──────────────────────────────────────────────────────────────────
const Sources = () => (
  <div className="sg-frame">
    <Topbar/>
    <div className="sg-body">
      <AdminSidebar active="sources"/>
      <main className="sg-main">
        <PageHead
          title="Sources"
          desc={<>Kafka brokers and S3 buckets registered with Sangam. All credentials stored encrypted (<span className="sg-mono">AES-256-GCM</span>). Adding a source is admin-only; engineers consume them when creating pipelines.</>}
          actions={<>
            <Btn icon={I.Kafka}>Add Kafka broker</Btn>
            <Btn variant="primary" icon={I.S3}>Add S3 bucket</Btn>
          </>}
        />

        {/* KAFKA BROKERS */}
        <div className="sg-card" style={{ marginBottom: 20, overflow: 'hidden' }}>
          <div className="sg-card-head">
            <I.Kafka size={16} style={{ color: 'var(--accent-primary)' }}/>
            <h2>Kafka brokers</h2>
            <span style={{ marginLeft: 'auto', fontSize: 11.5, color: 'var(--text-muted)' }}>2 active · used by 6 pipelines</span>
          </div>
          <table className="sg-table">
            <thead>
              <tr>
                <th>Name</th>
                <th>Bootstrap</th>
                <th style={{ width: 130 }}>Security</th>
                <th style={{ width: 90, textAlign: 'right' }}>Topics</th>
                <th style={{ width: 110 }}>Pipelines</th>
                <th style={{ width: 130 }}>Last verified</th>
                <th style={{ width: 90 }}>Status</th>
                <th style={{ width: 40 }}></th>
              </tr>
            </thead>
            <tbody>
              {[
                { n: 'kafka-prod-blr',  h: 'kafka-prod-blr.internal:9092,kafka-prod-blr-2:9092,kafka-prod-blr-3:9092', sec: 'SASL_SSL · SCRAM-SHA-512', topics: 47, pipelines: 5, last: '14s ago' },
                { n: 'kafka-staging',   h: 'kafka-staging.internal:9092',                                              sec: 'PLAINTEXT',               topics: 18, pipelines: 1, last: '2m ago'  },
                { n: 'redpanda-local',  h: 'redpanda:9092',                                                            sec: 'PLAINTEXT',               topics: 4,  pipelines: 0, last: '3d ago',  warn: true },
              ].map((b, i) => (
                <tr key={i}>
                  <td>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                      <I.Kafka size={14} style={{ color: 'var(--text-muted)' }}/>
                      <span className="sg-mono" style={{ color: 'var(--accent-primary)' }}>{b.n}</span>
                    </div>
                  </td>
                  <td><span className="sg-mono" style={{ fontSize: 12, color: 'var(--text-secondary)' }}>{b.h.length > 50 ? b.h.slice(0, 48) + '…' : b.h}</span></td>
                  <td><span style={{ fontSize: 12, color: 'var(--text-secondary)' }}>{b.sec}</span></td>
                  <td style={{ textAlign: 'right' }}><span className="sg-mono sg-tnum">{b.topics}</span></td>
                  <td><span className="sg-mono sg-tnum">{b.pipelines}</span></td>
                  <td><span style={{ fontSize: 12, color: 'var(--text-secondary)' }}>{b.last}</span></td>
                  <td>{b.warn
                    ? <Pill kind="warning" label="Stale"/>
                    : <Pill kind="success" label="Healthy" pulse/>}</td>
                  <td><Btn size="sm" variant="ghost" icon={I.Dots}></Btn></td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>

        {/* S3 BUCKETS */}
        <div className="sg-card" style={{ overflow: 'hidden' }}>
          <div className="sg-card-head">
            <I.S3 size={16} style={{ color: 'var(--accent-primary)' }}/>
            <h2>S3 buckets</h2>
            <span style={{ marginLeft: 'auto', fontSize: 11.5, color: 'var(--text-muted)' }}>3 active · used by 3 pipelines</span>
          </div>
          <table className="sg-table">
            <thead>
              <tr>
                <th>Name</th>
                <th>Endpoint</th>
                <th style={{ width: 110 }}>Region</th>
                <th style={{ width: 130 }}>Auth</th>
                <th style={{ width: 110 }}>Pipelines</th>
                <th style={{ width: 130 }}>Last listed</th>
                <th style={{ width: 90 }}>Status</th>
                <th style={{ width: 40 }}></th>
              </tr>
            </thead>
            <tbody>
              {[
                { n: 'hk-data',           e: 's3.ap-south-1.amazonaws.com',  r: 'ap-south-1',  auth: 'IAM role',           p: 2, last: '4m ago' },
                { n: 'hk-marketing-raw',  e: 's3.ap-south-1.amazonaws.com',  r: 'ap-south-1',  auth: 'access key',         p: 1, last: '6m ago' },
                { n: 'minio-local',       e: 'minio:9000',                   r: '—',           auth: 'access key',         p: 0, last: '12d ago', warn: true },
              ].map((b, i) => (
                <tr key={i}>
                  <td>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                      <I.Bucket size={14} style={{ color: 'var(--text-muted)' }}/>
                      <span className="sg-mono" style={{ color: 'var(--accent-primary)' }}>{b.n}</span>
                    </div>
                  </td>
                  <td><span className="sg-mono" style={{ fontSize: 12, color: 'var(--text-secondary)' }}>{b.e}</span></td>
                  <td><span style={{ fontSize: 12.5 }}>{b.r}</span></td>
                  <td><span style={{ fontSize: 12, color: 'var(--text-secondary)' }}>{b.auth}</span></td>
                  <td><span className="sg-mono sg-tnum">{b.p}</span></td>
                  <td><span style={{ fontSize: 12, color: 'var(--text-secondary)' }}>{b.last}</span></td>
                  <td>{b.warn
                    ? <Pill kind="warning" label="Stale"/>
                    : <Pill kind="success" label="Healthy" pulse/>}</td>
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

window.ADM = { AdminOverview, ClickHouseCredentials, UsersAndAccess, Sources };
