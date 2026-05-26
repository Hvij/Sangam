// shell.jsx — Sangam app shell components: Topbar, Sidebar, PageHead, primitives

const I = window.SgI;

const Topbar = ({ cluster = 'default', status = 'connected', user = 'HV', userName = 'Harsh Vijayvargiya' }) => {
  const ok = status === 'connected';
  return (
    <div className="sg-topbar">
      <div className="sg-wordmark">Sangam</div>
      <div className="sg-cluster-badge" title="ClickHouse cluster">
        <span className="sg-dot" style={ok ? {} : { background: 'var(--status-danger)' }}></span>
        <span className="sg-mono" style={{ fontSize: 12, color: 'var(--text-primary)' }}>{cluster}</span>
        <span style={{ color: 'var(--text-muted)' }}>·</span>
        <span>{ok ? 'Connected' : 'Disconnected'}</span>
      </div>
      <div className="sg-topbar-right">
        <div className="sg-cmdk">
          <I.Search size={13}/>
          <span>Search or jump to…</span>
          <kbd>⌘K</kbd>
        </div>
        <div className="sg-user-pill">
          <div className="sg-avatar">{user}</div>
          <span style={{ fontSize: 13, color: 'var(--text-primary)' }}>{userName}</span>
          <I.ChevronDown size={13} style={{ color: 'var(--text-muted)' }}/>
        </div>
      </div>
    </div>
  );
};

const NAV_PHASE1 = [
  { id: 'tables', label: 'Tables', icon: I.Database, badge: '127' },
  { id: 'mvs',    label: 'Materialized views', icon: I.Layers, badge: '34' },
  { id: 'workflows', label: 'Workflows', icon: I.GitBranch, badge: '12' },
  { id: 'queries', label: 'Queries', icon: I.Terminal },
  { id: 'optimizer', label: 'Optimizer', icon: I.Wand, badge: '8' },
  { id: 'audit', label: 'Audit log', icon: I.History },
];

const NAV_PHASE1_PLUS = [
  { id: 'tables', label: 'Tables', icon: I.Database, badge: '127' },
  { id: 'mvs',    label: 'Materialized views', icon: I.Layers, badge: '34' },
  { id: 'pipelines', label: 'Pipelines', icon: I.River, badge: '7', _new: true },
  { id: 'workflows', label: 'Workflows', icon: I.GitBranch, badge: '24' },
  { id: 'queries', label: 'Queries', icon: I.Terminal },
  { id: 'optimizer', label: 'Optimizer', icon: I.Wand, badge: '12' },
  { id: 'lineage', label: 'Lineage', icon: I.Lineage, _new: true },
  { id: 'catalog', label: 'Catalog', icon: I.Tag, _new: true },
  { id: 'audit', label: 'Audit log', icon: I.History },
];

const Sidebar = ({ active, items = NAV_PHASE1 }) => (
  <nav className="sg-sidebar">
    {items.map(it => {
      const Icon = it.icon;
      return (
        <div key={it.id} className={`sg-nav-item ${active === it.id ? 'active' : ''}`}>
          <Icon size={17}/>
          <span>{it.label}</span>
          {it._new && <span style={{
            fontSize: 10, padding: '1px 5px', borderRadius: 3,
            background: 'var(--accent-primary-subtle)', color: 'var(--accent-primary)',
            fontWeight: 500, marginLeft: 'auto'
          }}>NEW</span>}
          {it.badge && !it._new && <span className="sg-nav-badge sg-tnum">{it.badge}</span>}
        </div>
      );
    })}
    <div className="sg-nav-divider"></div>
    <div className={`sg-nav-item ${active === 'settings' ? 'active' : ''}`}>
      <I.Settings size={17}/>
      <span>Settings</span>
    </div>
  </nav>
);

const PageHead = ({ title, desc, children, actions }) => (
  <div className="sg-page-head">
    <div className="sg-page-head-row">
      <div className="sg-grow">
        <h1>{title}</h1>
        {desc && <p className="sg-page-desc">{desc}</p>}
      </div>
      {actions && <div className="sg-page-actions">{actions}</div>}
    </div>
    {children}
  </div>
);

const Pill = ({ kind = 'neutral', label, dot = true, pulse = false }) => (
  <span className={`sg-pill sg-pill-${kind} ${pulse ? 'sg-pill-running' : ''}`}>
    {dot && <span className="sg-pill-dot"></span>}
    {label}
  </span>
);

const Btn = ({ variant = 'secondary', size, icon: Icon, children, ...rest }) => (
  <button className={`sg-btn sg-btn-${variant}${size === 'sm' ? ' sm' : ''}`} {...rest}>
    {Icon && <Icon size={size === 'sm' ? 12 : 14}/>}
    {children}
  </button>
);

// Sparkline — pass values array
const Sparkline = ({ values, width = 64, height = 18, color = 'var(--accent-primary)', area = true }) => {
  if (!values || !values.length) return null;
  const min = Math.min(...values), max = Math.max(...values);
  const span = max - min || 1;
  const pts = values.map((v, i) => {
    const x = (i / (values.length - 1)) * width;
    const y = height - ((v - min) / span) * (height - 2) - 1;
    return `${x.toFixed(1)},${y.toFixed(1)}`;
  });
  const path = `M${pts.join(' L')}`;
  const areaPath = `${path} L${width},${height} L0,${height} Z`;
  return (
    <svg className="sg-spark" width={width} height={height}>
      {area && <path d={areaPath} fill={color} opacity="0.12"/>}
      <path d={path} fill="none" stroke={color} strokeWidth="1.4" strokeLinecap="round" strokeLinejoin="round"/>
    </svg>
  );
};

// Decorative motif — 1px textile-inspired pattern
const Motif = ({ width = 80, color }) => (
  <svg width={width} height="10" viewBox={`0 0 ${width} 10`} style={{ display: 'block' }}>
    {Array.from({ length: Math.floor(width / 16) }).map((_, i) => (
      <g key={i} transform={`translate(${i * 16},0)`} fill="none" stroke={color || 'var(--border-strong)'} strokeWidth="1" opacity="0.6">
        <path d="M4 5 L8 1 L12 5 L8 9 Z" />
        <circle cx="0.5" cy="5" r="0.8" fill={color || 'var(--border-strong)'} stroke="none" />
      </g>
    ))}
  </svg>
);

// KeyValueGrid
const KV = ({ items }) => (
  <dl className="sg-kv">
    {items.map((it, i) => (
      <React.Fragment key={i}>
        <dt>{it.k}</dt>
        <dd className={it.mono ? 'sg-mono' : ''}>{it.v}</dd>
      </React.Fragment>
    ))}
  </dl>
);

// Tabs
const Tabs = ({ tabs, active }) => (
  <div className="sg-tabs">
    {tabs.map(t => (
      <div key={t.id} className={`sg-tab ${active === t.id ? 'active' : ''}`}>
        {t.label}
        {t.count != null && <span className="sg-tab-count sg-tnum">{t.count}</span>}
      </div>
    ))}
  </div>
);

// CodeBlock - simple syntax-highlighted using regex
const CodeBlock = ({ lang = 'sql', code, lineNos = false, maxHeight }) => {
  const hl = (line) => highlight(line, lang);
  const lines = code.split('\n');
  return (
    <div style={{ position: 'relative' }}>
      <pre className="sg-codeblock" style={{ maxHeight, margin: 0 }}>
        {lines.map((ln, i) => (
          <div key={i} style={{ display: 'flex' }}>
            {lineNos && <span style={{ width: 28, color: 'var(--text-muted)', textAlign: 'right', marginRight: 12, userSelect: 'none', flexShrink: 0 }}>{i+1}</span>}
            <span dangerouslySetInnerHTML={{ __html: hl(ln) || '&nbsp;' }}/>
          </div>
        ))}
      </pre>
      <button style={{
        position: 'absolute', top: 8, right: 8,
        padding: 4, borderRadius: 4, border: '1px solid var(--border-default)',
        background: 'var(--bg-surface)', color: 'var(--text-secondary)', cursor: 'pointer',
        display: 'inline-flex', alignItems: 'center', gap: 4, fontSize: 11, fontFamily: 'inherit'
      }}><I.Copy size={11}/></button>
    </div>
  );
};

function escapeHtml(s) {
  return s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
}

function highlight(line, lang) {
  let h = escapeHtml(line);
  if (lang === 'sql') {
    h = h.replace(/--.*$/g, m => `<span class="sg-tok-com">${m}</span>`);
    h = h.replace(/'([^']*)'/g, (m) => `<span class="sg-tok-str">${m}</span>`);
    h = h.replace(/\b(SELECT|FROM|WHERE|GROUP BY|ORDER BY|JOIN|LEFT|RIGHT|INNER|ON|AS|AND|OR|NOT|NULL|INSERT|INTO|VALUES|UPDATE|SET|DELETE|CREATE|TABLE|MATERIALIZED|VIEW|TO|ENGINE|PARTITION|PRIMARY|KEY|TTL|SETTINGS|LIMIT|HAVING|DISTINCT|CASE|WHEN|THEN|ELSE|END|WITH|UNION|ALL|IF|EXISTS|DROP|ALTER|ADD|MODIFY|RENAME|COLUMN|DEFAULT|NULLABLE|LOW_CARDINALITY|CODEC|EXPLAIN|FORMAT)\b/gi,
      m => `<span class="sg-tok-kw">${m}</span>`);
    h = h.replace(/\b(MergeTree|AggregatingMergeTree|SummingMergeTree|ReplacingMergeTree|Distributed|Kafka|S3|Memory|String|UInt8|UInt16|UInt32|UInt64|Int8|Int16|Int32|Int64|Float32|Float64|Date|DateTime|DateTime64|Decimal|UUID|Array|Tuple|Map|Nested|LowCardinality|Nullable|Bool|JSON)\b/g,
      m => `<span class="sg-tok-type">${m}</span>`);
    h = h.replace(/\b(toDate|toDateTime|toStartOfDay|toStartOfHour|toYYYYMM|toUInt32|toInt64|toFloat64|now|count|sum|avg|min|max|uniqExact|countIf|sumIf|argMax|argMin|coalesce|ifNull|formatDateTime|JSONExtract|JSONExtractString|cityHash64|farmHash64|sipHash64|murmurHash3_64)\(/g,
      m => `<span class="sg-tok-fn">${m}</span>`);
    h = h.replace(/\b(\d+\.?\d*)\b/g, m => `<span class="sg-tok-num">${m}</span>`);
  } else if (lang === 'yaml') {
    h = h.replace(/(#.*)$/g, m => `<span class="sg-tok-com">${m}</span>`);
    h = h.replace(/^(\s*-?\s*)([a-z_][a-z0-9_]*)(:)/gim, (m, p, k, c) => `${p}<span class="sg-tok-kw">${k}</span>${c}`);
    h = h.replace(/"([^"]*)"/g, m => `<span class="sg-tok-str">${m}</span>`);
    h = h.replace(/\b(\d+[smhd]?)\b/g, m => `<span class="sg-tok-num">${m}</span>`);
  } else if (lang === 'json') {
    h = h.replace(/"([^"]+)"(\s*:)/g, (m, k, c) => `<span class="sg-tok-kw">"${k}"</span>${c}`);
    h = h.replace(/:\s*"([^"]*)"/g, m => `<span class="sg-tok-str">${m}</span>`);
    h = h.replace(/\b(\d+\.?\d*)\b/g, m => `<span class="sg-tok-num">${m}</span>`);
    h = h.replace(/\b(true|false|null)\b/g, m => `<span class="sg-tok-fn">${m}</span>`);
  }
  return h;
}

// DAG node helpers — simple rect with title/subtitle
const DagNode = ({ x, y, w = 180, h = 56, title, sub, status, accent, badge, dashed }) => {
  const colors = {
    success: { border: 'var(--status-success)', tint: 'var(--status-success-bg)' },
    failed:  { border: 'var(--status-danger)', tint: 'var(--status-danger-bg)' },
    running: { border: 'var(--status-info)', tint: 'var(--status-info-bg)' },
    pending: { border: 'var(--border-strong)', tint: 'var(--bg-subtle)' },
    skipped: { border: 'var(--border-strong)', tint: 'var(--bg-surface)' },
    accent:  { border: 'var(--accent-primary)', tint: 'var(--accent-primary-subtle)' },
  };
  const c = colors[status] || colors.pending;
  return (
    <g transform={`translate(${x},${y})`}>
      <rect width={w} height={h} rx="8" fill="var(--bg-surface)" stroke={accent ? 'var(--accent-primary)' : c.border} strokeWidth={accent ? 1.5 : 1.2} strokeDasharray={dashed ? '4 3' : undefined}/>
      <rect x="0" y="0" width="3" height={h} fill={c.border} rx="2"/>
      <text x="12" y="22" fontFamily="JetBrains Mono" fontSize="11.5" fill="var(--text-primary)" fontWeight="500">{title}</text>
      <text x="12" y="40" fontFamily="Inter" fontSize="10.5" fill="var(--text-secondary)">{sub}</text>
      {badge && <g transform={`translate(${w-12},14)`}>
        <rect x="-44" y="-10" width="40" height="16" rx="3" fill={c.tint}/>
        <text x="-24" y="2" textAnchor="middle" fontFamily="Inter" fontSize="10" fontWeight="500" fill={c.border}>{badge}</text>
      </g>}
    </g>
  );
};

const DagEdge = ({ from, to, dashed }) => {
  const [x1, y1] = from, [x2, y2] = to;
  const mx = (x1 + x2) / 2;
  const d = `M${x1},${y1} C${mx},${y1} ${mx},${y2} ${x2},${y2}`;
  return (
    <g>
      <path d={d} fill="none" stroke="var(--border-strong)" strokeWidth="1.4" strokeDasharray={dashed ? '4 3' : undefined} markerEnd="url(#arrow)"/>
    </g>
  );
};

const ArrowDef = () => (
  <defs>
    <marker id="arrow" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto">
      <path d="M0,0 L10,5 L0,10 Z" fill="var(--border-strong)"/>
    </marker>
  </defs>
);

Object.assign(window, {
  Topbar, Sidebar, PageHead, Pill, Btn, Sparkline, Motif, KV, Tabs, CodeBlock,
  DagNode, DagEdge, ArrowDef, NAV_PHASE1, NAV_PHASE1_PLUS,
});
