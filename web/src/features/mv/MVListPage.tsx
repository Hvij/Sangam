import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import { api } from '@/api/client';
import { PageHead } from '@/components/sangam/PageHead';
import { Btn } from '@/components/sangam/Btn';
import { Pill } from '@/components/sangam/Pill';
import { EmptyState } from '@/components/EmptyState';
import { ErrorState } from '@/components/ErrorState';
import { formatBytes, formatNum } from '@/lib/format';

export function MVListPage() {
  const { data, isLoading, error } = useQuery({ queryKey: ['mvs'], queryFn: () => api.listMVs() });

  if (isLoading) return <p style={{ color: 'var(--text-muted)' }}>Loading…</p>;
  if (error) return <ErrorState title="Failed to load materialized views" detail={(error as Error).message} />;

  return (
    <div>
      <PageHead
        title="Materialized views"
        desc="Live registry from system.tables. Health checks run every 60 seconds."
        actions={<Link to="/materialized-views/new"><Btn variant="primary">+ New MV</Btn></Link>}
      />
      {!data?.items?.length ? (
        <EmptyState title="No materialized views" description="Create your first MV to chain ClickHouse queries reactively." />
      ) : (
        <table className="sg-table">
          <thead>
            <tr><th>Name</th><th>Target</th><th>Rows</th><th>Bytes</th><th>Owner</th><th>Health</th></tr>
          </thead>
          <tbody>
            {data.items.map((m) => (
              <tr key={`${m.database}.${m.name}`}>
                <td>
                  <Link to={`/materialized-views/${encodeURIComponent(m.database)}/${encodeURIComponent(m.name)}`}>
                    <code>{m.database}.{m.name}</code>
                  </Link>
                </td>
                <td><code>{m.target_table || '—'}</code></td>
                <td>{formatNum(m.total_rows)}</td>
                <td>{formatBytes(m.total_bytes)}</td>
                <td>{m.owner_email || <span style={{ color: 'var(--text-muted)' }}>—</span>}</td>
                <td>
                  {m.health ? (
                    <Pill kind={m.health.status === 'healthy' ? 'success' : m.health.status === 'lagging' ? 'warning' : 'neutral'} label={m.health.status} />
                  ) : (
                    <Pill kind="neutral" label="unknown" />
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
}
