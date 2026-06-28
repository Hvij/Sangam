import { useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api, type MVRefreshStatus } from '@/api/client';
import { PageHead } from '@/components/sangam/PageHead';
import { Btn } from '@/components/sangam/Btn';
import { Pill } from '@/components/sangam/Pill';
import { ErrorState } from '@/components/ErrorState';
import { useChannel } from '@/lib/ws';
import { formatBytes, formatNum, formatRelativeTime } from '@/lib/format';

function formatTime(iso?: string | null) {
  if (!iso) return '—';
  return `${new Date(iso).toLocaleString()} (${formatRelativeTime(iso)})`;
}

function RefreshMetrics({ refresh }: { refresh: MVRefreshStatus }) {
  const rows: { label: string; value: string }[] = [
    { label: 'Status', value: refresh.status },
    { label: 'Last success', value: formatTime(refresh.last_success_time) },
    { label: 'Last refresh', value: formatTime(refresh.last_refresh_time) },
    { label: 'Next refresh', value: formatTime(refresh.next_refresh_time) },
    { label: 'Duration (last success)', value: refresh.last_success_duration_ms != null ? `${refresh.last_success_duration_ms} ms` : '—' },
    { label: 'Replica', value: refresh.last_refresh_replica || '—' },
    { label: 'Retries', value: String(refresh.retry ?? 0) },
    { label: 'Progress', value: refresh.progress != null ? `${Math.round(refresh.progress * 100)}%` : '—' },
    { label: 'Read rows', value: refresh.read_rows != null ? formatNum(refresh.read_rows) : '—' },
    { label: 'Read bytes', value: refresh.read_bytes != null ? formatBytes(refresh.read_bytes) : '—' },
    { label: 'Written rows', value: refresh.written_rows != null ? formatNum(refresh.written_rows) : '—' },
    { label: 'Written bytes', value: refresh.written_bytes != null ? formatBytes(refresh.written_bytes) : '—' },
  ];
  return (
    <div className="sg-card" style={{ padding: 18 }}>
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(240px, 1fr))', gap: 12 }}>
        {rows.map((r) => (
          <div key={r.label}>
            <div style={{ fontSize: 12, color: 'var(--text-muted)' }}>{r.label}</div>
            <div style={{ fontSize: 14, marginTop: 2 }}>{r.value}</div>
          </div>
        ))}
      </div>
      {refresh.exception && (
        <div style={{ marginTop: 16, padding: 12, background: 'var(--bg-subtle)', borderRadius: 8, border: '1px solid var(--border-subtle)' }}>
          <strong style={{ color: 'var(--danger)' }}>Exception</strong>
          <pre style={{ marginTop: 6, fontSize: 12, whiteSpace: 'pre-wrap' }}>{refresh.exception}</pre>
        </div>
      )}
    </div>
  );
}

type MVTab = 'overview' | 'sql' | 'refresh' | 'backfill' | 'history';

export function MVDetailPage() {
  const { database = '', name = '' } = useParams();
  const navigate = useNavigate();
  const qc = useQueryClient();
  const { data, isLoading, error } = useQuery({
    queryKey: ['mv', database, name],
    queryFn: () => api.getMV(database, name),
    enabled: !!database && !!name,
  });
  const tabs: MVTab[] = data?.mv.kind === 'refreshable'
    ? ['overview', 'sql', 'refresh', 'backfill', 'history']
    : ['overview', 'sql', 'backfill', 'history'];
  const [tab, setTab] = useState<MVTab>('overview');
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

  useEffect(() => {
    if (data && !tabs.includes(tab)) {
      setTab('overview');
    }
  }, [data, tab, tabs]);

  if (isLoading) return <p style={{ color: 'var(--text-muted)' }}>Loading…</p>;
  if (error) return <ErrorState title="Failed to load MV" detail={(error as Error).message} />;
  if (!data) return null;

  const mv = data.mv;
  const healthStatus = mv.health?.status ?? 'unknown';
  const healthKind = healthStatus === 'healthy' ? 'success' : healthStatus === 'lagging' ? 'warning' : healthStatus === 'error' ? 'danger' : 'neutral';

  return (
    <div>
      <PageHead
        title={`${database}.${name}`}
        desc={mv.target_table ? `→ ${mv.target_table}` : mv.kind === 'refreshable' ? 'Refreshable materialized view' : 'implicit .inner target'}
        actions={
          <Btn variant="danger" onClick={() => { if (confirm('Drop this materialized view? Target table stays.')) dropMV.mutate(); }}>
            Drop view
          </Btn>
        }
      />

      <div style={{ display: 'flex', gap: 4, marginBottom: 16, borderBottom: '1px solid var(--border-subtle)' }}>
        {tabs.map((t) => (
          <button key={t} type="button" onClick={() => setTab(t)} className={`sg-nav-item ${tab === t ? 'active' : ''}`}
            style={{ borderBottom: tab === t ? '2px solid var(--accent)' : '2px solid transparent', marginBottom: -1, textTransform: 'capitalize' }}>
            {t}
          </button>
        ))}
      </div>

      {tab === 'overview' && (
        <div className="sg-card" style={{ padding: 18 }}>
          <div style={{ display: 'flex', gap: 8, marginBottom: 12, flexWrap: 'wrap' }}>
            <Pill kind={mv.kind === 'refreshable' ? 'info' : 'neutral'} label={mv.kind} />
            <Pill kind={healthKind} label={`health: ${healthStatus}`} />
            {mv.refresh && <Pill kind={mv.refresh.status === 'Failed' ? 'danger' : 'success'} label={`refresh: ${mv.refresh.status}`} />}
          </div>
          <p><strong>Target table:</strong> <code>{mv.target_table || '—'}</code></p>
          <p><strong>Source tables:</strong> {mv.source_tables?.length ? mv.source_tables.map((s) => <code key={s} style={{ marginRight: 8 }}>{s}</code>) : '—'}</p>
          <p><strong>Rows / bytes:</strong> {formatNum(mv.total_rows)} / {formatBytes(mv.total_bytes)}</p>
          {mv.health?.lag_seconds != null && <p><strong>Staleness:</strong> {mv.health.lag_seconds}s since last success</p>}
          {mv.health?.error && <p style={{ color: 'var(--danger)' }}><strong>Health note:</strong> {mv.health.error}</p>}
          {mv.select_query && (
            <div style={{ marginTop: 12 }}>
              <strong>Query preview</strong>
              <pre style={{ background: 'var(--bg-subtle)', padding: 10, borderRadius: 6, fontSize: 12, overflow: 'auto', marginTop: 6 }}>
                {mv.select_query}
              </pre>
            </div>
          )}
        </div>
      )}

      {tab === 'sql' && (
        <pre style={{ background: 'var(--bg-subtle)', padding: 18, borderRadius: 8, overflow: 'auto', fontSize: 13 }}>
          {mv.create_query || mv.select_query || '(unavailable)'}
        </pre>
      )}

      {tab === 'refresh' && mv.refresh && <RefreshMetrics refresh={mv.refresh} />}
      {tab === 'refresh' && !mv.refresh && (
        <p style={{ color: 'var(--text-muted)' }}>No refresh state in system.view_refreshes — this is likely an incremental MV.</p>
      )}

      {tab === 'backfill' && (
        <div className="sg-card" style={{ padding: 18 }}>
          {mv.kind === 'refreshable' && (
            <p style={{ color: 'var(--text-muted)', marginBottom: 12 }}>
              Refreshable views refresh on schedule via ClickHouse. Use SYSTEM REFRESH VIEW in ClickHouse for manual refresh.
            </p>
          )}
          <h3>Trigger backfill</h3>
          <p style={{ color: 'var(--text-muted)' }}>Replays the MV&apos;s SELECT into the target table over a date range.</p>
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
        <div>
          <h3 style={{ marginBottom: 8 }}>Health history</h3>
          <table className="sg-table" style={{ marginBottom: 24 }}>
            <thead><tr><th>Checked</th><th>Status</th><th>Lag (s)</th><th>Error</th></tr></thead>
            <tbody>
              {(data.health_history as { CheckedAt?: string; Status?: string; LagSeconds?: number | null; Error?: string }[])?.map((h, i) => (
                <tr key={i}>
                  <td>{h.CheckedAt ? formatTime(h.CheckedAt) : '—'}</td>
                  <td><Pill kind={h.Status === 'healthy' ? 'success' : h.Status === 'error' ? 'danger' : 'warning'} label={h.Status ?? '—'} /></td>
                  <td>{h.LagSeconds ?? '—'}</td>
                  <td style={{ fontSize: 12 }}>{h.Error || '—'}</td>
                </tr>
              ))}
            </tbody>
          </table>

          <h3 style={{ marginBottom: 8 }}>Backfill runs</h3>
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
        </div>
      )}
    </div>
  );
}
