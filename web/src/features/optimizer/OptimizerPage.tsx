import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api, type OptimizerFinding } from '@/api/client';
import { PageHead } from '@/components/sangam/PageHead';
import { Btn } from '@/components/sangam/Btn';
import { Pill } from '@/components/sangam/Pill';
import { EmptyState } from '@/components/EmptyState';
import { ErrorState } from '@/components/ErrorState';

export function OptimizerPage() {
  const qc = useQueryClient();
  const [status, setStatus] = useState('open');
  const findings = useQuery({ queryKey: ['findings', status], queryFn: () => api.listFindings(status) });
  const scans = useQuery({ queryKey: ['scans'], queryFn: () => api.listOptimizerScans() });

  const start = useMutation({
    mutationFn: () => api.startOptimizerScan(),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['scans'] });
      qc.invalidateQueries({ queryKey: ['findings'] });
    },
  });
  const apply = useMutation({
    mutationFn: (id: string) => api.applyFinding(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['findings'] }),
  });
  const dismiss = useMutation({
    mutationFn: (id: string) => api.dismissFinding(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['findings'] }),
  });

  return (
    <div>
      <PageHead
        title="Optimizer"
        desc="Deterministic probes over system.parts and system.columns. Apply suggested ALTERs in one click."
        actions={<Btn variant="primary" onClick={() => start.mutate()}>Run scan</Btn>}
      />

      <div className="sg-card" style={{ padding: 14, marginBottom: 16 }}>
        <h3>Recent scans</h3>
        {!scans.data?.items?.length ? (
          <p style={{ color: 'var(--text-muted)' }}>No scans yet.</p>
        ) : (
          <div style={{ display: 'flex', gap: 12, flexWrap: 'wrap' }}>
            {scans.data.items.map((s) => (
              <div key={s.ID} className="sg-card" style={{ padding: 10, minWidth: 200 }}>
                <Pill kind={s.Status === 'succeeded' ? 'success' : s.Status === 'failed' ? 'danger' : 'info'} label={s.Status} />
                <div style={{ marginTop: 6, fontSize: 13 }}>
                  <div>{s.StartedAt}</div>
                  <div style={{ color: 'var(--text-muted)' }}>{s.FindingsCount} findings · by {s.TriggeredBy}</div>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>

      <div style={{ display: 'flex', gap: 8, marginBottom: 12 }}>
        {(['open', 'applied', 'dismissed'] as const).map((s) => (
          <button key={s} onClick={() => setStatus(s)}
            style={{
              padding: '6px 12px', borderRadius: 999, border: '1px solid var(--border-subtle)',
              background: status === s ? 'var(--accent-primary)' : 'var(--bg-surface)',
              color: status === s ? 'white' : 'var(--text-default)', cursor: 'pointer', fontSize: 13,
            }}>{s}</button>
        ))}
      </div>

      {findings.isLoading ? null : findings.error ? (
        <ErrorState title="Failed to load findings" detail={(findings.error as Error).message} />
      ) : !findings.data?.items?.length ? (
        <EmptyState title="No findings" description={`No ${status} findings yet. Run a scan to populate.`} />
      ) : (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
          {findings.data.items.map((f) => (
            <FindingCard key={f.ID} f={f} onApply={() => apply.mutate(f.ID)} onDismiss={() => dismiss.mutate(f.ID)} />
          ))}
        </div>
      )}
    </div>
  );
}

function FindingCard({ f, onApply, onDismiss }: { f: OptimizerFinding; onApply: () => void; onDismiss: () => void }) {
  return (
    <div className="sg-card" style={{ padding: 14 }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <div>
          <Pill kind={f.Severity === 'error' ? 'danger' : f.Severity === 'warn' ? 'warning' : 'info'} label={f.CheckName} />{' '}
          <code>{f.Database}.{f.Table}{f.Column ? `.${f.Column}` : ''}</code>
        </div>
        {f.Status === 'open' && (
          <div style={{ display: 'flex', gap: 6 }}>
            <Btn variant="ghost" size="sm" onClick={onDismiss}>Dismiss</Btn>
            <Btn variant="primary" size="sm" onClick={onApply}>Apply ALTER</Btn>
          </div>
        )}
      </div>
      <p style={{ marginTop: 6 }}>{f.Description}</p>
      {f.SuggestedAlterSQL && (
        <pre style={{ background: 'var(--bg-subtle)', padding: 8, borderRadius: 6, fontSize: 12, overflow: 'auto', marginTop: 6 }}>
          {f.SuggestedAlterSQL}
        </pre>
      )}
    </div>
  );
}
