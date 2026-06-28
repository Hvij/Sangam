import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Link, useNavigate } from 'react-router-dom';
import { api, type DiscoveredKafkaPipeline } from '@/api/client';
import { Btn } from '@/components/sangam/Btn';
import { Pill } from '@/components/sangam/Pill';
import { ErrorState } from '@/components/ErrorState';

export function KafkaDiscoverPanel({ onClose }: { onClose?: () => void }) {
  const navigate = useNavigate();
  const qc = useQueryClient();
  const { data, isLoading, error, refetch, isFetching } = useQuery({
    queryKey: ['kafka-discover'],
    queryFn: () => api.discoverKafkaPipelines(),
  });

  const importMut = useMutation({
    mutationFn: (items: DiscoveredKafkaPipeline[]) =>
      api.importKafkaPipelines({
        items: items.map((d) => ({
          name: d.name,
          kafka_engine_db: d.kafka_engine_db,
          kafka_engine_table: d.kafka_engine_table,
          mv_database: d.mv_database,
          mv_name: d.mv_name,
          target_database: d.target_database,
          target_table: d.target_table,
          topic: d.topic,
          bootstrap_servers: d.bootstrap_servers,
          consumer_group: d.consumer_group,
        })),
      }),
    onSuccess: (res) => {
      qc.invalidateQueries({ queryKey: ['pipelines'] });
      qc.invalidateQueries({ queryKey: ['kafka-discover'] });
      if (res.items.length === 1) {
        navigate(`/pipelines/${res.items[0].id}`);
      }
    },
  });

  const items = data?.items ?? [];
  const unregistered = items.filter((d) => !d.already_registered);

  return (
    <div className="sg-card" style={{ padding: 18, marginBottom: 16 }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', gap: 12, marginBottom: 12 }}>
        <div>
          <h3 style={{ margin: '0 0 6px' }}>Discover Kafka pipelines</h3>
          <p style={{ margin: 0, fontSize: 13, color: 'var(--text-muted)' }}>
            Scans ClickHouse for Kafka engine tables linked to a materialized view and target sink.
          </p>
        </div>
        <div style={{ display: 'flex', gap: 8 }}>
          <Btn variant="ghost" onClick={() => refetch()} disabled={isFetching}>
            {isFetching ? 'Scanning…' : 'Rescan'}
          </Btn>
          {onClose && <Btn variant="ghost" onClick={onClose}>Close</Btn>}
        </div>
      </div>

      {isLoading && <p style={{ color: 'var(--text-muted)' }}>Scanning ClickHouse…</p>}
      {error && <ErrorState title="Discovery failed" detail={(error as Error).message} />}
      {!isLoading && !error && items.length === 0 && (
        <p style={{ color: 'var(--text-muted)', fontSize: 13 }}>No Kafka engine → MV → target chains found.</p>
      )}
      {!isLoading && !error && items.length > 0 && (
        <>
          {unregistered.length > 0 && (
            <div style={{ marginBottom: 12 }}>
              <Btn
                variant="primary"
                disabled={importMut.isPending}
                onClick={() => importMut.mutate(unregistered)}
              >
                Import all new ({unregistered.length})
              </Btn>
            </div>
          )}
          <table className="sg-table">
            <thead>
              <tr>
                <th>Kafka engine</th>
                <th>MV</th>
                <th>Target</th>
                <th>Topic</th>
                <th>Status</th>
                <th />
              </tr>
            </thead>
            <tbody>
              {items.map((d) => (
                <tr key={`${d.kafka_engine_db}.${d.kafka_engine_table}`}>
                  <td><code>{d.kafka_engine_db}.{d.kafka_engine_table}</code></td>
                  <td><code>{d.mv_qualified}</code></td>
                  <td><code>{d.target_database}.{d.target_table}</code></td>
                  <td>{d.topic || '—'}</td>
                  <td>
                    {d.already_registered ? (
                      <Pill kind="neutral" label="registered" />
                    ) : (
                      <Pill kind="info" label="new" />
                    )}
                  </td>
                  <td>
                    {d.already_registered ? (
                      d.registered_pipeline_id ? (
                        <Link to={`/pipelines/${d.registered_pipeline_id}`} style={{ fontSize: 13 }}>View →</Link>
                      ) : (
                        <span style={{ color: 'var(--text-muted)', fontSize: 13 }}>—</span>
                      )
                    ) : (
                      <Btn
                        variant="ghost"
                        size="sm"
                        disabled={importMut.isPending}
                        onClick={() => importMut.mutate([d])}
                      >
                        Import
                      </Btn>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </>
      )}
      {importMut.error && (
        <p style={{ color: 'var(--danger)', marginTop: 12, fontSize: 13 }}>{(importMut.error as Error).message}</p>
      )}
    </div>
  );
}
