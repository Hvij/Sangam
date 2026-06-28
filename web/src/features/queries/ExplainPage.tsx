import { useState } from 'react';
import { useMutation } from '@tanstack/react-query';
import { api } from '@/api/client';
import { PageHead } from '@/components/sangam/PageHead';
import { Btn } from '@/components/sangam/Btn';
import { ErrorState } from '@/components/ErrorState';

export function ExplainPage() {
  const [sql, setSQL] = useState('SELECT count() FROM system.tables');
  const [mode, setMode] = useState<'PLAN' | 'PIPELINE' | 'SYNTAX' | 'ESTIMATE'>('PLAN');
  const [error, setError] = useState<string | null>(null);
  const [rows, setRows] = useState<Record<string, unknown>[] | null>(null);

  const m = useMutation({
    mutationFn: () => api.explain(sql, mode),
    onSuccess: (r) => { setRows(r.rows); setError(null); },
    onError: (e) => { setRows(null); setError((e as Error).message); },
  });

  return (
    <div>
      <PageHead title="EXPLAIN" desc="Run EXPLAIN PLAN / PIPELINE / SYNTAX / ESTIMATE on a SELECT statement." />
      {error && <ErrorState title="EXPLAIN failed" detail={error} />}
      <div className="sg-card" style={{ padding: 18, marginBottom: 16 }}>
        <div style={{ display: 'flex', gap: 8, alignItems: 'center', marginBottom: 8 }}>
          <label style={{ fontSize: 13, color: 'var(--text-muted)' }}>Mode</label>
          <select className="sg-input" value={mode} onChange={(e) => setMode(e.target.value as typeof mode)} style={{ width: 200 }}>
            <option>PLAN</option><option>PIPELINE</option><option>SYNTAX</option><option>ESTIMATE</option>
          </select>
          <div style={{ flex: 1 }} />
          <Btn variant="primary" onClick={() => m.mutate()}>Run EXPLAIN</Btn>
        </div>
        <textarea className="sg-input sg-mono" rows={10} value={sql} onChange={(e) => setSQL(e.target.value)} />
      </div>
      {rows && (
        <pre style={{ background: 'var(--bg-subtle)', padding: 12, borderRadius: 8, fontSize: 12, overflow: 'auto' }}>
          {rows.map((r) => Object.values(r).join(' ')).join('\n')}
        </pre>
      )}
    </div>
  );
}
