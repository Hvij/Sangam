import { useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '@/api/client';
import { PageHead } from '@/components/sangam/PageHead';
import { Btn } from '@/components/sangam/Btn';
import { Pill } from '@/components/sangam/Pill';
import { ErrorState } from '@/components/ErrorState';
import { useChannel } from '@/lib/ws';

export function MVDetailPage() {
  const { database = '', name = '' } = useParams();
  const navigate = useNavigate();
  const qc = useQueryClient();
  const { data, isLoading, error } = useQuery({
    queryKey: ['mv', database, name],
    queryFn: () => api.getMV(database, name),
    enabled: !!database && !!name,
  });
  const [tab, setTab] = useState<'overview' | 'sql' | 'backfill' | 'history'>('overview');
  const [fromTime, setFromTime] = useState('');
  const [toTime, setToTime] = useState('');
  const [timeCol, setTimeCol] = useState('event_time');
  const [runId, setRunId] = useState<string | null>(null);
  const progress = useChannel<{ status?: string; error?: string }>(runId ? `backfill:${runId}` : '', !!runId);

  const startBackfill = useMutation({
    mutationFn: () => api.startMVBackfill(database, name, { from_time: fromTime, to_time: toTime, time_col: timeCol }),
    onSuccess: (res) => {
      setRunId(res.run_id);
      qc.invalidateQueries({ queryKey: ['mv', database, name] });
    },
  });
  const dropMV = useMutation({
    mutationFn: () => api.deleteMV(database, name),
    onSuccess: () => navigate('/materialized-views'),
  });

  if (isLoading) return <p style={{ color: 'var(--text-muted)' }}>Loading…</p>;
  if (error) return <ErrorState title="Failed to load MV" detail={(error as Error).message} />;
  if (!data) return null;

  return (
    <div>
      <PageHead
        title={`${database}.${name}`}
        desc={data.mv.target_table ? `→ ${data.mv.target_table}` : 'implicit .inner target'}
        actions={
          <Btn variant="danger" onClick={() => { if (confirm('Drop this materialized view? Target table stays.')) dropMV.mutate(); }}>
            Drop view
          </Btn>
        }
      />
      <div style={{ display: 'flex', gap: 4, marginBottom: 16, borderBottom: '1px solid var(--border-subtle)' }}>
        {(['overview', 'sql', 'backfill', 'history'] as const).map((t) => (
          <button key={t} onClick={() => setTab(t)} className={`sg-nav-item ${tab === t ? 'active' : ''}`}
            style={{ borderBottom: tab === t ? '2px solid var(--accent)' : '2px solid transparent', marginBottom: -1 }}>
            {t}
          </button>
        ))}
      </div>

      {tab === 'overview' && (
        <div className="sg-card" style={{ padding: 18 }}>
          <p><strong>Target table:</strong> <code>{data.mv.target_table || '—'}</code></p>
          <p><strong>Source tables:</strong> {data.mv.source_tables?.length ? data.mv.source_tables.map((s) => <code key={s} style={{ marginRight: 8 }}>{s}</code>) : '—'}</p>
          <p><strong>Health:</strong> {data.mv.health ? <Pill kind={data.mv.health.status === 'healthy' ? 'success' : 'warning'} label={data.mv.health.status} /> : <Pill kind="neutral" label="unknown" />}</p>
          {data.mv.health?.lag_seconds != null && <p><strong>Latest lag:</strong> {data.mv.health.lag_seconds}s</p>}
        </div>
      )}

      {tab === 'sql' && (
        <pre style={{ background: 'var(--bg-subtle)', padding: 18, borderRadius: 8, overflow: 'auto', fontSize: 13 }}>
          {data.mv.create_query || '(unavailable)'}
        </pre>
      )}

      {tab === 'backfill' && (
        <div className="sg-card" style={{ padding: 18 }}>
          <h3>Trigger backfill</h3>
          <p style={{ color: 'var(--text-muted)' }}>Replays the MV's SELECT into the target table over a date range.</p>
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr 1fr', gap: 12 }}>
            <div>
              <label style={{ fontSize: 13, color: 'var(--text-muted)' }}>From</label>
              <input className="sg-input" type="datetime-local" value={fromTime} onChange={(e) => setFromTime(e.target.value)} />
            </div>
            <div>
              <label style={{ fontSize: 13, color: 'var(--text-muted)' }}>To</label>
              <input className="sg-input" type="datetime-local" value={toTime} onChange={(e) => setToTime(e.target.value)} />
            </div>
            <div>
              <label style={{ fontSize: 13, color: 'var(--text-muted)' }}>Time column</label>
              <input className="sg-input" value={timeCol} onChange={(e) => setTimeCol(e.target.value)} />
            </div>
          </div>
          <div style={{ marginTop: 12 }}>
            <Btn variant="primary" onClick={() => startBackfill.mutate()}>Start backfill</Btn>
          </div>
          {runId && (
            <div style={{ marginTop: 16, padding: 12, background: 'var(--bg-subtle)', borderRadius: 8 }}>
              <strong>Run {runId}</strong>
              <div style={{ fontSize: 12, marginTop: 6, maxHeight: 200, overflow: 'auto' }}>
                {progress.map((p, i) => (
                  <div key={i}>{JSON.stringify(p)}</div>
                ))}
              </div>
            </div>
          )}
        </div>
      )}

      {tab === 'history' && (
        <table className="sg-table">
          <thead><tr><th>Run</th><th>Status</th><th>Rows</th><th>Started</th><th>Completed</th><th>By</th></tr></thead>
          <tbody>
            {data.backfill_runs?.map((r) => (
              <tr key={r.ID}>
                <td><code>{r.ID.slice(0, 12)}…</code></td>
                <td><Pill kind={r.Status === 'succeeded' ? 'success' : r.Status === 'failed' ? 'danger' : 'neutral'} label={r.Status} /></td>
                <td>{r.RowsProcessed}</td>
                <td>{r.StartedAt || '—'}</td>
                <td>{r.CompletedAt || '—'}</td>
                <td>{r.TriggeredBy || '—'}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
}
