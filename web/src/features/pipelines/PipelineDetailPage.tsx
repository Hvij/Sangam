import { useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api, type PipelineHealth } from '@/api/client';
import { PageHead } from '@/components/sangam/PageHead';
import { Btn } from '@/components/sangam/Btn';
import { Pill } from '@/components/sangam/Pill';
import { ErrorState } from '@/components/ErrorState';
import { KafkaPipelineConfiguration } from './KafkaPipelineConfiguration';

function healthPillKind(status: PipelineHealth['status']): 'success' | 'warning' | 'danger' | 'neutral' {
  switch (status) {
    case 'healthy':
      return 'success';
    case 'error':
      return 'danger';
    case 'lagging':
    case 'stalled':
    case 'paused':
      return 'warning';
    default:
      return 'neutral';
  }
}

function formatBytes(n?: number): string {
  if (n == null) return '—';
  if (n < 1024) return `${n} B`;
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`;
  if (n < 1024 * 1024 * 1024) return `${(n / (1024 * 1024)).toFixed(1)} MB`;
  return `${(n / (1024 * 1024 * 1024)).toFixed(2)} GB`;
}

function formatTime(iso?: string): string {
  if (!iso) return '—';
  return new Date(iso).toLocaleString();
}

export function PipelineDetailPage() {
  const { id = '' } = useParams();
  const navigate = useNavigate();
  const qc = useQueryClient();
  const [tab, setTab] = useState<'health' | 'configuration'>('health');

  useEffect(() => {
    setTab('health');
  }, [id]);

  const { data, isLoading, error } = useQuery({
    queryKey: ['pipeline', id],
    queryFn: () => api.getPipeline(id),
    enabled: !!id,
  });

  const { data: health, isLoading: healthLoading, error: healthError } = useQuery({
    queryKey: ['pipeline-health', id],
    queryFn: () => api.getPipelineHealth(id),
    enabled: !!id,
    refetchInterval: 30_000,
  });

  const pauseMut = useMutation({
    mutationFn: () => (data?.is_paused ? api.resumePipeline(id) : api.pausePipeline(id)),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['pipeline', id] });
      qc.invalidateQueries({ queryKey: ['pipeline-health', id] });
    },
  });
  const deleteMut = useMutation({
    mutationFn: () => api.deletePipeline(id),
    onSuccess: () => navigate('/pipelines'),
  });
  const refreshMut = useMutation({
    mutationFn: () => api.refreshGSheetPipeline(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['pipeline-health', id] });
      qc.invalidateQueries({ queryKey: ['pipeline', id] });
    },
  });

  if (isLoading) return <p style={{ color: 'var(--text-muted)' }}>Loading…</p>;
  if (error) return <ErrorState title="Failed to load pipeline" detail={(error as Error).message} />;
  if (!data) return null;

  return (
    <div>
      <PageHead
        title={data.name}
        desc={`${data.source_kind.toUpperCase()} → ${data.target_database}.${data.target_table || '—'}`}
        actions={
          <div style={{ display: 'flex', gap: 8 }}>
            {data.source_kind === 'gsheet' && (
              <Btn variant="secondary" disabled={refreshMut.isPending} onClick={() => refreshMut.mutate()}>
                {refreshMut.isPending ? 'Refreshing…' : 'Refresh now'}
              </Btn>
            )}
            <Btn variant="ghost" onClick={() => pauseMut.mutate()}>{data.is_paused ? 'Resume' : 'Pause'}</Btn>
            <Btn variant="danger" onClick={() => { if (confirm('Delete pipeline and drop CH objects?')) deleteMut.mutate(); }}>Delete</Btn>
          </div>
        }
      />
      <div style={{ display: 'flex', gap: 8, marginBottom: 16 }}>
        <Pill kind={data.source_kind === 'kafka' || data.source_kind === 'gsheet' ? 'info' : 'neutral'} label={data.source_kind} />
        {data.is_paused ? <Pill kind="warning" label="paused" /> : <Pill kind="success" label="active" />}
        <Pill kind="neutral" label={data.mode} />
        {health && <Pill kind={healthPillKind(health.status)} label={health.status} />}
      </div>

      <div style={{ display: 'flex', gap: 4, marginBottom: 16, borderBottom: '1px solid var(--border-subtle)' }}>
        {(['health', 'configuration'] as const).map((t) => (
          <button
            key={t}
            type="button"
            onClick={() => setTab(t)}
            className={`sg-nav-item ${tab === t ? 'active' : ''}`}
            style={{ borderBottom: tab === t ? '2px solid var(--accent)' : '2px solid transparent', marginBottom: -1 }}
          >
            {t}
          </button>
        ))}
      </div>

      {tab === 'health' && (
        <div className="sg-card" style={{ padding: 18 }}>
          <h3 style={{ marginTop: 0 }}>Health &amp; monitoring</h3>
          {healthLoading && <p style={{ color: 'var(--text-muted)' }}>Checking health…</p>}
          {healthError && (
            <ErrorState title="Failed to load health" detail={(healthError as Error).message} />
          )}
          {health && !healthError && (
            <>
              <div style={{ display: 'flex', gap: 8, marginBottom: 16, flexWrap: 'wrap' }}>
                <Pill kind={healthPillKind(health.status)} label={health.status} />
                <span style={{ fontSize: 13, color: 'var(--text-muted)' }}>
                  Checked {formatTime(health.checked_at)}
                </span>
              </div>
              <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(200px, 1fr))', gap: 16 }}>
                <div>
                  <div style={{ fontSize: 12, color: 'var(--text-muted)' }}>Target rows</div>
                  <div style={{ fontSize: 18, fontWeight: 600 }}>{health.target_rows?.toLocaleString() ?? '—'}</div>
                </div>
                <div>
                  <div style={{ fontSize: 12, color: 'var(--text-muted)' }}>Target size</div>
                  <div style={{ fontSize: 18, fontWeight: 600 }}>{formatBytes(health.target_bytes)}</div>
                </div>
                {data.source_kind === 'kafka' && (
                  <>
                    <div>
                      <div style={{ fontSize: 12, color: 'var(--text-muted)' }}>Messages read</div>
                      <div style={{ fontSize: 18, fontWeight: 600 }}>{health.messages_read?.toLocaleString() ?? '—'}</div>
                    </div>
                    <div>
                      <div style={{ fontSize: 12, color: 'var(--text-muted)' }}>Consumer active</div>
                      <div style={{ fontSize: 18, fontWeight: 600 }}>
                        {health.consumer_active == null ? '—' : health.consumer_active ? 'yes' : 'no'}
                      </div>
                    </div>
                  </>
                )}
                {(data.source_kind === 's3' || data.source_kind === 'gsheet') && (
                  <div>
                    <div style={{ fontSize: 12, color: 'var(--text-muted)' }}>Last synced</div>
                    <div style={{ fontSize: 18, fontWeight: 600 }}>{formatTime(health.last_synced_at)}</div>
                  </div>
                )}
                <div>
                  <div style={{ fontSize: 12, color: 'var(--text-muted)' }}>Last activity</div>
                  <div style={{ fontSize: 18, fontWeight: 600 }}>{formatTime(health.last_activity_at)}</div>
                </div>
              </div>
              {health.error && (
                <p style={{ marginTop: 16, color: 'var(--danger)' }}>
                  <strong>Error:</strong> {health.error}
                </p>
              )}
              <div style={{ marginTop: 20, paddingTop: 16, borderTop: '1px solid var(--border-subtle)' }}>
                <p style={{ margin: '0 0 8px', fontSize: 13, color: 'var(--text-muted)' }}>ClickHouse objects</p>
                <p style={{ margin: '4px 0' }}>
                  Target: <code>{data.target_database}.{data.target_table || '—'}</code>
                </p>
                {data.kafka_engine_table && (
                  <p style={{ margin: '4px 0' }}>
                    Kafka engine: <code>{data.kafka_engine_table}</code>
                  </p>
                )}
                {data.mv_name && (
                  <p style={{ margin: '4px 0' }}>
                    Materialized view: <code>{data.mv_name}</code>
                  </p>
                )}
              </div>
            </>
          )}
        </div>
      )}

      {tab === 'configuration' && (
        <div>
          {data.source_kind === 'kafka' ? (
            <KafkaPipelineConfiguration pipelineId={id} />
          ) : (
            <div className="sg-card" style={{ padding: 18 }}>
              <h3 style={{ marginTop: 0 }}>Configuration</h3>
              <pre style={{ background: 'var(--bg-subtle)', padding: 12, borderRadius: 8, fontSize: 12, overflow: 'auto' }}>
                {JSON.stringify(data.source_config ?? {}, null, 2)}
              </pre>
            </div>
          )}
        </div>
      )}
    </div>
  );
}
