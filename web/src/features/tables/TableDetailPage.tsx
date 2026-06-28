import { useQuery } from '@tanstack/react-query';
import { Link, useParams } from 'react-router-dom';
import { api } from '@/api/client';
import { ErrorState } from '@/components/ErrorState';
import { PageHead } from '@/components/sangam/PageHead';
import { formatBytes, formatNum } from '@/lib/format';

export function TableDetailPage() {
  const { database = '', table = '' } = useParams();

  const tableQ = useQuery({
    queryKey: ['table', database, table],
    queryFn: () => api.getTable(database, table),
  });

  const colsQ = useQuery({
    queryKey: ['columns', database, table],
    queryFn: () => api.listColumns(database, table),
  });

  if (tableQ.error) {
    return (
      <ErrorState
        title="Couldn't load table"
        detail={tableQ.error instanceof Error ? tableQ.error.message : undefined}
        onRetry={() => tableQ.refetch()}
      />
    );
  }

  const t = tableQ.data;

  return (
    <>
      <div style={{ fontSize: 12.5, color: 'var(--text-muted)', marginBottom: 8 }}>
        <Link to="/tables" style={{ color: 'var(--text-muted)', textDecoration: 'none' }}>
          Tables
        </Link>
        {' / '}
        <span className="sg-mono">{database}.{table}</span>
      </div>
      <PageHead
        title={
          <span className="sg-mono">
            {database}.{table}
          </span>
        }
        desc={
          t
            ? `${formatNum(t.rows)} rows · ${formatBytes(t.bytes)} · ${t.engine}`
            : 'Loading…'
        }
      />
      <div style={{ display: 'grid', gridTemplateColumns: '1fr 320px', gap: 24 }}>
        <div className="sg-card" style={{ overflow: 'hidden' }}>
          <div className="sg-card-head">
            <h2>Columns</h2>
          </div>
          {colsQ.isLoading ? (
            <p style={{ padding: 16, color: 'var(--text-muted)' }}>Loading columns…</p>
          ) : (
            <table className="sg-table">
              <thead>
                <tr>
                  <th>Name</th>
                  <th>Type</th>
                  <th>Nullable</th>
                  <th>Default</th>
                </tr>
              </thead>
              <tbody>
                {(colsQ.data?.items ?? []).map((c) => (
                  <tr key={c.name}>
                    <td className="sg-td-mono">{c.name}</td>
                    <td className="sg-td-mono">{c.type}</td>
                    <td>{c.nullable ? 'yes' : '—'}</td>
                    <td className="sg-td-mono sg-truncate">{c.default || '—'}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
        <div className="sg-card" style={{ padding: 16, alignSelf: 'start' }}>
          <h2 style={{ fontSize: 14, fontWeight: 500, margin: '0 0 12px' }}>Engine</h2>
          <dl className="sg-kv">
            <dt>Engine</dt>
            <dd>{t?.engine ?? '—'}</dd>
            <dt>ORDER BY</dt>
            <dd className="sg-mono">{t?.order_by || '—'}</dd>
            <dt>PARTITION BY</dt>
            <dd className="sg-mono">{t?.partition_by || '—'}</dd>
            <dt>PRIMARY KEY</dt>
            <dd className="sg-mono">{t?.primary_key || '—'}</dd>
            <dt>TTL</dt>
            <dd className="sg-mono">{t?.ttl || '—'}</dd>
          </dl>
        </div>
      </div>
    </>
  );
}
