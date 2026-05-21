import { useParams } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { api } from '@/api/client';
import { PageHead } from '@/components/sangam/PageHead';
import { Pill } from '@/components/sangam/Pill';
import { ErrorState } from '@/components/ErrorState';
import { useChannel } from '@/lib/ws';

export function RunDetailPage() {
  const { id = '', runId = '' } = useParams();
  const run = useQuery({ queryKey: ['run', id, runId], queryFn: () => api.getWorkflowRun(id, runId), refetchInterval: 3000 });
  const steps = useQuery({ queryKey: ['run-steps', id, runId], queryFn: () => api.listWorkflowSteps(id, runId), refetchInterval: 3000 });
  const logs = useQuery({ queryKey: ['run-logs', id, runId], queryFn: () => api.workflowRunLogs(id, runId), refetchInterval: 5000 });
  const live = useChannel<{ step?: string; status?: string; level?: string; message?: string }>(`run-logs:${runId}`, !!runId);

  if (run.isLoading) return <p style={{ color: 'var(--text-muted)' }}>Loading…</p>;
  if (run.error) return <ErrorState title="Failed to load run" detail={(run.error as Error).message} />;
  if (!run.data) return null;

  return (
    <div>
      <PageHead
        title={`Run ${runId.slice(0, 12)}…`}
        desc={`Triggered by ${run.data.TriggeredBy} at ${run.data.StartedAt}`}
      />
      <div style={{ marginBottom: 16 }}>
        <Pill kind={run.data.Status === 'succeeded' ? 'success' : run.data.Status === 'failed' ? 'danger' : 'info'} label={run.data.Status} />
      </div>
      <div className="sg-card" style={{ padding: 18, marginBottom: 16 }}>
        <h3>Steps</h3>
        <table className="sg-table">
          <thead><tr><th>Step</th><th>Status</th><th>Attempt</th><th>Started</th><th>Completed</th></tr></thead>
          <tbody>
            {steps.data?.items?.map((s) => (
              <tr key={s.ID}>
                <td><code>{s.StepID}</code></td>
                <td><Pill kind={s.Status === 'succeeded' ? 'success' : s.Status === 'failed' ? 'danger' : 'info'} label={s.Status} /></td>
                <td>{s.AttemptNumber}</td>
                <td>{s.StartedAt || '—'}</td>
                <td>{s.CompletedAt || '—'}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <div className="sg-card" style={{ padding: 18 }}>
        <h3>Live log</h3>
        <pre style={{ background: 'var(--bg-subtle)', padding: 12, borderRadius: 8, fontSize: 12, maxHeight: 360, overflow: 'auto' }}>
          {logs.data?.items?.map((l) => `[${l.Level}] ${l.Message}\n`).join('')}
          {live.map((m, i) => `→ ${JSON.stringify(m)}\n`).join('')}
        </pre>
      </div>
    </div>
  );
}
