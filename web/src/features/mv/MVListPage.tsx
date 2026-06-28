import { useMemo, useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import { api, type MVItem } from '@/api/client';
import { PageHead } from '@/components/sangam/PageHead';
import { Btn } from '@/components/sangam/Btn';
import { Pill } from '@/components/sangam/Pill';
import { EmptyState } from '@/components/EmptyState';
import { ErrorState } from '@/components/ErrorState';
import { formatBytes, formatNum, formatRelativeTime } from '@/lib/format';

type KindFilter = 'all' | 'incremental' | 'refreshable';

function healthPill(m: MVItem) {
  const status = m.health?.status ?? 'unknown';
  const kind = status === 'healthy' ? 'success' : status === 'lagging' ? 'warning' : status === 'error' ? 'danger' : status === 'paused' ? 'neutral' : 'neutral';
  return <Pill kind={kind} label={status} />;
}

function refreshPill(m: MVItem) {
  if (!m.refresh) return <span style={{ color: 'var(--text-muted)' }}>—</span>;
  const s = m.refresh.status;
  const kind = s === 'Scheduled' || s === 'Running' ? 'success' : s === 'Failed' ? 'danger' : s === 'Disabled' ? 'neutral' : 'warning';
  return <Pill kind={kind} label={s} />;
}

function formatTime(iso?: string | null) {
  if (!iso) return '—';
  return formatRelativeTime(iso);
}

function truncateQuery(q?: string, max = 80) {
  if (!q) return '—';
  const oneLine = q.replace(/\s+/g, ' ').trim();
  return oneLine.length > max ? `${oneLine.slice(0, max)}…` : oneLine;
}

export function MVListPage() {
  const [kindFilter, setKindFilter] = useState<KindFilter>('all');
  const { data, isLoading, error } = useQuery({ queryKey: ['mvs'], queryFn: () => api.listMVs() });

  const items = useMemo(() => {
    const all = data?.items ?? [];
    if (kindFilter === 'all') return all;
    return all.filter((m) => m.kind === kindFilter);
  }, [data?.items, kindFilter]);

  const counts = useMemo(() => {
    const all = data?.items ?? [];
    return {
      all: all.length,
      incremental: all.filter((m) => m.kind === 'incremental').length,
      refreshable: all.filter((m) => m.kind === 'refreshable').length,
    };
  }, [data?.items]);

  if (isLoading) return <p style={{ color: 'var(--text-muted)' }}>Loading…</p>;
  if (error) return <ErrorState title="Failed to load materialized views" detail={(error as Error).message} />;

  return (
    <div>
      <PageHead
        title="Materialized views"
        desc="Live registry from system.tables joined with system.view_refreshes for refreshable views."
        actions={<Link to="/materialized-views/new"><Btn variant="primary">+ New MV</Btn></Link>}
      />

      <div style={{ display: 'flex', gap: 8, marginBottom: 16 }}>
        {(['all', 'incremental', 'refreshable'] as const).map((k) => (
          <button
            key={k}
            type="button"
            onClick={() => setKindFilter(k)}
            style={{
              padding: '6px 12px',
              borderRadius: 999,
              border: '1px solid var(--border-subtle)',
              background: kindFilter === k ? 'var(--accent-primary)' : 'var(--bg-surface)',
              color: kindFilter === k ? 'white' : 'var(--text-default)',
              cursor: 'pointer',
              fontSize: 13,
            }}
          >
            {k === 'all' ? 'All' : k === 'incremental' ? 'Incremental' : 'Refreshable'} ({counts[k]})
          </button>
        ))}
      </div>

      {!items.length ? (
        <EmptyState
          title={kindFilter === 'all' ? 'No materialized views' : `No ${kindFilter} views`}
          description="Create an MV or connect to a cluster with existing materialized views."
        />
      ) : (
        <table className="sg-table">
          <thead>
            <tr>
              <th>Name</th>
              <th>Kind</th>
              <th>Target</th>
              <th>Sources</th>
              <th>Query</th>
              <th>Refresh</th>
              <th>Health</th>
              <th>Last refresh</th>
              <th>Next refresh</th>
              <th>Rows</th>
              <th>Bytes</th>
            </tr>
          </thead>
          <tbody>
            {items.map((m) => (
              <tr key={`${m.database}.${m.name}`}>
                <td>
                  <Link to={`/materialized-views/${encodeURIComponent(m.database)}/${encodeURIComponent(m.name)}`}>
                    <code>{m.database}.{m.name}</code>
                  </Link>
                </td>
                <td>
                  <Pill kind={m.kind === 'refreshable' ? 'info' : 'neutral'} label={m.kind} />
                </td>
                <td><code>{m.target_table || '—'}</code></td>
                <td style={{ maxWidth: 160 }}>
                  {m.source_tables?.length ? (
                    <span style={{ fontSize: 12 }}>{m.source_tables.slice(0, 2).map((s) => <code key={s} style={{ marginRight: 4 }}>{s}</code>)}{m.source_tables.length > 2 ? ` +${m.source_tables.length - 2}` : ''}</span>
                  ) : '—'}
                </td>
                <td style={{ maxWidth: 220, fontSize: 12, color: 'var(--text-muted)' }} title={m.select_query || m.create_query}>
                  {truncateQuery(m.select_query || m.create_query)}
                </td>
                <td>{refreshPill(m)}</td>
                <td>{healthPill(m)}</td>
                <td style={{ fontSize: 12 }}>{formatTime(m.refresh?.last_refresh_time ?? m.refresh?.last_success_time)}</td>
                <td style={{ fontSize: 12 }}>{formatTime(m.refresh?.next_refresh_time)}</td>
                <td>{formatNum(m.total_rows)}</td>
                <td>{formatBytes(m.total_bytes)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
}
