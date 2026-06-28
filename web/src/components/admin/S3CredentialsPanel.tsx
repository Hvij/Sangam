import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '@/api/client';
import { Btn } from '@/components/sangam/Btn';
import { Pill } from '@/components/sangam/Pill';
import { EmptyState } from '@/components/EmptyState';

const CREDENTIAL_BUCKET = '__credentials__';

export function S3CredentialsPanel() {
  const qc = useQueryClient();
  const { data, isLoading } = useQuery({ queryKey: ['s3-buckets'], queryFn: () => api.listS3Buckets() });
  const profiles = (data?.items ?? []).filter((b) => b.bucket === CREDENTIAL_BUCKET || !b.endpoint);

  const [name, setName] = useState('');
  const [ak, setAk] = useState('');
  const [sk, setSk] = useState('');
  const [error, setError] = useState<string | null>(null);

  const create = useMutation({
    mutationFn: () =>
      api.createS3Bucket({
        name,
        bucket: CREDENTIAL_BUCKET,
        access_key_id: ak || undefined,
        secret_access_key: sk || undefined,
      }),
    onSuccess: () => {
      setName('');
      setAk('');
      setSk('');
      qc.invalidateQueries({ queryKey: ['s3-buckets'] });
    },
    onError: (e) => setError((e as Error).message),
  });
  const del = useMutation({
    mutationFn: (id: string) => api.deleteS3Bucket(id),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['s3-buckets'] }),
  });

  return (
    <section style={{ marginTop: 32, paddingTop: 32, borderTop: '1px solid var(--border-default)' }}>
      <h2 style={{ fontSize: 18, fontWeight: 500, margin: '0 0 6px' }}>S3</h2>
      <p style={{ fontSize: 13, color: 'var(--text-secondary)', margin: '0 0 16px', maxWidth: 560 }}>
        Optional static credentials reused by pipelines. Bucket and path are set in the S3 pipeline wizard; leave keys
        blank when ClickHouse uses IAM.
      </p>
      <div className="sg-card" style={{ padding: 16, marginBottom: 16 }}>
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(3, 1fr)', gap: 12 }}>
          <Field label="Profile name" value={name} onChange={setName} placeholder="prod-iam-user" />
          <Field label="Access key ID (optional)" value={ak} onChange={setAk} placeholder="AKIA…" />
          <Field label="Secret access key (optional)" value={sk} onChange={setSk} type="password" />
        </div>
        <div style={{ marginTop: 12 }}>
          <Btn variant="primary" disabled={!name} onClick={() => create.mutate()}>
            Save credentials
          </Btn>
        </div>
        {error && <p style={{ color: 'var(--status-danger)', marginTop: 8, fontSize: 13 }}>{error}</p>}
      </div>
      {isLoading ? null : !profiles.length ? (
        <EmptyState
          title="No S3 credentials stored"
          description="Add a named profile when pipelines need static keys. Otherwise rely on IAM or enter keys in the wizard."
        />
      ) : (
        <table className="sg-table">
          <thead>
            <tr>
              <th>Profile</th>
              <th>Access key</th>
              <th>Secret</th>
              <th />
            </tr>
          </thead>
          <tbody>
            {profiles.map((b) => (
              <tr key={b.id}>
                <td>
                  <strong>{b.name}</strong>
                </td>
                <td>{b.has_key ? <Pill kind="info" label="stored" /> : <Pill kind="neutral" label="none" />}</td>
                <td>{b.has_key ? <span className="sg-mono" style={{ fontSize: 12 }}>••••••••</span> : '—'}</td>
                <td>
                  <Btn
                    variant="ghost"
                    size="sm"
                    onClick={() => {
                      if (confirm(`Delete profile ${b.name}?`)) del.mutate(b.id);
                    }}
                  >
                    Delete
                  </Btn>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </section>
  );
}

function Field({
  label,
  value,
  onChange,
  placeholder,
  type = 'text',
}: {
  label: string;
  value: string;
  onChange: (v: string) => void;
  placeholder?: string;
  type?: string;
}) {
  return (
    <div>
      <label style={{ fontSize: 12.5, color: 'var(--text-secondary)', display: 'block', marginBottom: 6 }}>{label}</label>
      <input
        className="sg-input sg-mono"
        type={type}
        value={value}
        onChange={(e) => onChange(e.target.value)}
        placeholder={placeholder}
      />
    </div>
  );
}
