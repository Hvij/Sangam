import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import { api } from '@/api/client';
import { PageHead } from '@/components/sangam/PageHead';
import { Btn } from '@/components/sangam/Btn';
import { EmptyState } from '@/components/EmptyState';
import { ErrorState } from '@/components/ErrorState';
import { formatBytes, formatNum } from '@/lib/format';

export function SlowQueriesPage() {
  const { data, isLoading, error } = useQuery({ queryKey: ['slow-queries'], queryFn: () => api.slowQueries() });

  if (isLoading) return <p style={{ color: 'var(--text-muted)' }}>Loading…</p>;
  if (error) return <ErrorState title="Failed to load slow queries" detail={(error as Error).message} />;

  return (
    <div>
      <PageHead title="Slow queries" desc="Last 24 hours of system.query_log, normalized by query hash. avg_seconds > 1s."
        actions={<Link to="/queries/explain"><Btn variant="primary">EXPLAIN a query →</Btn></Link>} />
      {!data?.items?.length ? (
        <EmptyState title="No slow queries" description="No queries with avg duration > 1s in the last 24 hours." />
      ) : (
        <table className="sg-table">
          <thead>
            <tr>
              <th>Query (normalized)</th>
              <th>Runs</th>
              <th>Avg</th>
              <th>Max</th>
              <th>Read rows</th>
              <th>Read bytes</th>
            </tr>
          </thead>
          <tbody>
            {data.items.map((q, i) => (
              <tr key={i}>
                <td>
                  <code style={{ fontSize: 12, maxWidth: 600, display: 'inline-block', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                    {String(q.query_pattern || '').slice(0, 200)}
                  </code>
                </td>
                <td>{formatNum(Number(q.executions || 0))}</td>
                <td>{Number(q.avg_seconds || 0).toFixed(2)}s</td>
                <td>{Number(q.max_seconds || 0).toFixed(2)}s</td>
                <td>{formatNum(Number(q.read_rows || 0))}</td>
                <td>{formatBytes(Number(q.read_bytes || 0))}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
}
