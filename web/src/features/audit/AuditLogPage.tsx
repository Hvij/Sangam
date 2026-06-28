import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { api, type AuditEvent } from '@/api/client';
import { PageHead } from '@/components/sangam/PageHead';
import { Pill } from '@/components/sangam/Pill';
import { EmptyState } from '@/components/EmptyState';
import { ErrorState } from '@/components/ErrorState';

export function AuditLogPage() {
  const [actor, setActor] = useState('');
  const [action, setAction] = useState('');
  const [selected, setSelected] = useState<AuditEvent | null>(null);
  const { data, isLoading, error } = useQuery({
    queryKey: ['audit', actor, action],
    queryFn: () => api.listAudit({ actor, action }),
  });

  return (
    <div>
      <PageHead title="Audit log" desc="Append-only record of every state-changing action. Admins see all activity; others see their own." />
      <div className="sg-card" style={{ padding: 14, marginBottom: 16, display: 'flex', gap: 12 }}>
        <div style={{ flex: 1 }}>
          <label style={{ fontSize: 13, color: 'var(--text-muted)' }}>Actor email</label>
          <input className="sg-input" value={actor} onChange={(e) => setActor(e.target.value)} placeholder="someone@…" />
        </div>
        <div style={{ flex: 1 }}>
          <label style={{ fontSize: 13, color: 'var(--text-muted)' }}>Action prefix</label>
          <input className="sg-input" value={action} onChange={(e) => setAction(e.target.value)} placeholder="mv.* | pipeline.* | optimizer.*" />
        </div>
      </div>
      {isLoading ? null : error ? (
        <ErrorState title="Failed to load audit log" detail={(error as Error).message} />
      ) : !data?.items?.length ? (
        <EmptyState title="No audit events" description="State-changing actions land here automatically." />
      ) : (
        <table className="sg-table">
          <thead><tr><th>When</th><th>Actor</th><th>Action</th><th>Resource</th></tr></thead>
          <tbody>
            {data.items.map((e) => (
              <tr key={e.ID} onClick={() => setSelected(e)} style={{ cursor: 'pointer' }}>
                <td>{e.OccurredAt}</td>
                <td>{e.ActorEmail || <Pill kind="neutral" label={e.ActorKind} />}</td>
                <td><code>{e.Action}</code></td>
                <td><code>{e.ResourceKind}{e.ResourceID ? ` · ${e.ResourceID}` : ''}</code></td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {selected && (
        <div className="sg-card" style={{ padding: 18, marginTop: 16 }}>
          <div style={{ display: 'flex', justifyContent: 'space-between' }}>
            <h3>Event detail</h3>
            <button onClick={() => setSelected(null)} style={{ background: 'transparent', border: 0, cursor: 'pointer' }}>✕</button>
          </div>
          <pre style={{ background: 'var(--bg-subtle)', padding: 12, borderRadius: 8, fontSize: 12, overflow: 'auto' }}>
            {JSON.stringify(selected, null, 2)}
          </pre>
        </div>
      )}
    </div>
  );
}
