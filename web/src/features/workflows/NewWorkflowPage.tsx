import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useMutation } from '@tanstack/react-query';
import { api } from '@/api/client';
import { PageHead } from '@/components/sangam/PageHead';
import { Btn } from '@/components/sangam/Btn';
import { ErrorState } from '@/components/ErrorState';

const SAMPLE = `name: my-workflow
description: Refresh daily aggregates
schedule: "0 2 * * *"
timezone: UTC
steps:
  load_raw:
    kind: sql
    sql: |
      INSERT INTO analytics.daily_agg
      SELECT toDate(event_time) d, count() c FROM events.raw GROUP BY d
  notify:
    kind: webhook
    url: https://hooks.example.com/sangam-done
    method: POST
    body: '{"workflow":"daily_agg"}'
    depends_on: [load_raw]
`;

export function NewWorkflowPage() {
  const navigate = useNavigate();
  const [name, setName] = useState('');
  const [yamlDef, setYamlDef] = useState(SAMPLE);
  const [cron, setCron] = useState('');
  const [tz, setTz] = useState('UTC');
  const [error, setError] = useState<string | null>(null);

  const m = useMutation({
    mutationFn: () =>
      api.createWorkflow({
        name,
        yaml_definition: yamlDef,
        cron_schedule: cron,
        timezone: tz,
      }),
    onSuccess: (res) => navigate(`/workflows/${res.ID}`),
    onError: (e) => setError((e as Error).message),
  });

  return (
    <div>
      <PageHead title="New workflow" desc="YAML-defined SQL DAG. Sangam validates and stores it; the runner is in River." />
      {error && <ErrorState title="Save failed" detail={error} />}
      <div className="sg-card" style={{ padding: 24 }}>
        <div style={{ display: 'grid', gridTemplateColumns: '2fr 1fr 1fr', gap: 12, marginBottom: 12 }}>
          <Field label="Name"><input className="sg-input" value={name} onChange={(e) => setName(e.target.value)} /></Field>
          <Field label="Cron (optional)"><input className="sg-input" value={cron} onChange={(e) => setCron(e.target.value)} placeholder="0 */6 * * *" /></Field>
          <Field label="Timezone"><input className="sg-input" value={tz} onChange={(e) => setTz(e.target.value)} /></Field>
        </div>
        <Field label="YAML definition">
          <textarea className="sg-input sg-mono" rows={20} value={yamlDef} onChange={(e) => setYamlDef(e.target.value)} />
        </Field>
        <div style={{ marginTop: 12 }}>
          <Btn variant="primary" disabled={!name || !yamlDef} onClick={() => m.mutate()}>Create</Btn>
        </div>
      </div>
    </div>
  );
}

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div>
      <label style={{ fontSize: 13, color: 'var(--text-muted)' }}>{label}</label>
      {children}
    </div>
  );
}
