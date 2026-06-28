import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { api, type KafkaInferredField, type KafkaSampleResult } from '@/api/client';
import { PageHead } from '@/components/sangam/PageHead';
import { Btn } from '@/components/sangam/Btn';
import { Pill } from '@/components/sangam/Pill';
import { ErrorState } from '@/components/ErrorState';

// 5-step wizard: Broker → Topic → Sample → Config → Review.
// Produces three CREATE statements via POST /api/v1/pipelines/kafka and runs them.
//
// Schema contract (enforced server-side in internal/kafka, mirrored here for the UI):
//   - Columns are kept in Kafka source order.
//   - The ORDER BY column and the event-time column are NOT NULL; everything else is Nullable.
//   - ORDER BY defaults to the first key in the record.
//   - The event-time column drives ReplacingMergeTree dedup + the monthly partition and is
//     stored as DateTime64(3).
export function KafkaWizard() {
  const navigate = useNavigate();
  const [step, setStep] = useState(1);
  const [error, setError] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  const [brokerId, setBrokerId] = useState('');
  const [topic, setTopic] = useState('');
  const [sample, setSample] = useState<KafkaSampleResult | null>(null);
  const [schema, setSchema] = useState<KafkaInferredField[]>([]);
  const [jsonMode, setJsonMode] = useState(false);

  const [pipelineName, setPipelineName] = useState('');
  const [kafkaEngineDB, setKafkaEngineDB] = useState('kafka_engine');
  const [mvDB, setMVDB] = useState('kafka_mv');
  const [targetDatabase, setTargetDatabase] = useState('');
  const [targetTable, setTargetTable] = useState('');
  const [eventTimeColumn, setEventTimeColumn] = useState('');
  const [eventTimeDefault, setEventTimeDefault] = useState("now64(3, 'Asia/Kolkata')");
  const [useReplacing, setUseReplacing] = useState(true);
  const [orderBy, setOrderBy] = useState('');
  const [partitionBy, setPartitionBy] = useState(''); // empty = no partition (default)
  const [consumerGroup, setConsumerGroup] = useState('');
  const [engineSettingsText, setEngineSettingsText] = useState(
    `# Optional Kafka engine settings (key = value, one per line)
# kafka_num_consumers = 1
# kafka_skip_broken_messages = 0
# kafka_max_block_size = 65536`,
  );
  const [engineSettingsOpen, setEngineSettingsOpen] = useState(false);

  const brokers = useQuery({ queryKey: ['kafka-brokers'], queryFn: () => api.listKafkaBrokers() });
  const topics = useQuery({
    queryKey: ['kafka-topics', brokerId],
    queryFn: () => api.listKafkaTopics(brokerId),
    enabled: !!brokerId && step >= 2,
  });

  // goStep clears any error before navigating so stale failures don't follow the user.
  function goStep(n: number) {
    setError(null);
    setStep(n);
  }

  // doSample (re-)samples the topic. Safe to re-run after going back — it refreshes the
  // schema and re-applies the defaults (ORDER BY = first key, event-time auto-pick).
  async function doSample() {
    setError(null);
    try {
      const res = await api.sampleKafkaTopic(brokerId, topic, 20);
      setSample(res);
      const sch = res.schema || [];
      setSchema(sch);
      setJsonMode(res.json_mode);
      if (!pipelineName) setPipelineName(topic);
      if (!targetTable) setTargetTable(topic);
      setPartitionBy(''); // partition stays off unless the user opts in
      if (!res.json_mode && sch.length) {
        setOrderBy(sch[0].name); // ORDER BY defaults to the first key in the record
        setEventTimeColumn(pickEventTime(sch));
      } else {
        setOrderBy('');
        setEventTimeColumn('event_time'); // json_mode synthesises a DateTime64 event_time
      }
    } catch (e) {
      setError((e as Error).message);
    }
  }

  async function submit() {
    setError(null);
    setSubmitting(true);
    try {
      const engineSettings = parseEngineSettings(engineSettingsText);
      const res = await api.createKafkaPipeline({
        pipeline_name: pipelineName,
        bootstrap_servers: brokers.data?.items.find((b) => b.id === brokerId)?.bootstrap_servers || '',
        topic,
        ...(consumerGroup ? { consumer_group: consumerGroup } : {}),
        kafka_engine_db: kafkaEngineDB,
        mv_db: mvDB,
        target_database: targetDatabase,
        target_table: targetTable,
        schema,
        json_mode: jsonMode,
        event_time_column: eventTimeColumn,
        event_time_default: eventTimeColumn ? eventTimeDefault : '',
        use_replacing: useReplacing,
        // Empty ORDER BY means "no primary key" → tuple() (every column stays Nullable).
        order_by: orderBy || 'tuple()',
        partition_by: partitionBy,
        ...(Object.keys(engineSettings).length > 0 ? { engine_settings: engineSettings } : {}),
      });
      navigate(`/pipelines/${res.pipeline.id}`);
    } catch (e) {
      // Stay on the review step, surface the error, and let the user go Back to fix it.
      setError((e as Error).message);
    } finally {
      setSubmitting(false);
    }
  }

  const configValid = !!pipelineName && !!targetDatabase && !!targetTable && (jsonMode || schema.length > 0);

  return (
    <div>
      <PageHead title="New Kafka pipeline" desc="Step-through wizard creating kafka_engine, materialized view, and target table." />
      <Stepper current={step} steps={['Broker', 'Topic', 'Sample', 'Config', 'Review']} />
      {error && <ErrorState title="Wizard error" detail={error} />}

      {step === 1 && (
        <Card>
          <h3>Pick a broker</h3>
          {!brokers.data?.items?.length ? (
            <p style={{ color: 'var(--text-muted)' }}>
              No brokers registered. Add one in <a href="/settings/kafka-brokers">Settings → Kafka brokers</a>.
            </p>
          ) : (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
              {brokers.data.items.map((b) => (
                <label key={b.id} style={{ display: 'flex', gap: 10, alignItems: 'center' }}>
                  <input type="radio" name="broker" value={b.id} checked={brokerId === b.id} onChange={() => setBrokerId(b.id)} />
                  <strong>{b.name}</strong>
                  <code style={{ fontSize: 13, color: 'var(--text-muted)' }}>{b.bootstrap_servers}</code>
                </label>
              ))}
            </div>
          )}
          <NextRow onNext={() => goStep(2)} canNext={!!brokerId} />
        </Card>
      )}

      {step === 2 && (
        <Card>
          <h3>Pick a topic</h3>
          {topics.isLoading && <p style={{ color: 'var(--text-muted)' }}>Loading topics…</p>}
          {topics.error && <p style={{ color: 'var(--danger)' }}>{(topics.error as Error).message}</p>}
          {topics.data?.items?.length ? (
            <div style={{ display: 'flex', flexDirection: 'column', gap: 4, maxHeight: 400, overflow: 'auto' }}>
              {topics.data.items.map((t) => (
                <label key={t} style={{ display: 'flex', gap: 10, alignItems: 'center' }}>
                  <input type="radio" name="topic" value={t} checked={topic === t} onChange={() => setTopic(t)} />
                  <span>{t}</span>
                </label>
              ))}
            </div>
          ) : null}
          <PrevNextRow onPrev={() => goStep(1)} onNext={() => goStep(3)} canNext={!!topic} />
        </Card>
      )}

      {step === 3 && (
        <Card>
          <h3>Sample messages</h3>
          <p style={{ color: 'var(--text-muted)' }}>
            Reads the latest 20 messages from <code>{topic}</code> and infers a schema. You can re-sample any time.
          </p>
          <Btn variant={sample ? 'ghost' : 'primary'} onClick={doSample}>
            {sample ? 'Re-sample' : 'Sample now'}
          </Btn>
          {sample && (
            <>
              <p style={{ marginTop: 12 }}>
                Decoded {sample.messages.length} message(s). JSON mode: {sample.json_mode ? 'yes (nested)' : 'no (flat)'}.
                {!sample.json_mode && ` ${schema.length} columns inferred.`}
              </p>
              {sample.messages.slice(0, 3).map((m, i) => (
                <pre key={i} style={{ background: 'var(--bg-subtle)', padding: 10, borderRadius: 6, fontSize: 12, overflow: 'auto' }}>
                  {JSON.stringify(m, null, 2)}
                </pre>
              ))}
              {sample.messages.length === 0 && (
                <p style={{ color: 'var(--warning, #b45309)' }}>
                  No messages on the tail of this topic. You can still go back and pick another topic, or re-sample.
                </p>
              )}
            </>
          )}
          <PrevNextRow onPrev={() => goStep(2)} onNext={() => goStep(4)} canNext={!!sample} />
        </Card>
      )}

      {step === 4 && (
        <Card>
          <h3>Configure</h3>
          <FormRow label="Pipeline name" required>
            <input className="sg-input" value={pipelineName} onChange={(e) => setPipelineName(e.target.value)} />
          </FormRow>
          <FormRow label="kafka_engine DB"><input className="sg-input" value={kafkaEngineDB} onChange={(e) => setKafkaEngineDB(e.target.value)} /></FormRow>
          <FormRow label="MV DB"><input className="sg-input" value={mvDB} onChange={(e) => setMVDB(e.target.value)} /></FormRow>
          <FormRow label="Target database" required>
            <input className="sg-input" value={targetDatabase} onChange={(e) => setTargetDatabase(e.target.value)} placeholder="e.g. analytics" />
          </FormRow>
          <FormRow label="Target table" required>
            <input className="sg-input" value={targetTable} onChange={(e) => setTargetTable(e.target.value)} />
          </FormRow>

          {!jsonMode && schema.length > 0 ? (
            <>
              <FormRow label="Primary key / ORDER BY (becomes NOT NULL; defaults to first column)">
                <select className="sg-input" value={orderBy} onChange={(e) => setOrderBy(e.target.value)}>
                  <option value="">(none — every column stays Nullable)</option>
                  {schema.map((f) => (
                    <option key={f.name} value={f.name}>{f.name}</option>
                  ))}
                </select>
              </FormRow>
              <FormRow label="Event-time column (ReplacingMergeTree version; becomes NOT NULL DateTime64(3))">
                <select className="sg-input" value={eventTimeColumn} onChange={(e) => setEventTimeColumn(e.target.value)}>
                  <option value="">(none — no dedup)</option>
                  {eventTimeOptions(schema).map((name) => (
                    <option key={name} value={name}>
                      {schema.some((f) => f.name === name) ? name : `${name} (auto-create)`}
                    </option>
                  ))}
                </select>
              </FormRow>
              {eventTimeColumn && (
                <FormRow label="Event-time default (applied when the source value is missing; clear for none)">
                  <input className="sg-input" value={eventTimeDefault} onChange={(e) => setEventTimeDefault(e.target.value)} placeholder="now64(3, 'Asia/Kolkata')" />
                </FormRow>
              )}
              <FormRow label="Partition by (optional — ClickHouse doesn't require it; default none)">
                <select className="sg-input" value={partitionBy} onChange={(e) => setPartitionBy(e.target.value)}>
                  <option value="">(none — recommended)</option>
                  {eventTimeColumn && (
                    <option value={`toYYYYMM(\`${eventTimeColumn}\`)`}>Monthly — toYYYYMM({eventTimeColumn})</option>
                  )}
                  {schema.map((f) => (
                    <option key={f.name} value={`\`${f.name}\``}>By {f.name}</option>
                  ))}
                </select>
              </FormRow>
            </>
          ) : (
            <FormRow label="Event-time column">
              <input className="sg-input" value={eventTimeColumn} onChange={(e) => setEventTimeColumn(e.target.value)} placeholder="event_time" />
            </FormRow>
          )}

          <FormRow label="Engine">
            <label style={{ display: 'flex', gap: 6, alignItems: 'center' }}>
              <input type="checkbox" checked={useReplacing} onChange={(e) => setUseReplacing(e.target.checked)} />
              Use ReplacingMergeTree (recommended for CDC sources)
            </label>
          </FormRow>

          <FormRow label="Consumer group (optional)">
            <input
              className="sg-input"
              value={consumerGroup}
              onChange={(e) => setConsumerGroup(e.target.value)}
              placeholder={`sangam_${pipelineName || 'pipeline_name'}`}
            />
          </FormRow>

          <details
            open={engineSettingsOpen}
            onToggle={(e) => setEngineSettingsOpen((e.target as HTMLDetailsElement).open)}
            style={{ marginBottom: 12 }}
          >
            <summary style={{ cursor: 'pointer', fontSize: 13, color: 'var(--text-muted)', marginBottom: 8 }}>
              Advanced: Kafka engine settings
            </summary>
            <textarea
              className="sg-input"
              value={engineSettingsText}
              onChange={(e) => setEngineSettingsText(e.target.value)}
              rows={8}
              spellCheck={false}
              style={{ fontFamily: 'ui-monospace, SFMono-Regular, Menlo, monospace', fontSize: 12, width: '100%' }}
            />
          </details>

          {jsonMode ? (
            <div style={{ marginTop: 14, padding: 12, background: 'var(--bg-subtle)', borderRadius: 8 }}>
              <strong>JSON mode detected.</strong> The pipeline will store the raw payload as a String column plus
              an <code>event_time</code> column. Query nested paths via <code>JSONExtract*</code> or migrate to the
              native <code>JSON</code> type. See <em>docs/clickhouse-semi-structured-data-reference.md</em>.
            </div>
          ) : (
            <SchemaEditor schema={schema} setSchema={setSchema} orderBy={orderBy} eventTimeColumn={eventTimeColumn} />
          )}

          <PrevNextRow onPrev={() => goStep(3)} onNext={() => goStep(5)} canNext={configValid} />
          {!configValid && (
            <p style={{ fontSize: 12, color: 'var(--text-muted)', marginTop: 8 }}>
              Pipeline name, target database, target table{!jsonMode ? ', and at least one column' : ''} are required.
            </p>
          )}
        </Card>
      )}

      {step === 5 && (
        <Card>
          <h3>Review &amp; create</h3>
          <p style={{ color: 'var(--text-muted)' }}>
            Sangam will execute three statements: target table → Kafka engine table → materialized view.
          </p>
          <ReviewLine label="kafka_engine table" value={`${kafkaEngineDB}.${pipelineName}`} />
          <ReviewLine label="Materialized view" value={`${mvDB}.${pipelineName}`} />
          <ReviewLine label="Target table" value={`${targetDatabase}.${targetTable}`} />
          <ReviewLine label="Topic" value={topic} />
          <ReviewLine label="Consumer group" value={consumerGroup || `sangam_${pipelineName}`} />
          {Object.keys(parseEngineSettings(engineSettingsText)).length > 0 && (
            <ReviewLine
              label="Engine settings"
              value={Object.entries(parseEngineSettings(engineSettingsText))
                .map(([k, v]) => `${k} = ${v}`)
                .join(', ')}
            />
          )}
          <ReviewLine label="Primary key / ORDER BY" value={jsonMode ? 'event_time' : orderBy || '(none — all Nullable)'} />
          <ReviewLine label="Event-time / dedup" value={eventTimeColumn || '(none)'} />
          <ReviewLine label="Partition" value={partitionBy || '(none)'} />
          <ReviewLine label="Columns" value={jsonMode ? 'raw String + event_time' : `${schema.length} typed columns`} />
          <div style={{ marginTop: 16, display: 'flex', gap: 8 }}>
            <Btn variant="ghost" onClick={() => goStep(4)} disabled={submitting}>← Back</Btn>
            <Btn variant="primary" onClick={submit} disabled={submitting}>
              {submitting ? 'Creating…' : 'Create pipeline'}
            </Btn>
          </div>
        </Card>
      )}
    </div>
  );
}

// pickEventTime guesses a sensible event-time column from a sampled schema.
function parseEngineSettings(text: string): Record<string, string> {
  const out: Record<string, string> = {};
  for (const line of text.split('\n')) {
    const trimmed = line.trim();
    if (!trimmed || trimmed.startsWith('#')) continue;
    const eq = trimmed.indexOf('=');
    if (eq <= 0) continue;
    const key = trimmed.slice(0, eq).trim();
    const value = trimmed.slice(eq + 1).trim();
    if (key) out[key] = value;
  }
  return out;
}

function pickEventTime(schema: KafkaInferredField[]): string {
  return (
    schema.find((f) => f.name === 'event_time')?.name ??
    schema.find((f) => /date|time/i.test(f.type))?.name ??
    schema.find((f) => /(_at|_time|timestamp|date)$/i.test(f.name))?.name ??
    ''
  );
}

// eventTimeOptions lists schema columns, prepending a synthesizable "event_time" when the
// topic doesn't already carry one.
function eventTimeOptions(schema: KafkaInferredField[]): string[] {
  const names = schema.map((f) => f.name);
  return names.includes('event_time') ? names : ['event_time', ...names];
}

function nullabilityLabel(name: string, orderBy: string, eventTimeColumn: string): { text: string; key: boolean } {
  if (name === eventTimeColumn) return { text: 'NOT NULL · event time', key: true };
  const orderByCols = orderBy.split(',').map((s) => s.trim().replace(/`/g, ''));
  if (orderByCols.includes(name)) return { text: 'NOT NULL · sort key', key: true };
  return { text: 'Nullable', key: false };
}

function SchemaEditor({
  schema,
  setSchema,
  orderBy,
  eventTimeColumn,
}: {
  schema: KafkaInferredField[];
  setSchema: (s: KafkaInferredField[]) => void;
  orderBy: string;
  eventTimeColumn: string;
}) {
  return (
    <div style={{ marginTop: 14 }}>
      <h4 style={{ marginBottom: 4 }}>Inferred schema ({schema.length} columns)</h4>
      <p style={{ fontSize: 12, color: 'var(--text-muted)', marginTop: 0 }}>
        Sort-key and event-time columns are <strong>NOT NULL</strong>; all others are stored as <code>Nullable</code>.
        Columns keep their Kafka source order in the sink table.
      </p>
      <table className="sg-table" style={{ fontSize: 13 }}>
        <thead><tr><th>Column</th><th>Type</th><th>Nullability</th></tr></thead>
        <tbody>
          {schema.map((f, i) => {
            const isEventTime = f.name === eventTimeColumn;
            const nb = nullabilityLabel(f.name, orderBy, eventTimeColumn);
            return (
              <tr key={f.name}>
                <td><code>{f.name}</code></td>
                <td>
                  <input
                    className="sg-input"
                    value={f.type}
                    onChange={(e) => {
                      const next = schema.slice();
                      next[i] = { ...f, type: e.target.value };
                      setSchema(next);
                    }}
                    style={{ width: 200 }}
                  />
                  {isEventTime && !/^(Nullable\()?Date/i.test(f.type) && (
                    <span style={{ fontSize: 11, color: 'var(--text-muted)', marginLeft: 6 }}>→ DateTime64(3)</span>
                  )}
                </td>
                <td>
                  <Pill kind={nb.key ? 'info' : 'neutral'} label={nb.text} />
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}

function Card({ children }: { children: React.ReactNode }) {
  return <div className="sg-card" style={{ padding: 24 }}>{children}</div>;
}

function FormRow({ label, required, children }: { label: string; required?: boolean; children: React.ReactNode }) {
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 4, marginBottom: 12 }}>
      <label style={{ fontSize: 13, color: 'var(--text-muted)' }}>
        {label}
        {required && <span style={{ color: 'var(--danger, #dc2626)', marginLeft: 4 }}>*</span>}
      </label>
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
      <span style={{ width: 200, color: 'var(--text-muted)' }}>{label}</span>
      <code>{value}</code>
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
