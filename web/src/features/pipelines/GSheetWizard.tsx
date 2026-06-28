import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { api, type GSheetPreviewResult, type S3InferredColumn } from '@/api/client';
import { PageHead } from '@/components/sangam/PageHead';
import { Btn } from '@/components/sangam/Btn';
import { Pill } from '@/components/sangam/Pill';
import { ErrorState } from '@/components/ErrorState';

// 5-step wizard: Connection → Spreadsheet → Preview → Config → Review.
export function GSheetWizard() {
  const navigate = useNavigate();
  const [step, setStep] = useState(1);
  const [error, setError] = useState<string | null>(null);

  const [connectionId, setConnectionId] = useState('');
  const [spreadsheetInput, setSpreadsheetInput] = useState('');
  const [spreadsheetId, setSpreadsheetId] = useState('');
  const [sheetTabs, setSheetTabs] = useState<string[]>([]);
  const [sheetName, setSheetName] = useState('');
  const [range, setRange] = useState('');
  const [loadingTabs, setLoadingTabs] = useState(false);
  const [preview, setPreview] = useState<GSheetPreviewResult | null>(null);
  const [previewing, setPreviewing] = useState(false);

  const [pipelineName, setPipelineName] = useState('');
  const [targetDB, setTargetDB] = useState('gsheet_sink');
  const [targetTable, setTargetTable] = useState('');
  const [orderBy, setOrderBy] = useState('tuple()');
  const [refreshMin, setRefreshMin] = useState(60);

  const connections = useQuery({
    queryKey: ['google-sheets-connections'],
    queryFn: () => api.listGoogleSheetsConnections(),
  });

  async function loadTabs() {
    if (!connectionId || !spreadsheetInput.trim()) return;
    setError(null);
    setLoadingTabs(true);
    setSheetTabs([]);
    setSheetName('');
    setPreview(null);
    try {
      const res = await api.listGoogleSheetTabs(connectionId, { spreadsheet_id: spreadsheetInput.trim() });
      setSpreadsheetId(res.spreadsheet_id);
      setSheetTabs(res.items);
      if (res.items.length === 1) setSheetName(res.items[0]);
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setLoadingTabs(false);
    }
  }

  async function doPreview() {
    if (!connectionId || !spreadsheetId || !sheetName) return;
    setError(null);
    setPreviewing(true);
    try {
      const res = await api.previewGoogleSheet(connectionId, {
        spreadsheet_id: spreadsheetId,
        sheet_name: sheetName,
        range: range || undefined,
      });
      setPreview(res);
      if (!pipelineName) setPipelineName(suggestPipelineName(sheetName));
      if (!targetTable) setTargetTable(suggestPipelineName(sheetName));
      setStep(4);
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setPreviewing(false);
    }
  }

  async function submit() {
    setError(null);
    try {
      const res = await api.createGSheetPipeline({
        pipeline_name: pipelineName,
        connection_id: connectionId,
        spreadsheet_id: spreadsheetId,
        sheet_name: sheetName,
        range: range || undefined,
        target_database: targetDB,
        target_table: targetTable,
        order_by: orderBy,
        schema: preview?.columns || [],
        refresh_interval_min: refreshMin,
      });
      navigate(`/pipelines/${res.pipeline.id}`);
    } catch (e) {
      setError((e as Error).message);
    }
  }

  const selectedConn = connections.data?.items?.find((c) => c.id === connectionId);

  return (
    <div>
      <PageHead
        title="New Google Sheets pipeline"
        desc="Sync a spreadsheet tab into a ClickHouse MergeTree table on a schedule."
      />
      <Stepper current={step} steps={['Connection', 'Spreadsheet', 'Preview', 'Config', 'Review']} />
      {error && <ErrorState title="Wizard error" detail={error} />}

      {step === 1 && (
        <Card>
          <h3>Pick a connection</h3>
          <p style={{ color: 'var(--text-muted)' }}>
            Register service-account JSON under Administration → Sources or Settings → Sources first.
          </p>
          {!connections.data?.items?.length ? (
            <p style={{ color: 'var(--text-muted)', marginTop: 12 }}>No connections found. Add one before continuing.</p>
          ) : (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 8, marginTop: 12 }}>
              {connections.data.items.map((c) => (
                <label key={c.id} style={{ display: 'flex', gap: 10, alignItems: 'center' }}>
                  <input
                    type="radio"
                    name="connection"
                    value={c.id}
                    checked={connectionId === c.id}
                    onChange={() => setConnectionId(c.id)}
                  />
                  <strong>{c.name}</strong>
                  <code style={{ fontSize: 13, color: 'var(--text-muted)' }}>{c.service_account_email}</code>
                </label>
              ))}
            </div>
          )}
          <NextRow onNext={() => setStep(2)} canNext={!!connectionId} />
        </Card>
      )}

      {step === 2 && (
        <Card>
          <h3>Spreadsheet &amp; tab</h3>
          <FormRow label="Spreadsheet URL or ID">
            <input
              className="sg-input"
              value={spreadsheetInput}
              onChange={(e) => setSpreadsheetInput(e.target.value)}
              placeholder="https://docs.google.com/spreadsheets/d/… or spreadsheet ID"
            />
          </FormRow>
          <div style={{ marginBottom: 12 }}>
            <Btn variant="secondary" disabled={!spreadsheetInput.trim() || loadingTabs} onClick={loadTabs}>
              {loadingTabs ? 'Loading tabs…' : 'Load sheet tabs'}
            </Btn>
          </div>
          {sheetTabs.length > 0 && (
            <>
              <FormRow label="Sheet tab">
                <select className="sg-input" value={sheetName} onChange={(e) => setSheetName(e.target.value)}>
                  <option value="">Select a tab…</option>
                  {sheetTabs.map((t) => (
                    <option key={t} value={t}>
                      {t}
                    </option>
                  ))}
                </select>
              </FormRow>
              <FormRow label="Range (optional A1 suffix, e.g. A1:Z1000)">
                <input
                  className="sg-input"
                  value={range}
                  onChange={(e) => setRange(e.target.value)}
                  placeholder="leave blank for full tab"
                />
              </FormRow>
              {spreadsheetId && (
                <p style={{ fontSize: 13, color: 'var(--text-muted)' }}>
                  Spreadsheet ID: <code>{spreadsheetId}</code>
                </p>
              )}
            </>
          )}
          <PrevNextRow onPrev={() => setStep(1)} onNext={() => setStep(3)} canNext={!!spreadsheetId && !!sheetName} />
        </Card>
      )}

      {step === 3 && (
        <Card>
          <h3>Preview &amp; infer schema</h3>
          <p style={{ color: 'var(--text-muted)' }}>
            Reads the header row from <code>{sheetName}</code> and infers column types from sample data.
          </p>
          {!preview && (
            <Btn variant="primary" disabled={previewing} onClick={doPreview}>
              {previewing ? 'Previewing…' : 'Preview now'}
            </Btn>
          )}
          {preview && (
            <>
              <p>
                {preview.columns.length} columns inferred from {preview.row_count} data row
                {preview.row_count === 1 ? '' : 's'}.
              </p>
              <SchemaTable schema={preview.columns} />
              {preview.preview?.length ? (
                <>
                  <h4 style={{ marginTop: 16 }}>Sample rows</h4>
                  <pre
                    style={{
                      background: 'var(--bg-subtle)',
                      padding: 10,
                      borderRadius: 6,
                      fontSize: 12,
                      maxHeight: 240,
                      overflow: 'auto',
                    }}
                  >
                    {JSON.stringify(preview.preview.slice(0, 5), null, 2)}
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
          <FormRow label="Pipeline name">
            <input className="sg-input" value={pipelineName} onChange={(e) => setPipelineName(e.target.value)} />
          </FormRow>
          <FormRow label="Target database">
            <input className="sg-input" value={targetDB} onChange={(e) => setTargetDB(e.target.value)} />
          </FormRow>
          <FormRow label="Target table">
            <input className="sg-input" value={targetTable} onChange={(e) => setTargetTable(e.target.value)} />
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
          <FormRow label="ORDER BY">
            <input className="sg-input" value={orderBy} onChange={(e) => setOrderBy(e.target.value)} />
          </FormRow>
          <PrevNextRow
            onPrev={() => setStep(3)}
            onNext={() => setStep(5)}
            canNext={!!pipelineName && !!targetTable}
          />
        </Card>
      )}

      {step === 5 && (
        <Card>
          <h3>Review &amp; create</h3>
          <ReviewLine label="Connection" value={selectedConn ? `${selectedConn.name} (${selectedConn.service_account_email})` : connectionId} />
          <ReviewLine label="Spreadsheet" value={spreadsheetId} />
          <ReviewLine label="Sheet" value={sheetName} />
          {range && <ReviewLine label="Range" value={range} />}
          <ReviewLine label="Pipeline name" value={pipelineName} />
          <ReviewLine label="Target" value={`${targetDB}.${targetTable}`} />
          <ReviewLine label="Refresh" value={`every ${refreshMin} min`} />
          <ReviewLine label="ORDER BY" value={orderBy} />
          <ReviewLine label="Columns" value={`${preview?.columns.length ?? 0} inferred`} />
          <div style={{ marginTop: 16, display: 'flex', gap: 8 }}>
            <Btn variant="ghost" onClick={() => setStep(4)}>
              Back
            </Btn>
            <Btn variant="primary" onClick={submit}>
              Create pipeline
            </Btn>
          </div>
        </Card>
      )}
    </div>
  );
}

function SchemaTable({ schema }: { schema: S3InferredColumn[] }) {
  return (
    <table className="sg-table" style={{ fontSize: 13, marginTop: 12 }}>
      <thead>
        <tr>
          <th>Column</th>
          <th>Type</th>
        </tr>
      </thead>
      <tbody>
        {schema.map((c) => (
          <tr key={c.Name}>
            <td>
              <code>{c.Name}</code>
            </td>
            <td>
              <code>{c.Type}</code>
            </td>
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
      <Btn variant="primary" onClick={onNext} disabled={!canNext}>
        Next →
      </Btn>
    </div>
  );
}

function PrevNextRow({
  onPrev,
  onNext,
  canNext,
}: {
  onPrev: () => void;
  onNext: () => void;
  canNext: boolean;
}) {
  return (
    <div style={{ marginTop: 16, display: 'flex', gap: 8 }}>
      <Btn variant="ghost" onClick={onPrev}>
        ← Back
      </Btn>
      <Btn variant="primary" onClick={onNext} disabled={!canNext}>
        Next →
      </Btn>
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
    <div style={{ display: 'flex', gap: 8, marginBottom: 24, flexWrap: 'wrap' }}>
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

function suggestPipelineName(sheet: string): string {
  return (
    sheet
      .replace(/[^a-zA-Z0-9_]/g, '_')
      .replace(/_+/g, '_')
      .toLowerCase() || 'new_gsheet_pipeline'
  );
}
