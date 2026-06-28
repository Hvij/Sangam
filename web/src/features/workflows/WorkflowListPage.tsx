import { useQuery } from '@tanstack/react-query';
import { Link } from 'react-router-dom';
import { api } from '@/api/client';
import { PageHead } from '@/components/sangam/PageHead';
import { Btn } from '@/components/sangam/Btn';
import { Pill } from '@/components/sangam/Pill';
import { EmptyState } from '@/components/EmptyState';
import { ErrorState } from '@/components/ErrorState';

export function WorkflowListPage() {
  const { data, isLoading, error } = useQuery({ queryKey: ['workflows'], queryFn: () => api.listWorkflows() });
  if (isLoading) return <p style={{ color: 'var(--text-muted)' }}>Loading…</p>;
  if (error) return <ErrorState title="Failed to load workflows" detail={(error as Error).message} />;

  return (
    <div>
      <PageHead title="Workflows" desc="YAML-defined SQL DAGs with retries and cron scheduling."
        actions={<Link to="/workflows/new"><Btn variant="primary">+ New workflow</Btn></Link>} />
      {!data?.items?.length ? (
        <EmptyState title="No workflows" description="Create your first workflow to orchestrate SQL steps." />
      ) : (
        <table className="sg-table">
          <thead><tr><th>Name</th><th>Schedule</th><th>State</th><th>Last triggered</th></tr></thead>
          <tbody>
            {data.items.map((w) => (
              <tr key={w.ID}>
                <td><Link to={`/workflows/${w.ID}`}>{w.Name}</Link></td>
                <td><code>{w.CronSchedule || 'manual'}</code> <span style={{ color: 'var(--text-muted)', fontSize: 12 }}>{w.Timezone}</span></td>
                <td>{w.IsPaused ? <Pill kind="warning" label="paused" /> : <Pill kind="success" label="active" />}</td>
                <td>{w.LastTriggeredAt || '—'}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
}
