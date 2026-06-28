import { useParams, useNavigate, Link } from 'react-router-dom';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '@/api/client';
import { PageHead } from '@/components/sangam/PageHead';
import { Btn } from '@/components/sangam/Btn';
import { Pill } from '@/components/sangam/Pill';
import { ErrorState } from '@/components/ErrorState';

export function WorkflowDetailPage() {
  const { id = '' } = useParams();
  const navigate = useNavigate();
  const qc = useQueryClient();
  const wf = useQuery({ queryKey: ['workflow', id], queryFn: () => api.getWorkflow(id) });
  const runs = useQuery({ queryKey: ['workflow-runs', id], queryFn: () => api.listWorkflowRuns(id) });

  const trigger = useMutation({
    mutationFn: () => api.triggerWorkflow(id),
    onSuccess: (res) => {
      navigate(`/workflows/${id}/runs/${res.run_id}`);
    },
  });
  const togglePause = useMutation({
    mutationFn: () => (wf.data?.IsPaused ? api.resumeWorkflow(id) : api.pauseWorkflow(id)),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['workflow', id] }),
  });
  const del = useMutation({
    mutationFn: () => api.deleteWorkflow(id),
    onSuccess: () => navigate('/workflows'),
  });

  if (wf.isLoading) return <p style={{ color: 'var(--text-muted)' }}>Loading…</p>;
  if (wf.error) return <ErrorState title="Failed to load workflow" detail={(wf.error as Error).message} />;
  if (!wf.data) return null;

  return (
    <div>
      <PageHead
        title={wf.data.Name}
        desc={wf.data.Description || (wf.data.CronSchedule ? `cron: ${wf.data.CronSchedule} ${wf.data.Timezone}` : 'manual trigger only')}
        actions={
          <div style={{ display: 'flex', gap: 8 }}>
            <Btn variant="ghost" onClick={() => togglePause.mutate()}>{wf.data.IsPaused ? 'Resume' : 'Pause'}</Btn>
            <Btn variant="primary" onClick={() => trigger.mutate()}>Run now</Btn>
            <Btn variant="danger" onClick={() => { if (confirm('Delete workflow?')) del.mutate(); }}>Delete</Btn>
          </div>
        }
      />
      <div className="sg-card" style={{ padding: 18, marginBottom: 16 }}>
        <h3>Definition</h3>
        <pre style={{ background: 'var(--bg-subtle)', padding: 12, borderRadius: 8, overflow: 'auto', fontSize: 13 }}>
          {wf.data.YAMLDefinition}
        </pre>
      </div>
      <h3>Recent runs</h3>
      {!runs.data?.items?.length ? (
        <p style={{ color: 'var(--text-muted)' }}>No runs yet.</p>
      ) : (
        <table className="sg-table">
          <thead><tr><th>Started</th><th>Status</th><th>Steps</th><th>By</th><th></th></tr></thead>
          <tbody>
            {runs.data.items.map((r) => (
              <tr key={r.ID}>
                <td>{r.StartedAt}</td>
                <td><Pill kind={r.Status === 'succeeded' ? 'success' : r.Status === 'failed' ? 'danger' : 'info'} label={r.Status} /></td>
                <td>{r.SucceededSteps}/{r.SucceededSteps + r.FailedSteps}</td>
                <td>{r.TriggeredBy}</td>
                <td><Link to={`/workflows/${id}/runs/${r.ID}`}>View →</Link></td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
}
