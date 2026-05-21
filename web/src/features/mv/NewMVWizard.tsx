import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useMutation } from '@tanstack/react-query';
import { api } from '@/api/client';
import { PageHead } from '@/components/sangam/PageHead';
import { Btn } from '@/components/sangam/Btn';
import { ErrorState } from '@/components/ErrorState';

export function NewMVWizard() {
  const navigate = useNavigate();
  const [database, setDatabase] = useState('');
  const [name, setName] = useState('');
  const [targetTable, setTargetTable] = useState('');
  const [createTarget, setCreateTarget] = useState(true);
  const [orderBy, setOrderBy] = useState('tuple()');
  const [partitionExpr, setPartitionExpr] = useState('');
  const [sel, setSel] = useState('SELECT * FROM ');
  const [error, setError] = useState<string | null>(null);

  const m = useMutation({
    mutationFn: () => api.createMV({
      database, name, target_table: targetTable, create_target: createTarget,
      order_by: orderBy, partition_expr: partitionExpr, select: sel,
    }),
    onSuccess: (res) => navigate(`/materialized-views/${res.database}/${res.name}`),
    onError: (e) => setError((e as Error).message),
  });

  return (
    <div>
      <PageHead title="New materialized view" desc="Generate a CREATE MATERIALIZED VIEW … TO …" />
      {error && <ErrorState title="Create failed" detail={error} />}
      <div className="sg-card" style={{ padding: 24 }}>
        <Row label="Database"><input className="sg-input" value={database} onChange={(e) => setDatabase(e.target.value)} /></Row>
        <Row label="MV name"><input className="sg-input" value={name} onChange={(e) => setName(e.target.value)} /></Row>
        <Row label="Target table (database.table or table)"><input className="sg-input" value={targetTable} onChange={(e) => setTargetTable(e.target.value)} /></Row>
        <Row label="Create target table">
          <label style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
            <input type="checkbox" checked={createTarget} onChange={(e) => setCreateTarget(e.target.checked)} /> yes (Sangam runs CREATE TABLE)
          </label>
        </Row>
        {createTarget && (
          <>
            <Row label="ORDER BY"><input className="sg-input" value={orderBy} onChange={(e) => setOrderBy(e.target.value)} /></Row>
            <Row label="PARTITION BY (optional)"><input className="sg-input" value={partitionExpr} onChange={(e) => setPartitionExpr(e.target.value)} /></Row>
          </>
        )}
        <Row label="SELECT body">
          <textarea className="sg-input sg-mono" rows={10} value={sel} onChange={(e) => setSel(e.target.value)} />
        </Row>
        <div style={{ marginTop: 12 }}>
          <Btn variant="primary" disabled={!database || !name || !targetTable || !sel} onClick={() => m.mutate()}>Create</Btn>
        </div>
      </div>
    </div>
  );
}

function Row({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div style={{ marginBottom: 12 }}>
      <label style={{ fontSize: 13, color: 'var(--text-muted)' }}>{label}</label>
      {children}
    </div>
  );
}
