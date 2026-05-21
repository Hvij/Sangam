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
export function KafkaWizard() {
  const navigate = useNavigate();
  const [step, setStep] = useState(1);
  const [error, setError] = useState<string | null>(null);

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
  const [eventTimeColumn, setEventTimeColumn] = useState('event_time');
  const [useReplacing, setUseReplacing] = useState(true);
  const [orderBy, setOrderBy] = useState('');

  const brokers = useQuery({ queryKey: ['kafka-brokers'], queryFn: () => api.listKafkaBrokers() });
  const topics = useQuery({
    queryKey: ['kafka-topics', brokerId],
    queryFn: () => api.listKafkaTopics(brokerId),
    enabled: !!brokerId && step >= 2,
  });

  async function doSample() {
    setError(null);
    try {
      const res = await api.sampleKafkaTopic(brokerId, topic, 20);
      setSample(res);
      setSchema(res.schema || []);
      setJsonMode(res.json_mode);
      if (!pipelineName) setPipelineName(topic);
      if (!targetTable) setTargetTable(topic);
      setStep(4);
    } catch (e) {
      setError((e as Error).message);
    }
  }

  async function submit() {
    setError(null);
    try {
      const res = await api.createKafkaPipeline({
        pipeline_name: pipelineName,
        bootstrap_servers: brokers.data?.items.find((b) => b.id === brokerId)?.bootstrap_servers || '',
        topic,
        kafka_engine_db: kafkaEngineDB,
        mv_db: mvDB,
        target_database: targetDatabase,
        target_table: targetTable,
        schema,
        json_mode: jsonMode,
        event_time_column: eventTimeColumn,
        use_replacing: useReplacing,
        order_by: orderBy,
      });
      navigate(`/pipelines/${res.pipeline.id}`);
    } catch (e) {
      setError((e as Error).message);
    }
  }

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
          <NextRow onNext={() => setStep(2)} canNext={!!brokerId} />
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
          <PrevNextRow onPrev={() => setStep(1)} onNext={() => setStep(3)} canNext={!!topic} />
        </Card>
      )}

      {step === 3 && (
        <Card>
          <h3>Sample messages</h3>
          <p style={{ color: 'var(--text-muted)' }}>Reads the latest 20 messages from <code>{topic}</code> and infers a schema.</p>
          {!sample && (
            <Btn variant="primary" onClick={doSample}>Sample now</Btn>
          )}
          {sample && (
            <>
              <p>Decoded {sample.messages.length} message(s). JSON mode: {sample.json_mode ? 'yes (nested)' : 'no (flat)'}.</p>
              {sample.messages.slice(0, 3).map((m, i) => (
                <pre key={i} style={{ background: 'var(--bg-subtle)', padding: 10, borderRadius: 6, fontSize: 12, overflow: 'auto' }}>
                  {JSON.stringify(m, null, 2)}
                </pre>
              ))}
            </>
          )}
          <PrevNextRow onPrev={() => setStep(2)} onNext={() => setStep(4)} canNext={!!sample} />
        </Card>
      )}

      {step === 4 && (
        <Card>
          <h3>Configure</h3>
          <FormRow label="Pipeline name"><input className="sg-input" value={pipelineName} onChange={(e) => setPipelineName(e.target.value)} /></FormRow>
          <FormRow label="kafka_engine DB"><input className="sg-input" value={kafkaEngineDB} onChange={(e) => setKafkaEngineDB(e.target.value)} /></FormRow>
          <FormRow label="MV DB"><input className="sg-input" value={mvDB} onChange={(e) => setMVDB(e.target.value)} /></FormRow>
          <FormRow label="Target database"><input className="sg-input" value={targetDatabase} onChange={(e) => setTargetDatabase(e.target.value)} placeholder="e.g. analytics" /></FormRow>
          <FormRow label="Target table"><input className="sg-input" value={targetTable} onChange={(e) => setTargetTable(e.target.value)} /></FormRow>
          <FormRow label="Event time column"><input className="sg-input" value={eventTimeColumn} onChange={(e) => setEventTimeColumn(e.target.value)} placeholder="event_time" /></FormRow>
          <FormRow label="ORDER BY (defaults to event time)">
            <input className="sg-input" value={orderBy} onChange={(e) => setOrderBy(e.target.value)} placeholder="(automatic)" />
          </FormRow>
          <FormRow label="Engine">
            <label style={{ display: 'flex', gap: 6, alignItems: 'center' }}>
              <input type="checkbox" checked={useReplacing} onChange={(e) => setUseReplacing(e.target.checked)} />
              Use ReplacingMergeTree (recommended for CDC sources)
            </label>
          </FormRow>

          {jsonMode ? (
            <div style={{ marginTop: 14, padding: 12, background: 'var(--bg-subtle)', borderRadius: 8 }}>
              <strong>JSON mode detected.</strong> The pipeline will store the raw payload as a String column plus
              an <code>event_time</code> column. Query nested paths via <code>JSONExtract*</code> or migrate to the
              native <code>JSON</code> type. See <em>docs/clickhouse-semi-structured-data-reference.md</em>.
            </div>
          ) : (
            <SchemaEditor schema={schema} setSchema={setSchema} />
          )}

          <PrevNextRow onPrev={() => setStep(3)} onNext={() => setStep(5)} canNext={!!pipelineName && !!targetDatabase && !!targetTable} />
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
          <ReviewLine label="Columns" value={jsonMode ? 'raw String + event_time' : `${schema.length} typed columns`} />
          <div style={{ marginTop: 16, display: 'flex', gap: 8 }}>
            <Btn variant="ghost" onClick={() => setStep(4)}>Back</Btn>
            <Btn variant="primary" onClick={submit}>Create pipeline</Btn>
          </div>
        </Card>
      )}
    </div>
  );
}

function SchemaEditor({ schema, setSchema }: { schema: KafkaInferredField[]; setSchema: (s: KafkaInferredField[]) => void }) {
  return (
    <div style={{ marginTop: 14 }}>
      <h4 style={{ marginBottom: 8 }}>Inferred schema ({schema.length} columns)</h4>
      <table className="sg-table" style={{ fontSize: 13 }}>
        <thead><tr><th>Column</th><th>Type</th><th>Nullable</th></tr></thead>
        <tbody>
          {schema.map((f, i) => (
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
              </td>
              <td>
                <input
                  type="checkbox"
                  checked={f.nullable}
                  onChange={(e) => {
                    const next = schema.slice();
                    next[i] = { ...f, nullable: e.target.checked };
                    setSchema(next);
                  }}
                />
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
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
