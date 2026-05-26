import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '@/api/client';
import { Btn } from '@/components/sangam/Btn';
import { EmptyState } from '@/components/EmptyState';

export function KafkaBrokersPanel() {
  const qc = useQueryClient();
  const { data, isLoading } = useQuery({ queryKey: ['kafka-brokers'], queryFn: () => api.listKafkaBrokers() });
  const [name, setName] = useState('');
  const [bootstrap, setBootstrap] = useState('');
  const [error, setError] = useState<string | null>(null);

  const create = useMutation({
    mutationFn: () => api.createKafkaBroker({ name, bootstrap_servers: bootstrap }),
    onSuccess: () => {
      setName('');
      setBootstrap('');
      qc.invalidateQueries({ queryKey: ['kafka-brokers'] });
    },
    onError: (e) => setError((e as Error).message),
  });
  const del = useMutation({
    mutationFn: (id: string) => api.deleteKafkaBroker(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['kafka-brokers'] }),
  });

  return (
    <section style={{ marginTop: 32, paddingTop: 32, borderTop: '1px solid var(--border-default)' }}>
      <h2 style={{ fontSize: 18, fontWeight: 500, margin: '0 0 6px' }}>Kafka</h2>
      <p style={{ fontSize: 13, color: 'var(--text-secondary)', margin: '0 0 16px', maxWidth: 560 }}>
        Bootstrap servers for pipeline wizards. SASL/TLS credentials arrive in Phase 3.
      </p>
      <div className="sg-card" style={{ padding: 16, marginBottom: 16 }}>
        <div style={{ display: 'flex', gap: 8, alignItems: 'flex-end', flexWrap: 'wrap' }}>
          <div style={{ flex: '1 1 140px' }}>
            <label style={{ fontSize: 12.5, color: 'var(--text-secondary)', display: 'block', marginBottom: 6 }}>Name</label>
            <input className="sg-input" value={name} onChange={(e) => setName(e.target.value)} placeholder="prod-main" />
          </div>
          <div style={{ flex: '2 1 240px' }}>
            <label style={{ fontSize: 12.5, color: 'var(--text-secondary)', display: 'block', marginBottom: 6 }}>
              Bootstrap servers
            </label>
            <input
              className="sg-input sg-mono"
              value={bootstrap}
              onChange={(e) => setBootstrap(e.target.value)}
              placeholder="kafka.internal:9092"
            />
          </div>
          <Btn variant="primary" disabled={!name || !bootstrap} onClick={() => create.mutate()}>
            Add broker
          </Btn>
        </div>
        {error && <p style={{ color: 'var(--status-danger)', marginTop: 8, fontSize: 13 }}>{error}</p>}
      </div>
      {isLoading ? null : !data?.items?.length ? (
        <EmptyState title="No brokers" description="Register a Kafka cluster bootstrap address." />
      ) : (
        <table className="sg-table">
          <thead>
            <tr>
              <th>Name</th>
              <th>Bootstrap servers</th>
              <th />
            </tr>
          </thead>
          <tbody>
            {data.items.map((b) => (
              <tr key={b.id}>
                <td>
                  <strong>{b.name}</strong>
                </td>
                <td>
                  <code>{b.bootstrap_servers}</code>
                </td>
                <td>
                  <Btn
                    variant="ghost"
                    size="sm"
                    onClick={() => {
                      if (confirm(`Delete broker ${b.name}?`)) del.mutate(b.id);
                    }}
                  >
                    Delete
                  </Btn>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </section>
  );
}
