import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '@/api/client';
import { PageHead } from '@/components/sangam/PageHead';
import { Btn } from '@/components/sangam/Btn';
import { Pill } from '@/components/sangam/Pill';
import { EmptyState } from '@/components/EmptyState';

interface SettingsS3BucketsPageProps {
  embedded?: boolean;
}

export function SettingsS3BucketsPage({ embedded = false }: SettingsS3BucketsPageProps = {}) {
  const qc = useQueryClient();
  const { data, isLoading } = useQuery({ queryKey: ['s3-buckets'], queryFn: () => api.listS3Buckets() });
  const [name, setName] = useState('');
  const [endpoint, setEndpoint] = useState('');
  const [region, setRegion] = useState('us-east-1');
  const [bucket, setBucket] = useState('');
  const [ak, setAk] = useState('');
  const [sk, setSk] = useState('');
  const [error, setError] = useState<string | null>(null);

  const create = useMutation({
    mutationFn: () => api.createS3Bucket({ name, endpoint, region, bucket, access_key_id: ak, secret_access_key: sk }),
    onSuccess: () => {
      setName(''); setEndpoint(''); setBucket(''); setAk(''); setSk('');
      qc.invalidateQueries({ queryKey: ['s3-buckets'] });
    },
    onError: (e) => setError((e as Error).message),
  });
  const del = useMutation({
    mutationFn: (id: string) => api.deleteS3Bucket(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['s3-buckets'] }),
  });

  return (
    <div>
      {!embedded && (
        <PageHead title="S3 buckets" desc="Registered S3 endpoints. Access key + secret are optional — leave blank when ClickHouse has IAM access to the path." />
      )}
      {embedded && <h2 style={{ fontSize: 18, fontWeight: 500, marginBottom: 12 }}>S3 buckets</h2>}
      <div className="sg-card" style={{ padding: 18, marginBottom: 16 }}>
        <h3>Add bucket</h3>
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, 1fr)', gap: 12 }}>
          <Field label="Name" value={name} onChange={setName} placeholder="prod-analytics" />
          <Field label="Bucket" value={bucket} onChange={setBucket} placeholder="hk-analytics" />
          <Field label="Region" value={region} onChange={setRegion} placeholder="ap-south-1" />
          <Field label="Endpoint (optional)" value={endpoint} onChange={setEndpoint} placeholder="(leave blank for AWS)" />
          <Field label="Access key ID (optional)" value={ak} onChange={setAk} placeholder="leave blank for IAM" />
          <Field label="Secret access key (optional)" value={sk} onChange={setSk} type="password" placeholder="" />
        </div>
        <div style={{ marginTop: 12 }}>
          <Btn variant="primary" disabled={!name || !bucket} onClick={() => create.mutate()}>Add</Btn>
        </div>
        {error && <p style={{ color: 'var(--status-danger)', marginTop: 8 }}>{error}</p>}
      </div>

      {isLoading ? null : !data?.items?.length ? (
        <EmptyState
          title="No buckets registered"
          description="Add an S3 bucket to reuse credentials across pipelines. Alternatively, you can supply credentials inline in the S3 wizard, or rely on IAM."
        />
      ) : (
        <table className="sg-table">
          <thead><tr><th>Name</th><th>Bucket</th><th>Region</th><th>Endpoint</th><th>Creds</th><th></th></tr></thead>
          <tbody>
            {data.items.map((b) => (
              <tr key={b.id}>
                <td><strong>{b.name}</strong></td>
                <td><code>{b.bucket}</code></td>
                <td>{b.region}</td>
                <td>{b.endpoint || <span style={{ color: 'var(--text-muted)' }}>(AWS default)</span>}</td>
                <td>{b.has_key ? <Pill kind="info" label="static" /> : <Pill kind="neutral" label="IAM" />}</td>
                <td>
                  <Btn variant="ghost" size="sm" onClick={() => { if (confirm(`Delete bucket ${b.name}?`)) del.mutate(b.id); }}>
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

function Field({ label, value, onChange, placeholder, type = 'text' }: { label: string; value: string; onChange: (v: string) => void; placeholder?: string; type?: string }) {
  return (
    <div>
      <label style={{ fontSize: 13, color: 'var(--text-muted)' }}>{label}</label>
      <input className="sg-input" type={type} value={value} onChange={(e) => onChange(e.target.value)} placeholder={placeholder} />
    </div>
  );
}
