import { useQuery } from '@tanstack/react-query';
import { api, type PipelineCHObject } from '@/api/client';

function ObjectCard({ title, obj }: { title: string; obj?: PipelineCHObject | null }) {
  if (!obj) {
    return (
      <div className="sg-card" style={{ padding: 18 }}>
        <h4 style={{ marginTop: 0 }}>{title}</h4>
        <p style={{ color: 'var(--text-muted)', fontSize: 13 }}>Not available in ClickHouse.</p>
      </div>
    );
  }
  return (
    <div className="sg-card" style={{ padding: 18 }}>
      <h4 style={{ marginTop: 0 }}>
        {title}: <code>{obj.database}.{obj.name}</code>
      </h4>
      <div style={{ display: 'flex', gap: 16, marginBottom: 12, fontSize: 13, color: 'var(--text-muted)', flexWrap: 'wrap' }}>
        <span>Engine: <strong style={{ color: 'var(--text-default)' }}>{obj.engine}</strong></span>
        <span>Rows: <strong style={{ color: 'var(--text-default)' }}>{obj.rows.toLocaleString()}</strong></span>
        {obj.order_by && <span>ORDER BY: <code>{obj.order_by}</code></span>}
        {obj.partition_by && <span>PARTITION BY: <code>{obj.partition_by}</code></span>}
      </div>
      <table className="sg-table" style={{ marginBottom: 14 }}>
        <thead>
          <tr><th>Column</th><th>Type</th><th>Default</th><th>Nullable</th></tr>
        </thead>
        <tbody>
          {obj.columns.map((c) => (
            <tr key={c.name}>
              <td><code>{c.name}</code></td>
              <td><code>{c.type}</code></td>
              <td style={{ fontSize: 12 }}>{c.default || '—'}</td>
              <td>{c.nullable ? 'yes' : 'no'}</td>
            </tr>
          ))}
        </tbody>
      </table>
      {obj.create_query && (
        <pre style={{ background: 'var(--bg-subtle)', padding: 12, borderRadius: 8, fontSize: 12, overflow: 'auto', margin: 0 }}>
          {obj.create_query}
        </pre>
      )}
    </div>
  );
}

export function KafkaPipelineConfiguration({ pipelineId }: { pipelineId: string }) {
  const { data, isLoading, error } = useQuery({
    queryKey: ['pipeline-objects', pipelineId],
    queryFn: () => api.getPipelineObjects(pipelineId),
    enabled: !!pipelineId,
  });

  if (isLoading) return <p style={{ color: 'var(--text-muted)' }}>Loading ClickHouse objects…</p>;
  if (error) return <p style={{ color: 'var(--danger)' }}>{(error as Error).message}</p>;
  if (!data) return null;

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
      <ObjectCard title="Kafka engine table" obj={data.kafka_engine} />
      <ObjectCard title="Materialized view" obj={data.materialized_view} />
      <ObjectCard title="Target table" obj={data.target_table} />
    </div>
  );
}
