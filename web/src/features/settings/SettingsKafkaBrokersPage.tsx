import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '@/api/client';
import { PageHead } from '@/components/sangam/PageHead';
import { Btn } from '@/components/sangam/Btn';
import { EmptyState } from '@/components/EmptyState';

interface SettingsKafkaBrokersPageProps {
  embedded?: boolean;
}

export function SettingsKafkaBrokersPage({ embedded = false }: SettingsKafkaBrokersPageProps = {}) {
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
    <div>
      {!embedded && (
        <PageHead title="Kafka brokers" desc="Registered brokers used by the pipeline wizard. Open connections only — SASL/TLS will land in a later phase." />
      )}
      {embedded && <h2 style={{ fontSize: 18, fontWeight: 500, marginBottom: 12 }}>Kafka brokers</h2>}
      <div className="sg-card" style={{ padding: 18, marginBottom: 16 }}>
        <h3>Add broker</h3>
        <div style={{ display: 'flex', gap: 8, alignItems: 'flex-end' }}>
          <div style={{ flex: 1 }}>
            <label style={{ fontSize: 13, color: 'var(--text-muted)' }}>Name</label>
            <input className="sg-input" value={name} onChange={(e) => setName(e.target.value)} placeholder="prod-main" />
          </div>
          <div style={{ flex: 2 }}>
            <label style={{ fontSize: 13, color: 'var(--text-muted)' }}>Bootstrap servers</label>
            <input className="sg-input" value={bootstrap} onChange={(e) => setBootstrap(e.target.value)} placeholder="10.0.20.105:9092" />
          </div>
          <Btn variant="primary" disabled={!name || !bootstrap} onClick={() => create.mutate()}>
            Add
          </Btn>
        </div>
        {error && <p style={{ color: 'var(--status-danger)', marginTop: 8 }}>{error}</p>}
      </div>

      {isLoading ? null : !data?.items?.length ? (
        <EmptyState title="No brokers registered" description="Add a Kafka broker above. Sangam will then let you sample its topics and build pipelines from them." />
      ) : (
        <table className="sg-table">
          <thead>
            <tr><th>Name</th><th>Bootstrap servers</th><th></th></tr>
          </thead>
          <tbody>
            {data.items.map((b) => (
              <tr key={b.id}>
                <td><strong>{b.name}</strong></td>
                <td><code>{b.bootstrap_servers}</code></td>
                <td>
                  <Btn variant="ghost" size="sm" onClick={() => { if (confirm(`Delete broker ${b.name}?`)) del.mutate(b.id); }}>
                    Delete
                  </Btn>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </div>
  );
}
