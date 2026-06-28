import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { api, type S3InferredColumn, type S3PreviewResult } from '@/api/client';
import { PageHead } from '@/components/sangam/PageHead';
import { Btn } from '@/components/sangam/Btn';
import { Pill } from '@/components/sangam/Pill';
import { ErrorState } from '@/components/ErrorState';

// 5-step wizard: Bucket → Path → Preview → Config → Review.
// Path is mandatory; credentials are optional (ClickHouse may have IAM).
export function S3Wizard() {
  const navigate = useNavigate();
  const [step, setStep] = useState(1);
  const [error, setError] = useState<string | null>(null);

  const [bucketId, setBucketId] = useState('');
  const [path, setPath] = useState('');
  const [format, setFormat] = useState('');
  const [accessKeyID, setAccessKeyID] = useState('');
  const [secretAccessKey, setSecretAccessKey] = useState('');
  const [structureHint, setStructureHint] = useState('');
  const [preview, setPreview] = useState<S3PreviewResult | null>(null);

  const [pipelineName, setPipelineName] = useState('');
  const [mode, setMode] = useState<'view' | 'sink'>('view');
  const [viewDB, setViewDB] = useState('s3_views');
  const [sinkDB, setSinkDB] = useState('s3_sink');
  const [targetTable, setTargetTable] = useState('');
  const [orderBy, setOrderBy] = useState('tuple()');
  const [partitionExpr, setPartitionExpr] = useState('');
  const [upsertStrategy, setUpsertStrategy] = useState<'append-only' | 'replace-by-pk' | 'replace-by-date-range'>('append-only');
  const [refreshMin, setRefreshMin] = useState(60);

  const buckets = useQuery({ queryKey: ['s3-buckets'], queryFn: () => api.listS3Buckets() });

  async function doPreview() {
    setError(null);
    try {
      const res = await api.previewS3Pattern(bucketId, {
        path,
        format,
        access_key_id: accessKeyID,
        secret_access_key: secretAccessKey,
        structure_hint: structureHint,
        with_sample: true,
      });
      setPreview(res);
      if (!pipelineName) setPipelineName(suggestPipelineName(path));
      if (!targetTable) setTargetTable(suggestPipelineName(path));
      setStep(4);
    } catch (e) {
      setError((e as Error).message);
    }
  }

  async function submit() {
    setError(null);
    try {
      const res = await api.createS3Pipeline({
        pipeline_name: pipelineName,
        path,
        access_key_id: accessKeyID,
        secret_access_key: secretAccessKey,
        format: preview?.format || format,
        structure_hint: structureHint,
        mode,
        view_db: viewDB,
        sink_db: sinkDB,
        target_table: targetTable,
        order_by: orderBy,
        partition_expr: partitionExpr,
        schema: preview?.columns || [],
        json_mode: preview?.json_mode || false,
        upsert_strategy: upsertStrategy,
        refresh_interval_min: refreshMin,
      });
      navigate(`/pipelines/${res.pipeline.id}`);
    } catch (e) {
      setError((e as Error).message);
    }
  }

  return (
    <div>
      <PageHead
        title="New S3 pipeline"
        desc="Path-driven ingestion via ClickHouse's s3() table function. Credentials optional when ClickHouse has IAM access."
      />
      <Stepper current={step} steps={['Bucket', 'Path', 'Preview', 'Config', 'Review']} />
      {error && <ErrorState title="Wizard error" detail={error} />}

      {step === 1 && (
        <Card>
          <h3>Pick a bucket (or none for ad-hoc path)</h3>
          <p style={{ color: 'var(--text-muted)' }}>
            Optional. Sangam will use the bucket's stored credentials if present; you can always override per-pipeline.
          </p>
          <div style={{ display: 'flex', flexDirection: 'column', gap: 8, marginTop: 12 }}>
            <label style={{ display: 'flex', gap: 10, alignItems: 'center' }}>
              <input type="radio" name="bucket" value="" checked={bucketId === ''} onChange={() => setBucketId('')} />
              <span style={{ color: 'var(--text-muted)' }}>No saved bucket — supply credentials inline (if needed)</span>
            </label>
            {buckets.data?.items?.map((b) => (
              <label key={b.id} style={{ display: 'flex', gap: 10, alignItems: 'center' }}>
                <input type="radio" name="bucket" value={b.id} checked={bucketId === b.id} onChange={() => setBucketId(b.id)} />
                <strong>{b.name}</strong>
                <code style={{ fontSize: 13, color: 'var(--text-muted)' }}>{b.bucket} · {b.region}</code>
                {b.has_key && <Pill kind="info" label="creds" />}
              </label>
            ))}
          </div>
          <NextRow onNext={() => setStep(2)} canNext={true} />
        </Card>
      )}

      {step === 2 && (
        <Card>
          <h3>S3 path</h3>
          <FormRow label="Path (required, supports * and ** wildcards)">
            <input className="sg-input" value={path} onChange={(e) => setPath(e.target.value)}
              placeholder="https://bucket.s3.region.amazonaws.com/prefix/year={year}/*.parquet" />
          </FormRow>
          <FormRow label="Format (optional — inferred from extension)">
            <select className="sg-input" value={format} onChange={(e) => setFormat(e.target.value)}>
              <option value="">(auto-detect)</option>
              <option value="Parquet">Parquet</option>
              <option value="CSVWithNames">CSV</option>
              <option value="JSONEachRow">JSON / NDJSON</option>
              <option value="TSVWithNames">TSV</option>
              <option value="ORC">ORC</option>
            </select>
          </FormRow>
          <details style={{ marginTop: 12 }}>
            <summary style={{ cursor: 'pointer', color: 'var(--text-muted)' }}>Override credentials (optional)</summary>
            <div style={{ marginTop: 12 }}>
              <FormRow label="Access key ID">
                <input className="sg-input" value={accessKeyID} onChange={(e) => setAccessKeyID(e.target.value)} placeholder="optional" />
              </FormRow>
              <FormRow label="Secret access key">
                <input className="sg-input" type="password" value={secretAccessKey} onChange={(e) => setSecretAccessKey(e.target.value)} placeholder="optional" />
              </FormRow>
              <FormRow label="Structure hint (optional)">
                <input className="sg-input" value={structureHint} onChange={(e) => setStructureHint(e.target.value)} placeholder="e.g. id Int64, name String, ts DateTime" />
              </FormRow>
            </div>
          </details>
          <PrevNextRow onPrev={() => setStep(1)} onNext={() => setStep(3)} canNext={!!path} />
        </Card>
      )}

      {step === 3 && (
        <Card>
          <h3>Preview &amp; infer schema</h3>
          <p style={{ color: 'var(--text-muted)' }}>
            Runs <code>DESCRIBE TABLE s3('{shorten(path)}', …)</code> against ClickHouse and pulls a sample.
          </p>
          {!preview && (
            <Btn variant="primary" onClick={doPreview}>Preview now</Btn>
          )}
          {preview && (
            <>
              <p>Format: <code>{preview.format}</code>. {preview.columns.length} columns inferred. JSON mode: {preview.json_mode ? 'yes' : 'no'}.</p>
              <SchemaTable schema={preview.columns} />
              {preview.preview?.length ? (
                <>
                  <h4 style={{ marginTop: 16 }}>Sample rows</h4>
                  <pre style={{ background: 'var(--bg-subtle)', padding: 10, borderRadius: 6, fontSize: 12, maxHeight: 240, overflow: 'auto' }}>
                    {JSON.stringify(preview.preview.slice(0, 3), null, 2)}
                  </pre>
                </>
              ) : null}
            </>
          )}
          <PrevNextRow onPrev={() => setStep(2)} onNext={() => setStep(4)} canNext={!!preview} />
        </Card>
      )}

      {step === 4 && (
        <Card>
          <h3>Configure</h3>
          <FormRow label="Pipeline name"><input className="sg-input" value={pipelineName} onChange={(e) => setPipelineName(e.target.value)} /></FormRow>
          <FormRow label="Mode">
            <select className="sg-input" value={mode} onChange={(e) => setMode(e.target.value as 'view' | 'sink')}>
              <option value="view">View (lazy — queries hit S3 each time)</option>
              <option value="sink">Sink table (one-time backfill into MergeTree)</option>
            </select>
          </FormRow>
          {mode === 'view' ? (
            <FormRow label="View database"><input className="sg-input" value={viewDB} onChange={(e) => setViewDB(e.target.value)} /></FormRow>
          ) : (
            <>
              <FormRow label="Sink database"><input className="sg-input" value={sinkDB} onChange={(e) => setSinkDB(e.target.value)} /></FormRow>
              <FormRow label="Target table"><input className="sg-input" value={targetTable} onChange={(e) => setTargetTable(e.target.value)} /></FormRow>
              <FormRow label="ORDER BY"><input className="sg-input" value={orderBy} onChange={(e) => setOrderBy(e.target.value)} /></FormRow>
              <FormRow label="PARTITION BY (optional)"><input className="sg-input" value={partitionExpr} onChange={(e) => setPartitionExpr(e.target.value)} placeholder="toYYYYMM(transactional_date)" /></FormRow>
            </>
          )}
          <FormRow label="Upsert strategy">
            <select className="sg-input" value={upsertStrategy} onChange={(e) => setUpsertStrategy(e.target.value as typeof upsertStrategy)}>
              <option value="append-only">Append-only</option>
              <option value="replace-by-pk">Replace by primary key</option>
              <option value="replace-by-date-range">Replace by date range</option>
            </select>
          </FormRow>
          <FormRow label="Refresh interval (minutes)">
            <input
              className="sg-input"
              type="number"
              min={1}
              value={refreshMin}
              onChange={(e) => setRefreshMin(Number(e.target.value) || 60)}
            />
          </FormRow>
          <PrevNextRow onPrev={() => setStep(3)} onNext={() => setStep(5)} canNext={!!pipelineName && (mode === 'view' || !!targetTable)} />
        </Card>
      )}

      {step === 5 && (
        <Card>
          <h3>Review &amp; create</h3>
          <ReviewLine label="Path" value={path} />
          <ReviewLine label="Format" value={preview?.format || format || 'auto'} />
          <ReviewLine label="Pipeline name" value={pipelineName} />
          <ReviewLine label="Mode" value={mode === 'view' ? `VIEW ${viewDB}.${pipelineName}` : `TABLE ${sinkDB}.${targetTable}`} />
          <ReviewLine label="Credentials" value={accessKeyID ? 'static (this pipeline)' : 'IAM / instance role'} />
          <ReviewLine label="JSON mode" value={preview?.json_mode ? 'yes' : 'no'} />
          <ReviewLine label="Upsert strategy" value={upsertStrategy} />
          <ReviewLine label="Refresh" value={`every ${refreshMin} min`} />
          <div style={{ marginTop: 16, display: 'flex', gap: 8 }}>
            <Btn variant="ghost" onClick={() => setStep(4)}>Back</Btn>
            <Btn variant="primary" onClick={submit}>Create pipeline</Btn>
          </div>
        </Card>
      )}
    </div>
  );
}

function SchemaTable({ schema }: { schema: S3InferredColumn[] }) {
  return (
    <table className="sg-table" style={{ fontSize: 13, marginTop: 12 }}>
      <thead><tr><th>Column</th><th>Type</th></tr></thead>
      <tbody>
        {schema.map((c) => (
          <tr key={c.Name}>
            <td><code>{c.Name}</code></td>
            <td><code>{c.Type}</code></td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}

function Card({ children }: { children: React.ReactNode }) {
  return <div className="sg-card" style={{ padding: 24 }}>{children}</div>;
}

function FormRow({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 4, marginBottom: 12 }}>
      <label style={{ fontSize: 13, color: 'var(--text-muted)' }}>{label}</label>
      {children}
    </div>
  );
}

function NextRow({ onNext, canNext }: { onNext: () => void; canNext: boolean }) {
  return (
    <div style={{ marginTop: 16 }}>
      <Btn variant="primary" onClick={onNext} disabled={!canNext}>Next →</Btn>
    </div>
  );
}

function PrevNextRow({ onPrev, onNext, canNext }: { onPrev: () => void; onNext: () => void; canNext: boolean }) {
  return (
    <div style={{ marginTop: 16, display: 'flex', gap: 8 }}>
      <Btn variant="ghost" onClick={onPrev}>← Back</Btn>
      <Btn variant="primary" onClick={onNext} disabled={!canNext}>Next →</Btn>
    </div>
  );
}

function ReviewLine({ label, value }: { label: string; value: string }) {
  return (
    <div style={{ display: 'flex', gap: 12, padding: '6px 0', borderBottom: '1px dashed var(--border-subtle)' }}>
      <span style={{ width: 180, color: 'var(--text-muted)' }}>{label}</span>
      <code style={{ wordBreak: 'break-all' }}>{value}</code>
    </div>
  );
}

function Stepper({ current, steps }: { current: number; steps: string[] }) {
  return (
    <div style={{ display: 'flex', gap: 8, marginBottom: 24 }}>
      {steps.map((s, i) => {
        const n = i + 1;
        const active = n === current;
        const done = n < current;
        return (
          <div key={s} style={{ display: 'flex', alignItems: 'center', gap: 4 }}>
            <Pill kind={done ? 'success' : active ? 'info' : 'neutral'} label={`${n}. ${s}`} />
            {i < steps.length - 1 && <span style={{ color: 'var(--text-muted)' }}>›</span>}
          </div>
        );
      })}
    </div>
  );
}

function suggestPipelineName(p: string): string {
  const base = p.split('/').pop() || p;
  return base.replace(/\..*$/, '').replace(/[^a-zA-Z0-9_]/g, '_').replace(/_+/g, '_').toLowerCase() || 'new_s3_pipeline';
}

function shorten(s: string): string {
  if (s.length <= 60) return s;
  return s.slice(0, 30) + '…' + s.slice(-25);
}
