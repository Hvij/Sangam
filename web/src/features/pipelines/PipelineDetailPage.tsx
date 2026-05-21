import { useParams, useNavigate } from 'react-router-dom';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '@/api/client';
import { PageHead } from '@/components/sangam/PageHead';
import { Btn } from '@/components/sangam/Btn';
import { Pill } from '@/components/sangam/Pill';
import { ErrorState } from '@/components/ErrorState';

export function PipelineDetailPage() {
  const { id = '' } = useParams();
  const navigate = useNavigate();
  const qc = useQueryClient();
  const { data, isLoading, error } = useQuery({
    queryKey: ['pipeline', id],
    queryFn: () => api.getPipeline(id),
    enabled: !!id,
  });

  const pauseMut = useMutation({
    mutationFn: () => (data?.is_paused ? api.resumePipeline(id) : api.pausePipeline(id)),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['pipeline', id] }),
  });
  const deleteMut = useMutation({
    mutationFn: () => api.deletePipeline(id),
    onSuccess: () => navigate('/pipelines'),
  });

  if (isLoading) return <p style={{ color: 'var(--text-muted)' }}>Loading…</p>;
  if (error) return <ErrorState title="Failed to load pipeline" detail={(error as Error).message} />;
  if (!data) return null;

  const cfg = (data.source_config ?? {}) as Record<string, unknown>;
  return (
    <div>
      <PageHead
        title={data.name}
        desc={`${data.source_kind.toUpperCase()} → ${data.target_database}.${data.target_table || '—'}`}
        actions={
          <div style={{ display: 'flex', gap: 8 }}>
            <Btn variant="ghost" onClick={() => pauseMut.mutate()}>{data.is_paused ? 'Resume' : 'Pause'}</Btn>
            <Btn variant="danger" onClick={() => { if (confirm('Delete pipeline and drop CH objects?')) deleteMut.mutate(); }}>Delete</Btn>
          </div>
        }
      />
      <div style={{ display: 'flex', gap: 8, marginBottom: 16 }}>
        <Pill kind={data.source_kind === 'kafka' ? 'info' : 'neutral'} label={data.source_kind} />
        {data.is_paused ? <Pill kind="warning" label="paused" /> : <Pill kind="success" label="active" />}
        <Pill kind="neutral" label={data.mode} />
      </div>
      <div className="sg-card" style={{ padding: 18 }}>
        <h3>Configuration</h3>
        <pre style={{ background: 'var(--bg-subtle)', padding: 12, borderRadius: 8, fontSize: 12, overflow: 'auto' }}>
          {JSON.stringify(cfg, null, 2)}
        </pre>
        {data.kafka_engine_table && (
          <p style={{ marginTop: 8 }}>
            kafka_engine table: <code>{data.kafka_engine_table}</code>
          </p>
        )}
        {data.mv_name && (
          <p>
            Materialized view: <code>{data.mv_name}</code>
          </p>
        )}
      </div>
    </div>
  );
}
