import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';

interface Action {
  label: string;
  shortcut?: string;
  path?: string;
  run?: () => void;
}

// Minimal ⌘K palette. Static actions only for Phase 1; future iterations can
// augment with cached Tables/MV/Workflows from TanStack Query state.
export function CommandPalette() {
  const navigate = useNavigate();
  const [open, setOpen] = useState(false);
  const [q, setQ] = useState('');

  useEffect(() => {
    function onKey(e: KeyboardEvent) {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
        e.preventDefault();
        setOpen((v) => !v);
      } else if (e.key === 'Escape') {
        setOpen(false);
      }
    }
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, []);

  if (!open) return null;
  const actions: Action[] = [
    { label: 'Go: Tables', path: '/tables' },
    { label: 'Go: Materialized views', path: '/materialized-views' },
    { label: 'Go: Workflows', path: '/workflows' },
    { label: 'Go: Pipelines', path: '/pipelines' },
    { label: 'Go: Slow queries', path: '/queries' },
    { label: 'Go: EXPLAIN', path: '/queries/explain' },
    { label: 'Go: Optimizer', path: '/optimizer' },
    { label: 'Go: Audit log', path: '/audit-log' },
    { label: 'Go: Administration → ClickHouse', path: '/admin/clickhouse' },
    { label: 'Go: Administration → Credentials', path: '/admin/credentials' },
    { label: 'Go: Administration → API tokens', path: '/admin/tokens' },
    { label: 'New: Kafka pipeline', path: '/pipelines/new/kafka' },
    { label: 'New: S3 pipeline', path: '/pipelines/new/s3' },
    { label: 'New: Workflow', path: '/workflows/new' },
    { label: 'New: Materialized view', path: '/materialized-views/new' },
  ];
  const filtered = actions.filter((a) => a.label.toLowerCase().includes(q.toLowerCase()));

  function activate(a: Action) {
    setOpen(false);
    setQ('');
    if (a.path) navigate(a.path);
    a.run?.();
  }

  return (
    <div
      onClick={() => setOpen(false)}
      style={{
        position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.4)',
        display: 'flex', alignItems: 'flex-start', justifyContent: 'center', paddingTop: '15vh', zIndex: 1000,
      }}
    >
      <div
        onClick={(e) => e.stopPropagation()}
        style={{
          background: 'var(--bg-surface)', borderRadius: 12, width: 560, maxWidth: '90vw',
          boxShadow: '0 20px 40px rgba(0,0,0,0.2)', overflow: 'hidden',
        }}
      >
        <input
          autoFocus
          className="sg-input"
          value={q}
          onChange={(e) => setQ(e.target.value)}
          placeholder="Type a command…"
          style={{ width: '100%', padding: 14, border: 0, borderBottom: '1px solid var(--border-subtle)', borderRadius: 0 }}
        />
        <ul style={{ listStyle: 'none', margin: 0, padding: 6, maxHeight: 380, overflow: 'auto' }}>
          {filtered.map((a) => (
            <li
              key={a.label}
              onClick={() => activate(a)}
              style={{ padding: '10px 12px', cursor: 'pointer', borderRadius: 6 }}
              onMouseEnter={(e) => (e.currentTarget.style.background = 'var(--bg-subtle)')}
              onMouseLeave={(e) => (e.currentTarget.style.background = 'transparent')}
            >
              {a.label}
            </li>
          ))}
          {!filtered.length && <li style={{ padding: 12, color: 'var(--text-muted)' }}>No matches</li>}
        </ul>
      </div>
    </div>
  );
}
